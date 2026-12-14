# Recurring checks

Checks and practices that recur across the surveyed repositories and the published guidance, with who runs each one. Snapshot basis and method: [README.md](README.md).

- **Who runs it** gives counts from the 150 repositories in [repos.md](repos.md), with named examples.
- **Stated by** gives the IDs of the sources in [practitioners.md](practitioners.md) that state the practice. "none" means no source in that file states it.
- A practice counts as recurring when at least two repositories or two sources show it.

## Lint and format

| # | Practice | Who runs it | Stated by |
| ---: | --- | --- | --- |
| 1 | **Format check in CI.** `terraform fmt -check` or `tofu fmt -check`, often with `-recursive`. | 128 of 150 repositories: all 56 terraform-aws-modules (pre-commit), 24 terraform-google-modules (CFT `test_lint.sh`), all 20 AVM repositories (shared workflow), 16 org, 6 vendor and 6 OpenTofu repositories. | HC1, GCP1, CP1, AWS3, MS1, MS2, SP1, PCT1 |
| 2 | **`validate` in CI**, usually after `init -backend=false`. | 117 of 150. | HC1, AWS3, MS1, MS2, GCP4, SP1, PCT1 |
| 3 | **TFLint in CI.** | 118 of 150. All 56 terraform-aws-modules pass the same 13 `--only` rules; AVM uses a shared config with `terraform_module_version` `exact = true`; CFT sets `disabled_by_default = true` and enables 11 rules. | HC1, AWS1, AWS2, AWS3, CP1, GDS1, SP1, PCT1 |
| 4 | **A cloud TFLint ruleset.** | Repository config files declare azurerm in 7 repositories, aws in 6, google in 1. | CP1 (aws plugin), AWS2 (AWS ruleset) |
| 5 | **Descriptions and types on every variable and output**, enforced with `terraform_documented_variables`, `terraform_documented_outputs`, `terraform_typed_variables`. | Explicitly enabled in 62 to 63 repositories, mostly terraform-aws-modules; CFT enables all three; AVM example configs turn them off. | HC10, AVM1 (TFNFR17, TFNFR18) |
| 6 | **Naming convention check** (`terraform_naming_convention`). | Explicitly enabled in 64 repositories. cloud-foundation-fabric sets `snake_case` with custom formats. | AVM1 (TFNFR4) |
| 7 | **Generated module docs** with terraform-docs, checked in CI or by a hook. | 116 of 150. | GCP1, AWS3, AVM1 (TFNFR2), PCT1 |
| 8 | **Pre-commit hooks for Terraform** (pre-commit-terraform), also run in CI. | 62 repositories run pre-commit-terraform in CI; all 56 terraform-aws-modules. | CP1, AWS3, SP1, PCT1 |

## Lockfiles and pinning

| # | Practice | Who runs it | Stated by |
| ---: | --- | --- | --- |
| 9 | **Commit `.terraform.lock.hcl` for root configurations.** | 24 repositories commit at least one (281 files); 17 of the 24 repositories with a backend block. Most are org and OpenTofu repositories: kubernetes/k8s.io, rust-lang/simpleinfra (96 files), ministryofjustice/cloud-platform-infrastructure, cisagov/cool-accounts, pytorch/ci-infra. | HC1, HC4, TOFU1, AWS1, GCP3, CP1 |
| 10 | **Ignore the lockfile in reusable modules.** | 120 repositories list it in `.gitignore`, including all 56 terraform-aws-modules and all 20 AVM repositories ("# Ignore the lock file, as this is a module"). | none |
| 11 | **Read-only lockfile in CI** (`init -lockfile=readonly`). | 1 repository: github-aws-runners/terraform-aws-github-runner. | AWS1 |
| 12 | **Lockfile checksums for every platform** (`providers lock -platform`, or OpenTofu 1.12 and later by default). | No CI step runs `providers lock`. cisagov/cool-accounts has the `terraform_providers_lock` pre-commit hook. | AWS1, PCT1 |
| 13 | **Lower-bound provider constraints in reusable modules.** | In module files, `>=`-only is the dominant style in 67 repositories; `~>` in 32, bounded ranges in 27, exact in 10. | HC2, HC3, GCP2, CP1 |
| 14 | **`~>` or exact provider constraints in root configurations.** | In deployment roots, `~>` is dominant in 16 repositories and exact in 8. 1,044 of the root `~>` entries have two parts (`~> 5.0`). | HC2, HC3, GCP3 (`~> 4.0.0`), CP1 (exact pins through the lockfile) |
| 15 | **A version constraint on every provider** (`terraform_required_providers`). | Explicitly enabled in 62 repositories. 117 module-file entries and 27 root entries still have no `version`. | HC3, AWS1, AVM1 (TFFR3, TFNFR26) |
| 16 | **`required_version` with a lower bound.** | 1,747 lower-bound entries against 591 `~>`, 187 ranges and 19 exact. 10 repositories declare none. | HC2, CP1 ("Always use `>=`"), TBP1 |
| 17 | **Pinned module sources**: exact registry version, git commit SHA or tag (`terraform_module_pinned_source`, `terraform_module_version`, Checkov `CKV_TF_1`/`CKV_TF_2`). | In deployment roots: registry exact 471, git SHA 464, git tag 124, registry `~>` 104. `terraform_module_pinned_source` explicitly enabled in 61 repositories; AVM requires exact module versions. 4 repositories use a git source without `ref`. | HC1, HC8, GCP2, AWS3, CP1, SL1, SP1 |
| 18 | **Automated update pull requests** for providers and modules. | 67 repositories: 39 with a Renovate config, 28 with a Dependabot `terraform` entry. | AWS1, GCP6, RN1, DB1 |
| 19 | **Pinned engine version** in CI inputs or a version file. | 33 repositories pin it in CI variables or action inputs; version files: `.terraform-version` 6, `.tool-versions` 4, `mise.toml` 2. | GDS1 (tfenv), CP1 |
| 20 | **CI actions pinned to a commit SHA.** | 48 of 141 repositories with workflows pin every action; 3,013 of 4,211 `uses:` refs are SHAs. | none |

