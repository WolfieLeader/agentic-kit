package guard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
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

// fakeShell writes files into a new home directory and returns a script
// named kind that runs the real shell with that home, as a user's $SHELL
// would. Without files it writes startupFiles[kind] as the shell's rc file.
func fakeShell(t *testing.T, kind string, files map[string]string) string {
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

	if files == nil {
		files = map[string]string{rc: startupFiles[kind]}
	}

	for name, content := range files {
		write(t, filepath.Join(home, name), content)
	}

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

// checkStartup checks each command with the table s in the fixture
// directory dir, and reports the ones whose decision is not want.
func checkStartup(t *testing.T, f *fixture, s *guard.Startup, dir string, want bool, cmds ...string) {
	t.Helper()

	for _, cmd := range cmds {
		v := guard.Check(t.Context(), f.expand(cmd), guard.Options{Cwd: f.dirs[dir], Home: f.home, Guard: f.guard, Startup: s})
		if v.Allowed != want {
			t.Errorf("%s in %s: got %+v, want allowed %v (load error: %v)", cmd, dir, v, want, s.Err())
		}
	}
}

func TestStartup(t *testing.T) {
	t.Parallel()

	for _, kind := range shells() {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			s := guard.LoadStartup(t.Context(), fakeShell(t, kind, nil), "", "")
			if err := s.Err(); err != nil {
				t.Fatal(err)
			}

			f := newFixture(t)
			blocked := []row{
				{cmd: "grhh", family: "git", reason: "reset --hard"},
				{cmd: "gstc", family: "git", reason: "stash clear"},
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

			// The functions the startup files define are judged as written,
			// like a script on disk.
			checkStartup(t, f, s, "feat", true, "gst", "ll", "ls src", "cd src && ls", "ggf() { echo; }; ggf", "ggf feat/x", "rmall")
		})
	}
}

// toolsRC defines functions in the shapes version managers and directory
// jumpers install, and oh-my-zsh's git aliases and git_current_branch.
// Their sources: pyenv v2.6.15 libexec/pyenv-init:288-296 (rbenv v1.3.2
// rbenv-init:213-219 is the same), conda 25.11.1
// shell/etc/profile.d/conda.sh:3-60, zoxide 0.11.0 `zoxide init zsh --cmd
// cd`, nvm v0.40.3 nvm.sh:3000-3002,3542 (nvm calls itself), and oh-my-zsh
// plugins/git/git.plugin.zsh:328,365,372 and lib/git.zsh:300-309 at
// c87fd60.
const toolsRC = `pyenv() {
  local command=${1:-}
  [ "$#" -gt 0 ] && shift
  case "$command" in
  rehash|shell) eval "$(pyenv "sh-$command" "$@")" ;;
  *) command pyenv "$command" "$@" ;;
  esac
}
rbenv() {
  local command=${1:-}
  [ "$#" -gt 0 ] && shift
  case "$command" in
  rehash|shell) eval "$(rbenv "sh-$command" "$@")" ;;
  *) command rbenv "$command" "$@" ;;
  esac
}
nvm() {
  if [ "$#" -lt 1 ]; then
    nvm --help
    return
  fi
  case "$1" in
  install) shift; nvm_install "$@" && nvm use "$@" ;;
  use) shift; nvm_use "$@" ;;
  *) nvm_ls "$@" ;;
  esac
}
__conda_exe() ( "$CONDA_EXE" $_CE_M $_CE_CONDA "$@" )
conda() {
  case "${1-}" in
  activate|deactivate) __conda_activate "$@" ;;
  *) __conda_exe "$@" ;;
  esac
}
typeset -ga chpwd_functions 2>/dev/null
__zoxide_doctor() { [[ ${chpwd_functions[(Ie)__zoxide_hook]:-} -eq 0 ]] || return 0; }
__zoxide_cd() { \builtin cd -- "$@"; }
__zoxide_z() { __zoxide_cd "$(\command zoxide query --exclude "$(__zoxide_pwd)" -- "$@")"; }
cd() { __zoxide_doctor; __zoxide_z "$@"; }
z() { __zoxide_z "$@"; }
git_current_branch() {
  local ref
  ref=$(git symbolic-ref --quiet HEAD 2> /dev/null)
  echo ${ref#refs/heads/}
}
alias ggpull='git pull origin "$(git_current_branch)"'
alias gpsup='git push --set-upstream origin $(git_current_branch)'
alias ggpush='git push origin "$(git_current_branch)"'
`

