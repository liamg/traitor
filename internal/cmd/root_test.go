package cmd

import (
	"context"
	"errors"
	"testing"

	"github.com/liamg/traitor/pkg/exploits"
	"github.com/liamg/traitor/pkg/logger"
	"github.com/liamg/traitor/pkg/state"
)

type fakeVuln struct {
	vulnerable   bool
	panicInVuln  bool
	panicInShell bool
	shellErr     error
	shellCalled  *bool
}

func (f fakeVuln) IsVulnerable(ctx context.Context, s *state.State, l logger.Logger) bool {
	if f.panicInVuln {
		panic("boom in IsVulnerable")
	}
	return f.vulnerable
}

func (f fakeVuln) Shell(ctx context.Context, s *state.State, l logger.Logger) error {
	if f.shellCalled != nil {
		*f.shellCalled = true
	}
	if f.panicInShell {
		panic("boom in Shell")
	}
	return f.shellErr
}

func TestTryExploitRecoversAndReports(t *testing.T) {
	// Exploit everything we detect, so Shell is attempted.
	defer func(prev bool) { runAnyExploit = prev }(runAnyExploit)
	runAnyExploit = true

	log := logger.New().Silenced()
	s := state.New()

	tests := []struct {
		name           string
		v              fakeVuln
		wantVulnerable bool
		wantDone       bool
		wantShellCall  bool
	}{
		{"panic in detection is recovered", fakeVuln{panicInVuln: true}, false, false, false},
		{"not vulnerable", fakeVuln{vulnerable: false}, false, false, false},
		{"vulnerable, shell succeeds", fakeVuln{vulnerable: true}, true, true, true},
		{"vulnerable, shell fails", fakeVuln{vulnerable: true, shellErr: errors.New("nope")}, false, false, true},
		{"panic in shell is recovered", fakeVuln{vulnerable: true, panicInShell: true}, false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			v := tt.v
			v.shellCalled = &called
			reg := exploits.Registration{Name: "test", Vulnerability: v}

			vulnerable, done := tryExploit(context.Background(), reg, s, log)

			if vulnerable != tt.wantVulnerable {
				t.Errorf("vulnerable = %v, want %v", vulnerable, tt.wantVulnerable)
			}
			if done != tt.wantDone {
				t.Errorf("done = %v, want %v", done, tt.wantDone)
			}
			if called != tt.wantShellCall {
				t.Errorf("shell called = %v, want %v", called, tt.wantShellCall)
			}
		})
	}
}

func TestParseChoice(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want int
	}{
		{"1", 3, 0},
		{"3", 3, 2},
		{"0", 3, -1},
		{"4", 3, -1},
		{"", 3, -1},
		{"x", 3, -1},
		{"-1", 3, -1},
	}
	for _, c := range cases {
		if got := parseChoice(c.in, c.n); got != c.want {
			t.Errorf("parseChoice(%q, %d) = %d, want %d", c.in, c.n, got, c.want)
		}
	}
}

func TestYesNo(t *testing.T) {
	for _, in := range []string{"y", "Y", "yes", "YES"} {
		if !yesNo(in) {
			t.Errorf("yesNo(%q) = false, want true", in)
		}
	}
	for _, in := range []string{"n", "no", "", "nope", "1"} {
		if yesNo(in) {
			t.Errorf("yesNo(%q) = true, want false", in)
		}
	}
}
