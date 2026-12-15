package main

import (
	"bytes"
	"encoding/json/v2"
	"errors"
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

// fakeGo is a go command that runs `go -C <dir> tool <name> <args>` as the
// tool built into bin, so a test runs the hooks as rendered without the
// network go tool would need for the kit's module.
const fakeGo = `#!/bin/sh
[ "$1" = -C ] && [ "$3" = tool ] || { echo "fake go: $*" >&2; exit 90; }
cd "$2" || exit 91
name=$4
shift 4
exec "$KIT_BIN/$name" "$@"
`

// TestHarnessHooksRun runs the hooks that sync renders, as Claude Code and
// Codex would, from a folder below the project: the guard blocks a read of
// a secret and lets a plain command run, and the Stop hook ends a turn on
// a clean tree.
func TestHarnessHooksRun(t *testing.T) {
	alone(t)

	files := passing()
	files["go.mod"] += "\ntool (\n\t" + strings.Join(harness.Tools, "\n\t") + "\n)\n"
	files["docs/notes.md"] = "# Notes\n"
	dir := repository(t, ".", files)

	bin := t.TempDir()
	for _, pkg := range []string{"./", "../../guard/cmd/agent-guard"} {
		build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, pkg)
		if said, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build %s: %v\n%s", pkg, err, said)
		}
	}

	fake := t.TempDir()
	if err := os.WriteFile(filepath.Join(fake, "go"), []byte(fakeGo), 0o755); err != nil {
		t.Fatal(err)
	}

	env := append(os.Environ(), "PATH="+fake+string(os.PathListSeparator)+os.Getenv("PATH"), "KIT_BIN="+bin)
	below := filepath.Join(dir, "docs")

	type hookRun struct {
		name    string
		command []string
		payload string
		code    int
	}

	secret := `{"tool_name":"Bash","tool_input":{"command":"cat .env"},"cwd":"` + below + `"}`
	plain := `{"tool_name":"Bash","tool_input":{"command":"ls"},"cwd":"` + below + `"}`
	read := `{"tool_name":"Read","tool_input":{"file_path":"` + filepath.Join(dir, ".env") + `"},"cwd":"` + below + `"}`
	stop := `{"stop_hook_active":false,"cwd":"` + below + `"}`

	var runs []hookRun

	claude := claudeHooks(t, dir)
	for _, c := range []struct {
		event, payload string
		code           int
	}{
		{"PreToolUse", secret, 2},
		{"PreToolUse", plain, 0},
		{"PreToolUse", read, 2},
		{"PreSkillShellCommand", secret, 2},
		{"Stop", stop, 0},
	} {
		runs = append(runs, hookRun{"Claude Code " + c.event, claude[c.event], c.payload, c.code})
	}

	codex := codexHooks(t, dir)
	runs = append(runs,
		hookRun{"Codex guard", []string{"sh", "-c", codex[0]}, secret, 2},
		hookRun{"Codex guard", []string{"sh", "-c", codex[0]}, plain, 0},
		hookRun{"Codex stop", []string{"sh", "-c", codex[1]}, stop, 0},
	)

	for _, r := range runs {
		// exec finds a program on the test's PATH, not on the one in env.
		program := r.command[0]
		if program == "go" {
			program = filepath.Join(fake, "go")
		}

		cmd := exec.CommandContext(t.Context(), program, r.command[1:]...)
		cmd.Dir = below
		cmd.Env = env
		cmd.Stdin = strings.NewReader(r.payload)

		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr

		err := cmd.Run()

		code := 0
		if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatalf("%s: %v", r.name, err)
		}

		if code != r.code {
			t.Errorf("%s with %s: exit %d, want %d\n%s%s", r.name, r.payload, code, r.code, stdout.String(), stderr.String())
		}

		if r.code == 2 && !strings.Contains(stderr.String(), "agent-guard") {
			t.Errorf("%s: the block does not say why: %q", r.name, stderr.String())
		}
	}

	// The compaction defense: a prompt logged by UserPromptSubmit comes back
	// from SessionStart after a compaction.
	for _, h := range []struct{ event, payload string }{
		{"UserPromptSubmit", `{"session_id":"s1","prompt":"Merge only, never squash.","cwd":"` + below + `"}`},
		{"SessionStart", `{"session_id":"s1","source":"compact","cwd":"` + below + `"}`},
	} {
		command := claude[h.event]

		cmd := exec.CommandContext(t.Context(), filepath.Join(fake, "go"), command[1:]...)
		cmd.Dir = below
		cmd.Env = env
		cmd.Stdin = strings.NewReader(h.payload)

		said, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", h.event, err, said)
		}

		if h.event == "SessionStart" && !strings.Contains(string(said), "Merge only, never squash.") {
			t.Errorf("SessionStart after a compaction gave back %q", said)
		}
	}
}

// claudeHooks returns the command of each hook event in the rendered
// .claude/settings.json, with the project folder put in as Claude Code does.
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

	for _, m := range regexp.MustCompile(`(?m)^command = (".*")$`).FindAllStringSubmatch(string(data), -1) {
		// The kit writes TOML basic strings with only \" and \\ escaped,
		// which Go reads the same way.
		command, err := strconv.Unquote(m[1])
		if err != nil {
			t.Fatal(err)
		}

		commands = append(commands, command)
	}

	if len(commands) != 3 || commands[2] != "go" {
		t.Fatalf("the hook commands of .codex/config.toml: %q", commands)
	}

	return commands[:2]
}
