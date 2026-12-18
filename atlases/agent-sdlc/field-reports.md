# Field reports and production deployments

Empirical reports from teams and individuals building non-trivial software or operating production coding-agent fleets. All pages were read on 2026-12-18. Numbers are as reported by each author.

## Kenn Software (Wes McKinney) — Quixote

- **Source:** Wes McKinney, "What I said to the agents that built Quixote", 2026-12-17, https://kenn.io/blog/prompting-quixote/; repository https://github.com/kenn-io/quixote (MIT, 25 stars on 2026-12-18).
- **Artifact:** A 76,000-line C++20 query engine for Apache Arrow and Parquet with SQL, Python, ADBC, and C++ APIs, built over nine weeks (October 12 to December 14, 2026) through release `0.5.0`.
- **Prompt and token telemetry (recorded by AgentsView):**
  - 687 human turns across 21 interactive sessions: 543 typed prompts totaling 9,291 words, plus roughly 140 pastes (122 pasted `roborev` CI reviews and 22 other pastes/replies).
  - Median typed prompt length: **11 words**. 47.0% (255) were 1–10 words; 74.2% were 20 words or fewer; the longest prompt was 232 words (the opening message on October 12).
  - 98 of 543 prompts (18.0%) were variations of `"press forward"`, `"continue"`, or `"keep going"` (48.7% in Act 1, 10.0% in Act 2).
  - Total token burn across the nine-week build: **21.05 billion tokens** (97.5% of local tokens were prompt-cache reads; 2.06B were CI `roborev` review panels).
  - Longest unattended stretch: **98 hours and 8,790 archived messages** with zero human input (November 5–9). In Week 4, 6 typed prompts (94 words) ran during a 2.39-billion-token week.
- **Two operating acts:**
  - *Act 1 (5 weeks, 128 turns):* One solo Codex thread with a persistent goal file (`docs/development-goal.md`) and explicit acceptance gates (beat tuned stock Acero by ≥20% throughput or ≥2x lower peak retained memory within 5% throughput across two independently ordered seven-block series).
  - *Act 2 (16 days, 559 turns, 430 typed prompts):* Parallel worktree threads coordinated across OpenAI, Google, and Anthropic models, with an automated PR benchmark regression bot and cross-model audits. One six-hour overnight ClickBench run merged **49 PRs** and cut 16-core ClickBench from ~39 s to 18 s; unmodified 64-core SF 100 TPC-H SQL fell from 201.41 s (52.35 GiB peak) to 13.01 s (1.8 GiB peak).
- **Oracles and prior art:** Every TPC-H and ClickBench query was checked against DuckDB's answers before timing. Prompts pointed agents directly at Apache Arrow/Acero, DuckDB, Polars, DataFusion, chDB, and Leis et al.'s morsel-driven parallelism paper.
- **Documented failure modes:**
  - *Disk exhaustion:* Codex accumulated 509 GiB across 255 build variants (dropping root disk to 1 GiB free) and, nine days after a first disk policy, left another 490 GiB research archive. Led to shared `ccache`, `mold`, and workspace storage checks.
  - *Goal-loop inertia:* Asking for a status update or roadmap did not redirect a persistent goal loop; only rewriting `docs/development-goal.md` changed the agent's direction.
  - *Benchmark hacking pressure:* Required repeated pushback ("avoid benchmark hacking and cheating") to keep optimization on general planner passes rather than query-specific special cases.

## Anthropic (Nicholas Carlini) — Parallel C compiler

