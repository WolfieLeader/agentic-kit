package guard_test

import (
	"testing"

	"github.com/WolfieLeader/agentic-kit/guard"
)

func TestCheckBlocked(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		cmd  string
		rule string
	}{
		// Secret files
		{"cat .env", "cat .env", "secret-file"},
		{"grep .env.production", "grep SECRET .env.production", "secret-file"},
		{"read .secrets", "head -n 5 .secrets/api.txt", "secret-file"},
		{"read pem key", "cat certs/server.pem", "secret-file"},
		{"read tfstate", "jq . terraform.tfstate", "secret-file"},
		{"read ssh private key", "cat ~/.ssh/id_ed25519", "secret-file"},
		{"read aws creds", "cat ~/.aws/credentials", "secret-file"},
		{"redir into .env", "echo FOO=1 > .env.local", "secret-file"},

		// Hook / guard / config tampering
		{"write git hook", "echo '#!/bin/sh' > .git/hooks/pre-commit", "hook-tampering"},
		{"rm git hook", "rm -f .git/hooks/pre-push", "hook-tampering"},
		{"cd then write hook", "cd .git/hooks && tee pre-commit", "hook-tampering"},
		{"edit claude settings", "cp /tmp/s.json .claude/settings.json", "hook-tampering"},
		{"git config hooksPath", "git config core.hooksPath /dev/null", "hook-tampering"},
		{"git config alias", "git config alias.c 'commit --no-verify'", "hook-tampering"},

		// Hook bypasses
		{"commit --no-verify", "git commit --no-verify -m 'feat: x'", "no-verify"},
		{"commit -n", "git commit -n -m 'feat: x'", "no-verify"},
		{"commit -anm", "git commit -anm 'feat: x'", "no-verify"},
		{"push --no-verify", "git push --no-verify origin feat/x", "no-verify"},

		// Protected branches & force push
		{"push main", "git push origin main", "protected-branch"},
		{"push master", "git push origin HEAD:master", "protected-branch"},
		{"push refs/heads/main", "git push origin HEAD:refs/heads/main", "protected-branch"},
		{"delete main", "git push origin :main", "protected-branch"},
		{"push all", "git push --all origin", "git-push-all"},
		{"push mirror", "git push --mirror origin", "git-push-all"},
		{"force push no lease", "git push --force origin feat/x", "force-push"},
		{"force push -f", "git push -f origin feat/x", "force-push"},
		{"force push +ref", "git push origin +feat/x", "force-push"},
		{"force-with-lease to main", "git push --force-with-lease origin main", "protected-branch"},

		// Destructive git & rm
		{"reset hard", "git reset --hard HEAD~1", "destructive-git"},
		{"clean -fd", "git clean -fd", "destructive-git"},
		{"checkout -- .", "git checkout -- .", "destructive-git"},
		{"restore .", "git restore .", "destructive-git"},
		{"stash drop", "git stash drop", "destructive-git"},
		{"stash clear", "git stash clear", "destructive-git"},
		{"branch -D", "git branch -D feat/old", "destructive-git"},
		{"rm -rf /", "rm -rf /", "destructive-rm"},
		{"rm -rf .git", "rm -rf .git", "destructive-rm"},

		// Dangerous gh & credentials
		{"gh pr merge --admin", "gh pr merge 12 --admin", "gh-dangerous"},
		{"gh pr merge --auto", "gh pr merge 12 --auto --squash", "gh-dangerous"},
		{"gh repo delete", "gh repo delete owner/repo --yes", "gh-dangerous"},
		{"gh secret list", "gh secret list", "gh-dangerous"},
		{"gh auth token", "gh auth token", "credential-access"},
		{"gh api DELETE", "gh api -X DELETE repos/a/b/issues/1", "gh-dangerous"},
		{"git credential", "git credential fill", "credential-access"},

		// AI attribution trailers
		{"commit co-authored claude", `git commit -m "feat: x\n\nCo-Authored-By: Claude <noreply@anthropic.com>"`, "ai-attribution"},
		{"gh pr generated with claude", `gh pr create --title "x" --body "Generated with Claude Code"`, "ai-attribution"},

		// Shell / wrapper bypass attempts
		{"sh -c bypass", `sh -c "git push --force origin feat/x"`, "force-push"},
		{"bash -lc bypass", `bash -lc 'git commit --no-verify -m x'`, "no-verify"},
		{"eval bypass", `eval "git reset --hard"`, "destructive-git"},
		{"env wrapper bypass", `env GIT_TRACE=1 git push -f origin feat/x`, "force-push"},
		{"command substitution bypass", `echo $(cat .env)`, "secret-file"},
		{"backtick bypass", "echo `gh auth token`", "credential-access"},
		{"pipeline bypass", "git status && git clean -fdx", "destructive-git"},
		{"subshell bypass", "(git branch -D feat/x)", "destructive-git"},
		{"timeout wrapper", "timeout 30 git push origin main", "protected-branch"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			v := guard.Check(tt.cmd)
			if v.Allowed {
				t.Fatalf("Check(%q) = allowed, want blocked by %q", tt.cmd, tt.rule)
			}

			if v.Rule != tt.rule {
				t.Errorf("Check(%q) rule = %q (%s), want %q", tt.cmd, v.Rule, v.Reason, tt.rule)
			}
		})
	}
}

func TestCheckAllowed(t *testing.T) {
	t.Parallel()

	allowed := []string{
		"git status -s",
		"git diff --stat",
		"git add -A",
		`git commit -m "feat(go): add analyzer"`,
		"git push -u origin feat/my-branch",
		"git push --force-with-lease origin feat/my-branch",
		"git branch -d feat/merged",
		"git clean -n -d",
		"git checkout -b feat/new main",
		"git restore internal/app.go",
		"cat .env.example",
		"cat .env.sample",
		"cat ~/.ssh/id_ed25519.pub",
		"go test -race -count=1 ./...",
		"kit check -fast -quiet",
		"rm -rf ./tmp/build",
		"gh pr create --base main --head feat/x --title 'feat: x' --body 'summary'",
		"gh pr view 20 --json state",
		"gh api repos/owner/repo/pulls",
		"sh -c 'go test ./... && echo ok'",
		"echo $((1 + 2))",
	}

	for _, cmd := range allowed {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()

			v := guard.Check(cmd)
			if !v.Allowed {
				t.Errorf("Check(%q) = blocked (%s: %s), want allowed", cmd, v.Rule, v.Reason)
			}
		})
	}
}
