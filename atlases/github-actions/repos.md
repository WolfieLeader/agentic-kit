# Repositories

How 168 public repositories write and govern their GitHub Actions workflows, read on 2026-12-13. Each row links the default-branch commit it was read at.

## Selection

The 168 repositories were selected by hand, not sampled. The aim was well-known projects and projects known for supply-chain security work, so the set leans toward repositories that pay attention to CI security. It is not a random sample of GitHub. Groups:

| Group | Repositories | Members |
| --- | ---: | --- |
| supply chain | 41 | security tools and foundations: Sigstore, OpenSSF, SLSA, in-toto, the Actions linters and pinners, scanners, update bots, and the actions involved in 2025 incidents (`tj-actions/changed-files`, `reviewdog/reviewdog`) |
| actions org | 10 | nine `actions/*` repositories plus `cli/cli` |
| toolchain | 25 | language toolchains, registries and package managers (CPython, PyPI, Rust, Node.js, npm, Ruby, PHP, Homebrew, TypeScript) |
| infra | 36 | infrastructure and cloud native (Kubernetes, CNCF projects, HashiCorp, Grafana, curl, OpenSSL, systemd, Nixpkgs) |
| framework/lib | 30 | web and app frameworks and libraries (React, Vite, Django, NumPy, PyTorch, Ultralytics, Home Assistant) |
| product/company | 26 | products and company repositories (Sentry, PostHog, Supabase, Bitwarden, Stripe, AWS, Azure, Elastic, Apache) |

Stars range from 188 to 252,568, with a median of 23,693. Two repositories are archived (`slsa-framework/slsa-github-generator`, `slsa-framework/slsa-verifier`). Three have no `.github/workflows` directory on the default branch (`kubernetes/kubernetes`, `istio/istio`, `wolfi-dev/os`). Two were requested under old names and resolved through GitHub's redirect: `facebook/react` is now `react/react`, and `rubygems/rubygems` is now `ruby/rubygems`.

## Method

- **Files.** One GraphQL query per repository read the default branch `HEAD`: every blob in `.github/workflows`, and `.github/dependabot.yml|yaml`, eight Renovate config locations, `zizmor.yml|yaml` at the root or in `.github`, `.github/actionlint.yaml|yml`, `.pre-commit-config.yaml|yml`, the README and `CODEOWNERS`. A `renovate` key inside `package.json` was not read.
- **Branch protection.** `GET /repos/{owner}/{repo}/branches/{branch}` gave `protected` and classic protection; `GET /repos/{owner}/{repo}/rules/branches/{branch}` gave the ruleset rules that apply to the default branch.
- **Scorecard.** `GET https://api.scorecard.dev/projects/github.com/{owner}/{repo}` gave the published score, its date and the check scores.
- **Parsing.** Workflow YAML was converted with `yq -o=json`. All 3,204 workflow files parsed.
- **Throttling.** Queries ran one at a time with a pause between them.

Definitions, applied to every count below:

| Term | Definition |
| --- | --- |
| remote `uses` | A step-level or job-level `uses:` value with an `@ref`, excluding `./` and `$/` (same repository) and `docker://`. |
| SHA-pinned | The ref is 40 lowercase hex characters. |
| locked | Not SHA-pinned, step-level, and listed under that workflow in `.github/workflows/actions.lock`. |
| third-party | Owner other than `actions` and `github`. |
| top-level permissions | The workflow has a `permissions` key at the top. "Covered" means top-level, or every job has its own `permissions`. |
| read-only map | A `permissions` map whose values are all `read` or `none`. `has-write` means at least one other value. |
| `persist-credentials: false` | Counted on `actions/checkout@…` steps only. |
| `timeout-minutes` | Counted on jobs that run steps; jobs that call a reusable workflow are excluded. |
| concurrency | A `concurrency` key on the workflow or on any of its jobs. |
| zizmor or actionlint "CI" | The name appears in workflow text after `#` comments are removed. "pre-commit" means it appears in the pre-commit config. |
| inline ignores | Matches of `# zizmor: ignore[...]` in workflow files. |
| Dependabot cooldown | A `cooldown:` key anywhere in the Dependabot config; days are the `default-days` values. |
| Renovate digest-pin preset | The config text contains `pinGitHubActionDigests` or `best-practices`. Presets from other repositories (`github>…`) were not resolved. |
| CODEOWNERS | `path`: a line whose pattern starts with `.github` or `/.github`. `wildcard`: no such line, but a `*`, `/*`, `**` or `/**` line. `other`: neither. |

All of these are text and YAML-structure matches on the default branch. They do not show organization-level settings, required workflows, rulesets defined at the organization level that do not target the default branch, or tools run outside GitHub Actions. Counts of tool use are lower bounds.

## Aggregates

| Measure | Value |
| --- | --- |
| Repositories / with workflows | 168 / 165 |
| Workflow files | 3,204 |
| Remote `uses` | 18,623 |
| SHA-pinned | 15,001 (80.6%) |
| SHA-pinned or locked | 16,053 (86.2%) |
| Third-party SHA-pinned | 4,558 / 5,834 (78.1%) |
| First-party (`actions/*`, `github/*`) SHA-pinned | 10,443 / 12,789 (81.7%) |
| Per-repository median SHA-pinned rate | 1.0 (165 repositories) |
| Repositories at 100% SHA-pinned / 100% pinned or locked | 88 / 89 |
| Repositories at 90% or more SHA-pinned | 122 |
| Repositories with no SHA-pinned `uses` / and none locked | 20 / 14 |
| Workflows with top-level `permissions` | 2,551 / 3,204 (79.6%) |
| Workflows covered (top-level or every job) | 2,911 / 3,204 (90.9%) |
| Top-level values: read-only map / `{}` / has-write / `read-all` | 1,320 / 701 / 401 / 129 |
| Repositories: every workflow top-level / every workflow covered / none | 76 / 122 / 4 |
| `actions/checkout` steps with `persist-credentials: false` | 3,677 / 5,648 (65.1%) |
| Repositories: every checkout / no checkout with it | 51 / 38 |
| Jobs with `timeout-minutes` | 2,523 / 6,860 (36.8%) |
| Repositories: every job / no job | 6 / 75 |
| Workflows with `concurrency` | 1,241 / 3,204 (38.7%) |
| Repositories with no `concurrency` | 38 |
| `pull_request_target` in `on:` | 186 workflows in 68 repositories |
| `workflow_run` in `on:` | 105 workflows in 44 repositories |
| zizmor: CI / pre-commit / either | 47 / 9 / 52 repositories |
| zizmor config files | 26 repositories |
| zizmor inline ignores | 242 in 41 repositories |
| actionlint: CI / pre-commit / either | 18 / 4 / 22 repositories |
| actionlint config files | 12 repositories |
| Both zizmor and actionlint | 9 repositories |
| poutine / octoscan named in workflows | 2 / 1 repositories |
| `ossf/scorecard-action` | 38 repositories |
| `step-security/harden-runner` | 15 repositories |
| CodeQL with the `actions` language | 10 repositories |
| `actions/attest` or `actions/attest-build-provenance` | 26 repositories |
| `.github/workflows/actions.lock` | 13 repositories |
| `actions-lock` named in workflows | 6 repositories |
| Dependabot config / with `github-actions` ecosystem / with `cooldown` | 106 / 100 / 53 |
| Renovate config / digest-pin preset / `minimumReleaseAge` | 45 / 16 / 22 |
| Both Dependabot and Renovate / neither | 8 / 25 |
| CODEOWNERS: absent / wildcard / path / other | 78 / 41 / 32 / 17 |
| Default branch protected / classic protection / ruleset rules | 166 / 112 / 115 |
| Scorecard API result | 142 repositories, median 7.1, min 3.5, max 9.4 |
| Scorecard README badge / OpenSSF Best Practices badge | 29 / 26 |

### By group

| Group | SHA-pinned `uses` | Workflows with top-level `permissions` | Checkouts with `persist-credentials: false` | Jobs with `timeout-minutes` |
| --- | --- | --- | --- | --- |
| supply chain | 1,631 / 1,980 (82.4%) | 304 / 450 (67.6%) | 315 / 659 (47.8%) | 107 / 807 (13.3%) |
| actions org | 355 / 527 (67.4%) | 29 / 94 (30.9%) | 16 / 188 (8.5%) | 11 / 211 (5.2%) |
| toolchain | 2,262 / 2,597 (87.1%) | 357 / 435 (82.1%) | 585 / 785 (74.5%) | 347 / 995 (34.9%) |
| infra | 5,262 / 5,747 (91.6%) | 723 / 863 (83.8%) | 1,501 / 1,910 (78.6%) | 898 / 2,180 (41.2%) |
| framework/lib | 2,693 / 3,939 (68.4%) | 602 / 718 (83.8%) | 675 / 1,023 (66.0%) | 348 / 1,337 (26.0%) |
| product/company | 2,798 / 3,833 (73.0%) | 536 / 644 (83.2%) | 585 / 1,083 (54.0%) | 812 / 1,330 (61.1%) |

## Workflow lockfiles

13 repositories have `.github/workflows/actions.lock`, all at format `v0.0.3`. **First commit** is the date of the oldest commit touching the file (`GET /repos/{owner}/{repo}/commits?path=.github/workflows/actions.lock`). **Onboarded** is the number of workflow keys in the lockfile against workflow files present. "SHA" and "locked" follow the definitions above; a `uses` can be SHA-pinned and also listed in the lockfile, and is then counted as SHA-pinned.

