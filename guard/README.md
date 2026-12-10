# Agent Guard (`agent-guard`)

Cross-kit, zero-dependency Go binary that evaluates shell commands before a coding agent executes them (`PreToolUse` Bash hook for Claude Code, Codex, and compatible harnesses).

## Install

```sh
go install github.com/WolfieLeader/agentic-kit/guard/cmd/agent-guard@latest
```

Wire into `.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "agent-guard"
          }
        ]
      }
    ]
  }
}
```

Test a command directly:

```sh
agent-guard --command 'git push --force origin main'
# exit 2: agent-guard [protected-branch]: direct push to protected branch is blocked: main
```

## What it blocks

The parser tokenizes POSIX shell syntax (quotes, escapes, `;`, `&`, `|`, `&&`, `||`, subshells, `$(...)`, backticks, `sh/bash/zsh -c`, `eval`, wrappers like `env`/`sudo`/`timeout`/`xargs`, and `cd` tracking) and blocks:

| Rule | What it blocks |
| --- | --- |
| `secret-file` | Accessing `.env*` (except `.example`/`.sample`/`.template`/`.dist`), `.secrets/`, `*.pem`, `*.key`, `*.p12`, `*.p8`, `*.tfvars`, `*.tfstate`, `~/.ssh/id_*` (except `.pub`), `~/.aws/credentials`, `~/.netrc`, `~/.git-credentials`. |
| `hook-tampering` | Writing or modifying `.git/hooks/`, `.git/config`, `.githooks/`, `.claude/settings*.json`, or `git config` for `core.hooksPath`, `alias.*`, `credential.helper`, `commit.gpgsign`. |
| `no-verify` | `--no-verify` or `-n` hook bypasses on `git commit`, `git push`, `git merge`, `git cherry-pick`. |
| `protected-branch` | Direct pushes or remote deletes targeting `main` or `master`. |
| `force-push` | Force pushes (`-f`, `--force`, `+refspec`) without `--force-with-lease`. |
| `git-push-all` | `git push --all` / `--mirror`. |
| `destructive-git` | `git reset --hard`, `git clean` without `-n`/`--dry-run`, `git checkout -- .`, `git restore .`, `git stash drop/clear`, `git branch -D`. |
| `destructive-rm` | Recursive `rm` targeting `/`, `~`, `.`, `..`, or `.git`. |
| `gh-dangerous` | `gh pr merge --admin`/`--auto`, `gh repo delete`/`archive`, `gh secret`, `gh variable`, `gh api -X DELETE`. |
| `credential-access` | `gh auth token`, `git credential`. |
| `ai-attribution` | AI attribution trailers (`Co-Authored-By: Claude/...`, `Generated with Claude`) in commit or PR text. |
