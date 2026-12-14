# Tools

The tools that lint, audit, pin, update and govern GitHub Actions workflows, and the GitHub platform features that do the same work. Snapshot basis and method: [README.md](README.md).

Each section names its sources. Repository files are cited at the release tag named in the section, so a link and its line numbers stay valid. Release dates, licenses and last commits come from the GitHub REST API on 2026-12-13. Release integrity was read from the release assets and from the GitHub attestations API (`GET /repos/{owner}/{repo}/attestations/{digest}`) for the Linux x86-64 asset.

## Summary

| Tool | Kind | Release on 2026-12-13 | License | Rules | Output | Inline suppression | Network | Release integrity |
| --- | --- | --- | --- | ---: | --- | --- | --- | --- |
| [actionlint](#actionlint) | workflow linter | v1.7.12, 2026-03-30 | MIT | 38 check groups | text, Go template (JSON, SARIF template) | none documented; `-ignore` regex and config `ignore` | offline | `checksums.txt`; SLSA v1 provenance attestation |
| [zizmor](#zizmor) | workflow security auditor | v1.33.1, 2026-11-22 | MIT | 42 audits | plain, JSON, SARIF, GitHub annotations | `# zizmor: ignore[audit]`; refused with `--no-ignores` | offline by default; 4 audits need the GitHub API | immutable release; SLSA v1 provenance and release attestations |
| [poutine](#poutine) | CI pipeline scanner | v1.1.6, 2026-05-22 | Apache-2.0 | 13 rules | pretty, JSON, SARIF | none documented; `skip` in config, `--skip` flag | local scan offline; remote scans need a token; daily version check | immutable release; checksums with a Sigstore bundle; release attestation |
| [octoscan](#octoscan) | workflow vulnerability scanner | v0.1.7, 2026-03-30 | GPL-3.0 | 17 rules (4 debug) | JSON, SARIF, Go template | none documented; `--ignore` regex, `--disable-rules` | offline except `repo-jacking` | 2 binaries, no checksum file or attestation |
| [CodeQL for Actions](#codeql-for-github-actions) | code scanning queries | CodeQL 2.27.6 | MIT (queries) | 25 queries + 9 experimental | SARIF (code scanning) | code scanning dismissal | runs in code scanning | n/a |
| [OpenSSF Scorecard](#openssf-scorecard) | repository posture checks | v5.7.0, 2026-11-19 | Apache-2.0 | 20 checks | default, JSON, probe, in-toto; SARIF when enabled | none; `scorecard.yml` annotations add context | needs GitHub API | checksums; SLSA provenance as an in-toto JSONL asset |
| [harden-runner](#stepsecurity-harden-runner) | runtime monitor and egress filter | v2.24.0, 2026-12-02 | Apache-2.0 | n/a | StepSecurity Insights page | n/a | sends telemetry to StepSecurity | immutable release |
| [gh-actions-lock](#github-workflow-dependency-lockfiles) | lockfile generator | v0.5.1, 2026-11-19 | MIT | n/a | text, JSON | n/a | needs GitHub API, except `--verify-local` | immutable release; SLSA v1 provenance and release attestations |
| [pinact](#pinact) | SHA pinner | v5.0.2, 2026-10-25 | MIT | n/a | text, SARIF | `--exclude` and config | `--no-api` offline check | immutable release; checksums with Sigstore bundle; SBOMs; SLSA v1 provenance |
| [ratchet](#ratchet) | SHA pinner | v0.12.0, 2026-07-18 | Apache-2.0 | n/a | rewritten file | `# ratchet:exclude` | needs network to resolve | SLSA v1 provenance attestation |
| [frizbee](#frizbee) | SHA pinner (actions and images) | v0.1.12, 2026-11-17 | Apache-2.0 | n/a | rewritten file | config `exclude` lists | needs network to resolve | checksums; per-asset Sigstore bundles; SBOMs; in-toto JSONL provenance |
| [secure-repo](#stepsecurity-secure-repo) | fix generator | v1.14.0, 2026-12-01 | AGPL-3.0 | 8 fixes | pull request | n/a | hosted service | immutable release, no assets |
| [Dependabot](#dependabot) | update bot | GitHub service | n/a | n/a | pull requests | `ignore` in config | GitHub service | n/a |
| [Renovate](#renovate) | update bot | 45.32.3, 2026-12-13 | AGPL-3.0 | n/a | pull requests | `packageRules`, `ignoreDeps` | needs registry and GitHub API | immutable release |

## actionlint

Source: [rhysd/actionlint v1.7.12](https://github.com/rhysd/actionlint/tree/v1.7.12), released 2026-03-30. The last commit on `main` is dated 2026-04-19. 4,483 stars.

- **Scope.** `docs/checks.md` says actionlint "focuses on catching mistakes in workflow files" and points to yamllint for style checks ([checks.md:47-48](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md?plain=1#L47-L48)).
- **Configuration.** An optional `actionlint.yaml` or `actionlint.yml` in `.github` holds `self-hosted-runner.labels`, `config-variables` and `paths.<glob>.ignore`, a list of regular expressions matched against error messages ([config.md:10-60](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/config.md?plain=1#L10-L60)).
- **Suppression.** The `-ignore` flag filters errors "by messages using regular expression" ([usage.md:28-35](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/usage.md?plain=1#L28-L35)). The usage and configuration docs describe no inline comment for actionlint's own checks; shellcheck directives inside `run:` scripts reach the shellcheck integration.
- **External linters.** `-shellcheck=` and `-pyflakes=` with an empty value turn off those integrations ([usage.md:37-42](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/usage.md?plain=1#L37-L42)).
- **Output.** `-format` takes a Go template; `{{json .}}` gives JSON, and the docs ship a SARIF template in `testdata/format/sarif_template.txt` ([usage.md:45-120](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/usage.md?plain=1#L45-L120)).
- **Network.** Popular action inputs come from a bundled dataset; actionlint "can check popular actions without fetching any `action.yml` of the actions from the remote" ([checks.md:1871](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md?plain=1#L1871)).
- **Distribution.** Homebrew, Chocolatey, Scoop, Winget, Arch, Nix, Go install, Docker and release binaries. Each release has `actionlint_<version>_checksums.txt`. Since v1.7.11 the artifacts carry GitHub artifact attestations, verified with `gh attestation verify -R rhysd/actionlint <file>` ([install.md:111-115](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/install.md?plain=1#L111-L115)). The macOS binary is unsigned ([install.md:82](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/install.md?plain=1#L82)). The v1.7.12 release is not marked immutable.

The checks, as listed at the top of [checks.md](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md):

| Check | Check |
| --- | --- |
| Unexpected keys | Webhook events validation |
| Missing required keys or key duplicates | Workflow dispatch event validation |
| Unexpected empty mappings | Glob filter pattern syntax validation |
| Unexpected mapping values | CRON syntax and IANA timezone string check at `schedule:` |
| Syntax check for expression `${{ }}` | Runner labels |
| Type checks for expression syntax in `${{ }}` | Action format in `uses:` |
| Contexts and built-in functions | Local action inputs validation at `with:` |
| Contextual typing for `steps.<step_id>` objects | Popular action inputs validation at `with:` |
| Contextual typing for `matrix` object | Outdated popular actions detection at `uses:` |
| Contextual typing for `needs` object | Shell name validation at `shell:` |
| Strict type checks for comparison operators | Job ID and step ID uniqueness |
| shellcheck integration for `run:` | Hardcoded credentials |
| pyflakes integration for `run:` | Environment variable names |
| Script injection by potentially untrusted inputs | Permissions |
| Job dependencies validation | Reusable workflows |
| Matrix values | ID naming convention |
| Availability of contexts and special functions | Deprecated workflow commands |
| Constant conditions at `if:` | Action metadata syntax validation |
| Deprecated inputs usage | YAML anchors |

- The `Permissions` check validates scope names and values (its example reports `unknown permission scope "check"` for `check: write`); it does not judge whether a permission is excessive ([checks.md:2105-2157](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md?plain=1#L2105-L2157)).
- "Outdated popular actions" reports actions whose runtime is no longer supported, not newer versions: "this check doesn't report that the action version is up-to-date" ([checks.md:1906-1912](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md?plain=1#L1906-L1912)).
- `Deprecated workflow commands` flags `set-output` and similar commands ([checks.md:2734-2770](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md?plain=1#L2734-L2770)).

## zizmor

Source: [zizmorcore/zizmor v1.33.1](https://github.com/zizmorcore/zizmor/tree/v1.33.1), released 2026-11-22 as an immutable release. The audit list is published at [docs.zizmor.sh/audits](https://docs.zizmor.sh/audits/) from [`docs/audits.md`](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/audits.md). The last commit on `main` is dated 2026-12-10. 7,303 stars.

### Audits

The 42 audits of `docs/audits.md` at v1.33.1. **Type**, **Introduced**, **Offline**, **Auto-fix** and **Configurable** are the columns of each audit's own table: `safe` and `unsafe` stand for the legend's "_Safe_ auto-fixes" and "_Unsafe_ auto-fixes". **Persona** is `regular` unless the audit's section says it is pedantic-only. **Meaning** is the opening sentence or sentences of the audit's section, verbatim.

| Audit | Type | Introduced | Offline | Auto-fix | Configurable | Persona | Meaning |
| --- | --- | --- | --- | --- | --- | --- | --- |
| `adhoc-packages` | Workflow, Action | v1.26.0 | yes | no | no | regular | Detects `run:` steps that install or manipulate packages in an ad-hoc manner, i.e. outside of a managed and locked manifest. |
| `anonymous-definition` | Workflow, Action | v1.10.0 | yes | no | no | pedantic | Detects workflows or action definitions that lack a `name:` field. |
| `archived-uses` | Workflow, Action | v1.19.0 | yes | no | no | regular | Detects `uses:` clauses that reference archived repositories. |
| `artipacked` | Workflow | v0.1.0 | yes | unsafe | no | regular | Detects local filesystem `git` credential storage on GitHub Actions, as well as potential avenues for unintentional persistence of credentials in artifacts. |
| `bot-conditions` | Workflow | v1.2.0 | yes | safe | no | regular | Detects potentially spoofable bot conditions. |
| `cache-poisoning` | Workflow | v0.10.0 | yes | unsafe | no | regular | Detects two common cache-poisoning primitives in GitHub Actions: potentially compromised reads from caches within release workflows, and potentially compromised writes to caches via privileged triggers. |
| `concurrency-limits` | Workflow | v1.16.0 | yes | no | no | pedantic | Detects insufficient concurrency limits in workflows. |
| `dangerous-triggers` | Workflow | v0.1.0 | yes | no | no | regular | Detects fundamentally dangerous GitHub Actions workflow triggers. |
| `dangerous-checkout` | Workflow, Action | v1.33.0 | yes | no | no | regular | Detects dangerous Git checkout patterns. |
| `dependabot-cooldown` | Dependabot | v1.15.0 | yes | safe | yes | regular | Detects missing or insufficient `cooldown` settings in Dependabot configuration files. |
| `dependabot-execution` | Dependabot | v1.15.0 | yes | unsafe | no | regular | Detects usages of `insecure-external-code-execution` in Dependabot configuration files. |
| `excessive-permissions` | Workflow | v0.1.0 | yes | no | no | regular | Detects excessive permissions in workflows, both at the workflow level and individual job levels. |
| `forbidden-uses` | Workflow, Action | v1.6.0 | yes | no | yes | regular | An opt-in audit for denylisting/allowlisting specific `uses:` clauses. Not enabled by default. |
| `github-app` | Workflow, Action | v1.25.0 | yes | no | no | regular | Detects dangerous usages of GitHub App installation tokens. |
| `github-env` | Workflow, Action | v0.6.0 | yes | no | no | regular | Detects dangerous writes to the `GITHUB_ENV` and `GITHUB_PATH` environment variables. |
| `hardcoded-container-credentials` | Workflow | v0.1.0 | yes | no | no | regular | Detects Docker credentials (usernames and passwords) hardcoded in various places within workflows. |
| `impostor-commit` | Workflow, Action, pre-commit | v0.1.0 | no | safe | no | regular | Detects commits within a repository Git's network that are not present on the repository itself, also known as "impostor" commits. |
| `insecure-commands` | Workflow, Action | v0.5.0 | yes | unsafe | no | regular | Detects opt-in for executing insecure workflow commands. |
| `insecure-url-scheme` | pre-commit | v1.29.0 | yes | no | no | regular | Detects uses of insecure schemes in URLs. Limited to `repo:` fields in pre-commit configuration files. |
| `known-vulnerable-actions` | Workflow, Action | v0.1.0 | no | unsafe | no | regular | Detects actions with known, publicly disclosed vulnerabilities that are tracked in the GitHub Advisories database. Examples of commonly disclosed vulnerabilities in GitHub Actions include credential disclosure and code injection via template injection. |
| `misfeature` | Workflow, Action | v1.21.0 | yes | no | no | regular | Checks for usages of GitHub Actions features that are considered "misfeatures." |
| `obfuscation` | Workflow, Action | v1.7.0 | yes | unsafe | no | regular | Checks for obfuscated usages of GitHub Actions features. |
| `overprovisioned-secrets` | Workflow, Action | v1.3.0 | yes | no | no | regular | Detects excessive sharing of the `secrets` context. |
| `ref-confusion` | Workflow, Action | v0.1.0 | no | no | no | regular | Detects actions that are pinned to confusable symbolic refs (i.e. branches or tags). |
| `ref-version-mismatch` | Workflow, Action | v1.14.0 | yes | unsafe | no | missing comments: pedantic | Detects `uses:` clauses where a hash-pinned action's version comment (used by tools like Dependabot) is mismatched with the pinned commit, or missing entirely. |
| `secrets-inherit` | Workflow | v1.1.0 | yes | no | no | regular | Detects excessive secret inheritance between calling workflows and reusable (called) workflows. |
| `secrets-outside-env` | Workflow | v1.23.0 | yes | no | no | regular | Detects usage of the `secrets` context in jobs without a dedicated environment. |
| `self-hosted-runner` | Workflow | v0.1.0 | yes | no | no | pedantic (usage.md: auditor) | Detects self-hosted runner usage within workflows. |
| `self-repository` | Workflow, Action | v1.30.0 | yes | unsafe | no | regular | Detects uses of in-repo actions or reusable workflows that don't use GitHub's dedicated "self-repository" syntax. |
| `stale-action-refs` | Workflow, Action | v1.7.0 | no | no | no | pedantic | Checks for `uses:` clauses which pin an action using a SHA reference, but where that reference does not point to a Git tag. |
| `superfluous-actions` | Workflow, Action | v1.23.0 | yes | no | no | regular | Detects actions that are known to be "superfluous," i.e. perform an operation already provided by GitHub's own runner images. |
| `template-injection` | Workflow, Action | v0.1.0 | yes | unsafe | no | regular | Detects potential sources of code injection via template expansion. |
| `typosquat-uses` | Workflow, Action, pre-commit | v1.26.0 | yes | no | no | regular | Detects `uses:` clauses and pre-commit `repo:` URLs whose GitHub `owner/repo` slug is a close textual variant of a well-known action or hook repository, but is owned by a different account. |
| `undocumented-permissions` | Workflow | v1.13.0 | yes | no | no | pedantic | Detects explicit permissions blocks that lack explanatory comments. |
| `unpinned-images` | Workflow, Action | v1.7.0 | yes | no | no | regular | Checks for `container.image` values where the image is not pinned by either a tag (other than `latest`) or SHA256. |
| `unpinned-tools` | Workflow, Action | v1.25.0 | yes | no | no | regular | Detects certain `uses:` steps where the referenced action may use an unpinned external tool at runtime. |
| `unpinned-uses` | Workflow, Action | v0.4.0 | yes | unsafe | yes | regular | Detects "unpinned" `uses:` clauses. |
| `unredacted-secrets` | Workflow, Action | v1.4.0 | yes | no | no | regular | Detects potential secret leakage via redaction failures. |
| `unsound-condition` | Workflow, Action | v1.12.0 | yes | safe | no | regular | Detects conditions that are inadvertently always true despite containing an expression that should control the evaluation. |
| `unsound-contains` | Workflow | v1.7.0 | yes | no | no | regular | Detects conditions that use the `contains()` function in a way that can be bypassed. |
| `unsound-ternary` | Workflow, Action | v1.26.0 | yes | no | no | regular | Detects GitHub Actions expressions that use `&&` and `||` as a pseudo-ternary when the "true" value can evaluate to a falsy value. |
| `use-trusted-publishing` | Workflow | v0.1.0 | yes | no | no | regular | Detects packaging workflows that could use Trusted Publishing. |

Counts from the table: 4 audits do not work offline (`impostor-commit`, `known-vulnerable-actions`, `ref-confusion`, `stale-action-refs`); 5 are pedantic-only; 3 are configurable (`dependabot-cooldown`, `forbidden-uses`, `unpinned-uses`); 4 offer safe auto-fixes and 10 offer unsafe ones.

### Defaults that changed

- `unpinned-uses`: "By default, this audit applies a blanket hash-pinning policy: all actions must be pinned by SHA reference." Since v1.20.0 (released 2026-01-06) this covers `actions/*` too; the earlier ref-pin allowance for first-party actions needs configuration ([audits.md:2268-2278](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/audits.md?plain=1#L2268-L2278)). Policies per pattern are `hash-pin`, `ref-pin` or `any`.
- `dependabot-cooldown`: the minimum accepted `default-days` is `rules.dependabot-cooldown.config.days`, default `7`; the section notes that Dependabot's own default is three days ([audits.md:605-635](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/audits.md?plain=1#L605-L635)).

### Operating modes and network

[usage.md:162-211](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md?plain=1#L162-L211) defines three modes:

- **Offline**: "`zizmor` will not access the Internet, will not fetch remote repositories, and will not perform any audits that require online access". Selected by `--offline` or `ZIZMOR_OFFLINE`, and by default when no token is set.
- **Online**: selected when `GH_TOKEN`, `GITHUB_TOKEN` or `ZIZMOR_GITHUB_TOKEN` is set, or with `--gh-token`.
- **Online sans audits**: `--no-online-audits` or `ZIZMOR_NO_ONLINE_AUDITS`; remote inputs are fetched but online audits are skipped.

### Personas

[usage.md:643-735](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md?plain=1#L643-L735): `regular` (default, "high-signal, low-noise, actionable security findings"), `pedantic` (adds "*code smells*"; alias `--pedantic`) and `auditor` ("*everything* flagged by `zizmor`, including findings that are likely to be false positives"). The usage page names `self-hosted-runner` as an audit that "*only* produce[s] auditor-level results"; its own section in audits.md calls it pedantic-only.

### Suppression and its refusal

- Inline: `# zizmor: ignore[rulename]`, several rules comma-separated, with an optional trailing explanation. The comment must be a YAML comment inside the finding's span; one inside a block literal does not count ([usage.md:855-902](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md?plain=1#L855-L902)).
- Configuration: `zizmor.yml` with `rules.<id>.ignore` entries of the form `file.yml:line:col`, `rules.<id>.disable: true` (v1.13.0+), `rules.<id>.config`, and `rules.<id>.remap.severity` (v1.25.0+). The configuration page calls `disable` "a **measure of last resort**" because disabled rules do not appear in suppressed counts ([configuration.md:111-228](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/configuration.md?plain=1#L111-L228)).
- Refusal: `--no-ignores` (v1.25.0, released 2026-05-14) "disable[s] all ignore comments and configurations when reporting findings" ([release-notes.md:500-501](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/release-notes.md?plain=1#L500-L501); [usage.md:960-975](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md?plain=1#L960-L975)).

### Output

`--format=plain` (default), `json` (alias of `json-v1`), `sarif` and `github` annotations. In SARIF mode zizmor does not use the finding exit codes 11-14 ([usage.md:250-640](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md?plain=1#L250-L640)).

### Workflow lockfiles

Support for GitHub's workflow lockfiles arrived in v1.32.0 (released 2026-11-02) and is marked experimental: "`zizmor`'s support for workflow lockfiles is currently **experimental**." The limitations it lists: lockfiles cannot lock reusable workflow calls or composite action definitions, which `unpinned-uses` still flags ([usage.md:1167-1210](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/usage.md?plain=1#L1167-L1210)). v1.33.0 made `impostor-commit` and `ref-confusion` lockfile-aware ([release-notes.md:20-34](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/release-notes.md?plain=1#L20-L34)).

### Distribution

Homebrew, PyPI, crates.io, Docker, Conda, Nix, Arch, Chimera and Alpine ([installation.md](https://github.com/zizmorcore/zizmor/blob/v1.33.1/docs/installation.md)). Release binaries exist for five targets; the installation page says "Binaries are provided on a best-effort basis". The Linux x86-64 asset of v1.33.1 has a SLSA v1 provenance attestation and a GitHub release attestation. The [zizmor-action](https://github.com/zizmorcore/zizmor-action) wrapper (MIT) is at v0.9.2, released 2026-11-24 as an immutable release.

## poutine

Source: [boostsecurityio/poutine v1.1.6](https://github.com/boostsecurityio/poutine/tree/v1.1.6) by BoostSecurity, released 2026-05-22 as an immutable release. The last commit on `main` is dated 2026-12-08. Supported platforms: GitHub Actions, GitLab pipelines, Azure DevOps and Pipelines as Code Tekton ([README.md:28-34](https://github.com/boostsecurityio/poutine/blob/v1.1.6/README.md?plain=1#L28-L34)).

| Rule | Title |
| --- | --- |
| `confused_deputy_auto_merge` | Confused Deputy Auto-Merge |
| `debug_enabled` | CI Debug Enabled |
| `default_permissions_on_risky_events` | Default permissions used on risky events |
| `github_action_from_unverified_creator_used` | Github Action from Unverified Creator used |
| `if_always_true` | If condition always evaluates to true |
| `injection` | Injection with Arbitrary External Contributor Input |
| `job_all_secrets` | Job uses all secrets |
| `known_vulnerability_in_build_component` | Build Component with a Known Vulnerability used |
| `known_vulnerability_in_build_platform` | Build Platform with a Known Vulnerability used |
| `pr_runs_on_self_hosted` | Pull Request Runs on Self-Hosted GitHub Actions Runner |
| `unpinnable_action` | Unpinnable CI component used |
| `untrusted_checkout_exec` | Arbitrary Code Execution from Untrusted Code Changes |
| `unverified_script_exec` | Unverified Script Execution |

Titles are the `title:` fields of [`docs/content/en/rules/`](https://github.com/boostsecurityio/poutine/tree/v1.1.6/docs/content/en/rules); the rules are Rego files in [`opa/rego/rules/`](https://github.com/boostsecurityio/poutine/tree/v1.1.6/opa/rego/rules).

- **Configuration.** `.poutine.yml` in the working directory or `.github/poutine.yml`; `--config` overrides both. Keys include `include` (custom Rego rule directories), `rulesConfig`, `skip`, `allowedRules` and `ignoreForks` ([.poutine.sample.yml](https://github.com/boostsecurityio/poutine/blob/v1.1.6/.poutine.sample.yml)).
- **Suppression.** "Acknowledging" a finding is a `skip` entry matching `job`, `level`, `osv_id`, `path`, `purl` or `rule`, or the `--skip <rule>` flag ([README.md:208-264](https://github.com/boostsecurityio/poutine/blob/v1.1.6/README.md?plain=1#L208-L264)). The README documents no inline comment.
- **Output.** `--format` pretty (default), `json` or `sarif`; `--fail-on-violation` exits 10 ([README.md:105-118](https://github.com/boostsecurityio/poutine/blob/v1.1.6/README.md?plain=1#L105-L118)).
- **Network.** `analyze_local` reads a checkout. `analyze_repo` and `analyze_org` need a token. By default poutine "reaches out at most once every 24 hours to check whether a newer release is available", sending its version, an anonymous instance ID and an invocation count; `--disable-version-check` turns this off ([README.md:123-129](https://github.com/boostsecurityio/poutine/blob/v1.1.6/README.md?plain=1#L123-L129)). OSV advisories for the known-vulnerability rules are bundled in `opa/rego/external/osv.rego`.
- **Distribution.** Homebrew, Docker (`ghcr.io/boostsecurityio/poutine`), a GitHub Action and release archives with `checksums.txt` and `checksums.txt.sigstore.json`. The README has a placeholder "TODO: cosign verify instructions?" ([README.md:42](https://github.com/boostsecurityio/poutine/blob/v1.1.6/README.md?plain=1#L42)).

## octoscan

Source: [synacktiv/octoscan v0.1.7](https://github.com/synacktiv/octoscan/tree/v0.1.7) by Synacktiv, released 2026-03-30. The last commit on `main` is dated 2026-12-01 (a Dependabot pull request). Two of its rules state they come from actionlint.

Rules, from the `octoscan scan --list-rules` output in [README.md:142-182](https://github.com/synacktiv/octoscan/blob/v0.1.7/README.md?plain=1#L142-L182):

| Rule | Description |
| --- | --- |
| `shellcheck` | Checks for shell script sources in "run:" using shellcheck |
| `credentials` | Checks for credentials in "services:" configuration |
| `dangerous-action` | Check for dangerous actions. |
| `dangerous-checkout` | Check for dangerous checkout. |
| `expression-injection` | Check for expression injection. |
| `dangerous-write` | Check for dangerous write operation on $GITHUB_OUTPUT or $GITHUB_ENV. |
| `local-action` | Check for local actions. |
| `runner-label` | Checks for GitHub-hosted and preset self-hosted runner labels in "runs-on:" |
| `unsecure-commands` | Check 'ACTIONS_ALLOW_UNSECURE_COMMANDS' env variable. |
| `known-vulnerability` | Check for known vulnerabilities. |
| `bot-check` | Check for if statements that are based on a bot identity. |
| `dangerous-artefact` | Check for workflow that upload artefacts containing sensitive files. |
| `debug-external-trigger` | Check for workflow that can be externally triggered. |
| `debug-artefacts` | Check for workflow that upload artefacts. |
| `debug-js-exec` | Check for workflow that execute system commands in JS scripts. |
| `debug-oidc-action` | Check for OIDC actions. |
| `repo-jacking` | Verify that external actions are pointing to a valid GitHub user or organization. |

The listing has 17 entries; the README also documents an `oidc-action` rule that is "now a debug rule" ([README.md:367-371](https://github.com/synacktiv/octoscan/blob/v0.1.7/README.md?plain=1#L367-L371)), which is the `debug-oidc-action` entry above. Debug rules run only with `--debug-rules`.

- **Configuration and suppression.** `--disable-rules`, `--enable-rules` (which disables all others), `--ignore <regex>` on messages, `--filter-triggers` (for example `external`) and `--config-file` ([README.md:108-131](https://github.com/synacktiv/octoscan/blob/v0.1.7/README.md?plain=1#L108-L131)). No inline comment is documented.
- **Output.** `--format` json, sarif, or a Go template in actionlint's syntax.
- **Network.** "Note that this rule needs internet to check whether the attack is possible or not. All other checks are performed offline." (about `repo-jacking`, [README.md:290](https://github.com/synacktiv/octoscan/blob/v0.1.7/README.md?plain=1#L290)). `octoscan dl` downloads workflows of an organization with a token. The README says `known-vulnerability` searches "based on osv.dev"; the v0.1.7 source tree bundles `core/rules/assets/ghsa.json`.
- **Distribution.** `go build` or `ghcr.io/synacktiv/octoscan:latest`. The v0.1.7 release holds two files (`octoscan`, `octoscan.exe`) with no checksum file, signature or attestation; the release is not immutable. A wrapper action is [synacktiv/action-octoscan](https://github.com/synacktiv/action-octoscan).

## CodeQL for GitHub Actions

GitHub code scanning analyzes workflow files with CodeQL's `actions` language; this became generally available on 2025-04-22, when default setup started enabling it for repositories with workflows ([changelog](https://github.blog/changelog/2025-04-22-github-actions-workflow-security-analysis-with-codeql-is-now-generally-available/)). That post reports "over 158,000 repositories" scanned during preview and "more than 800,000 potential vulnerabilities" detected, "approximately 15%" fixed.

The 25 queries under [`actions/ql/src/Security` at `codeql-cli/v2.27.6`](https://github.com/github/codeql/tree/codeql-cli/v2.27.6/actions/ql/src/Security), by `@id` and `@name` from each `.ql` file:

| Query ID | Name |
| --- | --- |
| `actions/code-injection/critical`, `/medium` | Code injection |
| `actions/envvar-injection/critical`, `/medium` | Environment variable built from user-controlled sources |
| `actions/envpath-injection/critical`, `/medium` | PATH environment variable built from user-controlled sources |
| `actions/untrusted-checkout/critical`, `/high` | Checkout of untrusted code in a privileged context |
| `actions/untrusted-checkout/medium` | Checkout of untrusted code in a non-privileged context |
| `actions/untrusted-checkout-toctou/critical`, `/high` | Untrusted Checkout TOCTOU |
| `actions/cache-poisoning/code-injection` | Cache Poisoning via code injection |
| `actions/cache-poisoning/direct-cache` | Cache Poisoning via caching of untrusted files |
| `actions/cache-poisoning/poisonable-step` | Cache Poisoning via execution of untrusted code |
| `actions/artifact-poisoning/critical`, `/medium` | Artifact poisoning |
| `actions/missing-workflow-permissions` | Workflow does not contain permissions |
| `actions/improper-access-control` | Improper Access Control |
| `actions/excessive-secrets-exposure` | Excessive Secrets Exposure |
| `actions/secrets-in-artifacts` | Storage of sensitive information in GitHub Actions artifact |
| `actions/unmasked-secret-exposure` | Unmasked Secret Exposure |
| `actions/if-expression-always-true/critical`, `/high` | If expression always true |
| `actions/vulnerable-action` | Use of a known vulnerable action |
| `actions/unpinned-tag` | Unpinned tag for a non-immutable Action or reusable workflow |

The 9 experimental queries under `actions/ql/src/experimental/Security`: `actions/output-clobbering/high`, `actions/command-injection/critical` and `/medium`, `actions/argument-injection/critical` and `/medium`, `actions/secret-exfiltration`, `actions/artifact-poisoning/path-traversal`, `actions/unversioned-immutable-action`, `actions/request-forgery`.

Changes in 2026, from the CodeQL changelog posts:

- 2.25.5 (2026-05-28): `actions/unpinned-tag` also analyzes `action.yml` metadata ([changelog](https://github.blog/changelog/2026-05-28-codeql-2-25-5-improves-query-accuracy-for-github-actions/)).
- 2.26.3 (2026-08-19): the cache-poisoning queries "now account for read-only cache access on low-trust triggers running in the default branch scope"; `codeql.actions.security.SelfHostedQuery` was removed "because runner labels don’t reliably distinguish self-hosted runners from managed runners" ([changelog](https://github.blog/changelog/2026-08-19-codeql-2-26-3-improves-github-actions-queries-and-javascript-modeling/)).
- 2.26.4 (2026-09-03): `actions/unpinned-tag` "now detects mutable references to reusable workflows" ([changelog](https://github.blog/changelog/2026-09-03-codeql-2-26-4-improves-github-actions-security-detections/)).

## OpenSSF Scorecard

Source: [ossf/scorecard v5.7.0](https://github.com/ossf/scorecard/tree/v5.7.0), released 2026-11-19. Checks and risk levels from [`docs/checks/internal/checks.yaml`](https://github.com/ossf/scorecard/blob/v5.7.0/docs/checks/internal/checks.yaml):

| Check | Risk | Short description | Platforms |
| --- | --- | --- | --- |
| Dangerous-Workflow | Critical | Determines if the project's GitHub Action workflows avoid dangerous patterns. | GitHub, local |
| Webhooks | Critical | This check validates if the webhook defined in the repository has a token configured. | GitHub |
| Binary-Artifacts | High | Determines if the project has generated executable (binary) artifacts in the source repository. | GitHub, GitLab, Azure DevOps, local |
| Branch-Protection | High | Determines if the default and release branches are protected with GitHub's branch protection settings. | GitHub, GitLab, Azure DevOps |
| Code-Review | High | Determines if the project requires human code review before pull requests (aka merge requests) are merged. | GitHub, GitLab, Azure DevOps |
| Dependency-Update-Tool | High | Determines if the project uses a dependency update tool. | GitHub, GitLab, Azure DevOps, local |
| Maintained | High | Determines if the project is "actively maintained". | GitHub, GitLab |
| Signed-Releases | High | Determines if the project cryptographically signs release artifacts. | GitHub |
| Token-Permissions | High | Determines if the project's workflows follow the principle of least privilege. | GitHub, local |
| Vulnerabilities | High | Determines if the project has open, known unfixed vulnerabilities. | GitHub, GitLab, Azure DevOps, local |
| Fuzzing | Medium | Determines if the project uses fuzzing. | GitHub, GitLab, Azure DevOps, local |
| Packaging | Medium | Determines if the project is published as a package that others can easily download, install, easily update, and uninstall. | GitHub, local |
| Pinned-Dependencies | Medium | Determines if the project has declared and pinned the dependencies of its build process. | GitHub, GitLab, Azure DevOps, local |
| SAST | Medium | Determines if the project uses static code analysis. | GitHub, Azure DevOps, local |
| SBOM | Medium | Determines if the project maintains a Software Bill of Materials. | GitHub, Gitlab |
| Security-Policy | Medium | Determines if the project has published a security policy. | GitHub, GitLab, Azure DevOps, local |
| CI-Tests | Low | Determines if the project runs tests before pull requests are merged. | GitHub, GitLab, Azure DevOps |
| CII-Best-Practices | Low | Determines if the project has an OpenSSF (formerly CII) Best Practices Badge. | GitHub, GitLab, Azure DevOps |
| Contributors | Low | Determines if the project has a set of contributors from multiple organizations (e.g., companies). | GitHub, Azure DevOps |
| License | Low | Determines if the project has defined a license. | GitHub, GitLab, Azure DevOps, local |

What the Actions-related checks test, from the long descriptions in the same file:

- **Dangerous-Workflow** looks for "Untrusted Code Checkout" (`pull_request_target` or `workflow_run` "in conjunction with an explicit pull request checkout") and "Script Injection with Untrusted Context Variables". It "does not detect whether untrusted code checkouts are used safely, for example, only on pull request that have been assigned a label."
- **Token-Permissions** gives the top score when workflows are read-only at the top level and declare writes per job; "One point is reduced from the score if all jobs have their permissions defined but the top level permissions are not defined." It "cannot detect if the "read-only" GitHub permission setting is enabled, as there is no API available."
- **Pinned-Dependencies** checks Dockerfiles, shell scripts and workflows. Dependency types in `checker/raw_result.go` include `GitHubAction`, `containerImage`, `downloadThenRun`, `goCommand`, `npmCommand`, `pipCommand`, `chocoCommand` and `nugetCommand`. A tag backed by a GitHub immutable release counts as pinned since v5.7.0.
- **Branch-Protection** reads branch protection or repository rules. Five settings (`DismissStaleReviews`, `EnforceAdmins`, `RequireLastPushApproval`, `RequiresStatusChecks`, `UpToDateBeforeMerge`) need an admin token; without one the check reads only the settings visible to non-admins (checks.yaml:156-158).

Other facts:

- **v5.7.0 score changes** ([release notes](https://github.com/ossf/scorecard/releases/tag/v5.7.0)): an immutable release counts as signed for Signed-Releases, and a tag of an immutable release counts as pinned for Pinned-Dependencies. A merge queue required by an active ruleset satisfies "require branches to be up to date before merging".
- **Workflow lockfiles.** Issue [ossf/scorecard#5533](https://github.com/ossf/scorecard/issues/5533) (opened 2026-12-03, open on 2026-12-13) reports that Pinned-Dependencies in v5.7.0 still flags actions that `.github/workflows/actions.lock` locks, with opentelemetry-dotnet and opentelemetry-dotnet-contrib as examples.
- **Annotations, not suppression.** A `scorecard.yml` (or `.scorecard.yml`, `.github/scorecard.yml`) adds maintainer annotations with the reasons `test-data`, `remediated`, `not-applicable`, `not-supported` and `not-detected`; they "provide users additional information" alongside results ([config/README.md](https://github.com/ossf/scorecard/blob/v5.7.0/config/README.md)).
- **Output.** The CLI accepts `default`, `json`, `probe` and the in-toto format; `sarif` is added only when SARIF is enabled ([options/flags.go:227-242](https://github.com/ossf/scorecard/blob/v5.7.0/options/flags.go#L227-L242)). The action's `results_format` takes JSON, SARIF or an in-toto statement ([scorecard-action README:165](https://github.com/ossf/scorecard-action/blob/v2.6.0/README.md?plain=1#L165)).
- **Public data.** `api.scorecard.dev` serves results of a weekly scan and of repositories that run the action with `publish_results: true`. Weekly-scan scores "omit the `CI-Tests`, `Contributors`, and `Dependency-Update-Tool` checks due to the API costs" ([README.md:164-166](https://github.com/ossf/scorecard/blob/v5.7.0/README.md?plain=1#L164-L166)).
- **scorecard-action** v2.6.0 (2026-11-19). Publishing needs `id-token: write`, and the API rejects results from workflows with top-level env vars or defaults, workflow-level write permissions, containers or services, or steps outside an approved action list ([README.md:261-280](https://github.com/ossf/scorecard-action/blob/v2.6.0/README.md?plain=1#L261-L280)).
- **New in v5.7.0** (experimental): `scorecard mcp`, an MCP server over published results, and an OSPS Baseline conformance mode that evaluates OSPS-AC-03.01 and OSPS-AC-03.02.
- **Distribution.** Release archives, `scorecard_checksums.txt` and an in-toto JSONL file of SLSA provenance; the release is not immutable.

## StepSecurity harden-runner

Source: [step-security/harden-runner v2.24.0](https://github.com/step-security/harden-runner/tree/v2.24.0), released 2026-12-02 as an immutable release.

- **What it does.** A step that monitors outbound network connections, file writes and processes on the runner, builds a per-job baseline of network destinations, and with `egress-policy: block` allows only `allowed-endpoints` ([README.md:192-197](https://github.com/step-security/harden-runner/blob/v2.24.0/README.md?plain=1#L192-L197)).
- **Inputs** ([action.yml](https://github.com/step-security/harden-runner/blob/v2.24.0/action.yml)): `allowed-endpoints`, `denied-endpoints`, `egress-policy` ("can be either audit or block", default `block` in action.yml; the README's quick start uses `audit`), `disable-sudo`, `disable-sudo-and-containers`, `disable-file-monitoring`, `disable-telemetry`, `policy`, `api-key`, `use-policy-store`, `secure-registry` and others.
- **Network.** It reports to the StepSecurity API; `disable-telemetry` "can only be set to true when egress-policy is set to block" ([action.yml:19-22](https://github.com/step-security/harden-runner/blob/v2.24.0/action.yml#L19-L22)). A "Global Block List" of malicious domains "is enforced even in `egress-policy: audit` mode" ([README.md:198](https://github.com/step-security/harden-runner/blob/v2.24.0/README.md?plain=1#L198)).
- **Tiers.** "The Community tier is free for **public repositories on GitHub-hosted runners**" ([README.md:72](https://github.com/step-security/harden-runner/blob/v2.24.0/README.md?plain=1#L72)). Without a subscription "the Harden-Runner action is a no-op on self-hosted runners: the step succeeds and your workflow passes, but nothing is monitored" ([README.md:188](https://github.com/step-security/harden-runner/blob/v2.24.0/README.md?plain=1#L188)). Windows and macOS hosted runners get "Audit mode only" ([README.md:263](https://github.com/step-security/harden-runner/blob/v2.24.0/README.md?plain=1#L263)).
- **Package cooldown.** `secure-registry: true` routes supported package managers (npm, pnpm and Bun in the Community tier) through StepSecurity's hosted registry, which applies "a default two-day cooldown" and blocks known compromised packages ([README.md:115-160](https://github.com/step-security/harden-runner/blob/v2.24.0/README.md?plain=1#L115-L160)).

## Pinning tools

### GitHub workflow dependency lockfiles

GitHub's own lock mechanism is a platform feature with a CLI extension; it is described under [GitHub platform features](#workflow-dependency-lockfiles). The extension is [github/gh-actions-lock v0.5.1](https://github.com/github/gh-actions-lock/tree/v0.5.1) (MIT), released 2026-11-19 as an immutable release with SLSA provenance. Its modes ([README.md:51-59](https://github.com/github/gh-actions-lock/blob/v0.5.1/README.md?plain=1#L51-L59)):

| Command | Writes | Network | Use |
| --- | --- | --- | --- |
| `gh actions-lock` | yes | yes | Onboarding and fixing the lockfile |
| `gh actions-lock --relock` | yes | yes | Advancing moved refs (`main`, `v4`) to current upstream commits |
| `gh actions-lock --verify` | no | yes | CI: the same checks as a fix run |
| `gh actions-lock --verify-local` | no | no | Pre-commit: every `uses:` has a lockfile entry (coverage only, not provenance) |
| `gh actions-lock --no-fix` | no | yes | Read-only report |

Its README lists limitations: reusable workflows called at `jobs.<id>.uses` from another repository are not locked ([#179](https://github.com/github/gh-actions-lock/issues/179)); local `./` actions are never followed; container images are not locked; and "A lockfile change that moves a floating ref (`v4`, `main`) back to an older commit in its history isn't detected" ([README.md:71-78](https://github.com/github/gh-actions-lock/blob/v0.5.1/README.md?plain=1#L71-L78)).

### pinact

[suzuki-shunsuke/pinact v5.0.2](https://github.com/suzuki-shunsuke/pinact/tree/v5.0.2) (MIT), released 2026-10-25 as an immutable release. Features listed in [README.md:29-43](https://github.com/suzuki-shunsuke/pinact/blob/v5.0.2/README.md?plain=1#L29-L43): pin actions and reusable workflows; `--check` without editing; an offline check without the GitHub API (`--no-api`); `--update` with a minimum release age; verify version comments; require a version comment on SHA-pinned actions; SARIF output; pin only changed lines (`--diff-file`); GitHub Enterprise Server. Minimum release age: "By default, no minimum release age is set"; `--min-age <days>`, `--verify-min-age`, `PINACT_MIN_AGE` or `min_age` in config ([docs/update.md](https://github.com/suzuki-shunsuke/pinact/blob/v5.0.2/docs/update.md)). Release assets: checksums with a Sigstore bundle, per-archive SBOMs and SLSA v1 provenance.

### ratchet

[sethvargo/ratchet v0.12.0](https://github.com/sethvargo/ratchet/tree/v0.12.0) (Apache-2.0), released 2026-07-18. Commands `pin`, `unpin`, `update`, `upgrade` and `lint`; parsers for GitHub Actions, CircleCI, Cloud Build, Drone, GitLab CI and Tekton. A pinned line keeps the constraint as a comment, `# ratchet:actions/checkout@v4`; `# ratchet:exclude` skips a line ([README.md:49, 257-261](https://github.com/sethvargo/ratchet/blob/v0.12.0/README.md?plain=1#L257-L261)). `-bake-delay` (or `RATCHET_BAKE_DELAY`) "refuses to resolve any commit, release, or image younger than the given duration"; "It is off by default" ([README.md:170-186](https://github.com/sethvargo/ratchet/blob/v0.12.0/README.md?plain=1#L170-L186)). Release assets carry SLSA v1 provenance attestations.

### frizbee

[stacklok/frizbee v0.1.12](https://github.com/stacklok/frizbee/tree/v0.1.12) (Apache-2.0), released 2026-11-17: "a command-line tool designed to provide checksums for GitHub Actions and container images based on tags." A `.frizbee.yml` holds `ghactions.exclude`, `ghactions.exclude_branches`, `images.exclude_images` and `images.exclude_tags`; "By default, Frizbee will exclude all actions that are referencing `main` or `master`" and "the image named `scratch` and the tag `latest`" ([README.md:164-197](https://github.com/stacklok/frizbee/blob/v0.1.12/README.md?plain=1#L164-L197)). Release assets: checksums, per-asset Sigstore bundles, SBOMs and an in-toto JSONL provenance file.

### StepSecurity secure-repo

[step-security/secure-repo v1.14.0](https://github.com/step-security/secure-repo/tree/v1.14.0) (AGPL-3.0), released 2026-12-01, backs StepSecurity's hosted fix service. Its catalog of fixes: minimum `GITHUB_TOKEN` permissions (from a knowledge base of the permissions each action needs), add harden-runner to each job, pin actions to a full-length SHA, pin Dockerfile images to digests, add or update Dependabot configuration, add a CodeQL workflow, add a dependency review workflow, and add an OpenSSF Scorecard workflow ([README.md](https://github.com/step-security/secure-repo/blob/v1.14.0/README.md)).

## Update bots

### Dependabot

From the [Dependabot options reference](https://docs.github.com/en/code-security/dependabot/working-with-dependabot/dependabot-options-reference#cooldown-), read 2026-12-13:

- `cooldown` "is only available for *version* updates, not *security* updates."
- Default: "Apply a **default cooldown period of 3 days** to version updates, even when `cooldown` is not configured." The default started on 2026-07-14: "Dependabot now waits until a new release has been available on its registry for at least three days before opening a version update pull request" ([changelog](https://github.blog/changelog/2026-07-14-dependabot-version-updates-introduce-default-package-cooldown/)). It reaches GitHub Enterprise Server in 3.23.
- Keys: `default-days`, `semver-major-days`, `semver-minor-days`, `semver-patch-days` (only for SemVer package managers), and `include` / `exclude` lists of up to 150 dependencies with `*` wildcards. GitHub Actions supports `default-days`.
- Lockfiles: "When Dependabot opens a version update for an action in a workflow you've onboarded, it also regenerates the matching lockfile entry in the same pull request"; it does not onboard new workflows ([lock-workflow-dependencies](https://docs.github.com/en/actions/how-tos/secure-your-work/lock-workflow-dependencies)).
- "By default, workflow runs triggered by Dependabot pull requests use a read-only `GITHUB_TOKEN` and cannot access secrets other than Dependabot secrets" ([workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)).

### Renovate

Source: [renovatebot/renovate 45.32.3](https://github.com/renovatebot/renovate/tree/45.32.3) (AGPL-3.0), released 2026-12-13.

- **`minimumReleaseAge`** "requires Renovate to wait for a specified amount of time before suggesting a dependency update"; the docs add: "In other ecosystems and package managers, this may be referred to as a "dependency cooldown"." ([minimum-release-age.md](https://github.com/renovatebot/renovate/blob/45.32.3/docs/usage/key-concepts/minimum-release-age.md)). While the age is not met, Renovate sets a pending status check on the branch.
- **Digest-pinned actions and age.** For `github-tags`, the datasource of digest-pinned actions: "If an existing tag is force-pushed to new commits, the digest update ages against the original release date, so it may pass Minimum Release Age immediately." ([minimum-release-age.md:631-634](https://github.com/renovatebot/renovate/blob/45.32.3/docs/usage/key-concepts/minimum-release-age.md?plain=1#L631-L634)).
- **Presets.** `helpers:pinGitHubActionDigests` sets `pinDigests: true` for dependency types `action` and `workflow`; `helpers:pinGitHubActionDigestsToSemver` extends it and converts pins to full SemVer ([helpers.preset.ts:118-138](https://github.com/renovatebot/renovate/blob/45.32.3/lib/config/presets/internal/helpers.preset.ts#L118-L138)). `config:best-practices` extends `config:recommended`, `docker:pinDigests`, `helpers:pinGitHubActionDigests`, `security:minimumReleaseAgeNpm` and others ([config.preset.ts:4-17](https://github.com/renovatebot/renovate/blob/45.32.3/lib/config/presets/internal/config.preset.ts#L4-L17)). `config:recommended` includes none of these ([config.preset.ts:26-46](https://github.com/renovatebot/renovate/blob/45.32.3/lib/config/presets/internal/config.preset.ts#L26-L46)).
- **Security age presets.** `security:minimumReleaseAge*` presets exist for `crate`, `npm` and `pypi`, each with `minimumReleaseAge: '3 days'` ([security.preset.ts:56-77](https://github.com/renovatebot/renovate/blob/45.32.3/lib/config/presets/internal/security.preset.ts#L56-L77)).
- **Workflow lockfiles.** If `.github/workflows/actions.lock` exists, Renovate installs a pinned `gh-actions-lock` and regenerates the lockfile when it updates an action, running `gh actions-lock --no-interactive --no-onboard --no-narrow --ignore-local-actions --json=findings`. The feature is "flagged as experimental" ([github-actions manager readme:65-153](https://github.com/renovatebot/renovate/blob/45.32.3/lib/modules/manager/github-actions/readme.md?plain=1#L65-L153)).

## GitHub platform features

Sources are GitHub Docs pages (read 2026-12-13) and GitHub changelog posts; each item links its own.

### Workflow dependency lockfiles

- **Dates.** Public preview on 2026-10-14 ([changelog](https://github.blog/changelog/2026-10-14-github-actions-workflow-lockfiles-in-public-preview/)); generally available on 2026-10-28 for GitHub Enterprise Cloud (with and without data residency), Team and Free ([changelog](https://github.blog/changelog/2026-10-28-github-actions-workflow-lockfiles-are-generally-available/)).
- **File.** `.github/workflows/actions.lock`, generated by `gh actions-lock` and "should never be edited by hand" per the concept page. Two sections: `workflows` (dependencies per onboarded workflow) and `dependencies` (each reference's `ref`, `commit`, `owner_id` and `repo_id`). Schema version in the docs example: `v0.0.3` ([concept page](https://docs.github.com/en/actions/concepts/security/workflow-dependency-lockfiles)).
- **Run-time checks.** For an onboarded workflow, "Every action dependency the workflow uses must be present in the lockfile", the locked commit is what runs and what allowed-actions policies check, and a commit "that exists only in a fork, or that's no longer reachable from that branch or tag, is rejected when the workflow runs". `owner_id` and `repo_id` let Actions "confirm at run time that the repository behind the name is still the one you locked."
- **Coverage.** Transitive dependencies of actions are covered; reusable workflow calls (`jobs.<job_id>.uses`) are not. "A lockfile controls which action code runs on the runner. It doesn't control other build inputs, such as input parameters, secrets, or the runner image."
- **Relation to SHA pinning.** "For repositories that adopt a lockfile, SHA pinning within workflow files is **no longer necessary**." A lockfile "also satisfies the separate **Require actions to be pinned to a full-length commit SHA** policy for workflows that are onboarded to it" ([concept page](https://docs.github.com/en/actions/concepts/security/workflow-dependency-lockfiles)). The secure-use reference calls it "the strongest protection available" that "supersedes SHA pinning for repositories that adopt it" ([secure use reference](https://docs.github.com/en/actions/reference/security/secure-use#using-third-party-actions)).
- **Allowlists.** After onboarding, allowlists are "checked against locked commit SHAs instead of tags"; tag entries such as `actions/checkout@v6` "no longer match" ([how-to](https://docs.github.com/en/actions/how-tos/secure-your-work/lock-workflow-dependencies)).
- **Require lockfile policy.** Enterprise, organization and repository administrators can require lockfiles; the policy "blocks runs of targeted workflows that aren't onboarded to the repository's lockfile, including workflows with no `uses:` dependencies". Evaluate mode is available only on GitHub Enterprise Cloud ([enforce-workflow-lockfiles](https://docs.github.com/en/actions/how-tos/administer/enforce-workflow-lockfiles)). The same page tells administrators to add `actions.lock` to `CODEOWNERS` and to run `gh actions-lock --verify` as a pull request check.
- **Moved refs.** A branch or partial version keeps its locked commit with a `ref-moved` warning; a full version tag that moved is an error until `--relock`; rewritten history needs `--accept-moved` ("Don't use `--accept-moved` in automation").

### Allowed-actions policy: blocking and SHA pinning

Since 2025-08-15 the allowed actions and reusable workflows policy accepts `!`-prefixed entries that block an action or version ("The blocklist is evaluated last"), and an option to require full-length commit SHAs: "any workflow that attempts to use an action that isn’t pinned will fail" ([changelog](https://github.blog/changelog/2025-08-15-github-actions-policy-now-supports-blocking-and-sha-pinning-actions/)).

### Same-repository actions: `$/` syntax

Since 2026-07-30 a `uses:` value starting with `$/` "resolves to your workflow’s own repository at the exact commit that is running, with no checkout required". GitHub says the older `./` form "quietly defeated commit SHA pinning". It needs runner 2.336.0 or newer ([changelog](https://github.blog/changelog/2026-07-30-reference-same-repository-actions-with-self-repository-syntax/)).

### Workflow execution protections and `pull_request_target`

- **Execution protections.** Rules built on rulesets that control who (actor rules) and which events (event rules) can trigger workflows; public preview 2026-06-18, generally available 2026-09-17 with workflow-file targeting, insights and a REST API ([preview](https://github.blog/changelog/2026-06-18-control-who-and-what-triggers-github-actions-workflows/), [GA](https://github.blog/changelog/2026-09-17-workflow-execution-protections-in-github-actions-generally-available/)).
- **Default block.** "Starting December 2, 2026, GitHub Actions will block `pull_request_target` events by default in all public repositories, unless an applicable Actions event policy explicitly allows them." Brownouts ran on 2026-11-09 and 2026-11-16, 16:00-18:00 UTC. Private and internal repositories are not affected ([announcement](https://github.blog/changelog/2026-11-02-pull_request_target-blocked-by-default-december-2/), [reminder](https://github.blog/changelog/2026-12-02-github-actions-will-block-pull-request-target-by-default-in-affected-public-repo/)).
- **Default-branch source.** Since 2025-12-08, `pull_request_target` always takes the workflow file and checkout commit from the default branch, and environment branch rules evaluate against the executing ref ([changelog](https://github.blog/changelog/2025-11-07-actions-pull_request_target-and-environment-branch-protections-changes/)).
- **`actions/checkout` v7.** From 2026-06-18, v7 "refuses to fetch fork pull request code in `pull_request_target` and `workflow_run` workflows" when `repository:` or `ref:` points at the fork PR's head or merge commit; the opt-out is `allow-unsafe-pr-checkout: true`. The change was backported to supported major tags on 2026-07-20 (v1 excluded); workflows pinned to a SHA, minor or patch version did not receive it. It does not cover `git` or `gh` commands in `run:` or other events such as `issue_comment` ([changelog](https://github.blog/changelog/2026-06-18-safer-pull_request_target-defaults-for-github-actions-checkout/)).
- **Held workflows.** Since 2026-07-28 GitHub "holds certain workflow runs for approval before they start" in public repositories when a run "is identified as potentially malicious"; approval needs a collaborator with write access in an authenticated web session ([changelog](https://github.blog/changelog/2026-07-28-github-actions-holds-potentially-malicious-workflows-for-approval/)).
- **Bot pull requests.** Since 2026-06-11, pull requests created by `github-actions[bot]` can run workflows "if approved by a user with write access" ([changelog](https://github.blog/changelog/2026-06-11-bot-created-pull-requests-can-run-workflows-if-approved/)).

### `GITHUB_TOKEN` permissions

- The `permissions` key sets token scopes at workflow and job level. "The permissions for the `GITHUB_TOKEN` are initially set to the default setting for the enterprise, organization, or repository", then adjusted by the workflow, then the job; fork pull request events other than `pull_request_target` get read-only tokens unless **Send write tokens to workflows from pull requests** is set ([workflow syntax](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax)).
- The secure-use reference: "It's good security practice to set the default permission for the `GITHUB_TOKEN` to read access only for repository contents" ([secure use reference](https://docs.github.com/en/actions/reference/security/secure-use)).
- A repository or organization setting prevents GitHub Actions from creating or approving pull requests (same page).

### `persist-credentials`

`actions/checkout` persists the token in the local git config by default: "The auth token is persisted in the local git config. This enables your scripts to run authenticated git commands. The token is removed during post-job cleanup. Set `persist-credentials: false` to opt-out." Since v6 the credentials are stored "in a separate file under `$RUNNER_TEMP` instead of directly in `.git/config`" ([checkout README v7.0.1](https://github.com/actions/checkout/blob/v7.0.1/README.md?plain=1#L16-L33)).

### Cache isolation

- Since 2026-06-26, events that can be triggered without write access (for example `pull_request_target`, `issue_comment`, fork `workflow_run` cascades) get a **read-only** cache token for the default-branch scope ([changelog](https://github.blog/changelog/2026-06-26-read-only-actions-cache-for-untrusted-triggers/)).
- Since 2026-09-10, `cache-mode` (`read`, `write`, `write-only`, `none`) sets cache access per workflow or job; declaring `write` on a low-trust event adds a warning annotation ([changelog](https://github.blog/changelog/2026-09-10-control-github-actions-cache-access-with-cache-mode/)).

### OIDC

- Workflows can exchange a short-lived OIDC token with a cloud provider instead of storing long-lived credentials ([secure use reference](https://docs.github.com/en/actions/reference/security/secure-use#using-openid-connect-to-access-cloud-resources)).
- Since 2026-07-15, new and renamed repositories get immutable owner and repository IDs in the default `sub` claim (for example `repo:octocat@123456/my-repo@456789:ref:refs/heads/main`); existing repositories opt in ([changelog](https://github.blog/changelog/2026-04-23-immutable-subject-claims-for-github-actions-oidc-tokens/)).
- npm trusted publishing over OIDC became generally available on 2025-07-31; "When using trusted publishing, npm CLI publishes provenance attestations by default" ([changelog](https://github.blog/changelog/2025-07-31-npm-trusted-publishing-with-oidc-is-generally-available/)).

### Artifact attestations

- Generally available since 2024-06-25 ([changelog](https://github.blog/changelog/2024-06-25-artifact-attestations-is-generally-available/)).
- `actions/attest-build-provenance` (v4.2.2, 2026-08-06) generates SLSA build provenance in in-toto format, signed with a short-lived Sigstore certificate: the public-good Sigstore instance for public repositories and GitHub's private instance otherwise. "As of version 4, `actions/attest-build-provenance` is simply a wrapper on top of `actions/attest`." Private and internal repositories need GitHub Enterprise Cloud ([README v4.2.2](https://github.com/actions/attest-build-provenance/blob/v4.2.2/README.md)). The `actions/attest` README lists the job permissions `id-token: write`, `attestations: write` and `artifact-metadata: write`, and says "Artifact attestations are NOT supported on GitHub Enterprise Server" ([README v4.2.2](https://github.com/actions/attest/blob/v4.2.2/README.md?plain=1#L38-L76)).
- `gh attestation verify` (gh 2.107.0) "enforces the `https://slsa.dev/provenance/v1` predicate type" by default and requires `--owner` or `--repo`; its help adds "Ideally, the path of the signer workflow is also validated using the `--signer-workflow` or `--cert-identity` flags" (`gh attestation verify --help`).

### Immutable releases

- Generally available since 2025-10-28 ([changelog](https://github.blog/changelog/2025-10-28-immutable-releases-are-now-generally-available/)). Once published, the tag "is locked to a specific commit, cannot be changed, and cannot be deleted while the release exists", assets cannot be modified or deleted, and a deleted immutable release's tag name cannot be reused. Each immutable release gets a release attestation ([docs](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)).
- `gh release verify [<tag>]` checks the release attestation.
- Scorecard v5.7.0 counts a tag of an immutable release as pinned and an immutable release as signed (see [Scorecard](#openssf-scorecard)).

### Rulesets and required checks

- Rulesets carry branch rules such as `pull_request`, `required_status_checks`, `non_fast_forward`, `deletion`, `required_signatures`, `merge_queue`, `code_scanning` and `workflows`; the rules that apply to a branch are readable through `GET /repos/{owner}/{repo}/rules/branches/{branch}`, which [repos.md](repos.md) uses.
- Migration: single branch protection rules convert to rulesets since 2026-08-11, all rules of a repository at once since 2026-10-20 ([changelog](https://github.blog/changelog/2026-08-11-automatically-migrate-branch-protection-rules-to-repository-rulesets/), [changelog](https://github.blog/changelog/2026-10-20-bulk-migrate-branch-protections-to-rulesets-for-a-repository/)).
- 2026 additions: the required reviewer rule with path patterns and `!` negation, generally available 2026-02-17 ([changelog](https://github.blog/changelog/2026-02-17-required-reviewer-rule-is-now-generally-available/)); restricting who can dismiss reviews, 2026-07-07 ([changelog](https://github.blog/changelog/2026-07-07-restrict-who-can-dismiss-reviews-in-rulesets/)); a rule that blocks merging pull requests that introduce secret scanning alerts, public preview 2026-09-09 ([changelog](https://github.blog/changelog/2026-09-09-block-pull-requests-with-exposed-secrets-from-merging/)).

### Secret scanning of workflow logs

Public preview 2026-11-09, generally available 2026-12-08: after a run completes, logs are scanned for provider patterns and alerts appear with `location:actions-logs`; "Alerts don't remove credentials from logs" ([changelog](https://github.blog/changelog/2026-12-08-secret-scanning-alerts-for-github-actions-workflow-logs/)).

## Overlap

The same defect, and the rule or feature in each tool that reports or blocks it. A blank cell means the tool's documentation, as read for this page, names no rule for it. Names are the tools' own rule names.

| Defect | actionlint | zizmor | poutine | octoscan | CodeQL | Scorecard | GitHub platform |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Action referenced by tag or branch | | `unpinned-uses`, `ref-confusion` | `unpinnable_action` | | `actions/unpinned-tag` | Pinned-Dependencies | SHA-pinning policy; lockfile |
| Pinned SHA not on the action's repository | | `impostor-commit` | | | | | lockfile rejects unreachable commits |
| Known-vulnerable action | | `known-vulnerable-actions` | `known_vulnerability_in_build_component` | `known-vulnerability` | `actions/vulnerable-action` | | Dependabot alerts |
| Expression injection into `run:` or scripts | Script injection by potentially untrusted inputs | `template-injection` | `injection` | `expression-injection` | `actions/code-injection/*` | Dangerous-Workflow | |
| Untrusted checkout under `pull_request_target` / `workflow_run` | | `dangerous-triggers`, `dangerous-checkout` | `untrusted_checkout_exec` | `dangerous-checkout` | `actions/untrusted-checkout/*` | Dangerous-Workflow | `actions/checkout` v7 refusal; default `pull_request_target` block |
| Writes to `GITHUB_ENV` / `GITHUB_PATH` from untrusted data | | `github-env` | | `dangerous-write` | `actions/envvar-injection/*`, `actions/envpath-injection/*` | | |
| Missing or excessive `permissions` | scope names and values only | `excessive-permissions` | `default_permissions_on_risky_events` | | `actions/missing-workflow-permissions` | Token-Permissions | default token permission setting |
| Persisted git credentials, credentials in artifacts | | `artipacked` | | `dangerous-artefact` | `actions/secrets-in-artifacts` | | checkout v6 moves credentials to `$RUNNER_TEMP` |
| Cache poisoning | | `cache-poisoning` | | | `actions/cache-poisoning/*` | | read-only cache for untrusted triggers; `cache-mode` |
| Spoofable bot or actor condition | | `bot-conditions` | `confused_deputy_auto_merge` | `bot-check` | `actions/untrusted-checkout-toctou/*` (partly) | | |
| `if:` always true | Constant conditions at `if:` | `unsound-condition` | `if_always_true` | | `actions/if-expression-always-true/*` | | |
| Self-hosted runner reachable from pull requests | Runner labels (label validity only) | `self-hosted-runner` | `pr_runs_on_self_hosted` | `runner-label` | | | |
| All secrets exposed to a job | | `secrets-inherit`, `overprovisioned-secrets` | `job_all_secrets` | | `actions/excessive-secrets-exposure` | | |
| Insecure workflow commands | Deprecated workflow commands | `insecure-commands` | | `unsecure-commands` | | | |
| Hardcoded container credentials | Hardcoded credentials | `hardcoded-container-credentials` | | `credentials` | | | secret scanning |
| Container image without digest | | `unpinned-images` | | | | Pinned-Dependencies | |
| `curl \| bash` style download and run | | | `unverified_script_exec` | | | Pinned-Dependencies (`downloadThenRun`) | |
| Action from a missing or look-alike owner | | `typosquat-uses` | `github_action_from_unverified_creator_used` | `repo-jacking` | | | |
| No cooldown on Dependabot updates | | `dependabot-cooldown` | | | | | Dependabot 3-day default |
| No dependency update tool | | | | | | Dependency-Update-Tool | |
| Unprotected default branch | | | | | | Branch-Protection | rulesets |
| Outbound exfiltration at run time | | | | | | | (harden-runner `egress-policy: block`) |
