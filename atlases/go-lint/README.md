# Go lint atlas

How open-source Go projects and companies lint and check Go code: the linters they run and the ones they turn off, the analyzers they write themselves, what their CI enforces, how they work with coding agents, and what the Go toolchain and the common packages provide.

## Snapshot

- Date: 2026-11-03, for repository default branches, release tags and star counts. The sources in [data-stores.md](data-stores.md) were read on 2026-11-10. Entries marked "read 2026-12-07" were added or re-read on that date. Toolchain updates, paired CLI releases, and [skills-and-harnesses.md](skills-and-harnesses.md) were checked on 2026-12-10.
- Reference versions: golangci-lint v2.15.0 and Go 1.27.3 for the 2026-11-03 repository snapshot; re-checked on golangci-lint v2.16.0 (same 115 linters; `gosec` gained `G125`) and Go 1.27.5 on 2026-12-10. golangci-lint's `standard` set is errcheck, govet, ineffassign, staticcheck and unused.

## Numbers

| Count | What was counted |
| ---: | --- |
| 432 | Repositories listed: 221 applications and infrastructure projects, 200 libraries, 11 lint tools. 431 were readable; LerianStudio/midaz returned 404. |
| 281 | Repositories with a golangci-lint configuration: 255 in the v2 format, 26 in v1. |
| 115 | Linters in golangci-lint v2.15.0. |
| 205 | Unique custom `go/analysis` analyzers, found in 36 repositories. 31 sit in lint-tool repositories and 174 in application and library repositories; at least 18 of the 174 wrap or load an existing linter. |
| 244 | Repositories that run `-race` in CI or in a Makefile. A lower bound: detection is a text match. |
| 75 | Repositories that run govulncheck in CI. |
| 134 | Repositories with an `AGENTS.md`; 87 have a `CLAUDE.md`. |
| 73 | Company sections in five regions. A section can cover several companies. |

## Files

| File | Contents |
| --- | --- |
| [linters.md](linters.md) | Every golangci-lint linter: what it checks, how many configurations run it, how many turn it off, and the reasons they state. |
| [repos.md](repos.md) | The 432 repositories, with the strictest configurations first. |
| [analyzers.md](analyzers.md) | The 205 custom analyzers, grouped by the kind of bug they target. |
| [oss-findings.md](oss-findings.md) | Findings across the repositories: Go team analyzers, CI practices, repositories without a golangci-lint configuration. |
| [lint-patterns.md](lint-patterns.md) | The forbidigo, depguard, ruleguard and semgrep rules found in the configurations, and other enforcement scripts. |
| [agents.md](agents.md) | Agent instruction files, AI contribution policies and how repositories point agents at their checks. |
| [skills-and-harnesses.md](skills-and-harnesses.md) | Public Go and cross-language skill catalogs (2026-12-10), rule-to-enforcement extraction matrix, and 2026 harness-engineering findings. |
| [companies/](companies/README.md) | What companies publish about their Go quality practice, by region. |
| [practitioners.md](practitioners.md) | Posts, talks and discussion threads by practitioners. |
| [recurring-checks.md](recurring-checks.md) | Checks and practices that recur across companies and projects, and who runs each one. |
| [toolchain.md](toolchain.md) | `go vet`, `go fix`, gopls, the testing toolchain, `golang.org/x`, standard-library additions, CLI tools and the package ecosystem. |
| [validation.md](validation.md) | Input validation in Go: libraries and approaches, and what go-playground/validator does with malformed tags. |
| [data-stores.md](data-stores.md) | Clients for Kafka, NATS, Valkey, Redis, DynamoDB and webhooks: documented pitfalls and the public checks for them. |

## Method

- Repositories were read through the GitHub and GitLab APIs and as raw files at each default branch.
- Configurations were parsed as YAML. `default: all` and `enable-all` were resolved against the v2.15.0 linter list minus the disabled linters, which overstates a repository pinned to an older golangci-lint.
- CI signals come from `.github/workflows/*.yml`, Makefiles, `*.mk` files and Taskfiles.
- Company findings come from the companies' own posts, talks, documentation and public repositories. Quotes are verbatim.
- A sample of the claims was compared with primary sources on 2026-11-03 and again on 2026-12-07: the GitHub and GitLab APIs, the Go 1.27 toolchain and golangci-lint v2.15.0. Facts outside the sample are as recorded on the snapshot date.

## Coverage limits

- CI that runs on Gerrit or LUCI (the `golang/*` repositories), in Bazel only, or inside a company is invisible to the survey.
- No company publishes its internal golangci-lint configuration. Configuration evidence comes from open-source repositories and can differ from internal policy.
- Practitioner discussion comes from Hacker News. Reddit, Lobsters and X are not covered.
- Talks are covered only where a written page exists.
- Each file states its own limits where it has more.
