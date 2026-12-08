# Big tech and Go infrastructure

## Google

- **"Lessons from Building Static Analysis Tools at Google"**, CACM, 2018-04-01, Sadowski, Aftandilian, Eagle, Miller-Cushon, Jaspan: https://cacm.acm.org/research/lessons-from-building-static-analysis-tools-at-google/
  - **Effective false positive**: an issue is one "if developers did not take positive action after seeing the issue".
  - **Build-breaking (compiler) checks** are held to "produce no effective false positives" and "report issues affecting only correctness rather than style or best practices". Each needs a mechanical fix.
  - **Review-time checks**: "analysis results shown during code review are allowed to include up to 10% effective false positives".
  - **Feedback loop**: every finding has "Please fix" and "Not useful" buttons. "If the ratio for an analyzer goes above 10%, the Tricorder team disables the analyzer".
  - **Rollout**: authors fix every existing finding first. This ratchets "the quality of Google's codebase one small step at a time, without regressions".
  - **Where findings appear**: "Tricorder presents issues only when a developer is changing the code in question". The guiding rule: "Do not just find bugs, fix them."
- **Software Engineering at Google, ch. 20**: https://abseil.io/resources/swe-book/html/ch20.html
  - "We have found repeatedly that developers ignore compiler warnings."
  - "Some teams have written their own custom presubmits."
- **AI and static analysis**:
  - **AI code migrations**, Stoyan Nikolov and Siddharth Taneja, 2024-07-18: https://research.google/blog/accelerating-code-migrations-with-ai/
    - Static tools (Kythe, Code Search) find the sites, then Gemini edits them.
    - "The two most common validations are compiling the changed files and running their unit tests."
    - Result: "80% of the code modifications in the landed CLs were AI-authored".
  - **ML-resolved review comments**, Alexander Frömmgen and Lera Kharatyan, 2023-05-23: https://research.google/blog/resolving-code-review-comments-with-ml/
- **Architecture**:
  - **Build**: monorepo; "All code in Google's repository builds with a customized version of the Bazel build system".
  - **Change tooling**: Kythe and Code Search for large-scale changes.
  - **Review**: Critique, plus per-project presubmits.

## Uber

- **uReview**, 2025-08-12: https://www.uber.com/us/en/blog/ureview/
  - Reviews more than 90% of about 65,000 weekly diffs across 6 monorepos, Go included.
  - "Engineers who interact with the tool mark 75% of its comments as useful."
  - "Precision Is More Valuable than Volume".
  - "For simple or syntactic patterns, linters are accurate, reliable, and cheap—we should continue using them."
  - "best practices that aren't checkable by linters are often a great fit for LLMs".
- **Dr.Fix** (PLDI 2025), Behrang, Zhang, Liu, Chabbi (Uber) and Saioc: https://arxiv.org/abs/2504.15637
  - Scale: about 100M lines of Go; -race finds 5-15 "new data races per day".
  - Method: an LLM plus retrieval of past fixes, starting from -race reports.
  - Results: "Dr.Fix successfully generated automated fixes for 224 (55%) of these data races"; "developers approved 193 (86%)".
  - Validation: "The validator passing all tests with no data race detected is necessary, but not a sufficient condition to fix a data race." They rerun about 1,000 times under -race.
- **LeakProf**, Georgian-Vlad Saioc and Milind Chabbi, 2022-11-10: https://www.uber.com/blog/leakprof-featherlight-in-production-goroutine-leak-detection/
  - Production detection of blocked goroutines via pprof: "finding 10 critical leaking goroutines, and only 1 false positive".
  - Named patterns: Timeout Leak and NCast Leak, both fixed with buffered channels.
  - The post notes "opportunities for the development of linters tailored for reporting and preventing leaks".
- **Piranha**: "At Uber, it is mostly used to clean up stale feature flags."
- **Software factory**, Uday Kiran Medisetty, 2026-08-27: agents handle "code review, self-healing CI failures".
- **Architecture**:
  - **Go monorepo**, Zhongpeng Lin, 2020-05-13: https://www.uber.com/us/en/blog/go-monorepo-bazel/
    - "over 70,000 files in our Go monorepo", built with Bazel and Gazelle.
  - **Continuous deployment**, Rasmus Vestergaard, 2024-08-26: https://www.uber.com/us/en/blog/continuous-deployment/
    - "4,500 microservices distributed across 3 monorepos". The Go repo takes "more than 1,000 commits per day".
    - Risky, cross-cutting commits roll out by service tier, and the rollout halts if services degrade.
  - **RPC and DI**: Uber authored yarpc and fx, but no cited source describes how it uses them internally.

## Cloudflare

