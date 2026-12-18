# CLIs vs. MCP servers vs. Code Mode

Recorded engineering observations comparing plain shell CLIs, Model Context Protocol (MCP) servers, and Code Mode tool execution for coding agents. Quotes are verbatim from the cited primary sources.

## Plain CLIs first

- **Armin Ronacher, "Agentic Coding Recommendations"**, 2025-06-12, https://lucumr.pocoo.org/2025/6/12/agentic-coding/ (read 2026-12-18):
  - "The reason I barely use it is because Claude Code is very capable of just running regular tools. So MCP for me is really only needed if I need to give Claude access to something that finds too hard to use otherwise. A good example for this is the playwright-mcp for browser automation."
  - "In general I really only start using MCP if the alternative is too unreliable. That's because MCP servers themselves are sometimes not super reliable and they are an extra thing that can go wrong. Trying to keep things very simple. My custom tools are normal scripts that it just runs."
- **Grok Build (SpaceXSI), "Reinventing the SDLC around superintelligence"**, 2026-12-14, https://grok.com/news/reinvent-the-sdlc-around-superintelligence (read 2026-12-18):
  - "A small CLI that drives the app and captures evidence can be more useful than pages of instructions about where to click."
- **OpenAI, "Harness engineering"**, 2026-02-11, https://openai.com/index/harness-engineering/ (read 2026-12-18):
  - "Codex uses our standard development tools directly (gh, local scripts, and repository-embedded skills) to gather context without humans copying and pasting into the CLI."

## Centralized, curated MCP servers

- **Stripe, "Minions — Part 2"**, 2026-02-19, https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2 (read 2026-12-18):
  - Operates **Toolshed**, a central internal MCP server hosting nearly **500 MCP tools** across internal systems and SaaS platforms.
  - "Agents perform best when given a 'smaller box' with a tastefully curated set of tools, so we configure different agents to request only a subset of Toolshed tools relevant to their task."
  - Deterministically pre-runs relevant MCP tools over likely links before a minion loop starts to hydrate context without burning agent turns.

## Code Mode (writing code to call MCP/tools)

- **Cloudflare (Kenton Varda and Sunil Pai)** (recorded in [typescript/companies.md](../typescript/companies.md#cloudflare), read 2026-12-13):
  - "LLMs are better at writing code to call MCP, than at calling MCP directly."
- **Boris Tane, "How I Use Claude Code"**, 2026-02-11, https://boristane.com/blog/how-i-use-claude-code/ (read 2026-12-18):
  - "(If you must wire up MCPs, code mode at least keeps their results out of the context window.)"
- **Kit Langton** (`kitlangton/rune`, read 2026-12-18):
  - Publishes `rune` ("A confined TypeScript-shaped code mode runtime for Effect-native tools") alongside `swarm` on https://skills.kitlangton.com/ ("Run a multi-stage Code Mode `agent()`/`llm()` swarm").
