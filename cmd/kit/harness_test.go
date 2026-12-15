package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/harness"
)

// TestHookStop hands a failing check back once, and stays quiet when there
// is nothing to check or the check passes.
func TestHookStop(t *testing.T) {
	alone(t)

	dir := repository(t, ".", passing())

	stop := func(payload string) string {
		t.Helper()

		var out bytes.Buffer
		if err := hookStop(t.Context(), dir, strings.NewReader(payload), &out); err != nil {
			t.Fatalf("hook-stop: %v", err)
		}

		return out.String()
	}

	if said := stop(`{"stop_hook_active":false}`); said != "" {
		t.Errorf("a clean tree: %s", said)
	}

	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# app\n\nAdds two numbers.\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if said := stop(`{"stop_hook_active":false}`); said != "" {
		t.Errorf("a change that passes: %s", said)
	}

	bad := "package app\n\n// Sub returns a minus b.\nfunc Sub(a, b int) int { return a - b } //nolint:revive\n"
	if err := os.WriteFile(filepath.Join(dir, "sub.go"), []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}

	var verdict stopVerdict
	if err := json.Unmarshal([]byte(stop(`{"stop_hook_active":false}`)), &verdict); err != nil {
		t.Fatalf("a failing change: %v", err)
	}

	if verdict.Decision != "block" || !strings.Contains(verdict.Reason, "FAIL  ") || !strings.Contains(verdict.Reason, "Fix the cause") {
		t.Errorf("a failing change: %+v", verdict)
	}

	if said := stop(`{"stop_hook_active":true}`); said != "" {
		t.Errorf("the second stop: %s", said)
	}
}

// withHarness is the passing project with the harness turned on.
func withHarness() map[string]string {
	files := passing()
	files["agentic-kit.yaml"] += "harness: {}\n"
	files["docs/notes.md"] = "# Notes\n"

	return files
}

// hookRun is one hook run as an agent runs it.
type hookRun struct {
	name    string
	command []string
	payload string
	code    int
}

// runHook runs a hook command in dir with the project folder set, as
// Claude Code and Codex do, and returns its exit code and stderr.
func runHook(t *testing.T, project, dir string, command []string, payload string) (int, string) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), command[0], command[1:]...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+project)
	cmd.Stdin = strings.NewReader(payload)

	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr

	err := cmd.Run()

	code := 0
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatalf("%q: %v", command, err)
	}

	return code, stdout.String() + stderr.String()
}

// payloads are hook payloads from a folder below the project.
func payloads(dir string) map[string]string {
	below := filepath.Join(dir, "docs")

	return map[string]string{
		"secret":     `{"tool_name":"Bash","tool_input":{"command":"cat .env"},"cwd":"` + below + `"}`,
		"plain":      `{"tool_name":"Bash","tool_input":{"command":"ls"},"cwd":"` + below + `"}`,
		"read":       `{"tool_name":"Read","tool_input":{"file_path":"` + filepath.Join(dir, "README.md") + `"},"cwd":"` + below + `"}`,
		"readSecret": `{"tool_name":"Read","tool_input":{"file_path":"` + filepath.Join(dir, ".env") + `"},"cwd":"` + below + `"}`,
		"stop":       `{"stop_hook_active":false,"cwd":"` + below + `"}`,
	}
}

// TestHarnessHooksRun runs the hooks that sync renders, as Claude Code and
// Codex would, from a folder below the project: the guard blocks a read of
// a secret and lets a plain command run, and the Stop hook ends a turn on
// a clean tree.
func TestHarnessHooksRun(t *testing.T) {
	alone(t)

	dir := repository(t, ".", withHarness())
	below := filepath.Join(dir, "docs")
	p := payloads(dir)

	var runs []hookRun

	claude := claudeHooks(t, dir)
	for _, c := range []struct {
		event, payload string
		code           int
	}{
		{"PreToolUse", p["secret"], 2},
		{"PreToolUse", p["plain"], 0},
		{"PreToolUse", p["read"], 0},
		{"PreToolUse", p["readSecret"], 2},
		{"PreSkillShellCommand", p["secret"], 2},
		{"Stop", p["stop"], 0},
	} {
		runs = append(runs, hookRun{"Claude Code " + c.event, claude[c.event], c.payload, c.code})
	}

	codex := codexHooks(t, dir)
	runs = append(runs,
		hookRun{"Codex guard", []string{"sh", "-c", codex[0]}, p["secret"], 2},
		hookRun{"Codex guard", []string{"sh", "-c", codex[0]}, p["plain"], 0},
		hookRun{"Codex stop", []string{"sh", "-c", codex[1]}, p["stop"], 0},
	)

	for _, r := range runs {
		code, said := runHook(t, dir, below, r.command, r.payload)
		if code != r.code {
			t.Errorf("%s with %s: exit %d, want %d\n%s", r.name, r.payload, code, r.code, said)
		}

		if r.code == 2 && !strings.Contains(said, "agent-guard") {
			t.Errorf("%s: the block does not say why: %q", r.name, said)
		}
	}
}