## Tests

| # | Practice | Who runs it | Stated by |
| ---: | --- | --- | --- |
| 21 | **Module tests with `terraform test` or `tofu test`.** | 26 repositories have `.tftest.hcl` files; 22 run them in CI (20 AVM through the shared workflow, plus rust-lang/simpleinfra and OvertureMaps/terraform-aws-overture-tiles). AVM's convention step "requires a tests/unit/*.tftest.hcl fixture". | HC1, HC5, HC6, TOFU2, AWS3, AWS5, AVM1 (SNFR4, TFNFR5), AVM3 |
| 22 | **Mock providers for unit tests.** | 24 of the 26 test repositories use `mock_provider`; chainguard-dev/terraform-infra-common in 117 of 122 test files. | HC5, HC6, TOFU2, TOFU5 |
| 23 | **Integration tests that deploy real resources, then destroy them** (Terratest, CFT blueprint test). | 26 repositories: 19 terraform-google-modules, 5 org, 2 vendor. | TT1, TT2, TT3, GCP4, MS1, AVM1 (SNFR2), TW2 |
| 24 | **Idempotency check after apply**: `plan -detailed-exitcode` must show no changes. | 12 AVM repositories in their `e2e-testexamples` action: apply, plan, fail if the plan code is not 0, destroy ([avm-res-web-site action.yml:21-44](https://github.com/Azure/terraform-azurerm-avm-res-web-site/blob/398d924abefe32bff2af869d054c596b2ec42c34/.github/actions/e2e-testexamples/action.yml#L21-L44)). | none |
| 25 | **Test on the minimum and maximum supported Terraform versions.** | All 56 terraform-aws-modules ("Min TF pre-commit" and "Max TF pre-commit" jobs). | CP1 ("we want to be able to test the modules with future versions to find out") |

## Security and policy

| # | Practice | Who runs it | Stated by |
| ---: | --- | --- | --- |
| 26 | **IaC security scanner in CI** (Checkov, Trivy, tfsec, KICS). | 9 of 150: Checkov 6, tfsec 2, Trivy 1, KICS 1. | AWS2, AWS3, AWS6, GDS1, TW1, SP1; BR1 on its limits |
| 27 | **Inline suppressions with a written reason.** | `checkov:skip`: 2,964 of 3,490 lines carry `ID:reason`. `tflint-ignore`: none of 316 carry a same-line reason; 44 have a comment line above. Trivy's `exp:` expiry date is available. | BR1 ("Suppression comments are a permanent, silent liability."); TFLint docs ([tools.md](tools.md#tflint-v0660)) |
| 28 | **Policy as code on the plan** (conftest/OPA, Sentinel, Terraform Policy). | 25 repositories run conftest or OPA; the 20 AVM repositories run it on `terraform show -json` of each example; fork pull requests skip it. Sentinel: 0. | HC1, HC11, MS3, SP1, AT1, TOFU6 |
| 29 | **Keep secrets out of code and state**; encrypt state. | Not counted in the survey. OpenTofu has built-in state encryption since 1.7.0. | HC12, GCP5, GCP7, AWS2, AWS7, TOFU3, TOFU4 |
| 30 | **Plan on the pull request, apply after merge, environment by environment.** | Not counted in the survey. | SL1, AT1 |
| 31 | **Scheduled drift detection** with `plan -detailed-exitcode`. | Not counted. No workflow in the 150 repositories has both a `schedule:` trigger and `-detailed-exitcode`. | AWS2, AWS7 |
| 32 | **Remote state with locking.** | 24 repositories have a backend block outside examples and tests; locking was not counted. | AWS4, SL1, SP1 |
