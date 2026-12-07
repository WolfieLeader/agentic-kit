# Practitioner sources

Posts, talks and discussion threads by practitioners outside the company sections. Snapshot basis and method: [README.md](README.md).

The discussion threads cited here are from Hacker News only. Reddit r/golang, Lobsters and X are not covered.

## Custom analyzers written by practitioners

- **Léon H., "I shipped a transaction bug, so I built a linter"**, 2026-01-27, https://leonh.fr/posts/go-transaction-linter/ (HN 47715389, 2026-04-10). Repo: `leonhfr/transactioncheck` (4 stars, pushed 2026-01-28).
  - Bug class: inside `repo.Transaction(ctx, func(tx models.Repo) error {...})` the code calls `s.repo.X` instead of `tx.X`, so the write runs outside the transaction. "Failures are unpredictable and usually only happen under load." "AI review tools only caught it when it was obvious, so they were not reliable enough."
  - Analyzer: `transactioncheck`, go/analysis + `inspect.Analyzer`; compares `types.Object` identity of the callback's tx parameter (immune to shadowing); recurses into helper functions that receive the outer repo.
  - Tests: `analysistest` with `// want` fixtures for both flagged and clean cases.
  - Rollout: standalone `singlechecker` binary run by `mise` after `golangci-lint` (they skipped the golangci module-plugin route because it needs a custom binary in every editor). "Finally, I added the linter to CI. New violations now break the build, preventing these bugs from reaching production." First run "found multiple violations across the codebase."
  - HN reply (dgunay): "I wrote exactly this linter a while back after making the same mistake." Another (mnahkies) adds the second failure mode: connection-pool exhaustion when a request holding a tx asks the pool for another connection.
- **AuthZed (SpiceDB)**: HN user jzelinskie, writing as a SpiceDB maintainer (49060636, 2026-07-26): "For SpiceDB[0], we've found a lot of success using this framework to define our own analyzers; it's probably 10x easier now with LLMs. No need for tribal knowledge or more time wasted on code review if you can just turn it into a linter and move on." The repo directory `authzed/spicedb/tools/analyzers` holds `closeafterusagecheck` ("reports any variables of the specified types that are not Close()-ed immediately after usage"), `iferrafterrowclosecheck` ("reports any rows.Close() calls not immediately followed by error checks"), `lendowncastcheck` ("reports downcasting of len() calls"), `mustcallcheck` ("reports Must* method calls in error-returning functions"), `mutexcheck` ("reports mutexes that aren't marked as used by a comment GUARDED_BY"), `nilvaluecheck`, `paniccheck`, `exprstatementcheck`, `protomarshalcheck`, `singleflightcheck` (bans `x/sync/singleflight.Group.Do` in functions that take a context), `telemetryconvcheck`, `zerologmarshalcheck`.
- **GitHub, `github/gh-aw`** (GitHub Agentic Workflows, 5.5k stars, pushed 2026-11-03): about 90 in-repo go/analysis linters under `pkg/linters` run through a `multichecker` binary (`make golint-custom`), e.g. `contextcancelnotdeferred`, `ctxbackground`, `goroutinemissingrecover`, `goroutineresourceleak`, `httprespbodyclose`, `osexitinlibrary`, `panic-in-library-code`, `timeafterleak`, `typeassertionokdiscarded`, `uncheckedtypeassertion`, `unchecked-slice-index`, `wgdonenotdeferred`, `manualmutexunlock`. The agent skill `.github/skills/pr-to-go-linter/SKILL.md` turns a fixed PR into a new analyzer: "Convert one concrete PR pattern into a new `go/analysis` linter under `pkg/linters/<name>/` with tests and runner registration." Quality bar in the skill: "High signal, low false positives on this repository." and "Rule scope matches code in the PR (do not generalize beyond evidence)."

## Race detection and leaks

- HN on "Go's race detector has a mutex blind spot" (44724072, 2025-07-29; the article itself now returns 404):
  - TheDong: "Only turn it on in testing. It's too slow to run in prod" and "Have a nightly job that runs unit and integ tests, built with -race, and without caching".
  - franticgecko3: "We run all tests on developer machines and CI with -race. Always. It's probabilistic, so every developer 'make test' and every 'git push' is coverage."
  - onionisafruit: "I configure ci to run tests with -race ... it only adds ~10 seconds typically."
- HN on Uber's "Data Race Patterns in Go" (31698503, 2022-06-10, 186 comments): bumper_crop notes the WaitGroup pattern "the race detector doesn't catch"; travisd notes some patterns are static (`go vet` copylocks) and a `wg.Add` check "seems relatively straightforward" to add.
- **Brandur Leach, "Habitually testing for goroutine leaks"**, 2022-12-18, https://brandur.org/fragments/goroutine-leaks: wraps goleak in `VerifyNoGoroutineLeak`/`VerifyNoGoroutineLeakMain` with a shared ignore list (pgxpool health check, opencensus worker). Warning: "it'll be far easier and more tempting to add new leaks to the ignored list rather than dig in and fix a root problem."

## Nil safety

- HN on NilAway (38300425, 2023-11-17, 242 comments): earthboundkid: "I tried it but got too many false positives to be useful." tptacek: "I tried it and got a lot of false positives, but there wasn't so much output that I couldn't quickly pick out the interesting cases." NilAway co-author lazaroclapp asks for issue reports and says some false positives "are fundamental". Later comments report production use: MichaelNolan (HN 45933477, 2025-11-14): "At work we use Uber's NillAway, so that helps bit."
- **Konrad Reiche, "Excessive nil pointer checks in Go"**, 2026-06-16, https://konradreiche.com/blog/excessive-nil-pointer-checks-in-go/ (HN 48583407): "I have noticed this pattern more in generated code, but this symptom is not new and is not limited to AI." His rule: nil-check at trust boundaries; fail at construction; "A nil check is suspicious when it silently handles a state the program claims should be impossible."

