# `e2e-inc` and `EverythingOpenSource`

Facts gathered on 2026-12-18 from GitHub API metadata and repository default branches for `https://github.com/e2e-inc` (`35` public repositories; `"the software verification layer for the agentic coding era"`) and `https://github.com/EverythingOpenSource` (`13` public repositories; `https://everythingopensource.org/`).

## `e2e-inc`

### Inspected repositories

| Repository | Primary language | Stars | License | Last push | Stated purpose |
| --- | --- | ---: | --- | --- | --- |
| [`e2e-inc/e2e`](https://github.com/e2e-inc/e2e) | TypeScript | 15,209 | Apache-2.0 | 2026-12-18 | "open source testing framework for web, mobile and desktop. Use precise locators, plain-language steps, or mix both in one test." |
| [`e2e-inc/cli`](https://github.com/e2e-inc/cli) | Shell | 77 | MIT | 2026-11-12 | "AI QA agent that clicks through your website like a real human." |
| [`e2e-inc/scout`](https://github.com/e2e-inc/scout) | TypeScript | 75 | MIT | 2026-12-03 | "Tools for testing APIs with AI agents" |
| [`e2e-inc/unbox-ai`](https://github.com/e2e-inc/unbox-ai) | TypeScript | 56 | MIT | 2026-12-16 | "Visualize AI context & traces." |
| [`e2e-inc/e2e-software-factory`](https://github.com/e2e-inc/e2e-software-factory) | TypeScript | 6 | MIT | 2026-12-10 | "Example repository to demonstrate how you can use e2e to build a software factory" |
| [`e2e-inc/e2e-bench`](https://github.com/e2e-inc/e2e-bench) | TypeScript | 6 | — | 2026-12-15 | "a benchmark for agentic testing." |

The organization also publishes 20+ runnable domain example repositories (Expo onboarding/location/deep-links/biometrics, Stripe, Shopify, RevenueCat, PayPal, Paddle, Clerk, Vercel Previews, iframes, i18n, time-zone booking calendars, AI chat, macOS SwiftUI, Electron, file uploads).

### `e2e-inc/e2e` architecture and repository engineering

Sources: `e2e-inc/e2e` `README.md`, `AGENTS.md`, `package.json`, and `.dev/skills/writing-tests/SKILL.md` on `main` (2026-12-18).

- **Hybrid deterministic + agentic E2E with zero-LLM CI gate:** Tests combine `agent.act(...)` / `agent.assert(...)` with exact locators (`expect(screen.getByRole(...))`). Verified `agent.act` steps record deterministic actions into `.e2e/cache/`; running `npx e2e run --strict-cache` in CI replays recordings with zero model calls and fails on missing, incomplete, or stale recordings. Web runs Chromium directly over CDP (Firefox/WebKit via Playwright); mobile drives iOS/Android simulators via `agent-device`; desktop uses a Rust accessibility driver. Also exposes `npx e2e mcp` (no model required) so coding agents interact with the app live and receive replayable test lines, and ships offline docs inside `node_modules/e2e/docs`.
- **Toolchain (`package.json`):** `pnpm@12.3.4` monorepo, ESM only, `typescript` `7.0.2`, `oxlint` `1.98.0`, `fallow` `3.48.0` (`fallow dead-code`), `turbo` `2.11.17`, `@changesets/cli` `3.2.0`.
- **Composite `pnpm check` gate (`package.json`):** Runs 12 checks in one command — `oxlint`, `fallow dead-code`, `typecheck` (workspace + `tsc -p scripts`), `docs:check-errors`, `check:peer-ranges`, `check:changeset-bumps`, `check:examples`, `check:benchmark-coverage`, `check:install-scripts`, `plugins:check`, `mcp-server:check`, and `docs:check`.
- **Explicit architectural and CI rules (`AGENTS.md`):**
  - **Engine isolation:** `packages/core` and `packages/e2e/src/` never import engine packages; engines import only `@e2e-dev/core/engine`.
  - **No implicit defaults:** Targets require an explicit `engine`; built-in agents require an explicit `model`.
  - **TypeScript strictness:** `exactOptionalPropertyTypes` and `noUncheckedIndexedAccess` enabled; relative imports use `.ts`; `fallow` rejects exports added solely for tests.
  - **No workflow-level `paths:` filters:** Uses `.github/filters.yml` instead of workflow-level `paths:` filters, and pins GitHub Actions by SHA.
  - **Separate `.dev/skills/` vs public `skills/`:** Repo-internal workflows (`ship-pr`, `writing-pr`, `writing-changesets`, `babysit`, `authoring-docs`, `writing-tests`, `pr-review`) live under `.dev/skills/` with `metadata.internal: true`, keeping user-facing `skills/e2e/` free of internal bugfix caveats.
  - **Feedback-escalation rule:** "When a reviewer corrects the same mistake twice, encode it in types/structure, lint/tests, or a skill (in that order)."
- **Pre-write test value gate (`.dev/skills/writing-tests/SKILL.md`):**
  - Requires every new or audited test to pass 4 checks: (1) **Reachable regression** (name failure mode + triggering state), (2) **Not already guaranteed** by TS/lint/dead-code/wire schemas, (3) **Nearest owner** (prefer a row/assertion in an existing test over a new file), and (4) **Real boundary and proof it fails** (no test-only exports, literal expected values).
  - Enumerates an 8-item **low-value catalog** to skip/prune (impossible/synthetic inputs, static pass-throughs, library/stdlib behavior, internal mock call order, existence-only probes, same-branch proliferation, caller replays of shared logic, non-contract prose) alongside an explicit **retention bar** (fail-closed security invariants, public/wire contracts, recurring bug classes, unique reachable branches).

### `e2e-software-factory`

Source: `e2e-inc/e2e-software-factory` `README.md` (2026-12-18).

- Multi-agent issue-to-merge pipeline triggered by labeling an issue `factory`: **Planner** -> **Implementer** (`oxlint`, `oxfmt`, `tsc`, E2E tests + screenshots/recordings) -> **Fresh-sandbox Adversarial Reviewer** (re-runs checks + E2E with `--no-cache`, blocks tests that assert nothing or pass without the change, then runs `e2e explore --changed-since origin/<base>`) -> **Merger**.
- **Commit-pinned merge gate:** The merger's `merge_pull_request` tool refuses any commit SHA other than the exact commit approved by the reviewer, refuses failed checks, and sends conflict-resolution pushes back through review.

### `e2e-bench`

Source: `e2e-inc/e2e-bench` `README.md` (2026-12-18).

- Evaluates whether an agent can accurately judge E2E tests across 33 cases (10 planted-bug dashboard cases + 23 real-world upstream bugs across 17 OSS apps), running each case in fresh E2B sandboxes against **three indistinguishable variants**:
  - **Buggy** (expected `FAIL`)
  - **Clean** (expected `PASS`)
  - **Decoy** (something visually unusual occurs, yet the asserted behavior holds — expected `PASS`)
- Verdicts are checked against backend evidence (database, audit log, or request log) confirming the agent actually executed the required steps; a variant earns credit only when all 3 repeats are correct.

### `scout` and `unbox-ai`

Sources: `e2e-inc/scout` and `e2e-inc/unbox-ai` `README.md` (2026-12-18).

- **`scout` (`@testerarmy/scout`):** OpenAPI-driven API testing CLI for agents with fail-safe defaults: host-locked to the configured base URL, mutations (`POST`/`PUT`/`PATCH`/`DELETE`) blocked by default (`allowMutations: false`), shared rate limit (`5 req/s`) and request budget (`300`), redirects disabled, remote `$ref` disabled, response size capped at `1 MiB`, env-resolved secrets redacted from output, candidate vs confirmed findings, and `scout report --ci` coverage/severity gates.
- **`unbox-ai`:** Local AI trace visualizer and bounded read-only CLI explorer (supports gateway exports, OpenCode exports, and `@ai-sdk/devtools` live streams). Agent-safe defaults: caps every command output and prints the exact `get` pointer to fetch more; when stdout is not a TTY, bare `unbox-ai trace.json` prints a summary instead of spawning a web server; `unbox-ai compare --trajectory` performs LCS alignment across tool sequences plus prompt/tool diffs.

## `EverythingOpenSource`

Sources: `EverythingOpenSource` GitHub API org metadata, `our-community/README.md`, `open-source-events/README.md`, and `open-source-sprints/README.md` (2026-12-18).

- **Identity and focus:** Non-profit community organization (`13` public repositories; `https://everythingopensource.org/`) focused on making open-source participation accessible across code, documentation, design, research, and community outreach, with emphasis on growing the African open-source ecosystem.
- **Primary repositories:**
  - [`open-source-events`](https://github.com/EverythingOpenSource/open-source-events) (`443` stars, MIT): Curated annual calendar of global open-source conferences and CFPs, paired with a daily-updated ICS feed.
  - [`open-source-communities-in-africa`](https://github.com/EverythingOpenSource/open-source-communities-in-africa) (`25` stars, MIT) and [`open-source-sprints`](https://github.com/EverythingOpenSource/open-source-sprints) (`6` stars, Apache-2.0): Structured one-day contribution sprints matching contributors with OSS maintainers (participating projects listed on 2026-12-18 include `DataJourney`, `FlameIQ` — a CI-native Python performance regression engine, `Africa Bank Data`, `Flatrun`, `GameHub`, and `Aniwa`).
  - [`our-community`](https://github.com/EverythingOpenSource/our-community) (Apache-2.0): Documents volunteer governance (Organizers, Workgroup Leads, Contributors across Documentation, Design, Community & Outreach, and Research workgroups), recognition labels (`recognition`), and sprint onboarding.
