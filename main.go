// re runs a command and reports its relaunch arguments via OSC 7577.
package main

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"
)

const tokenName = "OSC7577_TOKEN"

func encode(body string, token string) string {
	sum := sha256.Sum256([]byte(body + ":" + token))
	return fmt.Sprintf("\x1b]7577;%s:mac=%x\x1b\\", body, sum)
}

func arm(pid int, now time.Time, argv []string, cwd string) (string, error) {
	if len(argv) == 0 || len(argv) > 64 || !filepath.IsAbs(cwd) {
		return "", errors.New("invalid recovery arguments or working directory")
	}
	b64 := func(s string) (string, error) {
		if !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
			return "", errors.New("OSC recovery field contains invalid text")
		}
		return base64.StdEncoding.EncodeToString([]byte(s)), nil
	}
	fields := make([]string, len(argv))
	for i, arg := range argv {
		encoded, err := b64(arg)
		if err != nil {
			return "", err
		}
		fields[i] = encoded
	}
	dir, err := b64(cwd)
	if err != nil {
		return "", err
	}
	return prefix(pid, now) + ":argv=" + strings.Join(fields, ",") + ":cwd=" + dir, nil
}

func prefix(pid int, now time.Time) string {
	return "pid=" + strconv.Itoa(pid) + ":time=" + strconv.FormatInt(now.Unix(), 10)
}

func childEnv(parent []string) []string {
	env := make([]string, 0, len(parent))
	for _, item := range parent {
		if !strings.HasPrefix(item, tokenName+"=") {
			env = append(env, item)
		}
	}
	return env
}

func register(tty *os.File, token string, args []string) error {
	self, exeErr := os.Executable()
	cwd, cwdErr := os.Getwd()
	if err := errors.Join(exeErr, cwdErr); err != nil {
		return err
	}
	cwd, err := filepath.EvalSymlinks(cwd)
	if err != nil {
		return err
	}
	argv := append([]string{self}, args...)
	body, err := arm(os.Getpid(), time.Now(), argv, cwd)
	if err != nil {
		return err
	}
	frame := encode(body, token)
	if len(frame) > 2048 {
		return errors.New("OSC report exceeds 2048 bytes")
	}
	_, err = tty.WriteString(frame)
	return err
}

const usage = "usage: re <cmd> [args...]\n       re add [--dir DIR] <cmd> [args...]\n       re rex install [--config PATH]"

func run(args []string) (int, error) {
	if len(args) > 0 {
		switch args[0] {
		case "add":
			return addCommand(args[1:])
		case "rex":
			if len(args) > 1 && args[1] == "install" {
				return rexInstallCommand(args[2:])
			}
		case "--":
			args = args[1:]
		}
	}
	if len(args) == 0 || args[0] == "" {
		return 2, errors.New(usage)
	}
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println(usage)
		return 0, nil
	}
	token := os.Getenv(tokenName)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = childEnv(os.Environ())
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr

	sigs := make(chan os.Signal, 4)
	signal.Notify(sigs, syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT, syscall.SIGQUIT)
	defer signal.Stop(sigs)
	if err := cmd.Start(); err != nil {
		return 1, err
	}

	var tty *os.File
	registered := false
	if token != "" {
		var err error
		tty, err = os.OpenFile("/dev/tty", os.O_WRONLY, 0)
		if err == nil {
			defer tty.Close()
			err = register(tty, token, args)
			registered = err == nil
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "re: could not register resume:", err)
		}
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	closing := false
	for {
		select {
		case sig := <-sigs:
			// Terminal-generated INT/QUIT already go to the shared foreground
			// process group. HUP/TERM may be sent directly to this supervisor.
			if sig == syscall.SIGHUP || sig == syscall.SIGTERM {
				closing = true
				_ = cmd.Process.Signal(sig)
			}
		case err := <-done:
			if cmd.ProcessState == nil {
				return 1, err
			}
			status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if ok && status.Exited() && !closing && registered {
				_, _ = tty.WriteString(encode(prefix(os.Getpid(), time.Now())+":clear=1", token))
			}
			if ok && status.Signaled() {
				return 128 + int(status.Signal()), nil
			}
			if err != nil && ok && status.Exited() {
				return status.ExitStatus(), nil
			}
			if err != nil {
				return 1, err
			}
			return 0, nil
		}
	}
}

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "re:", err)
	}
	os.Exit(code)
}
