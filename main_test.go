package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPublishedClearVector(t *testing.T) {
	body := prefix(74877, time.Unix(1795543200, 0)) + ":clear=1"
	got := encode(body, "dummy-token-replace-me")
	want := "\x1b]7577;pid=74877:time=1795543200:clear=1:mac=c30603369f98fef581a4098be889175b0c74f0641e49f8b25f4326cb38f97c93\x1b\\"
	if got != want {
		t.Fatalf("clear frame = %q, want %q", got, want)
	}
}

func TestArmPreservesArgumentBoundaries(t *testing.T) {
	got, err := arm(123, time.Unix(25, 0), []string{"/tmp/re", "a b", ""}, "/tmp")
	if err != nil {
		t.Fatal(err)
	}
	want := "pid=123:time=25:argv=L3RtcC9yZQ==,YSBi,:cwd=L3RtcA=="
	if got != want {
		t.Fatalf("arm body = %q, want %q", got, want)
	}
	_, err = arm(123, time.Unix(25, 0), []string{"/tmp/re", "a\nb"}, "/tmp")
	if err == nil || !strings.Contains(err.Error(), "invalid text") {
		t.Fatalf("invalid argument error = %v", err)
	}
}

func TestChildEnvDropsToken(t *testing.T) {
	got := childEnv([]string{"TERM=xterm", tokenName + "=private", "A=1"})
	if !slices.Equal(got, []string{"TERM=xterm", "A=1"}) {
		t.Fatalf("unexpected child env: %q", got)
	}
}
