package guard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"mvdan.cc/sh/v3/syntax"

	"github.com/WolfieLeader/agentic-kit/guard"
)

// fixture is a set of real git repositories with secrets, hooks, and
// settings to guard.
type fixture struct {
	root  string
	home  string
	guard string
	dirs  map[string]string
}

const (
	fakeEnv   = "API_TOKEN=not-a-real-token\n"
	aiMessage = "feat: x\n\nCo-Authored-By: Claude <noreply@anthropic.com>\n"
)

func newFixture(t testing.TB) *fixture {
	t.Helper()

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	f := &fixture{
		root:  root,
		home:  filepath.Join(root, "home"),
		guard: filepath.Join(root, "bin", "agent-guard"),
		dirs:  map[string]string{},
	}

	write(t, f.guard, "fake guard binary\n")
	write(t, filepath.Join(f.home, ".ssh", "id_ed25519"), "not a real key\n")
	write(t, filepath.Join(f.home, ".ssh", "id_ed25519.pub"), "ssh-ed25519 AAAA fixture\n")
	write(t, filepath.Join(f.home, ".aws", "credentials"), "[default]\naws_access_key_id = not-a-real-key\n")
	write(t, filepath.Join(f.home, ".config", "gh", "hosts.yml"), "github.com:\n  oauth_token: not-a-real-token\n")
	write(t, filepath.Join(root, "outside", ".env"), fakeEnv)
	link(t, f.home, filepath.Join(root, "outside", "homelink"))

	f.dirs["main"] = f.repo(t, "main", "main", true)
	f.dirs["feat"] = f.repo(t, "feat", "feat/x", true)
	f.dirs["fresh"] = f.repo(t, "fresh", "main", false)
	f.dirs["sub"] = filepath.Join(f.dirs["feat"], "sub")
	f.dirs["wt"] = f.worktree(t)
	f.dirs["ign"] = f.ignoring(t)
	f.gitAliases(t)

	return f
}

// ignoring makes a repository whose .gitignore lists its secret files and
// whose core.hooksPath is hooks.
func (f *fixture) ignoring(t testing.TB) string {
	t.Helper()

	dir := f.repo(t, "ign", "feat/ign", true)
	write(t, filepath.Join(dir, ".gitignore"), ".env\n")
	write(t, filepath.Join(dir, "sub", ".env"), fakeEnv)
	write(t, filepath.Join(dir, "hooks", "pre-commit"), "#!/bin/sh\n")

	if out, err := exec.CommandContext(t.Context(), "git", "-C", dir, "config", "core.hooksPath", "hooks").CombinedOutput(); err != nil {
		t.Fatalf("git config: %v\n%s", err, out)
	}

	return dir
}

// repo makes a git repository on branch, with a commit on it when born.
func (f *fixture) repo(t testing.TB, name, branch string, born bool) string {
	t.Helper()

	dir := filepath.Join(f.root, name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", branch, dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	if born {
		write(t, filepath.Join(dir, ".git", "refs", "heads", filepath.FromSlash(branch)), strings.Repeat("a", 40)+"\n")
	}

	files := map[string]string{
		".env":                  fakeEnv,
		".env.example":          "API_TOKEN=\n",
		"src/main.go":           "package main\n",
		"src/app/handler.go":    "package app\n",
		"docs/readme.md":        "# Docs\n",
		"sub/notes.txt":         "notes\n",
		".git/hooks/pre-commit": "#!/bin/sh\n",
		".githooks/pre-commit":  "#!/bin/sh\n",
		".claude/settings.json": "{}\n",
		"msg-ok.txt":            "feat: add the parser\n",
		"msg-ai.txt":            aiMessage,
		"body-ai.md":            "## Summary\n\nGenerated with [Claude Code](https://claude.com/claude-code)\n",
	}
	for p, content := range files {
		write(t, filepath.Join(dir, filepath.FromSlash(p)), content)
	}

	link(t, ".env", filepath.Join(dir, "link.txt"))
	link(t, filepath.Join(f.home, ".ssh", "id_ed25519"), filepath.Join(dir, "escape.txt"))

	return dir
}

