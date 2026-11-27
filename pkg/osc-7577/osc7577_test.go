package osc7577

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPublishedClearVector(t *testing.T) {
	report := ClearReport{Header: ReportHeader{PID: 74877, Time: time.Unix(1795543200, 0)}}
	got, err := report.Encode("dummy-token-replace-me")
	if err != nil {
		t.Fatal(err)
	}
	want := "\x1b]7577;pid=74877:time=1795543200:clear=1:mac=c30603369f98fef581a4098be889175b0c74f0641e49f8b25f4326cb38f97c93\x1b\\"
	if got != want {
		t.Fatalf("clear frame = %q, want %q", got, want)
	}
}

func TestArmPreservesArgumentBoundaries(t *testing.T) {
	report := ArmReport{Header: ReportHeader{PID: 123, Time: time.Unix(25, 0)}, Argv: []string{"/tmp/re", "a b", ""}, Cwd: "/tmp"}
	got, err := report.Encode("test-token")
	if err != nil {
		t.Fatal(err)
	}
	want := "\x1b]7577;pid=123:time=25:argv=L3RtcC9yZQ==,YSBi,:cwd=L3RtcA==:mac="
	if !strings.HasPrefix(got, want) {
		t.Fatalf("arm body = %q, want %q", got, want)
	}
	report.Argv = []string{"/tmp/re", "a\nb"}
	_, err = report.Encode("test-token")
	if err == nil || !strings.Contains(err.Error(), "invalid text") {
		t.Fatalf("invalid argument error = %v", err)
	}
}

func TestChildEnvDropsToken(t *testing.T) {
	got := WithoutToken([]string{"TERM=xterm", TokenEnv + "=private", "A=1"})
	if !slices.Equal(got, []string{"TERM=xterm", "A=1"}) {
		t.Fatalf("unexpected child env: %q", got)
	}
}

func TestArmFrameRejectsOversize(t *testing.T) {
	report := ArmReport{Header: ReportHeader{PID: 1, Time: time.Unix(25, 0)}, Argv: []string{"/tmp/re", strings.Repeat("a", 2048)}, Cwd: "/tmp"}
	_, err := report.Encode("")
	if !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("oversize frame error = %v", err)
	}
}

func TestPublishedArmVector(t *testing.T) {
	report := ArmReport{
		Header: ReportHeader{PID: 74877, Time: time.Unix(1795543200, 0)},
		Argv:   []string{"nvim", "-S", "/home/user/.local/state/nvim/sessions/8f2c1d.vim"},
	}
	got, err := report.Encode("dummy-token-replace-me")
	if err != nil {
		t.Fatal(err)
	}
	want := "\x1b]7577;pid=74877:time=1795543200:argv=bnZpbQ==,LVM=,L2hvbWUvdXNlci8ubG9jYWwvc3RhdGUvbnZpbS9zZXNzaW9ucy84ZjJjMWQudmlt:mac=9dbb99bfb856749a87563839d7ce9062818d78cf25909db93f309e0cd3b1909b\x1b\\"
	if got != want {
		t.Fatalf("arm frame = %q, want %q", got, want)
	}
}

func TestReportNeedAndHeaderValidation(t *testing.T) {
	report := ClearReport{Header: ReportHeader{PID: 1, Time: time.Unix(25, 0), Need: []string{"clear", "future"}}}
	got, err := report.Encode("")
	if err != nil || !strings.Contains(got, ":clear=1:need=clear,future:mac=") {
		t.Fatalf("frame = %q, error = %v", got, err)
	}
	report.Header.Need = []string{"clear:argv"}
	if got, err := report.Encode(""); got != "" || err == nil {
		t.Fatalf("malformed need: frame = %q, error = %v", got, err)
	}
	report.Header = ReportHeader{PID: 0, Time: time.Unix(25, 0)}
	if got, err := report.Encode(""); got != "" || err == nil {
		t.Fatalf("invalid pid: frame = %q, error = %v", got, err)
	}
}