- **DNS fuzzing**, Filippo Valsorda, 2015-08-06: https://blog.cloudflare.com/dns-parser-meet-go-fuzzer/
  - go-fuzz with a corpus seeded from production pcaps.
  - Differential fuzzing of pack/unpack round trips.
- **OSS configs** (read 2026-12-07):
  - `cloudflare/cloudflared` `.golangci.yaml`: 31 linters named under `enable`, among them exhaustive, gosec, sqlclosecheck, testifylint, tparallel and zerologlint. `issues.new-from-rev` is pinned to a commit with `whole-files: true`, so findings are reported only in files changed since that commit.
  - `cloudflare/circl` `.golangci.yaml`: `default: none` with 19 linters. depguard is an allow-list (`$gostd`, `golang.org/x`, `github.com/bwesterb/go-ristretto`, `github.com/cloudflare/circl`), and gosec excludes G115.
- No Cloudflare post on Go lint or race detection was found.

## Twitch / AWS

- **Twirp**, Spencer Nelson, 2018-01-16: "gRPC implements structured RPCs but we found that its complexity and sprawl brought an unacceptable number of bugs".
- **GC ballast**, Ross Engers, 2019-04-10.
- **aws-sdk-go-v2 Makefile**:
  - `unit-race` "Runs `go test` with `-race` flag".
  - gorelease checks API diffs per module.

## GitLab

- **Go standards guide**: https://docs.gitlab.com/development/go_guide/
  - "Inject dependencies as parameters".
  - "Decide if you want to expose the underlying error to the caller. If so, use `%w`, if not, you can use `%v`."
  - "The introduction of a new dependency should be argued in the merge request".
  - gosec runs through SAST.
  - LabKit is the shared observability library.

## HashiCorp (Vault)

- **`tools/codechecker`**, a custom go/analysis vettool:
  - `gonilnilfunctions`: "Verifies that every go function with error as one of its two return types cannot return nil, nil".
  - `godoctests` and `gonotestcore`.
  - New-code-only gating: output is "piped to revgrep which will only return an error if new piece of code violates" the check.
- **Gating semgrep rules** (`tools/semgrep/ci`, run with `--error`):
  - "Comparing a MAC with bytes.Equal()"
  - "Lock $LOCK not unlocked on branch with $COND"
  - return-nil-error, bad-nil-guard, error-shadowing
  - defer-http-body-close-in-loop
- **Non-gating semgrep rules** (`tools/semgrep`, run by `make semgrep` without `--error`): among them `physical-storage.yml`, "Bypassing encryption by accessing physical storage directly".
- **Other gates**: a staticcheck deprecations check and protolint.

## Grafana Labs

- **Flint**, Gregor Zeitlinger, 2026-06-17: https://medium.com/grafana-labs/flint-a-linter-setup-that-doesnt-slow-down-your-ai-agent-e3a85044c4c2
  - "The real fix is to let the agent run the linter and auto-fix its own output on every iteration."
  - Native via mise, diff-only, and "a clean run prints nothing".
  - Flint is a lint orchestrator, not a Go linter: a Rust binary that runs each language's linters through mise, golangci-lint among them.
- **Mimir lint config** (forbidigo): "Do not use CloseSend on a server-streaming gRPC stream. Use util.CloseAndExhaust instead."
- **Loki** (2026-09-23): faillint rules were moved to depguard because faillint fails on Go 1.27.

## Datadog

- **`datadog-agent` AGENTS.md** (last commit 2026-11-02):
  - Agents are told to run `dda inv linter.go`, never raw golangci-lint.
  - "Code reviewer plugins for Go and Python are available from the Datadog Claude Marketplace".
  - "Area-specific review rules live in `codereview_guideline.md` files co-located with the code they cover".
  - Agents are told to fix gaps they notice in an AGENTS.md or skill file.
- **`codereview_guideline.md`**:
  - "The most common bugs are send-on-closed-channel during shutdown and" goroutine leaks.
  - "Flag tests that sleep" (use synctest).
