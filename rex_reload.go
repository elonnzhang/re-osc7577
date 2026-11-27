package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"re-osc7577/pkg/osc-7577"
)

func findRex() (string, error) {
	if dir := os.Getenv("REX_BIN_DIR"); filepath.IsAbs(dir) {
		if path, err := exec.LookPath(filepath.Join(dir, "rex")); err == nil {
			return path, nil
		}
	}
	path, err := exec.LookPath("rex")
	if err == nil || runtime.GOOS != "darwin" {
		return path, err
	}
	return exec.LookPath("/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex")
}

func reloadRex() error {
	rex, err := findRex()
	if err != nil {
		return fmt.Errorf("find rex executable: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, rex, "--autostart=false", "config", "reload")
	cmd.Env = osc7577.WithoutToken(os.Environ())
	output, err := cmd.CombinedOutput()
	if err == nil {
		return nil
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if message := strings.TrimSpace(string(output)); message != "" {
		return fmt.Errorf("%w: %s", err, message)
	}
	return err
}
