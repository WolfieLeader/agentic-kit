// Command agent-guard vets a shell command before a coding agent runs it.
//
// As a Claude Code PreToolUse or PreSkillShellCommand hook, or a Codex
// PreToolUse hook, it reads the hook's JSON payload on stdin:
//
//	{"hook_event_name":"PreToolUse","tool_name":"Bash","cwd":"/repo","tool_input":{"command":"..."}}
//
// For the file tools Read, Edit, Write, MultiEdit, NotebookEdit, and Grep it
// blocks a tool_input.file_path, notebook_path, or path that names a secret
// file, and a Grep glob that picks out secret files. For Codex's apply_patch
// it checks each file the patch changes the same way. Any other tool is
// checked on the command or path it carries, if any.
//
// Or check one command in the current directory:
//
//	agent-guard --command 'git push --force origin main'
//
// Exit 0 allows the command. Exit 2 blocks it and prints a one-line reason
// to stderr. The guard fails closed: bad JSON, an empty payload, a shell
// payload without a command, a command it cannot parse, and an internal
// error all exit 2. It never exits 1, which hooks treat as a non-blocking
// error.
package main

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/WolfieLeader/agentic-kit/guard"
)

const (
	allow      = 0
	block      = 2
	maxPayload = 8 << 20
)

// payload is the part of a Claude Code or Codex hook payload the guard
// reads.
type payload struct {
	HookEventName string         `json:"hook_event_name"`
	SessionID     string         `json:"session_id"`
	ToolName      string         `json:"tool_name"`
	Cwd           string         `json:"cwd"`
	ToolInput     jsontext.Value `json:"tool_input"`
	// TurnID and Model are Codex extensions to the common input fields
	// (Codex hooks: Common input fields and PreToolUse), which Claude Code's
	// PreToolUse input lacks.
	TurnID jsontext.Value `json:"turn_id"`
	Model  jsontext.Value `json:"model"`
}

type toolInput struct {
	Command jsontext.Value `json:"command"`
}

// fileInput holds the path fields of the Claude Code file tools: file_path
// for Read, Edit, Write, and MultiEdit, notebook_path for NotebookEdit, and
// path and glob for Grep; and the text Write, Edit, and MultiEdit put in
// the file (Claude Code tools reference).
type fileInput struct {
	FilePath     string      `json:"file_path"`
	NotebookPath string      `json:"notebook_path"`
	Path         string      `json:"path"`
	Glob         string      `json:"glob"`
	Content      *string     `json:"content"`
	OldString    string      `json:"old_string"`
	NewString    string      `json:"new_string"`
	ReplaceAll   bool        `json:"replace_all"`
	Edits        []editInput `json:"edits"`
}

type editInput struct {
	OldString  string `json:"old_string"`
	NewString  string `json:"new_string"`
	ReplaceAll bool   `json:"replace_all"`
}

// shellTools are the tool names that run a shell command: Claude Code and
// Codex both report Bash.
var shellTools = []string{"bash", "shell", "exec_command", "local_shell", "unified_exec"}

// fileTools are the Claude Code tools that open files by path.
var fileTools = []string{"read", "edit", "write", "multiedit", "notebookedit", "grep"}

// nameTools list files by name without opening them.
var nameTools = []string{"glob"}

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdin, os.Stderr))
}

