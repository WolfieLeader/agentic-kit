# Software factories, specifications, and agent harnesses

Public specifications, factory control planes, coding-agent harnesses, and multi-agent orchestrators surveyed on 2026-12-18 via GitHub API and official documentation pages.

## Open software-factory specifications

### Open Factory Spec (OFS)

- **Source:** https://www.warp.dev/open-source/open-factory-spec and https://github.com/warpdotdev/open-factory-spec (MIT, 1,635 stars, pushed 2026-12-17); example repository https://github.com/warpdotdev/warp-factory-examples (MIT, 179 stars, pushed 2026-12-17).
- **Format:** Declarative, version-controlled `factory.yaml` (`schemaVersion: v1alpha2` shown on https://www.warp.dev/factories) plus supporting directories covering six concerns:
  1. **Agents:** Foreman routing/orchestration agent plus specialized workers (`triage`, `planner`, `implementer`, `reviewer`).
  2. **Workflows (Blueprints):** `stages`, semantic `to` transitions (`when:` conditions), and human approval gates.
  3. **Automations & Webhooks:** Event triggers (Slack, Linear, Jira, GitHub, GitLab, Sentry signed webhooks, cron schedules).
  4. **Governance & Runners:** Encrypted per-run secrets, `credentialStrategy`, `mcpServers`, network egress policies, Linux/Mac/Windows cloud or self-hosted VPC runners.
  5. **Evaluation:** `scorers` (LLM-as-a-judge over completed conversations), `benchmarks` (replaying historical tasks against pinned repo + factory config), and `selfImprovement` (`failedRunThreshold`, observer agents opening PRs against factory config).
  6. **Components:** Versioned, shareable factory definitions across teams.
- **Commercial reference implementation:** Warp Factories (https://www.warp.dev/factories) — open across four stated layers: any MCP-capable coding agent (Warp, Claude Code, Codex, Cursor), any frontier or open-weight model per stage, Warp Cloud or self-hosted VPC compute, and zero-retention / customer-owned data storage.

### StrongDM Attractor

- **Repository:** https://github.com/strongdm/attractor (Apache-2.0, 1,379 stars, pushed 2026-03-17).
- **Description:** "nlspec of StrongDM's Attractor, a non-interactive Coding Agent sufficient for use in a Software Factory." Published as natural-language specifications intended to be implemented directly by coding agents.

### OpenAI Symphony

- **Repository:** https://github.com/openai/symphony (Apache-2.0, 28,515 stars, pushed 2026-09-15).
- **Description:** "Symphony turns project work into isolated, autonomous implementation runs, allowing teams to manage work instead of supervising coding agents."

## Coding-agent harnesses and orchestrators

Metadata queried from the GitHub REST API on 2026-12-18 (`NONE` indicates no SPDX license detected by GitHub; `NOASSERTION` indicates a non-standard or multi-license file).

| Repository | Stars | License | Default branch | Last push | Stated role / notable design |
| --- | ---: | --- | --- | --- | --- |
| [anomalyco/opencode](https://github.com/anomalyco/opencode) | 234,062 | MIT | `dev` | 2026-12-18 | Open-source coding agent; server-first architecture with typed SDK and plugin hooks (used inside Ramp Inspect). |
| [anthropics/claude-code](https://github.com/anthropics/claude-code) | 159,566 | NONE | `main` | 2026-12-18 | Terminal coding agent; supports `CLAUDE.md`, skills, subagents, hooks, and plugins. |
| [openai/codex](https://github.com/openai/codex) | 139,022 | Apache-2.0 | `main` | 2026-12-18 | Terminal coding agent; supports `AGENTS.md`, sandboxed execution, and cloud runs. |
| [earendil-works/pi](https://github.com/earendil-works/pi) | 127,639 | MIT | `main` | 2026-12-18 | AI agent toolkit: unified LLM API, agent loop, TUI, and coding agent CLI (formerly `badlogic/pi-mono`). |
| [aaif-goose/goose](https://github.com/aaif-goose/goose) | 57,836 | Apache-2.0 | `main` | 2026-12-18 | Open-source extensible AI agent (formerly `block/goose`; forked by Stripe for Minions). |
| [openai/symphony](https://github.com/openai/symphony) | 28,515 | Apache-2.0 | `main` | 2026-09-15 | Orchestration layer turning project work into isolated autonomous implementation runs. |
| [humanlayer/12-factor-agents](https://github.com/humanlayer/12-factor-agents) | 27,745 | NOASSERTION | `main` | 2025-09-21 | Twelve production engineering principles for LLM-powered software. |
| [anthropics/claude-quickstarts](https://github.com/anthropics/claude-quickstarts) | 22,757 | MIT | `main` | 2026-12-17 | Includes `autonomous-coding`, the reference initializer + coding-agent harness. |
| [gastownhall/gastown](https://github.com/gastownhall/gastown) | 19,143 | MIT | `main` | 2026-12-18 | Multi-agent workspace manager coordinating parallel workers across git worktrees (by Steve Yegge). |
| [humanlayer/humanlayer](https://github.com/humanlayer/humanlayer) | 13,058 | Apache-2.0 | `main` | 2026-12-06 | Multiplayer coding-agent workspace. |
| [warpdotdev/open-factory-spec](https://github.com/warpdotdev/open-factory-spec) | 1,635 | MIT | `main` | 2026-12-17 | Declarative specification for defining software factories as code (`factory.yaml`). |
| [OpenHands/software-agent-sdk](https://github.com/OpenHands/software-agent-sdk) | 1,536 | MIT | `main` | 2026-12-18 | Modular SDK for building software agents with OpenHands V1. |
| [strongdm/attractor](https://github.com/strongdm/attractor) | 1,379 | Apache-2.0 | `main` | 2026-03-17 | Natural-language specification (`nlspec`) for a non-interactive software-factory coding agent. |
| [poteto/noodle](https://github.com/poteto/noodle) | 1,010 | MIT | `main` | 2026-03-19 | Skill-driven agent orchestration. |
| [poteto/brainmaxxing](https://github.com/poteto/brainmaxxing) | 536 | MIT | `main` | 2026-02-27 | Persistent memory and skill-improvement patterns. |
| [poteto/verification-skill-example](https://github.com/poteto/verification-skill-example) | 323 | NONE | `main` | 2026-07-30 | Project-local verification skill and typed feature-map example. |
| [warpdotdev/warp-factory-examples](https://github.com/warpdotdev/warp-factory-examples) | 179 | MIT | `main` | 2026-12-17 | Example Warp Factories configurations defined as files. |
| [rails/ai-evals](https://github.com/rails/ai-evals) | 122 | MIT | `main` | 2026-12-17 | Corpus and evaluation tooling behind Agents on Rails. |
| [kenn-io/quixote](https://github.com/kenn-io/quixote) | 25 | MIT | `main` | 2026-12-16 | C++20 query engine built with coding agents; publishes its failure-driven `AGENTS.md` and `docs/development-goal.md`. |
| [bookingcom/temper](https://github.com/bookingcom/temper) | 6 | Apache-2.0 | `main` | 2026-12-17 | Evidence-judged gate harness requiring failing tests first, independent review, and three human approvals. |

## Coverage limits

- Commercial closed-source background-agent platforms (Devin, Cursor Cloud Agents, GitHub Copilot coding agent, Factory AI) are not included in the GitHub repository table because their control planes are not public repositories.
- Star counts reflect community attention, not production maturity or security review.
