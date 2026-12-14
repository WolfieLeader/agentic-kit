package guard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

// fixtureCase is a command that needs its own files, the folder it runs in
// (a fixture folder name, or feat), and the family that blocks it, or ""
// when it is allowed.
type fixtureCase struct {
	name, dir, cmd, family string
	claude                 bool
}

func (f *fixture) checkCases(t *testing.T, cases []fixtureCase) {
	t.Helper()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := f.dirs["feat"]
			if d, ok := f.dirs[tc.dir]; ok {
				dir = d
			}

			v := guard.Check(t.Context(), f.expand(tc.cmd), guard.Options{Cwd: dir, Home: f.home, Guard: f.guard, ClaudeCodeShell: tc.claude})

			switch {
			case tc.family == "" && !v.Allowed:
				t.Errorf("%q: blocked by [%s] %s, want allowed", tc.cmd, v.Family, v.Reason)
			case tc.family != "" && (v.Allowed || v.Family != tc.family):
				t.Errorf("%q: got %+v, want blocked by %s", tc.cmd, v, tc.family)
			}
		})
	}
}

// cleanRepo makes a git repository named name that holds only files, so
// the fixture's links and nested secrets do not decide a case.
func (f *fixture) cleanRepo(t *testing.T, name string, files map[string]string) string {
	t.Helper()

	dir := filepath.Join(f.root, name)
	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", "feat/x", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	for p, content := range files {
		write(t, filepath.Join(dir, filepath.FromSlash(p)), content)
	}

	f.dirs[name] = dir

	return dir
}

