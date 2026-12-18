# Templates

Copy-and-adapt Agentic SDLC scaffolding designed for strict TypeScript (Node 26 + `tsrs`), POSIX shell hooks, deterministic runtime verification, formal modeling, and hardened GitHub Actions workflows.

Every template is self-contained, dependency-free at runtime, and verified directly in CI.

## Contents

| Template | Purpose | Copy To |
| --- | --- | --- |
| [`AGENTS.md`](AGENTS.md) | Lean (~90-line) repository map implementing the inverted pyramid of constraints | `AGENTS.md` |
| [`verify/verify.ts`](verify/verify.ts) | Zero-dependency Node 26 diff-aware verifier (`--full`, `--quiet`, Turborepo `--affected`) | `scripts/verify.ts` |
| [`verify/suite-lock.ts`](verify/suite-lock.ts) | Atomic `O_CREAT \| O_EXCL` lockfile with PID staleness recovery for heavy test suites | `scripts/suite-lock.ts` |
| [`verify/code-shape.ts`](verify/code-shape.ts) | Ratcheting non-test file-size ceiling guard (`warn > 800`, `fail > 1,500`; ceilings only drop) + Vitest suite | `scripts/code-shape.ts` |
| [`verify/check-dist.ts`](verify/check-dist.ts) | Production bundle leak guard failing builds if dev-only or secret markers reach `dist/` + Vitest suite | `scripts/check-dist.ts` |
| [`pnpm-workspace.yaml`](pnpm-workspace.yaml) | Hardened pnpm workspace defaults (7-day release age, `blockExoticSubdeps`, `strictDepBuilds`, `no-downgrade`) | `pnpm-workspace.yaml` |
| [`githooks/commit-msg`](githooks/commit-msg) | POSIX `sh` hook enforcing feature branches, Conventional Commits, and no AI trailers | `.githooks/commit-msg` |
| [`githooks/pre-push`](githooks/pre-push) | POSIX `sh` hook blocking direct `main` pushes, private-term leaks, and failing checks | `.githooks/pre-push` |
| [`verification/feature-map.ts`](verification/feature-map.ts) | Typed feature-to-probe catalog for HTTP, CLI, and headless browser self-verification | `scripts/feature-map.ts` |
| [`verification/verify-cli.ts`](verification/verify-cli.ts) | Zero-dependency probe runner writing deterministic proof artifacts and `summary.json` | `scripts/verify-cli.ts` |
| [`formal/state-machine.tla`](formal/state-machine.tla) | TLA+ spec modeling a bounded idempotent request/claim lifecycle | `specs/state-machine.tla` |
| [`formal/state-machine.cfg`](formal/state-machine.cfg) | TLC configuration checking safety invariants, monotonicity, and sticky terminal states | `specs/state-machine.cfg` |
| [`formal/verify-tla.ts`](formal/verify-tla.ts) | Node 26 TLC runner executing all `*.tla` specs in a directory | `scripts/verify-tla.ts` |
| [`formal/property.test.ts`](formal/property.test.ts) | Seeded PRNG Vitest property-test starter (round-trip, idempotency, state-machine safety) | `tests/property.test.ts` |
| [`ts/`](ts/tsconfig.json) | 7 strict, dependency-free TS runtime helpers + Vitest unit tests (`tests/`) | `src/runtime/` |
| [`testing/`](testing/vitest.config.ts) | Vitest 5, Playwright (Chromium + WebKit + Mobile), `e2e` (`--strict-cache`), `@anomaly/tear` MBT, architecture, and authz tests | `vitest.config.ts`, `playwright.config.ts`, `e2e.config.ts`, `tests/` |
| [`setups/`](setups/README.md) | Recommended stack starters: PG 18 + Valkey 9 compose, Drizzle TLS pool, Hono + Effect bridge, TanStack Start + Query, Valkey cache | repo root / `src/` |
| [`workflows/verify.yml`](workflows/verify.yml) | Hardened PR/push CI workflow (SHA-pinned checkout, `permissions: {}`, `pnpm verify --full`) | `.github/workflows/verify.yml` |
| [`workflows/publish-npm.yml`](workflows/publish-npm.yml) | Two-stage secretless npm release workflow (secretless `build` packs `.tgz`; zero-checkout `publish` uses OIDC `--provenance`) | `.github/workflows/publish-npm.yml` |
| [`workflows/security.yml`](workflows/security.yml) | Weekly + PR `gitleaks`, `osv-scanner`, `zizmor`, and `knip` dead-code workflow | `.github/workflows/security.yml` |

## Runtime Helpers (`ts/`)

| File | Responsibility | Test |
| --- | --- | --- |
| [`ts/env.ts`](ts/env.ts) | Fail-fast startup env parser (`requireString`, `optionalString`, `requireInt`, `requireUrl`) | [`ts/tests/env.test.ts`](ts/tests/env.test.ts) |
| [`ts/errors.ts`](ts/errors.ts) | `Result<T, E>` helpers and `AppError` with HTTP status mapping and safe public payloads | [`ts/tests/errors.test.ts`](ts/tests/errors.test.ts) |
| [`ts/logger.ts`](ts/logger.ts) | Structured JSON logger with recursive redaction of secrets, tokens, cookies, and API keys | [`ts/tests/logger.test.ts`](ts/tests/logger.test.ts) |
| [`ts/lifecycle.ts`](ts/lifecycle.ts) | Graceful `SIGINT`/`SIGTERM` coordinator with LIFO hooks and bounded drain timeout | [`ts/tests/lifecycle.test.ts`](ts/tests/lifecycle.test.ts) |
| [`ts/ids.ts`](ts/ids.ts) | Prefixed opaque external ID generator and validator backed by `crypto.getRandomValues` | [`ts/tests/ids.test.ts`](ts/tests/ids.test.ts) |
| [`ts/client-ip.ts`](ts/client-ip.ts) | Right-to-left trusted-proxy `X-Forwarded-For` parser using `node:net` `isIP` | [`ts/tests/client-ip.test.ts`](ts/tests/client-ip.test.ts) |
| [`ts/respond.ts`](ts/respond.ts) | JSON HTTP response helper setting `Cache-Control: no-store` on sensitive payloads and errors | [`ts/tests/respond.test.ts`](ts/tests/respond.test.ts) |

## Quick Adoption

1. Copy the files you want from the table above into your repository and make the git hooks executable:

   ```sh
   chmod +x .githooks/commit-msg .githooks/pre-push
   git config core.hooksPath .githooks
   ```

2. Wire `package.json` scripts to the verifier:

   ```json
   {
     "scripts": {
       "prepare": "git config core.hooksPath .githooks || true",
       "verify": "node scripts/verify.ts",
       "verify:full": "node scripts/verify.ts --full"
     }
   }
   ```

3. Update `AGENTS.md`, `scripts/feature-map.ts`, and `ts/tsconfig.json` (removing the workspace-relative `typeRoots`/`paths` fallback once your repo installs `@types/node` and `vitest` locally).
4. In GitHub repository settings, configure the `npm` environment and npm Trusted Publisher binding before enabling `publish-npm.yml`.