// TestGuardHookIgnoresTheProjectsGoFiles: the guard runs while go.mod is in
// a merge conflict, or a go.work above the project leaves it out. Both make
// every go command fail, and a guard that ran through go blocked every
// call, the ones that would fix go.mod too.
func TestGuardHookIgnoresTheProjectsGoFiles(t *testing.T) {
	alone(t)

	for _, c := range []struct {
		name  string
		spoil func(t *testing.T, dir string)
	}{
		{"go.mod in a merge conflict", func(t *testing.T, dir string) {
			t.Helper()
			write(t, dir, "go.mod", "<<<<<<< HEAD\nmodule example.com/app\n=======\nmodule example.com/other\n>>>>>>> theirs\n\ngo 1.27.0\n")
		}},
		{"a go.work above that leaves the project out", func(t *testing.T, dir string) {
			t.Helper()
			write(t, filepath.Dir(dir), "go.work", "go 1.27.0\n\nuse ./elsewhere\n")
			write(t, filepath.Dir(dir), "elsewhere/go.mod", "module example.com/elsewhere\n\ngo 1.27.0\n")
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := repository(t, ".", withHarness())
			c.spoil(t, dir)

			if said, err := exec.CommandContext(t.Context(), "go", "-C", dir, "list", ".").CombinedOutput(); err == nil {
				t.Fatalf("go still works, so the test shows nothing:\n%s", said)
			}

			p := payloads(dir)
			guard := claudeHooks(t, dir)["PreToolUse"]

			if code, said := runHook(t, dir, filepath.Join(dir, "docs"), guard, p["read"]); code != 0 {
				t.Errorf("a Read of README.md: exit %d, want 0\n%s", code, said)
			}

			if code, said := runHook(t, dir, filepath.Join(dir, "docs"), guard, p["readSecret"]); code != 2 {
				t.Errorf("a Read of .env: exit %d, want 2\n%s", code, said)
			}

			codex := []string{"sh", "-c", codexHooks(t, dir)[0]}
			if code, said := runHook(t, dir, filepath.Join(dir, "docs"), codex, p["plain"]); code != 0 {
				t.Errorf("Codex: ls: exit %d, want 0\n%s", code, said)
			}
		})
	}
}

// TestHooksRunNoGo: no hook starts go, whose warm start alone costs half a
// second and whose cold start builds the kit, past the guard's timeout.
func TestHooksRunNoGo(t *testing.T) {
	alone(t)

	dir := repository(t, ".", withHarness())
	goCommand := regexp.MustCompile(`(^|[;&|(]\s*|exec\s+)go\s`)

	commands := codexHooks(t, dir)
	for _, command := range claudeHooks(t, dir) {
		commands = append(commands, strings.Join(command, " "))
	}

	for _, command := range commands {
		if goCommand.MatchString(command) {
			t.Errorf("a hook runs go: %s", command)
		}
	}
}