| Repository | First commit | Format | Onboarded | SHA | Locked | Remote `uses` | `actions-lock` in a workflow | zizmor |
| --- | --- | --- | --- | ---: | ---: | ---: | --- | --- |
| [boostsecurityio/poutine](https://github.com/boostsecurityio/poutine/blob/3657876f8cfb9dc41e795b39a8ca5cab349d932f/.github/workflows/actions.lock) | 2026-10-14 | v0.0.3 | 8/8 | 0 | 27 | 32 | no | no |
| [fastapi/fastapi](https://github.com/fastapi/fastapi/blob/a11076c7e22a1d756f3641e7e4a8d8b4b886b229/.github/workflows/actions.lock) | 2026-11-13 | v0.0.3 | 18/18 | 0 | 84 | 86 | no | yes |
| [github/gh-actions-lock](https://github.com/github/gh-actions-lock/blob/0f2448c295a1595a53f7a1c341e28099bbddf69f/.github/workflows/actions.lock) | 2026-07-08 | v0.0.3 | 4/4 | 0 | 11 | 11 | yes | no |
| [home-assistant/core](https://github.com/home-assistant/core/blob/c136f8685063d2d55f4e40191b400f1e431e5ed4/.github/workflows/actions.lock) | 2026-11-19 | v0.0.3 | 19/19 | 207 | 125 | 345 | yes | yes |
| [PostHog/posthog](https://github.com/PostHog/posthog/blob/91bf421c3992a75773e7b2a5194978f76b57fa22/.github/workflows/actions.lock) | 2026-10-30 | v0.0.3 | 64/162 | 872 | 337 | 1239 | yes | no |
| [pydantic/pydantic](https://github.com/pydantic/pydantic/blob/2047a53f85db5cbbec846dbfa45e66b675a512e3/.github/workflows/actions.lock) | 2026-12-03 | v0.0.3 | 10/10 | 3 | 180 | 191 | no | yes |
| [python/cpython](https://github.com/python/cpython/blob/791c3d9ced59c3135a11aa716fec73eb856593ed/.github/workflows/actions.lock) | 2026-11-12 | v0.0.3 | 25/24 | 2 | 68 | 72 | yes | yes |
| [renovatebot/renovate](https://github.com/renovatebot/renovate/blob/b8127885a6f93088a6a848f3e41f89fc3d9d6e5b/.github/workflows/actions.lock) | 2026-10-27 | v0.0.3 | 21/21 | 91 | 0 | 91 | no | yes |
| [reviewdog/reviewdog](https://github.com/reviewdog/reviewdog/blob/00936da5b8c54cafb6225156b6129520eed353f5/.github/workflows/actions.lock) | 2026-10-30 | v0.0.3 | 9/9 | 0 | 60 | 64 | yes | no |
| [scikit-learn/scikit-learn](https://github.com/scikit-learn/scikit-learn/blob/d42ef1273969e650154eeb0239fe51b740c35e87/.github/workflows/actions.lock) | 2026-11-19 | v0.0.3 | 25/25 | 0 | 74 | 79 | yes | no |
| [sigstore/gitsign](https://github.com/sigstore/gitsign/blob/d30817ebdb8298fefb8278990920e635859a6b25/.github/workflows/actions.lock) | 2026-10-16 | v0.0.3 | 5/5 | 0 | 30 | 33 | no | no |
| [suzuki-shunsuke/pinact](https://github.com/suzuki-shunsuke/pinact/blob/b99bb44bad60d25f3b54387ace856dfc66a3c367/.github/workflows/actions.lock) | 2026-11-10 | v0.0.3 | 7/7 | 7 | 4 | 12 | no | no |
| [zizmorcore/zizmor](https://github.com/zizmorcore/zizmor/blob/fb30559526a890347e6505fa30fe01ed155c6c77/.github/workflows/actions.lock) | 2026-11-03 | v0.0.3 | 11/11 | 1 | 52 | 66 | no | yes |

`python/cpython` lists 25 workflow paths for 24 workflow files. GitHub code search reported 5,872 files matching `filename:actions.lock path:.github/workflows` on 2026-12-13, 46 days after general availability.

## zizmor configuration

26 repositories have a zizmor config (`wolfi-dev/os/zizmor.yaml` is a package definition, not a config, and is excluded). **Run** says where an invocation was found. The reasons are the config's own comments, quoted verbatim.

| Repository | Run | Disabled audits | Ignores and policies | Reason given in the file |
| --- | --- | --- | --- | --- |
| [anchore/syft](https://github.com/anchore/syft/blob/b13b41161c4f611fcc83650dd5e7bfd42d7311ec/.github/zizmor.yml) | CI | | `dangerous-triggers` ignore 1 file | "Safe use of pull_request_target - only runs trusted scripts from base repo, never checks out PR code, needs secrets for labeling PRs from forks" |
| [apache/airflow](https://github.com/apache/airflow/blob/b94e1109e9d0e0e6ded2b90063bdf68cef3718d2/.github/zizmor.yml) | pre-commit | `secrets-outside-env`, `self-repository` | | `self-repository`: "`$/` makes the runner fetch apache/airflow as an action repository, and that download cannot materialise the symlinks this repository commits" and "ASF infrastructure's allowlist check does not recognise the syntax". No comment on `secrets-outside-env`. |
| [aquasecurity/trivy](https://github.com/aquasecurity/trivy/blob/775a5e4b4ce7cf30904ef7fda1ad0701be15d868/zizmor.yml) | CI | `excessive-permissions`, `secrets-outside-env`, `self-repository` | | "TODO: Add explicit `permissions:` blocks to all jobs and re-enable this rule."; "GitHub environments are not currently used, so secrets are accessed outside of them."; "TODO: Switch to the `$/` syntax and re-enable this rule once the runner can load self-repository actions from a repository with dangling symlinks." |
| [aquasecurity/trivy-action](https://github.com/aquasecurity/trivy-action/blob/475ab18123c21804f6ef7a5d0f5c80d7f136cc78/zizmor.yaml) | CI | `secrets-outside-env` | | "GitHub environments are not currently used, so secrets are accessed outside of them." |
| [argoproj/argo-cd](https://github.com/argoproj/argo-cd/blob/7f23cbb6d77d34ee1a1bc9f9e93840d1cff3eead/.github/zizmor.yml) | CI | `concurrency-limits`, `dependabot-cooldown`, `secrets-outside-env` | `cache-poisoning` ignore 1, `dangerous-triggers` ignore 2, `slsa-framework/*: ref-pin` | "Dependabot cooldown is not yet configured for this repository."; "TODO: transition to environment-scoped secrets and re-enable this check."; "slsa-framework/slsa-github-generator must be referenced by tag, not by commit SHA." |
| [astral-sh/ruff](https://github.com/astral-sh/ruff/blob/91fe6ce3f2c4b0e3a819c0831651e5b279ce93a9/.github/zizmor.yml) | pre-commit | | `secrets-outside-env` ignore 6; `forbidden-uses` deny `taiki-e/install-action`, `EmbarkStudios/cargo-deny-action` | "TODO(charlie): Move these workflows to use dedicated GitHub environments."; "Forbidden because we prefer our own astral-dev-toolchain builds." |
| [astral-sh/uv](https://github.com/astral-sh/uv/blob/dac2f1c7c456c403ef8e3a69cfde3fecba714241/.github/zizmor.yml) | CI | `secrets-inherit` | `forbidden-uses` deny as in ruff | "We use `secrets: inherit` pervasively in uv's CI to orchestrate reusable workflows in various contexts/with various inputs. Removing it would be extremely troublesome/high-risk at the moment." |
| [chainguard-dev/apko](https://github.com/chainguard-dev/apko/blob/33c390cf04987c19356704d4ad77f07389f6d43b/.github/zizmor.yml) | not found | `anonymous-definition`, `undocumented-permissions`, `concurrency-limits` | `dependabot-cooldown` days 3 | "adjust the default cooldown for non-security dependabot updates to 3 days, down from 7."; "Pedantic-only; no security impact — cosmetic/style findings"; "Pedantic-only; low security value but noisy" |
| [chainguard-dev/melange](https://github.com/chainguard-dev/melange/blob/8e3ae80e4291c5d34f910e2cadf329ae412aa98b/.github/zizmor.yml) | not found | `anonymous-definition`, `undocumented-permissions`, `concurrency-limits` | | none |
| [django/django](https://github.com/django/django/blob/56b3b1bf02099ec86c6a4ef7ed17dd674689cedd/zizmor.yml) | CI, pre-commit | | `dangerous-triggers` ignore 3; `actions/*`, `psf/*: ref-pin` | "Before ignoring a file, assume all inputs are malicious, assign explicit minimal permissions, and do not use actions/checkout." |
| [getsentry/sentry](https://github.com/getsentry/sentry/blob/3c207db633af9ae14ad137251f8b79f9b8d902ec/.github/zizmor.yml) | CI, pre-commit | | `dangerous-triggers` ignore 5, `cache-poisoning` ignore 2, `dependabot-cooldown` ignore 1 | "Each ignore below is a finding we accept on purpose; say why when you add one."; "We want version bumps as soon as they're published instead of waiting for a cooldown." |
| [google/osv-scanner](https://github.com/google/osv-scanner/blob/430e768dd0f01b7e6be839b95a4299d7ecd07ebd/.github/zizmor.yml) | CI | | `cache-poisoning` ignore 1 | none |
| [grafana/grafana](https://github.com/grafana/grafana/blob/bf03b55810bff19ddecbf38e6c0d7f663395cc60/.github/zizmor.yml) | not found (16 inline ignores) | | `"*": hash-pin`, `actions/*`, `github/*`, `grafana/*: any`; `forbidden-uses` deny `reviewdog/*`; `cache-poisoning` ignore 7 | "Policy-banned by our security team due to CVE-2025-30066 & CVE-2025-30154." |
| [grafana/k6](https://github.com/grafana/k6/blob/094443d6e3d39b681c48f9695bd529963a2d975f/.github/zizmor.yml) | not found | | `actions/*`, `grafana/*: any` | "trust GitHub"; "trust Grafana"; "This is also used as the default configuration for the Zizmor reusable workflow." |
| [grafana/loki](https://github.com/grafana/loki/blob/5e75c5df94590a76c33a282cc2930fd051741c51/.github/zizmor.yml) | not found | | `actions/*`, `grafana/*: any` | "trust GitHub"; "trust Grafana" |
| [neovim/neovim](https://github.com/neovim/neovim/blob/37e2ee4b26875d3327f0e232ac91d86fefa9b70e/.github/zizmor.yml) | CI | | `cache-poisoning` ignore 1, `dangerous-triggers` ignore 1; `actions/*`, `github/*: ref-pin` | none |
| [NixOS/nixpkgs](https://github.com/NixOS/nixpkgs/blob/c47cda011fc8752e6543f3501ea651ffd1b7a4ab/.github/zizmor.yml) | not found | `dangerous-triggers`, `secrets-outside-env` | | "For rules that contain a high number of false positives, prefer listing them here instead of adding ignore comments." |
| [open-telemetry/opentelemetry-python](https://github.com/open-telemetry/opentelemetry-python/blob/7e66b2f0d4a711590d41933bf05056ad7e5f5d7d/.github/zizmor.yml) | CI | | ignores by line for `adhoc-packages`, `dangerous-triggers`, `use-trusted-publishing`; `"*": hash-pin` with one reusable workflow `ref-pin` | "The project-board job uses PR metadata but never checks out or runs PR code."; "Contrib integration tests intentionally follow the current workflow on main."; "TestPyPI and PyPI publishing use existing tokens until trusted publishers are configured." |
| [opencontainers/runc](https://github.com/opencontainers/runc/blob/fe4d8fc50cc49fa070dce55cf2e1e4ddd81bf67c/.github/zizmor.yml) | CI | | `cache-poisoning` ignore 2 | "GitHub scopes caches per branch: a pull request can read the default branch's cache, but cannot write to it."; "Revisit this if a job ever starts publishing artifacts built outside of the runcimage container." |
| [pydantic/pydantic](https://github.com/pydantic/pydantic/blob/2047a53f85db5cbbec846dbfa45e66b675a512e3/.github/zizmor.yml) | pre-commit | `secrets-outside-env`, `superfluous-actions` | | none |
| [pypa/gh-action-pypi-publish](https://github.com/pypa/gh-action-pypi-publish/blob/291acab77c1c711c0667da4695ad2f428dcf00f3/.github/zizmor.yml) | CI | | `actions/*`, `github/*`, `re-actors/*: ref-pin` | none |
| [ruby/ruby](https://github.com/ruby/ruby/blob/8ee476e2e303ed7b2f38827227d515de2efc6412/.github/zizmor.yml) | CI | `secrets-outside-env`, `self-repository` | ignores for `artipacked` 4, `dangerous-triggers` 4, `dependabot-cooldown` 1, `misfeature` 3, `unpinned-images` 1, `unpinned-uses` 1 | "Ignore existing findings (baseline)"; "These jobs push back to the repo and need persisted credentials."; "All committers with write access are trusted; no need for environment-scoped secrets."; "Local actions come from our own checkout, and SHA pinning is not enforced." |
| [stripe/stripe-go](https://github.com/stripe/stripe-go/blob/0b99f5010377c2b8e029ef7ef05fede4dbee4e05/.github/zizmor.yml) | CI | | `stripe/openapi/*`, `stripe/hark/*: ref-pin`; `cache-poisoning` ignore `ci.yml:109` | "Actions under the stripe namespace are unpinned on purpose."; "Anchored to the line rather than the file so that a cache added elsewhere in ci.yml is still flagged" |
| [stripe/stripe-node](https://github.com/stripe/stripe-node/blob/0383f754625a499a6500d9086830b7aca619a997/.github/zizmor.yml) | CI | | `stripe/openapi/*`, `stripe/hark/*: ref-pin` | "Actions under the stripe/openapi namespace are unpinned on purpose." |
| [supabase/supabase](https://github.com/supabase/supabase/blob/342e6e2af614f4b43a7347bd36d7195706cb86ef/zizmor.yml) | CI | | `dangerous-triggers` ignore 7 | none |
| [vitejs/vite](https://github.com/vitejs/vite/blob/b021d811b97b565993924d8711a1162926ad4d52/.github/zizmor.yml) | CI | | `cache-poisoning` ignore 1 | "it is not used for publishing" |

Counts from the table:

- **Disabled audits.** `secrets-outside-env` 7; `concurrency-limits` 3; `self-repository` 3; `anonymous-definition` and `undocumented-permissions` 2 each; `dangerous-triggers`, `dependabot-cooldown`, `excessive-permissions`, `secrets-inherit` and `superfluous-actions` 1 each.
- **`unpinned-uses` policies.** 10 configs relax the default hash-pin. `ref-pin` for `actions/*`: django, neovim, pypa/gh-action-pypi-publish. `any` for `actions/*`: grafana/grafana, grafana/k6, grafana/loki.
- **Cooldown audit.** Two configs ignore `dependabot-cooldown` for the Dependabot file (sentry, ruby), one disables it (argo-cd), and one lowers the threshold to 3 days (apko).

Inline `# zizmor: ignore[...]` comments in workflow files, by audit (242 in 41 repositories):

| Audit | Comments |
| --- | ---: |
| `dangerous-triggers` | 72 |
| `cache-poisoning` | 31 |
| `github-env` | 25 |
| `unpinned-images` | 22 |
| `unpinned-uses` | 20 |
| `secrets-outside-env` | 16 |
| `secrets-inherit` | 15 |
| `template-injection` | 10 |
| `misfeature` | 9 |
| `artipacked` | 4 |
| `excessive-permissions`, `adhoc-packages`, `superfluous-actions` | 3 each |
| `github-app`, `ref-version-mismatch`, `obfuscation` | 2 each |
| `self-repository`, `archived-uses`, `use-trusted-publishing` | 1 each |

`pull_request_target` appears in 68 repositories; 19 of them run zizmor.

## Dependency update tools

**Dependabot `cooldown`** is present in 53 of 106 Dependabot configs. Since 2026-07-14 Dependabot applies a 3-day default cooldown to version updates when none is configured ([tools.md](tools.md#dependabot)), so the 53 count only explicit settings. The 49 other configs with a `github-actions` entry run on that default.

| `default-days` values | Repositories |
| --- | --- |
| 7 | 44: anchore/grype, anchore/syft, aquasecurity/trivy, aquasecurity/trivy-action, aws/aws-cli, Azure/azure-sdk-for-go, composer/composer, containerd/containerd, curl/curl, discourse/discourse, docker/cli, electron/electron, fastapi/fastapi, flutter/flutter, github/codeql-action, github/gh-actions-lock, google/go-github, Homebrew/brew, huggingface/transformers, microsoft/playwright, microsoft/vscode, mitmproxy/mitmproxy, neovim/neovim, numpy/numpy, open-telemetry/opentelemetry-python, opencontainers/runc, openssl/openssl, ossf/scorecard-action, oven-sh/bun, pandas-dev/pandas, pnpm/pnpm, PostHog/posthog, psf/requests, pydantic/pydantic, pypa/pip, pypa/twine, pypi/warehouse, pytorch/pytorch, sigstore/fulcio, sigstore/rekor, sigstore/sigstore-python, systemd/systemd, zizmorcore/zizmor, zizmorcore/zizmor-action |
| 3 | actions/attest-build-provenance, cli/cli |
| 1 | cloudflare/workers-sdk |
| 8 | openai/openai-python |
| 14 | python/cpython |
| 4, 7, 14 (per ecosystem) | apache/airflow |
| 4, 7 | supabase/supabase |
| 7, 30 | letsencrypt/boulder |
| `cooldown` without `default-days` | nodejs/node |

Six Dependabot configs have no `github-actions` entry: actions/toolkit, cloudflare/workers-sdk, react/react, getsentry/sentry, istio/istio, pytorch/pytorch.

**Renovate `minimumReleaseAge`** is set in 22 of 45 Renovate configs (values as written, all occurrences):

| Repository | Values |
| --- | --- |
| astral-sh/ruff, astral-sh/uv | 85 days |
| cilium/cilium | 5 days, 0 days, 0 days |
| curl/curl, grafana/loki, mastodon/mastodon, open-telemetry/opentelemetry-python, prometheus/prometheus, rust-lang/rustup, withastro/astro | 3 days |
| docker/cli | 3 days, 7 days |
| elastic/elasticsearch | 5 days |
| google/osv-scanner, grafana/grafana, home-assistant/core, PostHog/posthog | 7 days |
| moby/moby | 3 days, 0 days |
| renovatebot/renovate | 1 day |
| rust-lang/cargo | 3 days, 85 days |
| rust-lang/crates.io, vuejs/core | 24 hours |
| vitejs/vite | 1440 minutes |

**Digest-pin preset** (`helpers:pinGitHubActionDigests` or `config:best-practices`) appears in 16 Renovate configs: PostHog/posthog, cilium/cilium, curl/curl, docker/cli, mastodon/mastodon, moby/moby, open-telemetry/opentelemetry-collector, open-telemetry/opentelemetry-go, open-telemetry/opentelemetry-python, pnpm/pnpm, prettier/prettier, rust-lang/crates.io, slsa-framework/slsa-github-generator, slsa-framework/slsa-verifier, spotbugs/spotbugs, withastro/astro. Fourteen Renovate configs extend presets from another repository (for example `github>astral-sh/renovate-config`, `github>bitwarden/renovate-config`, `github>rust-lang/renovate:actions`); those were not read, so the age and pin counts for them are lower bounds.

**Both tools:** Kong/kubernetes-ingress-controller, PostHog/posthog, argoproj/argo-cd, curl/curl, docker/cli, eslint/eslint, open-telemetry/opentelemetry-python, pnpm/pnpm.

**Neither config file (25):** BurntSushi/ripgrep, actions/upload-artifact, anthropics/anthropic-sdk-python, aws/aws-sdk-go-v2, certbot/certbot, chainguard-dev/apko, chainguard-dev/melange, denoland/deno, django/django, golang/vscode-go, google/oss-fuzz, kubernetes/kubernetes, npm/cli, pallets/flask, php/php-src, pypa/gh-action-pypi-publish, rails/rails, semgrep/semgrep, sethvargo/ratchet, stripe/stripe-go, stripe/stripe-node, sveltejs/svelte, vercel/next.js, wolfi-dev/os, yarnpkg/berry.

## Default branch protection

166 of 168 default branches report `protected: true`. 112 have classic branch protection and 115 have at least one ruleset rule (both are possible). Ruleset rule types on the default branch, by number of repositories:

| Rule type | Repositories |
| --- | ---: |
| `deletion` | 103 |
| `non_fast_forward` | 101 |
| `pull_request` | 84 |
| `required_status_checks` | 57 |
| `required_linear_history` | 28 |
| `copilot_code_review` | 24 |
| `creation` | 19 |
| `repository_transfer` | 15 |
| `repository_visibility` | 14 |
| `repository_delete` | 13 |
| `merge_queue` | 11 |
| `required_signatures`, `repository_create` | 9 each |
| `update`, `workflows`, `code_scanning` | 8 each |
| `repository_name` | 3 |
| `license_compliance_scanning`, `commit_message_pattern`, `branch_name_pattern` | 2 each |
| `commit_author_email_pattern`, `committer_email_pattern` | 1 each |

The branch endpoint returns only a summary of classic protection to a non-admin token (`protection.enabled` and the required status check enforcement level), so the per-repository table shows only that classic protection exists.

## Scorecard

api.scorecard.dev had results for 142 repositories. 129 were dated November or December 2026; the oldest was 2022-08. 103 were produced by Scorecard v5.7.0. The highest scores: scikit-learn/scikit-learn and open-telemetry/opentelemetry-go 9.4; fluxcd/flux2 and containerd/containerd 9.3; sigstore/rekor and helm/helm 9.2; moby/moby 9.1.

Check scores across the 142 results (`-1` is Scorecard's inconclusive value):

| Check | Results | Inconclusive | Median | Score 10 | Score 0 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Dangerous-Workflow | 142 | 8 | 10 | 126 | 8 |
| Token-Permissions | 142 | 9 | 7 | 48 | 64 |
| Pinned-Dependencies | 142 | 7 | 7 | 18 | 15 |
| Branch-Protection | 142 | 43 | 4 | 0 | 6 |
| Code-Review | 142 | 0 | 10 | 76 | 8 |
| SAST | 140 | 14 | 7.5 | 49 | 46 |
| Signed-Releases | 142 | 74 | 8 | 26 | 27 |
| Dependency-Update-Tool | 44 | 0 | 10 | 43 | 1 |

Dependency-Update-Tool is present in 44 results; the weekly scan omits it ([tools.md](tools.md#openssf-scorecard)). Issue [ossf/scorecard#5533](https://github.com/ossf/scorecard/issues/5533) reports that Pinned-Dependencies in v5.7.0 flags actions that `actions.lock` locks.

## GitHub-wide counts

`total_count` as returned by `GET /search/code` on 2026-12-13.

| Query | Files |
| --- | ---: |
| `rhysd/actionlint path:.github/workflows` | 20,896 |
| `zizmorcore/zizmor-action path:.github/workflows` | 8,800 |
| `filename:zizmor.yml` | 10,624 |
| `filename:actions.lock path:.github/workflows` | 5,872 |
| `cooldown default-days filename:dependabot.yml` | 40,512 |
| `boostsecurityio/poutine-action path:.github/workflows` | 212 |

## Per repository

Columns, using the definitions above: **WF** workflow files; **SHA** SHA-pinned / remote `uses`; **Lock** lockfile present (locked `uses`); **Perm** workflows with top-level `permissions`; **PC** checkouts with `persist-credentials: false`; **TO** jobs with `timeout-minutes`; **Conc** workflows with `concurrency`; **PRT** workflows triggered by `pull_request_target`; **zizmor** and **actionlint** where found (with inline ignore count); **Updates** Dependabot and Renovate settings; **CODEOWNERS** coverage class; **Default branch** classic protection and a subset of ruleset rules (`pull_request`, `required_status_checks`, `non_fast_forward`, `required_signatures`, `code_scanning`, `workflows`, `merge_queue`); **Scorecard** API score (date), README badge, and use of the action. `—` means none or not applicable.

| Repository | Group | WF | SHA | Lock | Perm | PC | TO | Conc | PRT | zizmor | actionlint | Updates | CODEOWNERS | Default branch | Scorecard |
| --- | --- | ---: | --- | --- | --- | --- | --- | --- | ---: | --- | --- | --- | --- | --- | --- |
| [actions/attest-build-provenance](https://github.com/actions/attest-build-provenance/tree/9d57eef8c06cd9d6b433effeeb7a6a77b3ff94ad/.github/workflows) | actions org | 1 | 1/1 | — | 1/1 | 0/1 | 0/1 | 0/1 | 0 | — | — | Dependabot cooldown 3d | wildcard | classic; rules: non_fast_forward,pull_request | — |
| [actions/cache](https://github.com/actions/cache/tree/3edfce9056124e459a23f683a21433670d47daca/.github/workflows) | actions org | 9 | 0/17 | — | 8/9 | 0/8 | 0/12 | 0/9 | 1 | — | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 5.4 (2026-11-30) |
| [actions/checkout](https://github.com/actions/checkout/tree/f548e57e544e1ff5a4c46bf1e1b8685f8e4a348a/.github/workflows) | actions org | 7 | 0/21 | — | 0/7 | 0/13 | 0/12 | 0/7 | 0 | — | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 6 (2026-11-30) |
| [actions/runner](https://github.com/actions/runner/tree/75697f7df6b1104a47f8109b276e38f700fd921f/.github/workflows) | actions org | 13 | 0/56 | — | 2/13 | 0/17 | 0/20 | 0/13 | 0 | — | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 6.5 (2026-11-30) |
| [actions/setup-go](https://github.com/actions/setup-go/tree/888c4b184ffecb18d88e26907e4f9a6e1c1468c4/.github/workflows) | actions org | 10 | 21/28 | — | 1/10 | 0/21 | 0/23 | 0/10 | 0 | — | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 6.6 (2026-11-30) |
| [actions/setup-node](https://github.com/actions/setup-node/tree/c51defed3c66206641406608e98ae1bd1e8d327f/.github/workflows) | actions org | 10 | 31/37 | — | 1/10 | 0/29 | 0/30 | 0/10 | 0 | — | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 6.4 (2026-11-30) |
| [actions/setup-python](https://github.com/actions/setup-python/tree/bb5e5575e12eb054fcabfc659449102a2e4d0c9d/.github/workflows) | actions org | 14 | 53/59 | — | 3/14 | 0/52 | 0/53 | 0/14 | 0 | — | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 6.6 (2026-11-30) |
| [actions/toolkit](https://github.com/actions/toolkit/tree/0c3a9c332b678ff1e776f93d728a4ad279803abe/.github/workflows) | actions org | 8 | 0/33 | — | 0/8 | 0/11 | 0/12 | 0/8 | 0 | — | — | Dependabot (no actions) | wildcard | classic; rules: non_fast_forward,pull_request,required_status_checks | 7 (2026-11-30) |
| [actions/upload-artifact](https://github.com/actions/upload-artifact/tree/cf430e030ddbb5b0abf93d22962f4752f3646cd9/.github/workflows) | actions org | 7 | 0/26 | — | 3/7 | 0/8 | 0/10 | 0/7 | 0 | — | — | — | wildcard | classic; rules: non_fast_forward,pull_request | 5.3 (2026-11-30) |
| [anchore/grype](https://github.com/anchore/grype/tree/8f7a55e8bb649d0920b071238d8734fbf72bec9d/.github/workflows) | supply chain | 5 | 37/37 | — | 5/5 | 12/13 | 0/15 | 1/5 | 0 | CI | — | Dependabot cooldown 7d | absent | rules: code_scanning,non_fast_forward,pull_request,required_status_checks | 8.2 (2026-05-18), action |
| [anchore/syft](https://github.com/anchore/syft/tree/b13b41161c4f611fcc83650dd5e7bfd42d7311ec/.github/workflows) | supply chain | 4 | 31/31 | — | 4/4 | 11/12 | 0/13 | 2/4 | 0 | CI, config | — | Dependabot cooldown 7d | absent | rules: code_scanning,non_fast_forward,pull_request,required_status_checks | 8.9 (2026-11-30) |
| [angular/angular](https://github.com/angular/angular/tree/5dd2c450a1caaaadb11ccdb9b323b3f152883375/.github/workflows) | framework/lib | 11 | 78/78 | — | 11/11 | 3/5 | 2/27 | 4/11 | 3 | 4 inline | — | Renovate | absent | rules: non_fast_forward | 7.7 (2026-08-24) |
| [anthropics/anthropic-sdk-python](https://github.com/anthropics/anthropic-sdk-python/tree/aa42e66e3bee28e1786f4dc652973fd5d3689765/.github/workflows) | framework/lib | 4 | 12/12 | — | 1/4 | 2/6 | 6/8 | 1/4 | 0 | — | — | — | wildcard | rules: non_fast_forward,pull_request,required_status_checks | — |
| [apache/airflow](https://github.com/apache/airflow/tree/b94e1109e9d0e0e6ded2b90063bdf68cef3718d2/.github/workflows) | product/company | 69 | 321/321 | — | 67/69 | 138/142 | 128/152 | 24/69 | 0 | pre-commit, config, 15 inline | — | Dependabot cooldown 4,7,14d | path | rules: non_fast_forward,pull_request,required_status_checks | 7.7 (2026-11-30) |
| [apache/arrow](https://github.com/apache/arrow/tree/d74964a344af7891ae101f756633555f161d4b42/.github/workflows) | product/company | 26 | 52/177 | — | 25/26 | 58/58 | 47/66 | 13/26 | 0 | — | — | Dependabot | path | rules: non_fast_forward | 7 (2026-11-30) |
| [aquasecurity/trivy](https://github.com/aquasecurity/trivy/tree/775a5e4b4ce7cf30904ef7fda1ad0701be15d868/.github/workflows) | supply chain | 21 | 71/71 | — | 1/21 | 16/21 | 1/37 | 0/21 | 0 | CI, config, 3 inline | — | Dependabot cooldown 7d | wildcard | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 6.4 (2026-03-16) |
| [aquasecurity/trivy-action](https://github.com/aquasecurity/trivy-action/tree/475ab18123c21804f6ef7a5d0f5c80d7f136cc78/.github/workflows) | supply chain | 2 | 7/7 | — | 1/2 | 3/3 | 0/3 | 0/2 | 0 | CI, config | — | Dependabot cooldown 7d | absent | classic; rules: non_fast_forward,pull_request | 6.7 (2026-03-16) |
| [argoproj/argo-cd](https://github.com/argoproj/argo-cd/tree/7f23cbb6d77d34ee1a1bc9f9e93840d1cff3eead/.github/workflows) | infra | 18 | 138/142 | — | 18/18 | 32/33 | 1/37 | 7/18 | 2 | CI, config | CI, config | Dependabot; Renovate | path | classic | 8.8 (2026-12-13), badge, action |
| [astral-sh/ruff](https://github.com/astral-sh/ruff/tree/91fe6ce3f2c4b0e3a819c0831651e5b279ce93a9/.github/workflows) | toolchain | 30 | 316/322 | — | 27/30 | 76/76 | 50/96 | 14/30 | 0 | pre-commit, config, 20 inline | pre-commit, config | Renovate age 85 days | other | classic; rules: non_fast_forward,pull_request | — |
| [astral-sh/uv](https://github.com/astral-sh/uv/tree/dac2f1c7c456c403ef8e3a69cfde3fecba714241/.github/workflows) | toolchain | 49 | 561/561 | — | 46/49 | 160/160 | 144/199 | 13/49 | 0 | CI, config, 1 inline | — | Renovate age 85 days | absent | rules: non_fast_forward,pull_request,required_status_checks | — |
| [aws/aws-cli](https://github.com/aws/aws-cli/tree/a2c3fb1eb9932d52227e338b4197c03e0ea5c7df/.github/workflows) | product/company | 12 | 19/19 | — | 9/12 | 3/4 | 0/14 | 4/12 | 0 | 1 inline | — | Dependabot cooldown 7d | wildcard | classic; rules | 5 (2026-11-30) |
| [aws/aws-sdk-go-v2](https://github.com/aws/aws-sdk-go-v2/tree/7e088dfefa548b19a624163ecfe6328c6eda3132/.github/workflows) | product/company | 9 | 0/26 | — | 8/9 | 0/10 | 0/14 | 1/9 | 0 | — | — | — | wildcard | rules: non_fast_forward,pull_request | 6.4 (2026-11-30) |
| [Azure/azure-sdk-for-go](https://github.com/Azure/azure-sdk-for-go/tree/ebcf913f7a0f90c1a3d0e1520c2752041c6c2695/.github/workflows) | product/company | 14 | 174/174 | — | 13/14 | 15/18 | 10/34 | 3/14 | 1 | 4 inline | — | Dependabot cooldown 7d | path | classic; rules: non_fast_forward,pull_request,required_status_checks | 7.2 (2026-10-19) |
| [babel/babel](https://github.com/babel/babel/tree/017fbdf955113a449136c7be8cc99011675f45e4/.github/workflows) | framework/lib | 18 | 70/205 | — | 17/18 | 49/52 | 9/57 | 8/18 | 2 | 3 inline | — | Renovate | absent | rules: merge_queue,non_fast_forward,required_status_checks | 6.9 (2026-11-30) |
| [bazelbuild/bazel](https://github.com/bazelbuild/bazel/tree/241f456ccc8c3114e1459b4e915d8a2573e27221/.github/workflows) | infra | 12 | 30/30 | — | 11/12 | 5/7 | 3/14 | 1/12 | 4 | — | — | Dependabot | other | classic; rules: non_fast_forward | 5.4 (2026-12-12), action |
| [bitwarden/clients](https://github.com/bitwarden/clients/tree/707d337e0ae7b25fe09659743cca01e063790e84/.github/workflows) | product/company | 38 | 244/382 | — | 22/38 | 55/59 | 4/81 | 10/38 | 5 | — | — | Renovate | path | classic; rules: pull_request,required_status_checks,workflows | — |
| [bitwarden/server](https://github.com/bitwarden/server/tree/98d3ed2bdcdba92612674ea048b3d8a64c9ca890/.github/workflows) | product/company | 18 | 72/113 | — | 11/18 | 15/18 | 1/28 | 3/18 | 1 | — | — | Renovate | path | classic; rules: pull_request,required_status_checks,workflows | 6.1 (2026-11-30) |
| [boostsecurityio/poutine](https://github.com/boostsecurityio/poutine/tree/3657876f8cfb9dc41e795b39a8ca5cab349d932f/.github/workflows) | supply chain | 8 | 0/32 | yes (27) | 8/8 | 1/8 | 0/9 | 1/8 | 0 | — | — | Dependabot | wildcard | rules: non_fast_forward,pull_request,required_status_checks | 7.4 (2026-12-08), badge, action |
| [BurntSushi/ripgrep](https://github.com/BurntSushi/ripgrep/tree/3e85c6c148fdce38a99ceeb9d2780dc7b03b4a4f/.github/workflows) | product/company | 3 | 1/21 | — | 2/3 | 1/10 | 0/10 | 0/3 | 0 | — | — | — | absent | classic | 5.4 (2026-11-23) |
| [cert-manager/cert-manager](https://github.com/cert-manager/cert-manager/tree/81a4be03153ef9f5dd391b19f0c3da59e87d961a/.github/workflows) | infra | 2 | 6/6 | — | 2/2 | 1/2 | 0/2 | 0/2 | 0 | — | — | Renovate | absent | classic | 8.5 (2026-12-13), badge, action |
| [certbot/certbot](https://github.com/certbot/certbot/tree/0ba5aa5848b0eaaa279e3d6d59e81feaab154656/.github/workflows) | infra | 20 | 5/41 | — | 19/20 | 16/16 | 0/25 | 1/20 | 2 | — | — | — | wildcard | classic | 6.9 (2026-11-30) |
| [chainguard-dev/apko](https://github.com/chainguard-dev/apko/tree/33c390cf04987c19356704d4ad77f07389f6d43b/.github/workflows) | supply chain | 2 | 10/10 | — | 2/2 | 2/2 | 0/3 | 1/2 | 0 | config | — | — | absent | classic; rules: non_fast_forward,pull_request | 8.9 (2026-11-30) |
| [chainguard-dev/melange](https://github.com/chainguard-dev/melange/tree/8e3ae80e4291c5d34f910e2cadf329ae412aa98b/.github/workflows) | supply chain | 4 | 33/33 | — | 4/4 | 7/8 | 0/8 | 1/4 | 0 | config, 2 inline | config | — | absent | classic; rules: non_fast_forward,pull_request | — |
| [cilium/cilium](https://github.com/cilium/cilium/tree/debef23da7ba53694c46bad6080a589314c55e82/.github/workflows) | infra | 103 | 785/794 | — | 86/103 | 234/240 | 117/306 | 72/103 | 21 | — | CI, config | Renovate digest-pin age 5 days,0 days,0 days | path | classic | 6 (2026-11-30) |
| [cli/cli](https://github.com/cli/cli/tree/402901daf95f1035868ff9b3ca73ed4e5a9c9e5c/.github/workflows) | actions org | 15 | 249/249 | — | 10/15 | 16/28 | 11/38 | 5/15 | 1 | 6 inline | — | Dependabot cooldown 3d | wildcard | classic; rules | 7.4 (2026-11-30) |
| [cloudflare/cloudflared](https://github.com/cloudflare/cloudflared/tree/ecafefe385e764c94cc408ee00be7d94a2d2edca/.github/workflows) | infra | 2 | 0/4 | — | 1/2 | 0/2 | 0/2 | 1/2 | 0 | — | — | Renovate | absent | classic; rules | 5.4 (2026-11-30) |
| [cloudflare/workers-sdk](https://github.com/cloudflare/workers-sdk/tree/4bdaacb4b8dd9ed85df1b3b2ff3653758be82178/.github/workflows) | infra | 31 | 75/75 | — | 28/31 | 25/29 | 23/38 | 17/31 | 5 | 6 inline | — | Dependabot (no actions) cooldown 1d | wildcard | rules: non_fast_forward,pull_request,required_status_checks | — |
| [composer/composer](https://github.com/composer/composer/tree/85321667f66ea468c943928cc05b5c7851c437d2/.github/workflows) | toolchain | 11 | 28/28 | — | 11/11 | 8/9 | 0/12 | 11/11 | 0 | CI, 1 inline | — | Dependabot cooldown 7d | absent | rules: non_fast_forward | 5.9 (2026-12-07) |
| [containerd/containerd](https://github.com/containerd/containerd/tree/864f18765a74fe4042fa7faf299496c9b4c247e7/.github/workflows) | infra | 18 | 94/96 | — | 18/18 | 30/34 | 33/37 | 1/18 | 0 | 2 inline | — | Dependabot cooldown 7d | absent | classic; rules | 9.3 (2026-12-07), badge, action |
| [curl/curl](https://github.com/curl/curl/tree/b7510ab5051a901ee2797db102a230d8955ba19b/.github/workflows) | infra | 16 | 115/115 | — | 16/16 | 41/41 | 34/52 | 16/16 | 1 | CI, 6 inline | — | Dependabot cooldown 7d; Renovate digest-pin age 3 days | other | rules: non_fast_forward | 8.7 (2026-12-13), action |
| [denoland/deno](https://github.com/denoland/deno/tree/cce553420133a4c6369cf56a3105df85cf0746a8/.github/workflows) | toolchain | 11 | 363/363 | — | 1/11 | 0/48 | 41/51 | 3/11 | 0 | — | — | — | absent | classic | 6.1 (2026-11-30) |
| [dependabot/dependabot-core](https://github.com/dependabot/dependabot-core/tree/f74bba03ecae4fef1b74d23fdb0387ef7cd2d0dc/.github/workflows) | supply chain | 19 | 74/74 | — | 19/19 | 24/25 | 1/30 | 5/19 | 1 | CI | — | Dependabot | wildcard | classic; rules: non_fast_forward,pull_request | 8.4 (2026-12-12), action |
| [discourse/discourse](https://github.com/discourse/discourse/tree/c2c903c12029f391192821f34f46abd0f69d039a/.github/workflows) | product/company | 22 | 0/56 | — | 19/22 | 4/24 | 20/27 | 10/22 | 1 | — | — | Dependabot cooldown 7d | other | rules: non_fast_forward,pull_request | 4.2 (2026-11-30) |
| [django/django](https://github.com/django/django/tree/56b3b1bf02099ec86c6a4ef7ed17dd674689cedd/.github/workflows) | framework/lib | 18 | 5/71 | — | 18/18 | 32/32 | 35/35 | 15/18 | 3 | CI, pre-commit, config, 4 inline | — | — | absent | classic | 6.5 (2026-11-30) |
| [docker/cli](https://github.com/docker/cli/tree/a8fa554c80b48761eb59a13fe367a3ba36a2185d/.github/workflows) | infra | 11 | 34/34 | — | 11/11 | 9/11 | 7/20 | 8/11 | 0 | CI | — | Dependabot cooldown 7d; Renovate digest-pin age 3 days,7 days | other | classic; rules: non_fast_forward,pull_request | 8.2 (2026-12-07), badge |
| [elastic/elasticsearch](https://github.com/elastic/elasticsearch/tree/e3d2dd2132f3b8c156a9722c2858efa1cddda3d2/.github/workflows) | product/company | 12 | 2/23 | — | 12/12 | 0/4 | 0/11 | 5/12 | 2 | — | — | Renovate age 5 days | other | classic; rules: non_fast_forward,pull_request,required_status_checks | 6 (2026-11-30) |
| [electron/electron](https://github.com/electron/electron/tree/d68d43e19e9024127e0ad4d327b2db755a77053f/.github/workflows) | framework/lib | 59 | 178/178 | — | 59/59 | 68/68 | 6/99 | 19/59 | 7 | 18 inline | — | Dependabot cooldown 7d | other | classic; rules: non_fast_forward,pull_request,required_signatures,required_status_checks,workflows | 6.9 (2026-12-13), action |
| [envoyproxy/envoy](https://github.com/envoyproxy/envoy/tree/2f1e7404f6c0c20172f0cc634a65daa55fa3b104/.github/workflows) | infra | 57 | 142/143 | — | 56/57 | 1/16 | 13/48 | 37/57 | 2 | — | — | Dependabot | path | rules: non_fast_forward,pull_request,required_status_checks | 8.4 (2026-12-13), badge, action |
| [eslint/eslint](https://github.com/eslint/eslint/tree/85e7286c7d20d2d0f04ea675ee69414259d70c90/.github/workflows) | framework/lib | 11 | 5/64 | — | 9/11 | 0/29 | 0/23 | 0/11 | 1 | — | CI | Dependabot; Renovate | wildcard | rules: non_fast_forward,pull_request,required_status_checks | 6.6 (2026-11-30) |
| [etcd-io/etcd](https://github.com/etcd-io/etcd/tree/f889d44fa78234bce067f6df2521b84718bd373a/.github/workflows) | infra | 11 | 20/20 | — | 11/11 | 1/6 | 0/12 | 0/11 | 2 | — | — | Dependabot | absent | classic | 7 (2026-12-13), badge, action |
| [fastapi/fastapi](https://github.com/fastapi/fastapi/tree/a11076c7e22a1d756f3641e7e4a8d8b4b886b229/.github/workflows) | framework/lib | 18 | 0/86 | yes (84) | 18/18 | 21/22 | 26/29 | 0/18 | 4 | CI, pre-commit, 13 inline | — | Dependabot cooldown 7d | absent | rules: non_fast_forward,pull_request,required_status_checks | — |
| [flutter/flutter](https://github.com/flutter/flutter/tree/aa090e4d941d6ecd8a74682b62516b6df3e1366c/.github/workflows) | product/company | 26 | 35/35 | — | 19/26 | 14/14 | 2/29 | 0/26 | 0 | 7 inline | — | Dependabot cooldown 7d | other | classic; rules | 7 (2024-08-16) |
| [fluxcd/flux2](https://github.com/fluxcd/flux2/tree/6aedc27d4ce7a3966234b8b9be194245ce41103f/.github/workflows) | infra | 13 | 66/73 | — | 13/13 | 0/15 | 0/15 | 1/13 | 1 | — | — | Dependabot | absent | classic | 9.3 (2026-12-12), badge, action |
| [getsentry/sentry](https://github.com/getsentry/sentry/tree/3c207db633af9ae14ad137251f8b79f9b8d902ec/.github/workflows) | product/company | 38 | 222/222 | — | 38/38 | 69/77 | 54/81 | 27/38 | 3 | CI, pre-commit, config | — | Dependabot (no actions) | path | rules: non_fast_forward,pull_request,required_status_checks | 7.6 (2026-11-30) |
| [getsops/sops](https://github.com/getsops/sops/tree/1f5d735e3499838a889ae78a6edc59ced8f291a7/.github/workflows) | infra | 5 | 25/25 | — | 4/5 | 6/6 | 0/8 | 0/5 | 0 | — | — | Dependabot | absent | classic | — |
| [github/codeql-action](https://github.com/github/codeql-action/tree/85fbd84f16fa50e45d9220231f4d97196476e3bf/.github/workflows) | supply chain | 77 | 179/179 | — | 1/77 | 0/82 | 74/83 | 65/77 | 0 | — | — | Dependabot cooldown 7d | other | classic; rules | — |
| [github/gh-actions-lock](https://github.com/github/gh-actions-lock/tree/0f2448c295a1595a53f7a1c341e28099bbddf69f/.github/workflows) | supply chain | 4 | 0/11 | yes (11) | 3/4 | 1/6 | 0/6 | 1/4 | 0 | — | — | Dependabot cooldown 7d | wildcard | rules: code_scanning,non_fast_forward,pull_request,required_status_checks | — |
| [gitleaks/gitleaks](https://github.com/gitleaks/gitleaks/tree/5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c/.github/workflows) | supply chain | 3 | 11/11 | — | 0/3 | 0/3 | 0/3 | 0/3 | 0 | — | — | Dependabot | path | classic | — |
| [golang/vscode-go](https://github.com/golang/vscode-go/tree/dd84ba2025f40cddf7f49b0baf334ac7a7acbc3c/.github/workflows) | toolchain | 4 | 0/12 | — | 1/4 | 0/5 | 3/4 | 0/4 | 0 | — | — | — | absent | classic | 5.4 (2026-11-30) |
| [google/go-github](https://github.com/google/go-github/tree/96376905ca150665472a8d9ad8f48a9bfc6fc9be/.github/workflows) | product/company | 2 | 10/10 | — | 2/2 | 4/4 | 0/4 | 1/2 | 0 | — | — | Dependabot cooldown 7d | absent | classic | 8.5 (2026-11-30) |
| [google/oss-fuzz](https://github.com/google/oss-fuzz/tree/9ee3f0b0708c70596200910939338bc9eebbaae2/.github/workflows) | supply chain | 8 | 3/22 | — | 6/8 | 1/7 | 0/8 | 4/8 | 1 | — | — | — | absent | classic | 6.8 (2026-11-30) |
| [google/osv-scanner](https://github.com/google/osv-scanner/tree/430e768dd0f01b7e6be839b95a4299d7ecd07ebd/.github/workflows) | supply chain | 19 | 79/83 | — | 19/19 | 26/28 | 0/35 | 6/19 | 0 | CI, config, 1 inline | — | Renovate age 7 days | absent | classic; rules: code_scanning,non_fast_forward,pull_request,required_status_checks | 8.6 (2026-12-12), badge, action |
| [grafana/grafana](https://github.com/grafana/grafana/tree/bf03b55810bff19ddecbf38e6c0d7f663395cc60/.github/workflows) | infra | 107 | 212/441 | — | 90/107 | 142/167 | 10/200 | 62/107 | 0 | config, 16 inline | CI, config | Renovate age 7 days | path | classic; rules: non_fast_forward,pull_request,required_signatures,required_status_checks,workflows | 7.2 (2026-11-30) |
| [grafana/k6](https://github.com/grafana/k6/tree/094443d6e3d39b681c48f9695bd529963a2d975f/.github/workflows) | infra | 17 | 69/69 | — | 16/17 | 22/22 | 0/29 | 1/17 | 0 | config | — | Renovate | wildcard | rules: non_fast_forward,pull_request,required_signatures,required_status_checks,workflows | 7.7 (2026-11-30) |
| [grafana/loki](https://github.com/grafana/loki/tree/5e75c5df94590a76c33a282cc2930fd051741c51/.github/workflows) | infra | 25 | 366/367 | — | 24/25 | 112/112 | 4/75 | 5/25 | 0 | config | — | Renovate age 3 days | path | classic; rules: non_fast_forward,pull_request,required_signatures,workflows | 8.4 (2026-11-30) |
| [hashicorp/consul](https://github.com/hashicorp/consul/tree/f0d9b47d7afd4352f4a891ced1c6625fabac3f18/.github/workflows) | infra | 43 | 273/294 | — | 12/43 | 0/97 | 1/116 | 5/43 | 5 | — | — | Dependabot | path | classic; rules: non_fast_forward,pull_request | 7.8 (2026-11-23) |
| [hashicorp/terraform](https://github.com/hashicorp/terraform/tree/ff79b3b490ca06ec4acc0003212f46a0e89c9008/.github/workflows) | infra | 11 | 48/48 | — | 11/11 | 0/18 | 0/22 | 1/11 | 3 | — | — | Dependabot | wildcard | rules: non_fast_forward,pull_request,required_status_checks | 6.6 (2026-11-30) |
| [hashicorp/vault](https://github.com/hashicorp/vault/tree/1dbd3f21bceca24be1b451bdc071e2d8711686a3/.github/workflows) | infra | 37 | 149/150 | — | 2/37 | 0/51 | 5/61 | 11/37 | 1 | — | CI, config | Dependabot | path | classic; rules: non_fast_forward,pull_request | 6.5 (2026-11-30) |
| [helm/helm](https://github.com/helm/helm/tree/3d66be15b64b1b07483b4e3a10a4f0cdbee2cc13/.github/workflows) | infra | 10 | 29/29 | — | 10/10 | 2/9 | 0/11 | 1/10 | 1 | — | — | Dependabot | absent | rules: non_fast_forward,pull_request,required_status_checks | 9.2 (2026-12-13), badge, action |
| [home-assistant/core](https://github.com/home-assistant/core/tree/c136f8685063d2d55f4e40191b400f1e431e5ed4/.github/workflows) | framework/lib | 19 | 207/345 | yes (125) | 19/19 | 53/53 | 23/71 | 19/19 | 0 | CI, pre-commit, 29 inline | — | Renovate age 7 days | path | rules: non_fast_forward,pull_request,required_status_checks | 8 (2026-11-30) |
| [Homebrew/brew](https://github.com/Homebrew/brew/tree/386b59f4a673057c7c34b4b6fa139b48d4720ef0/.github/workflows) | toolchain | 24 | 131/131 | — | 23/24 | 12/12 | 5/51 | 6/24 | 1 | CI, 2 inline | CI, config | Dependabot cooldown 7d | other | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 6.9 (2026-12-07) |
| [huggingface/transformers](https://github.com/huggingface/transformers/tree/fe6b8483e5d7d79b2711c94b095ebcb1acb38739/.github/workflows) | framework/lib | 63 | 233/264 | — | 63/63 | 76/78 | 0/126 | 15/63 | 5 | — | — | Dependabot cooldown 7d | absent | classic | 6.2 (2026-11-23) |
| [in-toto/in-toto](https://github.com/in-toto/in-toto/tree/e352b43ad7cb8915d84c36d791aa61346152a0a3/.github/workflows) | supply chain | 3 | 10/10 | — | 3/3 | 0/2 | 0/4 | 1/3 | 0 | — | — | Dependabot | absent | classic | 6.5 (2026-11-09) |
| [in-toto/witness](https://github.com/in-toto/witness/tree/1eaafd56616bdf6c136e80ab92a9a0944e6c0ced/.github/workflows) | supply chain | 9 | 38/38 | — | 9/9 | 2/9 | 0/9 | 0/9 | 0 | — | — | Dependabot | absent | classic | 7.4 (2026-12-12), badge, action |
| [istio/istio](https://github.com/istio/istio/tree/3e161262d2d2b2ed960ebe0cdc6821e8c0b8af15) | infra | 0 | — | — | — | — | — | — | — | — | — | Dependabot (no actions) | wildcard | classic | 6.3 (2026-11-30) |
| [jenkinsci/jenkins](https://github.com/jenkinsci/jenkins/tree/43ddf3051638c84b85323c188a36e1baee230f41/.github/workflows) | product/company | 7 | 18/18 | — | 5/7 | 0/3 | 0/12 | 0/7 | 3 | — | — | Renovate | absent | classic; rules: non_fast_forward | 6.6 (2026-11-30) |
| [Kong/kubernetes-ingress-controller](https://github.com/Kong/kubernetes-ingress-controller/tree/ce9acbb1d5499776d85c7c0306c91c8e48d29e6e/.github/workflows) | product/company | 32 | 269/269 | — | 32/32 | 1/53 | 55/64 | 5/32 | 0 | — | CI | Dependabot; Renovate | wildcard | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 8 (2026-12-11), action |
| [kubernetes-sigs/kind](https://github.com/kubernetes-sigs/kind/tree/de4f46f52b89c05d2f45f69c9f29fc130d973b7f/.github/workflows) | infra | 4 | 11/11 | — | 4/4 | 0/4 | 4/4 | 0/4 | 0 | — | — | Dependabot | absent | classic | 6.6 (2026-11-30) |
| [kubernetes/kubernetes](https://github.com/kubernetes/kubernetes/tree/b63bb470f728d1215ebf2aa9c11c91ca3cdcd210) | infra | 0 | — | — | — | — | — | — | — | — | — | — | absent | classic | 7.6 (2026-11-16) |
| [kubernetes/minikube](https://github.com/kubernetes/minikube/tree/df030c156125c49e591efe7da1543f8e141990ad/.github/workflows) | infra | 72 | 247/247 | — | 70/72 | 2/77 | 1/80 | 6/72 | 2 | — | — | Dependabot | absent | classic | 5.1 (2026-11-16) |
| [langchain-ai/langchain](https://github.com/langchain-ai/langchain/tree/71b1728b25546b36704cfdde23665a2b1019f044/.github/workflows) | framework/lib | 27 | 86/86 | — | 27/27 | 10/36 | 11/41 | 9/27 | 3 | — | — | Dependabot | path | rules: code_scanning,non_fast_forward,pull_request,required_status_checks | 5.9 (2026-11-16) |
| [letsencrypt/boulder](https://github.com/letsencrypt/boulder/tree/b64f0bc65508450a4c4e71efe6ace947924dc38a/.github/workflows) | infra | 9 | 22/22 | — | 4/9 | 12/13 | 0/14 | 0/9 | 0 | CI, 1 inline | — | Dependabot cooldown 7,30d | wildcard | classic; rules: non_fast_forward,pull_request,required_status_checks | 6.7 (2026-11-23) |
| [mastodon/mastodon](https://github.com/mastodon/mastodon/tree/a86e3ea2f8f4cdaf5c6bb648703fb8b4c7fc8c9d/.github/workflows) | product/company | 19 | 54/54 | — | 10/19 | 0/20 | 13/23 | 3/19 | 0 | — | — | Renovate digest-pin age 3 days | absent | rules: merge_queue,pull_request,required_status_checks | — |
| [microsoft/playwright](https://github.com/microsoft/playwright/tree/dcbcc870499b8c4f05da35d9a52cc9c930cc5b7a/.github/workflows) | framework/lib | 28 | 114/114 | — | 11/28 | 1/52 | 16/56 | 6/28 | 1 | — | — | Dependabot cooldown 7d | absent | classic; rules: non_fast_forward,pull_request | 6.5 (2022-08-15) |
| [microsoft/TypeScript](https://github.com/microsoft/TypeScript/tree/9cb19ed126c7a88004cb64ef52b2ecbf26f56b42/.github/workflows) | toolchain | 8 | 59/59 | — | 8/8 | 6/24 | 0/27 | 1/8 | 0 | — | — | Dependabot | absent | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 7.1 (2026-12-11), badge, action |
| [microsoft/vscode](https://github.com/microsoft/vscode/tree/21c0903dad8b20a8617300fe95acf7177f085658/.github/workflows) | framework/lib | 19 | 488/488 | — | 19/19 | 79/79 | 20/89 | 12/19 | 0 | 3 inline | — | Dependabot cooldown 7d | path | classic; rules: merge_queue,non_fast_forward,pull_request | 7.4 (2022-08-15) |
| [mitmproxy/mitmproxy](https://github.com/mitmproxy/mitmproxy/tree/ea511942c7c154cc50ea567546bc503ecac8684c/.github/workflows) | product/company | 3 | 54/54 | — | 3/3 | 0/1 | 0/11 | 1/3 | 0 | — | — | Dependabot cooldown 7d | absent | classic | 6.4 (2026-11-30) |
| [moby/moby](https://github.com/moby/moby/tree/b006e92f1dfd32a3e61dd444c71d451a7ae67d33/.github/workflows) | infra | 21 | 128/128 | — | 21/21 | 1/29 | 52/55 | 14/21 | 1 | CI, 2 inline | — | Renovate digest-pin age 3 days,0 days | absent | classic | 9.1 (2026-11-16), badge |
| [neovim/neovim](https://github.com/neovim/neovim/tree/37e2ee4b26875d3327f0e232ac91d86fefa9b70e/.github/workflows) | product/company | 22 | 14/61 | — | 22/22 | 32/33 | 16/38 | 7/22 | 1 | CI, config | — | Dependabot cooldown 7d | absent | rules: non_fast_forward,pull_request,required_status_checks | 4.6 (2026-11-30) |
| [NixOS/nixpkgs](https://github.com/NixOS/nixpkgs/tree/c47cda011fc8752e6543f3501ea651ffd1b7a4ab/.github/workflows) | infra | 17 | 77/77 | — | 16/17 | 13/15 | 19/30 | 4/17 | 3 | config | — | Dependabot | absent | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 4.9 (2026-11-30) |
| [nodejs/node](https://github.com/nodejs/node/tree/d75eccfdac792b5eb4f59cc4a2cca6d0a8bab110/.github/workflows) | toolchain | 47 | 142/142 | — | 47/47 | 42/44 | 0/71 | 20/47 | 7 | — | — | Dependabot cooldown set | path | classic; rules: pull_request | 6 (2026-12-13), action |
| [npm/cli](https://github.com/npm/cli/tree/7ea10560f3c096d44c241c756e262d78769f5f38/.github/workflows) | toolchain | 27 | 0/137 | — | 26/27 | 0/52 | 1/60 | 0/27 | 1 | — | — | — | wildcard | classic | 6.9 (2026-11-30) |
| [nrwl/nx](https://github.com/nrwl/nx/tree/ac0382fd30a6db27af5b158ebf4e9e28c3918620/.github/workflows) | framework/lib | 13 | 80/80 | — | 11/13 | 1/18 | 10/27 | 3/13 | 0 | — | — | Dependabot | wildcard | classic | 8 (2026-11-30) |
| [numpy/numpy](https://github.com/numpy/numpy/tree/6f2fae69dd88e47ca3488dbf5ef19d8379820b73/.github/workflows) | framework/lib | 23 | 121/121 | — | 23/23 | 53/53 | 0/55 | 17/23 | 1 | CI, 5 inline | — | Dependabot cooldown 7d | absent | classic | 8.8 (2026-12-13), badge, action |
| [open-telemetry/opentelemetry-collector](https://github.com/open-telemetry/opentelemetry-collector/tree/e36f0f593dca0ab02f9048719e6f52ea6b87a707/.github/workflows) | infra | 37 | 127/127 | — | 37/37 | 42/45 | 5/49 | 9/37 | 6 | CI, 7 inline | CI, config | Renovate digest-pin | path | classic; rules: code_scanning,non_fast_forward,pull_request,required_status_checks | 7.9 (2026-12-11) |
| [open-telemetry/opentelemetry-go](https://github.com/open-telemetry/opentelemetry-go/tree/1eab11a7917da92dcb985a32dbe70edb68052b4c/.github/workflows) | infra | 17 | 57/57 | — | 17/17 | 24/24 | 1/27 | 1/17 | 0 | CI | — | Renovate digest-pin | wildcard | classic; rules: code_scanning,non_fast_forward,pull_request,required_status_checks | 9.4 (2026-12-11), badge |
| [open-telemetry/opentelemetry-python](https://github.com/open-telemetry/opentelemetry-python/tree/7e66b2f0d4a711590d41933bf05056ad7e5f5d7d/.github/workflows) | infra | 17 | 1605/1606 | — | 17/17 | 544/544 | 517/532 | 2/17 | 1 | CI, config | — | Dependabot cooldown 7d; Renovate digest-pin age 3 days | wildcard | classic; rules: non_fast_forward,pull_request,required_status_checks | 8 (2026-12-13) |
| [openai/openai-python](https://github.com/openai/openai-python/tree/249599d8c6a48288735a5815cbabbd52c03f13de/.github/workflows) | framework/lib | 6 | 43/43 | — | 4/6 | 14/14 | 12/18 | 1/6 | 0 | — | — | Dependabot cooldown 8d | wildcard | rules: merge_queue,pull_request,required_status_checks | 7.9 (2026-11-23) |
| [opencontainers/runc](https://github.com/opencontainers/runc/tree/fe4d8fc50cc49fa070dce55cf2e1e4ddd81bf67c/.github/workflows) | infra | 5 | 43/43 | — | 5/5 | 22/22 | 6/27 | 4/5 | 0 | CI, config | CI | Dependabot cooldown 7d | absent | classic | 8.9 (2026-11-30) |
| [openssl/openssl](https://github.com/openssl/openssl/tree/60c6adf1850e2aa8f33ef9ebadf73db2ecbbcd26/.github/workflows) | infra | 34 | 26/189 | — | 33/34 | 119/120 | 8/120 | 13/34 | 0 | — | — | Dependabot cooldown 7d | path | classic | 6.3 (2026-11-30) |
| [ossf/allstar](https://github.com/ossf/allstar/tree/020ddaf2f53d012d64620c1c00f039978fcaf04b/.github/workflows) | supply chain | 8 | 34/34 | — | 8/8 | 10/10 | 5/14 | 2/8 | 0 | CI | — | Dependabot | wildcard | classic | 8.9 (2026-11-16), badge, action |
| [ossf/scorecard](https://github.com/ossf/scorecard/tree/315fcf486ec33d15721263037cf7d5394251e386/.github/workflows) | supply chain | 17 | 91/93 | — | 16/17 | 6/23 | 0/27 | 2/17 | 1 | 1 inline | — | Dependabot | wildcard | rules: non_fast_forward,pull_request,required_status_checks | 8.5 (2026-12-12), badge, action |
| [ossf/scorecard-action](https://github.com/ossf/scorecard-action/tree/df56f2da613afd0cc697279be0dc6885df9bce34/.github/workflows) | supply chain | 10 | 38/38 | — | 10/10 | 14/14 | 0/15 | 2/10 | 0 | CI, 1 inline | CI | Dependabot cooldown 7d | wildcard | rules: non_fast_forward,pull_request,required_status_checks | 7.9 (2026-12-07), badge, action |
| [oven-sh/bun](https://github.com/oven-sh/bun/tree/d3a87f20b015d339580e978ab3154725d1dad39a/.github/workflows) | toolchain | 23 | 50/50 | — | 23/23 | 24/24 | 7/33 | 7/23 | 4 | — | — | Dependabot cooldown 7d | path | classic; rules: required_signatures | — |
| [pallets/flask](https://github.com/pallets/flask/tree/49943b5a94413a530761350f04e896f76e8d620e/.github/workflows) | framework/lib | 5 | 21/21 | — | 5/5 | 5/5 | 0/8 | 5/5 | 0 | CI | — | — | absent | rules: non_fast_forward | 7.1 (2026-11-30) |
| [pandas-dev/pandas](https://github.com/pandas-dev/pandas/tree/22ff13eded5624aa8592b72b16c42be273a3fb93/.github/workflows) | framework/lib | 14 | 56/56 | — | 14/14 | 21/22 | 6/33 | 7/14 | 2 | CI | — | Dependabot cooldown 7d | path | classic | 7.5 (2026-12-07), badge, action |
| [php/php-src](https://github.com/php/php-src/tree/5fbf32a2c67d9312c070b38981d8e979cde96e87/.github/workflows) | toolchain | 14 | 0/35 | — | 11/14 | 0/21 | 14/27 | 3/14 | 1 | — | — | — | path | rules: non_fast_forward | 5.5 (2026-11-30) |
| [pnpm/pnpm](https://github.com/pnpm/pnpm/tree/e992708709d2bbd1dbf26789786758b66af6ee9e/.github/workflows) | toolchain | 32 | 215/215 | — | 29/32 | 74/74 | 17/85 | 26/32 | 0 | CI, 7 inline | — | Dependabot cooldown 7d; Renovate digest-pin | wildcard | classic; rules: non_fast_forward,pull_request | 7.7 (2026-11-23) |
| [PostHog/posthog](https://github.com/PostHog/posthog/tree/91bf421c3992a75773e7b2a5194978f76b57fa22/.github/workflows) | product/company | 162 | 872/1239 | yes (337) | 121/162 | 98/339 | 422/422 | 121/162 | 4 | — | CI, config | Dependabot cooldown 7d; Renovate digest-pin age 7 days | path | rules: non_fast_forward,pull_request,required_signatures,required_status_checks,workflows | 3.9 (2026-11-30) |
| [prettier/prettier](https://github.com/prettier/prettier/tree/7af1bf8f94b0de912faa3c0962f9e3d29f78f409/.github/workflows) | framework/lib | 18 | 54/54 | — | 18/18 | 0/18 | 4/21 | 11/18 | 1 | — | CI | Renovate digest-pin | absent | classic | 6 (2026-11-30) |
| [prometheus/prometheus](https://github.com/prometheus/prometheus/tree/d1b193ef81573662daefb7d03f52f08eb9f25d11/.github/workflows) | infra | 16 | 66/66 | — | 16/16 | 24/24 | 1/39 | 2/16 | 0 | CI, 1 inline | — | Renovate age 3 days | wildcard | classic; rules: non_fast_forward | 8.8 (2026-12-11), badge, action |
| [psf/requests](https://github.com/psf/requests/tree/76dfda3dbbe33933fa68700320ad889a3b97aa6a/.github/workflows) | framework/lib | 8 | 24/24 | — | 8/8 | 8/8 | 3/13 | 0/8 | 0 | CI | — | Dependabot cooldown 7d | path | classic | 7.7 (2026-11-30) |
| [pydantic/pydantic](https://github.com/pydantic/pydantic/tree/2047a53f85db5cbbec846dbfa45e66b675a512e3/.github/workflows) | framework/lib | 10 | 3/191 | yes (180) | 9/10 | 70/70 | 3/59 | 3/10 | 2 | pre-commit, config, 27 inline | — | Dependabot cooldown 7d | absent | classic; rules: non_fast_forward,pull_request,required_status_checks | 6.8 (2026-11-30) |
| [pypa/gh-action-pypi-publish](https://github.com/pypa/gh-action-pypi-publish/tree/291acab77c1c711c0667da4695ad2f428dcf00f3/.github/workflows) | toolchain | 3 | 1/6 | — | 1/3 | 3/3 | 5/5 | 0/3 | 0 | CI, config | pre-commit | — | absent | classic; rules: non_fast_forward | 6.1 (2026-11-30) |
| [pypa/pip](https://github.com/pypa/pip/tree/5faa1930be81ae0f7fd4f77cbdd957bea13fb143/.github/workflows) | toolchain | 6 | 25/25 | — | 4/6 | 9/10 | 0/14 | 4/6 | 0 | pre-commit | — | Dependabot cooldown 7d | absent | classic | 6.3 (2026-11-30) |
| [pypa/twine](https://github.com/pypa/twine/tree/ecad921d4a44091bf01d5b9ec8833d51bfdf58eb/.github/workflows) | toolchain | 3 | 20/20 | — | 3/3 | 7/7 | 0/9 | 1/3 | 0 | — | — | Dependabot cooldown 7d | absent | classic | 7.3 (2026-11-30) |
| [pypi/warehouse](https://github.com/pypi/warehouse/tree/cdf1d771afffa87a0b465587346c517a7a5b0bf9/.github/workflows) | toolchain | 9 | 24/24 | — | 4/9 | 8/8 | 1/13 | 2/9 | 0 | CI | — | Dependabot cooldown 7d | path | classic | — |
| [python/cpython](https://github.com/python/cpython/tree/791c3d9ced59c3135a11aa716fec73eb856593ed/.github/workflows) | toolchain | 24 | 2/72 | yes (68) | 24/24 | 32/32 | 38/38 | 8/24 | 0 | pre-commit, 2 inline | pre-commit, config | Dependabot cooldown 14d | path | classic | 7.5 (2026-11-16) |
| [pytorch/pytorch](https://github.com/pytorch/pytorch/tree/8f7b4eabdf8df8d8f5751646ac91b595bda3e669/.github/workflows) | framework/lib | 162 | 378/562 | — | 105/162 | 20/88 | 81/147 | 111/162 | 2 | — | config | Dependabot (no actions) cooldown 7d | absent | rules: non_fast_forward | 6.4 (2022-10-26), action |
| [rails/rails](https://github.com/rails/rails/tree/3e703646dd35709cab11981b2623206f81c514c5/.github/workflows) | toolchain | 9 | 6/22 | — | 4/9 | 0/6 | 0/9 | 0/9 | 1 | — | — | — | other | classic; rules: non_fast_forward,pull_request,required_status_checks | 6.8 (2026-11-30) |
| [react/react](https://github.com/react/react/tree/bd1b10d8245dafb4aa78bd459ea546464fd0faa0/.github/workflows) | framework/lib | 26 | 7/205 | — | 26/26 | 1/50 | 0/68 | 10/26 | 4 | — | — | Dependabot (no actions) | absent | classic; rules: non_fast_forward,pull_request | 7.3 (2026-11-30) |
| [renovatebot/renovate](https://github.com/renovatebot/renovate/tree/b8127885a6f93088a6a848f3e41f89fc3d9d6e5b/.github/workflows) | supply chain | 21 | 91/91 | yes (0) | 20/21 | 30/30 | 16/43 | 4/21 | 2 | CI, 1 inline | CI | Renovate age 1 day | absent | classic; rules: non_fast_forward | 7.5 (2026-12-13), badge, action |
| [reviewdog/reviewdog](https://github.com/reviewdog/reviewdog/tree/00936da5b8c54cafb6225156b6129520eed353f5/.github/workflows) | supply chain | 9 | 0/64 | yes (60) | 1/9 | 24/25 | 0/25 | 0/9 | 0 | — | — | Renovate | absent | classic | 7.5 (2026-11-30) |
| [rhysd/actionlint](https://github.com/rhysd/actionlint/tree/011a6d15e749bb3f2d771eed9c7aa0e7e3e10ee7/.github/workflows) | supply chain | 6 | 0/37 | — | 1/6 | 0/12 | 0/12 | 0/6 | 0 | — | CI | Dependabot | absent | no | 3.6 (2026-11-09) |
| [ruby/ruby](https://github.com/ruby/ruby/tree/8ee476e2e303ed7b2f38827227d515de2efc6412/.github/workflows) | toolchain | 42 | 105/110 | — | 41/42 | 46/50 | 4/62 | 25/42 | 4 | CI, config | — | Dependabot | absent | classic | 7.3 (2026-12-11), action |
| [ruby/rubygems](https://github.com/ruby/rubygems/tree/a6238646db14d045aee4af1acf214b0b9ef5cba5/.github/workflows) | toolchain | 13 | 83/85 | — | 13/13 | 31/33 | 15/35 | 9/13 | 0 | CI | — | Dependabot | absent | classic | 7.4 (2025-10-14), action |
| [rust-lang/cargo](https://github.com/rust-lang/cargo/tree/c1be0eb0fd471d2d96a8fec8afa5c32d85005aff/.github/workflows) | toolchain | 5 | 27/27 | — | 5/5 | 19/19 | 0/21 | 3/5 | 0 | — | — | Renovate age 3 days,85 days | absent | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 7.4 (2026-11-09) |
| [rust-lang/crates.io](https://github.com/rust-lang/crates.io/tree/bc85daf65b52117f70b289f191c8585879f0f420/.github/workflows) | toolchain | 3 | 31/31 | — | 3/3 | 12/13 | 1/13 | 3/3 | 0 | CI, 1 inline | — | Renovate digest-pin age 24 hours | absent | rules: non_fast_forward,pull_request,required_status_checks | 6.7 (2026-11-23) |
| [rust-lang/rust](https://github.com/rust-lang/rust/tree/d86925bfe1319e9ebbc307d00853e12f38dd7103/.github/workflows) | toolchain | 3 | 10/10 | — | 1/3 | 3/6 | 1/6 | 1/3 | 0 | — | — | Renovate | absent | rules: non_fast_forward,pull_request | 7.1 (2026-11-09) |
| [rust-lang/rustup](https://github.com/rust-lang/rustup/tree/8e29d6d9ea487882146a82e3615fd4a5d244edd1/.github/workflows) | toolchain | 1 | 62/62 | — | 1/1 | 13/13 | 0/15 | 1/1 | 0 | 1 inline | — | Renovate age 3 days | absent | rules: merge_queue,non_fast_forward,pull_request,required_status_checks | 7.2 (2026-11-16) |
| [scikit-learn/scikit-learn](https://github.com/scikit-learn/scikit-learn/tree/d42ef1273969e650154eeb0239fe51b740c35e87/.github/workflows) | framework/lib | 25 | 0/79 | yes (74) | 24/25 | 5/28 | 4/38 | 7/25 | 8 | — | — | Dependabot | absent | classic; rules: pull_request | 9.4 (2026-11-23) |
| [semgrep/semgrep](https://github.com/semgrep/semgrep/tree/b4c8eefe0266a513f5e159ea8bd9ab8a9e7f8fef/.github/workflows) | supply chain | 13 | 62/62 | — | 2/13 | 0/23 | 3/30 | 1/13 | 1 | — | CI, config | — | other | classic; rules: non_fast_forward,pull_request | — |
| [sethvargo/ratchet](https://github.com/sethvargo/ratchet/tree/a7ead07a89972fef4316ad196af18f87ac77bb97/.github/workflows) | supply chain | 2 | 9/9 | — | 2/2 | 0/3 | 0/3 | 1/2 | 0 | — | — | — | absent | rules: non_fast_forward,pull_request,required_signatures,required_status_checks | — |
| [signalapp/Signal-Desktop](https://github.com/signalapp/Signal-Desktop/tree/9ba3cfacff19d30252eb1e6006315ab8040180f2/.github/workflows) | product/company | 11 | 64/68 | — | 2/11 | 4/45 | 23/30 | 4/11 | 0 | — | — | Dependabot | absent | rules: non_fast_forward | 4.9 (2026-11-23) |
| [sigstore/cosign](https://github.com/sigstore/cosign/tree/0958676c7dda55b65384b38942fa787780d22e15/.github/workflows) | supply chain | 17 | 74/77 | — | 14/17 | 22/22 | 0/23 | 1/17 | 0 | — | — | Dependabot | path | classic | 8.5 (2026-12-12), badge, action |
| [sigstore/fulcio](https://github.com/sigstore/fulcio/tree/a804507cf0b2b7fa39975465da034caf4a0d32e3/.github/workflows) | supply chain | 12 | 65/66 | — | 12/12 | 17/17 | 0/19 | 2/12 | 0 | CI, 3 inline | — | Dependabot cooldown 7d | path | classic | 8.5 (2026-12-12), badge, action |
| [sigstore/gitsign](https://github.com/sigstore/gitsign/tree/d30817ebdb8298fefb8278990920e635859a6b25/.github/workflows) | supply chain | 5 | 0/33 | yes (30) | 5/5 | 7/9 | 0/10 | 0/5 | 0 | — | — | Dependabot | other | classic | — |
| [sigstore/rekor](https://github.com/sigstore/rekor/tree/fa2be9b89697ab07acdebe032991b7cb51d37162/.github/workflows) | supply chain | 9 | 76/77 | — | 9/9 | 19/19 | 0/20 | 2/9 | 0 | CI, 4 inline | — | Dependabot cooldown 7d | path | classic | 9.2 (2026-12-13), badge |
| [sigstore/sigstore-js](https://github.com/sigstore/sigstore-js/tree/399db8cdb863d4250b2a516eac10439d0f1f43ec/.github/workflows) | supply chain | 9 | 32/32 | — | 9/9 | 1/11 | 0/13 | 1/9 | 0 | — | — | Dependabot | wildcard | classic | 8.1 (2026-12-13), action |
| [sigstore/sigstore-python](https://github.com/sigstore/sigstore-python/tree/231ce4c513ead467a4f37b1dad7158181f0e96e8/.github/workflows) | supply chain | 13 | 59/59 | — | 12/13 | 17/18 | 0/26 | 0/13 | 0 | — | — | Dependabot cooldown 7d | other | classic | 8.5 (2026-12-13), badge, action |
| [slsa-framework/slsa-github-generator](https://github.com/slsa-framework/slsa-github-generator/tree/0e6b7f6378de8afbc8b31f7f6f820efc6d186552/.github/workflows) (archived) | supply chain | 29 | 107/165 | — | 29/29 | 3/56 | 0/93 | 0/29 | 0 | — | CI | Renovate digest-pin | wildcard | classic | 6.5 (2026-12-02), action |
| [slsa-framework/slsa-verifier](https://github.com/slsa-framework/slsa-verifier/tree/a88ca0a4bc9ac1b9ab0e327f627da3df02f472d5/.github/workflows) (archived) | supply chain | 14 | 47/48 | — | 14/14 | 2/24 | 0/24 | 0/14 | 0 | — | — | Renovate digest-pin | wildcard | classic; rules: non_fast_forward,pull_request,required_status_checks | 7.2 (2026-08-28), action |
| [spotbugs/spotbugs](https://github.com/spotbugs/spotbugs/tree/19a2e2ce9f694ced7c19e8074df5d1069425b904/.github/workflows) | product/company | 5 | 14/14 | — | 5/5 | 0/2 | 4/5 | 5/5 | 1 | — | — | Renovate digest-pin | absent | classic; rules: non_fast_forward | 5.7 (2026-11-30) |
| [spring-projects/spring-boot](https://github.com/spring-projects/spring-boot/tree/cdbfc33cddc8d1809f6b8c343ce824c30aa5cb10/.github/workflows) | product/company | 15 | 39/42 | — | 15/15 | 0/17 | 0/23 | 5/15 | 0 | — | — | Dependabot | absent | rules: non_fast_forward | 6.4 (2026-11-30) |
| [stacklok/frizbee](https://github.com/stacklok/frizbee/tree/8c9258c1dd3878549ffcf7fb30739a4ee392c370/.github/workflows) | supply chain | 5 | 32/33 | — | 2/5 | 0/9 | 1/10 | 0/5 | 0 | — | — | Renovate | absent | classic | — |
| [step-security/harden-runner](https://github.com/step-security/harden-runner/tree/be3c8b5fbcba0ce759e2c9261f8ddeb46a3d2ffc/.github/workflows) | supply chain | 9 | 29/39 | — | 9/9 | 1/12 | 0/14 | 1/9 | 0 | — | — | Dependabot | absent | classic; rules: non_fast_forward,required_status_checks | 7.8 (2026-08-30), badge, action |
| [step-security/secure-repo](https://github.com/step-security/secure-repo/tree/38001ae9f4c7aea01386806951aa6db4993de79d/.github/workflows) | supply chain | 8 | 40/41 | — | 8/8 | 1/8 | 0/8 | 1/8 | 0 | — | — | Dependabot | absent | classic; rules: non_fast_forward,required_status_checks | 8.1 (2026-12-09), badge, action |
| [stripe/stripe-go](https://github.com/stripe/stripe-go/tree/0b99f5010377c2b8e029ef7ef05fede4dbee4e05/.github/workflows) | product/company | 5 | 10/12 | — | 5/5 | 9/9 | 0/10 | 1/5 | 0 | CI, config | — | — | wildcard | classic; rules: non_fast_forward | 8.3 (2026-11-09) |
| [stripe/stripe-node](https://github.com/stripe/stripe-node/tree/0383f754625a499a6500d9086830b7aca619a997/.github/workflows) | product/company | 5 | 10/12 | — | 5/5 | 7/7 | 0/8 | 1/5 | 0 | CI, config | — | — | wildcard | classic; rules: non_fast_forward | 7.2 (2026-11-09) |
| [supabase/supabase](https://github.com/supabase/supabase/tree/342e6e2af614f4b43a7347bd36d7195706cb86ef/.github/workflows) | product/company | 62 | 228/228 | — | 58/62 | 58/58 | 12/77 | 38/62 | 3 | CI, config | — | Dependabot cooldown 4,7d | other | rules: non_fast_forward,pull_request,required_status_checks | 7.1 (2026-11-23) |
| [suzuki-shunsuke/pinact](https://github.com/suzuki-shunsuke/pinact/tree/b99bb44bad60d25f3b54387ace856dfc66a3c367/.github/workflows) | supply chain | 7 | 7/12 | yes (4) | 4/7 | 2/2 | 4/4 | 1/7 | 1 | — | CI | Renovate | absent | rules: non_fast_forward,pull_request,required_signatures,required_status_checks | — |
| [sveltejs/svelte](https://github.com/sveltejs/svelte/tree/1850784b291ccca1dd7b45c17c3fb433477e5ed8/.github/workflows) | framework/lib | 4 | 17/17 | — | 4/4 | 6/7 | 5/8 | 2/4 | 0 | — | — | — | absent | classic; rules: non_fast_forward,pull_request,required_status_checks | 7.8 (2026-11-30) |
| [synacktiv/octoscan](https://github.com/synacktiv/octoscan/tree/e14a93f2a9a9527c39cc903d4eff1bb8e0459eaa/.github/workflows) | supply chain | 4 | 17/18 | — | 3/4 | 6/6 | 0/7 | 1/4 | 0 | — | — | Dependabot | absent | no | — |
| [systemd/systemd](https://github.com/systemd/systemd/tree/49633cd9b7b579c637330d007fff137d02866d78/.github/workflows) | infra | 19 | 47/53 | — | 18/19 | 14/14 | 3/21 | 11/19 | 9 | — | CI | Dependabot cooldown 7d | path | rules: non_fast_forward | 8.3 (2026-12-13), badge, action |
| [tailscale/tailscale](https://github.com/tailscale/tailscale/tree/d901013859d26af2d9c08e1e8622b35216499700/.github/workflows) | infra | 26 | 125/125 | — | 6/26 | 5/45 | 30/52 | 15/26 | 0 | CI, 6 inline | — | Dependabot | other | classic | 7.8 (2026-11-16) |
| [tj-actions/changed-files](https://github.com/tj-actions/changed-files/tree/1254cca6ac8b9c3047ba83a11b20c9dd8d9b0572/.github/workflows) | supply chain | 10 | 80/80 | — | 10/10 | 2/38 | 0/39 | 0/10 | 0 | — | — | Dependabot | absent | classic; rules | 6.2 (2026-10-19) |
| [tokio-rs/tokio](https://github.com/tokio-rs/tokio/tree/c0187b1b035d88c25f42d1fc3e60011791ad8196/.github/workflows) | product/company | 7 | 0/183 | — | 6/7 | 0/54 | 1/56 | 5/7 | 1 | — | — | Dependabot | absent | classic | 6.7 (2026-11-16) |
| [trufflesecurity/trufflehog](https://github.com/trufflesecurity/trufflehog/tree/0818c00ed22b805bce45df7fb0d8b9c775c6f75e/.github/workflows) | supply chain | 10 | 52/52 | — | 4/10 | 1/15 | 2/16 | 0/10 | 0 | — | pre-commit | Renovate | wildcard | rules: non_fast_forward,pull_request | 7.7 (2026-12-07) |
| [ultralytics/ultralytics](https://github.com/ultralytics/ultralytics/tree/36a78cac0217f4a7fe97b856bbc44c8f31a6a67e/.github/workflows) | framework/lib | 12 | 0/81 | — | 11/12 | 1/20 | 11/29 | 5/12 | 1 | — | — | Dependabot | absent | classic; rules: non_fast_forward,pull_request,workflows | — |
| [vercel/next.js](https://github.com/vercel/next.js/tree/b0abec7d331dc3bd8de1f705e87b843cf161bd2d/.github/workflows) | framework/lib | 31 | 142/143 | — | 18/31 | 36/36 | 8/57 | 11/31 | 1 | — | — | — | other | rules: non_fast_forward,pull_request,required_signatures,required_status_checks | 6.2 (2026-11-30) |
| [vitejs/vite](https://github.com/vitejs/vite/tree/b021d811b97b565993924d8711a1162926ad4d52/.github/workflows) | framework/lib | 13 | 33/33 | — | 7/13 | 10/10 | 2/20 | 3/13 | 2 | CI, config, 4 inline | — | Renovate age 1440 minutes | absent | rules: non_fast_forward,pull_request,required_status_checks | 6.8 (2026-11-23) |
| [vuejs/core](https://github.com/vuejs/core/tree/c38f697f17840716c2ce6cdaba26ed7853b1c1e3/.github/workflows) | framework/lib | 9 | 42/42 | — | 8/9 | 9/9 | 0/12 | 3/9 | 1 | — | — | Renovate age 24 hours | absent | rules: non_fast_forward | 6.2 (2026-11-30) |
| [webpack/webpack](https://github.com/webpack/webpack/tree/4c34511dbad39b8d4d3b5ea8838df17bf16475cb/.github/workflows) | framework/lib | 20 | 117/117 | — | 20/20 | 14/29 | 31/33 | 17/20 | 2 | 1 inline | — | Dependabot | absent | classic; rules: non_fast_forward,pull_request | 7 (2026-12-13), badge, action |
| [withastro/astro](https://github.com/withastro/astro/tree/131575e703d4a4b911e569453babbde7529533a9/.github/workflows) | framework/lib | 24 | 79/79 | — | 15/24 | 7/26 | 14/30 | 10/24 | 4 | CI | — | Renovate digest-pin age 3 days | absent | classic | — |
| [wolfi-dev/os](https://github.com/wolfi-dev/os/tree/44b61cd9d5d99785dc3e792ec9819ea3b36bd147) | supply chain | 0 | — | — | — | — | — | — | — | — | — | — | absent | classic; rules: non_fast_forward,pull_request | — |
| [yarnpkg/berry](https://github.com/yarnpkg/berry/tree/7309bb2aefa771b33b408ce18f44e0da8e5e14e6/.github/workflows) | toolchain | 34 | 1/48 | — | 0/34 | 0/36 | 0/39 | 2/34 | 0 | — | — | — | path | classic | 3.5 (2026-11-30) |
| [zizmorcore/zizmor](https://github.com/zizmorcore/zizmor/tree/fb30559526a890347e6505fa30fe01ed155c6c77/.github/workflows) | supply chain | 11 | 1/66 | yes (52) | 11/11 | 22/22 | 0/27 | 3/11 | 0 | CI | — | Dependabot cooldown 7d | absent | rules: code_scanning,non_fast_forward,required_status_checks | — |
| [zizmorcore/zizmor-action](https://github.com/zizmorcore/zizmor-action/tree/3fad594c7b9a736b2a222eb753c7167a64c6b04b/.github/workflows) | supply chain | 4 | 5/5 | — | 4/4 | 2/2 | 0/19 | 0/4 | 0 | CI | — | Dependabot cooldown 7d | absent | rules: non_fast_forward,pull_request,required_status_checks | — |
