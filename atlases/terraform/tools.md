# Tools

The engines, linters, scanners and policy tools used on Terraform and OpenTofu code: what each checks, how it is configured, how findings are suppressed, and how it is distributed. Snapshot basis and method: [README.md](README.md).

Every source link is pinned to the release tag or commit named in the table below. Line numbers refer to that tag.

## Reference versions

| Tool | Version | Released | License | Repository state on 2026-12-13 |
| --- | --- | --- | --- | --- |
| Terraform | v1.17.3 | 2026-12-02 | BUSL-1.1 (v1.6.0 and later) | active |
| OpenTofu | v1.13.11 | 2026-11-30 | MPL-2.0 | active; CNCF Sandbox since 2025-04-23 |
| TFLint | v0.66.0 | 2026-11-08 | MPL-2.0 | active |
| tflint-ruleset-terraform | v0.17.0 | 2026-11-04 | MPL-2.0 | active; bundled in TFLint |
| tflint-ruleset-aws | v0.50.0 | 2026-10-23 | MPL-2.0 | active |
| tflint-ruleset-google | v0.41.0 | 2026-10-25 | MPL-2.0 | active |
| tflint-ruleset-azurerm | v0.33.0 | 2026-10-25 | MPL-2.0 | active |
| Trivy (`trivy config`) | v0.77.0 | 2026-12-01 | Apache-2.0 | active; checks in aquasecurity/trivy-checks (MIT) |
| Checkov | 3.4.14 | 2026-12-01 | Apache-2.0 | active |
| conftest | v0.71.1 | 2026-10-06 | Apache-2.0 text in LICENSE; the GitHub API reports `NOASSERTION` | active |
| Open Policy Agent | v1.23.2 | 2026-12-09 | Apache-2.0 | active |
| terraform-docs | v0.25.1 | 2026-11-12 | MIT | active |
| pre-commit-terraform | v1.110.0 | 2026-12-10 | MIT | active |
| KICS | v2.2.3 | 2026-12-04 | Apache-2.0 | active |
| Terratest | v2.0.0 (tag `modules/core/v2.0.0`) | 2026-09-23 | Apache-2.0 | active |
| tfsec | v1.28.14 | 2025-05-02 | MIT | not archived; README points to Trivy |
| Terrascan | v1.19.9 | 2024-09-18 | Apache-2.0 | archived |
| Regula | v3.2.1 | 2023-02-16 | Apache-2.0 | archived |

Release dates and licenses come from each repository's GitHub release and `license` field, read 2026-12-13.

## Engine commands

### Terraform v1.17.3

