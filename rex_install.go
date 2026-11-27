package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const rexInstallUsage = "usage: re rex install [--config PATH]"

const rexImportStart = "-- >>> re standalone >>>"
const rexImportEnd = "-- <<< re standalone <<<"
const rexImport = rexImportStart + `
do
  local root = os.getenv("XDG_CONFIG_HOME")
  if not root or root == "" then root = os.getenv("HOME") .. "/.config" end
  local path = root .. "/re/re.lua"
  local file, err = io.open(path, "r")
  if file then
    file:close()
    dofile(path)
  elseif not tostring(err):match("no such file or directory$") then
    error(err, 0)
  end
end
` + rexImportEnd + "\n"

func rexInstallCommand(args []string) (int, error) {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Println(rexInstallUsage)
		return 0, nil
	}
	path := os.Getenv("REX_CONFIG")
	if len(args) != 0 {
		if len(args) != 2 || args[0] != "--config" || args[1] == "" {
			return 2, errors.New(rexInstallUsage)
		}
		path = args[1]
	}
	if path == "" {
		root, err := configRoot()
		if err != nil {
			return 1, err
		}
		path = filepath.Join(root, "rex", "init.lua")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return 1, err
	}
	backup, changed, err := installRexImport(path)
	if err != nil {
		return 1, err
	}
	if changed {
		fmt.Printf("Installed the standalone re loader in %s.\n", path)
	} else {
		fmt.Printf("The standalone re loader is already installed in %s.\n", path)
	}
	if backup != "" {
		fmt.Printf("Backup: %s\n", backup)
	}
	fmt.Println("Run rex config reload on the Rex server to apply it.")
	return 0, nil
}

func installRexImport(path string) (backup string, changed bool, err error) {
	info, err := os.Lstat(path)
	exists := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", false, err
	}
	var original []byte
	mode := os.FileMode(0o600)
	if exists {
		if !info.Mode().IsRegular() {
			return "", false, errors.New("Rex config is not a regular file; pass --config with the real file path")
		}
		mode = info.Mode().Perm()
		original, err = os.ReadFile(path)
		if err != nil {
			return "", false, err
		}
	}
	text := string(original)
	if strings.Contains(text, rexImportStart) || strings.Contains(text, rexImportEnd) {
		if strings.Count(text, rexImportStart) == 1 && strings.Count(text, rexImportEnd) == 1 &&
			strings.Contains("\n"+text+"\n", "\n"+rexImport) {
			return "", false, nil
		}
		return "", false, errors.New("Rex config contains a changed or incomplete re block; review it before installing")
	}

	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", false, err
	}
	tmp, err := os.CreateTemp(parent, ".re-install-*")
	if err != nil {
		return "", false, err
	}
	defer os.Remove(tmp.Name())
	// Prepend a standalone statement so an existing top-level return stays last.
	data := append([]byte(rexImport+"\n"), original...)
	if err := writeConfigFile(tmp, data, mode); err != nil {
		return "", false, err
	}
	if exists {
		bak, err := os.CreateTemp(parent, filepath.Base(path)+".re-backup-*")
		if err != nil {
			return "", false, err
		}
		if err := writeConfigFile(bak, original, 0o600); err != nil {
			_ = os.Remove(bak.Name())
			return "", false, err
		}
		backup = bak.Name()
		// Do not replace a different file swapped in while the backup was written.
		latest, statErr := os.Lstat(path)
		if statErr != nil || !os.SameFile(info, latest) {
			return backup, false, errors.New("Rex config changed during installation; retry")
		}
		current, readErr := os.ReadFile(path)
		if readErr != nil || !bytes.Equal(current, original) {
			return backup, false, errors.New("Rex config changed during installation; retry")
		}
		err = os.Rename(tmp.Name(), path)
		return backup, err == nil, err
	}
	// Link publishes a complete file without clobbering a concurrently created config.
	if err := os.Link(tmp.Name(), path); err != nil {
		return "", false, err
	}
	return "", true, nil
}

func writeConfigFile(file *os.File, data []byte, mode os.FileMode) error {
	_, writeErr := file.Write(data)
	return errors.Join(writeErr, file.Chmod(mode), file.Close())
}
