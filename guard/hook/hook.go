// Package hook runs the guard as a coding agent's hook: agent-guard is
// this package.
//
// As a Claude Code PreToolUse or PreSkillShellCommand hook, or a Codex
// PreToolUse hook, it reads the hook's JSON payload on stdin:
//
//	{"hook_event_name":"PreToolUse","tool_name":"Bash","cwd":"/repo","tool_input":{"command":"..."}}
//
// For Claude Code's Read, NotebookRead, and Grep tools it checks the path
// and glob instead. Or check one command in the current directory:
//
//	agent-guard --command 'git push --force origin main'
//
// Exit 0 allows the command. Exit 2 blocks it with a one-line reason on
// stderr. Bad JSON, an empty payload, a shell payload without a command,
// and an internal error also exit 2. It never exits 1, which hooks treat as
// a non-blocking error.
package hook

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/WolfieLeader/coding-kit/guard"
)

const (
	// Allow is the exit code that lets the call run.
	Allow = 0
	// Block is the exit code that blocks it.
	Block = 2
	// MaxPayload is the largest hook payload read, in bytes.
	MaxPayload = 8 << 20
)

// payload is the part of a PreToolUse hook payload the guard reads.
// Supports both snake_case (tool_name / tool_input) and camelCase
// (toolCall.name / toolCall.args) hook contracts.
type payload struct {
	ToolName  string         `json:"tool_name"`
	Cwd       string         `json:"cwd"`
	ToolInput jsontext.Value `json:"tool_input"`
	ToolCall  *struct {
		Name string         `json:"name"`
		Args jsontext.Value `json:"args"`
	} `json:"toolCall"`
}

// fileInput holds the path fields of file tools across supported harnesses.
type fileInput struct {
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
	Path         string `json:"path"`
	CapPath      string `json:"Path"`
	Glob         string `json:"glob"`
	Input        string `json:"input"`
	Patch        string `json:"patch"`
	Command      string `json:"command"`
	Edits        []struct {
		FilePath string `json:"file_path"`
	} `json:"edits"`
}

// fileTools read or write files by path. Glob only lists names, so it passes.
var (
	fileTools = []string{
		"read", "notebookread", "grep", "edit", "write", "multiedit", "notebookedit", "apply_patch",
		"read_file", "edit_file", "write_file",
	}
	passTools = []string{"glob"}
)

// Run checks the hook payload on stdin, or the command of --command, and
// returns the exit code: Allow, or Block with a one-line reason on stderr.
func Run(ctx context.Context, args []string, stdin io.Reader, stderr io.Writer) int {
	return RunWithOutput(ctx, args, stdin, io.Discard, stderr)
}

// RunWithOutput checks the hook payload on stdin (or --command). For
// toolCall-shaped payloads (used by .agents/hooks.json), it writes a JSON
// decision object to stdout and exits Allow; otherwise it follows the
// exit-0/exit-2 stderr contract.
func RunWithOutput(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("agent-guard", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	command := flags.String("command", "", "check this shell command instead of reading a hook payload on stdin")
	skips := flags.Bool("grep-skips-ignored", false, "judge grep -r as embedded ugrep runs it, skipping ignored files")

	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return report(stderr, guard.Verdict{Family: "usage", Reason: "agent-guard [--grep-skips-ignored] [--command CMD] < hook-payload.json"})
	}

	direct := false
	flags.Visit(func(f *flag.Flag) { direct = direct || f.Name == "command" })

	opts := guard.Options{GrepSkipsIgnored: *skips}
	if direct {
		return decide(ctx, stderr, *command, opts)
	}

	p, err := readPayload(stdin)
	if err != nil {
		return report(stderr, guard.Verdict{Family: "input", Reason: err.Error()})
	}

	decisionJSON := false
	if p.ToolName == "" && p.ToolCall != nil {
		p.ToolName = p.ToolCall.Name
		p.ToolInput = p.ToolCall.Args
		decisionJSON = true
	}

	var verdict guard.Verdict
	tool := strings.ToLower(p.ToolName)

	switch {
	case tool == "powershell":
		verdict = guard.Verdict{Family: "input", Reason: "cannot check PowerShell commands; the guard reads POSIX shell only"}
	case slices.Contains(fileTools, tool):
		verdict = evaluateFile(ctx, p)
	case slices.Contains(passTools, tool):
		verdict = guard.Verdict{Allowed: true}
	default:
		cmd, cmdErr := payloadCommand(p)
		switch {
		case errors.Is(cmdErr, errNoCommand) && tool != "" && tool != "bash" && tool != "run_command":
			verdict = guard.Verdict{Allowed: true}
		case cmdErr != nil:
			verdict = guard.Verdict{Family: "input", Reason: cmdErr.Error()}
		case strings.TrimSpace(cmd) == "":
			verdict = guard.Verdict{Family: "input", Reason: "the command is empty"}
		default:
			opts.Cwd = p.Cwd
			verdict = guard.Check(ctx, cmd, opts)
		}
	}

	if decisionJSON {
		return reportDecisionJSON(stdout, stderr, verdict)
	}
	return report(stderr, verdict)
}

