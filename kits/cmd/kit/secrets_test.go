package main

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WolfieLeader/agentic-kit/kits/internal/step"
)

// TestSecretsReadsTheHistoryOfHEAD: the full run reads every commit HEAD
// holds, a secret since removed included, and not the commits of other
// branches, which their own runs read.
func TestSecretsReadsTheHistoryOfHEAD(t *testing.T) {
	alone(t)

	dir := folder(t, map[string]string{"README.md": "# app\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")

	git(t, dir, "switch", "-q", "-c", "other")
	write(t, dir, "deploy.env", "GITHUB_TOKEN="+secret()+"\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Other")
	git(t, dir, "switch", "-q", "main")

	c := &checker{Dir: dir}
	if err := c.secrets(t.Context()); err != nil {
		t.Errorf("secrets with a secret on another branch only = %v, want nil", err)
	}

	write(t, dir, "deploy.env", "GITHUB_TOKEN="+secret()+"\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Add")
	git(t, dir, "rm", "-q", "deploy.env")
	git(t, dir, "commit", "-q", "-m", "Remove")

	if err := c.secrets(t.Context()); err == nil {
		t.Error("secrets with a removed secret in the history of HEAD = nil, want a failure")
	}
}

// committed makes a repository whose history holds a secret its last commit
// removes, as TestSecretsReadsTheHistoryOfHEAD does.
func committed(t *testing.T, files map[string]string) string {
	t.Helper()

	dir := folder(t, files)
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")
	write(t, dir, "deploy.env", "GITHUB_TOKEN="+secret()+"\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Add")
	git(t, dir, "rm", "-q", "deploy.env")
	git(t, dir, "commit", "-q", "-m", "Remove")

	return dir
}

// TestSecretsReadsPastWhatHidesHistory: nothing in the repository keeps the
// full run from reading a secret, and a scan that stops early fails.
func TestSecretsReadsPastWhatHidesHistory(t *testing.T) {
	alone(t)

	for _, tt := range []struct {
		name  string
		files map[string]string
		after func(t *testing.T, dir string)
		want  string
	}{
		{
			name:  "a file named HEAD",
			files: map[string]string{"README.md": "# app\n", "HEAD": "x\n"},
		},
		{
			name:  "a branch named HEAD",
			files: map[string]string{"README.md": "# app\n"},
			after: func(t *testing.T, dir string) {
				t.Helper()
				git(t, dir, "update-ref", "refs/heads/HEAD", "HEAD~2")
			},
		},
		{
			name:  "attributes that turn the diff off",
			files: map[string]string{"README.md": "# app\n", ".gitattributes": "*.env -diff\n"},
		},
		{
			name:  "a lost object",
			files: map[string]string{"README.md": "# app\n"},
			after: func(t *testing.T, dir string) {
				t.Helper()

				blob, err := step.Output(t.Context(), dir, "git", "rev-parse", "HEAD~1:deploy.env")
				if err != nil {
					t.Fatal(err)
				}

				blob = strings.TrimSpace(blob)
				if err = os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
					t.Fatal(err)
				}
			},
			want: "gitleaks stopped before the end",
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := committed(t, tt.files)
			if tt.after != nil {
				tt.after(t, dir)
			}

			c := &checker{Dir: dir}

			err := c.secrets(t.Context())
			if err == nil || !strings.Contains(err.Error(), cmp.Or(tt.want, "leaks found")) {
				t.Errorf("secrets = %v, want %q", err, cmp.Or(tt.want, "leaks found"))
			}
		})
	}
}

// TestSecretsReadsWhatAMergeAdds: a secret written while merging, in no
// parent, is read too.
func TestSecretsReadsWhatAMergeAdds(t *testing.T) {
	alone(t)

	dir := folder(t, map[string]string{"README.md": "# app\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")
	git(t, dir, "switch", "-q", "-c", "side")
	write(t, dir, "side.md", "side\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Side")
	git(t, dir, "switch", "-q", "main")
	write(t, dir, "main.md", "main\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Main")
	git(t, dir, "merge", "-q", "--no-ff", "--no-commit", "side")
	write(t, dir, "deploy.env", "GITHUB_TOKEN="+secret()+"\n")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Merge")
	git(t, dir, "rm", "-q", "deploy.env")
	git(t, dir, "commit", "-q", "-m", "Remove")

	c := &checker{Dir: dir}
	if err := c.secrets(t.Context()); err == nil || !strings.Contains(err.Error(), "leaks found") {
		t.Errorf("secrets with a secret only a merge adds = %v, want leaks found", err)
	}
}

// TestSecretsReadsStagedFilesTheAttributesHide: the fast run reads a staged
// file that .gitattributes marks binary.
func TestSecretsReadsStagedFilesTheAttributesHide(t *testing.T) {
	alone(t)

	dir := folder(t, map[string]string{"README.md": "# app\n", ".gitattributes": "*.env binary\n"})
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", "-A")
	git(t, dir, "commit", "-q", "-m", "Start")
	write(t, dir, "deploy.env", "GITHUB_TOKEN="+secret()+"\n")
	git(t, dir, "add", "-A")

	c := &checker{Dir: dir, fast: true}
	if err := c.secrets(t.Context()); err == nil || !strings.Contains(err.Error(), "leaks found") {
		t.Errorf("secrets with a staged secret marked binary = %v, want leaks found", err)
	}
}
