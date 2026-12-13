# Terraform and OpenTofu atlas

How public projects and companies lint, test, pin and secure Terraform and OpenTofu code: the engine commands and tools they run, how they configure TFLint and scanners, whether they commit lockfiles, how they constrain provider and module versions, how they test modules, and what vendor and community guidance says about each.

## Snapshot

- Date: 2026-12-13, for repository default branches, release tags and fetched web pages.
- Reference versions: Terraform v1.17.3, OpenTofu v1.13.11, TFLint v0.66.0 with tflint-ruleset-terraform v0.17.0, Trivy v0.77.0, Checkov 3.4.14, conftest v0.71.1, terraform-docs v0.25.1. The full list is in [tools.md](tools.md#reference-versions).

## Numbers

| Count | What was counted |
| ---: | --- |
| 150 | Repositories analysed, in six groups: 56 terraform-aws-modules, 25 terraform-google-modules, 20 Azure Verified Modules, 11 cloud-vendor, 22 company and public-body, 16 OpenTofu users. 151 were selected; one had no `.tf` files. |
| 128 | Repositories that run a format check in CI. 118 run TFLint, 117 run `validate`, 116 run terraform-docs. |
| 9 | Repositories that run an IaC security scanner (Checkov, tfsec, Trivy or KICS) on Terraform in CI. |
| 24 | Repositories that commit at least one `.terraform.lock.hcl`. 120 list it in `.gitignore`. |
| 26 | Repositories with `.tftest.hcl` files; 24 use `mock_provider`, 22 run tests in CI. 26 run Terratest or CFT blueprint tests. |
| 25 | Repositories that run conftest or OPA; 20 of them are AVM. |
| 316 | `tflint-ignore` annotations, in 29 repositories. None has a reason on the same line. |
| 3,490 | `checkov:skip` lines, in 9 repositories; 2,964 carry a reason. |
| 20 | Rules in tflint-ruleset-terraform v0.17.0; 13 in its `recommended` preset. |
| 54 | Practitioner sources: vendor docs, project docs, company posts, tool docs and the Thoughtworks Radar. |
| 32 | Recurring practices, each tagged with who runs it and which sources state it. |

## Files

| File | Contents |
| --- | --- |
| [tools.md](tools.md) | Terraform and OpenTofu commands, TFLint and its rulesets, Trivy, Checkov, conftest/OPA, terraform-docs, pre-commit-terraform, deprecated scanners; suppression syntax, offline use and release signing; an overlap table and a Terraform vs OpenTofu table. |
| [repos.md](repos.md) | The 150 repositories: selection, detection method, aggregates, TFLint configs and disabled rules with reasons, inline suppressions, lockfiles, version constraints, tests, engine, and a per-repository table. |
| [practitioners.md](practitioners.md) | Vendor docs, project docs, company engineering posts and tutorials, each with URL, date, author or org, and the practice it states. |
| [recurring-checks.md](recurring-checks.md) | Practices that recur across the repositories and the sources, with who runs each and which sources state it. |

## Method

- **Repositories.** Read with `gh api` for metadata and the default-branch commit SHA, then as a tarball of that commit. Every repository link is pinned to that SHA. The selection rules are in [repos.md](repos.md#selection).
- **Detection.** CI files (GitHub workflows, composite actions, Makefiles, `*.mk`, Taskfiles, Cloud Build files, Jenkinsfiles and the shell scripts they call) were searched for tool names. Reusable workflows and scripts kept in other repositories were read at the ref the caller pins and attributed to each caller.
- **HCL.** `required_providers`, `required_version`, `module` sources, `backend` blocks, TFLint configs and suppression comments were read with regular expressions, not a full HCL parser.
- **Tools.** Facts come from each tool's source and docs at the release tag in [tools.md](tools.md#reference-versions), cited by file and line. Release dates, licenses and archive state come from the GitHub API.
- **Practitioner sources.** Fetched as text with a headless browser on 2026-12-13. Quotes are verbatim from that fetch.

## Coverage limits

- CI outside the repository is invisible unless a reusable workflow names it. Kubernetes runs Prow; jenkins-infra/azure calls a shared Jenkins library. 4 repositories have no CI files.
- The AVM shared workflow runs the `avm` PowerShell tool. Its steps were read from the tool's docs and scripts at d611540, not from a run log. 3 AVM repositories call an older ref (9eda3ab) of the same workflow.
- "Implied" engine attribution (85 repositories) rests on tools that default to Terraform, such as pre-commit-terraform hooks. A repository can use OpenTofu without saying so.
- Regex parsing misses constraints built from variables and HCL written in unusual layouts. Counts are of literal text.
- The OpenTofu group came from GitHub code search, whose rate limit capped the number of searches.
- Practitioner coverage: no talk from the HashiCorp annual conference or OpenTofu Day with a written page was found. Several pages did not load; they are listed in [practitioners.md](practitioners.md#pages-that-did-not-load). Company sources are limited to what companies publish.
- The survey reads configuration, not behaviour. A tool that is configured but fails open, or a check skipped by a CI condition, still counts as run.
