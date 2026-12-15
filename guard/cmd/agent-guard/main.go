// Command agent-guard checks a shell command before a coding agent runs it.
// Package hook says what it reads and how it answers.
package main

import (
	"context"
	"os"

	"github.com/WolfieLeader/agentic-kit/guard/hook"
)

func main() {
	os.Exit(hook.Run(context.Background(), os.Args[1:], os.Stdin, os.Stderr))
}