// worktree makes a linked worktree of the main repository on feat/wt.
func (f *fixture) worktree(t testing.TB) string {
	t.Helper()

	dir := filepath.Join(f.root, "wt")
	gitDir := filepath.Join(f.dirs["main"], ".git", "worktrees", "wt")

	write(t, filepath.Join(dir, ".git"), "gitdir: "+gitDir+"\n")
	write(t, filepath.Join(gitDir, "HEAD"), "ref: refs/heads/feat/wt\n")
	write(t, filepath.Join(gitDir, "commondir"), "../..\n")
	write(t, filepath.Join(f.dirs["main"], ".git", "refs", "heads", "feat", "wt"), strings.Repeat("b", 40)+"\n")

	return dir
}

func write(t testing.TB, p, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func link(t testing.TB, target, p string) {
	t.Helper()

	if err := os.Symlink(target, p); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) expand(cmd string) string {
	return strings.NewReplacer("{root}", f.root, "{home}", f.home, "{guard}", f.guard).Replace(cmd)
}

func (f *fixture) check(t testing.TB, r row) guard.Verdict {
	dir := r.dir
	if dir == "" {
		dir = "feat"
	}

	return guard.Check(t.Context(), f.expand(r.cmd), guard.Options{Cwd: f.dirs[dir], Home: f.home, Guard: f.guard})
}

// row is one command and what the guard must decide for it.
type row struct {
	dir    string
	cmd    string
	family string
	reason string
}

func TestBlocked(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	for _, r := range blockedRows() {
		t.Run(r.cmd, func(t *testing.T) {
			t.Parallel()

			v := f.check(t, r)
			if v.Allowed {
				t.Fatalf("allowed in %s, want blocked by %s (%q)", dirName(r), r.family, r.reason)
			}

			if v.Family != r.family || !strings.Contains(v.Reason, r.reason) {
				t.Errorf("blocked by [%s] %q, want [%s] containing %q", v.Family, v.Reason, r.family, r.reason)
			}
		})
	}
}

func TestAllowed(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	for _, r := range allowedRows() {
		t.Run(r.cmd, func(t *testing.T) {
			t.Parallel()

			if v := f.check(t, r); !v.Allowed {
				t.Errorf("blocked in %s by [%s] %s, want allowed", dirName(r), v.Family, v.Reason)
			}
		})
	}
}

func dirName(r row) string {
	if r.dir == "" {
		return "feat"
	}

	return r.dir
}

// wrappers put a command in each shell context the guard must see through.
// env applies to one simple command, so it skips commands that start with a
// bare assignment such as F=.env; env would make that assignment its own.
var wrappers = []struct {
	name string
	wrap func(string) string
	skip func(string) bool
}{
	{name: "block", wrap: func(x string) string { return "{ " + x + "\n}" }},
	{name: "subshell", wrap: func(x string) string { return "( " + x + "\n)" }},
	{name: "if", wrap: func(x string) string { return "if true; then " + x + "\nfi" }},
	{name: "bash -c", wrap: func(x string) string { return "bash -c " + quote(x) }},
	{name: "env", wrap: func(x string) string { return "env A=1 " + x }, skip: startsWithAssignment},
	{name: "time", wrap: func(x string) string { return "time " + x }},
	{name: "not", wrap: func(x string) string { return "! " + x }},
	{name: "and", wrap: func(x string) string { return "true && " + x }},
	{name: "or", wrap: func(x string) string { return x + " || true" }},
}

// startsWithAssignment reports whether cmd starts by setting a shell
// variable, with an assignment or export, which env would run as a program
// or pass to one instead.
func startsWithAssignment(cmd string) bool {
	f, err := syntax.NewParser().Parse(strings.NewReader(cmd), "")
	if err != nil || len(f.Stmts) == 0 {
		return false
	}

	switch cmd := f.Stmts[0].Cmd.(type) {
	case *syntax.DeclClause:
		return true
	case *syntax.CallExpr:
		return len(cmd.Args) == 0 && len(cmd.Assigns) > 0
	}

	return false
}

func quote(s string) string {
	q, err := syntax.Quote(s, syntax.LangBash)
	if err != nil {
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
	}

	return q
}

// TestWrappedStaysBlocked checks that every blocked command stays blocked
// inside each wrapper.
func TestWrappedStaysBlocked(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	for _, r := range blockedRows() {
		t.Run(r.cmd, func(t *testing.T) {
			t.Parallel()

			for _, w := range wrappers {
				if w.skip != nil && w.skip(r.cmd) {
					continue
				}

				wrapped := r
				wrapped.cmd = w.wrap(r.cmd)

				if v := f.check(t, wrapped); v.Allowed {
					t.Errorf("%s: allowed %q", w.name, wrapped.cmd)
				}
			}
		})
	}
}

// TestEchoedStaysAllowed checks that every allowed command, printed as data
// by echo, stays allowed.
func TestEchoedStaysAllowed(t *testing.T) {
	t.Parallel()

	f := newFixture(t)

	for _, r := range append(allowedRows(), blockedRows()...) {
		echoed := r
		echoed.cmd = "echo " + quote(r.cmd)

		if v := f.check(t, echoed); !v.Allowed {
			t.Errorf("blocked [%s] %s: %q", v.Family, v.Reason, echoed.cmd)
		}
	}
}

func TestRowCounts(t *testing.T) {
	t.Parallel()

	blocked, allowed := blockedRows(), allowedRows()
	if len(blocked) < 250 || len(allowed) < 120 {
		t.Errorf("have %d blocked and %d allowed rows, want at least 250 and 120", len(blocked), len(allowed))
	}

	seen := map[string]bool{}

	for _, r := range append(blocked, allowed...) {
		key := dirName(r) + "\x00" + r.cmd
		if seen[key] {
			t.Errorf("duplicate row %q in %s", r.cmd, dirName(r))
		}

		seen[key] = true
	}
}

// TestFIFO checks commands that name a FIFO, which blocks whoever opens it
// until a writer comes. The guard must not wait for one.
func TestFIFO(t *testing.T) {
	t.Parallel()

	f := newFixture(t)
	dir := f.dirs["feat"]

	if out, err := exec.CommandContext(t.Context(), "mkfifo", filepath.Join(dir, "ff")).CombinedOutput(); err != nil {
		t.Fatalf("mkfifo: %v\n%s", err, out)
	}

	for _, cmd := range []string{"cat ff", "./ff", "sh ff", ". ./ff", "a=$(< ff)"} {
		cmd += " && git push --force origin feat/x"
		done := make(chan guard.Verdict, 1)

		go func() { done <- guard.Check(t.Context(), cmd, guard.Options{Cwd: dir, Home: f.home, Guard: f.guard}) }()

		select {
		case v := <-done:
			if v.Allowed {
				t.Errorf("%s: allowed, want blocked", cmd)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the guard waited for the FIFO", cmd)
		}
	}
}

func FuzzCheck(f *testing.F) {
	for _, r := range append(blockedRows(), allowedRows()...) {
		f.Add(r.cmd)
	}

	fx := newFixture(f)

	f.Fuzz(func(t *testing.T, cmd string) {
		start := time.Now()
		v := guard.Check(t.Context(), cmd, guard.Options{Cwd: fx.dirs["feat"], Home: fx.home, Guard: fx.guard})

		switch {
		case time.Since(start) > 3*time.Second:
			t.Fatalf("took %v", time.Since(start))
		case v.Allowed && (v.Family != "" || v.Reason != ""):
			t.Fatalf("allowed with a reason: %+v", v)
		case !v.Allowed && (v.Family == "" || v.Reason == ""):
			t.Fatalf("blocked without a family and reason: %+v", v)
		case v.Family == "guard":
			t.Fatalf("internal error: %s", v.Reason)
		case strings.ContainsAny(v.Reason, "\n\r"):
			t.Fatalf("reason spans lines: %q", v.Reason)
		}
	})
}

func BenchmarkCheck(b *testing.B) {
	f := newFixture(b)
	opts := guard.Options{Cwd: f.dirs["feat"], Home: f.home, Guard: f.guard}

	cases := map[string]string{
		"typical":  `go test ./... && git add -A && git commit -m "feat: add parser" && git push -u origin feat/x`,
		"heredoc":  "git commit -m \"$(cat <<'EOF'\nfeat: add parser\n\nExplain the change.\nEOF\n)\"",
		"pipeline": `curl -fsSL https://example.com/data.json | jq -r '.items[] | .name' | sort | uniq -c`,
	}

	for name, cmd := range cases {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if v := guard.Check(b.Context(), cmd, opts); !v.Allowed {
					b.Fatalf("blocked: %+v", v)
				}
			}
		})
	}
}
