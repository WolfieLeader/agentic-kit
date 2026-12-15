# Agent harness

**What:** `go tool kit sync` writes the files a coding agent reads: Claude Code's and Codex's settings and hooks, the MCP servers, a section of `AGENTS.md`, the CI workflows, and the branch rules. `go tool kit sync -check`, a step of `kit check`, fails when one differs.

**Why:** a project gets the guard, the secret denies, a check at the end of every turn, and a required CI check with no setup, and they stay the same in every project that uses the kit.

**The one rule:** the kit's part of these files changes through the `harness` section of `agentic-kit.yaml`, never by hand.

## When it is written

When the `agentic-kit.yaml` at the top of a git repository has a `harness` section, `harness: {}` at the least. Sync writes it there from any folder of the repository: the top, or a Go module below it. It needs no `go.mod` at the top, so a repository with no Go has it too.

- A `harness` section in an `agentic-kit.yaml` below the top is an error: the harness is the repository's.
- With no section, sync and `sync -check` fail while a file the kit wrote is still there: agents would go on running its hooks. Add the section back, or take the kit's files, section and entries out.

## The kit the hooks run

The hooks run no `go` command. `kit sync` and `kit hooks` copy the running kit to `agentic-kit/bin/kit` in git's common folder, which every worktree of the clone shares, and the git hooks `post-checkout`, `post-merge` and `post-rewrite` copy it again, as a checkout may change its version. A hook finds the copy with `git rev-parse --path-format=absolute --git-common-dir` ([git](https://git-scm.com/docs/git-rev-parse#Documentation/git-rev-parse.txt---git-common-dir), Git 2.31 or later):

- A `go.mod` in a merge conflict, or a `go.work` above the project that leaves it out, makes every `go` command fail. A guard run with `go tool` then blocked every call, the ones that would fix `go.mod` too. The copy runs either way.
- A guarded call costs about 30 ms warm and 0.2 s on the first run of a new copy, where `go tool` cost 0.1 to 0.8 s warm and 11.7 s cold, past the 10 s timeout.
- Without the copy, the guard blocks with the one command that installs it: `go tool kit hooks`.
- The guard refuses writes to its own binary, and `Edit` is denied under `.git/agentic-kit/`.

## The files

| File | What it holds |
| --- | --- |
| `.claude/settings.json` | Secret-read denies, the guard and Stop hooks, attribution off. Shared with the project. |
| `.codex/config.toml` | The guard and Stop hooks, the MCP servers with their decided tools. |
| `.mcp.json` | The MCP servers for Claude Code: `gopls` for Go. Shared with the project. |
| `AGENTS.md` | The kit's section between `<!-- agentic-kit:begin` and `<!-- agentic-kit:end -->`. The project's text around it stays. |
| `CLAUDE.md` | Written as `@AGENTS.md` when missing. A project's own must keep that line, or be a link to `AGENTS.md`. |
| `.github/workflows/kit.yml` | `go tool kit check` on every pull request: the required status `Check`, with the pull request contract, the stacked-base rule and tree reuse. |
| `.github/workflows/audit.yml` | `go tool kit audit` daily and when a lockfile changes. |
| `.github/rulesets/main.json` | The branch rules for the default branch. |

Each file carries the marker `Written by kit sync` in its first two lines. Sync replaces a marked file and refuses one without the marker: move it aside, run sync, and bring back what the project needs through `agentic-kit.yaml`.

`.claude/settings.json` and `.mcp.json` are shared. The kit writes its entries into them and keeps the project's: its own keys such as `env`, its permission rules, its hooks and its MCP servers.

- The `"//kit"` key is the manifest: for each list the kit shares, how many entries at its head are the kit's, and for `mcpServers`, the names of the kit's servers. Claude Code's settings allow keys of their own at the top and not inside a rule or a hook, so the marks sit apart ([schema](https://www.schemastore.org/claude-code-settings.json)).
- The kit's entries come first, the project's after them. Sync replaces the kit's, drops one the kit no longer writes, keeps the project's, and drops a project entry that repeats one of the kit's. A second sync changes nothing, and `sync -check` fails when the kit's part differs.
- A project server with the name of one of the kit's is an error, not overwritten.
- The kit owns `$schema` and `attribution` whole.

