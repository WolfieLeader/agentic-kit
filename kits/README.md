# Kits

A kit turns an [atlas](../atlases/README.md) of researched facts into explicit, fixture-proved engineering decisions: every rule of every linter on or off with a one-sentence reason, one pick per job, and copyable configs, guards, and templates.

TypeScript, HTML, and CSS live in the modular npm package [`packages/coding-kit`](../packages/coding-kit/README.md) (`coding-kit`). Go, SQL, and infrastructure kits live here:

| Kit | Owns |
| --- | --- |
| [Go](go/README.md) | `golangci-lint` profiles (`service`, `library`, `cli`), [`kit-vet`](go/analyzers/README.md) (20 standalone `go/analysis` passes), completeness/fixture tests, parallel `Makefile`, route & architecture templates |
| [SQL](sql/README.md) | PostgreSQL 18/19 `squawk` decisions, completeness/fixture tests, standalone migration-check script, and database invariant SQL templates (`utc.sql`, `roles.sql`, `query-plans.sql`) |
| [GitHub Actions](github-actions/README.md) | Every `zizmor` audit and `actionlint` check decided, fixtures, copyable `zizmor.yml`, and cross-workflow pin-parity script |
| [Docker](docker/README.md) | `hadolint`, ShellCheck, BuildKit, and Compose decisions, fixtures, and distroless Go & Node Dockerfile templates |
| [Kubernetes](kubernetes/README.md) | `kubeconform`, `kube-linter`, and Pod Security Admission decisions, fixtures, and Helm drain-budget test template |
| [Terraform](terraform/README.md) | OpenTofu/Terraform and TFLint (4 rulesets) decisions, own checks, and fixtures |

## How a kit decides

- **Newest stable release.** Target the newest stable release of each language and tool.
- **Every rule decided.** Nothing is left to an upstream default; completeness tests fail whenever a tool adds or removes a rule until it is decided with a reason.
- **High signal, actionable fixes.** A rule stays on only when its finding is nearly always right and its remediation message produces correct code when applied literally.
- **One owner per finding.** When two checks overlap completely, one stays on.
- **One pick per job.** Alternatives are banned with messages naming the pick; projects record narrow exceptions with written reasons.
- **Native tooling.** Every kit exports standard configs, scripts, or standalone analyzers (`kit-vet`, `coding-kit`) that plug into a repository's own fast verification loop rather than locking projects into a monolithic wrapper CLI.
