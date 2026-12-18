# Public skill repositories

Factual inventory of public Agent Skills repositories, installers, and security scanners. Metadata queried from the GitHub REST API on 2026-12-18 (`NONE` indicates no SPDX license detected by GitHub; `NOASSERTION` indicates a non-standard or multi-license file).

## Core repositories and directories (queried 2026-12-18)

| Repository | Stars | License | Default branch | Last push | Stated focus |
| --- | ---: | --- | --- | --- | --- |
| [mattpocock/skills](https://github.com/mattpocock/skills) | 351,404 | MIT | `main` | 2026-12-17 | Single-purpose engineering workflows (planning interviews, TDD, codebase design, writing for agents). |
| [obra/superpowers](https://github.com/obra/superpowers) | 340,095 | MIT | `main` | 2026-12-18 | Agentic skills framework and structured software development methodology. |
| [anthropics/skills](https://github.com/anthropics/skills) | 209,245 | NONE | `main` | 2026-12-17 | Public repository for Agent Skills (includes `frontend-design`, `webapp-testing`, `skill-creator`; individual folders carry licenses such as Apache-2.0). |
| [pbakaus/impeccable](https://github.com/pbakaus/impeccable) | 127,939 | Apache-2.0 | `main` | 2026-12-18 | Design vocabulary, critique/audit skills, and a rule detector for UI quality. |
| [addyosmani/agent-skills](https://github.com/addyosmani/agent-skills) | 125,554 | MIT | `main` | 2026-12-03 | Production engineering skills (API design, security, performance, observability, UI). |
| [emilkowalski/skills](https://github.com/emilkowalski/skills) | 66,500 | MIT | `main` | 2026-12-17 | UI motion, interaction, layout-shift, and mobile-web design engineering skills. |
| [vercel-labs/skills](https://github.com/vercel-labs/skills) | 44,134 | MIT | `main` | 2026-12-17 | Open Agent Skills CLI (`npx skills`) and lockfile tooling. |
| [github/awesome-copilot](https://github.com/github/awesome-copilot) | 42,244 | MIT | `main` | 2026-12-18 | Community-contributed instructions, agents, skills, and configurations. |
| [NVIDIA/SkillSpector](https://github.com/NVIDIA/SkillSpector) | 29,985 | Apache-2.0 | `main` | 2026-12-17 | Static and LLM-assisted security scanner for Claude Code, Codex, and MCP skills. |
| [agentskills/agentskills](https://github.com/agentskills/agentskills) | 28,240 | Apache-2.0 | `main` | 2026-11-04 | Specification and documentation for Agent Skills (`agentskills.io`). |
| [cloudflare/skills](https://github.com/cloudflare/skills) | 3,731 | Apache-2.0 | `main` | 2026-12-17 | Official Cloudflare Workers, Hyperdrive, D1, and `cf` CLI skills. |
| [cisco-ai-defense/skill-scanner](https://github.com/cisco-ai-defense/skill-scanner) | 2,856 | NOASSERTION | `main` | 2026-12-17 | Security scanner for Agent Skills. |
| [vercel-labs/web-interface-guidelines](https://github.com/vercel-labs/web-interface-guidelines) | 1,419 | MIT | `main` | 2026-10-05 | Guidelines for building web interfaces. |

## Standalone web skill catalogs and machine manifests (inspected 2026-12-18)

- **Kit Langton — [skills.kitlangton.com](https://skills.kitlangton.com/):** Publishes 8 single-file `SKILL.md` skills (`swarm`, `api-design`, `simplify`, `first-principles`, `decisions`, `catch-up`, `pr-brief`, `effect`) with `name` and `description` YAML frontmatter. Exposes the same set across four surfaces simultaneously: an interactive web reader with Copy `.md`, Download `SKILL.md`, and Source actions; direct raw Markdown URLs (`/skills/<name>/SKILL.md`); `/llms.txt` and `/llms-full.txt`; a JSON-LD `ItemList`; and a machine-readable `/.well-known/skills.json` manifest carrying word counts, byte counts, and SHA-256 hashes.

## Additional domain repositories (read 2026-12-13, updated 2026-12-18)

Additional vendor and domain skill repositories verified at specific commits in [SKILLS.md](../../SKILLS.md) on 2026-12-13, plus motion/design skill repositories verified on 2026-12-12 and 2026-12-18:

- **Go:** [JetBrains/go-modern-guidelines](https://github.com/JetBrains/go-modern-guidelines) (Apache-2.0), [samber/cc-skills-golang](https://github.com/samber/cc-skills-golang) (MIT), [cxuu/golang-skills](https://github.com/cxuu/golang-skills) (Apache-2.0), [go-delve/mcp-dap-server](https://github.com/go-delve/mcp-dap-server) (MIT).
- **TypeScript and web frameworks:** [Effect-TS/skills](https://github.com/Effect-TS/skills) (MIT, `155c50c`), [oxc-project/oxc](https://github.com/oxc-project/oxc) (MIT, `f6bebcc`), [vercel/next.js](https://github.com/vercel/next.js) (`skills/`, MIT, `b0abec7`), [honojs/skills](https://github.com/honojs/skills) (MIT, `e54ce51`), [microsoft/playwright-cli](https://github.com/microsoft/playwright-cli) (Apache-2.0, `9d4d8e9`), [shadcn-ui/ui](https://github.com/shadcn-ui/ui) (`skills/shadcn`, MIT, `c666d3c`), [antfu/skills](https://github.com/antfu/skills) (MIT).
- **Design, motion, and video:** [LottieFiles/motion-design-skill](https://github.com/LottieFiles/motion-design-skill) (MIT), [remotion-dev/skills](https://github.com/remotion-dev/skills), [Leonxlnx/taste-skill](https://github.com/Leonxlnx/taste-skill), [nexu-io/open-design](https://github.com/nexu-io/open-design), [Nutlope/hallmark](https://github.com/Nutlope/hallmark), [cathrynlavery/diagram-design](https://github.com/cathrynlavery/diagram-design), [zarazhangrui/frontend-slides](https://github.com/zarazhangrui/frontend-slides).
- **Infrastructure, security, and databases:** [trailofbits/skills](https://github.com/trailofbits/skills) (CC-BY-SA-4.0, 100 skills at `c8b8821`), [hashicorp/agent-skills](https://github.com/hashicorp/agent-skills) (MPL-2.0, `5e30fa5`), [antonbabenko/terraform-skill](https://github.com/antonbabenko/terraform-skill) (Apache-2.0, `f5a1959`), [docker/skills](https://github.com/docker/skills) (Apache-2.0, `8dda034`), [getsentry/skills](https://github.com/getsentry/skills) (Apache-2.0, `c6bfe45`), [basecamp/house-skills](https://github.com/basecamp/house-skills) (MIT, `e57c404`), [timescale/pg-aiguide](https://github.com/timescale/pg-aiguide) (Apache-2.0), [supabase/agent-skills](https://github.com/supabase/agent-skills) (MIT), [RedHatProductSecurity/prodsec-skills](https://github.com/RedHatProductSecurity/prodsec-skills) (Apache-2.0, 147 skills).
- **Docs, testing, and mobile:** [canonical/copilot-collections](https://github.com/canonical/copilot-collections) (Apache-2.0, `481cc93`), [currents-dev/playwright-best-practices-skill](https://github.com/currents-dev/playwright-best-practices-skill) (MIT, `0b75b58`), [expo/skills](https://github.com/expo/skills) (MIT, `6ec5639`), [callstackincubator/agent-skills](https://github.com/callstackincubator/agent-skills) (MIT, `59e9d17`), [VoltAgent/awesome-agent-skills](https://github.com/VoltAgent/awesome-agent-skills) (MIT, discovery directory).

## Coverage limits

- Live GitHub API counts were fetched on 2026-12-18 for the 13 repositories in the first table; repositories in the second section carry their 2026-12-13 commit pins and license observations without re-querying star counts.