// TestStartupTools allows the commands of the tools whose startup functions
// the guard used to read, and judges oh-my-zsh's push aliases on the
// branch the command runs on.
func TestStartupTools(t *testing.T) {
	t.Parallel()

	for _, kind := range shells() {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()

			rc := map[string]string{".bashrc": toolsRC}
			if kind == "zsh" {
				rc = map[string]string{".zshrc": toolsRC}
			}

			s := guard.LoadStartup(t.Context(), fakeShell(t, kind, rc), "", "")
			if err := s.Err(); err != nil {
				t.Fatal(err)
			}

			f := newFixture(t)
			checkStartup(t, f, s, "feat", true,
				"nvm use 20", "nvm install 20", "nvm ls", "pyenv shell 3.12", "pyenv versions", "rbenv shell 3.3.0", "conda activate base",
				"conda list", "z proj", "cd src && ls", "cd src && rm -rf build", "gpsup", "ggpush", "ggpull",
			)
			checkStartup(t, f, s, "main", false, "gpsup", "ggpush")
			checkStartup(t, f, s, "main", true, "ggpull")
		})
	}
}

// TestStartupLoad reads the aliases of startup files that print, leave a
// job running, define them in a login file, or define a global alias. The
// snapshot Claude Code takes is of a login shell (it holds setopt login),
// and it writes every line zsh's alias builtin prints, global aliases
// included, as a plain alias.
func TestStartupLoad(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	for name, tc := range map[string]struct {
		kind  string
		files map[string]string
	}{
		"bashrc prints":  {"bash", map[string]string{".bashrc": "echo hello\nalias grhh='git reset --hard'\n"}},
		"background job": {"zsh", map[string]string{".zshrc": "sleep 2 &!\nalias grhh='git reset --hard'\n"}},
		"zprofile alias": {"zsh", map[string]string{".zshrc": "\n", ".zprofile": "alias grhh='git reset --hard'\n"}},
		"bash_profile":   {"bash", map[string]string{".bash_profile": "alias grhh='git reset --hard'\n"}},
		"global alias":   {"zsh", map[string]string{".zshrc": "alias -g grhh='git reset --hard'\n"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if !slices.Contains(shells(), tc.kind) {
				t.Fatalf("%s is not installed", tc.kind)
			}

			start := time.Now()
			s := guard.LoadStartup(t.Context(), fakeShell(t, tc.kind, tc.files), "", "")

			if took := time.Since(start); took > time.Second {
				t.Errorf("took %v", took)
			}

			checkStartup(t, f, s, "feat", false, "grhh")
		})
	}
}

// TestShell picks the shell Claude Code runs commands in.
func TestShell(t *testing.T) {
	t.Parallel()

	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}

	fallback := "bash"
	if slices.Contains(shells(), "zsh") {
		fallback = "zsh"
	}

	for _, tc := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"CLAUDE_CODE_SHELL": bash, "SHELL": "/bin/zsh"}, bash},
		{map[string]string{"CLAUDE_CODE_SHELL": "/no/such/zsh", "SHELL": bash}, bash},
		{map[string]string{"SHELL": "/opt/homebrew/bin/fish"}, fallback},
		{map[string]string{}, fallback},
	} {
		got := guard.Shell(func(k string) string { return tc.env[k] })
		if got != tc.want && filepath.Base(got) != tc.want {
			t.Errorf("%v: got %q, want %s", tc.env, got, tc.want)
		}
	}
}

// TestStartupCache loads the table once per session: a later load reads the
// saved copy, even after the shell is gone, and commands may not change it.
func TestStartupCache(t *testing.T) {
	t.Parallel()

	shell := fakeShell(t, "bash", nil)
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
		if v := guard.Check(t.Context(), cmd, guard.Options{Startup: s}); v.Allowed || !strings.Contains(v.Reason, "shell's aliases") {
			t.Errorf("%s: got %+v, want blocked", cmd, v)
		}
	}

	if v := guard.CheckFile("Write", []string{saved[0]}, "", guard.Options{Startup: s}); v.Allowed {
		t.Error("Write to the saved table allowed, want blocked")
	}
}

// TestStartupFails judges commands as written when the shell cannot list
// its aliases, and does not save the failure: the next command tries
// again, each time for at most three seconds.
func TestStartupFails(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	slow := filepath.Join(dir, "zsh")
	write(t, slow, "#!/bin/sh\nexec sleep 30\n")

	if err := os.Chmod(slow, 0o755); err != nil {
		t.Fatal(err)
	}

	cache := filepath.Join(dir, "cache")

	for i, tc := range []struct {
		shell string
		limit time.Duration
	}{
		{filepath.Join(dir, "missing", "bash"), time.Second},
		{"/bin/fish", time.Second},
		{slow, 5 * time.Second},
		{slow, 5 * time.Second},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			t.Parallel()

			start := time.Now()

			s := guard.LoadStartup(t.Context(), tc.shell, "session-1", cache)
			if s.Err() == nil {
				t.Errorf("%s: no error", tc.shell)
			}

			if took := time.Since(start); took > tc.limit {
				t.Errorf("%s: took %v", tc.shell, took)
			}

			checkStartup(t, newFixture(t), s, "feat", true, "git status")
			checkStartup(t, newFixture(t), s, "feat", false, "git reset --hard")
		})
	}

	t.Cleanup(func() {
		if saved, err := filepath.Glob(filepath.Join(cache, "*")); err != nil || len(saved) > 0 {
			t.Errorf("saved %v (%v), want no table", saved, err)
		}
	})
}
