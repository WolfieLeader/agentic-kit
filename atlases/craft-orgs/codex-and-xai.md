# `openai/codex`, `xai-org`, and `biomejs/biome`

Facts gathered on 2026-12-18 from GitHub API metadata and each repository's default branch.

## `openai/codex`

Sources: `openai/codex` GitHub API metadata, root layout, `pnpm-workspace.yaml`, `justfile`, `codex-rs/clippy.toml`, and `codex-rs/Cargo.toml` on `main` (2026-12-18; `139,051` stars, Apache-2.0, primary language Rust).

- **Build & workspace layout:** Multi-language repository (Rust `codex-rs`, TypeScript `codex-cli` and `sdk/typescript`, Bazel `MODULE.bazel` + `BUILD.bazel`, Nix `flake.nix`, and `justfile` delegating to cross-platform Python scripts `scripts/format.py` and `scripts/just-shell.py`).
- **TypeScript & pnpm supply-chain hardening (`pnpm-workspace.yaml`):**
  - `minimumReleaseAge: 10080` (7 days in minutes) with an explicit allowlist `minimumReleaseAgeExclude` for reviewed TypeScript 7.1 RC (`typescript@7.1.1-rc`) and `tsrs` (`tsrs@7.1.0-beta.tsrs9`) packages.
  - `blockExoticSubdeps: true`, `strictDepBuilds: true`, `trustPolicy: no-downgrade`, `trustPolicyIgnoreAfter: 10080`, and exact URL-pinned `allowBuilds` allowlist.
- **Rust static enforcement (`codex-rs/clippy.toml` and `codex-rs/Cargo.toml`):**
  - `unwrap_used = "deny"` plus 25+ `clippy` lints set to `deny` (`redundant_clone`, `needless_collect`, `manual_*`, `trivially_copy_pass_by_ref`, etc.), with `allow-expect-in-tests = true` and `allow-unwrap-in-tests = true`.
  - `await-holding-invalid-types` forbids holding `tokio::sync::MutexGuard`, `RwLockReadGuard`, and `RwLockWriteGuard` across `.await` points.
  - `disallowed-methods` blocks 13 direct `sqlx::Pool` / `sqlx::Connection` / `sqlx::migrate` entry points ("Create SQLite pools through codex-state's sqlite shim.") and 5 hardcoded `ratatui` RGB/indexed/white/black/yellow color helpers ("Use ANSI colors, which work better in various terminal themes.").
  - Uses `cargo-shear` (`[workspace.metadata.cargo-shear]`) for unused Cargo dependency detection, and sets `debug = "line-tables-only"` in both `[profile.dev]` and `[profile.release]` for fast builds with symbolicated stack traces.

## `xai-org` (`grok-build`, `x-algorithm`, `xai-sdk-ts`)

Sources: `xai-org` GitHub API org list (`12` public repositories on 2026-12-18) and default branches of `grok-build`, `x-algorithm`, and `xai-sdk-ts`.

