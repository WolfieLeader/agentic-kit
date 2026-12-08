# Recurring checks

Checks and practices that recur in the surveyed companies and projects, with who runs each one. Sources are in the [company files](companies/README.md) and in [practitioners.md](practitioners.md).

## Transactions and money

1. **Outer database handle inside a transaction callback.** Custom go/analysis passes flag use of the outer `db` or `repo` handle inside a `Transaction(ctx, func(tx) error {...})` callback. lnd's `txscope` requires inline callbacks, so a named function cannot bypass the check; `transactioncheck` recurses into helper functions that receive the outer repo.
   - Who: Countingup `ensuredbtransaction`, lnd `txscope`, coder `intxcheck`, Léon H. `transactioncheck`.
2. **Silent integer truncation.** Optimism's `bigint` plugin flags `big.Int.Uint64()` calls, which silently truncate, and offers `bigs.Uint64Strict` as an autofix. Prysm's `uintcast` flags uint casts that could overflow; a finding is suppressed with `lint:ignore uintcast` plus a reason. gosec G115 checks integer type conversions only, not arithmetic.
   - Who: Optimism `bigint`, Prysm `uintcast`, Trail of Bits `string-to-int-signedness-cast` (semgrep).
3. **Explicit rounding direction.** dYdX's `BigMulPpm` takes the rounding direction as a parameter. Osmosis rounds in the pool's favor (inputs up, outputs down, fees up). Mercari's go-bps fee example always rounds down.
   - Who: dYdX `BigMulPpm`, Osmosis, Mercari go-bps.
4. **Construction through constructors, with every field set.** TiDB's `constructor` analyzer checks that structs are not created without their constructors. Nitro's `structinit` forces literals tagged `// lint:require-exhaustive-initialization` to set every field. Optimism scopes exhaustruct to specific I/O structs. CyberAgent tried `maranqz/gofactory` to force use of validating factories.
   - Who: TiDB `constructor`, Nitro `structinit`, Optimism (exhaustruct), CyberAgent (gofactory).
5. **Idempotency keys created once, before the retry loop.** Modern Treasury generates the key outside the retry loop. Increase asks for a key pre-allocated before the call and returns 409 when a key is reused for a different object. Monzo's `dedupe_id` stays static between retries. Stripe's idempotency post describes keys that let clients "retry requests as needed". dochia.dev stores a request hash with the key and treats the same key with a different command as a hard error.
   - Who: Modern Treasury, Increase, Stripe, Monzo `dedupe_id`, dochia.dev.
6. **Foreign calls inside a database transaction.** Razorpay's Outboxer records tasks "as part of the same local database transaction" and requires idempotent tasks. Brandur Leach splits work around "foreign state mutations" into atomic phases with recovery points.
   - Who: Razorpay Outboxer, Brandur Leach.
7. **Allowlisted call sites for sensitive write APIs.** Formance's forbidigo rule (invariant I2, `analyze-types`) forbids `.OpenWriteSession` and `NewWriteSessionFromDB` outside an allowlist; each exclusion is pinned by path and `source:` regex, with a justification. TiDB's `assertionapi` restricts the txn assertion API to `pkg/table/tables`. A Vault semgrep rule outside the gating set (`tools/semgrep/physical-storage.yml`) flags "Bypassing encryption by accessing physical storage directly".
   - Who: Formance invariant I2, TiDB `assertionapi`, Vault semgrep (non-gating).
8. **Wall clock, randomness and node-local environment reads in deterministic code.** Formance's invariant checker forbids node-local environment reads in FSM paths, and its CLAUDE.md bans randomness and wall-clock-dependent behavior in the FSM apply path. Temporal's workflowcheck flags `time.Now`, map range, `go` and `os.Stdout` in workflow code. Thorchain flags uncommented map iteration and `rand` in consensus-critical packages. CockroachDB bans `time.Now` in favor of `timeutil`.
   - Who: Formance, Temporal workflowcheck, Thorchain, CockroachDB.
9. **Exhaustive switches on enums.** Formance runs exhaustive in opt-in mode: only switches tagged `//exhaustive:enforce` are checked. CyberAgent runs `exhaustive` plus its custom `iotyper-lint`, which detects `iota` const blocks without a named type, because those escape `exhaustive`.
   - Who: Formance, CyberAgent `iotyper-lint`.

## Errors, concurrency, resources

10. **`return nil` inside an `err != nil` branch, and `(nil, nil)` returns.** Vault's `gonilnilfunctions` "Verifies that every go function with error as one of its two return types cannot return nil, nil". `nilerr` (gostaticanalysis) is one of the examples in tenntenn's deck, and Formance and cashapp/hermit enable nilnesserr.
    - Who: gostaticanalysis `nilerr`, CockroachDB `returnerrcheck`, Vault `gonilnilfunctions`, nilnesserr (Formance, hermit).