- **Lint config**: the depguard baseline is marked "# DO NOT ADD NEW ENTRIES". The deny list includes `golang.org/x/xerrors`, `github.com/hashicorp/go-multierror` ("use errors.Join instead"), `github.com/aws/aws-sdk-go/` ("use the v2 sdk instead"), `github.com/golang/mock` ("use go.uber.org/mock instead"), `github.com/tj/assert`, `text/template` and `html/template`.
- **`DataDog/pg-proxy`** (a PostgreSQL connection pooler in Go, Apache-2.0, created 2026-10-20; not in the repository tables; read 2026-12-07 at commit c68833aabd):
  - `.golangci.yml` is `default: none` with one linter, errorlint. Its header says: "Linters are enabled deliberately and narrowly rather than sweeping in the defaults, so new findings trace to a conscious decision. When adding a linter, fix its findings in the same change."
  - The header ties errorlint to "the bug class fixed in #86, #93, and #94", and asks for `//nolint:errorlint // <reason>` where a cause is hidden on purpose, "rather than reverting to %v".
  - CI pins golangci-lint v2.15.0 through `go run`. It also runs `gofmt -l`, `go mod tidy -diff`, `go vet -tags=integration,regress ./...`, unit tests on the minimum Go version from `go.mod` (`-count=1`), and `go test -race -count=1` on stable Go. Integration tests run with `-race` against each supported PostgreSQL major.
  - A `ci-gate` job depends on every other job, and a Go program (`.github/ci-gate`, with its own test) fails it when a job is missing from its `needs` list or did not succeed: "GitHub accepts skipped required checks. Always run, then explicitly reject any non-success result."
  - `test/regress` runs PostgreSQL's own regression suite through the proxy and compares it with a per-version baseline of expected failures; a baseline entry that starts passing fails the run.
  - Unit tests hold allocation budgets per query cycle (`TestProtocolCycleAllocationBudgets`); they run without `-race`.
  - AGENTS.md opens with "This repository is public": "Treat everything you write here as published. That includes code, comments, tests, fixtures, documentation, commit messages, branch names, pull request titles and descriptions, and review comments." It lists what never to include (internal service, host and repository names, URLs, ticket links, production values, captured SQL, customer data) and the neutral substitutes to use. CLAUDE.md contains only `@AGENTS.md`.
- **Architecture**:
  - Components are uber fx components (def/impl/fx packages).
  - CODEOWNERS is generated from `// team:` annotations.
  - E2E tests run against fakeintake.

## DigitalOcean

- **Cthulhu monorepo**, Matt Layher, 2017-10-10: https://www.digitalocean.com/blog/cthulhu-organizing-go-code-in-a-scalable-repo
  - Every change runs gofmt, vet and golint.
  - Custom `buildlint` "checks for a blessed set of build tags", which blocks `!race`.
  - Before golint was gated there were "nearly 1,500 errors"; all were fixed first.
- **Architecture**:
  - Monorepo `cthulhu` with `doge` as the internal standard library and `teams/<team>/<project>` for ownership.
  - `gta` tests only the affected packages; builds dropped from 20 minutes to 2-3.

## Tailscale

- **`cmd/vet`**, a unitchecker vettool gated in CI:
  - jsontags: "check for incompatible usages of JSON struct tags".
  - lowerell.
  - subtestnames.
  - `lowerell` and `subtestnames` have analysistest testdata; `jsontags` has no test.
  - On 2026-12-07 the tool lives in `cmd/tsvet` and also holds `deferrecover`, `importalias`, `jsonduration`, `misspell` and `timeequal`.
- **gVisor checklocks** covers annotated packages, growing package by package.
- **CI**: `-race` shards, staticcheck, depaware, govulncheck. Comment on test caching: "# -count=1: a cached pass is never retried, so flakes can't be reported."

## Sourcegraph (public snapshot, frozen 2024-09)

- **Bazel nogo** runs `dev/linters`: bodyclose, depguard, exhaustruct, forbidigo, gocritic, staticcheck, and the custom logging, tracinglibraries, dbconn and nolocalhost analyzers.
- **dbconn** uses analysis Facts to "Disallow dbconn package from appearing in certain dependency trees".
- **Disabling noise**: "If a lint is routinely ignored or is just adding to development noise, consider disabling it."

## CockroachDB

- **roachvet passes** (`pkg/testutils/lint/passes`):
  - deferunlockcheck ("checks that usages of mutex Unlock() are deferred")
  - deferloop
  - errwrap
  - errcmp
  - returnerrcheck
  - fmtsafe (constant format strings for PII-safe logs)
  - redactcheck, hash, nocopy, leaktestcall
  - forbiddenmethod (bans errgroup.Go in favor of ctxgroup, plus a naked `go` analyzer)
- **`lint_test.go`** (git-grep tests):
  - time.Now banned ("use 'timeutil' instead"); sync.Mutex banned in favor of syncutil.
  - "use map[...]struct{} instead" of map[...]bool, opt out with `nolint:maptobool`.
  - os.Exit only via exit.WithCode; strict yaml.
  - Every test package calls leaktest (TestMissingLeakTest).
  - The stdlib "errors" and pkg/errors are banned in favor of cockroachdb/errors.
