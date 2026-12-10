// Command agent-guard inspects a shell command before an agent executes it.
//
// As a Claude Code / Codex PreToolUse Bash hook, it reads JSON from stdin:
//
//	{"tool_name":"Bash","tool_input":{"command":"..."}}
//
// Or check a single command directly:
//
//	agent-guard --command 'git push --force origin main'
//
// Exit 0 allows the command; exit 2 blocks it and prints the reason to stderr.
package main

import (
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/WolfieLeader/agentic-kit/guard"
)

type hookPayload struct {
	ToolName  string `json:"tool_name"`
	ToolInput struct {
		Command string `json:"command"`
	} `json:"tool_input"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stderr))
}

func run(args []string, stdin io.Reader, stderr io.Writer) int {
	flags := flag.NewFlagSet("agent-guard", flag.ContinueOnError)
	flags.SetOutput(stderr)

	cmdFlag := flags.String("command", "", "check a shell command string directly instead of reading hook JSON from stdin")

	if err := flags.Parse(args); err != nil {
		return 1
	}

	cmd, err := extractCommand(*cmdFlag, stdin)
	if err != nil {
		writeErr(stderr, "agent-guard: "+err.Error()+"\n")

		return 1
	}

	verdict := guard.Check(cmd)
	if !verdict.Allowed {
		writeErr(stderr, fmt.Sprintf("agent-guard [%s]: %s\n", verdict.Rule, verdict.Reason))

		return 2
	}

	return 0
}

func writeErr(w io.Writer, msg string) {
	if _, err := io.WriteString(w, msg); err != nil {
		return
	}
}

func extractCommand(direct string, stdin io.Reader) (string, error) {
	if direct != "" {
		return direct, nil
	}

	const maxPayload = 1 << 20

	data, err := io.ReadAll(io.LimitReader(stdin, maxPayload))
	if err != nil {
		return "", fmt.Errorf("read hook payload: %w", err)
	}

	if strings.TrimSpace(string(data)) == "" {
		return "", nil
	}

	var payload hookPayload
	if err := json.Unmarshal(data, &payload); err != nil {
		return "", fmt.Errorf("parse hook JSON: %w", err)
	}

	if payload.ToolName != "" && !strings.EqualFold(payload.ToolName, "Bash") {
		return "", nil
	}

	if payload.ToolInput.Command == "" {
		return "", errors.New("hook payload missing tool_input.command")
	}

	return payload.ToolInput.Command, nil
}
