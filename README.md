# agentic-kit

A framework for coding agents: deterministic checks, custom static analyzers, tool pins, execution guards, and lean on-demand skills that let agents build projects to a high standard and let people trust what they ship.

## Contents

- [ROADMAP.md](ROADMAP.md): what the kit holds and the order it gets built in.
- [atlases/](atlases/README.md): research catalogs on what public projects, companies, and skill ecosystems do, with verified sources. Facts only.
- [kits/](kits/README.md): the decisions per language — every linter rule on or off with a reason, a stack of picks, fixtures, custom analyzers, and a single `kit check` entrypoint. The [Go kit](kits/go/README.md) (targeting Go 1.27 and `golangci-lint v2.16.0`) plus [`kit-vet`](kits/go/analyzers/README.md) is the first.
- [tools/](tools/README.md): pinned, checksum-verified command-line tools for macOS and Ubuntu.
- [guard/](guard/README.md): cross-kit `agent-guard` hook for Claude Code and Codex that parses each shell command and fails closed. It stops an honest agent's costly mistakes: force pushes and pushes to the default branch, discarding work, skipping git hooks, shared GitHub changes, reading or printing secrets, recursive deletes of the home folder or project, infrastructure changes, deploys, publishes, database resets, and writes to its own settings. It is not a security boundary; a container or VM is.
- [harness/](harness/README.md): what `kit sync` writes for agents at the top of a repository: Claude Code and Codex settings and hooks (the guard, secret-read denies, a `kit check` at the end of each turn), MCP servers, a section of `AGENTS.md`, the CI workflows, and branch rules for the owner to apply.
- [evals/](evals/README.md): two-arm evals that run each instruction line or skill with and without it, and retire the ones that do not help.
- [skills/](skills/README.md): curated [external skills and agents catalog](skills/CATALOG.md) (with provenance, licenses, and vetting checklist) plus the AAIF `agentskills.io` `SKILL.md` validator in `kit check`.
