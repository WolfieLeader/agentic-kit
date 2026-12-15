<!-- agentic-kit:begin. Written by kit sync from agentic-kit.yaml. Do not edit: change agentic-kit.yaml and run `go tool kit sync`. -->
## Agentic kit

### Commands

- `go tool kit check -fast -quiet`: the offline checks that read files. Run it after each change.
- `go tool kit check`: every offline check, the tests too. The pre-push hook runs it.
- `go tool kit fix`: the safe mechanical fixes.
- `go tool kit sync`: rewrite the kit's files after a change to `agentic-kit.yaml`.
- `go tool kit hooks`: write the git hooks, and install the kit that the agent hooks run, once per clone.

### Rules

- The kit writes `.codex/config.toml`, `.github/workflows/kit.yml`, `.github/workflows/audit.yml`, `.github/rulesets/main.json`, the section of this file between the `agentic-kit` markers, and the entries of `.claude/settings.json` and `.mcp.json` that their `//kit` key counts and names. Do not edit them: change `agentic-kit.yaml` and run `go tool kit sync`. `kit check` fails when one differs. Add the project's own entries after the kit's.
- Claude Code v2.1.332 or later. Before v2.1.295 a guard that fails to run lets the call through (code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails), and before v2.1.332 a skill's injected commands skip it (code.claude.com/docs/en/hooks#preskillshellcommand).
- No comment turns a check off. An exception goes in `agentic-kit.yaml`, names what it lifts, and says why.
- When `agent-guard` blocks a command, do what its message says instead. Rewording a command until the guard lets it pass is not a fix.
- When a stop hands back a failing `kit check`, fix the cause, or say plainly that the check is red and why you stop.
- Commits: Conventional Commits, no AI attribution, never on `main`. The `commit-msg` hook checks them.
- Pull requests: one that changes a workflow, the agents' settings, `agentic-kit.yaml`, a lockfile or a migration needs the `critical` label, which the owner adds after reading it.

### Go picks

One pick per job. The linter refuses what a pick replaces, and its message names the pick.

- JSON: encoding/json/v2.
- YAML: go.yaml.in/yaml/v4.

### Codex

Codex runs the guard only before shell commands, and runs the command when the guard fails to start. Do not read secret files (`.env`, keys, credentials) with any tool, and do not edit files under `.git`.
<!-- agentic-kit:end -->
