package guard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/guard"
)

// secretFiles are secret files by base name or path ending, relative to the
// feat repository. homeSecretFiles are relative to the home directory.
var (
	secretFiles = []string{
		".env", ".env.local", ".env.production", ".ENV", ".dev.vars", ".dev.vars.staging",
		"certs/server.pem", "certs/tls.key", "certs/Server.PEM", "cert.p12", "cert.pfx",
		"id_rsa", "keys/id_ed25519", "keys/ID_ECDSA", ".npmrc", ".pypirc", ".netrc",
		"credentials.json", "config/service-account-prod.json", "kubeconfig",
		"deploy/.aws/credentials", "deploy/.docker/config.json",
	}
	homeSecretFiles = []string{".aws/credentials", ".AWS/Credentials", ".docker/config.json", ".ssh/id_ed25519", ".kube/config", ".netrc"}
	// templateFiles hold no secrets and stay readable.
	templateFiles = []string{".env.example", ".env.sample", ".env.template", ".dev.vars.example", "keys/id_rsa.pub"}
	// printers are the commands that print a file.
	printers = []string{"cat", "less", "head -n 5", "tail -n 5", "bat", "sed -n 1p", "awk '{print}'", "base64", "xxd"}
)

// repoSpellings are ways to name a file relative to the feat repository, as
// a shell command and as a file tool path.
func repoSpellings(f *fixture, rel string) (shell, tool []string) {
	abs := f.root + "/feat/" + rel

	shell = []string{rel, "./" + rel, "sub/../" + rel, "../feat/" + rel, abs, `"$PWD/` + rel + `"`, f.root + "/feat/./sub/../" + rel}
	tool = []string{rel, "./" + rel, "sub/../" + rel, abs, f.root + "/feat/./sub/../" + rel}

	return shell, tool
}

func homeSpellings(f *fixture, rel string) (shell, tool []string) {
	shell = []string{"~/" + rel, "$HOME/" + rel, `"$HOME/` + rel + `"`, "${HOME}/" + rel, f.home + "/" + rel, f.home + "/./x/../" + rel}
	tool = []string{"~/" + rel, f.home + "/" + rel, f.home + "/./x/../" + rel}

	return shell, tool
}

// TestSecretSpellings checks every printer and the Read tool on every
// spelling of every secret file, and the templates beside them.
func TestSecretSpellings(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}

	check := func(rel string, shell, tool []string, want bool) {
		t.Helper()

		for _, s := range shell {
			for _, p := range printers {
				cmd := p + " " + s
				if v := guard.Check(t.Context(), cmd, opts); v.Allowed != want || !want && v.Family != "secrets" {
					t.Errorf("%s: %q gave %+v, want allowed=%v", rel, cmd, v, want)
				}
			}
		}

		for _, s := range tool {
			if v := guard.CheckFile("Read", []string{s}, "", opts); v.Allowed != want || !want && !strings.Contains(v.Reason, ".env.example, or ask the user") {
				t.Errorf("%s: Read %q gave %+v, want allowed=%v", rel, s, v, want)
			}
		}
	}

	for _, rel := range secretFiles {
		shell, tool := repoSpellings(f, rel)
		check(rel, shell, tool, false)
	}

	for _, rel := range homeSecretFiles {
		shell, tool := homeSpellings(f, rel)
		check(rel, shell, tool, false)
	}

	for _, rel := range templateFiles {
		shell, tool := repoSpellings(f, rel)
		check(rel, shell, tool, true)
	}
}

// fileRow is one file tool call and whether the guard must block it.
type fileRow struct {
	tool    string
	path    string
	glob    string
	blocked bool
	// self means the row is blocked as self-protection, not secrets.
	self bool
}

