# Crypto, blockchain and auditors

## Coinbase

- **Syntax.fm #944**, Kyle Cesmat (Coinbase DevEx/AI), 2025-10-08, https://syntax.fm/show/944/is-coinbase-really-writing-half-their-code-with-ai/transcript
  - The backend is "very heavily Go".
  - AI is used "with very strong guardrails for quality", including "having good quality rules, you know, through your kind of, like, lint type" checks.
  - "Greptile is one review tool that that we've started, experimenting with".
  - No Go analyzer is named.
- **`coinbase/salus`**: orchestrates security scanners (gosec, Semgrep) across repos.
- **Architecture**: "How Coinbase built a governed platform for internal operations", Brindal Patel and Teja Prakash Dadi, 2026-08-18, https://www.coinbase.com/blog/how-coinbase-built-a-governed-platform-for-internal-operations
  - A Control Center layer centralizes authz, audit, approvals and rate limits.
  - Every surface is generated "from one contract".
  - Refunds, account-state changes and limit overrides "should not come down to one person acting alone". They use a two-phase propose/commit with an idempotent queue executor.
  - The 2026-07-21 postmortem adds deploy-time guardrails that "detect and block Kubernetes resource name collisions".

## Lightning Labs (lnd): custom linters as golangci-lint v2.15.0 module plugins

- **`.golangci.yml`**:
  - `default: all` with 45 disabled linters. The reasons are written as comments in the configuration; [linters.md](../linters.md) lists them.
  - Ratchet: "# Only show newly introduced problems." via `new-from-rev: 03eab4db…`.
  - gosec G115 is excluded.
  - `make lint` runs `golangci-lint config verify`, then `custom-gcl run`.
- **`tools/linters`**, built from `tools/.custom-gcl.yml` with "version: v2.15.0":
  - `ll`: lll with log lines excluded.
  - `txscope` (commit 5dc9fef9d7, 2026-10-17): "Prevent pool access from within ExecTx callbacks." It requires inline callbacks, "so the check cannot be bypassed through a named" function. Tests use analysistest.
- **`docs/development_guidelines.md`**:
  - "This is financial software so bugs" and regressions "can cost people real money".
  - Every bug fix needs a test that exercises the bug.
- **CI**: unit-race (sqlite and postgres variants), fuzzing seeded from `lightninglabs/lnd-fuzz`, `flakehunter-unit-race`, and `itest-race`.
- **AI**:
  - `pr-severity.yml` runs `anthropics/claude-code-action` to classify PR severity. A "deterministic step reads the files you write and applies the label".
  - Critical areas (lnwallet, htlcswitch, contractcourt, sweep, keychain, channeldb) require expert review. "The HIGHEST severity file determines the PR severity".
  - Gemini Code Assist also reviews PRs.
- **Architecture**:
  - Monorepo with Go submodules, released in two PRs with no `replace` directives.
  - gRPC lnrpc.
  - Errors: no wrapping; `ErrXXX` sentinels.
  - Reviews need "2+ (sometimes 1) LGTM's".
  - One release-note fragment per PR.

## Optimism (OP Stack monorepo)