11. **Written reasons for ignored errors and suppressions.** Monzo requires "an explicit annotation or comment in the code to explain why an error is being skipped", and Formance's CLAUDE.md asks for `_ = ...` "with a justification comment when intentional". Both are stated conventions, not linter settings: errcheck's `check-blank` flags `_ =` assignments, and no configuration requires a comment. For `//nolint`, nolintlint is configured with `require-explanation` (Form3 f1, Brex substation, Teleport, Cosmos SDK), `require-specific` (Form3 f1, Brex substation, Chainlink) and `allow-unused: false` (Form3 f1).
    - Who: Monzo, Formance, Form3, Teleport, Brex, Chainlink, Cosmos SDK.
12. **Deferred unlocks, locks held at return and recursive read locks.** CockroachDB's `deferunlockcheck` "checks that usages of mutex Unlock() are deferred". Mattermost's `mutexLock` checks "for cases where a mutex is left locked before returning", and a Vault semgrep rule flags "Lock $LOCK not unlocked on branch with $COND". Prysm's `recursivelock` "Checks for recursive or nested RLock calls". gh-aw has a `manualmutexunlock` linter.
    - Who: CockroachDB `deferunlockcheck`, Mattermost `mutexLock`, Vault semgrep, Prysm `recursivelock`, gh-aw `manualmutexunlock`.
13. **Goroutines started through a wrapper, and leak checks in tests.** CockroachDB's `forbiddenmethod` bans `errgroup.Go` in favor of `ctxgroup` and includes a naked `go` analyzer, and its TestMissingLeakTest requires every test package to call leaktest. gh-aw has a `goroutinemissingrecover` linter. Datadog's review guideline names goroutine leaks among the most common bugs.
    - Who: CockroachDB (`ctxgroup`, TestMissingLeakTest), gh-aw `goroutinemissingrecover`, Datadog.
14. **`panic` outside init, and unchecked type assertions.** Prysm's `nopanic` discourages `panic()` except in init functions, and Moov's forbidigo bans `^panic$`. Nitro and Brex (substation) enable errcheck's `check-type-assertions`, and Moov and Qonto enable forcetypeassert.
    - Who: Prysm `nopanic`, Moov, Nitro, Brex, Qonto.
15. **Layer boundaries enforced with import rules.** Formance forbids the core from importing the API error package (EN-1980). PicPay's layout guide states "There must be no dependencies between domain packages." Vitess and Teleport draw boundaries with depguard, and Sourcegraph's `dbconn` analyzer uses analysis Facts to keep the `dbconn` package out of certain dependency trees. Block's spirit uses depguard to ban a second MySQL driver.
    - Who: Formance EN-1980, PicPay, Vitess, Teleport, Sourcegraph `dbconn`, Block spirit.
16. **Unclosed database resources.** SpiceDB's `iferrafterrowclosecheck` "reports any rows.Close() calls not immediately followed by error checks". gcpug/zagane flags Spanner transactions and iterators that are never closed. sqlclosecheck and rowserrcheck are enabled in the Formance, Moov, Qonto and Brex configs.
    - Who: SpiceDB `iferrafterrowclosecheck`, gcpug/zagane, sqlclosecheck, rowserrcheck.
17. **MAC comparison with `bytes.Equal`.** A Vault semgrep rule flags "Comparing a MAC with bytes.Equal()".
    - Who: Vault semgrep `hmac-bytes.yml` (rule `use-hmac-equal`).

## Process

18. **False-positive limits by enforcement point.** Google's build-breaking checks are held to no effective false positives; review-time checks may show up to 10%, and the Tricorder team disables an analyzer whose "Not useful" ratio goes above 10%.
    - Who: Google (CACM paper).
19. **Existing findings handled before enforcement.** Google, Monzo and DigitalOcean fix all existing findings before a check becomes blocking. lnd, Vault and Kubernetes gate only new code (`new-from-rev`, revgrep). Datadog, Cybozu and stripe-go keep existing findings as a baseline of exclusions, and Datadog marks its depguard baseline "DO NOT ADD NEW ENTRIES".
    - Who: Google, Monzo, DigitalOcean, lnd, Vault, Kubernetes, Datadog, Cybozu, stripe-go.
20. **Incidents and repeated review comments turned into checks.** Monzo asks of each incident caused by a code bug "how can I turn that into a check". tenntenn's rule is "レビューで毎回指摘しているようなものはツールにする" (whatever you flag in every review, make into a tool). Merpay's `/improve-review-pr` command and gh-aw's `pr-to-go-linter` skill use an LLM to turn a fixed bug into a review check or a go/analysis linter. A SpiceDB maintainer says writing analyzers is "probably 10x easier now with LLMs".
    - Who: Monzo, tenntenn, Mercari `/improve-review-pr`, gh-aw `pr-to-go-linter`, AuthZed.
