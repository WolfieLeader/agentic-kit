# Fintech, payments, banking: UK and EU

## Monzo (UK bank)

- **"Move Fast, Don't Break Trust"**, Suhail Patel, QCon London 2026. InfoQ page published 2026-10-23: https://www.infoq.com/presentations/monzo-microservices-devex/
  - Incidents feed checks: "When an incident occurs because of a code bug, a concrete question that you should be asking is, how can I turn that into a check so that that bug doesn't occur in the future?"
  - Ratchet: "Introducing a new static analysis rule stops further additions of bad code being merged and promoting areas that you want to deprecate from. Then you can track and focus on removing existing use cases."
  - Existing violations: "Instead, you can just one-shot it into an LLM and ask it, can you go and fix this? If not, add an ignore tag."
  - Bypass: "you have to escalate to numerous people and effectively have a break glass procedure and justify why you are bypassing these checks"
  - Analyzer ambition: "track the lifetime of a variable across functions to make sure that it's not being mutated concurrently"
  - Egress as checked-in data: "We generate a series of these rule files that sit alongside your code, enumerating all of the valid bits of egress that you are able to do from your service". A CI check keeps them consistent.
  - Review: "Every PR that goes through production requires a human review, so all services have a human code owner, and it's a mandatory reviewer"
- **Suhail Patel, InfoQ article, 2023-05-08**, https://www.infoq.com/articles/cassandra-kubernetes-microservices/
  - "Before making these checks mandatory, we ensure that the existing codebase is cleaned up to avoid engineers being tripped up by failing checks that are not related to their modifications."
  - "The high friction to bypass these checks is intentional to ensure that the correct behavior is the path of least resistance."
- **Matt Heath and Suhail Patel, InfoQ talk, 2020-09-19**, https://www.infoq.com/presentations/monzo-microservices/
  - "We have static analysis as an advanced check on top of that, to make sure that you are not papering over errors."
  - "You have to make a really strong justification and add an explicit annotation or comment in the code to explain why an error is being skipped"
- **Tom Preston, 2022-09-29**, https://monzo.com/blog/2022/09/29/migrating-our-monorepo-seamlessly-from-dep-to-go-modules
  - "we manage our monorepo as a single module"
  - "We also have a check to prevent multiple major versions in `go.mod` with an exceptions list."
  - mockery is pinned via tools.go.
- **Money and idempotency**:
  - Basma Taha, 2022-02-18, https://monzo.com/blog/2022/02/18/how-we-calculate-balances: "every movement of money has an equal and opposite movement"
  - Ryan Kilburn, 2024-08-01, https://monzo.com/blog/building-a-processing-system-for-international-payments: "we perform checks when processing to ensure the result of a payment happens once and exactly once through extensive use of idempotency"
  - Public API, https://docs.monzo.com/: amounts are "as a 64bit integer in minor units of the currency". For `dedupe_id`: "Ensure this remains static between retries to ensure only one deposit is created."
- **Detection controls**, Joost van Oorschot, 2022-02-08, https://monzo.com/blog/2022/02/08/processing-payments-safely-at-scale
  - "Coherence checks are rules that trigger when an object is in an invalid state."
  - Reconciliation of the internal ledger against a settlement account.
- **Agents**, Fabien Deshayes and Oli Haley, 2026-08-14, https://monzo.com/blog/building-agent-chip
  - Agent Chip is "authoring ~10% of all merged PRs at Monzo".
  - Monzo runs "automated code reviews in GitHub". "We're a bank, and observability and control is paramount."
- **OSS** (`monzo/typhon`): CI runs `go vet` and "go test -v -race ./...". Typhon auto-closes response bodies because forgetting to close them "is a common source of resource leaks in Go programs in our experience".
- **Architecture**:
  - Repo: one monorepo, one Go module.
  - Scaffolding: "in that monorepo is a bootstrap generator which outputs a consistent folder structure for every service".
  - Layout: `dao/` for the database, `handler/` for RPC, `consumer/` for Kafka.
  - RPC: protobuf with in-house generators ("a proto plugin that will go and generate the Kafka consumer and producer logic"). The RPC stack runs over HTTP (typhon).
  - Permissions: per-RPC staff permissions are a proto option (Sam Wood, 2022-05-26).
  - Errors: `monzo/terrors` adds error codes and retryability: "Terrors contains the ability to declare whether or not an error is retryable."
  - Testing: tenancy-based staging routed by header, and containerized integration tests.
  - Gates: mandatory code-owner review, break-glass bypass, and checks that become mandatory only after cleanup.
  - DI: not published.

