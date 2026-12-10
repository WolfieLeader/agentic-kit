package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunCLI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		args     []string
		stdin    string
		wantCode int
		wantErr  string
	}{
		{
			name:     "direct allowed",
			args:     []string{"--command", "git status"},
			wantCode: 0,
		},
		{
			name:     "direct blocked",
			args:     []string{"--command", "git push --force origin main"},
			wantCode: 2,
			wantErr:  "[protected-branch]",
		},
		{
			name:     "stdin hook JSON blocked",
			stdin:    `{"tool_name":"Bash","tool_input":{"command":"git commit --no-verify -m x"}}`,
			wantCode: 2,
			wantErr:  "[no-verify]",
		},
		{
			name:     "stdin hook JSON allowed",
			stdin:    `{"tool_name":"Bash","tool_input":{"command":"go test ./..."}}`,
			wantCode: 0,
		},
		{
			name:     "non-bash tool allowed",
			stdin:    `{"tool_name":"Read","tool_input":{"command":"ignored"}}`,
			wantCode: 0,
		},
		{
			name:     "invalid json fails",
			stdin:    `{bad`,
			wantCode: 1,
			wantErr:  "parse hook JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			code := run(tt.args, strings.NewReader(tt.stdin), &stderr)
			if code != tt.wantCode {
				t.Fatalf("run() = %d, want %d (stderr: %q)", code, tt.wantCode, stderr.String())
			}

			if tt.wantErr != "" && !strings.Contains(stderr.String(), tt.wantErr) {
				t.Errorf("stderr = %q, want substring %q", stderr.String(), tt.wantErr)
			}
		})
	}
}
