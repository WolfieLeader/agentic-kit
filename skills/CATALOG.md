# External Skills and Agents Catalog

Curated public skill and agent repositories worth consulting or selectively adopting alongside `agentic-kit`. Metadata verified on 2026-12-10; research notes and rule-to-enforcement extractions live in [atlases/go-lint/skills-and-harnesses.md](../atlases/go-lint/skills-and-harnesses.md).

## Go debugging, profiling, and idioms

| Repository / URL | License | What it brings | How to use with `agentic-kit` |
| --- | --- | --- | --- |
| [go-delve/delve](https://github.com/go-delve/delve) | MIT | Standard Go source-level debugger (`dlv v1.27.2`), including built-in DAP server (`dlv dap`). | Pinned in [tools/tools.tsv](../tools/tools.tsv) for breakpoint debugging without print statements. |
| [go-delve/mcp-dap-server](https://github.com/go-delve/mcp-dap-server) | MIT | Official Delve MCP bridge to DAP (13 tools, loopback-only socket, `source`/`binary`/`core`/`attach` modes, 4 debug playbooks in `skills/`). | Add as a local stdio MCP server and adopt its upstream `skills/debug-*.md` playbooks directly. |
| [JetBrains/go-modern-guidelines](https://github.com/JetBrains/go-modern-guidelines) | Apache-2.0 | 54 versioned Go 1.18–1.27 guidelines with `FEATURES.md` mapping which items `modernize` covers. | Reference for non-lintable Go 1.27 idioms (`encoding/json/v2`, stdlib `uuid`, generic methods); mechanical rewrites are enforced by `golangci-lint` + `kit-vet`. |
| [JetBrains GoLand `goland-debugger`](https://blog.jetbrains.com/go/2026/12/09/goland-debugger-skill/) | IDE skill | Breakpoint-first debugging protocol over GoLand/Delve MCP tools; sample setup at [goland-documentation-samples](https://github.com/JetBrains/goland-documentation-samples/tree/main/debuggerSkillSetup). | Use directly inside GoLand 2026.3.1+ (or pair with `go-delve/mcp-dap-server` outside GoLand). |
| [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang) | MIT | 46 modular Go skills routed by `golang-how-to` covering safety, concurrency, database, testing, performance/profiling, troubleshooting, and `gopls`. | Use selectively for workflow/profiling guidance; static rules are already enforced by `golangci-lint` and `kit-vet`. |
| [cxuu/golang-skills](https://github.com/cxuu/golang-skills) | Apache-2.0 | 16 Go skills distilled from Google/Uber/Effective Go with single-owner rule mapping (`docs/RULE_OWNERSHIP.md`) and AST helper scripts. | Reference for single-owner rule discipline when extending custom checks. |

## Cross-language engineering workflows and agents

| Repository / URL | License | Notable skills / focus | Best fit |
| --- | --- | --- | --- |
| [mattpocock/skills](https://github.com/mattpocock/skills) | MIT | Focused single-purpose engineering workflows (`/grill-me`, `/tdd`, codebase-design, domain-modeling, handoff, writing-for-agents). | Planning, design interviews, TDD loops, and concise agent instructions across any language. |
| [poteto/noodle](https://github.com/poteto/noodle) · [poteto/how](https://github.com/poteto/how) · [poteto/verification-skill-example](https://github.com/poteto/verification-skill-example) · [poteto/brainmaxxing](https://github.com/poteto/brainmaxxing) | MIT (`noodle`) | Skill-driven orchestration (`noodle`), codebase architecture explainers (`how`), typed feature-map verification (`verification-skill-example`), and memory/skill refinement (`brainmaxxing`). | Multi-step verification workflows and project-local architecture discovery. |
| [skills.kitlangton.com](https://skills.kitlangton.com/) ([kitlangton/skills](https://github.com/kitlangton/skills)) | MIT | `swarm`, `api-design`, `simplify`, `first-principles`, `decisions`, `catch-up`, `pr-brief`, and production `effect` (Effect v4 for TypeScript). | API/design simplification, PR briefs, and upcoming TypeScript/Effect kit alignment. |
| [addyosmani/agent-skills](https://github.com/addyosmani/agent-skills) | MIT | Production engineering skills for API design, security checklists, performance, observability, and frontend UI. | Architecture and web/UI design checklists alongside language-specific linters. |
| [obra/superpowers](https://github.com/obra/superpowers) | MIT | Structured engineering workflow skills: systematic debugging, verification before completion, planning, and receiving code review. | Process discipline for complex multi-PR changes. |
| [timescale/pg-aiguide](https://github.com/timescale/pg-aiguide) | Apache-2.0 | PostgreSQL indexing, schema, migration, and query-safety skills plus an MCP documentation server. | Deep PostgreSQL schema/query design paired with `squawk`, `sqlc`, and `kit check`'s `migrations` guard. |

## Adoption checklist

Before enabling any external skill or agent in a repository:

1. **Prefer deterministic checks first.** If a skill rule can be enforced by `golangci-lint`, `kit-vet`, `squawk`, `sqlc`, `buf`, or `agent-guard`, enforce it there instead of loading prose into context.
2. **Audit every bundled script and hook.** Read all shell/Go/Python scripts and MCP server settings before installing; reject anything that phones home or weakens local hooks.
3. **Check the license and pin a commit or release tag.** Do not pull mutable `main` branches into CI or developer setups blindly.
4. **Keep the active skill surface small.** Load only the handful of skills relevant to the current repository so trigger descriptions stay sharp and token overhead stays low.
5. **Validate project-local skills.** Run `kit check -fast` so any `SKILL.md` committed to a repository stays compliant with AAIF `agentskills.io` frontmatter rules.