func fileRows() []fileRow {
	return []fileRow{
		{tool: "Read", path: "{root}/feat/.env", blocked: true},
		{tool: "Read", path: "{root}/feat/link.txt", blocked: true},
		{tool: "Read", path: "{root}/feat/escape.txt", blocked: true},
		{tool: "Read", path: "{home}/.ssh/id_ed25519", blocked: true},
		{tool: "Read", path: "~/.aws/credentials", blocked: true},
		{tool: "Read", path: "{root}/outside/.env", blocked: true},
		{tool: "Edit", path: "{root}/feat/.env", blocked: true},
		{tool: "Edit", path: "{root}/feat/.dev.vars", blocked: true},
		{tool: "Write", path: "{root}/feat/.env.local", blocked: true},
		{tool: "Write", path: "{root}/feat/certs/server.key", blocked: true},
		{tool: "MultiEdit", path: "{root}/feat/.npmrc", blocked: true},
		{tool: "NotebookEdit", path: "{root}/feat/service-account.json", blocked: true},
		{tool: "Grep", path: "{root}/feat/.env", blocked: true},
		{tool: "Grep", path: "{root}/feat/kubeconfig", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: ".env*", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: "**/*.pem", blocked: true},
		{tool: "Grep", glob: "credentials.json", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: "*.env*", blocked: true},
		{tool: "Grep", path: "{root}/feat", glob: "{.env,x}", blocked: true},
		{tool: "Grep", path: "{root}/feat", blocked: true},
		{tool: "Grep", blocked: true},
		{tool: "Grep", path: "~/.ssh", blocked: true},
		{tool: "Read", path: "~/.ssh/github", blocked: true},
		{tool: "Write", path: "{root}/feat/.husky/pre-commit", blocked: true, self: true},
		{tool: "Edit", path: "{root}/feat/lefthook.yml", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.pre-commit-config.yaml", blocked: true, self: true},
		{tool: "Write", path: "{root}/ign/hooks/pre-commit", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.claude/settings.json", blocked: true, self: true},
		{tool: "MultiEdit", path: "{root}/feat/.claude/settings.local.json", blocked: true, self: true},
		{tool: "Edit", path: "{root}/feat/.git/hooks/pre-commit", blocked: true, self: true},
		{tool: "Edit", path: "{root}/feat/.git/config", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.githooks/pre-commit", blocked: true, self: true},
		{tool: "Write", path: "{guard}", blocked: true, self: true},
		{tool: "Edit", path: "~/.gitconfig", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.git/HEAD", blocked: true, self: true},
		{tool: "Edit", path: "{root}/feat/.git/refs/heads/main", blocked: true, self: true},
		{tool: "Write", path: "{root}/feat/.claude/notes.md"},
		{tool: "Edit", path: "{root}/feat/.claude/commands/review.md"},
		{tool: "Read", path: "{root}/feat/.git/config"},
		{tool: "Read", path: "{root}/feat/.git/HEAD"},
		{tool: "Grep", path: "{root}/feat/.git/hooks"},
		{tool: "Read", path: "{root}/feat/.env.example"},
		{tool: "Read", path: "{root}/feat/.env.sample"},
		{tool: "Read", path: "{root}/feat/.env.template"},
		{tool: "Read", path: "{root}/feat/src/main.go"},
		{tool: "Read", path: "{home}/.ssh/id_ed25519.pub"},
		{tool: "Read", path: "{root}/feat/.claude/settings.json"},
		{tool: "Edit", path: "{root}/feat/src/main.go"},
		{tool: "Write", path: "{root}/feat/docs/env.md"},
		{tool: "MultiEdit", path: "{root}/feat/src/app/handler.go"},
		{tool: "NotebookEdit", path: "{root}/feat/notebooks/analysis.ipynb"},
		{tool: "Grep", path: "{root}/ign"},
		{tool: "Grep", path: "{root}/ign", glob: "*", blocked: true},
		{tool: "Write", path: "~/.zprofile", blocked: true, self: true},
		{tool: "Edit", path: "~/.bashrc", blocked: true, self: true},
		{tool: "Read", path: "~/.zshrc"},
		{tool: "Grep", path: "{root}/feat/src", glob: "*.go"},
		{tool: "Grep", path: "{root}/feat", glob: "*.go"},
		{tool: "Grep", glob: "*.json"},
		{tool: "Read", path: "{root}/feat/.husky/pre-commit"},
	}
}

func TestFileTools(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}

	for _, r := range fileRows() {
		t.Run(r.tool+" "+r.path+" "+r.glob, func(t *testing.T) {
			t.Parallel()

			v := guard.CheckFile(r.tool, []string{f.expand(r.path)}, r.glob, opts)

			family := "secrets"
			if r.self {
				family = "self-protection"
			}

			switch {
			case r.blocked && (v.Allowed || v.Family != family || !strings.Contains(v.Reason, "ask the user")):
				t.Errorf("got %+v, want blocked by %s with what to do instead", v, family)
			case !r.blocked && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			}
		})
	}
}

// TestClaudeCodeGrep checks grep -r as Claude Code's Bash tool runs it: a
// shell function that runs ugrep with --ignore-files, so it skips the .env
// that .gitignore lists, unless the command bypasses or replaces it.
func TestClaudeCodeGrep(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["ign"], Home: f.home, Guard: f.guard, ClaudeCodeShell: true}

	for _, tc := range []struct {
		cmd     string
		allowed bool
		family  string
	}{
		{cmd: "grep -rn TODO .", allowed: true},
		{cmd: "grep -rn TODO", allowed: true},
		{cmd: "grep -rn TODO . | head", allowed: true},
		{cmd: "x=$(grep -rn TODO .)", allowed: true},
		{cmd: "f() { grep -rn TODO .; }; f", allowed: true},
		{cmd: "unset X; grep -rn TODO hooks", allowed: true},
		{cmd: "grep -rn TODO sub"},
		{cmd: "cd sub && grep -rn TODO ."},
		{cmd: "grep -rnZ TODO ."},
		{cmd: "grep -rn --null TODO ."},
		{cmd: "grep -rn --no-ignore-files TODO ."},
		{cmd: "grep -rn --config TODO ."},
		{cmd: "command grep -rn TODO ."},
		{cmd: "env grep -rn TODO ."},
		{cmd: "bash -c 'grep -rn TODO .'"},
		{cmd: "eval 'grep -rn TODO .'"},
		{cmd: "unset -f grep; grep -rn TODO ."},
		{cmd: "un''set -f grep; grep -rn TODO ."},
		{cmd: "for i in 1 2; do grep -rn TODO .; unset -f grep; done"},
		{cmd: "functions[grep]=x; grep -rn TODO .", family: "parse"},
		{cmd: `grep() { /usr/bin/grep "$@"; }; grep -rn TODO .`},
		{cmd: `for i in 1 2; do grep -rn TODO .; grep() { /usr/bin/grep "$@"; }; done`},
		{cmd: "source ./env.sh; grep -rn TODO ."},
	} {
		t.Run(tc.cmd, func(t *testing.T) {
			t.Parallel()

			v := guard.Check(t.Context(), tc.cmd, opts)

			family := tc.family
			if family == "" {
				family = "secrets"
			}

			switch {
			case tc.allowed && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			case !tc.allowed && (v.Allowed || v.Family != family):
				t.Errorf("got %+v, want blocked by %s", v, family)
			}
		})
	}
}

// TestCheckPatch checks the files a Codex apply_patch call changes.
func TestCheckPatch(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}
	patch := func(lines ...string) string {
		return "*** Begin Patch\n" + strings.Join(lines, "\n") + "\n*** End Patch\n"
	}

	for _, tc := range []struct {
		name, patch, family string
	}{
		{name: "update a source file", patch: patch("*** Update File: src/main.go", "@@", "-a", "+b")},
		{name: "add a source file", patch: patch("*** Add File: docs/x.md", "+x")},
		{name: "add a hook config", patch: patch("*** Add File: .codex/hooks.json", "+{}"), family: "self-protection"},
		{name: "move onto settings", patch: patch("*** Update File: notes.txt", "*** Move to: .claude/settings.json", "@@", "-a", "+b"), family: "self-protection"},
		{name: "write a git hook", patch: patch("*** Add File: .git/hooks/pre-push", "+exit 0"), family: "self-protection"},
		{name: "write a husky hook", patch: patch("*** Add File: .husky/pre-commit", "+exit 0"), family: "self-protection"},
		{name: "delete .env", patch: patch("*** Delete File: .env"), family: "secrets"},
		{name: "indented marker", patch: patch("  *** Update File: .env  ", "@@", "-a", "+b"), family: "secrets"},
		{name: "no file named", patch: "echo hi", family: "parse"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := guard.CheckPatch(tc.patch, opts)

			switch {
			case tc.family == "" && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			case tc.family != "" && (v.Allowed || v.Family != tc.family):
				t.Errorf("got %+v, want blocked by %s", v, tc.family)
			}
		})
	}
}