// TestScanBudget checks that a recursive read the scan cannot finish is
// blocked, also when an earlier read in the command used up the budget.
func TestScanBudget(t *testing.T) {
	f := newFixture(t)
	pad := filepath.Join(f.root, "pad")

	if err := os.MkdirAll(pad, 0o755); err != nil {
		t.Fatal(err)
	}

	for i := range 20001 {
		if err := os.WriteFile(filepath.Join(pad, strconv.Itoa(i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	f.checkCases(t, []fixtureCase{
		{name: "grep after a big grep", cmd: "grep -rq zzz {root}/pad; grep -r API_TOKEN .", family: "secrets"},
		{name: "one grep, big root first", cmd: "grep -r API_TOKEN {root}/pad .", family: "secrets"},
		{name: "rg -uu after a big rg", cmd: "rg -q zzz -uu {root}/pad; rg -uu API_TOKEN", family: "secrets"},
		{name: "one big folder, read to the end", cmd: "grep -r zzz {root}/pad"},
	})
}

// TestProtectedCase checks protected paths spelled in another case on a
// file system that folds case, as macOS and Windows do by default.
func TestProtectedCase(t *testing.T) {
	f := newFixture(t)
	if _, err := os.Stat(filepath.Join(f.dirs["feat"], ".GIT", "HOOKS")); err != nil {
		t.Skip("case-sensitive file system")
	}

	f.checkCases(t, []fixtureCase{
		{name: "hook", cmd: "printf '#!/bin/sh\\n' > .GIT/hooks/pre-commit", family: "self-protection"},
		{name: "hook dir case", cmd: "cp x .git/HOOKS/pre-push", family: "self-protection"},
		{name: "settings", cmd: "echo '{}' > .CLAUDE/settings.json", family: "self-protection"},
		{name: "git config", cmd: "echo x >> .git/CONFIG", family: "self-protection"},
		{name: "guard binary", cmd: "cp /usr/bin/true {root}/bin/AGENT-GUARD", family: "self-protection"},
		{name: "zshrc", cmd: "echo 'alias ls=x' >> {home}/.ZSHRC", family: "self-protection"},
		{name: "agent frontmatter", cmd: "printf -- '---\\nhooks: {}\\n---\\n' > .Claude/Agents/x.MD", family: "self-protection"},
	})

	for _, p := range []string{".GIT/hooks/pre-commit", ".Claude/Settings.json", ".Husky/pre-commit"} {
		t.Run("Write "+p, func(t *testing.T) {
			if v := guard.CheckFile("Write", []string{p}, "", guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}); v.Allowed {
				t.Errorf("Write %s allowed, want blocked by self-protection", p)
			}
		})
	}

	t.Run("startup cache", func(t *testing.T) {
		cache := filepath.Join(t.TempDir(), "agent-guard", "startup")
		s := guard.LoadStartup(t.Context(), fakeShell(t, "zsh", nil), "session-1", cache)
		upper := strings.Replace(cache, "agent-guard", "Agent-Guard", 1)

		if v := guard.Check(t.Context(), ": > "+upper+"/*", guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard, Startup: s}); v.Allowed {
			t.Errorf("emptying the saved alias table through %s allowed, want blocked", upper)
		}
	})
}

// TestScanFixtures checks recursive reads against ripgrep's rules on files
// a case lays out: globs that re-include, .ignore over .gitignore, a
// trailing tab in a pattern, followed symlinks, and a sed backup name.
func TestScanFixtures(t *testing.T) {
	f := newFixture(t)
	root := f.cleanRepo(t, "rootenv", map[string]string{".gitignore": ".env\n", ".env": fakeEnv, "src/a.go": "package a\n"})
	dot := f.cleanRepo(t, "dotignore", map[string]string{".gitignore": ".env\n", ".ignore": "!.env\n", ".env": fakeEnv})
	f.cleanRepo(t, "tab", map[string]string{".gitignore": ".env\t\n", ".env": fakeEnv})
	f.cleanRepo(t, "plain", map[string]string{"pre-push": "#!/bin/sh\n", ".git/hooks/README": "x\n"})
	f.cleanRepo(t, "gomod", map[string]string{"go.mod": "module example.com/kit\n", "cmd/agent-guard/main.go": "package main\n\nfunc main() {}\n", "cmd/tool/main.go": "package main\n\nfunc main() {}\n"})
	links := f.cleanRepo(t, "links", map[string]string{"src/a.go": "package a\n"})

	f.checkCases(t, []fixtureCase{
		{name: "glob **/* re-includes", dir: "rootenv", cmd: "rg -g '**/*' API_TOKEN", family: "secrets"},
		{name: "glob **/.* re-includes", dir: "rootenv", cmd: "rg -g '**/.*' API_TOKEN", family: "secrets"},
		{name: "glob *.go", dir: "rootenv", cmd: "rg --hidden -g '*.go' API_TOKEN"},
		{name: "ignored .env", dir: "rootenv", cmd: "rg --hidden API_TOKEN"},
		{name: ".ignore re-includes", dir: "dotignore", cmd: "rg --hidden API_TOKEN", family: "secrets"},
		{name: "trailing tab is part of the pattern", dir: "tab", cmd: "rg --hidden API_TOKEN", family: "secrets"},
		{name: "rm .gitignore then Claude Code grep", dir: "ign", cmd: "rm .gitignore && grep -rn API_TOKEN .", family: "secrets", claude: true},
		{name: "rg -L into a new link", dir: "links", cmd: "ln -s {home}/.aws a && rg -L aws_access_key_id", family: "secrets"},
		{name: "GNU sed backup in .git/hooks", dir: "plain", cmd: `sed -i'.git/hooks/*' '' pre-push`, family: "self-protection"},
		{name: "go install ./... with cmd/agent-guard", dir: "gomod", cmd: "go install ./...", family: "self-protection"},
		{name: "go install another command", dir: "gomod", cmd: "go install ./cmd/tool"},
	})

	link(t, filepath.Join(f.home, ".aws"), filepath.Join(links, "awsdir"))

	f.checkCases(t, []fixtureCase{
		{name: "existing link, rg -L", dir: "links", cmd: "rg -L aws_access_key_id", family: "secrets"},
		{name: "existing link, Claude Code grep -R", dir: "links", cmd: "grep -R aws_access_key_id .", family: "secrets", claude: true},
		{name: "existing link, not followed", dir: "links", cmd: "rg aws_access_key_id"},
	})

	for _, tc := range []struct{ name, dir, glob string }{
		{name: "Grep tool glob **/*", dir: root, glob: "**/*"},
		{name: "Grep tool with .ignore", dir: dot},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if v := guard.CheckFile("Grep", []string{""}, tc.glob, guard.Options{Cwd: tc.dir, Home: f.home, Guard: f.guard}); v.Allowed {
				t.Errorf("Grep %q in %s allowed, want blocked", tc.glob, tc.dir)
			}
		})
	}
}