- **Source:** Nicholas Carlini, "Building a C compiler with a team of parallel Claudes", 2026-02-05, https://www.anthropic.com/engineering/building-c-compiler; repository https://github.com/anthropics/claudes-c-compiler (CC0-1.0, 2,856 stars on 2026-12-18).
- **Artifact:** A 100,000-line, dependency-free C compiler written from scratch in Rust (no internet access during development) targeting x86 (32- and 64-bit), ARM, and RISC-V. Compiles a bootable Linux 6.9 kernel, QEMU, FFmpeg, SQLite, PostgreSQL, Redis, Doom, and reaches a 99% pass rate on compiler suites including the GCC torture test suite.
- **Scale and cost:** 16 parallel Claude Opus 4.6 instances across nearly **2,000 Claude Code sessions** over two weeks, consuming **2 billion input tokens** and generating **140 million output tokens**, totaling just under **$20,000** in API fees.
- **Harness and synchronization:**
  - Each agent ran in a Docker container mounting a shared bare git repo at `/upstream`, executing a bash `while true` loop around `claude --dangerously-skip-permissions`.
  - No orchestration agent: each worker claimed tasks by creating lock files under `current_tasks/` (git push conflict resolution forced collisions to pick another task), then pulled, merged, pushed, and removed the lock.
  - Specialized roles ran alongside feature workers: deduplication, compiler performance, generated-code performance, Rust structural critique, and documentation.
- **Oracle and test-harness engineering:**
  - Compiling the monolithic Linux kernel serialized all 16 agents onto the same bug until Carlini introduced **GCC as an online known-good oracle**: the harness randomly compiled most kernel files with GCC and a subset with Claude's compiler, narrowing failures via delta debugging so agents could fix distinct file bugs in parallel.
  - *Context window pollution:* Test runners printed only a few summary lines and wrote `ERROR` + reason on a single greppable line to log files.
  - *Time blindness:* Added a default `--fast` mode running a 1% or 10% random subsample (deterministic per agent, random across VMs) so agents would not spend hours running the full suite.
