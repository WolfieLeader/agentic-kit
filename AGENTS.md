# AGENTS.md

This repository is public. Keep all code, comments, fixtures, docs, commit messages, and PR text self-contained and free of private project names or internal references.

## Map

| Path | Owns |
| --- | --- |
| `README.md`, `ROADMAP.md` | Purpose, architecture, locked v1 scope, toolchain picks |
| `atlases/` | Facts-only, dated research catalogs (no decisions) |
| `kits/` | Per-ecosystem rule decisions, completeness tests, fixtures, templates |
| `guard/` | Standalone `agent-guard` shell-hook binary for Claude Code & Codex |
| `tools/` | Pinned, checksum-verified CLI installers (`tools.tsv`, `Brewfile`, `macos.sh`, `ubuntu.sh`) |
| `scripts/verify.ts` | Fast diff-aware (`pnpm verify`) and full (`pnpm verify --full`) repository checks |
| `.githooks/` | `commit-msg` (Conventional Commits, no AI trailers, no `main`) and `pre-push` (private-name scan, verify) |
| `SKILLS.md` | Curated external skills catalog and vetting checklist |

## Commands

- `pnpm verify` — fast, diff-aware offline checks on changed files. Run after every edit.
- `pnpm verify --full` — full offline suite across docs, shell, workflows, packages, and Go tests.
- `sh tools/check.sh` — verify `tools/tools.tsv`, `tools/Brewfile`, `tools/macos.sh`, and Go pins agree.
- `KIT_ONLINE=1 go test ./...` — online checks (Go proxy pick verification, `govulncheck`, online audits).
- In `kits/go`: `go run ./cmd/render` — regenerate `profiles/`, `LINTERS.md`, `STACK.md`, and generated fixtures after changing YAML sources.

## Rules

- **Strongest layer first:** enforce in types and architecture, then linter/custom rule, then tests, then prose. Never add a disable/skip comment when you can fix the cause or update a documented rule.
- **No hand-editing generated files:** edit YAML sources and run `go run ./cmd/render` in `kits/go` (and `go tool kit sync` while `agentic-kit.yaml` is still present during migration).
- **Exact tool parity:** keep `kits/go/decisions.yaml`, `kits/go/checks.yaml`, and `tools/tools.tsv` pinned to the same `golangci-lint` release.
- **Commits:** Conventional Commits, never on `main`, no AI/tool attribution lines.
- **Agent guard:** requires Claude Code v2.1.332+ (`onFailure: block` + `PreSkillShellCommand`). When `agent-guard` blocks a command, follow its guidance instead of rewording around it.
- **Codex note:** Codex runs hooks only before shell commands; never read secret files (`.env`, keys, credentials) or edit `.git/` with any tool.
