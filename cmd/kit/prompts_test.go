package main

import (
	"bytes"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func promptRepository(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	git(t, dir, "init", "-q", "-b", "main")

	return dir
}

func submit(t *testing.T, dir string, payload map[string]string) {
	t.Helper()

	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	if err = hookPrompt(t.Context(), dir, bytes.NewReader(data)); err != nil {
		t.Fatalf("hook-prompt: %v", err)
	}
}

func compact(t *testing.T, dir, session string) string {
	t.Helper()

	var out bytes.Buffer
	if err := hookCompact(t.Context(), dir, strings.NewReader(`{"session_id":"`+session+`","source":"compact"}`), &out); err != nil {
		t.Fatalf("hook-compact: %v", err)
	}

	return out.String()
}

// TestPromptsComeBackAfterCompaction: the owner's prompts are logged
// verbatim in the git folder and given back in order; a subagent's are not.
func TestPromptsComeBackAfterCompaction(t *testing.T) {
	t.Parallel()

	dir := promptRepository(t)

	submit(t, dir, map[string]string{"session_id": "s1", "prompt": "Use the merge method only.\nNever squash."})
	submit(t, dir, map[string]string{"session_id": "s1", "prompt": "A subagent's task.", "agent_id": "a1"})
	submit(t, dir, map[string]string{"session_id": "s2", "prompt": "Another session."})
	submit(t, dir, map[string]string{"session_id": "s1", "prompt": "Keep \"quotes\" and <tags> as they are."})

	got := compact(t, dir, "s1")

	first, second := strings.Index(got, "Never squash."), strings.Index(got, `Keep "quotes" and <tags> as they are.`)
	if !strings.HasPrefix(got, recallHead) || first < 0 || second < first {
		t.Errorf("recall:\n%s", got)
	}

	if strings.Contains(got, "subagent") || strings.Contains(got, "Another session") {
		t.Errorf("recall holds what is not the session owner's:\n%s", got)
	}

	if _, err := os.Stat(filepath.Join(dir, ".git", "agentic-kit", "prompts", "s1.jsonl")); err != nil {
		t.Errorf("the log is not in the git folder: %v", err)
	}

	if got = compact(t, dir, "s3"); got != "" {
		t.Errorf("a session with no prompts: %q", got)
	}
}

// TestRecallFitsTheCap keeps the newest prompts within 8,000 characters,
// and the start of one that alone is longer.
func TestRecallFitsTheCap(t *testing.T) {
	t.Parallel()

	dir := promptRepository(t)

	for i := range 30 {
		submit(t, dir, map[string]string{"session_id": "s", "prompt": fmt.Sprintf("P%02d ", i) + strings.Repeat("é", 500)})
	}

	got := compact(t, dir, "s")
	if n := utf8.RuneCountInString(got); n > recallCap {
		t.Errorf("recall has %d characters", n)
	}

	if !strings.Contains(got, "P29 ") || strings.Contains(got, "P00 ") {
		t.Errorf("recall does not keep the newest prompts")
	}

	submit(t, dir, map[string]string{"session_id": "s", "prompt": "START" + strings.Repeat("x", 20000)})

	got = compact(t, dir, "s")
	if n := utf8.RuneCountInString(got); n > recallCap || !strings.Contains(got, "START") || !strings.Contains(got, "[cut to fit]") {
		t.Errorf("a long prompt: %d characters, %q…", n, got[:min(len(got), 300)])
	}
}

// TestPromptsNeedASessionID: the session id names a file, so it is checked.
func TestPromptsNeedASessionID(t *testing.T) {
	t.Parallel()

	dir := promptRepository(t)

	for _, id := range []string{"", "../x", "a/b"} {
		data, err := json.Marshal(map[string]string{"session_id": id, "prompt": "p"})
		if err != nil {
			t.Fatal(err)
		}

		if err = hookPrompt(t.Context(), dir, bytes.NewReader(data)); err == nil {
			t.Errorf("session id %q was taken", id)
		}
	}
}