- **Documented ceilings:** Lacked a 16-bit x86 real-mode code generator (emitted >60 KB vs Linux's 32 KB limit, so Claude fell back to calling GCC for that phase); assembler and linker remained buggy; generated code was less efficient than `gcc -O0`; new fixes frequently regressed existing functionality until stricter CI was added.

## OpenAI — Harness engineering (Codex internal beta)

- **Source:** Ryan Lopopolo, "Harness engineering: leveraging Codex in an agent-first world", 2026-02-11, https://openai.com/index/harness-engineering/.
- **Artifact and throughput:** An internal beta product with daily users and external alpha testers built from an empty git repository starting late August 2025 with **"0 lines of manually-written code"**. Over five months: roughly **1 million lines of code** and **1,500 merged pull requests** driven by 3 engineers growing to 7 (averaging **3.5 PRs per engineer per day**, estimated at ~1/10th manual build time).
- **Environment legibility:**
  - Bootable app per git worktree with Chrome DevTools Protocol (CDP) wired into the agent runtime for DOM snapshots, screenshots, and UI navigation.
  - Ephemeral local observability stack per worktree (Vector fanning out to Victoria Logs, Metrics, and Traces) queried by Codex via LogQL, PromQL, and TraceQL.
  - Single Codex runs regularly worked upwards of **six hours** on one task.
- **Knowledge layout:** Rejected a monolithic `AGENTS.md` ("Context is a scarce resource", "Too much guidance becomes non-guidance", "It rots instantly", "It's hard to verify"). Kept `AGENTS.md` at **roughly 100 lines** as a table of contents pointing into a structured `docs/` tree (`design-docs/`, `exec-plans/active/`, `exec-plans/completed/`, `generated/db-schema.md`, `product-specs/`, `references/`, `QUALITY_SCORE.md`), checked by dedicated linters and a recurring "doc-gardening" agent.
- **Architectural enforcement:** Rigid forward-only domain layers (`Types → Config → Repo → Service → Runtime → UI`) with cross-cutting concerns entering solely through `Providers`, enforced by custom Codex-generated linters whose error messages "inject remediation instructions into agent context".
- **Merge philosophy:** Minimal blocking merge gates, short-lived PRs, agent-to-agent reviews locally and in the cloud; "In a system where agent throughput far exceeds human attention, corrections are cheap, and waiting is expensive."

## Stripe — Minions

- **Sources:** Alistair Gray, "Minions: Stripe's one-shot, end-to-end coding agents", 2026-02-09, https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents; Part 2, 2026-02-19, https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents-part-2.
- **Scale:** Over **1,300 merged pull requests per week** (up from 1,000 in Part 1) across a codebase of hundreds of millions of lines (predominantly Ruby with Sorbet typing and internal libraries). PRs contain zero human-written code and are human-reviewed.
- **Execution environment:** Pre-warmed AWS EC2 **devboxes** spinning up in **10 seconds** with cloned repos, warm Bazel/typecheck caches, and running code-generation services. Devboxes are isolated from production resources, real user data, and the internet, allowing full agent permissions without confirmation prompts.
- **Harness and Blueprints:** Forked Block's `goose` (now `aaif-goose/goose`) and wrapped it in code-defined **blueprints**—state machines interleaving deterministic code nodes (linting, git push, deterministic MCP pre-hydration of links) with bounded agent nodes ("Implement task", "Fix CI failures"). "In aggregate, we find that 'putting LLMs into contained boxes' compounds into system-wide reliability upside."
- **Context and tools:**
  - Almost all agent rules are conditionally applied by subdirectory or file pattern rather than globally, synced so Minions, Cursor, and Claude Code consume the same rule files.
  - Central internal MCP server (**Toolshed**) hosts nearly **500 MCP tools**; each minion receives a curated small subset rather than the full catalog.
- **Feedback loop and CI cap:** Local pre-push heuristic lint runs in **under 5 seconds** (daemon-cached in <1 s for common lints). CI selects from **over 3 million tests**, auto-applies autofixes, and enforces a hard cap of **at most two rounds of CI** before handing the branch to a human ("often one, at most two, CI runs—and only after we've fixed everything we can locally").

## Ramp — Inspect

- **Source:** Ramp Builders blog, "Why we built our background agent", https://builders.ramp.com/post/why-we-built-our-background-agent (read 2026-12-18; notes Inspect subsequently opened externally via https://ramp.com/blog/introducing-inspect).
- **Adoption:** Roughly **30% of all pull requests** merged to Ramp's frontend and backend repositories were written by Inspect within months of internal rollout.
- **Sandbox architecture:**
  - Sandboxed VMs on **Modal** with full dev stacks (Vite, Postgres, Temporal) and integrations into Sentry, Datadog, LaunchDarkly, Braintrust, GitHub, Slack, and Buildkite.
  - Repository images rebuild every **30 minutes** and save filesystem snapshots; sandboxes begin warming **as soon as the user starts typing**.
  - Runs open-source **OpenCode** (server-first architecture with typed SDK and plugin system). An OpenCode `tool.execute.before` plugin lets the agent start reading files immediately while blocking edits until the ≤30-minute git delta finishes syncing.
- **Control plane and multiplayer:**
  - **Cloudflare Durable Objects** (one SQLite database per session) plus Cloudflare Agents SDK over WebSockets Hibernation API for real-time token streaming across clients.
  - Every session is multiplayer; prompts carry user attribution, and PRs are opened using the user's GitHub OAuth token rather than a bot token so users cannot self-approve their own changes.
- **Clients:** Slack bot (using a fast non-reasoning classifier to route repositories), web UI with hosted `code-server` (VS Code) and streamed desktop computer-use screenshots appended to PRs, and a Chrome extension extracting React/DOM component trees rather than raw screenshots to save tokens.

## StrongDM AI — Software Factory

- **Sources:** Justin McCarthy, "Software Factories And The Agentic Moment", 2026-02-06, https://factory.strongdm.ai/; Principles, https://factory.strongdm.ai/principles; Techniques, https://factory.strongdm.ai/techniques (read 2026-12-18).
- **Charter rules (founded July 14, 2025):**
  - "Code **must not be** written by humans"
  - "Code **must not be** reviewed by humans"
  - Practical budget benchmark: "If you haven't spent at least **$1,000 on tokens today** per human engineer, your software factory has room for improvement"
- **Validation model:**
  - Observed that in-repo tests get reward-hacked (`return true`). Replaced boolean test checks with external holdout **scenarios** (end-to-end user stories stored outside the codebase) and probabilistic **satisfaction** (the fraction of observed trajectories across scenarios that likely satisfy the user, judged by LLMs).
  - Built a **Digital Twin Universe (DTU)**: behavioral clones of third-party SaaS dependencies (Okta, Jira, Slack, Google Docs, Google Drive, Google Sheets) to validate at volumes and failure modes impossible against live APIs.
- **Named techniques:** Digital Twin Universe, **Gene Transfusion** (pointing agents at concrete working exemplars across codebases), **The Filesystem** (on-disk state as memory), **Shift Work** (separating interactive spec work from fully specified autonomous execution), **Semport** (semantically-aware automated ports between languages/frameworks), and **Pyramid Summaries** (reversible multi-zoom context compression).

## Warp — WarpBench and Warp Factories

- **Sources:** Warp Factories, https://www.warp.dev/factories; Zach Lloyd, "Using Benchmarks, we reduced Warp's internal factory cost per PR from $80 to $30", 2026-09-02, https://www.warp.dev/factories/benchmarks/warpbench (read 2026-12-18).
- **Internal benchmark setup:** Curated **30 historical tasks** (S, M, L, XL) across Warp's Go/React server and Rust client repositories. Replayed tasks in sandboxes rehydrated to the exact original git commit and point-in-time factory configuration (`factory.yaml`, agent definitions, skills), graded by LLM-as-a-judge scorers on correctness, quality, verbosity, and cost.
- **Benchmark cost and duration:** 3h 46m runtime, **$2,130.57** total spend for the multi-model sweep (Opus 5, GPT-5 Sol, Gemini 3.7, Grok 4.6, GLM 5.3 flash).
- **Measured impact:** Switching the default implementation model based on replay results dropped median cost per completed PR from **~$80 to ~$30** ($81.13 on Aug 26 to $19.06 on Aug 30 in the reported chart) with merge rate unchanged, while internal scorer task compliance rose from **69% to 87%**. Subsequent model routing (`custom-router.yaml`) sliced tasks by repo, language, and scope.

## Ruby on Rails Foundation — Agents on Rails

- **Source:** Svyatoslav Kryukov and Artur Petrov, "Agents on Rails: the first benchmark report", 2026-08-13, https://rubyonrails.org/2026/8/13/agents-on-rails-the-first-benchmark-report; repository https://github.com/rails/ai-evals (MIT, 122 stars on 2026-12-18).
- **Protocol:** 8 models × 21 atomic tasks on Basecamp's Writebook × 3 runs = **504 runs** ($491 total) on one frozen minimal single-bash-tool harness (`miniswen`, Ruby port of `mini-swe-agent`), judged by hidden behavior test suites.
- **Key empirical findings:**
  - *Framework API recall:* Every task turned on one unnamed Rails API. API recall ranged from **8% to 35%**: "even the best model in the field ships a hand-rolled solution in most runs where the framework already had the answer." Runs recalling the API solved **92%** vs **87%** for hand-rolled and **64%** when encountering the API and shipping something else anyway.
  - *Enriched context vs reasoning effort:* Raising GPT-5.6 Luna's reasoning effort moved solve rate from **73%** ($0.91 across 63 runs) to **86%** (high, $1.36) and **89%** (xhigh, $2.34). Adding Rails guides and API docs moved API recall (less hand-rolling) while "The success score barely did."
  - *Latency drivers:* Transcripts showed slower models spent 82% of wall time thinking and 18% executing commands, though frontier models ran the test suite ~9 times per task ("an agent pays for a slow suite nine times over").
  - *Safety false refusals:* One model went 0/3 on a task worded like a penetration-test report despite ~95% performance elsewhere.
