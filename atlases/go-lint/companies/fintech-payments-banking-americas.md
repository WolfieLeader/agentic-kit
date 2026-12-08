# Fintech, payments, banking: Americas

## Stripe

- **Idempotency**, Brandur Leach, 2017-02-22, https://stripe.com/blog/idempotency: "accidentally calling it twice would lead to the customer being double-charged, which is very bad". "Use idempotency and idempotency keys to allow clients to pass a unique value and retry requests as needed." "Use techniques like exponential backoff and random jitter."
- **Ledger**, Ilya Ganelin, 2024-02-16, https://stripe.dev/blog/ledger-stripe-system-for-tracking-and-validating-money-movement: "Ledger is based on double-entry bookkeeping, a standard method for guaranteeing that all money in a system is fully accounted for by balancing credits and debits." "Transactions previously published into Ledger cannot be deleted or modified". "Clearing measures the fraction of Ledger that is appropriately zeroed out at steady state." The post does not say which language Ledger is written in.
- **Minions (coding agents)**, Alistair Gray, 2026-02-09 and 2026-02-19, https://stripe.dev/blog/minions-stripes-one-shot-end-to-end-coding-agents (and `-part-2`):
  - Stripe-required steps: minion runs "mix the creativity of an agent with the assurance that they'll always complete Stripe-required steps like linters".
  - Local lint is a fixed step: "We run a subset of linters as a deterministic node within the agent devloop blueprint, and loop on that lint node locally before pushing an agent's branch". A pre-push heuristic lint "takes less than five seconds".
  - CI is capped at two rounds: "After the second push and CI run, we send the branch back to its human operator for manual scrutiny."
  - Rules are scoped: "almost all agent rules at Stripe are conditionally applied based on subdirectories".
- **stripe-go** (OSS repo config, not necessarily internal policy):
  - `.golangci.yml` (v2) enables staticcheck "all" (minus ST1020/ST1021) and errcheck.
  - Pre-existing findings are excluded per path and rule, with a ticket reference ("Deferred lint fixes: pre-existing issues surfaced by the golangci-lint", DEVSDK-3134). This is a baseline kept as exclusions.
  - Tests run with `-race`, and golangci-lint is pinned to v2.11.4.
  - `.claude/CLAUDE.md` marks generated files as do-not-edit.
- **Money types (stripe-go v87 code)**:
  - `amount.go` says: "Amount describes a monetary amount in a specific currency in minor units". The struct is `{Currency; Value int64}`, and amount fields are `*int64` in the "smallest currency unit".
  - Sub-minor prices (`UnitAmountDecimal`) use `shopspring/decimal` v1.4.0. This is the only decimal field.
  - Percentages are `*float64`: `PercentOff` on coupons and `Percentage` on tax rates.
- **stripe-cli** (OSS, read 2026-12-07):
  - `.golangci.yml` is `default: none` with 15 linters. govet runs with `enable-all` minus `fieldalignment` and `shadow`, and staticcheck with `checks: all`.
  - `internal/lint/errorcategory` is a custom go/analysis analyzer: "require semantic categories when creating errors". It allows errors wrapped with `fmt.Errorf` and `%w`, skips test and generated files, and has analysistest testdata.
  - `make lint` runs golangci-lint v2.15.0 and then `go run ./internal/lint/errorcategory/cmd ./...`. Tests run with `-race`.
- No Stripe post on Go static analysis was found.
- Architecture:
  - Repos: "cloning gigantic git repositories, warming Bazel" and "all of Stripe's main repos"; the posts are not Go-specific.
  - Testing: "over three million" tests, with CI autofixes.
  - Money-path gate: the Ledger data-quality platform (clearing, alerting).
  - Templates, layering, RPC, DI and errors: not published for Go.

## American Express

