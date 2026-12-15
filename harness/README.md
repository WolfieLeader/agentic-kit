# Agent harness

**What:** `go tool kit sync` writes the files a coding agent reads: Claude Code's and Codex's settings and hooks, the MCP servers, a section of `AGENTS.md`, the CI workflows, and the branch rules. `go tool kit sync -check`, a step of `kit check`, fails when one differs.

**Why:** a project gets the guard, the secret denies, a check at the end of every turn, and a required CI check with no setup, and they stay the same in every project that uses the kit.

**The one rule:** the kit owns these files. Change them through the `harness` section of `agentic-kit.yaml`, never by hand.

## When it is written

At the top of a git repository whose `go.mod` lists the kit and the guard as tools:

```sh
go get -tool github.com/WolfieLeader/agentic-kit/cmd/kit
go get -tool github.com/WolfieLeader/agentic-kit/guard/cmd/agent-guard
```

The hooks and workflows run both with `go tool`, at the version `go.mod` pins. Without the kit in `go.mod`, sync writes no harness. With the kit and not the guard it fails: the guard hook would block every tool call.

## The files

| File | What it holds |
| --- | --- |
| `.claude/settings.json` | Secret-read denies, the guard and Stop hooks, attribution off. |
| `.codex/config.toml` | The guard and Stop hooks, the MCP servers with their decided tools. |
| `.mcp.json` | The MCP servers for Claude Code: `gopls` for Go. |
| `AGENTS.md` | The kit's section between `<!-- agentic-kit:begin` and `<!-- agentic-kit:end -->`. The project's text around it stays. |
| `CLAUDE.md` | Written as `@AGENTS.md` when missing. A project's own must keep that line, or be a link to `AGENTS.md`. |
| `.github/workflows/kit.yml` | `go tool kit check` on every pull request: the required status `Check`, with the pull request contract, the stacked-base rule and tree reuse. |
| `.github/workflows/audit.yml` | `go tool kit audit` daily and when a lockfile changes. |
| `.github/rulesets/main.json` | The branch rules for the default branch. |

Each file carries the marker `Written by kit sync` in its first two lines. Sync replaces a marked file and refuses one without the marker: move what the project needs into `agentic-kit.yaml`, delete the file, and run sync again.

### Claude Code

