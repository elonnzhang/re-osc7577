package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRexInstallCreatesConfig(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("REX_CONFIG", "")
	if code, err := run([]string{"rex", "install"}); code != 0 || err != nil {
		t.Fatalf("install: code %d, error %v", code, err)
	}
	data, err := os.ReadFile(filepath.Join(root, "rex", "init.lua"))
	if err != nil || string(data) != rexImport+"\n" {
		t.Fatalf("installed config = %q, error %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(root, "re", "re.lua")); !os.IsNotExist(err) {
		t.Fatalf("installer must not create rules: %v", err)
	}
}

func TestRexInstallPreservesConfigAndIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "init.lua")
	original := []byte("-- existing config\nreturn {}")
	if err := os.WriteFile(path, original, 0o640); err != nil {
		t.Fatal(err)
	}
	backup, changed, err := installRexImport(path)
	if err != nil || !changed || backup == "" {
		t.Fatalf("install: backup %q, changed %t, error %v", backup, changed, err)
	}
	before, err := os.ReadFile(backup)
	if err != nil || !bytes.Equal(before, original) {
		t.Fatalf("backup = %q, error %v", before, err)
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(after, append([]byte(rexImport+"\n"), original...)) {
		t.Fatalf("installed config = %q, error %v", after, err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("config mode changed: %v, error %v", info, err)
	}
	if backup, changed, err := installRexImport(path); err != nil || changed || backup != "" {
		t.Fatalf("reinstall: backup %q, changed %t, error %v", backup, changed, err)
	}
}

func TestRexInstallRejectsEditedBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "init.lua")
	original := []byte(rexImportStart + "\n-- user customization\n" + rexImportEnd + "\n")
	if err := os.WriteFile(path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, changed, err := installRexImport(path); changed || err == nil {
		t.Fatalf("install over edited block: changed %t, error %v", changed, err)
	}
	got, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(got, original) {
		t.Fatalf("config changed: %q, error %v", got, err)
	}
}