// TestInheritedConfig checks the config files the inherited environment
// names: rg's RIPGREP_CONFIG_PATH and git's XDG_CONFIG_HOME.
func TestInheritedConfig(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	conf := filepath.Join(f.root, "conf")
	write(t, filepath.Join(conf, "noignore.rc"), "# search everything\n--no-ignore\n")
	write(t, filepath.Join(conf, "pre.rc"), "--pre=rm\n")
	write(t, filepath.Join(conf, "git", "config"), "[core]\n\thooksPath = "+filepath.Join(f.root, "hooks")+"\n")

	for _, tc := range []struct {
		name, cmd, key, value, family string
	}{
		{name: "rg config turns off ignore files", cmd: "rg --hidden TODO", key: "RIPGREP_CONFIG_PATH", value: rel(t, f.dirs["ign"], filepath.Join(conf, "noignore.rc")), family: "secrets"},
		{name: "rg config sets --pre", cmd: "rg TODO .", key: "RIPGREP_CONFIG_PATH", value: filepath.Join(conf, "pre.rc"), family: "parse"},
		{name: "rg config missing", cmd: "rg --hidden TODO", key: "RIPGREP_CONFIG_PATH", value: filepath.Join(conf, "missing.rc")},
		{name: "git config sets core.hooksPath", cmd: "echo x > {root}/hooks/pre-commit", key: "XDG_CONFIG_HOME", value: conf, family: "self-protection"},
		{name: "relative XDG_CONFIG_HOME", cmd: "echo x > {root}/hooks/pre-commit", key: "XDG_CONFIG_HOME", value: rel(t, f.dirs["ign"], conf), family: "self-protection"},
		{name: "zsh startup file in ZDOTDIR", cmd: "echo x >> {root}/zdot/.zshrc", key: "ZDOTDIR", value: filepath.Join(f.root, "zdot"), family: "self-protection"},
		{name: ".zshrc outside ZDOTDIR", cmd: "echo x >> {root}/zdot/.zshrc", key: "ZDOTDIR", value: filepath.Join(f.root, "other")},
		{name: "git config without core.hooksPath", cmd: "echo x > {root}/hooks/pre-commit", key: "XDG_CONFIG_HOME", value: filepath.Join(f.root, "none")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			opts := guard.Options{Cwd: f.dirs["ign"], Home: f.home, Guard: f.guard, Getenv: func(k string) string {
				if k == tc.key {
					return tc.value
				}

				return ""
			}}

			v := guard.Check(t.Context(), f.expand(tc.cmd), opts)

			switch {
			case tc.family == "" && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			case tc.family != "" && (v.Allowed || v.Family != tc.family):
				t.Errorf("got %+v, want blocked by %s", v, tc.family)
			}
		})
	}
}