- **"Go at American Express Today"**, Benjamin Cane, 2025-07-16, https://americanexpress.io/go-at-american-express-today/
  - Race detection: "to ensure we catch concurrency bugs early, we enable [Data Race Detection] in our tests by default".
  - Goroutine leaks: "We've embraced the sync & context packages along with ensuring the use of defer to avoid goroutine leaks".
  - Service template: "we created a "Paved Road" or "Golden Framework" which has built-in support for non-functional requirements like observability, asynchronous health checks, graceful shutdown, and security".
  - "Off-Roading" toolkit: internal packages that "often wrap open-source packages tailored to our unique internal infrastructure".
  - Scale: "Nearly 1,000 engineers actively collaborate in our internal Go channel".
- **"Choosing Go"**, Benjamin Cane, 2019-11-25, https://americanexpress.io/choosing-go/: "Go provides tooling to catch unhandled errors. These tools can easily be integrated into a continuous integration pipeline."
- OSS (`americanexpress/simplemli`): CI runs a gofmt check and golangci-lint `--enable-only misspell,revive,errname`, plus a race benchmark job.
- Architecture:
  - Cells: from "Cell-based architecture for resilient payment systems" (2026-06-11), each cell "Has no synchronous cross-cell dependencies in the critical path of processing transactions."
  - Money-path deploy gate: from "Migrating the payments network twice" (2026-03-12, Cane and Tristan Fuentes):
    - Rollout runs shadow traffic, then canary routing by transaction attributes, with immediate full revert on anomalies.
    - Shadow traffic "provided a final validation step before routing live traffic".
  - Template: Paved Road (above).
  - Monorepo, RPC, DI and errors: not published.

## Capital One

- Older Go posts only:
  - "A Serverless and Go Journey", 2018-11-21, Jamie Garcia
  - "Go Is Boring", 2020-06-22, Jon Bodner
  - "Doing Well by Doing Bad", 2018-10-17, Jon Bodner
- No linter is named. Bodner's satire names these bad Go patterns:
  - A `PanicIfErr` helper.
  - `init()` and blank imports for config.
  - Package-level mutable state ("If you stay away from modifying package-level variables in Go it's very easy to see exactly how data is being modified.").
- Architecture:
  - Deploys are Lambda canaries ("allow us to deploy 5% of any lambda update") with automatic rollback.
  - Testing uses SAM local.
  - Everything else: not published. The Go OSS repos are archived.

## Block / Square / Cash App

- **"AI-assisted development at Block"**, Angie Jones, 2026-01-18, https://engineering.block.xyz/blog/ai-assisted-development-at-block
  - Practices: AGENTS.md per repo; "Enable automated AI code review on PRs with customizable focus areas"; headless agents "fix CI failures, and push changes".
  - Scale: one monorepo with "650+ deployable services".
  - The post does not cover lint as an agent guardrail.
- **block/spirit** (Go, MySQL schema change; OSS config):
  - `.golangci.yaml` enables errcheck, govet, staticcheck, gocritic, errorlint, modernize, noctx, bodyclose, exhaustive, rowserrcheck, testifylint and depguard.
  - depguard bans `github.com/go-sql-driver/mysql` because "Two MySQL drivers in one binary define two field-identical but distinct *mysql.MySQLError types". `errors.As` "keeps compiling while quietly answering "no"" ... "so retries stop happening".
  - A pre-push hook (`.githooks/pre-push`) runs golangci-lint in Docker.
  - AGENTS.md:
    - "Consequences of bugs are serious (data loss in financial systems)".
    - "Integration tests connect to real MySQL — there are no mocked database tests for core logic".
    - Compile-time interface assertions, "so a signature drift fails the build".
- **block/codecrucible**: an LLM security scanner with SARIF output ("validates findings through a dedicated audit pass").
- **cashapp/hermit**: `.golangci.yml` is "Based on https://github.com/maratori/golangci-lint-config". It has about 60 linters, including gochecksumtype, musttag, nilnesserr, spancheck and sqlclosecheck, with depguard banning `math/rand` and `log`.
- Architecture:
  - One monorepo of 650+ services.
  - Real-database integration tests (spirit).
  - Everything else: not published for Go.
