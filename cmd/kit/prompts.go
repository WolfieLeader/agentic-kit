package main

import (
	"bufio"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The compaction defense (code.claude.com/docs/en/hooks): a UserPromptSubmit
// hook logs each prompt verbatim, and a SessionStart hook with the matcher
// compact puts the session's prompts back after a compaction, so the
// summary does not replace the owner's own words.

// recallCap is the most characters the compact hook gives back. Claude Code
// moves hook output over 10,000 characters to a file and shows a preview.
const recallCap = 8000

// promptsDir is where the prompts are logged, inside the repository's git
// folder: git never tracks it, and each work tree has its own.
const promptsDir = "agentic-kit/prompts"

// sessionID is the form of a Claude Code session id, which names the log.
var sessionID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

type promptPayload struct {
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt"`
	// AgentID is set when the hook fires in a subagent: its prompts are
	// not the owner's.
	AgentID string `json:"agent_id"`
	Source  string `json:"source"`
}

type loggedPrompt struct {
	Time   time.Time `json:"time"`
	Prompt string    `json:"prompt"`
}

// hookPrompt appends the submitted prompt to the session's log.
func hookPrompt(ctx context.Context, dir string, stdin io.Reader) error {
	var p promptPayload
	if err := json.UnmarshalRead(stdin, &p, json.RejectUnknownMembers(false)); err != nil {
		return fmt.Errorf("read the hook's input: %w", err)
	}

	if p.AgentID != "" || strings.TrimSpace(p.Prompt) == "" {
		return nil
	}

	logFile, err := promptLog(ctx, dir, p.SessionID)
	if err != nil {
		return err
	}

	if err = os.MkdirAll(filepath.Dir(logFile), 0o700); err != nil {
		return fmt.Errorf("make the prompt log's folder: %w", err)
	}

	line, err := json.Marshal(loggedPrompt{Time: time.Now().UTC(), Prompt: p.Prompt})
	if err != nil {
		return fmt.Errorf("encode the prompt: %w", err)
	}

	folder, err := os.OpenRoot(filepath.Dir(logFile))
	if err != nil {
		return fmt.Errorf("open the prompt log's folder: %w", err)
	}

	f, err := folder.OpenFile(filepath.Base(logFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return errors.Join(fmt.Errorf("open the prompt log: %w", err), folder.Close())
	}

	_, err = f.Write(append(line, '\n'))

	return errors.Join(err, f.Close(), folder.Close())
}

// hookCompact prints the session's logged prompts, newest last, within the
// cap. Claude Code adds a SessionStart hook's plain output to the context.
func hookCompact(ctx context.Context, dir string, stdin io.Reader, out io.Writer) error {
	var p promptPayload
	if err := json.UnmarshalRead(stdin, &p, json.RejectUnknownMembers(false)); err != nil {
		return fmt.Errorf("read the hook's input: %w", err)
	}

	logFile, err := promptLog(ctx, dir, p.SessionID)
	if err != nil {
		return err
	}

	prompts, err := readPrompts(logFile)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(prompts) == 0) {
		return nil
	}

	if err != nil {
		return err
	}

	return say(out, "%s", recall(prompts))
}

// promptLog is the log file of a session.
func promptLog(ctx context.Context, dir, session string) (string, error) {
	if !sessionID.MatchString(session) {
		return "", fmt.Errorf("the hook's input has no session id the log can be named by: %q", session)
	}

	gitDir, said, err := execute(ctx, dir, "", nil, "git", "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", fmt.Errorf("find the git folder: %w: %s", err, said)
	}

	return filepath.Join(strings.TrimSpace(gitDir), filepath.FromSlash(promptsDir), session+".jsonl"), nil
}

func readPrompts(logFile string) ([]loggedPrompt, error) {
	folder, err := os.OpenRoot(filepath.Dir(logFile))
	if err != nil {
		return nil, fmt.Errorf("open the prompt log: %w", err)
	}

	defer func() { _ = folder.Close() }()

	f, err := folder.Open(filepath.Base(logFile))
	if err != nil {
		return nil, fmt.Errorf("open the prompt log: %w", err)
	}

	var prompts []loggedPrompt

	lines := bufio.NewScanner(f)
	lines.Buffer(nil, 16<<20)

	for lines.Scan() {
		var p loggedPrompt
		if json.Unmarshal(lines.Bytes(), &p) == nil {
			prompts = append(prompts, p)
		}
	}

	return prompts, errors.Join(lines.Err(), f.Close())
}

const recallHead = "The owner's prompts in this session, verbatim, oldest first. A compaction summarised the conversation; " +
	"where the summary and these differ, these hold.\n"

// recall renders the newest prompts that fit the cap, oldest first. When
// even the newest does not fit, its start is kept.
func recall(prompts []loggedPrompt) string {
	room := recallCap - len([]rune(recallHead))

	var kept []string

	for _, p := range slices.Backward(prompts) {
		entry := fmt.Sprintf("\n[%s]\n%s\n", p.Time.Format(time.RFC3339), p.Prompt)
		size := len([]rune(entry))

		if size > room {
			if len(kept) == 0 {
				const cut = "\n[cut to fit]\n"
				entry = string([]rune(entry)[:room-len(cut)]) + cut
				kept = append(kept, entry)
			}

			break
		}

		kept = append(kept, entry)
		room -= size
	}

	var b strings.Builder

	b.WriteString(recallHead)

	for _, entry := range slices.Backward(kept) {
		b.WriteString(entry)
	}

	return b.String()
}
