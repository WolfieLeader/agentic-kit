# Kit Langton (`kitlangton`)

Facts gathered on 2026-12-18 from GitHub API metadata for `https://github.com/kitlangton` (`375` public repositories; profile company listed as `"Anomaly"`) and each inspected repository's default branch.

## Inspected repositories

| Repository | Primary language | Stars | License | Last push | Stated purpose |
| --- | --- | ---: | --- | --- | --- |
| [`kitlangton/visual-effect`](https://github.com/kitlangton/visual-effect) | TypeScript | 1,184 | MIT | 2026-07-06 | "Interactive Effect Visualizations" |
| [`kitlangton/ghui`](https://github.com/kitlangton/ghui) | TypeScript | 1,173 | MIT | 2026-10-25 | "A GitHub TUI" |
| [`kitlangton/scrawl`](https://github.com/kitlangton/scrawl) | Rust | 1,044 | MIT | 2026-12-12 | "Show an agent a problem: mark up, record, send" |
| [`kitlangton/stack`](https://github.com/kitlangton/stack) | TypeScript | 541 | MIT | 2026-08-28 | Squash-safe stacked PR/MR repair CLI for coding agents (GitHub and GitLab) |
| [`kitlangton/effect-solutions`](https://github.com/kitlangton/effect-solutions) | TypeScript | 476 | MIT | 2026-04-29 | "A guide to writing idiomatic Effect code." |
| [`kitlangton/psychopomp`](https://github.com/kitlangton/psychopomp) | Rust | 461 | MIT | 2026-11-06 | Code-first 1080p60 motion graphics renderer and presenter in Rust (`wgpu` + FFmpeg) |
| [`kitlangton/skills`](https://github.com/kitlangton/skills) | Markdown | 366 | MIT | 2026-10-02 | Curated Effect v4 agent skill (`skills/effect/SKILL.md`) |
| [`kitlangton/2password`](https://github.com/kitlangton/2password) | TypeScript | 354 | MIT | 2026-10-04 | "1Password for coding agents: find, use, and save secrets without exposing them" |
| [`kitlangton/motel`](https://github.com/kitlangton/motel) | TypeScript | 312 | MIT | 2026-10-26 | Local OpenTelemetry ingest + SQLite store + TUI/HTTP viewer for agents |
| [`kitlangton/effect-institute`](https://github.com/kitlangton/effect-institute) | TypeScript | 181 | MIT | 2026-11-28 | "Strange, semi-interactive, voice-narrated lessons for learning Effect. Built with Effect v4." |

Other notable repositories active in 2026 include `tailcode` (302 stars), `neotype` (266 stars, Scala 3 newtype library), `rolling-number` (143 stars), `skulk` (31 stars, durable timers/events waking OpenCode sessions), `mail-control` (15 stars, Effect-based Gmail/iCloud CLI), `behold` (14 stars, local-first Markdown review workspace for agent work), `modafinil` (11 stars, Rust), `hot-reload-kit` (6 stars, Swift `@_dynamicReplacement` hot reload), and `docket` (3 stars, Vim-key browser PR batch reviewer).

## Agent-first tooling patterns

### `scrawl` — multimodal visual bug bundles for agents

Source: `kitlangton/scrawl` `README.md` (2026-12-18).

- Captures screen, voice (on-device Parakeet ASR with word timings), clicks, and ink marks into a compact directory bundle: `contact-sheet.png` (annotated keyframes), `frames/frame-XX.png`, `summary.md` (time-aligned transcript + interaction timeline + Accessibility/UI Automation `agentContext`), and `scrawl.json`.
- Provides progressive zoom commands for agents (`scrawl inspect --json`, `scrawl zoom <bundle> --at 0:12`, `scrawl frames --from ... --to ...`, `scrawl send --session ...`) plus `scrawl skill` to print its embedded `SKILL.md` without installing anything.

### `2password` — blind secret mediation for agents

Source: `kitlangton/2password` `README.md` (2026-12-18).

- Wraps the 1Password CLI (`op`) so agents discover `op://` references via `2password find` without reading secret values, and inject secrets only into trusted child processes via `2password run --env ... -- <cmd>` or `2password env run .env.tpl -- <cmd>`.
- **Write safety rules:** New secrets enter only via clipboard or stdin pipe (never CLI arguments); every write is read back and verified; writes are never retried automatically.

### `stack` — dry-run-by-default mutation CLI with undo journal

Source: `kitlangton/stack` `README.md` (2026-12-18).

- `stack sync`, `stack merge`, and `stack undo` preview by default and mutate only when `--apply` is passed.
- Persists stack state in `.git/stack/state.json` and records a pre-mutation journal in `.git/stack/undo.json` before touching branches or PRs; `stack undo --apply` refuses to overwrite a remote tip that changed since sync.
- Retries transient read failures (up to twice with jittered backoff), and **never retries writes automatically** ("a timed-out create, merge, or update may already have succeeded").
- Prints its own agent skill via `stack skill` and provides `stack doctor` for health checks.

### `motel` — local OpenTelemetry runtime-evidence store for agents

Source: `kitlangton/motel` `README.md` (2026-12-18).

- Single local OTLP/HTTP server (`127.0.0.1:27686`, zero Docker or cloud accounts) writing traces and logs into one SQLite database (`~/.local/state/motel/telemetry.sqlite`) with bounded retention (7 days, 1 GB cap, batched eviction).
- Exposes an OpenAPI-documented local HTTP query surface (`/api/traces`, `/api/spans/<id>`, `/api/logs/search`, `/api/ai/calls`) paired with a companion `motel-debug` skill so agents debug with live runtime spans and correlated logs instead of guessing.

### `ghui` and `psychopomp`

- **`ghui`** (`README.md`, 2026-12-18): Ships standalone native binaries via Homebrew and platform-specific npm packages (no Bun runtime required for end users), built on `gh`, supporting stacked diffs (`d`), PR workflow-run drill-downs (`a`), and suspend-to-editor handoff (`e`).
- **`psychopomp`** (`README.md`, 2026-12-18): Deterministic, pure-function-of-time 2.5D motion graphics engine in Rust (`wgpu` + FFmpeg) with declared media reconciled against `media.lock.json`, contact-sheet frame inspection (`scripts/sheet.ts`), and two repo skills under `.agents/skills/`.

## Effect v4 and TypeScript engineering practices

### `kitlangton/skills` (`skills/effect/SKILL.md`)

Source: `kitlangton/skills/skills/effect/SKILL.md` (2026-12-18).

- **Source pinning:** Explicitly pins review against Effect `4.0.0` (upstream commit `6389d9ac6`) and states: "The installed version takes precedence: prerelease APIs and import paths can differ."
- **Progressive-disclosure Branch Chooser:** Routes agents to load only the matching `references/*.md` file (`SCHEMA.md`, `SERVICES_LAYERS.md`, `CONFIG.md`, `SCHEDULING.md`, `CACHING.md`, `STREAMS.md`, `HTTP_CLIENTS.md`, `TESTING.md`) rather than reading all docs upfront.
- **Core Effect v4 defaults documented:** `Effect.gen`, `Effect.fn("Domain.operation")`, `Context.Service`, `Layer.effect`, `Schema.Struct` + same-name `interface`, `Schema.TaggedError`, `Data.TaggedEnum`, `Config` instead of raw `process.env`, `Schema.decodeUnknownEffect` for unknown wire input, and deterministic Effect-aware tests without sleeps.

### `kitlangton/effect-institute` and `kitlangton/effect-solutions`

Sources: `README.md` of both repos (2026-12-18).

- **`effect-institute` stack:** Effect v4, `@effect/atom-react`, TanStack Start, Cloudflare Workers, PixiJS, Shiki, and Tone.js.
- **TypeScript 7 + Effect diagnostics:** Runs typechecks via `effect-tsgo` ("TypeScript 7 through `effect-tsgo`, which adds Effect diagnostics"), Vitest for tests, and Biome for lint/format.
- **Build-artifact isolation guard (`scripts/check-dist/`):** Fails `bun run build` if dev-only authoring code or tokens (`__authoring`, `api.elevenlabs.io`, `ELEVENLABS`) leak into `dist/`. Enforces ternary `import.meta.env.DEV ? lazy(...) : null` for dead-code elimination rather than `if (import.meta.env.PROD) return`.
- **Zero-key invariant:** "Nothing may need a key at startup, in tests, or in the build." Includes a `bun narrate doctor` command and `--dry-run` deploy checker (`bun scripts/deploy/cf-deploy.ts production --dry-run`).
- **`effect-solutions`:** Offline-accessible CLI (`bunx effect-solutions list|show`) paired with Effect-LSP-validated code examples.