| Repository | Primary language | Stars | License | Last push | Stated purpose |
| --- | --- | ---: | --- | --- | --- |
| [`xai-org/grok-1`](https://github.com/xai-org/grok-1) | Python | 52,261 | Apache-2.0 | 2024-08-30 | "Grok open release" |
| [`xai-org/x-algorithm`](https://github.com/xai-org/x-algorithm) | Rust | 34,844 | Apache-2.0 | 2026-12-18 | "Algorithm powering the For You feed on X" |
| [`xai-org/grok-build`](https://github.com/xai-org/grok-build) | Rust | 28,324 | Apache-2.0 | 2026-09-29 | "SpaceXAI's coding agent harness and TUI. Fullscreen, mouse interactive, extensible." |
| [`xai-org/grok-prompts`](https://github.com/xai-org/grok-prompts) | Jinja | 4,772 | AGPL-3.0 | 2025-11-17 | "Prompts for our Grok chat assistant and the `@grok` bot on X." |
| [`xai-org/xai-cookbook`](https://github.com/xai-org/xai-cookbook) | Python | 743 | Other | 2026-12-11 | Pragmatic examples for xAI's Grok APIs |
| [`xai-org/xai-sdk-python`](https://github.com/xai-org/xai-sdk-python) | Python | 667 | Apache-2.0 | 2026-10-30 | Official Python SDK |
| [`xai-org/plugin-marketplace`](https://github.com/xai-org/plugin-marketplace) | Python | 427 | — | 2026-12-18 | "Official xAI plugin marketplace" |
| [`xai-org/grok-build-plugin-cc`](https://github.com/xai-org/grok-build-plugin-cc) | JavaScript | 318 | Apache-2.0 | 2026-11-07 | Claude Code plugin delegating reviews, rescue tasks, and session transfer to Grok Build CLI |
| [`xai-org/xai-proto`](https://github.com/xai-org/xai-proto) | — | 161 | Apache-2.0 | 2026-10-30 | "Public protobuf definitions for xAI's gRPC APIs" |
| [`xai-org/xai-sdk-ts`](https://github.com/xai-org/xai-sdk-ts) | TypeScript | 93 | Apache-2.0 | 2026-12-17 | Official TypeScript SDK (`@grok/sdk`) |

### `xai-org/grok-build`

Sources: `README.md` and `clippy.toml` on `main` (2026-12-18).

- **Hermetic tooling and provenance:** Uses `rust-toolchain.toml`, DotSlash (`bin/protoc`) for hermetic tool downloads, and a root `SOURCE_REV` file recording the upstream monorepo commit SHA.
- **Paved-path enforcement via `clippy.toml` `disallowed-methods`:**
  - Bans `reqwest::Client::new`, `reqwest::blocking::Client::new`, and `ClientBuilder::build` so all HTTP clients go through the TLS/extra-CA wrapper (`xai_grok_extra_ca`).
  - Bans `std::fs::canonicalize`, `Path::canonicalize`, and `tokio::fs::canonicalize` ("returns `\\?\` verbatim paths on Windows; use `dunce::canonicalize`").
  - Bans `std::env::home_dir` and `dirs::home_dir` so Windows `USERPROFILE` and Unix `$HOME` resolve identically through `xai_dirs::home_dir`.
  - Bans `std::process::Command::spawn`, `tokio::process::Command::spawn`, and `portable_pty::SlavePty::spawn_command` ("an unenrolled child outlives its session; use `xai_tty_utils::ProcessScope::enroll`").
  - Production crates opt into `#![deny(clippy::indexing_slicing)]` while `allow-indexing-slicing-in-tests = true`.

### `xai-org/x-algorithm`

Source: `README.md` on `main` (2026-12-18).

- Combines Rust ranking/serving components (`home-mixer`, `xai-value-model`, `visibility-filtering`) with Python training code (`phoenix/xrex/models/`).
- Documents explicit inline-commenting for both humans and LLMs on subtle domain semantics (2026-08-14 update): "We've added comments to the code so that LLMs or people reading it are more likely to understand it correctly" (explaining that ranking weights multiply predicted action probabilities rather than raw counts).

### `xai-org/xai-sdk-ts`

Sources: `README.md` and `package.json` on `main` (2026-12-18; `@grok/sdk` `0.2.16`).

- **Packaging & release verification (`package.json`):** ESM-only (`"sideEffects": false`), hash-pinned `packageManager` (`pnpm@11.24.0+sha512...`), `oxlint --deny-warnings`, `vitest run --coverage`, `publint && attw --pack . --profile esm-only` (`pack:check`), `pack:smoke`, `pnpm audit --audit-level=low` (`release:check`), and `pack:artifact` emitting tarball + SHA-256 checksum. Generated types (`src/generated/types.ts`) are checked against saved `spec/openapi.json` in tests.
- **Retry, streaming, and debug safety (`README.md`):**
  - Content-generating calls (`responses.create`, `images.generate`, `images.edit`) retry only explicit `429` responses by default (honoring `Retry-After`, then jittered exponential backoff); pre-output `5xx`/stream-drop retries require opt-in `retryBeforeOutput: true`; errors after output begins are never retried.
  - Sends a stable UUID `x-client-request-id` across retries and surfaces both `requestId` and `clientRequestId` on responses and typed `APIError` subclasses.
  - `XAI_DEBUG=1` prints cURL commands with auth headers and common credential fields redacted, and always omits request bodies.

## `biomejs/biome`

Sources: `biomejs/biome` GitHub API metadata, latest release (`@biomejs/biome@2.6.11`, published 2026-12-12), and `crates/biome_js_analyze/src/lint/` rule listings on `main` (2026-12-18; `26,403` stars, Apache-2.0, primary language Rust).

- **Rule categories:** `a11y`, `complexity`, `correctness`, `nursery`, `performance`, `security`, `style`, and `suspicious`.
- **Notable rules observed in `crates/biome_js_analyze/src/lint/` on 2026-12-18:**
  - **Security:** `no_secrets`, `use_iframe_sandbox`, `no_dangerously_set_inner_html`, `no_global_eval`, `no_script_url`, `no_blank_target`.
  - **Performance:** `no_barrel_file`, `no_re_export_all`, `no_accumulating_spread`, `no_await_in_loops`, `use_top_level_regex`, `no_namespace_import`, `no_dynamic_namespace_import_access`.
  - **Nursery / framework & correctness:** `no_drizzle_db_object_inside_transaction` (flags using outer `db` inside a Drizzle transaction callback instead of `tx`), `no_unsafe_sqlite_interpolation`, `use_disposables` (explicit resource management via `using` / `await using`), `no_outer_scope_in_isolated_functions`, `no_boolean_sort_comparator`, `no_tanstack_query_void_query_fn`, `no_tanstack_query_unstable_deps`, `use_tanstack_query_stable_query_client`, `no_playwright_nth_methods`, `no_playwright_unsafe_references`, and `use_strict_boolean_expressions`.