- **Secret denies.** `Read(...)` deny rules for every secret file the guard knows (`guard.Secrets()`), so the Read tool, `@` mentions and Edit refuse what the guard refuses in a shell. `.env` and `.dev.vars` rules are relative so that `Read(!**/*.example)` and the other templates carve out of them; the rest are anchored at `//`, so they hold outside the project too ([permissions](https://code.claude.com/docs/en/permissions)).
- **Git's own files.** `Edit` is denied on `.git/hooks/` and `.git/config`, where `core.hooksPath` would turn the hooks off.
- **Guard hook.** `PreToolUse` on `Bash|PowerShell|Read|NotebookRead|Grep` and `PreSkillShellCommand` run `go -C ${CLAUDE_PROJECT_DIR} tool agent-guard --grep-skips-ignored` in exec form, with `onFailure: "block"`: a guard that fails to start blocks the call instead of letting it run ([hooks](https://code.claude.com/docs/en/hooks)).
- **Stop hook.** `go tool kit hook-stop`: when the work tree has changes and `kit check -fast -quiet` fails, it answers `{"decision":"block"}` with the last 40 lines, once. On the next stop (`stop_hook_active`) it lets the turn end, so an agent cannot loop on a check it cannot fix.
- **Attribution off** in the object form (`commit`, `pr` empty, `sessionUrl` false). `"attribution": false` needs v2.1.281, and an older Claude Code skips the whole file.
- **`claudeMdExcludes`** keeps a dependency's `CLAUDE.md` and `AGENTS.md` under `node_modules` and `vendor` out of the context.
- **MCP tools.** Each tool of every server, the kits' and the project's, is allowed or denied by name, a denial with its reason. gopls's `go_vulncheck` is denied: it asks `vuln.go.dev`, and `kit audit` runs govulncheck. See [Every MCP tool decided](#every-mcp-tool-decided).
- **Compaction defense.** A `UserPromptSubmit` hook (`go tool kit hook-prompt`) logs each prompt verbatim, and a `SessionStart` hook with the matcher `compact` (`go tool kit hook-compact`) gives the session's prompts back after a compaction, newest last, within 8,000 characters. Event names and fields: [hooks](https://code.claude.com/docs/en/hooks). The log is in the repository's git folder (`.git/agentic-kit/prompts/<session>.jsonl`, per work tree), which git never tracks. A subagent's prompts (`agent_id` set) are not logged. Claude Code also fires `UserPromptSubmit` for scheduled tasks, a background subagent's report and a message from another session, and the hook cannot tell those from the owner's: they are logged too. Codex gets no such hook.

### Codex

Codex reads `.codex/config.toml` only in a project the person trusts, and asks to review its hooks ([config](https://developers.openai.com/codex/config-reference), [hooks](https://developers.openai.com/codex/hooks)). The guard runs on `^Bash$` only, and Codex has no `onFailure`: a guard that fails to start lets the command run. The kit's section of `AGENTS.md` says so. `enabled_tools` lists the decided tools, so a tool a server adds stays off until the kit decides it, and `default_tools_approval_mode = "writes"` asks before any tool not marked read-only.

### Context budget

Every agent reads `AGENTS.md` and `CLAUDE.md` on every turn, and Codex drops what is past 32 KiB. Sync fails when the two hold more than the budget: 32 KiB, or less in `harness.budget`.

## The `harness` section

```yaml
harness:
  deny:
    - Read(./private/**)
  ask:
    - Bash(git push:*)
  allow:
    - rule: Bash(make test)
      why: The tests run offline in a container.
  budget: 24000
  servers:
    - name: db
      command: db-mcp
      args: [--read-only]
      allow: [list_tables, read_rows]
      deny:
        - tool: run_sql
          why: It can write.
  critical:
    - internal/auth/**
```

`deny` and `ask` only tighten. Each `allow` loosens the kit, so it says why. Claude Code merges these lists with a person's own settings, so a person's `.claude/settings.local.json` still adds to them.

## Every MCP tool decided

An MCP tool that writes is a side effect no other check sees: the guard reads shell commands only. So every tool of every server the harness configures is decided:

- `allow` lists the tools agents call without asking. Each must be marked read-only by its server (`annotations.readOnlyHint`).
- `deny` lists every other tool by name, with why. Claude Code gets an `mcp__<server>__<tool>` deny rule; Codex enables only the allowed tools.
- `go tool kit audit` starts each server, lists its tools (`tools/list`), and fails on a tool with no decision, an allowed tool not marked read-only, and a decision about a tool that is gone. It is online, since a server's release changes its tools and its first start may download it.

Servers run over standard input and output. A server that needs a secret in its environment is not supported yet.

## CI

`kit.yml` posts one status, `Check`, which the branch rules require. Adding a check never edits the branch rules: it goes inside `kit check`. Its steps:

1. **Pull request contract** (`go tool kit ci contract`). A pull request that changes a critical path needs the `critical` label, which the owner adds after reading the diff. The kit's paths: `.github/**`, `.claude/**`, `.codex/**`, `.mcp.json`, `.githooks/**`, `.husky/**`, `agentic-kit.yaml`, `.golangci.yml`, every `go.mod`, `go.sum`, `package.json`, `pnpm-lock.yaml`, `package-lock.json`, `yarn.lock`, and `migrations/**`; `harness.critical` adds the project's. A pull request into the default branch has a line `Closes #<issue>` or `No issue: <why>`. Editing the description or a label runs the check again.
2. **Stacked base** (`go tool kit ci base`). A pull request into a branch other than the default fails until that exact base commit has a passing `Check` from GitHub Actions. A stack cannot carry an unchecked base into the default branch.
3. **Same tree checked** (`go tool kit ci tree`). When a passing run of `kit.yml` already checked a commit with the same git tree, the tools and `kit check` are skipped and the status passes. A rebase that changes no file, a new label, or a merge of an up-to-date branch costs seconds. The job checks out the pull request's own commit, not GitHub's merge preview, so its tree is the one a later run finds.

`kit check` also holds the workflows to the CI rules (the `entrypoint` step): a workflow with a required job has no `paths`, `paths-ignore` or `branches-ignore` filter, and a step the kit did not write never runs `golangci-lint`, `go test` or `go vet` itself, only `go tool kit check`, which runs them with the pinned configuration.

## Branch rules

The kit never calls GitHub. The owner applies the rules once, by hand:

```sh
jq 'del(.["//"])' .github/rulesets/main.json |
  gh api -X POST repos/OWNER/REPO/rulesets --input -
```

They require a pull request and the `Check` status from GitHub Actions, allow the merge method only, and refuse force-pushes and deletion of the default branch, with no one allowed around them. Merge only: the commits that passed land as they are, and the merge of an up-to-date branch keeps a tree a passing run checked. `kit.yml` has no `paths` filter: a required check that does not run leaves a pull request waiting.

## Not done

- A project without a `go.mod` gets no harness: the kit runs as a Go tool. The TypeScript kit decides how it runs there.
- Codex's guard covers shell commands only: its `apply_patch` edits and file reads are not checked.
- A leak scan of private names before a push, and the guard rows for self-approval and AI attribution in PR bodies, are left for later.
- **No cost line.** A per-pull-request cost line (tokens by kind, subagents, hours, dollars) could be summed from Claude Code's local transcripts without sending anything private: only the sums would leave the machine. It is left out because it cannot be trusted. The transcript format is internal and undocumented, so a parser breaks without a word on an update. CI has no transcripts, so a required line would be typed by the agent it measures. Codex sessions are not covered. And dollars need a price list that changes outside the repository.
