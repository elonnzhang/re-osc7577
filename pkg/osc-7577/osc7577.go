// Package osc7577 encodes terminal program-resume reports for OSC 7577.
package osc7577

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TokenEnv is the environment variable containing the terminal-issued token.
const TokenEnv = "OSC7577_TOKEN"

// WithoutToken copies an environment without the terminal token.
func WithoutToken(parent []string) []string {
	env := make([]string, 0, len(parent))
	for _, item := range parent {
		if !strings.HasPrefix(item, TokenEnv+"=") {
			env = append(env, item)
		}
	}
	return env
}

// OpenTTY opens the controlling terminal for protocol output.
func OpenTTY() (*os.File, error) {
	return os.OpenFile("/dev/tty", os.O_WRONLY, 0)
}

// Register reports the current program and args in its physical working directory.
// args does not include the executable name.
func Register(w io.Writer, token string, args []string) error {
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
	report := ArmReport{Header: ReportHeader{PID: os.Getpid(), Time: time.Now()}, Argv: argv, Cwd: cwd}
	frame, err := report.Encode(token)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, frame)
	return err
}

// Clear removes the current process's registration.
func Clear(w io.Writer, token string) error {
	report := ClearReport{Header: ReportHeader{PID: os.Getpid(), Time: time.Now()}}
	frame, err := report.Encode(token)
	if err != nil {
		return err
	}
	_, err = io.WriteString(w, frame)
	return err
}