- **ghostunnel** (a TLS proxy, formerly `square/ghostunnel`, now `ghostunnel/ghostunnel`; not in the repository tables; read 2026-12-07):
  - `.golangci.yml` is `default: standard` plus 23 named linters, each group with a comment that says why it is on.
  - depguard denies `math/rand` and `math/rand/v2`: "use crypto/rand; math/rand is not cryptographically secure".
  - forbidigo bans `runtime.GOMAXPROCS`, `os.Exit` and the `Fatal`/`Panic` families outside tests.
  - gosec findings G401, G405, G501, G502 and G505 are excluded only under `certloader/jceks/`, because "The JCEKS format mandates MD5, DES and SHA-1".

## PayPal / Braintree

- go.dev case study (2020-06-01): "PayPal's build, test, and release pipelines—all built in Go"; JunoDB was rewritten in Go.
- Braintree: nothing public found. Architecture: not published.

## Goldman Sachs, JPMorgan Chase

Nothing public on Go. Neither org has non-archived Go repos.

## Robinhood

- SE Daily SED1136 (2020, Jaren Glover): trading and market-data services were rewritten from Python to Go; "a Go lang and Postgres shop".
- **"Security review at the speed of agents"**, Vikram Ashtaputre, 2026-10-19, https://robinhood.com/us/en/careers/blog/security-review-at-the-speed-of-agents/
  - Static analysis coverage: "We run static analysis everywhere, and it catches what its rules describe: unparameterized queries, dangerous function calls, hardcoded secrets."
  - Gap: "context bugs, where the code looks fine on its own and the flaw only shows up once you know how the pieces connect".
  - Go BOLA example: a resource is "fetched by caller-supplied ID alone".
  - An LLM agent pipeline (Prowler) handles that gap: "So far, 92% have been confirmed at root cause".
- **"Customer journey: the first-principles approach to SDLC"**, 2026-09-02, https://robinhood.com/us/en/careers/blog/customer-journey-the-first-principles-approach-to-sdlc/: "We use static analysis of server code to build the full call graph." "any service that can block a mission-critical journey automatically becomes Tier 0".
- Architecture:
  - Journey-based tiering; test depth follows criticality.
  - Python and Go APIs.
  - Everything else: not published.

## Plaid

- CNCF post, Mark Robinson, 2023-07-17, https://www.cncf.io/blog/2023/07/17/plaid-pain-free-deployments-at-global-scale/: "At Plaid we use a monorepo with several hundred services." Argo Rollouts and Linkerd give "automated canary releases for every service, every time".
- "Goodbye Dockerfile, hello Bazel", https://engineering.plaid.com/goodbye-dockerfile-hello-bazel-doubling-our-ci-speed-plaid-c6b25c491c2c: "In December 2023, our Go monorepo was home to 150+ Go services."
- Nothing published on linting.

## Brex

- Nothing on Go quality.
- OSS `brexhq/substation`: nolintlint with require-explanation and require-specific, errcheck check-type-assertions, exhaustive, rowserrcheck, sqlclosecheck, cyclop and gocognit.
- OSS `brexhq/CrabTrap`: a Go "LLM-as-a-judge HTTP proxy to secure agents".

## Ramp, Chime, Affirm, Marqeta, Lithic, Mercury, Nubank

Nothing public on Go quality.

- Mercury uses Haskell.
- Nubank uses Clojure/Datomic.
- Ramp's GitHub org returns 404.
- Chime only shows Go in job posts.
- Marqeta's and Lithic's Go repos are generated SDKs.

## Moov (moov-io, Moov Financial)

Source: the shared CI script https://github.com/moov-io/infra/blob/master/go/lint-project.sh, which every moov-io repo runs in `make check`. No blog post covers it.

