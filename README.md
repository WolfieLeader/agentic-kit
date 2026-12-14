# agentic-kit

A framework for coding agents: deterministic checks, custom static analyzers, tool pins, execution guards, and lean on-demand skills that let agents build projects to a high standard and let people trust what they ship.

## Contents

- [ROADMAP.md](ROADMAP.md): what the kit holds and the order it gets built in.
- [atlases/](atlases/README.md): research catalogs on what public projects, companies, and skill ecosystems do, with verified sources. Facts only.
- [kits/](kits/README.md): the decisions per language — every linter rule on or off with a reason, a stack of picks, fixtures, custom analyzers, and a single `kit check` entrypoint. The [Go kit](kits/go/README.md) (targeting Go 1.27 and `golangci-lint v2.16.0`) plus [`kit-vet`](kits/go/analyzers/README.md) is the first.
- [tools/](tools/README.md): pinned, checksum-verified command-line tools for macOS and Ubuntu.
- [guard/](guard/README.md): cross-kit `agent-guard` `PreToolUse` and `PreSkillShellCommand` guard that parses each shell command and fails closed: it blocks destructive git and GitHub mutations, reading or printing secrets, recursive deletes outside the project, infrastructure changes, deploys and publishes, database resets, remote execution, destructive Docker commands, tampering with its own hooks, and AI attribution trailers.
- [skills/](skills/README.md): curated [external skills and agents catalog](skills/CATALOG.md) (with provenance, licenses, and vetting checklist) plus the AAIF `agentskills.io` `SKILL.md` validator in `kit check`.
