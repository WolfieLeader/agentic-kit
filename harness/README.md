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
| `.github/workflows/kit.yml` | `go tool kit check` on every pull request: the required status `Check`. |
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
- **MCP tools.** Each tool of a kit's server is allowed or denied with a reason. gopls's `go_vulncheck` is denied: it asks `vuln.go.dev`, and `kit audit` runs govulncheck.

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
```

`deny` and `ask` only tighten. Each `allow` loosens the kit, so it says why. Claude Code merges these lists with a person's own settings, so a person's `.claude/settings.local.json` still adds to them.

## Branch rules

The kit never calls GitHub. The owner applies the rules once, by hand:

```sh
jq 'del(.["//"])' .github/rulesets/main.json |
  gh api -X POST repos/OWNER/REPO/rulesets --input -
```

They require a pull request and the `Check` status from GitHub Actions, and refuse force-pushes and deletion of the default branch, with no one allowed around them. `kit.yml` has no `paths` filter: a required check that does not run leaves a pull request waiting.

## Not done

- A project without a `go.mod` gets no harness: the kit runs as a Go tool. The TypeScript kit decides how it runs there.
- Codex's guard covers shell commands only: its `apply_patch` edits and file reads are not checked.
- A leak scan of private names before a push, and the guard rows for self-approval and AI attribution in PR bodies, are left for later.