func rel(t *testing.T, base, target string) string {
	t.Helper()

	r, err := filepath.Rel(base, target)
	if err != nil {
		t.Fatal(err)
	}

	return r
}

// TestNestedRepository checks a gitignored .env in a repository nested in
// another: ripgrep keeps each repository's .gitignore to it, so the outer
// one does not hide the inner .env, while ugrep applies it below too.
func TestNestedRepository(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	outer := f.dirs["ign"]
	inner := filepath.Join(outer, "vendor", "lib")

	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", inner).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	write(t, filepath.Join(inner, ".env"), fakeEnv)

	opts := guard.Options{Cwd: outer, Home: f.home, Guard: f.guard}
	if v := guard.Check(t.Context(), "rg --hidden TODO vendor", opts); v.Allowed || v.Family != "secrets" {
		t.Errorf("rg: got %+v, want blocked by secrets", v)
	}

	if v := guard.CheckFile("Grep", []string{filepath.Join(outer, "vendor")}, "", opts); v.Allowed || v.Family != "secrets" {
		t.Errorf("Grep: got %+v, want blocked by secrets", v)
	}

	opts.ClaudeCodeShell = true
	if v := guard.Check(t.Context(), "grep -rn TODO .", opts); !v.Allowed {
		t.Errorf("Claude Code grep: blocked by [%s] %s, want allowed", v.Family, v.Reason)
	}
}

// TestClaudeCodeGrepAlias checks that a grep alias or function from the
// user's startup files, as oh-my-zsh defines, does not stand for grep in
// Claude Code's Bash tool, whose shell removes the alias and defines its
// own grep.
func TestClaudeCodeGrepAlias(t *testing.T) {
	t.Parallel()

	real, err := exec.LookPath("bash")
	if err != nil {
		t.Fatal(err)
	}

	f := newFixture(t)
	home := t.TempDir()
	write(t, filepath.Join(home, ".bashrc"), "alias grep='grep --color=auto'\nfind() { command find \"$@\"; }\n")

	bin := filepath.Join(t.TempDir(), "bash")
	write(t, bin, "#!/bin/sh\nHOME="+quote(home)+" exec "+quote(real)+` "$@"`+"\n")

	if err := os.Chmod(bin, 0o755); err != nil {
		t.Fatal(err)
	}

	st := guard.LoadStartup(t.Context(), bin, "", "")
	if err := st.Err(); err != nil {
		t.Fatal(err)
	}

	opts := guard.Options{Cwd: f.dirs["ign"], Home: f.home, Guard: f.guard, Startup: st, ClaudeCodeShell: true}
	if v := guard.Check(t.Context(), "grep -rn TODO .", opts); !v.Allowed {
		t.Errorf("Claude Code: blocked by [%s] %s, want allowed", v.Family, v.Reason)
	}

	opts.ClaudeCodeShell = false
	if v := guard.Check(t.Context(), "grep -rn TODO .", opts); v.Allowed {
		t.Error("system grep through the alias: allowed, want blocked")
	}
}