- **Default linters** (used when a repo has no config):
  - "asciicheck,bidichk,bodyclose,durationcheck,exhaustive,fatcontext,forcetypeassert,gosec,misspell,nolintlint,protogetter,rowserrcheck,sqlclosecheck,testifylint,wastedassign"
  - Strict add-ons include nilnesserr, sloglint and usetesting.
- **forbidigo with analyze-types** bans:
  - `^math/rand$`
  - `plugin`
  - `^panic$`
  - `reflect` `.Call`
  - `fmt.Print*`, unless `GOLANGCI_ALLOW_PRINT` is set
- **Rule in the script's moovfinancial branch**: "Prevent UUID direct inspections in favor of moovfinancial/go-http". The typed `mvalidation.IsID[type]` is used instead.
- **staticcheck ratchet**: "Enable staticcheck with auto-fixable rules only" (`S1*`, selected `QF*`). SA and ST checks come later.
- **Race detector on by default**: `GORACE='-race'`.
- **nilaway is opt-in**: "nilaway can deliver false positives so it's not currently allowed inside of golangci-lint".
- **Other checks**: sqlvet, the custom analyzer `adamdecaf/xmlencoderclose`, gitleaks and govulncheck.
- **Dependency gates**:
  - Retracted module versions fail the build.
  - OSS builds fail on private deps.
- **Coverage gate**: "statement coverage is not sufficient". `moov-io/ach` sets `COVER_THRESHOLD=85.0`.
- **Fuzzing**: moov-io/ach runs three fuzz targets daily, each with `-fuzztime 10m` (`.github/workflows/fuzz.yml`).
- Architecture:
  - Polyrepo with one shared CI script.
  - Typed IDs.
  - Everything else: not published.

## Modern Treasury (Rails)

"How to scale a ledger, part VI", Matt McNierney, 2023-01-10 (updated 2025-08-27):

- "Notice that the idempotency key is generated outside of the retry loop, ensuring that the same string is sent when the client is retrying."
- Keys are stored 24 hours.
- Entries carry version and balance locks.

## Increase

API docs, https://increase.com/documentation/idempotency-keys:

- The key "should be a unique value you pre-allocate in your system *before* invoking the creation method".
- Reusing a key for a different object returns 409 `idempotency_key_already_used_error`.

## Mercado Libre / Mercado Pago

- **"For devs by devs"**, Sebastian Orfino, 2024-08-28, https://medium.com/mercadolibre-tech/for-devs-by-devs-67a395a03c3f
  - Go share: "Approximately half of our productive traffic flows through Go applications".
  - Toolkit: go-core and go-platform; requirements included "HTTP clients that allow setting retry policies, backoff, and timeouts".
  - Opt-in: "no one is forced to use any particular library".
- go.dev case study (2019-11-10): Fury gives "proven templates for a variety of service types". "Every app, every program, every microservice is hosted on its own GitHub repository".
- Architecture:
  - Polyrepo, one repo per service.
  - Fury templates.
  - Lint, DI, RPC and errors: not published.

## PicPay

- **"Organizing projects and defining names in Go"**, Elton Minetto, 2023-05-26
  - Layout: domain packages, `cmd/`, `internal/` adapters.
  - Boundary rule: "There must be no dependencies between domain packages."
- **Error handling post** (2023-03-24): wrap errors with `%w`.
- Architecture:
  - Hexagonal/clean layering.
  - Manual DI in `main.go`.
  - `%w` wrapping.
  - Everything else: not published.

## Pismo (Visa), Stone, Rappi, EBANX, dLocal, Bitso, Kueski, Ualá, Wealthsimple

- Pismo's stack post (2021-06-28) lists "Golang (because we need high throughput)" and Istio.
- The rest have nothing public on Go quality. EBANX, dLocal, Kueski, Ualá and Wealthsimple were checked through their public GitHub organizations only.