func decide(ctx context.Context, stderr io.Writer, command string, opts guard.Options) int {
	if strings.TrimSpace(command) == "" {
		return report(stderr, guard.Verdict{Family: "input", Reason: "the command is empty"})
	}

	return report(stderr, guard.Check(ctx, command, opts))
}

func extractApplyPatchPaths(text string) []string {
	prefixes := []string{"*** Add File:", "*** Update File:", "*** Delete File:", "*** Move to:"}
	var out []string
	inHunk := false
	for line := range strings.Lines(text) {
		raw := strings.TrimRight(line, "\r\n")
		trimmed := strings.TrimSpace(raw)
		if inHunk {
			if strings.HasPrefix(raw, "*** ") {
				inHunk = false
			} else if trimmed == "*** Begin Patch" || trimmed == "*** End Patch" {
				inHunk = false
				continue
			} else if !strings.HasPrefix(raw, " *** ") && slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(trimmed, p) }) {
				// Indented header (2+ spaces or tab) after a hunk is still a patch header, not a 1-space diff context line.
				inHunk = false
			} else {
				continue
			}
		}
		if strings.HasPrefix(raw, "@@") {
			inHunk = true
			continue
		}
		if trimmed == "*** Begin Patch" || trimmed == "*** End Patch" {
			inHunk = false
			continue
		}
		for _, pref := range prefixes {
			if rest, ok := strings.CutPrefix(trimmed, pref); ok {
				if target := strings.TrimSpace(rest); target != "" {
					out = append(out, target)
				}
			}
		}
	}
	return out
}

func evaluateFile(ctx context.Context, p payload) guard.Verdict {
	var in fileInput
	if err := json.Unmarshal(p.ToolInput, &in); err != nil {
		// Codex apply_patch may pass tool_input as a raw JSON string containing the patch.
		var rawPatch string
		if strings.EqualFold(p.ToolName, "apply_patch") && json.Unmarshal(p.ToolInput, &rawPatch) == nil {
			in.Input = rawPatch
		} else {
			return guard.Verdict{Family: "input", Reason: "parse tool_input of " + p.ToolName + ": " + err.Error()}
		}
	}

	opts := guard.Options{Cwd: p.Cwd}

	if strings.EqualFold(p.ToolName, "apply_patch") {
		var targets []string
		for _, text := range []string{in.Input, in.Patch, in.Command} {
			if text != "" {
				targets = append(targets, extractApplyPatchPaths(text)...)
			}
		}
		if len(targets) == 0 && in.FilePath == "" && in.Path == "" {
			return guard.Verdict{Family: "input", Reason: "apply_patch payload has no recognizable file paths"}
		}
		for _, target := range targets {
			if v := guard.CheckFile(ctx, "Edit", target, "", opts); !v.Allowed {
				return v
			}
		}
	}

	path := in.FilePath + in.NotebookPath
	if path == "" {
		path = in.Path
	}
	if path == "" {
		path = in.CapPath
	}

	toolName := p.ToolName
	switch strings.ToLower(toolName) {
	case "apply_patch", "edit_file":
		toolName = "Edit"
	case "write_file":
		toolName = "Write"
	case "read_file":
		toolName = "Read"
	}

	if v := guard.CheckFile(ctx, toolName, path, in.Glob, opts); !v.Allowed {
		return v
	}

	for _, e := range in.Edits {
		if e.FilePath == "" {
			continue
		}
		if v := guard.CheckFile(ctx, toolName, e.FilePath, "", opts); !v.Allowed {
			return v
		}
	}

	return guard.Verdict{Allowed: true}
}

