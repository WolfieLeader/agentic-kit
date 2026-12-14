package main

import (
	"testing"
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

	c := &checker{repo: dir}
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