- **Issues**:
  - Issue #80803 (2022-04-29): "Current linters don't catch potential capture-by-reference bugs; two examples were found by running `semgrep`".
  - Issue #146570 (2025-05-12): logged-and-swallowed errors; "the linter should have an opt-out directive".

## PingCAP / TiDB

- **Moving to nogo**, issue #35345 (2022-06): "The performance of the linter has sped up 10x."
- **`build/linter` analyzers**:
  - constructor: "Check developers don't create structs manually without using constructors".
  - assertionapi: "Restrict txn assertion API usage (UpdateAssertionFlags) to pkg/table/tables".
  - deferrecover: "Check Recover() is directly called by defer".
  - bootstrap, etcdconfig, toomanytests.

## Temporal

- **workflowcheck** (v0.6.0, 2026-10-08):
  - Flags non-deterministic calls in workflow code, including transitive ones: time.Now, map range, `go`, os.Stdout.
  - Runs as a vettool, with `//workflowcheck:ignore` suppressions.
  - Limits: "This will not catch all cases of non-determinism such as global var mutation."

## Mattermost

- **`mattermost-govet`**:
  - mutexLock: "check for cases where a mutex is left locked before returning".
  - apiAuditLogs: "check that audit records are properly created in the API layer".
  - rawSql: requires queries to use squirrel.
  - noSelectStar: "check for SQL queries using SELECT * which breaks forwards compatibility".
  - openApiSync, structuredLogging, wraperrors, errorVars, immut.

## Khan Academy

- **Typed context**, Adam Berkan, 2022-04-07: https://blog.khanacademy.org/statically-typed-context-in-go/
  - "We have a linter to ensure that every function declares the minimum interface necessary."
  - Repo: `Khan/typed-context/linter`.
- **Architecture**:
  - Go services behind GraphQL federation (Kevin Dangoor, 2019-12-20).
  - Side-by-side testing during the rewrite, comparing results "until all bugs were found and fixed in the new code" (Marta Kosarchyn, 2021-12-09).
  - DI through the typed context.

## Kubernetes SIGs

- **hack/golangci.yaml.in**:
  - The strict config gates only new code: PRs run `--new-from-rev` against the merge-base.
  - The lint config itself has tests.
- **forbidigo**: "Production code should not depend on the testing package."
- **logcheck**: "Unstructured klog logging calls are flagged as error".
- **kube-api-linter**: "aimed at being an assistant to API review, by catching the mechanical elements of API review". It ships as a golangci module plugin.

## Discord (Go to Rust)

- **Jesse Howarth, 2020-02-04**: https://discord.com/blog/why-discord-is-switching-from-go-to-rust
  - Latency spikes "were due to core Go features: its memory model and garbage collector".
  - "Go will force a garbage collection run every" 2 minutes, and "the garbage collector needed to scan the entire LRU cache".
  - Tuning did not help: "no matter how we configured the GC percent nothing changed".
  - The post describes tail latency in one cache-heavy service; it does not cover correctness checks or lint.

## SoundCloud

- **Peter Bourgon, 2012-07-24**: https://developers.soundcloud.com/blog/go-at-soundcloud
  - "Static typing and fast compilation enable us to do near-realtime static analysis and unit testing during development."
  - Polyrepo.

## Other companies: public OSS configs only (not internal policy)

- **Docker** (`moby/moby` forbidigo rules):
  - Atomic types are required.
  - lazyregexp is required instead of `regexp.MustCompile`.
  - The nlwrap EINTR wrappers are required for netlink.
- **Teleport**:
  - nolintlint uses require-explanation.
  - depguard keeps enterprise packages inside `e/` and testing packages inside `_test.go` files.
  - forbidigo "use oraclejoincommon.StringToRegion to avoid OCI SDK data races".
  - Flaky Tests Detector reruns new or changed tests 100 times.
- **Vitess**: depguard layers, e.g. sqlparser may not import servenv, because "this component should be usable as a library without server infrastructure dependencies".
- **Buf**: forbidigo bans errgroup (in favor of thread.Parallelize) and raw `exec.Command`; "os.Rename does not work across filesystem boundaries".
- **Elastic beats**: forbidigo "accept a *logp.Logger as a parameter instead of using the global logp.L()".
- **Reddit**: baseplate.go (Thrift and gRPC service framework) with staticcheck `checks = ["all"]`.
- **Red Hat**: openshift/api runs kube-api-linter.
- **Fly.io, Canonical, Slack, Microsoft**: light configs only.
- **Dropbox, Lyft, Netflix, Heroku, Shopify, Pinterest, Segment, Meta, InfluxData**: nothing public on Go lint was found; coverage is partial. InfluxDB is now mostly Rust.