func reportDecisionJSON(stdout, stderr io.Writer, v guard.Verdict) int {
	type decisionOut struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason,omitempty"`
	}
	out := decisionOut{Decision: "allow"}
	if !v.Allowed {
		out.Decision = "deny"
		out.Reason = fmt.Sprintf("agent-guard [%s]: %s", v.Family, strings.Join(strings.Fields(v.Reason), " "))
	}
	data, err := json.Marshal(out)
	if err != nil {
		return report(stderr, guard.Verdict{Family: "input", Reason: "marshal hook decision: " + err.Error()})
	}
	if _, err := fmt.Fprintf(stdout, "%s\n", data); err != nil {
		return Block
	}
	return Allow
}

// report prints the reason for a block and returns the exit code.
func report(stderr io.Writer, v guard.Verdict) int {
	if v.Allowed {
		return Allow
	}

	if _, err := fmt.Fprintf(stderr, "agent-guard [%s]: %s\n", v.Family, strings.Join(strings.Fields(v.Reason), " ")); err != nil {
		return Block // the exit code still blocks
	}

	return Block
}

func readPayload(stdin io.Reader) (payload, error) {
	var p payload

	data, err := io.ReadAll(io.LimitReader(stdin, MaxPayload+1))

	switch {
	case err != nil:
		return p, fmt.Errorf("read hook payload: %w", err)
	case len(data) > MaxPayload:
		return p, fmt.Errorf("hook payload is larger than %d bytes", MaxPayload)
	case strings.TrimSpace(string(data)) == "":
		return p, errors.New("empty hook payload on stdin")
	}

	if err := json.Unmarshal(data, &p); err != nil {
		return p, fmt.Errorf("parse hook JSON: %w", err)
	}

	return p, nil
}

var errNoCommand = errors.New("hook payload has no tool_input.command")

// payloadCommand returns the shell command of a payload. Claude Code and
// Codex send a string; an argument list is joined with shell quoting.
func payloadCommand(p payload) (string, error) {
	var in struct {
		Command     jsontext.Value `json:"command"`
		CommandLine jsontext.Value `json:"CommandLine"`
	}

	if len(p.ToolInput) == 0 {
		return "", errNoCommand
	}

	if err := json.Unmarshal(p.ToolInput, &in); err != nil {
		return "", fmt.Errorf("parse tool_input: %w", err)
	}

	rawCmd := in.Command
	if len(rawCmd) == 0 || rawCmd.Kind() == 'n' {
		rawCmd = in.CommandLine
	}
	if len(rawCmd) == 0 || rawCmd.Kind() == 'n' {
		return "", errNoCommand
	}

	var s string
	if err := json.Unmarshal(rawCmd, &s); err == nil {
		return s, nil
	}

	var argv []string
	if err := json.Unmarshal(rawCmd, &argv); err != nil {
		return "", fmt.Errorf("tool_input.command is neither a string nor a list of strings: %w", err)
	}

	quoted := make([]string, len(argv))
	for i, a := range argv {
		quoted[i] = "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
	}

	return strings.Join(quoted, " "), nil
}