func run(ctx context.Context, args []string, stdin io.Reader, stderr io.Writer) (code int) {
	defer func() {
		if r := recover(); r != nil {
			report(stderr, "guard", fmt.Sprintf("internal error: %v", r))

			code = block
		}
	}()

	flags := flag.NewFlagSet("agent-guard", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	command := flags.String("command", "", "check this shell command instead of reading a hook payload on stdin")

	if err := flags.Parse(args); err != nil {
		report(stderr, "usage", "agent-guard [--command CMD] < hook-payload.json: "+err.Error())

		return block
	}

	if flags.NArg() > 0 {
		report(stderr, "usage", "unexpected argument "+flags.Arg(0))

		return block
	}

	direct := false

	flags.Visit(func(f *flag.Flag) { direct = direct || f.Name == "command" })

	if direct {
		return decide(ctx, stderr, *command, options(ctx, "", ""))
	}

	p, err := readPayload(stdin)
	if err != nil {
		report(stderr, "input", err.Error())

		return block
	}

	tool := strings.ToLower(p.ToolName)

	switch {
	case tool == "powershell":
		report(stderr, "input", "cannot check PowerShell commands; the guard reads POSIX shell only")

		return block
	case tool == "apply_patch":
		return decidePatch(ctx, stderr, p)
	case slices.Contains(fileTools, tool):
		return decideFile(ctx, stderr, p)
	case slices.Contains(nameTools, tool):
		return allow
	case tool != "" && !slices.Contains(shellTools, tool):
		return decideOther(ctx, stderr, p)
	}

	cmd, err := payloadCommand(p)
	if err != nil {
		report(stderr, "input", err.Error())

		return block
	}

	opts := options(ctx, p.Cwd, p.SessionID)
	opts.ClaudeCodeShell = tool == "bash" && p.HookEventName == "PreToolUse" && len(p.TurnID) == 0 && len(p.Model) == 0

	return decide(ctx, stderr, cmd, opts)
}

// decideOther checks a tool the guard does not know, such as Monitor under
// a matcher that names it or an MCP tool: a tool_input.command is checked
// as a shell command and a file_path, notebook_path, or path as a file the
// tool may write. A tool that carries neither is allowed.
func decideOther(ctx context.Context, stderr io.Writer, p payload) int {
	var in map[string]jsontext.Value
	if err := json.Unmarshal(p.ToolInput, &in); err != nil {
		report(stderr, "input", "parse tool_input of "+p.ToolName+": "+err.Error())

		return block
	}

	if _, ok := in["command"]; ok {
		cmd, err := payloadCommand(p)
		if err != nil {
			report(stderr, "input", err.Error())

			return block
		}

		return decide(ctx, stderr, cmd, options(ctx, p.Cwd, p.SessionID))
	}

	for _, k := range []string{"file_path", "notebook_path", "path"} {
		if _, ok := in[k]; ok {
			return decideFile(ctx, stderr, p)
		}
	}

	return allow
}

func decidePatch(ctx context.Context, stderr io.Writer, p payload) int {
	patch, err := payloadCommand(p)
	if err != nil {
		report(stderr, "input", err.Error())

		return block
	}

	v := guard.CheckPatch(patch, options(ctx, p.Cwd, p.SessionID))
	if v.Allowed {
		return allow
	}

	report(stderr, v.Family, v.Reason)

	return block
}

func decide(ctx context.Context, stderr io.Writer, command string, opts guard.Options) int {
	if strings.TrimSpace(command) == "" {
		report(stderr, "input", "the command is empty")

		return block
	}

	v := guard.Check(ctx, command, opts)
	if v.Allowed {
		return allow
	}

	report(stderr, v.Family, v.Reason)

	return block
}

func decideFile(ctx context.Context, stderr io.Writer, p payload) int {
	var in fileInput
	if err := json.Unmarshal(p.ToolInput, &in); err != nil {
		report(stderr, "input", "parse tool_input of "+p.ToolName+": "+err.Error())

		return block
	}

	if !strings.EqualFold(p.ToolName, "grep") && in.FilePath == "" && in.NotebookPath == "" && in.Path == "" {
		report(stderr, "input", "hook payload has no tool_input.file_path for "+p.ToolName)

		return block
	}

	opts := options(ctx, p.Cwd, p.SessionID)

	v := guard.CheckFile(p.ToolName, []string{in.FilePath, in.NotebookPath, in.Path}, in.Glob, opts)
	if v.Allowed && slices.Contains([]string{"edit", "write", "multiedit"}, strings.ToLower(p.ToolName)) {
		edits := []guard.Edit{}
		one := editInput{OldString: in.OldString, NewString: in.NewString, ReplaceAll: in.ReplaceAll}
		for _, e := range append([]editInput{one}, in.Edits...) {
			if e.OldString != "" || e.NewString != "" {
				edits = append(edits, guard.Edit{Old: e.OldString, New: e.NewString, All: e.ReplaceAll})
			}
		}

		v = guard.CheckWrite(in.FilePath, in.Content, edits, opts)
	}

	if v.Allowed {
		return allow
	}

	report(stderr, v.Family, v.Reason)

	return block
}

// options says where a command runs: in cwd, with the guard's environment,
// which the command inherits, and the user's shell startup aliases for
// session.
func options(ctx context.Context, cwd, session string) guard.Options {
	return guard.Options{Cwd: cwd, Getenv: os.Getenv, Startup: startup(ctx, session)}
}

// startup loads the aliases of the shell Claude Code runs commands in,
// which the guard keeps per session in the user's cache directory. File
// tools need it too, since they may not change that copy. Without them, a
// command is judged as written.
func startup(ctx context.Context, session string) *guard.Startup {
	// os.UserCacheDir returns "" with its error, which turns the cache off.
	dir, err := os.UserCacheDir()
	if err == nil {
		dir = filepath.Join(dir, "agent-guard", "startup")
	}

	return guard.LoadStartup(ctx, guard.Shell(os.Getenv), session, dir)
}

// report prints the one-line reason for a block.
func report(stderr io.Writer, family, reason string) {
	line := strings.Join(strings.Fields(reason), " ")
	if _, err := fmt.Fprintf(stderr, "agent-guard [%s]: %s\n", family, line); err != nil {
		return
	}
}

func readPayload(stdin io.Reader) (payload, error) {
	var p payload

	data, err := io.ReadAll(io.LimitReader(stdin, maxPayload+1))
	if err != nil {
		return p, fmt.Errorf("read hook payload: %w", err)
	}

	if len(data) > maxPayload {
		return p, fmt.Errorf("hook payload is larger than %d bytes", maxPayload)
	}

	if strings.TrimSpace(string(data)) == "" {
		return p, errors.New("empty hook payload on stdin")
	}

	if err := json.Unmarshal(data, &p); err != nil {
		return p, fmt.Errorf("parse hook JSON: %w", err)
	}

	return p, nil
}

// payloadCommand returns the shell command of a payload. Codex and Claude
// Code send a string; an argument list is joined with shell quoting.
func payloadCommand(p payload) (string, error) {
	missing := errors.New("hook payload has no tool_input.command")
	if len(p.ToolInput) == 0 {
		return "", missing
	}

	var in toolInput
	if err := json.Unmarshal(p.ToolInput, &in); err != nil {
		return "", fmt.Errorf("parse tool_input: %w", err)
	}

	if len(in.Command) == 0 || in.Command.Kind() == 'n' {
		return "", missing
	}

	var s string
	if err := json.Unmarshal(in.Command, &s); err == nil {
		return s, nil
	}

	var argv []string
	if err := json.Unmarshal(in.Command, &argv); err != nil {
		return "", fmt.Errorf("tool_input.command is neither a string nor a list of strings: %w", err)
	}

	quoted := make([]string, len(argv))
	for i, a := range argv {
		quoted[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}

	return strings.Join(quoted, " "), nil
}