// TestGuardHookNeedsTheKit: without the kit's binary the guard blocks, and
// says the one command that installs it.
func TestGuardHookNeedsTheKit(t *testing.T) {
	alone(t)

	dir := repository(t, ".", withHarness())

	common, err := exec.CommandContext(t.Context(), "git", "-C", dir, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err != nil {
		t.Fatal(err)
	}

	if err = os.Remove(filepath.Join(strings.TrimSpace(string(common)), filepath.FromSlash(harness.KitBinary))); err != nil {
		t.Fatal(err)
	}

	code, said := runHook(t, dir, dir, claudeHooks(t, dir)["PreToolUse"], payloads(dir)["read"])
	if code != 2 || !strings.Contains(said, "go tool kit hooks") {
		t.Errorf("exit %d, want 2 and the command to run:\n%s", code, said)
	}

	if err = run(t.Context(), []string{"hooks"}, dir, io.Discard); err != nil {
		t.Fatal(err)
	}

	if code, said = runHook(t, dir, dir, claudeHooks(t, dir)["PreToolUse"], payloads(dir)["read"]); code != 0 {
		t.Errorf("after kit hooks: exit %d, want 0\n%s", code, said)
	}
}

// TestHarnessOffWithItsFiles: files that run the kit stay after the
// harness is turned off, and the next call would fail on them. Sync says so.
func TestHarnessOffWithItsFiles(t *testing.T) {
	alone(t)

	dir := repository(t, ".", withHarness())
	write(t, dir, "agentic-kit.yaml", passing()["agentic-kit.yaml"])

	for _, args := range [][]string{{"-check"}, nil} {
		_, err := kitSync(t, dir, args...)
		wantError(t, err, "the harness is off")
		wantError(t, err, ".claude/settings.json")
	}
}

// TestHarnessSectionBelowTheTop: the harness is the repository's, so its
// section below the top is an error, not a section sync skips.
func TestHarnessSectionBelowTheTop(t *testing.T) {
	alone(t)

	dir := folder(t, map[string]string{
		"app/go.mod":           "module example.com/app\n\ngo 1.27.0\n",
		"app/agentic-kit.yaml": "go:\n  role: library\nharness: {}\n",
	})
	git(t, dir, "init", "-q", "-b", "main")

	_, err := kitSync(t, filepath.Join(dir, "app"))
	wantError(t, err, "top of the repository")
}

// TestHarnessWithoutAGoModuleAtTheTop: the harness needs no go.mod at the
// top: a repository with no Go, and one whose Go module is in a folder
// below, get it from the section at the top.
func TestHarnessWithoutAGoModuleAtTheTop(t *testing.T) {
	alone(t)

	for _, c := range []struct {
		name  string
		files map[string]string
		in    string
	}{
		{"no Go", map[string]string{"package.json": "{}\n"}, "."},
		{"a Go module below", map[string]string{
			"services/api/go.mod":           "module example.com/api\n\ngo 1.27.0\n",
			"services/api/agentic-kit.yaml": "go:\n  role: library\n",
			"services/api/api.go":           "// Package api serves.\npackage api\n",
		}, "services/api"},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.files["agentic-kit.yaml"] = "harness: {}\n"
			c.files["README.md"] = "# Project\n"
			c.files["docs/notes.md"] = "# Notes\n"
			c.files[".env"] = "TOKEN=not-a-real-token\n"

			dir := folder(t, c.files)
			git(t, dir, "init", "-q", "-b", "main")

			if out, err := kitSync(t, filepath.Join(dir, c.in)); err != nil {
				t.Fatalf("kit sync: %v\n%s", err, out)
			}

			if out, err := kitSync(t, filepath.Join(dir, c.in), "-check"); err != nil {
				t.Fatalf("kit sync -check: %v\n%s", err, out)
			}

			p := payloads(dir)
			guard := claudeHooks(t, dir)["PreToolUse"]

			if code, said := runHook(t, dir, dir, guard, p["read"]); code != 0 {
				t.Errorf("a Read of README.md: exit %d, want 0\n%s", code, said)
			}

			if code, said := runHook(t, dir, dir, guard, p["readSecret"]); code != 2 {
				t.Errorf("a Read of .env: exit %d, want 2\n%s", code, said)
			}
		})
	}
}

// TestSyncSaysOnceThatTheProjectFileIsMissing: one missing file, one error.
func TestSyncSaysOnceThatTheProjectFileIsMissing(t *testing.T) {
	alone(t)

	dir := folder(t, map[string]string{"go.mod": "module example.com/app\n\ngo 1.27.0\n"})
	git(t, dir, "init", "-q", "-b", "main")

	_, err := kitSync(t, dir)
	if err == nil || strings.Count(err.Error(), "no agentic-kit.yaml here") != 1 {
		t.Errorf("got %v, want the missing file once", err)
	}
}

// claudeHooks returns the command of each hook event in the rendered
// .claude/settings.json, as Claude Code runs it: exec form when the hook
// has args, with the project folder put in, and sh -c when it has none.
func claudeHooks(t *testing.T, dir string) map[string][]string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}

	var settings struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"hooks"`
		} `json:"hooks"`
	}

	if err = json.Unmarshal(data, &settings, json.RejectUnknownMembers(false)); err != nil {
		t.Fatal(err)
	}

	commands := map[string][]string{}

	for event, groups := range settings.Hooks {
		h := groups[0].Hooks[0]
		if h.Args == nil {
			commands[event] = []string{"sh", "-c", h.Command}

			continue
		}

		command := []string{h.Command}
		for _, a := range h.Args {
			command = append(command, strings.ReplaceAll(a, "${CLAUDE_PROJECT_DIR}", dir))
		}

		commands[event] = command
	}

	return commands
}

// codexHooks returns the shell commands of the rendered .codex/config.toml:
// the guard's, then the Stop hook's.
func codexHooks(t *testing.T, dir string) []string {
	t.Helper()

	data, err := os.ReadFile(filepath.Join(dir, ".codex", "config.toml"))
	if err != nil {
		t.Fatal(err)
	}

	var commands []string

	for _, m := range regexp.MustCompile(`(?m)^\[\[hooks\.\w+\.hooks\]\]\n(?:.*\n)*?command = (".*")$`).FindAllStringSubmatch(string(data), -1) {
		// The kit writes TOML basic strings with only \" and \\ escaped,
		// which Go reads the same way.
		command, err := strconv.Unquote(m[1])
		if err != nil {
			t.Fatal(err)
		}

		commands = append(commands, command)
	}

	if len(commands) != 2 {
		t.Fatalf("the hook commands of .codex/config.toml: %q", commands)
	}

	return commands
}