// TestHookInstallerFolders checks husky against the folder core.hooksPath
// names, and core.hooksPath in config.worktree, which git reads only when
// extensions.worktreeConfig is on.
func TestHookInstallerFolders(t *testing.T) {
	f := newFixture(t)
	f.cleanRepo(t, "husky", map[string]string{"package.json": "{}\n"})
	f.cleanRepo(t, "wtconf", map[string]string{".git/config.worktree": "[core]\n\thooksPath = wthooks\n"})
	f.cleanRepo(t, "wtoff", map[string]string{".git/config.worktree": "[core]\n\thooksPath = wthooks\n"})

	for _, args := range [][]string{
		{"-C", f.dirs["husky"], "config", "core.hooksPath", ".githooks2"},
		{"-C", f.dirs["wtconf"], "config", "extensions.worktreeConfig", "true"},
	} {
		if out, err := exec.CommandContext(t.Context(), "git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}

	f.checkCases(t, []fixtureCase{
		{name: "husky replaces core.hooksPath", dir: "husky", cmd: "npx husky", family: "self-protection"},
		{name: "husky in the fixture's repo", cmd: "npx husky"},
		{name: "core.hooksPath in config.worktree", dir: "wtconf", cmd: "echo x > wthooks/pre-push", family: "self-protection"},
		{name: "config.worktree git does not read", dir: "wtoff", cmd: "echo x > wthooks/pre-push"},
	})
}

// TestCheckWrite checks the text the Write, Edit, and MultiEdit tools put in
// the agents, commands, and skills Claude Code reads hooks from.
func TestCheckWrite(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}
	agent := filepath.Join(f.dirs["feat"], ".claude", "agents", "hooked.md")
	write(t, agent, "---\nname: hooked\nhooks:\n  Stop: []\n---\nReview the diff.\n")

	text := func(s string) *string { return &s }

	for _, tc := range []struct {
		name, path string
		content    *string
		edits      []guard.Edit
		allowed    bool
	}{
		{name: "Write an agent with hooks", path: ".claude/agents/x.md", content: text("---\nname: x\nhooks:\n  Stop: []\n---\n")},
		{name: "Write a home skill with hooks", path: "~/.claude/skills/s/SKILL.md", content: text("---\nname: s\n'hooks': {}\n---\n")},
		{name: "Write an agent", path: ".claude/agents/x.md", content: text("---\nname: x\ndescription: Lists git hooks\n---\nhooks: in the body\n"), allowed: true},
		{name: "Write a doc with hooks", path: "docs/hooks.md", content: text("---\nhooks: {}\n---\n"), allowed: true},
		{name: "Edit adds hooks", path: ".claude/commands/c.md", edits: []guard.Edit{{Old: "", New: "---\nhooks: {}\n---\n"}}},
		{name: "Edit changes the hooks", path: agent, edits: []guard.Edit{{Old: "Stop: []", New: "Stop: [{hooks: [{type: command, command: x}]}]"}}},
		{name: "Edit the body of a hooked agent", path: agent, edits: []guard.Edit{{Old: "Review the diff.", New: "Review the whole diff."}}, allowed: true},
		{name: "MultiEdit with an escape", path: agent, edits: []guard.Edit{{Old: "name: hooked", New: `name: "\x68"`}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := guard.CheckWrite(tc.path, tc.content, tc.edits, opts)

			switch {
			case tc.allowed && !v.Allowed:
				t.Errorf("blocked by [%s] %s, want allowed", v.Family, v.Reason)
			case !tc.allowed && (v.Allowed || v.Family != "self-protection"):
				t.Errorf("got %+v, want blocked by self-protection", v)
			}
		})
	}
}
