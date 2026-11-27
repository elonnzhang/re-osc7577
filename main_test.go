package main

import (
	"os"
	"slices"
	"syscall"
	"testing"
)

func TestResumeArgs(t *testing.T) {
	for _, tc := range []struct {
		argv, want []string
	}{
		{[]string{"herdr"}, []string{"herdr"}},
		{[]string{"add", "test"}, []string{"--", "add", "test"}},
		{[]string{"rex", "install"}, []string{"--", "rex", "install"}},
		{[]string{"rex", "ls"}, []string{"rex", "ls"}},
		{[]string{"--help"}, []string{"--", "--help"}},
	} {
		if got := resumeArgs(tc.argv); !slices.Equal(got, tc.want) {
			t.Errorf("resumeArgs(%q) = %q, want %q", tc.argv, got, tc.want)
		}
	}
}

func TestPendingShutdownTakesPriorityOverClear(t *testing.T) {
	sigs := make(chan os.Signal, 2)
	sigs <- syscall.SIGINT
	if pendingShutdown(sigs) {
		t.Fatal("interrupt is not terminal shutdown")
	}
	sigs <- syscall.SIGQUIT
	sigs <- syscall.SIGTERM
	if !pendingShutdown(sigs) {
		t.Fatal("a pending terminal shutdown must prevent a clear report")
	}
}