## Formance (Paris, open-source ledger)

Source: `formancehq/ledger` (pushed 2026-11-03; go.mod says go 1.27.0). Files cited: `.golangci.yaml`, `CLAUDE.md` (the same as AGENTS.md), `scripts/agent-check`, `scripts/check-repo-invariants.go`, and `docs/technical/contributing/{testing,ai-review,ai-bugfix-workflow,protobuf,conventions}.md`.

- **Lint config**: golangci-lint v2 with `default: none` and 64 linters. Among them: errcheck, errorlint, exhaustive, forbidigo, gochecksumtype, govet, modernize, nilnesserr, nolintlint, rowserrcheck, sqlclosecheck, staticcheck, sloglint, usetesting, protogetter, fatcontext.
- **forbidigo rules** (`analyze-types: true`). Each rule names its bug class or ticket:
  - Capability rule (invariant I2): `.OpenWriteSession` and `NewWriteSessionFromDB` are forbidden outside an allowlist. "New call sites must be added to the .golangci.yaml exclusions block with a justification."
  - Error rule (EN-1379): "a bare ErrStorageOperation swallows the reason of an admission-contract violation". The rule points to `domain.StoreFailure` instead.
  - Library rule (EN-1781): "pterm.DefaultSpinner leaks an animation goroutine that cannot be stopped while pterm.RawOutput is set".
  - Exclusions are pinned by path and `source:` regex: "Pin the allow rule to the exact call in the exact file".
- **exhaustive is opt-in**: "Only flag switches explicitly tagged with //exhaustive:enforce", and "This is opt-in to avoid disturbing the existing codebase".
- **Custom go/ast invariant checker** (`scripts/check-repo-invariants.go`, run by `agent-check`):
  - "tests must not use time.Sleep outside a synctest.Test bubble; use synctest, deterministic synchronization or require.Eventually"
  - "deterministic FSM paths must not read node-local environment state directly; gate local policy in admission instead"
  - "write proposals may only be built by admission or an allowlisted system producer"
  - Import boundary (EN-1980): the core may not import the API error package, because "a frozen idempotency outcome replays a reason that must stay enum-bound".
- **Agent contract** (CLAUDE.md):
  - "A task is not complete when the code merely looks correct."
  - Agents are told to run `bash scripts/agent-check`, then `agent-check-pr` with a base SHA, "so focused race and subsystem gates are selected from the real diff".
  - Agents are told to "report unresolved concerns instead of silently weakening or skipping a check", and escalate when a task "would require weakening a validation/check".
  - "Raft apply must produce identical results on every node. No randomness, wall-clock-dependent behavior, or node-local state in the FSM apply path."
  - Impossible branches "must surface an invariant failure rather than silently `return nil` or `continue`".
  - "Do not ignore errors. Handle them explicitly, or use `_ = ...` with a justification comment when intentional."
- **AI review and bugfix contracts**:
  - "AI review is a correctness and risk-reduction pass, not a second implementation pass."
  - Bugfix flow: "DISCOVER → REPRODUCE → FIX → VALIDATE → PRE-COMMIT → REVIEW → GUARDED PUSH", with BEFORE_FIX and AFTER_FIX evidence.
- **Testing**:
  - Mutation evidence: "When practical, mutation-check the regression by temporarily removing or bypassing the guarded production call and confirming that the focused test fails."
  - Fuzz inventory gate: "Go fuzz declarations are authoritative." `just fuzz-inventory-check` diffs the target list against every `func Fuzz...`.
  - Dependencies include goleak v1.3.0.
  - Antithesis.
- **Incident**: Clément Salaün (CTO), 2025-05-01, https://antithesis.com/blog/2025/formance/. A transaction-ID gap slipped through because "we hadn't covered this part of our code base with it, which is how the bug got by, undetected by our tests". The fix "took 3 people more than a week".
- **Money**:
  - "All monetary amounts in the ledger (posting amounts, volume inputs/outputs) are **non-negative integers**."
  - `holiman/uint256` handles hot-path arithmetic.
  - "Amounts are capped at 2^256-1."
- **Architecture**:
  - Repo: a single repo with nested modules and Nix-pinned tools.
  - Layering: `internal/{domain,application,adapter,infra}`, partly enforced by the invariant checker.
  - Contracts: gRPC/protobuf with custom protoc plugins (dethash, rpcauth, reader).
    - `buf lint` uses a custom plugin. One rule: "New message field numbers are exactly `1..N`".
    - `buf breaking` gates the wire format.
    - rpcauth: "Missing and unknown policies fail generation."
  - DI: uber fx v1.24.0.
  - Errors: typed domain errors via constructors, plus an exhaustive ErrorKind mapping at the transport layer.
  - Gates: a release-candidate persisted-state policy and a frozen protocol version.