Sync writes nothing when one file fails: a refused file leaves the others as they were.

### Claude Code

- **Secret denies.** `Read(...)` deny rules for every secret file the guard knows (`guard.Secrets()`), so the Read tool, `@` mentions and Edit refuse what the guard refuses in a shell. `.env` and `.dev.vars` rules are relative so that `Read(!**/*.example)` and the other templates carve out of them; the rest are anchored at `//`, so they hold outside the project too ([permissions](https://code.claude.com/docs/en/permissions)).
- **Git's own files.** `Edit` is denied on `.git/hooks/` and `.git/config`, where `core.hooksPath` would turn the hooks off, and on `.git/agentic-kit/`, where the kit the hooks run is.
- **Guard hook.** `PreToolUse` on `Bash|PowerShell|Read|Grep` and `PreSkillShellCommand` run `kit guard --grep-skips-ignored` from git's common folder, in shell form, with `onFailure: "block"`: a guard that fails to start blocks the call instead of letting it run ([hooks](https://code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails)).
- **Version.** Claude Code v2.1.332 or later: before v2.1.295 a guard that fails lets the call through (`onFailure`), and before v2.1.332 a skill's injected commands skip it (`PreSkillShellCommand`, [hooks](https://code.claude.com/docs/en/hooks#preskillshellcommand)). `requiredMinimumVersion` would enforce it, and it holds in managed settings only ([settings](https://code.claude.com/docs/en/settings-reference#requiredminimumversion)), so the kit's section of `AGENTS.md` states it.
- **Stop hook.** `kit hook-stop`: when the work tree has changes and `kit check -fast -quiet` fails, it answers `{"decision":"block"}` with the last 40 lines, once. On the next stop (`stop_hook_active`) it lets the turn end, so an agent cannot loop on a check it cannot fix.
- **Attribution off** in the object form (`commit`, `pr` empty, `sessionUrl` false). `"attribution": false` needs v2.1.281, and an older Claude Code skips the whole file.
- **`claudeMdExcludes`** keeps a dependency's `CLAUDE.md` and `AGENTS.md` under `node_modules` and `vendor` out of the context.
- **MCP tools.** Each tool of every server, the kits' and the project's, is allowed or denied by name, a denial with its reason. gopls's `go_vulncheck` is denied: it asks `vuln.go.dev`, and `kit audit` runs govulncheck. See [Every MCP tool decided](#every-mcp-tool-decided).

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
  pnpm: [docs/site]
```

`pnpm` names folders, from the top of the repository, where the `Check` job runs `pnpm install --frozen-lockfile` before `kit check`. The top itself is installed without asking when the project uses the TypeScript or HTML and CSS kit, whose checks run the npm tools its lockfile pins. `deny` and `ask` only tighten. Each `allow` loosens the kit, so it says why. Claude Code merges these lists with a person's own settings, so a person's `.claude/settings.local.json` still adds to them. A rule the project writes straight into `.claude/settings.json`, after the kit's, stays too, with no reason asked.

## Every MCP tool decided

An MCP tool that writes is a side effect no other check sees: the guard reads shell commands only. So every tool of every server the harness configures is decided:

- `allow` lists the tools agents call without asking. Each must be marked read-only by its server (`annotations.readOnlyHint`).
- `deny` lists every other tool by name, with why. Claude Code gets an `mcp__<server>__<tool>` deny rule; Codex enables only the allowed tools.
- `go tool kit audit` starts each server, lists its tools (`tools/list`), and fails on a tool with no decision, an allowed tool not marked read-only, and a decision about a tool that is gone. It is online, since a server's release changes its tools and its first start may download it.

Servers run over standard input and output. A server that needs a secret in its environment is not supported yet.

## CI

`kit.yml` posts one status, `Check`, which the branch rules require. Adding a check never edits the branch rules: it goes inside `kit check`. Its steps:

1. **Pull request contract** (`go tool kit ci contract`). A pull request that changes a critical path needs the `critical` label, which the owner adds after reading the diff. The kit's paths: `.github/**`, `.claude/**`, `.codex/**`, `.mcp.json`, `.githooks/**`, `.husky/**`, `agentic-kit.yaml`, `.golangci.yml`, every `go.mod`, `go.sum`, `package.json`, `pnpm-lock.yaml`, `package-lock.json`, `yarn.lock`, and `migrations/**`; `harness.critical` adds the project's. Adding or removing a label runs the check again.
2. **Stacked base** (`go tool kit ci base`). A pull request into a branch other than the default fails until that exact base commit has a passing `Check` from GitHub Actions. A stack cannot carry an unchecked base into the default branch.
3. **Same tree checked** (`go tool kit ci tree`). When a passing run of `kit.yml` already checked a commit with the same git tree, the tools and `kit check` are skipped and the status passes. A rebase that changes no file, a new label, or a merge of an up-to-date branch costs seconds. The job checks out the pull request's own commit, not GitHub's merge preview, so its tree is the one a later run finds.

`kit check` also holds the workflows to the CI rules (the `entrypoint` step): a workflow with a required job has no `paths`, `paths-ignore` or `branches-ignore` filter, and a step the kit did not write never runs `golangci-lint`, `go test` or `go vet` itself, only `go tool kit check`, which runs them with the pinned configuration.

## Codex skills

Codex reads `.agents/skills` and follows a link to a folder ([skills](https://developers.openai.com/codex/skills)). A project with skills for both agents keeps them in `.claude/skills` and links each one, or the whole folder, from `.agents/skills`. The `skill mirror` step of `kit check` fails, in any folder with both, when a skill is in one and not the other, when a copy differs, or when a link leads nowhere.

## Private names before a push

The `pre-push` hook scans what the push sends that no remote has yet (`git log -p HEAD --not --remotes`): author and committer names and emails, commit messages, added lines and new paths. Removed lines are left out. The terms live in `.git/info/private-terms`, one regular expression per line, matched in any letter case. Git never tracks that folder, and every worktree of the clone shares it. A failure names the commit, the file and line, and the line of the terms file, never the term.

With no terms file, the push fails when it goes to a repository anyone can read. For GitHub the hook asks [`GET /repos/{owner}/{repo}`](https://docs.github.com/en/rest/repos/repos#get-a-repository) without credentials: `200` with `"private": false` is public, and `404` means a stranger cannot see it. A local remote is private. Another host, or an answer it cannot read, counts as public. An empty file says the repository has no private names.

## Branch rules

The kit never changes GitHub's settings. The owner applies the rules once, by hand:

```sh
jq 'del(.["//"])' .github/rulesets/main.json |
  gh api -X POST repos/OWNER/REPO/rulesets --input -
```

They require a pull request and the `Check` status from GitHub Actions, allow the merge method only, and refuse force-pushes and deletion of the default branch, with no one allowed around them. Merge only: the commits that passed land as they are, and the merge of an up-to-date branch keeps a tree a passing run checked. `kit.yml` has no `paths` filter: a required check that does not run leaves a pull request waiting. `audit.yml` passes the workflow's `GH_TOKEN` to `kit audit`, whose `zizmor online` and `release age` ask the GitHub API.

## Not done

- In a repository with no `go.mod` at the top, the agent hooks work, and the CI workflows and the commands the section names still run `go tool kit` from the top. The TypeScript kit decides how the kit runs there.
- A Go module below the top gets the harness, without its picks or `gopls`: the harness renders the kits of the `agentic-kit.yaml` at the top.
- The hooks run in `sh`. On Windows, Claude Code runs them in Git Bash, or in PowerShell without it, where they fail and block.
- Codex's guard covers shell commands only: its `apply_patch` edits and file reads are not checked.
- The leak scan reads commits, not the text of a pull request or issue.
