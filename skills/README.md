# Skills

On-demand [AAIF `agentskills.io`](https://agentskills.io) `SKILL.md` modules for workflows that static linters and analyzers cannot verify.

Every deterministic Go rule lives in `golangci-lint`, [`kit-vet`](../kits/go/analyzers/README.md), [`agent-guard`](../guard/README.md), or `kit check` — never duplicated as prose here.

## Included skills

| Skill | Purpose |
| --- | --- |
| [go-debug](go-debug/SKILL.md) | Breakpoint root-cause debugging with Delve (`dlv`), `go-delve/mcp-dap-server`, or GoLand debugger tools. |
| [go-profile](go-profile/SKILL.md) | Measurement-first CPU, heap/alloc, contention, and Go 1.27 `goroutineleak` profiling + `benchstat`. |
| [go-modern](go-modern/SKILL.md) | Non-lintable Go 1.27 idioms (`encoding/json/v2`, stdlib `uuid`, generic methods, `testing/synctest`). |
| [go-review](go-review/SKILL.md) | Read-only cross-file semantic review (BOLA/IDOR, transactions, concurrency, wire/schema compatibility). |
| [add-check](add-check/SKILL.md) | Defect-to-check promotion protocol following the trust ladder. |

## External skills and agents

See [CATALOG.md](CATALOG.md) for curated external skill and agent repositories with provenance, licenses, and adoption guidance.

## Validation

`kit check -fast` automatically validates every `SKILL.md` under `skills/`, `.claude/skills/`, and `.agents/skills/` for valid YAML frontmatter, allowed keys, kebab-case `name` matching the directory name (≤ 64 chars), concise `description` (≤ 250 chars), uniqueness, and non-empty body.