## Countingup (UK e-money business account)

- **Michele Fiordispina, 2022-10-11**, https://engineering.countingup.com/custom-go-vet/
  - The bug: "We recently discovered that we incorrectly used the wrong database pointers within database transactions."
  - Effect: `db` instead of `tx` inside a `RetryingTransaction` callback causes deadlocks under SELECT FOR UPDATE and writes that do not roll back.
  - The fix is a go/analysis pass, `ensuredbtransaction`, that reports "use of non-transactional db pointer within" the callback.
  - Why a check, not review: "This result shows that it's an error that's easy to make and also easy to miss in code reviews."
  - It is gated in CI: "so we added a step in our building process that uses this tool".
  - The check is preventive: it exists "to avoid deploying them in our production environment".

## Form3 (UK payments infrastructure)

- Form3's engineering blog was not read.
- **OSS `form3tech-oss/f1/.golangci.yml`**:
  - "Philosophy: Enable all linters by default, then selectively disable those that add noise or conflict with project conventions."
  - nolintlint uses require-explanation, require-specific and `allow-unused: false`.
  - depguard bans `github.com/pkg/errors` ("Use stdlib error wrapping via fmt.Errorf and errors package").
- **`form3tech-oss/go-ci-fuzz`**: native Go fuzzing in CI, because "Current alternatives (ClusterFuzzLite, go-fuzz, etc.) don't support *Native Go Fuzzing*". It fuzzes for 5 minutes on PRs and 30 minutes on a schedule.

## Thought Machine (Vault core banking)

- No Go-quality posts.
- **OSS `thought-machine/please`**: govet runs enable-all, except shadow, fieldalignment and deepequalerrors.
  - Printf wrappers are registered so vet checks their format strings ("treating them as printf wrappers lets vet check their format strings/args like any other Errorf call").

## Paddle (billing)

- **OSS `PaddleHQ/go-aws-ssm/.golangci.yml`** comes from a central standards repo:
  - "This file should only be updated in the coding-standards ... repo."
  - "Changes will automatically generate a PR into all the go services and libraries".
  - Notable settings:
    - gosec G118 is excluded after "9 of 9 verified false positives across the estate."
    - A revive rule enforces "telemetry keys must be dotted lowercase".
    - sloglint requires context and static messages.
    - A usetesting warning: "--fix rewrites t.Cleanup closures to t.Context(), which is already cancelled there;".

## Qonto (French business bank)

- **`qonto/standards-insights`**: a fleet-wide standards scorer that exports Prometheus metrics ("Standards Insights allows you to follow your applications quality by executing rules (assertions) on them").
- **OSS `postgresql-partition-manager`**: `default: none` with 45 linters, including err113, wrapcheck, forcetypeassert, nolintlint, rowserrcheck and sqlclosecheck.

## Adyen

- **Dwaine Saunderson, 2023-08-25**, https://www.adyen.com/knowledge-hub/mirroring-go-vuln-database-for-airgapped-ci-environment: govulncheck runs in CI against a mirrored database, because "our Gitlab CI runners do not have direct access to the internet".

## Zalando, Allegro, Trendyol, Booking.com, Delivery Hero, Einride

- **Zalando (skipper Makefile)**:
  - "precommit: fmt build vet staticcheck check-race shortcheck"
  - Uses staticcheck "all,-ST1003,-ST1020", gosec, govulncheck, capslock and osv-scanner.
  - `zalando/zally` is an API linter.
- **Allegro (Tomasz Janiszewski, 2017-07-24)**, https://blog.allegro.tech/2017/07/golang-slices-gotcha.html: an `append` aliasing bug "has lived silently for nearly a year".
- **Trendyol**: a Turkish static-analysis tutorial (Furkan Türkal, 2020-05-04). The OSS configs enable gosec, nolintlint, errorlint and noctx.
- **Booking.com and Delivery Hero**: light OSS configs only.
- **Einride**: `einride/goreview` (archived) was retired in favor of golangci-lint.

## Nothing public found

Wise, Revolut, Starling, Curve, Mambu, Checkout.com, Klarna, GoCardless, Upvest, N26, bunq, Tide, Zopa, ClearBank, iyzico, TrueLayer, Getir.

- Mambu, Tide, Zopa, ClearBank and iyzico were checked through their public GitHub organizations only.