- **Custom module plugin `linter/analyzers/bigint`** (PR #18815, 2026-01-20): "First linter prevents calls to big.Int Uint64 which silently truncates the value."
  - It ships a SuggestedFix: "Replace with bigs.Uint64Strict".
  - It landed disabled ("Need to apply the fixes first") and was enabled after the fixes.
- **`.golangci.yaml`**:
  - depguard forces `op-service/log`.
  - forbidigo `analyze-types` bans fork-only op-geth APIs.
  - exhaustruct is scoped to specific I/O structs.
- **Semgrep flake rules** (`.semgrep/rules/go-acceptance-test-flakes.yaml`): `flake-require-in-goroutine`, `flake-sleep-in-test`, `flake-defer-cancel-before-wait`. From `docs/ai/flake-prevention.md`: "Lint catches the ones with a syntactic signature; the rest are reviewer responsibility."
- **Agent reviewer** (`.claude/agents/go-code-reviewer.md`):
  - It runs `mise exec -- just lint-go` first, because a plain golangci-lint binary "misses this repo's analyzer plugins".
  - Only warnings in changed code count.
  - "Correctness comes first — these services secure real value."
  - Its checklist covers integer conversions that can overflow, sentinel errors compared with `==`, map order, wall clock, and goroutine lifetime.
  - Domain reviewer agents exist for deposits, interop and derivation.
- **Architecture**:
  - Monorepo; "Check `op-service` first" for shared code.
  - Manual DI ("**Prefer concrete dependencies.**").
  - Errors: `%w` plus `errors.Is`.
  - Tests: unit, op-e2e, acceptance tests.

## Offchain Labs: Prysm and Arbitrum Nitro

- **Prysm `tools/analyzers`** (Bazel nogo, about 20 analyzers):
  - `nopanic`: "Tool to discourage the use of panic(), except in init functions".
  - `uintcast`: "Ensure that uint variables are not cast improperly where the value could overflow". Suppress with `lint:ignore uintcast` plus a reason.
  - `recursivelock`: "Checks for recursive or nested RLock calls".
  - Others: `cryptorand`, `comparesame`, `shadowpredecl`, `httpwriter`, `properpermissions`.
  - loopclosure is off: "can generate false positives after Go 1.22".
  - Pitfall from the README: "Analyzers' unit tests are ignored in bazel's build files, and therefore are not being triggered as part of the CI".
  - `.agents/AGENTS.md`: "**Always run `/precheck` before every commit — it must pass**".
- **Nitro `linters/`** (a multichecker with 9 analyzers, each with testdata):
  - `structinit`: "// lint:require-exhaustive-initialization" forces every literal to set all fields, using cross-package Facts.
  - `pointercheck`, `rightshift`, `deferinloop`, `jsonneverempty`, `logfmt`, `koanf`.
- **Nitro config**: errcheck uses `check-type-assertions: true`.
- **Money math**: `util/arbmath` has saturating Add/Sub/Mul/Cast helpers and `math_fuzz_test.go`.

## Cosmos SDK / Interchain / Informal Systems

- **Issue #10572** (2021-11-18, Emmanuel Odeke): "A while ago we got bit by non-deterministic map iterations which caused issues in upgrades." `informalsystems/gosec`, now `cosmos/gosec`, adds these rules:
  - G701: integer cast
  - G702: blocked imports (unsafe, runtime, math/rand)
  - G703: "Errors that don't result in rollback"
  - G704: strconv bitSize
  - G705 (map ranging) is commented out: "TODO refine this rule and make it less noisy".
- **Repo config**: nolintlint `require-explanation: true`. G115 is excluded.
- **AGENTS.md**: "**State-machine and consensus code requires extra care.**"
- **Money types**: `cosmossdk.io/math` Int caps at 256 bits and has `SafeAdd`, which "returns an error if overflow". `LegacyDec` has fuzz tests.
- **Deterministic query tests** (rapid): "the query response and gas consumption are the same upon 1000 query calls."
- **Architecture**:
  - Multi-module monorepo with `x/{module}` keepers.
  - Protobuf with `buf lint` STANDARD+COMMENTS and `buf breaking` FILE.
  - DI is moving from depinject to manual wiring.
  - Errors carry a codespace and uint32 code, which are consensus-visible.
- **Crypto.com `cosmos-sdk-codeql`** (in passive maintenance):
  - map-iteration: "Iteration over map is non-deterministic and could cause issues in consensus-critical code."
  - system-time.
  - beginendblock-panic: "Panics in BeginBlocker and EndBlocker could cause a chain halt".
  - Also goroutine and floating-point queries.
  - Suppress with `// SAFE:`.
  - Academic evaluation (arXiv 2308.10613): "We find that these rules generate many false positives".

## Thorchain (thornode, GitLab)

- **`tools/analyze`** (since 2021-12-21; tested with analysistest):
  - `map_iteration`: "fails on uncommented map iterations". Suppress with `analyze-ignore(map-iteration)`.
  - `rand`, and `float_comparison`, which flags comparisons between floats. It does not ban float types.
  - Scoped by `scripts/lint.sh` to `./common/... ./constants/... ./x/...`.
- **Agent guardrails**:
  - CLAUDE.md: "`x/`, `common/`, and `constants/` are consensus-critical: no map-order iteration, floats, wall-clock, or randomness there."
  - The post-edit hook skips Go, because "golangci-lint per edit is too slow".
  - `.claude/rules/ci-guardrails.md`: "Bots and agents must never:" weaken or skip tests, regenerate goldens, or self-apply labels.
  - A test-integrity CI job blocks MRs that delete tests until a human applies the label.
  - Pre-push: "Do not bypass it with `SKIP_PRE_PUSH=1` or `git push --no-verify`."
- **Review skill**:
  - "Raw `int64`/`uint64` multiplication overflows silently".
  - Floats are CRITICAL.
  - REVIEW.md: "Any doubt about determinism or funds safety blocks approval."

## Osmosis

- **`CONTRIBUTING.md`, rounding**:
  - "we should be rounding in whichever direction is in the pool’s favor".
  - Inputs round up, outputs down, fees up.
- **Panics**: "panics in module-executed code will cause the chain to halt".
- **State machine**: no randomness, sorted map keys, no goroutines, no network calls.
- **Review gate**: "For every module with notable changes, we assign someone who was not a primary author of those changes to review the entire module."
- **Tooling gap**: "we're looking for a tool that lets us statically figure out every message that had something in its code path that changed."

## dYdX v4, Chainlink, Celestia, Sei, Circle, Anchorage, Flashbots, go-ethereum, Binance (OSS repos only)

- **dYdX** (`protocol/lib/big_math.go`): "BigMulPpm returns the result of `val * ppm / 1_000_000`, rounding in the direction indicated." The rounding direction is an explicit parameter. `make test-race` exists.
- **Chainlink**:
  - CRE docs (https://docs.chain.link/cre/concepts/non-determinism-go): "Never use Go's `time` package functions in DON mode." The docs point to `runtime.Now()` and `cre.OrderedEntries` instead.
  - Repo config: nolintlint `require-specific: true`; depguard bans multierr in favor of `errors.Join`; govet shadow on.
  - gomodguard enforces the plugin boundary: "Solana only runs as a LOOPP".
- **Celestia**:
  - CLAUDE.md requires a risk-level PR title; "`[high]` deep review" covers fraud proofs, state and tx submission.
  - DI: "Node wiring uses `go.uber.org/fx`".
- **Sei**: AGENTS.md pins golangci-lint v2.14.0; CI "runs `go test -race` on Go 1.27.3."
- **Circle** (`noble-cctp`): golangci-lint, `buf lint`, and `-race`.
- **Anchorage** (`anchorageoss/awsnitroverifier`):
  - A "Check for prohibited anchorlabsinc dependencies" step runs first, as the "primary security check".
  - Tests run with `-race`, and gosec runs.
- **Flashbots** (`flashbots/go-template`): gofumpt, vet, staticcheck, golangci-lint, a commented-out nilaway step, and `test-race`.
- **go-ethereum**:
  - Rejected linters are recorded in config ("# - errcheck #lot of false positives").
  - `check_baddeps` "Verifies that no forbidden dependencies have been introduced."
  - 40 OSS-Fuzz fuzzers.
- **Binance**: `bnb-chain/bsc` copies the geth config.

## Trail of Bits (auditor)

- **"Detect Go's silent arithmetic bugs with go-panikint"**, Kevin Valerio, 2025-12-31, https://blog.trailofbits.com/2025/12/31/detect-gos-silent-arithmetic-bugs-with-go-panikint/
  - "Go’s arithmetic operations on standard integer types are silent by default".
  - Static overflow checks "often produce a high number of false positives".
  - go-panikint is a forked compiler that panics on overflow. It found a Cosmos SDK pagination overflow.
- **gosentry**, Kevin Valerio, 2026-05-12, https://blog.trailofbits.com/2026/05/12/go-fuzzing-was-missing-half-the-toolkit.-we-forked-the-toolchain-to-fix-it./
  - Native fuzzing "doesn’t even detect several common bug classes, such as integer overflows, goroutine leaks, data races, and execution timeouts."
  - gosentry adds `--catch-races` and `--catch-leaks`. It found Optimism bugs.
- **Other posts**:
  - "Discovering goroutine leaks with Semgrep", Alex Useche, 2021-11-08.
  - "Unexpected security footguns in Go's parsers", Vasco Franco, 2025-06-17.
- **`trailofbits/semgrep-rules/go`** (18 rules): hanging-goroutine, racy-append-to-slice, racy-write-to-map, missing-unlock-before-return, waitgroup-add-called-inside-goroutine, string-to-int-signedness-cast, and others.
- **`trailofbits/skills`**:
  - semgrep-rule-creator: "**Test-first is mandatory**".
  - dimensional-analysis "Audits code for unit and decimal-scaling bugs".
- **"Your AI agent fixed the bug, but what else did it change?"**, Anish Naik and Marcelo Morales, 2026-10-21: "The review confirmed 21 regressions from over 130 PRs merged".

## Zellic, OtterSec, Halborn, Kraken, Bitso, Chainalysis, Fireblocks, Gemini

- **Zellic**, "Exploring Cosmos: A Security Primer", 2023-02-02: covers non-determinism and casts. "Caution should also be taken when casting from an unsigned integer to a signed integer."
- **The others**: nothing public on Go quality. They were checked through their public GitHub organizations only.
