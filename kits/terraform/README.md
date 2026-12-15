# Terraform kit

Checks Terraform and OpenTofu code: modules, providers and the root modules that hold state. Targets OpenTofu 1.13.11 or Terraform 1.17.3, TFLint 0.66.0 and its AWS, Azure and Google rulesets, and nothing older.

**The one rule:** what runs at apply is pinned and reviewed in the code. Providers sit in a committed lock file, modules at an exact version or commit, and state in a backend that locks.

| File | What it is |
| --- | --- |
| `decisions.yaml` | The engines, the TFLint pin, the platforms a lock file covers, and the kit's own checks, each with its reason. |
| `rules/<ruleset>.yaml` | Every rule of each TFLint ruleset, on or off with a reason: terraform (20), aws (1,584), google (393), azurerm (188). |
| `testdata/rules/` | The rule names each pinned binary reports. `refresh-rules.sh` writes them; the tests fail on a rule that is not decided, or decided and gone. |
| `testdata/fixtures/` | A project that must be flagged (`want.txt` lists every finding) and one that must pass. |

## Engine

A project names its engine; there is no default, because the two read the lock file's providers from different registries.

```yaml
terraform:
  engine: opentofu        # or terraform
  rulesets: [aws]         # aws, azurerm, google
  platforms: [linux_amd64, linux_arm64, darwin_arm64]   # the default
  exceptions:
    - rule: aws_s3_bucket_name
      path: ^legacy/main\.tf$
      why: The bucket was named before the rule existed and cannot be renamed.
```

OpenTofu is the recommendation for a new project: MPL-2.0, its `init` writes every platform's checksums into the lock file, and it encrypts state and plans itself. Terraform is a full choice: most surveyed repositories run it (117 of 150).

## What kit check runs

| Step | What it does |
| --- | --- |
| `kit sync` | Renders `.tflint.hcl` from the terraform section. Every rule is off unless the kit turns it on, and each one it turns on has `ignorable = false`, so a comment cannot turn it off. |
| `terraform checks` | The kit's own checks, below. |
| `terraform fmt` | The engine's `fmt -check` over the tracked `.tf`, `.tfvars` and `.tftest.hcl` files. |
| `tflint` | TFLint in each directory with configuration, with the ruleset binaries on `PATH` and no download. It checks that each binary is the pinned release. |
| `terraform validate` | The engine's `validate` in each directory with a lock file, offline, with the providers and modules `kit audit` installed. Errors and warnings fail. |

`kit audit` runs `terraform init`: for each directory with a lock file, it installs the providers the lock file pins and the modules the code calls into the user cache, and never writes the lock file. CI runs `kit audit` before `kit check` in the same job.

The checks read only what git tracks, and skip `testdata` folders.

## The kit's own checks

| Check | Fails on |
| --- | --- |
| `lock-file` | A root module (a directory with a backend or `cloud` block) with providers and no tracked `.terraform.lock.hcl`; a provider from the other engine's registry; fewer `h1:` checksums than platforms. |
| `state-locking` | `local` and `inmem` backends; `s3` without `use_lockfile = true`, `http` without `lock_address`, `oss` without `tablestore_table`, `consul` with `lock = false`. A partial backend block passes when every `*.tfbackend` file next to it sets the lock. |
| `module-source-pin` | A git or Mercurial module source without `?ref=` set to a full commit ID. |
| `literal-pins` | A variable, local or function in a module's `source` or `version`, a provider requirement, or `required_version`. |
| `secret-variables` | A `sensitive` or `ephemeral` variable with a default; a variable named like a secret (`password`, `token`, `api_key` …) that is neither. |
| `state-in-git` | Tracked state, state backups, or files under `.terraform/`. |
| `inline-suppression` | `tflint-ignore`, `trivy:ignore`, `tfsec:ignore`, `checkov:skip`, `bridgecrew:skip` and `kics-scan` comments. |
| `tofu-files` | `.tofu`, `.tofu.json` and `.tofutest.hcl` files, which TFLint does not read. |
| `validate` | Names `validate`'s findings, so an exception can lift one by its text. |

An exception names one rule or one check, a `path` or a `text` pattern, and `why`. One that lifts nothing fails.

## Why no security scanner

None meets the bar: offline, maintained, every check listable so each can be decided, and ignore comments the kit can refuse.

- **Trivy** (`trivy config`, v0.77.0): it downloads remote modules and cannot be told not to (`docs/guide/coverage/iac/terraform.md:43` at v0.77.0). With the network blocked it skipped them and passed: 8 findings instead of 11, exit 0. It has no command that lists its checks. The project was compromised in March 2026 (GHSA-69fq-xp46-6x23), and the Docker and Kubernetes kits refuse it for that.
- **tfsec** is deprecated in favor of Trivy; **Terrascan** and **Regula** are archived; **Checkov** and **KICS** publish no release binaries (Checkov is on PyPI alone).

The `inline-suppression` check refuses their comments already, so a scanner added later starts with no hidden exceptions.

## Known limits

- The `h1:` count says how many platforms a lock file covers, not which. `validate` proves the platform it runs on.
- A module no root module calls is linted and formatted, not validated.
- The AWS, Azure and Google rules check values against the provider SDKs of their release; a value newer than the release is flagged until the ruleset moves.
- Archive module sources (HTTP, S3, GCS) are not checked for a pin.
- `terraform test` does not run: a test with real providers creates infrastructure.

## Change a pin

1. Move the release in `decisions.yaml` or `rules/<ruleset>.yaml`, and in `tools/tools.tsv` and `tools/macos.sh`.
2. Install it and run `sh kits/terraform/refresh-rules.sh`.
3. `go test ./kits/terraform/` names every rule that is new or gone: decide each one.