- **License.** [LICENSE](https://github.com/hashicorp/terraform/blob/v1.17.3/LICENSE) names IBM as Licensor (line 6). The Change Date is "Four years from the date the Licensed Work is published." and the Change License is MPL 2.0 (lines 43-44).
- **`terraform fmt`.** Flags `-list`, `-write`, `-diff`, `-check` and `-recursive` ([internal/command/fmt.go:59-63](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/fmt.go#L59-L63)). There is no JSON output.
- **`terraform validate`.** Flags `-json`, `-test-directory` (default `tests`) and `-no-tests` ([internal/command/arguments/validate.go:46-48](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/arguments/validate.go#L46-L48)). The JSON diagnostics carry a range and a snippet but no rule ID. It needs an initialized working directory; `terraform init -backend=false` is the usual CI form. Since 1.15.0 it also checks the `backend` block ([CHANGELOG-v1.15.0 line 12](https://github.com/hashicorp/terraform/blob/v1.15.0/CHANGELOG.md)).
- **`terraform test`.** Flags `-filter`, `-json`, `-junit-xml`, `-verbose` and `-parallelism` ([internal/command/arguments/test.go:68-73](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/arguments/test.go#L68-L73)).
  - GA in 1.6.0, released October 4, 2023: "The `terraform test` command is now generally available." ([CHANGELOG at v1.6.0](https://github.com/hashicorp/terraform/blob/v1.6.0/CHANGELOG.md), line 14).
  - Mocking arrived in 1.7.0, January 17, 2024: "`mock_provider`: Can replace provider instances with mocked providers, allowing tests to execute in `command = apply` mode without requiring a configured cloud provider account and credential" ([CHANGELOG at v1.7.0](https://github.com/hashicorp/terraform/blob/v1.7.0/CHANGELOG.md), line 25). The mocking docs say: "Mock providers return the same schema as the original provider" ([mocks](https://developer.hashicorp.com/terraform/language/tests/mocking), read 2026-12-13).
  - `-junit-xml` went GA in 1.11.0, February 27, 2025 ([CHANGELOG at v1.11.0](https://github.com/hashicorp/terraform/blob/v1.11.0/CHANGELOG.md), line 8). The same release added `override_during = plan` (line 17).
  - 1.15.0 allowed functions inside mock blocks ([CHANGELOG at v1.15.0](https://github.com/hashicorp/terraform/blob/v1.15.0/CHANGELOG.md), line 29).
- **Lockfile.** `terraform init` writes `.terraform.lock.hcl`. `-lockfile=readonly` makes init fail instead of changing the file ([internal/command/arguments/init.go:115](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/arguments/init.go#L115)); it conflicts with `-upgrade` (lines 217-220). The lock file records only providers. The Terraform docs say: "You should include this file in your version control repository so that you can discuss potential changes to your external dependencies via code review" ([dependency lock file](https://developer.hashicorp.com/terraform/language/files/dependency-lock), read 2026-12-13).
- **`terraform providers lock`.** `-platform=os_arch` requests checksums for more platforms ([internal/command/providers_lock.go:405](https://github.com/hashicorp/terraform/blob/v1.17.3/internal/command/providers_lock.go#L405)). AWS Prescriptive Guidance says: "The lock file records checksums for the platforms where `init` ran." ([provider version management](https://docs.aws.amazon.com/prescriptive-guidance/latest/terraform-aws-provider-best-practices/version.html), read 2026-12-13).
- **Language changes that affect pinning checks.**
  - 1.15.0 (April 29, 2026): "Terraform now supports variables and locals in module source and version attributes" (CHANGELOG line 16). It also added a `deprecated` attribute on variables and outputs (line 8).
  - 1.17.0 (October 21, 2026): "Terraform now supports variables and locals in provider requirements" ([CHANGELOG.md](https://github.com/hashicorp/terraform/blob/v1.17.3/CHANGELOG.md), line 36).
- **Policy.** 1.17.0: "Terraform Policy is now generally available. The `-policies` flag for `plan`, `apply`, and `query` no longer requires an experimental build" (CHANGELOG.md line 40).
- **Other 1.14 to 1.17 additions.** `terraform query` and list resources in `*.tfquery.hcl`, and the `action` block, in 1.14.0 of November 19, 2025 ([CHANGELOG at v1.14.0](https://github.com/hashicorp/terraform/blob/v1.14.0/CHANGELOG.md), lines 6, 8 and 12). `-minimal-refresh` in 1.17.0 (CHANGELOG.md line 38).
- **Distribution.** Each release ships `SHA256SUMS` and a GPG signature file, for example `terraform_1.17.3_SHA256SUMS.72D7468F.sig` on releases.hashicorp.com.

### OpenTofu v1.13.11

- **License.** MPL-2.0 ([LICENSE](https://github.com/opentofu/opentofu/blob/v1.13.11/LICENSE)). The CNCF accepted OpenTofu at the Sandbox level on April 23, 2025.
- **`tofu fmt`, `tofu validate`.** `fmt` has `-check` and `-recursive` ([fmt.mdx:61-62](https://github.com/opentofu/opentofu/blob/v1.13.11/website/docs/cli/commands/fmt.mdx#L61-L62)). `validate` has `-json` and `-json-into=out.json` ([validate.mdx:50-54](https://github.com/opentofu/opentofu/blob/v1.13.11/website/docs/cli/commands/validate.mdx#L50-L54)).
- **`tofu test`.** The command docs list `-json` and `-json-into=out.json` and do not list `-junit-xml` ([website/docs/cli/commands/test/index.mdx:94-125](https://github.com/opentofu/opentofu/blob/v1.13.11/website/docs/cli/commands/test/index.mdx#L94-L125)). `-json-into` "Produces the same output as -json, but redirected to a file" (line 114).
  - Mocking: "Added support for `mock_provider`, `mock_resource` and `mock_data` blocks in testing framework." ([CHANGELOG-v1.8.md:112](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.8.md#L112)). Override blocks came in the same release (line 109).
  - "When both `.tftest.hcl` and `.tofutest.hcl` files with the same base name are present in a directory, OpenTofu will prioritize the `.tofutest.hcl` file and ignore the `.tftest.hcl` file." ([`tofu test` docs](https://opentofu.org/docs/cli/commands/test/), read 2026-12-13).
- **Experimental lint (1.13.0).** "Basic linting support introduced" behind a `-lint` flag, "marked as experimental" ([CHANGELOG.md:116-118](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG.md#L116-L118)). Rule IDs: `core:no-type-variable`, `core:count-instead-enabled`, `core:unused-variable`, `core:unused-local` ([internal/linting/corelinting/rule_ids.go:13-16](https://github.com/opentofu/opentofu/blob/v1.13.11/internal/linting/corelinting/rule_ids.go#L13-L16)). Groups: `core:all`, `core:confusing`, `core:improvement`.
- **Lockfile.** Same file name, `.terraform.lock.hcl`. Provider addresses use `registry.opentofu.org` instead of `registry.terraform.io`. Since 1.12.0, "`tofu init` now includes a full set of checksums for all supported platforms when updating a dependency lock file" ([CHANGELOG-v1.12.md:172](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.12.md#L172)). The OpenTofu docs carry the same sentence as Terraform: "You should include this file in your version control repository" ([dependency lock file](https://opentofu.org/docs/language/files/dependency-lock/), read 2026-12-13).
- **Distribution.** Release assets include `SHA256SUMS` with `.sig` and `.pem` files (cosign) and a `.gpgsig` file.

### Terraform and OpenTofu differences

| Topic | Terraform | OpenTofu | Source |
| --- | --- | --- | --- |
| License | BUSL-1.1 from 1.6.0; MPL 2.0 four years after each publication | MPL-2.0 | LICENSE files above |
| Minor releases, 2025-2026 | 1.12.0 2025-05-14, 1.13.0 2025-08-20, 1.14.0 2025-11-19, 1.15.0 2026-04-29, 1.16.0 2026-08-26, 1.17.0 2026-10-21 | 1.9.0 2025-01-09, 1.10.0 2025-06-24, 1.11.0 2025-12-09, 1.12.0 2026-05-14, 1.13.0 2026-09-30 | GitHub releases, read 2026-12-13 |
| Lockfile provider host | `registry.terraform.io` | `registry.opentofu.org` | lockfiles in [repos.md](repos.md) |
| Own file extension | none | `.tofu` (1.8.0) and `.tofutest.hcl`; "When a file with the `.tofu` extension is present, OpenTofu will ignore the identically named `.tf` file." | [CHANGELOG-v1.8.md:111](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.8.md#L111); [OpenTofu 1.8.0 post](https://opentofu.org/blog/opentofu-1-8-0/) |
| Variables in module `source` | 1.15.0 (with `version`) | 1.8.0 "with limitations", also in backend configuration | CHANGELOG lines above; [CHANGELOG-v1.8.md:110](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.8.md#L110) |
| Variables in provider requirements | 1.17.0 | not in the changelogs read | CHANGELOG lines above |
| State encryption | none in the engine | 1.7.0 | [CHANGELOG-v1.7.md:99](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.7.md#L99) |
| OCI registries for modules and providers | none | 1.10.0 | [CHANGELOG-v1.10.md:128-129](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.10.md#L128-L129) |
| `enabled` meta-argument | none | 1.11.0, inside `lifecycle` | [CHANGELOG-v1.11.md:171](https://github.com/opentofu/opentofu/blob/v1.13.11/CHANGELOG-v1.11.md#L171) |
| `test -junit-xml` | GA 1.11.0 | not in the docs; `-json-into` instead | sections above |
| Built-in lint | none | experimental `-lint`, 4 rules (1.13.0) | section above |
| `query`, actions, Terraform Policy | 1.14.0, 1.14.0, GA 1.17.0 | none | sections above |
| Lockfile checksums | for the platforms where `init` ran (per AWS Prescriptive Guidance), plus `providers lock -platform` | "a full set of checksums for all supported platforms" (1.12.0) | sections above |
| TFLint reads the files | `*.tf`, `*.tf.json` | `.tofu` files are not read; [issue #2609](https://github.com/terraform-linters/tflint/issues/2609) ".tofu extension support" closed as not planned on 2026-07-23 | TFLint section |
| Trivy reads the files | yes | yes, `.tofu` included ([parser.go:115-116](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/scanners/terraform/parser/parser.go#L115-L116)) | Trivy section |
| Checkov reads the files | `.tf`, `.tf.json`, `.hcl` | `.tofu` is not in the list ([tf_parser.py:105](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/terraform/tf_parser.py#L105)) | Checkov section |
| Renovate default registry | `registry.terraform.io` | needs a `packageRules` override: "Renovate can not know if you want to use the Terraform or OpenTofu registry." | [Renovate terraform manager](https://docs.renovatebot.com/modules/manager/terraform/), read 2026-12-13 |
| Dependabot | `terraform` ecosystem, listed as ">= 0.13, <= 1.15.x" | no separate ecosystem listed | [Dependabot supported ecosystems](https://docs.github.com/en/code-security/dependabot/ecosystems-supported-by-dependabot/supported-ecosystems-and-repositories), read 2026-12-13 |

## TFLint v0.66.0

- **Output.** `--format` takes `default`, `json`, `checkstyle`, `junit`, `compact` or `sarif` ([cmd/option.go:17](https://github.com/terraform-linters/tflint/blob/v0.66.0/cmd/option.go#L17)).
- **Exit codes.** 0 no issues, 1 errors, 2 "No errors occurred, but issues found" ([docs/user-guide/config.md:140-144](https://github.com/terraform-linters/tflint/blob/v0.66.0/docs/user-guide/config.md#L140-L144)).
- **Config lookup.** `--config`, then `TFLINT_CONFIG_FILE`, then `./.tflint.hcl`, `./.tflint.json`, `~/.tflint.hcl`, `~/.tflint.json` (config.md:3-10).
- **Rule selection.** `disabled_by_default` is the config form of `--only`: "Only enable rules specifically enabled in the config or on the command line" (config.md:148-152). Priority: `--only`, then `--enable-rule`/`--disable-rule`, then `rule` blocks, then `preset`, then `disabled_by_default` (config.md:262-270).
- **Bundled ruleset.** tflint-ruleset-terraform is built into the binary and on by default as `plugin "terraform" { enabled = true preset = "recommended" }` ([docs/user-guide/plugins.md:107-118](https://github.com/terraform-linters/tflint/blob/v0.66.0/docs/user-guide/plugins.md#L107-L118)).
- **Terraform support.** "The latest supported version is Terraform v1.17." ([docs/user-guide/compatibility.md:7](https://github.com/terraform-linters/tflint/blob/v0.66.0/docs/user-guide/compatibility.md#L7)). "Sensitive or ephemeral variables are ignored." (line 35). It loads `*.tf` and `*.tf.json` only; `.tofu` support was closed as not planned ([issue #2609](https://github.com/terraform-linters/tflint/issues/2609)).
- **Inline suppression.** `# tflint-ignore: rule`, a comma-separated list, or `all`; `tflint-ignore-file` for a whole file; `#` or `//` comments ([docs/user-guide/annotations.md:9-34, 55, 66](https://github.com/terraform-linters/tflint/blob/v0.66.0/docs/user-guide/annotations.md)). In JSON files only `tflint-ignore-file` works, through a `"//"` property; "The `tflint-ignore` annotation is not supported in JSON configuration." (line 139). The docs say: "It's a good idea to add a reason for why a rule is ignored" (line 36).
- **Refusing suppression.** "Rule configs can opt out of annotation-based suppression by setting `ignorable = false`. In that case, `tflint-ignore` and `tflint-ignore-file` annotations do not suppress issues from that rule." (annotations.md:5-7; config.md:245-254). Added in v0.64.0 by [PR #2525](https://github.com/terraform-linters/tflint/pull/2525), merged 2026-06-05. The default is `ignorable = true`, per rule.
- **Plugins.** `version` "cannot be omitted when the `source` is set. Version constraints (like `>= 0.3`) are not supported." (plugins.md:40). `signature` takes `auto` (attestation, then PGP; the default), `attestation`, `pgp` or `none` (plugins.md:42-49). `plugin_dir` or `TFLINT_PLUGIN_DIR` move the plugin directory (plugins.md:61).
- **Offline.** `tflint --init` downloads plugins and calls the GitHub API, "subject to a rate limit of 60 requests per hour" without a token; `GITHUB_TOKEN` raises it (plugins.md:63-71). After `--init`, linting runs from the plugin directory. The AWS ruleset's "Deep Checking" rules call AWS and are opt-in ([aws docs/rules/README.md:7](https://github.com/terraform-linters/tflint-ruleset-aws/blob/v0.50.0/docs/rules/README.md#L7)).
- **Distribution.** TFLint releases ship `checksums.txt`, `checksums.txt.keyless.sig` and `checksums.txt.pem`. Ruleset releases ship `checksums.txt` and `checksums.txt.sig`.

### tflint-ruleset-terraform v0.17.0

`all` holds 20 rules ([rules/preset.go:6-27](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/v0.17.0/rules/preset.go#L6-L27)); `recommended` holds 13 (lines 28-42). The ruleset README says: "This ruleset _does not_ provide configurable rules for personal/team style or usage preferences." Descriptions are verbatim from [docs/rules/README.md:9-28](https://github.com/terraform-linters/tflint-ruleset-terraform/blob/v0.17.0/docs/rules/README.md#L9-L28).

| Rule (prefix `terraform_`) | Description | In `recommended` |
| --- | --- | --- |
| `comment_syntax` | Disallow `//` comments in favor of `#` | no |
| `deprecated_index` | Disallow legacy dot index syntax | yes |
| `deprecated_interpolation` | Disallow deprecated (0.11-style) interpolation | yes |
| `deprecated_lookup` | Disallow deprecated `lookup()` function with only 2 arguments. | yes |
| `documented_outputs` | Disallow `output` declarations without description | no |
| `documented_variables` | Disallow `variable` declarations without description | no |
| `empty_list_equality` | Disallow comparisons with `[]` when checking if a collection is empty | yes |
| `json_syntax` | Enforce the official Terraform JSON syntax that uses a root object | yes |
| `map_duplicate_keys` | Disallow duplicate keys in a map object | yes |
| `module_pinned_source` | Disallow specifying a git or mercurial repository as a module source without pinning to a version | yes |
| `module_shallow_clone` | Require pinned Git-hosted Terraform modules to use shallow cloning | no |
| `module_version` | Checks that Terraform modules sourced from a registry specify a version | yes |
| `naming_convention` | Enforces naming conventions for resources, data sources, etc | no |
| `required_providers` | Require that all providers have version constraints through required_providers | yes |
| `required_version` | Disallow `terraform` declarations without require_version | yes |
| `standard_module_structure` | Ensure that a module complies with the Terraform Standard Module Structure | no |
| `typed_variables` | Disallow `variable` declarations without type | yes |
| `unused_declarations` | Disallow variables, data sources, and locals that are declared but never used | yes |
| `unused_required_providers` | Check that all `required_providers` are used in the module | no |
| `workspace_remote` | `terraform.workspace` should not be used with a "remote" backend with remote execution in Terraform v1.0.x | yes |

### Cloud rulesets

| Ruleset | Rules | Categories | Source |
| --- | ---: | --- | --- |
| aws v0.50.0 | 1,581 rows | "Possible Errors" 44, "Best Practices/Naming Conventions" 21, "SDK-based Validations" 1,516 | [docs/rules/README.md](https://github.com/terraform-linters/tflint-ruleset-aws/blob/v0.50.0/docs/rules/README.md), table rows counted |
| google v0.41.0 | 12 listed, plus 390 generated rule files | Invalid machine types 7, Invalid member 4, deep checking 1 (`google_disabled_api`); Magic Modules rules in `rules/magicmodules` | [docs/rules/README.md](https://github.com/terraform-linters/tflint-ruleset-google/blob/v0.41.0/docs/rules/README.md); file count from the git tree |
| azurerm v0.33.0 | 186 listed | Basic 13, API Specification 173; 222 files in `docs/rules` | [docs/README.md](https://github.com/terraform-linters/tflint-ruleset-azurerm/blob/v0.33.0/docs/README.md) |

Most cloud-ruleset rules check argument values against provider enums, such as invalid instance types. They are not security checks.

## Trivy v0.77.0 (`trivy config`)

- **Checks.** Rego files in aquasecurity/trivy-checks, embedded at `v1.12.2-0.20261130103318-671ed08f30d4` ([go.mod:26](https://github.com/aquasecurity/trivy/blob/v0.77.0/go.mod#L26)). At commit [671ed08](https://github.com/aquasecurity/trivy-checks/tree/671ed08f30d4300f972f136df7b2679f5952af85/checks/cloud) (2026-11-30) `checks/cloud` holds 366 non-test `.rego` files: aws 175, google 75, azure 73, nifcloud 21, digitalocean 9, openstack 5, github 4, kubernetes 2, oracle 1, cloudstack 1. Each check carries an ID in its METADATA, for example `id: AWS-0086` and long ID `aws-s3-block-public-acls` ([block_public_acls.rego:11](https://github.com/aquasecurity/trivy-checks/blob/671ed08f30d4300f972f136df7b2679f5952af85/checks/cloud/aws/s3/block_public_acls.rego#L11)). "some checks are written in Go" ([builtin.md:5](https://github.com/aquasecurity/trivy/blob/v0.77.0/docs/guide/scanner/misconfiguration/check/builtin.md#L5)); those are not in the Rego count.
- **Updates and offline.** The checks bundle is pulled from `mirror.gcr.io/aquasec/trivy-checks` with a 24-hour update interval ([pkg/policy/policy.go:23-30](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/policy/policy.go#L23-L30)). The embedded bundle is the fallback (builtin.md:17). `--skip-check-update` and `--disable-telemetry` exist. Remote module downloads "cannot be turned off from the CLI" ([coverage/iac/terraform.md:43](https://github.com/aquasecurity/trivy/blob/v0.77.0/docs/guide/coverage/iac/terraform.md#L43)); `--tf-exclude-downloaded-modules` drops their findings.
- **Inline suppression.** `trivy:ignore:<id>` and the legacy `tfsec:ignore:<id>` prefixes ([pkg/iac/ignore/parse.go:75-86](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/ignore/parse.go#L75-L86)), with an optional `:exp:YYYY-MM-DD` expiry (lines 157-180) and a `:ws:` workspace filter ([misconfiguration config.md:342](https://github.com/aquasecurity/trivy/blob/v0.77.0/docs/guide/scanner/misconfiguration/config/config.md#L342)).
- **Refusing suppression.** No flag turns inline ignores off. Ignored results carry `StatusIgnored` ([pkg/iac/scan/result.go:21](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/scan/result.go#L21)), but the misconfiguration scanner keeps only passed and failed results ([pkg/misconf/scanner.go:533-538](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/misconf/scanner.go#L533-L538)). `--show-suppressed` exists.
- **File-level filters.** `.trivyignore`, `.trivyignore.yaml` (marked EXPERIMENTAL, [filtering.md:333-345](https://github.com/aquasecurity/trivy/blob/v0.77.0/docs/guide/configuration/filtering.md#L333-L345)) and `--ignore-policy` with a Rego file.
- **Output.** `table`, `json`, `template`, `sarif`, `cyclonedx` and others ([trivy_config.md](https://github.com/aquasecurity/trivy/blob/v0.77.0/docs/guide/references/configuration/cli/trivy_config.md)).
- **OpenTofu.** The Terraform parser reads `.tofu` files ([parser.go:115-116](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/scanners/terraform/parser/parser.go#L115-L116)).
- **Distribution.** The v0.77.0 GitHub release is marked immutable and ships `checksums.txt` with `.sigstore.json` bundles.
- **Supply-chain incident.** Advisory [GHSA-69fq-xp46-6x23](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23), critical, published 2026-03-24: a malicious v0.69.4 was released on 2026-03-19; `trivy-action` below 0.35.0 and `setup-trivy` below 0.2.6 were affected; the DockerHub images v0.69.5 and v0.69.6 were also malicious.

## Checkov 3.4.14

- **Checks.** 1,032 Python files under `checkov/terraform/checks/{resource,data,provider,module}`, not counting `__init__.py`, `base_*.py` and `registry.py`: resource/aws 365, resource/azure 270, resource/gcp 153, resource/alicloud 55, others fewer. 196 YAML graph checks under `checkov/terraform/checks/graph_checks`. Counted from the git tree at the tag; a few Python files may be helpers.
- **Module pinning checks.** `CKV_TF_1` "Ensure Terraform module sources use a commit hash" ([RevisionHash.py:14-15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/terraform/checks/module/generic/RevisionHash.py#L14-L15)) and `CKV_TF_2` "Ensure Terraform module sources use a tag with a version number" ([RevisionVersionTag.py:15-16](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/terraform/checks/module/generic/RevisionVersionTag.py#L15-L16)).
- **Config.** `.checkov.yaml` or `.checkov.yml` in the scanned directory ([checkov/common/util/config_utils.py:8-14](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/util/config_utils.py#L8-L14)). Flags include `--list`, `--check`, `--skip-check`, `--soft-fail`, `--hard-fail-on` and `--download-external-modules` ([CLI Command Reference](https://github.com/bridgecrewio/checkov/blob/3.4.14/docs/2.Basics/CLI%20Command%20Reference.md)).
- **Output.** `cli`, `csv`, `cyclonedx`, `cyclonedx_json`, `spdx`, `json`, `junitxml`, `github_failed_only`, `gitlab_sast`, `sarif`.
- **Inline suppression.** `checkov:skip=<ID>:<reason>`, `bridgecrew:skip=` and `cortex:skip=` ([checkov/common/comment/enum.py:3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/comment/enum.py#L3)). The comment must sit inside the resource block ([context_parsers/base_parser.py:125-127](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/terraform/context_parsers/base_parser.py#L125-L127)). A skip without a reason gets "No comment provided" (line 102).
- **Refusing suppression.** The CLI reference lists no flag that turns inline skips off.
- **OpenTofu.** The Terraform parser takes `.tf`, `.tf.json` and `.hcl` files ([tf_parser.py:105](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/terraform/tf_parser.py#L105)); `.tofu` is not in the list.
- **Distribution.** PyPI, with a PEP 740 attestation whose publisher is the GitHub repository bridgecrewio/checkov, workflow `build.yml`. The GitHub release has no assets.

## conftest v0.71.1 and OPA

- **Model.** conftest runs Rego policies from OPA (go.mod: OPA v1.21.1) against structured files. HCL is converted with hcl2json v0.6.7. Policies are written by the user; there is no built-in Terraform rule set.
- **Line numbers.** The GitHub output writes every finding at `Line: json.Number("1")` ([output/github.go:54](https://github.com/open-policy-agent/conftest/blob/v0.71.1/output/github.go#L54)).
- **Exceptions.** Policies can declare `exception` rules; exceptions are counted in their own tally ([docs/exceptions.md](https://github.com/open-policy-agent/conftest/blob/v0.71.1/docs/exceptions.md)). There is no inline comment syntax in the scanned file.
- **Plan input.** Azure Verified Modules run conftest on `terraform show -json tfplan` output for each example ([Invoke-AvmTerraformCheckPolicy.ps1](https://github.com/Azure/azure-verified-modules-tools/blob/d61154016906f5bb6602e1226aea748acda32a8d/src/Avm.Authoring/Engines/Terraform/Invoke-AvmTerraformCheckPolicy.ps1)).
- **HCP Terraform.** HCP Terraform policies can be written as "Terraform policy: Native HCL-based policy framework", "Sentinel: HashiCorp's policy-as-code framework" or "OPA: Open Policy Agent with Rego language" ([policy enforcement](https://developer.hashicorp.com/terraform/cloud-docs/policy-enforcement), read 2026-12-13).

## terraform-docs v0.25.1

- Generates module documentation (inputs, outputs, providers, requirements) from HCL. Config file: "The default name of the configuration file is `.terraform-docs.yml`." ([docs/user-guide/configuration.md:19](https://github.com/terraform-docs/terraform-docs/blob/v0.25.1/docs/user-guide/configuration.md#L19)).
- `--output-check` "check if content of output file is up to date (default false)"; `--output-mode` is `inject` or `replace` ([docs/reference/terraform-docs.md:28-30](https://github.com/terraform-docs/terraform-docs/blob/v0.25.1/docs/reference/terraform-docs.md#L28-L30)).
- It is a generator, so it has no rules and no suppression syntax.

## pre-commit-terraform v1.110.0

A pre-commit hook collection. Hook IDs in the [README](https://github.com/antonbabenko/pre-commit-terraform) (read 2026-12-13) include `terraform_fmt`, `terraform_validate`, `terraform_tflint`, `terraform_docs`, `terraform_providers_lock`, `terraform_trivy`, `terraform_checkov`, `terrascan`, `tfupdate`, `infracost_breakdown`, `terraform_wrapper_module_for_each` and Terragrunt hooks. The README marks `checkov`, `terraform_docs_replace` and `terraform_tfsec` as deprecated.

## Deprecated and archived scanners

| Tool | Last release | State | Statement |
| --- | --- | --- | --- |
| tfsec | v1.28.14, 2025-05-02 | not archived | README heading "tfsec to Trivy Migration" ([README](https://github.com/aquasecurity/tfsec)) |
| Terrascan | v1.19.9, 2024-09-18 | archived; archival commit dafb3e0 on 2025-11-20 | "This project is no longer maintained." ([README](https://github.com/tenable/terrascan)) |
| Regula | v3.2.1, 2023-02-16 | archived; notice commit 259c10a on 2024-09-03 | "Regula is no longer actively maintained." ([README](https://github.com/fugue/regula)) |

Trivy still parses `tfsec:ignore` comments (see the Trivy section).

## Suppression and supply chain at a glance

| Tool | Inline suppression | Can the config refuse it? | Rule IDs in output | Network use | Signed releases |
| --- | --- | --- | --- | --- | --- |
| `terraform validate` | none | n/a | no rule IDs | provider install at `init` | SHA256SUMS + GPG |
| `tofu` `-lint` (experimental) | not checked | n/a | `core:*` IDs | provider install at `init` | SHA256SUMS + cosign + GPG |
| TFLint | `tflint-ignore`, `tflint-ignore-file` | yes, `ignorable = false` per rule | yes | `--init` only; AWS deep checks | keyless cosign on checksums |
| Trivy | `trivy:ignore`, `tfsec:ignore`, with `exp:` and `ws:` | no flag | yes | checks bundle every 24 h; remote modules | sigstore bundles; immutable release |
| Checkov | `checkov:skip`, `bridgecrew:skip`, `cortex:skip` | no flag in the CLI reference | yes | `--download-external-modules` | PyPI attestation |
| conftest | none; `exception` rules in policy | n/a | policy-defined | none needed for local policies | not checked |
| terraform-docs | n/a | n/a | n/a | none | not checked |

## Overlap

Which tools cover each class of finding, from the rule lists above. A dash means no rule found in that tool's list.

| Finding | Engine | TFLint terraform ruleset | TFLint cloud rulesets | Trivy | Checkov | conftest/OPA | terraform-docs |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Formatting | `fmt -check` | `comment_syntax` only | - | - | - | - | - |
| Syntax, types, unknown attributes | `validate` | parse errors | - | - | - | - | - |
| Deprecated syntax | `validate` warnings; `deprecated` attribute (1.15) | `deprecated_index`, `deprecated_interpolation`, `deprecated_lookup` | - | - | - | - | - |
| Unpinned module source | - | `module_pinned_source`, `module_version` | - | - | `CKV_TF_1`, `CKV_TF_2` | user policy | - |
| Missing provider or Terraform version constraint | lockfile records providers | `required_providers`, `required_version` | - | - | - | user policy | lists them |
| Undocumented or untyped variables and outputs | - | `documented_*`, `typed_variables` | - | - | - | user policy | writes the docs; `--output-check` |
| Unused code | `tofu` `-lint`: `core:unused-variable`, `core:unused-local` | `unused_declarations`, `unused_required_providers` | - | - | - | - | - |
| Invalid argument values (instance types, regions) | provider-defined validation, where the provider has it | - | most rules | - | - | - | - |
| Cloud security misconfiguration | - | - | - | yes | yes | user policy | - |
| Organization policy (tags, regions, naming) | Terraform Policy (1.17) | `naming_convention` | `aws_resource_missing_tags` (aws) | custom Rego | custom Python or YAML | yes | - |