21. **Analyzer tests with analysistest fixtures.** Tailscale (`lowerell`, `subtestnames`), Nitro, lnd and Thorchain ship testdata for their analyzers; Tailscale's `jsontags` has no test. Prysm's README notes that its analyzers' unit tests are ignored in the Bazel build files and do not run in CI.
    - Who: Tailscale, Nitro, lnd, Thorchain; Prysm is the counterexample.
22. **Coding agents run the same deterministic checks as human changes.** Stripe runs a lint node in the agent loop and caps CI at two rounds before sending the branch back to a human. Formance's CLAUDE.md requires `scripts/agent-check` and tells agents to report concerns instead of weakening or skipping a check. Thorchain forbids bots and agents from weakening or skipping tests and from self-applying labels. Optimism's reviewer agent runs the custom lint first. CyberAgent, Datadog and Grafana (Flint, a lint orchestrator) run the linter inside the agent's loop.
    - Who: Stripe, Formance, Thorchain, Optimism, CyberAgent, Datadog, Grafana Flint.
23. **`-race` in test runs, and repeated reruns of new or changed tests.** Amex, Moov, Cybozu and Tailscale run tests with `-race`, Tailscale with `-count=1`. Teleport's Flaky Tests Detector reruns new or changed tests 100 times, and Uber's Dr.Fix validates a race fix with about 1,000 reruns.
    - Who: Amex, Moov, Cybozu, Tailscale, Teleport, Uber Dr.Fix.
24. **Risk labels and extra review for money-critical changes.** lnd classifies PR severity with Claude and applies the label in a deterministic step; critical areas require expert review. Celestia requires a risk-level PR title, with deep review for `[high]`. Osmosis assigns a reviewer who was not a primary author to each module with notable changes. Thorchain's REVIEW.md blocks approval on any doubt about determinism or funds safety. Coinbase uses a two-phase propose/commit flow so that refunds and limit overrides do not rest on one person, and Monzo requires a code-owner review on every PR.
    - Who: lnd, Celestia, Osmosis, Thorchain, Coinbase, Monzo.

## Money-handling practices

- **Representation**:
  - int64 minor units plus a currency code: Stripe `Amount{Currency; Value int64}`, Monzo API ("64bit integer in minor units"), Mercari amounts.
  - Bounded big integers where amounts can be huge: Formance non-negative uint256 ("Amounts are capped at 2^256-1"), Cosmos `math.Int` (256-bit, `SafeAdd` errors on overflow).
  - Decimals for sub-minor prices: stripe-go uses `shopspring/decimal` only for `UnitAmountDecimal`, and `*float64` for `PercentOff` and the tax-rate `Percentage`. Mercari stores rates as integer basis points with go-bps.
  - No surveyed source stores money amounts as floats. Mercari's go-bps post says money math has to handle decimals without `float64`. No surveyed company bans float types with an analyzer; Thorchain's `float_comparison` flags comparisons between floats.
- **Arithmetic**:
  - Overflow-checked or saturating helpers: Nitro `arbmath`, Cosmos `SafeAdd`, Optimism `Uint64Strict`.
  - gosec G115 checks integer type conversions only, not `+`, `-` or `*`. lnd, Cosmos SDK, celestia-node and thornode disable it.
  - Explicit rounding direction: dYdX `BigMulPpm` takes it as a parameter, and Mercari's go-bps fee example rounds down. Osmosis rounds in the pool's favor (inputs up, outputs down, fees up).
  - Math fuzzed against reference libraries: Nitro, Cosmos `LegacyDec`, govalues cross-checked against apd and shopspring.
- **Ledger**:
  - Double entry with immutable entries: Stripe Ledger ("cannot be deleted or modified"), Monzo ("equal and opposite movement").
  - Reconciliation and coherence checks: Monzo "Coherence checks are rules that trigger when an object is in an invalid state." Stripe "clearing".
- **Idempotency**:
  - The key is pre-allocated before the call and stays the same across retries: Increase, Modern Treasury, Monzo `dedupe_id`.
  - A request hash is stored with the key, and the same key with a different command is a hard error: dochia.dev. Increase returns 409 when a key is reused for a different object.
  - Exactly-once comes from idempotency at each step: Monzo international payments.
- **Transaction scoping**:
  - Only `tx` is used inside transaction callbacks: Countingup, lnd, coder, Léon H. (`transactioncheck`).
  - Foreign calls stay outside the transaction, with an outbox written in the same local transaction: Razorpay, Brandur Leach.
  - Errors returned from retried Spanner transaction callbacks are not wrapped: gcpug/zagane `wraperr`.
- **Determinism**: replicated state-machine code avoids wall-clock, random and environment reads, and iterates in sorted order (Formance, Cosmos, Thorchain).
- **Gates**:
  - Two-person rule for refunds and limit overrides (Coinbase).
  - Mandatory code owner (Monzo).
  - Shadow traffic, then canary by transaction attribute, with full revert on anomaly (Amex).
  - Journey-based tiering (Robinhood).
  - Risk-labelled PRs with expert review (lnd, Celestia).
