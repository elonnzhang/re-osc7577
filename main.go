// re runs a command and reports its relaunch arguments via OSC 7577.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	osc7577 "re-osc7577/pkg/osc-7577"
)

const usage = "usage: re <cmd> [args...]\n       re add [--no-reload] [--dir DIR] <cmd> [args...]\n       re rex install [--config PATH]"

func main() {
	code, err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "re:", err)
	}
	os.Exit(code)
}

func run(args []string) (int, error) {
	escaped := len(args) > 0 && args[0] == "--"
	if escaped {
		args = args[1:]
	} else if len(args) > 0 {
		switch args[0] {
		case "add":
			return addCommand(args[1:])
		case "rex":
			if len(args) > 1 && args[1] == "install" {
				return rexInstallCommand(args[2:])
			}
		}
	}
	if len(args) == 0 || args[0] == "" {
		return 2, errors.New(usage)
	}
	if !escaped && len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Println(usage)
		return 0, nil
	}
	token := os.Getenv(osc7577.TokenEnv)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = osc7577.WithoutToken(os.Environ())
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
		tty, err = osc7577.OpenTTY()
		if err == nil {
			defer tty.Close()
			err = osc7577.Register(tty, token, resumeArgs(args))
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
			if closingSignal(sig) {
				closing = true
				_ = cmd.Process.Signal(sig)
			}
		case err := <-done:
			if cmd.ProcessState == nil {
				return 1, err
			}
			status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus)
			if ok && status.Exited() && !closing && registered && !pendingShutdown(sigs) {
				_ = osc7577.Clear(tty, token)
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

// resumeArgs keeps ordinary rules unchanged and escapes names that re would
// otherwise interpret as its own options or subcommands when relaunched.
func resumeArgs(argv []string) []string {
	if len(argv) == 0 {
		return argv
	}
	switch argv[0] {
	case "--", "add":
		return append([]string{"--"}, argv...)
	case "rex":
		if len(argv) > 1 && argv[1] == "install" {
			return append([]string{"--"}, argv...)
		}
	case "-h", "--help":
		if len(argv) == 1 {
			return append([]string{"--"}, argv...)
		}
	}
	return argv
}

func closingSignal(sig os.Signal) bool {
	return sig == syscall.SIGHUP || sig == syscall.SIGTERM
}

// Both select cases can be ready when Rex closes a pane. Prefer any queued
// shutdown notification over clearing the record on a normal child exit.
func pendingShutdown(sigs <-chan os.Signal) bool {
	for {
		select {
		case sig := <-sigs:
			if closingSignal(sig) {
				return true
			}
		default:
			return false
		}
	}
}
