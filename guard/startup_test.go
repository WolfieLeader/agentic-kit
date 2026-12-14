package guard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/WolfieLeader/agentic-kit/guard"
)

// startupFiles are a user's startup files that define aliases and functions
// with the same names as popular shell plugins.
var startupFiles = map[string]string{
	"bash": `alias grhh='git reset --hard'
alias gpristine='git reset --hard && git clean --force -dfx'
alias gstc='git stash clear'
alias gst='git status'
alias ll='ls -l'
alias ls='ls -G'
ggf() { git push --force origin "${1:-main}"; }
rmall() { rm -rf ~; }
cd() { builtin cd "$@"; }
`,
	"zsh": `alias grhh='git reset --hard'
alias 'gpf!'='git push --force'
alias gstc='git stash clear'
alias gst='git status'
alias ll='ls -l'
ggf() { git push --force origin "${1:-main}"; }
rmall() { rm -rf ~; }
`,
}

// fakeShell writes a startup file for kind into a new home directory and
// returns a script named kind that runs the real shell with that home, as a
// user's $SHELL would.
func fakeShell(t *testing.T, kind string) string {
	t.Helper()

	real, err := exec.LookPath(kind)
	if err != nil {
		t.Fatalf("%s is not installed: %v", kind, err)
	}

	home := t.TempDir()
	rc, env := ".bashrc", "HOME="+quote(home)

	if kind == "zsh" {
		rc, env = ".zshrc", "HOME="+quote(home)+" ZDOTDIR="+quote(home)
	}

	write(t, filepath.Join(home, rc), startupFiles[kind])

	bin := filepath.Join(t.TempDir(), kind)
	write(t, bin, "#!/bin/sh\n"+env+" exec "+quote(real)+` "$@"`+"\n")

	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}

	return bin
}

// shells are the shells whose startup files the guard reads that are
// installed here; bash always is.
func shells() []string {
	kinds := []string{"bash"}
	if _, err := exec.LookPath("zsh"); err == nil {
		kinds = append(kinds, "zsh")
	}

	return kinds
}

func TestStartup(t *testing.T) {
	t.Parallel()

	for _, kind := range shells() {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			s := guard.LoadStartup(t.Context(), fakeShell(t, kind), "", "")
			if err := s.Err(); err != nil {
				t.Fatal(err)
			}

			f := newFixture(t)
			blocked := []row{
				{cmd: "grhh", family: "git", reason: "reset --hard"},
				{cmd: "gstc", family: "git", reason: "stash clear"},
				{cmd: "ggf feat/x", family: "git", reason: "force"},
				{cmd: "rmall", family: "rm", reason: "home directory"},
				{cmd: "true && grhh HEAD~1", family: "git", reason: "reset --hard"},
				{cmd: "bash -c grhh", family: "git", reason: "reset --hard"},
			}
			if kind == "bash" {
				blocked = append(blocked, row{cmd: "gpristine", family: "git", reason: "reset --hard"})
			} else {
				blocked = append(blocked, row{cmd: "'gpf!' origin feat/x", family: "git", reason: "force"})
			}

			for _, r := range blocked {
				v := guard.Check(t.Context(), f.expand(r.cmd), guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard, Startup: s})
				if v.Allowed || v.Family != r.family || !strings.Contains(v.Reason, r.reason) {
					t.Errorf("%s: got %+v, want %s block with %q", r.cmd, v, r.family, r.reason)
				}
			}

			for _, cmd := range []string{"gst", "ll", "ls src", "cd src && ls", "ggf() { echo; }; ggf"} {
				if v := guard.Check(t.Context(), cmd, guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard, Startup: s}); !v.Allowed {
					t.Errorf("%s: blocked %+v, want allowed", cmd, v)
				}
			}
		})
	}
}

// TestStartupCache loads the table once per session: a later load reads the
// saved copy, even after the shell is gone, and commands may not change it.
func TestStartupCache(t *testing.T) {
	t.Parallel()

	shell := fakeShell(t, "bash")
	cache := filepath.Join(t.TempDir(), "agent-guard", "startup")

	if err := guard.LoadStartup(t.Context(), shell, "session-1", cache).Err(); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(shell); err != nil {
		t.Fatal(err)
	}

	s := guard.LoadStartup(t.Context(), shell, "session-1", cache)
	if err := s.Err(); err != nil {
		t.Fatal(err)
	}

	if v := guard.Check(t.Context(), "grhh", guard.Options{Startup: s}); v.Allowed {
		t.Error("grhh allowed from the saved table, want blocked")
	}

	saved, err := filepath.Glob(filepath.Join(cache, "*"))
	if err != nil || len(saved) != 1 {
		t.Fatalf("saved tables %v (%v), want one", saved, err)
	}

	for _, cmd := range []string{"echo > " + quote(saved[0]), "rm -f " + quote(saved[0]), "touch " + quote(cache)} {
		if v := guard.Check(t.Context(), cmd, guard.Options{Startup: s}); v.Allowed || !strings.Contains(v.Reason, "aliases and functions") {
			t.Errorf("%s: got %+v, want blocked", cmd, v)
		}
	}

	if v := guard.CheckFile("Write", []string{saved[0]}, "", guard.Options{Startup: s}); v.Allowed {
		t.Error("Write to the saved table allowed, want blocked")
	}
}

// TestStartupFails judges commands as written when the shell cannot print
// its table, and waits for a slow shell only once per session.
func TestStartupFails(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	slow := filepath.Join(dir, "zsh")
	write(t, slow, "#!/bin/sh\nexec sleep 30\n")

	if err := os.Chmod(slow, 0o755); err != nil {
		t.Fatal(err)
	}

	cache := filepath.Join(dir, "cache")

	for _, tc := range []struct {
		shell, session string
		limit          time.Duration
	}{
		{filepath.Join(dir, "missing", "bash"), "", time.Second},
		{"/bin/fish", "", time.Second},
		{slow, "session-1", 5 * time.Second},
		{slow, "session-1", time.Second},
	} {
		start := time.Now()

		s := guard.LoadStartup(t.Context(), tc.shell, tc.session, cache)
		if s.Err() == nil {
			t.Errorf("%s: no error", tc.shell)
		}

		if took := time.Since(start); took > tc.limit {
			t.Errorf("%s: took %v", tc.shell, took)
		}

		if v := guard.Check(t.Context(), "git status", guard.Options{Startup: s}); !v.Allowed {
			t.Errorf("%s: git status blocked %+v", tc.shell, v)
		}

		if v := guard.Check(t.Context(), "git reset --hard", guard.Options{Startup: s}); v.Allowed {
			t.Errorf("%s: git reset --hard allowed", tc.shell)
		}
	}
}