## Lint policy and config

- **maratori/golangci-lint-config ("Golden config")** (180 stars, pushed 2026-10-21): strict, versioned in step with golangci-lint releases.
- **samber/cc-skills-golang** (3.8k stars, pushed 2026-11-01), skill `golang-lint`: "//nolint directives MUST specify the linter name", "MUST include a justification comment", enforced by `nolintlint`; "NEVER suppress security linters (gosec, bodyclose, sqlclosecheck) without a very strong reason"; legacy adoption via `issues.new-from-rev`. Ships a 48-linter config.
- HN jerf (49263950, 2026-08-11) on errcheck: "I have a personal rule to always have a comment explaining why it's OK to do that that predates AI coding rules." (ignoring an error with `_`).
- HN jerf (46856126, 2026-02-02) on ratchets: golangci-lint has "several variants" of check-only-changed-code. qntm, "Ratchets in software development" (2021-11-21, https://qntm.org/ratchet), describes counting known bad instances, failing CI if the count rises, and lowering the count as instances are fixed.
- HN xavdid (49263214, 2026-08-11): golangci-lint "Takes nearly 5 minutes on our codebase after any change (which means I just don't run it locally or in-editor)."

## Go with coding agents

- **Armin Ronacher, "Agentic Coding Recommendations"**, 2025-06-12, https://lucumr.pocoo.org/2025/6/12/agentic-coding/ (HN 44255608, 203 comments): "if you can choose your language, I strongly recommend Go for new backend projects." Reasons given: explicit context, test caching, structural interfaces, low ecosystem churn.
- **Google Developers Blog, Cameron Balahan and Richard Seroter, "Why Go is an ideal language for AI-assisted software engineering"**, 2026-08-11 (HN 49261133, 541 comments): "When an AI agent is asked to refactor code iteratively without external validation, its performance can quickly degrade". Positions compiler, vet, fuzzing, govulncheck and `go fix` modernizers as the agent's deterministic guardrails.
- **Steve Francia (spf13), "Go: the agentic language"**, 2026-07-06, https://spf13.com/p/go-the-agentic-language/: fast compile-test loop and no type-checker opt-out as the agent gate. His `spf13/go-skills` repo (693 stars) ships agent skills.
- **JetBrains, Arseniy Terekhov, "Write Modern Go Code With Junie and Claude Code"**, 2026-02-20: "we've found that all AI agents – Junie and Claude Code included – tend to generate obsolete Go code." JetBrains' response is the `JetBrains/go-modern-guidelines` plugin (3.9k stars) keyed to the `go.mod` Go version. HN (indemnity, 47103722): add golangci-lint with the modernize linter "and tell Claude in CLAUDE.md to run it on every code change".
- HN theshrike79 (44667464, 2025-07-24): "When you have a standard build process that runs go vet, go test, golanci-lint, goimports and compiles the code you can order the LLM to do that as the last step every time."
- HN kstenerud (49261761, 2026-08-11): uses `forbidigo` "to keep ambient config out of my app, and restrict file access to a small set of paths", plus coverage with `nocover` markers.
- **Factory, Alvin Sng, "Using Linters to Direct Agents"**, 2025-09-05 (not Go-specific): "Achieving "lint green" becomes the definition of "Done"."

## Money practice (not Go-specific)

- **Brandur Leach, "Implementing Stripe-like Idempotency Keys in Postgres"**, 2017-10-27, https://brandur.org/idempotency-keys: the post identifies "foreign state mutations" and splits work into atomic phases with recovery points; "even foreign calls within your own infrastructure count".
- **dochia.dev, "Idempotency Is Easy Until the Second Request Is Different"**, 2026-05-07 (HN 48047930, 218 comments): the post stores a `request_hash` with the key, states that "same scoped key plus different canonical command should be a hard error", and models `IN_PROGRESS` explicitly.
- **Alvaro Duran, "Engineers do not get to make startup mistakes when they build ledgers"**, 2024-09-11 (HN 42269227, 551 comments): double-entry, immutable entries. HN commenters argue against floats for money (artyom: "floats and doubles are absolutely *not good* to deal with money").

## Service structure and layering (practitioner templates)

- **Ardan Labs, `ardanlabs/service`** (Bill Kennedy's starter kit, 4.1k stars, pushed 2026-10-24): layers `app` / `business` / `foundation`. It ships agent skills in `.agents/skills`, including `layered-architecture-types` ("Enforces primitive-at-edges / strong-types-in-Business layering and the `toBus`/`fromBusResponse`/`toDB` converter pattern") and `review-pr` ("read-only PR review lenses (correctness, error visibility, comment truthfulness, test coverage, type/contract boundaries, simplification)").
- **Three Dots Labs (Miłosz Smółka), "Introducing Clean Architecture by refactoring a Go project"**, 2020-09-01, https://threedots.tech/post/introducing-clean-architecture/: domain, application, ports, adapters; ports "can't directly access **Adapters**"; "Luckily, you can check the rules with static analysis. Use Robert's go-cleanarch linter locally or include it in your CI pipeline." Example repo `ThreeDotsLabs/wild-workouts-go-ddd-example` (6.5k stars).
- Import-boundary linters: `roblaszczak/go-cleanarch` (984 stars, last push 2021-11-08), `fe3dback/go-arch-lint` (622 stars, YAML layer rules, pushed 2026-10-29), `OpenPeeDeeP/depguard` (in golangci-lint; allow/deny import lists per file glob).
