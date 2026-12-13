# Repositories

A survey of 150 public Terraform and OpenTofu repositories: which tools their CI runs, how they configure TFLint, whether they commit the lockfile, how they pin providers and modules, and whether they use `terraform test`. Snapshot basis and method: [README.md](README.md).

Each repository was read as a tarball of its default branch at the commit linked in the [per-repository table](#per-repository-table), taken on 2026-12-13. Every count below comes from those trees.

## Selection

151 repositories were selected in six groups on 2026-12-13. One was dropped, so 150 were analysed.

| Group | Label | Repos | How chosen |
| --- | --- | ---: | --- |
| terraform-aws-modules | aws-mod | 56 | Every repository in the GitHub org whose name starts with `terraform-aws-`, not archived, not a fork. |
| terraform-google-modules | google-mod | 25 | The 25 most-starred repositories in the org, not archived, not forks. |
| Azure Verified Modules | avm | 20 | The 20 most-starred results of the repository search `org:Azure terraform-azurerm-avm in:name archived:false fork:false`. |
| Cloud vendors | vendor | 11 | Hand-picked from aws-ia, awslabs, GoogleCloudPlatform, hashicorp-education, oracle-terraform-modules, oracle-quickstart and terraform-ibm-modules. |
| Companies, governments and OSS projects | org | 22 | Hand-picked public repositories that hold an organization's own infrastructure or shared modules: Kubernetes, UK Ministry of Justice, GOV.UK, Canadian Digital Service, CISA, DfE, Camptocamp, The National Archives, Truss, Cloud Posse, Rust, PyPI, Jenkins, NixOS, Chainguard, Mozilla. 23 were selected; sigstore/scaffolding was dropped because it has no `.tf` files. |
| OpenTofu users | tofu | 16 | Found with the code searches `registry.opentofu.org filename:.terraform.lock.hcl` and `opentofu/setup-opentofu path:.github/workflows`, then hand-picked for recent pushes. |

- The 150 repositories hold 141 with GitHub Actions workflows.
- Pushes range from 2024-07-11 (hashicorp-education/learn-terraform-test) to 2026-12-13. 146 were pushed in 2026.
- NixOS/nixos-org-configurations now resolves to NixOS/infra, and oracle-quickstart/oci-landing-zones to oci-landing-zones/oracle-enterprise-landingzone. The tables use the new names.

## How tools were detected

- **Run in CI** means the tool's name appears as a command or action in a GitHub workflow, a composite action, a Makefile, `*.mk`, a Taskfile, a Cloud Build file, a Jenkinsfile, or a shell script those files call. A hook in `.pre-commit-config.yaml` counts when CI runs pre-commit.
- **Shared CI** marks tools that run in a reusable workflow or script kept outside the repository. Those files were read at the pinned ref and attributed to each caller:

| Shared CI | Callers | File read |
| --- | ---: | --- |
| CFT | 24 | The `lint` workflow runs [test_lint.sh](https://github.com/GoogleCloudPlatform/cloud-foundation-toolkit/blob/e9740ccdfc297de0705766c0ba41cd684ed948fd/infra/build/developer-tools/build/scripts/test_lint.sh) in the CFT developer-tools container with `docker run` |
| AVM | 20 | [terraform-module.yml](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/.github/workflows/terraform-module.yml) (17 callers pin d611540, 3 pin 9eda3ab), which runs the `avm` PowerShell tool ([Invoke-AvmPrCheck](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/docs/reference/Invoke-AvmPrCheck.md)) |
| Cloud Posse | 4 | cloudposse/.github `shared-terraform-module.yml` (default branch) |
| MoJ | 2 | ministryofjustice/modernisation-platform-github-actions `reusable-code-quality.yml` at e871a07 |
| IBM | 2 | terraform-ibm-modules/common-pipeline-assets `common-terraform-module-ci-v2.yml` at v1.24.22 |
| TNA | 1 | nationalarchives/tdr-github-actions `terraform_check.yml` |
| Truss | 1 | trussworks/shared-actions `validate-tf.yml` |

- AVM's PR check runs these steps in order: "metadata -> initialize -> validate -> sync (Terraform only) -> format -> transform -> docs -> lint -> check policy -> check convention." ([Invoke-AvmPrCheck.md:7-9](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/docs/reference/Invoke-AvmPrCheck.md#L7-L9)). Pull requests from forks run it with `-ExcludeSteps 'check policy'` ([terraform-module.yml:284](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/.github/workflows/terraform-module.yml#L284)).
- HCL was read with regular expressions, not a full parser. Constraints built from variables are counted as non-literal and left out of the style counts.
- **Engine** is `opentofu` when CI calls `tofu` or `setup-opentofu`, or the lockfile uses `registry.opentofu.org`; `terraform` when CI calls `terraform` or `setup-terraform`; `both` when both appear. "Implied" means the only evidence is a tool that runs Terraform by default, such as pre-commit-terraform hooks or the CFT image. `unknown` means no evidence.

## Tools run in CI

| Tool | aws-mod (56) | google-mod (25) | avm (20) | vendor (11) | org (22) | tofu (16) | Total (150) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| `fmt` check | 56 | 24 | 20 | 6 | 16 | 6 | 128 |
| TFLint | 56 | 24 | 20 | 6 | 8 | 4 | 118 |
| `validate` | 56 | 24 | 20 | 7 | 4 | 6 | 117 |
| terraform-docs | 56 | 24 | 20 | 4 | 11 | 1 | 116 |
| pre-commit-terraform | 56 | 0 | 0 | 4 | 2 | 0 | 62 |
| Terratest or CFT blueprint test | 0 | 19 | 0 | 2 | 5 | 0 | 26 |
| conftest / OPA | 0 | 0 | 20 | 0 | 3 | 2 | 25 |
| `terraform test` / `tofu test` | 0 | 0 | 20 | 0 | 1 | 1 | 22 |
| Checkov | 0 | 0 | 0 | 0 | 4 | 2 | 6 |
| tfsec | 0 | 0 | 0 | 1 | 1 | 0 | 2 |
| Trivy (`config` on Terraform) | 0 | 0 | 0 | 0 | 0 | 1 | 1 |
| KICS | 0 | 0 | 0 | 0 | 0 | 1 | 1 |
| Terrascan, Sentinel, Infracost | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

- Of the 128 `fmt` runs, 78 are in the repository's own CI and 50 in shared CI.
- 9 repositories run any IaC security scanner (Checkov, tfsec, Trivy or KICS) on Terraform: SUSE/qe-sap-deployment (KICS), awslabs/data-on-eks (tfsec), cds-snc/forms-terraform and cds-snc/notification-terraform (Checkov), mbta/terraform-keycloak-sso (Checkov), ministryofjustice/cloud-platform-infrastructure (tfsec), ministryofjustice/modernisation-platform and modernisation-platform-environments (Checkov through MegaLinter in the shared MoJ workflow), pytorch/ci-infra (Checkov and Trivy).
- hotosm/k8s-infra and wmde/wbaas-deploy run Trivy on other targets, not on Terraform. ministryofjustice/modernisation-platform-environments and chainguard-dev/terraform-infra-common have a Trivy or Checkov config file that no CI step was found to use.
- conftest / OPA outside AVM: SUSE/qe-sap-deployment, cds-snc/notification-terraform, ministryofjustice/modernisation-platform, ministryofjustice/modernisation-platform-environments, pytorch/ci-infra.
- terraform-aws-modules run pre-commit twice in CI, on the minimum and the maximum supported Terraform version ("Min TF pre-commit" and "Max TF pre-commit", for example [terraform-aws-vpc pre-commit.yml](https://github.com/terraform-aws-modules/terraform-aws-vpc/blob/de96717ffa9ef9315ea14687055c0d53f85db5c6/.github/workflows/pre-commit.yml#L28-L98)).

### Dependency update bots

| Config | Repos |
| --- | ---: |
| Renovate config file | 39 |
| Dependabot with the `terraform` ecosystem | 28 |
| Either | 67 |

## TFLint configuration

- 17 repositories have a `.tflint.hcl` file. 66 pass rule arguments to TFLint on the command line or through pre-commit hook `args`.
- No repository config file sets `disabled_by_default`. 4 config files set `preset = "recommended"`.
- Plugins declared in repository config files, by repositories: azurerm 7, aws 6, terraform 4, google 1. Versions seen: azurerm 0.23.0 and 0.26.0; aws 0.21.1, 0.30.0, 0.38.0, 0.40.0, 0.44.0; google 0.30.0.

### terraform-aws-modules: one rule list in 56 repositories

All 56 run the `terraform_tflint` hook of pre-commit-terraform with the same 13 `--only` rules, for example [terraform-aws-vpc .pre-commit-config.yaml:10-24](https://github.com/terraform-aws-modules/terraform-aws-vpc/blob/de96717ffa9ef9315ea14687055c0d53f85db5c6/.pre-commit-config.yaml#L10-L24): `terraform_deprecated_interpolation`, `terraform_deprecated_index`, `terraform_unused_declarations`, `terraform_comment_syntax`, `terraform_documented_outputs`, `terraform_documented_variables`, `terraform_typed_variables`, `terraform_module_pinned_source`, `terraform_naming_convention`, `terraform_required_version`, `terraform_required_providers`, `terraform_standard_module_structure`, `terraform_workspace_remote`.

- Compared with the `recommended` preset, the list adds 5 rules (`comment_syntax`, `documented_outputs`, `documented_variables`, `naming_convention`, `standard_module_structure`) and leaves out 5 (`deprecated_lookup`, `empty_list_equality`, `json_syntax`, `map_duplicate_keys`, `module_version`).
- The same file runs `terraform_docs` with `--args=--lockfile=false` (line 9).

### Shared configs

| Config | Plugins | Rules |
| --- | --- | --- |
| AVM [avm.tflint.hcl](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/src/Avm.Authoring/Resources/tflint/avm.tflint.hcl) (139 lines, 28 rule blocks) | `terraform` 0.17.0; `avm` 1.5.0 from Azure/tflint-ruleset-avm with `signature = "attestation"` (lines 1-12) | `terraform_module_version` with `exact = true` (lines 46-49). Disabled: `terraform_standard_module_structure` (line 63), `avm_provider_modtm_version_constraint` (line 83). |
| AVM [avm.tflint_module.hcl](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/src/Avm.Authoring/Resources/tflint/avm.tflint_module.hcl) (30 rule blocks) | same | Also disables `avm_output_resource_id_required` (line 142). |
| AVM [avm.tflint_example.hcl](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/src/Avm.Authoring/Resources/tflint/avm.tflint_example.hcl) (47 rule blocks) | same | Disables `terraform_documented_outputs`, `terraform_documented_variables`, `terraform_standard_module_structure`, `terraform_typed_variables` (lines 30-67) and 26 `avm_*` rules. |
| CFT [.tflint.module.hcl](https://github.com/GoogleCloudPlatform/cloud-foundation-toolkit/blob/e9740ccdfc297de0705766c0ba41cd684ed948fd/infra/build/developer-tools/build/home/.tflint.module.hcl) | `terraform`; `blueprint` | `disabled_by_default = true` (line 3), then enables 11 terraform rules: `deprecated_index`, `deprecated_interpolation`, `empty_list_equality`, `module_pinned_source`, `module_version`, `unused_declarations`, `documented_outputs`, `documented_variables`, `required_providers`, `required_version`, `typed_variables`; and `terraform_required_version_range` from the blueprint plugin (line 67). |

- 8 AVM repositories also have their own `.tflint.hcl` declaring the azurerm plugin (one of them only under `examples/`) or a `.tflint.override.hcl`.

### Rules turned off in repository configs, with stated reasons

| Repo | File:line | Rule | Comment above the block |
| --- | --- | --- | --- |
| aws-ia/terraform-aws-vpc | [.tflint.hcl:69](https://github.com/aws-ia/terraform-aws-vpc/blob/afe3b07d98fc9b1d22564eb6218fb5ef94c890a5/.tflint.hcl#L69) | `aws_route_not_specified_target` | "# seems to be a bug when a resource is not created" |
| aws-ia/terraform-aws-vpc | .tflint.hcl:73 | `aws_route_specified_multiple_targets` | none |
| ministryofjustice/modernisation-platform-environments | [terraform/environments/xhibit-portal/.tflint.hcl:3](https://github.com/ministryofjustice/modernisation-platform-environments/blob/c81619535bf2eeb663d87ce06753cde72c24a3cd/terraform/environments/xhibit-portal/.tflint.hcl#L3) | `terraform_module_pinned_source` | "# 2025-04-15: add failed checks to exclude list to pass the pipeline tests." and "# Disable rule: Unpinned module sources" |
| same | :8 | `terraform_deprecated_interpolation` | "# Disable rule: Deprecated interpolation-only expressions" |
| same | :13 | `terraform_required_providers` | "# Disable rule: Missing required provider version constraints" |
| GoogleCloudPlatform/cloud-foundation-fabric | [.tflint.hcl:6-12](https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/blob/2629b04901becfdecbea623fba0d9a6511fb9b8b/.tflint.hcl#L6-L12) | `terraform_required_providers`, `terraform_required_version` | none |
| Azure/terraform-azurerm-avm-ptn-alz | .tflint.override.hcl:1 | `avm_output_resource_id_required` | none |

- cloud-foundation-fabric sets `terraform_naming_convention` to `snake_case`, with custom formats `private_snake` for locals and `kebab` for modules (.tflint.hcl:14-35).
- Most explicitly enabled rules across config files and CLI args, by repositories: `terraform_naming_convention` 64, `terraform_documented_variables` 63, `terraform_required_version` 62, `terraform_required_providers` 62, `terraform_documented_outputs` 62, `terraform_typed_variables` 62, `terraform_comment_syntax` 62.

## Inline suppressions

Lines with a suppression comment in `*.tf`, `*.tofu`, `*.hcl` and `*.tf.json` files.

| Comment | Lines | Repos |
| --- | ---: | ---: |
| `checkov:skip` | 3,490 | 9 |
| `tflint-ignore` / `tflint-ignore-file` | 316 | 29 |
| `tfsec:ignore` | 306 | 9 |
| `trivy:ignore` | 85 | 2 |
| `bridgecrew:skip` | 8 | 3 |

- `checkov:skip` is concentrated in two repositories: ministryofjustice/modernisation-platform-environments (2,795 lines) and ministryofjustice/modernisation-platform (522). 2,964 of the 3,490 lines carry text after the check ID, the form `checkov:skip=ID:reason`. Example: "#checkov:skip=CKV_AWS_111:for testing only" (cds-snc/notification-terraform `aws/performance-test/cloudwatch_event_role.tf:16`).
- `tfsec:ignore` comments appear in 9 repositories; 1 of them (awslabs/data-on-eks) runs tfsec. Trivy reads `tfsec:ignore` comments too ([tools.md](tools.md#trivy-v0770-trivy-config)).

### `tflint-ignore`

- 316 annotations in 29 repositories; 12 are `tflint-ignore-file`. None has a reason after the rule list on the same line. 44 have a comment line directly above that is not itself an annotation.
- Repositories with the most: terraform-ibm-modules/terraform-ibm-landing-zone 50, Azure/terraform-azurerm-avm-res-compute-virtualmachine 47, ministryofjustice/modernisation-platform-environments 40, terraform-aws-modules/terraform-aws-ecs 31, Azure/terraform-azurerm-avm-ptn-aiml-ai-foundry 27. 17 of the 29 are AVM repositories.

| Rule named in the annotation | Annotations |
| --- | ---: |
| `terraform_unused_required_providers` | 98 |
| `terraform_unused_declarations` | 73 |
| `terraform_naming_convention` | 49 |
| `terraform_variable_separate` | 44 |
| `terraform_required_providers` | 28 |
| `terraform_output_separate` | 26 |
| `terraform_module_provider_declaration` | 22 |
| `terraform_standard_module_structure` | 22 |
| `terraform_required_version` | 11 |
| `terraform_typed_variables` | 8 |

`terraform_variable_separate`, `terraform_output_separate` and `terraform_module_provider_declaration` are not in tflint-ruleset-terraform v0.17.0; they come from other plugins.

Reasons written on the line above, verbatim:

- "# This is ignored as it provides a convenient IAM policy document for test ElasticSearch clusters" (ministryofjustice/cloud-platform-infrastructure `terraform/global-resources/elasticsearch.tf:246`).
- "# Compatibility-only interface; implementation is tracked in issue #284." (Azure/terraform-azurerm-avm-res-network-applicationgateway `variables.tf:132`).
- "# TODO - remove at next breaking change" (terraform-aws-modules/terraform-aws-lambda `variables.tf:204`).

## Lockfiles

- 24 of 150 repositories commit at least one `.terraform.lock.hcl`, 281 files in all. By group: org 10, tofu 13, vendor 1, aws-mod 0, google-mod 0, avm 0.
- 120 list `.terraform.lock.hcl` in `.gitignore`: aws-mod 56, google-mod 22, avm 20, vendor 10, org 7, tofu 5. The AVM `.gitignore` says "# Ignore the lock file, as this is a module" ([avm-res-keyvault-vault .gitignore:36](https://github.com/Azure/terraform-azurerm-avm-res-keyvault-vault/blob/46009945834eeaad9beaf167f1f2cb35aaffc6ad/.gitignore#L36)).
- 4 both list it in `.gitignore` and commit it: github-aws-runners/terraform-aws-github-runner, kubernetes/k8s.io, mbta/terraform-keycloak-sso, pytorch/ci-infra.
- Provider hosts in committed lockfiles, by repositories: `registry.terraform.io` 13, `registry.opentofu.org` 12.
- No CI step runs `terraform providers lock` or `tofu providers lock`.
- 24 repositories have a `backend` or `cloud` block outside example and test directories. 17 of them commit at least one lockfile. Of the 7 that commit none, 3 list it in `.gitignore`: ministryofjustice/modernisation-platform, terraform-google-modules/terraform-docs-samples, terraform-google-modules/terraform-example-foundation.

## Version constraints

Classes: `exact` is a bare or `=` version; `pessimistic` uses `~>`; `lower_bound` uses only `>=` or `>`; `range` has both a lower and an upper bound; `none` has no `version`. Files are split by directory: example and test directories; deployment roots (a directory with a lockfile or a backend block); and module files (the rest).

### Providers in `required_providers`

| File class | Entries | exact | pessimistic | lower_bound | range | none |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Module files | 2,187 | 107 | 428 | 675 | 860 | 117 |
| Deployment roots | 1,438 | 192 | 1,160 | 20 | 35 | 27 |
| Examples and tests | 1,438 | 8 | 534 | 451 | 161 | 282 |

`pessimistic` includes 60, 30 and 15 entries that combine `~>` with another operator. A few `other` entries are left out.

- Dominant style in module files, by repositories: `lower_bound` 67, `pessimistic` 32, `range` 27, `exact` 10.
- Dominant style in deployment roots, by repositories: `pessimistic` 16, `exact` 8, `range` 2.
- `~>` depth in deployment roots: two parts (`~> 5.0`) 1,044, three parts (`~> 5.0.1`) 114.

### Modules in deployment roots

| Source and pin | Entries |
| --- | ---: |
| local path | 1,342 |
| registry, exact version | 471 |
| git, 40-character commit SHA | 464 |
| git, no `ref` | 169 |
| git, semver tag | 124 |
| registry, `~>` version | 104 |
| git, short hex ref | 87 |
| registry, no version | 17 |

- Repositories with a git module source without `ref`: alphagov/govuk-infrastructure, aws-ia/terraform-aws-control_tower_account_factory, cisagov/cool-accounts, mozilla/terraform-modules.
- Repositories with a registry module without `version`, in any file class: 8.
- In module files the registry sources are `~>` 248 and exact 200; git sources are SHA 93 and semver tag 14.

### `required_version`

lower_bound 1,747, pessimistic 591, range 187, exact 19. 10 repositories declare none.

## Tests

- 26 repositories have `.tftest.hcl` files: avm 16, org 5, tofu 3, vendor 2. 24 of them use `mock_provider`.
- chainguard-dev/terraform-infra-common has the most: 122 test files, 117 with `mock_provider`. No `terraform test` step was found in its CI files.
- AVM: "The convention step requires a tests/unit/*.tftest.hcl fixture" ([Invoke-AvmPrCheck.md:55](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/docs/reference/Invoke-AvmPrCheck.md#L55)); the shared workflow runs `avm -SkipModuleVersionCheck test unit` ([terraform-module.yml:250](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/.github/workflows/terraform-module.yml#L250)).
- Terratest or CFT blueprint tests run in 26 repositories: google-mod 19, org 5, vendor 2.

## Engine

| Engine | Repos | Basis |
| --- | ---: | --- |
| Terraform | 117 | 32 explicit, 85 implied |
| OpenTofu | 13 | explicit |
| Both | 4 | explicit: cloud-foundation-fabric, SUSE/qe-sap-deployment, github-aws-runners, uyuni-project/sumaform |
| Unknown | 16 | no evidence |

- `.tofu` files: GoogleCloudPlatform/cloud-foundation-fabric 107, github-aws-runners/terraform-aws-github-runner 15.
- Terragrunt: cds-snc/forms-terraform, cds-snc/notification-terraform, rust-lang/simpleinfra.
- Engine version pins found: 33 in CI variables or action inputs, 9 in version files (`.terraform-version`, `.tool-versions`, `mise.toml`).

## GitHub Actions pinning

Across 141 repositories with workflows: `uses:` refs pinned to a full SHA 3,013, to a tag 1,160, to a branch or other 38. 48 repositories pin every action to a SHA.

## Per-repository table

Columns: **Run in CI** lists tools found (see [How tools were detected](#how-tools-were-detected)); `*` marks a tool that runs in shared CI. `pct` is pre-commit-terraform. **tflint rule args** counts config files and CLI arguments. **Lockfiles** gives the number committed, or `ignored` when the name is in `.gitignore`. **Provider style** is the dominant constraint class in module files and in deployment roots. **`.tftest.hcl` (mock)** gives test files and how many use `mock_provider`. **Backend roots** counts directories with a `backend` or `cloud` block.

| Repo | Group | Engine | Run in CI | Shared CI | tflint rule args | Lockfiles | Provider style (module / root) | `.tftest.hcl` (mock) | Backend roots |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [terraform-aws-modules/terraform-aws-acm](https://github.com/terraform-aws-modules/terraform-aws-acm/tree/d461daf01f5d11bf116b82cdd9680a29772eb8f7) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-alb](https://github.com/terraform-aws-modules/terraform-aws-alb/tree/6c6e48c10d450d01cf6715346e926df0b858efc2) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-apigateway-v2](https://github.com/terraform-aws-modules/terraform-aws-apigateway-v2/tree/95e6a1d56d6d761ec12c89b36b29aad03a421b2f) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-app-runner](https://github.com/terraform-aws-modules/terraform-aws-app-runner/tree/5970c36d2c109989508e16e364eec600eeff982e) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-appconfig](https://github.com/terraform-aws-modules/terraform-aws-appconfig/tree/32f02c8ce02615e9023b05d279665e72e60c7134) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-appsync](https://github.com/terraform-aws-modules/terraform-aws-appsync/tree/8269c71077ab3da41fb6894c5eb7a03e33d4ff60) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-atlantis](https://github.com/terraform-aws-modules/terraform-aws-atlantis/tree/7b7073e574bdd1a8f07a501f91c3a408c042cfb1) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-autoscaling](https://github.com/terraform-aws-modules/terraform-aws-autoscaling/tree/6d1bd51670bbc10310a33273aee1fe329da0645b) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-batch](https://github.com/terraform-aws-modules/terraform-aws-batch/tree/93a3e2ec1ab003dde08e95b3da055ba040c04ca9) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-cloudfront](https://github.com/terraform-aws-modules/terraform-aws-cloudfront/tree/08d61f52ba35837e42f8e4d7e2333c5bca859f9e) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-cloudwatch](https://github.com/terraform-aws-modules/terraform-aws-cloudwatch/tree/f6dff9f79a5f4d2653b359182364f30db638ad48) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-customer-gateway](https://github.com/terraform-aws-modules/terraform-aws-customer-gateway/tree/c5a5a5b9b20b5d9a99f2c87549ac7c5163f6c9dd) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-datadog-forwarders](https://github.com/terraform-aws-modules/terraform-aws-datadog-forwarders/tree/4b3984ee1c9e0abf1473181b17d26214502c51cb) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-dms](https://github.com/terraform-aws-modules/terraform-aws-dms/tree/af2d6bc6063f5daae0703054daa3278405b97b1c) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-dynamodb-table](https://github.com/terraform-aws-modules/terraform-aws-dynamodb-table/tree/0be573f36fa436cc2953a2615eba89239c033e6c) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-ec2-instance](https://github.com/terraform-aws-modules/terraform-aws-ec2-instance/tree/4dfedcdd1f26006009c52439bbadba40a76ddb79) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-ecr](https://github.com/terraform-aws-modules/terraform-aws-ecr/tree/f05e615fa452e813935986295e7770f8fa96948b) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-ecs](https://github.com/terraform-aws-modules/terraform-aws-ecs/tree/19e7a5dec5a2f5d052c7896654c9fd512e4ea0c8) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-efs](https://github.com/terraform-aws-modules/terraform-aws-efs/tree/e0ec33d8436363960395b859aff0168ce25c27a4) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-eks](https://github.com/terraform-aws-modules/terraform-aws-eks/tree/aa6f440f915f8788e3f7ebdfa6a04ac163760b90) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-eks-pod-identity](https://github.com/terraform-aws-modules/terraform-aws-eks-pod-identity/tree/5d978fa116424e90ef386d8fd2d96385389aa0f9) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-elasticache](https://github.com/terraform-aws-modules/terraform-aws-elasticache/tree/b214db21d2d2c506327d4da3185a1cb4f1cf9976) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-elb](https://github.com/terraform-aws-modules/terraform-aws-elb/tree/3267e53700b96da3b02ed77d40eaee37a9ff646d) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-emr](https://github.com/terraform-aws-modules/terraform-aws-emr/tree/ac72ab3bb197003f37178aaa5feb458078fb47fc) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-eventbridge](https://github.com/terraform-aws-modules/terraform-aws-eventbridge/tree/6c61052393e80bb89cf4e2e08249f1f441ec2951) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-fsx](https://github.com/terraform-aws-modules/terraform-aws-fsx/tree/0b1bf1999b4bea432080e04af9fe50d4f2653acc) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-global-accelerator](https://github.com/terraform-aws-modules/terraform-aws-global-accelerator/tree/24809245078ce91e7934b3b5b675ed6632fd224f) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-iam](https://github.com/terraform-aws-modules/terraform-aws-iam/tree/b14e67d712ffe778cee3e6861b39e6a9c0502fe7) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-key-pair](https://github.com/terraform-aws-modules/terraform-aws-key-pair/tree/f3221d392c436a874f189aa2d217d4aff60eb05e) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-kms](https://github.com/terraform-aws-modules/terraform-aws-kms/tree/d25e459bd43d8d0bdff7c250ba6b237a12be7381) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-lambda](https://github.com/terraform-aws-modules/terraform-aws-lambda/tree/a3aef1392880f02f6b52bbd553c4d12f565541db) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-managed-service-grafana](https://github.com/terraform-aws-modules/terraform-aws-managed-service-grafana/tree/20153a98d822ac45fe6b8d97c2730e3ca460af31) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-managed-service-prometheus](https://github.com/terraform-aws-modules/terraform-aws-managed-service-prometheus/tree/5fd4938a7733e4af3ed643cd22e49a735fb1a61c) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-memory-db](https://github.com/terraform-aws-modules/terraform-aws-memory-db/tree/7a47ce2534cfab43c279613ad8c0f421aa7cf2f7) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-msk-kafka-cluster](https://github.com/terraform-aws-modules/terraform-aws-msk-kafka-cluster/tree/b6320829cdff49c1d0370e1ee9089ecb25eac07e) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-network-firewall](https://github.com/terraform-aws-modules/terraform-aws-network-firewall/tree/ae8fa4230f4b184d3eae03070dad585175434b9b) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-notify-slack](https://github.com/terraform-aws-modules/terraform-aws-notify-slack/tree/a8518190cfdafca9025d979aa9b7f5a50677d72e) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-opensearch](https://github.com/terraform-aws-modules/terraform-aws-opensearch/tree/370988b1bd771fd26037e8b1471ddd0ae651c602) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-pricing](https://github.com/terraform-aws-modules/terraform-aws-pricing/tree/552d88fb81ded6819075b0e3994a932136606d2f) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-rds](https://github.com/terraform-aws-modules/terraform-aws-rds/tree/175da043429cbbe41c512f976105719f6d0e538c) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-rds-aurora](https://github.com/terraform-aws-modules/terraform-aws-rds-aurora/tree/43ee8383afec1a7e7c00c591864e6c4d5690f709) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-rds-proxy](https://github.com/terraform-aws-modules/terraform-aws-rds-proxy/tree/2524d394b402bf8b9deaa541231eba50d6745f2b) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-redshift](https://github.com/terraform-aws-modules/terraform-aws-redshift/tree/20863dab73fd48244752522fd131eef3a4318c9c) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-route53](https://github.com/terraform-aws-modules/terraform-aws-route53/tree/883f987d6bb328c09bd4dfc5a04024534b371d59) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-s3-bucket](https://github.com/terraform-aws-modules/terraform-aws-s3-bucket/tree/65413ddedcd584e8e7601bc72792a827ec773c23) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-secrets-manager](https://github.com/terraform-aws-modules/terraform-aws-secrets-manager/tree/f3d3da1c801816563080065c5f37f212c8dee444) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-security-group](https://github.com/terraform-aws-modules/terraform-aws-security-group/tree/b3c1b2e8beff9671960f874f5569d77c803b0127) | aws-mod | terraform | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-sns](https://github.com/terraform-aws-modules/terraform-aws-sns/tree/4538b7e208f5bbd6c9972f427f85c9bd735aedad) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-solutions](https://github.com/terraform-aws-modules/terraform-aws-solutions/tree/3846f8fcd468da6583927a0ee6bcdd2afacc2da4) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-sqs](https://github.com/terraform-aws-modules/terraform-aws-sqs/tree/a68b4d515f9ccc729fb8bf84c6760c6b91302ce0) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-ssm-parameter](https://github.com/terraform-aws-modules/terraform-aws-ssm-parameter/tree/c798b114a38a36d278e2ba74550bf52f9b944563) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-step-functions](https://github.com/terraform-aws-modules/terraform-aws-step-functions/tree/16c7a1ffaa72643d714a7b3924216edce9413482) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-transit-gateway](https://github.com/terraform-aws-modules/terraform-aws-transit-gateway/tree/7973ea0890176868b62bb60a694768cec19daf9a) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-vpc](https://github.com/terraform-aws-modules/terraform-aws-vpc/tree/de96717ffa9ef9315ea14687055c0d53f85db5c6) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-vpn-gateway](https://github.com/terraform-aws-modules/terraform-aws-vpn-gateway/tree/55fb4cda27903587726e447b0bfdee90202fe5e6) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-aws-modules/terraform-aws-wafv2](https://github.com/terraform-aws-modules/terraform-aws-wafv2/tree/36eceb918a237a80b69ce98e50b6f83fe17d2401) | aws-mod | terraform (implied) | fmt validate tflint docs pct | - | `--only` x13 | ignored | lower_bound / - | - | - |
| [terraform-google-modules/cloud-foundation-training](https://github.com/terraform-google-modules/cloud-foundation-training/tree/4c366b8c9606635b997d064b99167de8a7a6de01) | google-mod | terraform (implied) | fmt* validate* tflint* docs* | CFT | - | - | - / pessimistic | - | 8 |
| [terraform-google-modules/docs-examples](https://github.com/terraform-google-modules/docs-examples/tree/b61a22f0e527e164313529dea8e457c857b921ec) | google-mod | unknown | - | - | - | - | - / - | - | - |
| [terraform-google-modules/terraform-docs-samples](https://github.com/terraform-google-modules/terraform-docs-samples/tree/d280908ef443540ce7a99d957bac4df84198d394) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | lower_bound / - | - | 1 |
| [terraform-google-modules/terraform-example-foundation](https://github.com/terraform-google-modules/terraform-example-foundation/tree/87ba0508a3accd73bb255b6f1598e052bbc88d64) | google-mod | terraform | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / range | - | 19 |
| [terraform-google-modules/terraform-google-bastion-host](https://github.com/terraform-google-modules/terraform-google-bastion-host/tree/24c503ad2ee409a9aef77ee32908246913778cce) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-bigquery](https://github.com/terraform-google-modules/terraform-google-bigquery/tree/3dfd1be5181a79ccd3d2ed95fb20d600cfdfb3fe) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | lower_bound / - | - | - |
| [terraform-google-modules/terraform-google-bootstrap](https://github.com/terraform-google-modules/terraform-google-bootstrap/tree/cc393a0fc8c31b77481bc82c6d38c255543f54b4) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-cloud-storage](https://github.com/terraform-google-modules/terraform-google-cloud-storage/tree/c7effc0be0f4de78ae45d8d9d426f8478cc397ca) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-gcloud](https://github.com/terraform-google-modules/terraform-google-gcloud/tree/7e70361272f7d7f325504cd92cba70ca42c9271e) | google-mod | terraform (implied) | fmt* validate* tflint* docs* | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-github-actions-runners](https://github.com/terraform-google-modules/terraform-google-github-actions-runners/tree/2c740ccf00c1362a0c369fcf523504259f434049) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-iam](https://github.com/terraform-google-modules/terraform-google-iam/tree/9b9eacfa2b4f849b5ef183cf5124b1e72aa72363) | google-mod | terraform (implied) | fmt* validate* tflint* docs* | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-kubernetes-engine](https://github.com/terraform-google-modules/terraform-google-kubernetes-engine/tree/7e55cd68477fa6b1a2945a34a897cb09caf081f9) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-lb](https://github.com/terraform-google-modules/terraform-google-lb/tree/8fc95de6961e5a0db0fb1f635ad40b6d12be2766) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-lb-http](https://github.com/terraform-google-modules/terraform-google-lb-http/tree/aa5991c527901391e690bae9b5edecec71930f4b) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-lb-internal](https://github.com/terraform-google-modules/terraform-google-lb-internal/tree/4ee7a4e979d693a223e6cb9fd922545ca4dbe81b) | google-mod | terraform (implied) | fmt* validate* tflint* docs* | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-log-export](https://github.com/terraform-google-modules/terraform-google-log-export/tree/8fc4fa266dd15ab73520d5dba72877e3cf64a4bf) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-network](https://github.com/terraform-google-modules/terraform-google-network/tree/42394da38ac040c7486308a76f5cbdc5491b5780) | google-mod | terraform | fmt validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-org-policy](https://github.com/terraform-google-modules/terraform-google-org-policy/tree/36ead6c0035c8520bc32b72449ec9819b2d5b574) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-project-factory](https://github.com/terraform-google-modules/terraform-google-project-factory/tree/eeda8a6ece829ceab899fbb528279bb4cff52ff7) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-pubsub](https://github.com/terraform-google-modules/terraform-google-pubsub/tree/ff4789090504c5eee08cc861b398d4de76470e0b) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-service-accounts](https://github.com/terraform-google-modules/terraform-google-service-accounts/tree/570caafff32d2cdbaee61069c2d209d6bfc9968e) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-sql-db](https://github.com/terraform-google-modules/terraform-google-sql-db/tree/5e5788a6e2a85e9a7d82866e39c1e2527d909f74) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | - | range / - | - | - |
| [terraform-google-modules/terraform-google-vault](https://github.com/terraform-google-modules/terraform-google-vault/tree/8f02e7abba0e47300a2f5ca0fcce13b09713ff17) | google-mod | terraform (implied) | fmt* validate* tflint* docs* | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-vm](https://github.com/terraform-google-modules/terraform-google-vm/tree/781a3a1230d5a06499d3d7af96762302b5d812c6) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [terraform-google-modules/terraform-google-vpn](https://github.com/terraform-google-modules/terraform-google-vpn/tree/b6bdac14a3f972325edadcfff02cf2c0fb9a4dc0) | google-mod | terraform (implied) | fmt* validate* tflint* docs* terratest | CFT | - | ignored | range / - | - | - |
| [Azure/terraform-azurerm-avm-ptn-aiml-ai-foundry](https://github.com/Azure/terraform-azurerm-avm-ptn-aiml-ai-foundry/tree/7bf1bbcdf0c595d6c5b3b597212ec74f405d7318) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 10 (10) | - |
| [Azure/terraform-azurerm-avm-ptn-aiml-landing-zone](https://github.com/Azure/terraform-azurerm-avm-ptn-aiml-landing-zone/tree/d85b779cf4eb1b555be652e261e77153bca48878) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | - | - |
| [Azure/terraform-azurerm-avm-ptn-aks-production](https://github.com/Azure/terraform-azurerm-avm-ptn-aks-production/tree/33ca4f3e1be4593cc03e0085442c673a61783a41) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 1 (1) | - |
| [Azure/terraform-azurerm-avm-ptn-alz](https://github.com/Azure/terraform-azurerm-avm-ptn-alz/tree/f54efbeefa1cc7c8a4cb5cf28b44635c069a6b43) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | 13 (11) | - |
| [Azure/terraform-azurerm-avm-ptn-alz-management](https://github.com/Azure/terraform-azurerm-avm-ptn-alz-management/tree/89a01f13faedff4645e20c266ab49378b0a55eda) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 1 (0) | - |
| [Azure/terraform-azurerm-avm-ptn-cicd-agents-and-runners](https://github.com/Azure/terraform-azurerm-avm-ptn-cicd-agents-and-runners/tree/9bc8832820e0cf7c00eabc09906c87c1740ba391) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | - | - |
| [Azure/terraform-azurerm-avm-ptn-network-private-link-private-dns-zones](https://github.com/Azure/terraform-azurerm-avm-ptn-network-private-link-private-dns-zones/tree/d538b4ef2677c4b6bc6f4b3a74792b06f86e9344) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 2 (2) | - |
| [Azure/terraform-azurerm-avm-res-authorization-roleassignment](https://github.com/Azure/terraform-azurerm-avm-res-authorization-roleassignment/tree/d83e5ca9a70c3340bb9fb2aacc692933284e42e6) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | 1 (1) | - |
| [Azure/terraform-azurerm-avm-res-compute-virtualmachine](https://github.com/Azure/terraform-azurerm-avm-res-compute-virtualmachine/tree/a4a97cce8be560fdca253cf6e8de91318cc27a84) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 24 (23) | - |
| [Azure/terraform-azurerm-avm-res-containerregistry-registry](https://github.com/Azure/terraform-azurerm-avm-res-containerregistry-registry/tree/955f77ba034fcdf9eef8196a27855c0d0da3db23) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | 3 (3) | - |
| [Azure/terraform-azurerm-avm-res-containerservice-managedcluster](https://github.com/Azure/terraform-azurerm-avm-res-containerservice-managedcluster/tree/6a13dd51f54ef0e0887e522b0faeda3fd4068175) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 15 (15) | - |
| [Azure/terraform-azurerm-avm-res-desktopvirtualization-hostpool](https://github.com/Azure/terraform-azurerm-avm-res-desktopvirtualization-hostpool/tree/349e89c79d3d7634a015f6dd9223019313c15188) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | - | - |
| [Azure/terraform-azurerm-avm-res-devopsinfrastructure-pool](https://github.com/Azure/terraform-azurerm-avm-res-devopsinfrastructure-pool/tree/b0e1fefa92283aaed126c7481c694946ecc0ac85) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | - | - |
| [Azure/terraform-azurerm-avm-res-keyvault-vault](https://github.com/Azure/terraform-azurerm-avm-res-keyvault-vault/tree/46009945834eeaad9beaf167f1f2cb35aaffc6ad) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 7 (7) | - |
| [Azure/terraform-azurerm-avm-res-network-applicationgateway](https://github.com/Azure/terraform-azurerm-avm-res-network-applicationgateway/tree/35932d61822e1ff2f432d8eb5aa8549c068300b1) | avm | unknown | fmt* validate* tflint* docs* test* opa* | AVM | 6 files | ignored | pessimistic / - | 12 (11) | - |
| [Azure/terraform-azurerm-avm-res-network-networksecuritygroup](https://github.com/Azure/terraform-azurerm-avm-res-network-networksecuritygroup/tree/9f64b84658db956121365c3f32e57a54a593db7d) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | 1 (1) | - |
| [Azure/terraform-azurerm-avm-res-network-privatednszone](https://github.com/Azure/terraform-azurerm-avm-res-network-privatednszone/tree/a0f88e027d61c9542cf3573d08e83c895a5b655b) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | 2 (2) | - |
| [Azure/terraform-azurerm-avm-res-operationalinsights-workspace](https://github.com/Azure/terraform-azurerm-avm-res-operationalinsights-workspace/tree/756ad83b2c30e79ab6f7fcb0abfed31f11b8a917) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | 1 file | ignored | pessimistic / - | 3 (3) | - |
| [Azure/terraform-azurerm-avm-res-storage-storageaccount](https://github.com/Azure/terraform-azurerm-avm-res-storage-storageaccount/tree/205ebad8bfae866c904a0fc5f1975807f7f099a5) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 14 (13) | - |
| [Azure/terraform-azurerm-avm-res-web-site](https://github.com/Azure/terraform-azurerm-avm-res-web-site/tree/398d924abefe32bff2af869d054c596b2ec42c34) | avm | terraform | fmt* validate* tflint* docs* test* opa* | AVM | - | ignored | pessimistic / - | 32 (31) | - |
| [aws-ia/terraform-aws-control_tower_account_factory](https://github.com/aws-ia/terraform-aws-control_tower_account_factory/tree/0118d66c94049588d253b52e95cbb567148548a4) | vendor | unknown | - | - | - | ignored | range / - | - | - |
| [aws-ia/terraform-aws-eks-blueprints](https://github.com/aws-ia/terraform-aws-eks-blueprints/tree/fc40e64615785b3dc4db88e57c45a6687ca026b5) | vendor | terraform | fmt validate tflint docs pct | - | `--only` x13 | ignored | range / - | - | - |
| [aws-ia/terraform-aws-eks-blueprints-addons](https://github.com/aws-ia/terraform-aws-eks-blueprints-addons/tree/47c4a913f5a45dc9d43ae537891398814064c9db) | vendor | terraform (implied) | fmt validate tflint docs pct | - | `--only` x15 | ignored | lower_bound / - | - | - |
| [aws-ia/terraform-aws-vpc](https://github.com/aws-ia/terraform-aws-vpc/tree/afe3b07d98fc9b1d22564eb6218fb5ef94c890a5) | vendor | terraform | fmt validate tflint docs | - | 1 file, `--config` | ignored | lower_bound / - | 11 (2) | - |
| [awslabs/data-on-eks](https://github.com/awslabs/data-on-eks/tree/3a06f3f5fe54f826940ec5c9607af1bdaa039785) | vendor | terraform | fmt validate tflint docs tfsec pct | - | `--only` x13 | ignored | pessimistic / - | - | - |
| [GoogleCloudPlatform/cloud-foundation-fabric](https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/tree/2629b04901becfdecbea623fba0d9a6511fb9b8b) | vendor | both | fmt validate tflint pct | - | 1 file, `--config` | ignored | range / - | - | - |
| [hashicorp-education/learn-terraform-test](https://github.com/hashicorp-education/learn-terraform-test/tree/24558c98fca526254790bab32f01f0b0979b7601) | vendor | unknown | - | - | - | 1 | - / pessimistic | 1 (0) | - |
| [oci-landing-zones/oracle-enterprise-landingzone](https://github.com/oci-landing-zones/oracle-enterprise-landingzone/tree/5af48e4083e6ac5ed6e57b785aef1f7604515d7e) | vendor | terraform | validate | - | - | ignored | none / - | - | - |
| [oracle-terraform-modules/terraform-oci-oke](https://github.com/oracle-terraform-modules/terraform-oci-oke/tree/747c84219b7bccce3b6acb89a8500d45acb201d3) | vendor | terraform | fmt validate tflint | - | - | ignored | lower_bound / - | - | - |
| [terraform-ibm-modules/terraform-ibm-base-ocp-vpc](https://github.com/terraform-ibm-modules/terraform-ibm-base-ocp-vpc/tree/f951d18c4e035a000df117caf43496737a81586e) | vendor | unknown | terratest | IBM | - | ignored | range / - | - | - |
| [terraform-ibm-modules/terraform-ibm-landing-zone](https://github.com/terraform-ibm-modules/terraform-ibm-landing-zone/tree/a8bb33d6a48511541897689d0b108a98fc14180e) | vendor | unknown | terratest | IBM | - | ignored | exact / - | - | - |
| [alphagov/govuk-infrastructure](https://github.com/alphagov/govuk-infrastructure/tree/6cf2f7d8c237820733f8b21d14c4264d38f95653) | org | terraform | fmt validate tflint docs | - | 1 file, `--call-module-type` | - | pessimistic / pessimistic | - | 41 |
| [camptocamp/devops-stack](https://github.com/camptocamp/devops-stack/tree/c5de0aa84c39a576ddea7ef8abdd551b639cce44) | org | terraform | fmt docs | - | - | ignored | pessimistic / - | - | - |
| [cds-snc/forms-terraform](https://github.com/cds-snc/forms-terraform/tree/fc3b20a63eb732e99674291aee48c897c0b4ba68) | org | terraform | fmt checkov | - | - | ignored | exact / - | - | - |
| [cds-snc/notification-terraform](https://github.com/cds-snc/notification-terraform/tree/8496c59b4ca820d3dbc9c0c68c94785113ccb69b) | org | terraform | fmt opa checkov | - | - | 97 | none / - | - | - |
| [chainguard-dev/terraform-infra-common](https://github.com/chainguard-dev/terraform-infra-common/tree/23a5635df297b9fc5e6d761c439d5e0b0d30f5d4) | org | terraform | fmt validate | - | - | ignored | lower_bound / - | 122 (117) | - |
| [cisagov/cool-accounts](https://github.com/cisagov/cool-accounts/tree/c151add0c17009887a830c4bf21ef38f5b45bcec) | org | terraform | fmt validate docs pct | - | `--config` | 9 | - / pessimistic | - | 9 |
| [cloudposse/terraform-aws-ecs-container-definition](https://github.com/cloudposse/terraform-aws-ecs-container-definition/tree/b7bd87e935ead58c7012a5f5d6cbd0db7c170f16) | org | terraform (implied) | fmt* tflint* docs terratest | Cloud Posse | - | - | lower_bound / - | - | - |
| [cloudposse/terraform-aws-eks-cluster](https://github.com/cloudposse/terraform-aws-eks-cluster/tree/7b9902e30a559f26daa03b8fe4bdbe6ca9bde6bb) | org | terraform (implied) | fmt* tflint* docs terratest | Cloud Posse | - | - | lower_bound / - | - | - |
| [cloudposse/terraform-aws-tfstate-backend](https://github.com/cloudposse/terraform-aws-tfstate-backend/tree/45b0781d0bc328a8415b3aba30de59dae907b00d) | org | terraform (implied) | fmt* tflint* docs terratest | Cloud Posse | - | ignored | lower_bound / - | - | - |
| [cloudposse/terraform-aws-vpc](https://github.com/cloudposse/terraform-aws-vpc/tree/7abf5640e6c4ff3e2c8d2244d11faae13dc98c3c) | org | terraform (implied) | fmt* tflint* docs terratest | Cloud Posse | - | - | lower_bound / - | - | - |
| [DFE-Digital/terraform-modules](https://github.com/DFE-Digital/terraform-modules/tree/34e3320e9de50df25c9f8ad704ed4f63886ea842) | org | terraform | fmt docs | - | - | 1 | exact / exact | - | - |
| [jenkins-infra/azure](https://github.com/jenkins-infra/azure/tree/f5283869e2625ed492bbe239548fe104607b03b5) | org | unknown | - | - | - | 1 | none / none | - | 1 |
| [kubernetes/k8s.io](https://github.com/kubernetes/k8s.io/tree/7037a350800145578155c0f12e40462fee509646) | org | unknown | - | - | `--only` x12 | 6, also ignored | none / pessimistic | - | 53 |
| [ministryofjustice/cloud-platform-infrastructure](https://github.com/ministryofjustice/cloud-platform-infrastructure/tree/692f3463eea795a75f651762e2bfdcbdb8d4ded9) | org | terraform (implied) | tflint tfsec | - | 1 file | 12 | pessimistic / exact | - | 14 |
| [ministryofjustice/modernisation-platform](https://github.com/ministryofjustice/modernisation-platform/tree/62c73e7005a71b8a5f8e6f4e920f2194590a5175) | org | terraform | fmt* tflint* docs terratest opa checkov* | MoJ | - | ignored | pessimistic / pessimistic | 3 (3) | 129 |
| [ministryofjustice/modernisation-platform-environments](https://github.com/ministryofjustice/modernisation-platform-environments/tree/c81619535bf2eeb663d87ce06753cde72c24a3cd) | org | terraform | fmt* tflint* opa checkov* | MoJ | 1 file | 17 | pessimistic / pessimistic | 9 (8) | 204 |
| [mozilla/terraform-modules](https://github.com/mozilla/terraform-modules/tree/d733f9678a485df8724d37580a273e5486462cc6) | org | terraform | docs | - | - | ignored | range / - | 3 (3) | - |
| [nationalarchives/tdr-terraform-environments](https://github.com/nationalarchives/tdr-terraform-environments/tree/f00d95168172c3ca6311f1ce8effdd23536d870e) | org | terraform (implied) | fmt* validate* | TNA | - | 1 | - / pessimistic | - | 1 |
| [NixOS/infra](https://github.com/NixOS/infra/tree/0a05bde7872e08ba12892034e67a1ab037e4e9b4) | org | unknown | - | - | - | - | none / none | - | 2 |
| [pypi/infra](https://github.com/pypi/infra/tree/5898cd3c36104eec17136ef2bef68815217a429a) | org | terraform | - | - | - | 1 | none / exact | - | 1 |
| [rust-lang/simpleinfra](https://github.com/rust-lang/simpleinfra/tree/807681c3e6a745c91af332f5c3eb1950a56dd45f) | org | terraform | fmt test | - | - | 96 | pessimistic / pessimistic | 1 (1) | 22 |
| [trussworks/terraform-aws-ecs-service](https://github.com/trussworks/terraform-aws-ecs-service/tree/59818240ed781e89feba1e7538fbbc49606687a4) | org | terraform (implied) | fmt docs* pct | Truss | - | - | pessimistic / - | - | - |
| [cert-manager/infrastructure](https://github.com/cert-manager/infrastructure/tree/5c6f5dc9b277d1e72b153f9b9e09aa8c644413b0) | tofu | opentofu | - | - | - | 2 | exact / exact | - | 1 |
| [django-commons/membership](https://github.com/django-commons/membership/tree/25a3fdb0d8f0fd91686c4e09a944804f7c4acb33) | tofu | opentofu | - | - | - | 3 | - / exact | - | 2 |
| [github-aws-runners/terraform-aws-github-runner](https://github.com/github-aws-runners/terraform-aws-github-runner/tree/6a2e34622469283c81e75f0f9ac96e2475e068fa) | tofu | both | tflint docs | - | 1 file, `--config` | 15, also ignored | lower_bound / - | 22 (22) | - |
| [GSA/datagov-ssb](https://github.com/GSA/datagov-ssb/tree/151d03cf6c6ad5031da978041d7868df6200493e) | tofu | opentofu | - | - | - | 1 | pessimistic / pessimistic | - | 1 |
| [HaxeFoundation/haxe-terraform](https://github.com/HaxeFoundation/haxe-terraform/tree/66450f6d637a85878b17ec9e3e7d992118f865a7) | tofu | opentofu | - | - | - | 1 | pessimistic / pessimistic | - | 1 |
| [hotosm/k8s-infra](https://github.com/hotosm/k8s-infra/tree/e920a194a99ebb98151276d00dd08542d580bd41) | tofu | opentofu | - | - | - | 3 | - / pessimistic | - | 3 |
| [mage-os/terraform](https://github.com/mage-os/terraform/tree/e7c8f06600f34f060bcc6e3f52ff37808459b637) | tofu | opentofu | fmt validate | - | - | 1 | - / pessimistic | 1 (1) | 1 |
| [mbta/terraform-keycloak-sso](https://github.com/mbta/terraform-keycloak-sso/tree/bf3e7df1fc0369be42ac927fecbd01e71123e194) | tofu | opentofu | validate checkov | - | - | 1, also ignored | - / pessimistic | - | - |
| [NixOS/amis](https://github.com/NixOS/amis/tree/0cb5171c728f851f9be95a879c3d0df46c4c60e2) | tofu | opentofu | - | - | - | 2 | exact / exact | - | 1 |
| [OvertureMaps/terraform-aws-overture-tiles](https://github.com/OvertureMaps/terraform-aws-overture-tiles/tree/007047f9d90838adea49461d1ba5cc66bfb10f39) | tofu | opentofu | fmt validate tflint test | - | 1 file | 1 | - / range | 2 (2) | - |
| [pytorch/ci-infra](https://github.com/pytorch/ci-infra/tree/73537b83df38e5fc368aca1f34e36ec1a46e6598) | tofu | opentofu | fmt validate tflint opa checkov trivy | - | 1 file, `--call-module-type`, `--minimum-failure-severity` | 1, also ignored | pessimistic / pessimistic | - | 8 |
| [rethinkdb/infrastructure](https://github.com/rethinkdb/infrastructure/tree/a16697e3e17fe3e72837196e8e51c7b6948a694a) | tofu | opentofu | - | - | - | - | none / exact | - | 2 |
| [spacelift-io/terraform-aws-spacelift-selfhosted](https://github.com/spacelift-io/terraform-aws-spacelift-selfhosted/tree/71ee7e4c260f9498016c4b26e7f175a561b427db) | tofu | opentofu | fmt validate tflint | - | 1 file | ignored | range / - | - | - |
| [SUSE/qe-sap-deployment](https://github.com/SUSE/qe-sap-deployment/tree/b643789658ba0463b91587de15ba95456436e391) | tofu | both | fmt validate opa kics | - | - | 3 | exact / pessimistic | - | - |
| [uyuni-project/sumaform](https://github.com/uyuni-project/sumaform/tree/58cc4165e3216910462a952e416b644c70fd7cf0) | tofu | both | - | - | - | ignored | exact / - | - | - |
| [wmde/wbaas-deploy](https://github.com/wmde/wbaas-deploy/tree/82b2e920f196551f32a872e29a377e27ca61d0ef) | tofu | opentofu | fmt | - | - | 5 | exact / exact | - | 2 |
