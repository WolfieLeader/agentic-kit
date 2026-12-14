# Recurring checks

Practices that recur across the surveyed repositories, the tools, GitHub's own features and published guidance.

Each practice has three lines:

- **Who** gives counts from the 168-repository survey in [repos.md](repos.md), with its definitions. "Not measured" means repository files do not show the practice (for example a repository or organization setting).
- **Checked by** names the rule or feature in [tools.md](tools.md) that reports or enforces it.
- **Stated by** lists the short names of entries in [practitioners.md](practitioners.md) that state, apply or measure the practice. The lists come from that file's [Practice → sources](practitioners.md#practice--sources) table. "(limit)" marks an entry that states a limit of the practice. Practices 2 and 6 have no row in that table; their lists are the entries whose text names workflow lockfiles or action blocklists.

## Pinning and updates

1. **Pin actions to a full commit SHA.** 80.6% of 18,623 remote `uses` are SHA-pinned (78.1% of third-party, 81.7% of `actions/*` and `github/*`). 88 of 165 repositories pin every one; 20 pin none. Since v1.20.0, zizmor's `unpinned-uses` asks for a hash pin on every action by default. 10 zizmor configs relax that policy: `ref-pin` for `actions/*` in django, neovim and pypa/gh-action-pypi-publish, and `any` in three grafana repositories.
   - Who: 15,001 / 18,623 `uses`. Renovate digest-pin preset in 16 repositories.
   - Checked by: zizmor `unpinned-uses`, `ref-confusion`, `impostor-commit`, `stale-action-refs`, `ref-version-mismatch`; poutine `unpinnable_action`; CodeQL `actions/unpinned-tag`; Scorecard Pinned-Dependencies; GitHub's "Require actions to be pinned to a full-length commit SHA" policy (2025-08-15); pinact, ratchet, frizbee, secure-repo.
   - Stated by: GH-SecureUse, GH-Lockfiles, GH-WellArchitected, GSL-3, Scorecard-Checks, OpenSSF-2024, OpenSSF-2025, OWASP-Cheat, GH-Roadmap-2026, GH-OSS-Supply, GH-CL-SHAPolicy, GH-CL-Lockfiles, Wiz-Guide, Wiz-tj, Datadog-Case, Legit-Report, Chainguard-Ode, Chainguard-Actions (limit), PyPI-Ultralytics, Astral-OSS, Astral-Supply, Google-ScorecardsV2, Google-Upstream, Packagist, Khan-Cache, Zizmor-Docs, Suzuki-Timeout.
2. **Workflow dependency lockfile.** `.github/workflows/actions.lock` records each action's commit and repository IDs and is checked when the workflow runs. GitHub's docs say it "supersedes SHA pinning for repositories that adopt it". The lockfile does not cover reusable workflow calls or container images.
   - Who: 13 repositories, all format `v0.0.3`. The first was github/gh-actions-lock (2026-07-08); the rest followed the 2026-10-14 preview. Six name `actions-lock` in a workflow. Code search found 5,872 `actions.lock` files.
   - Checked by: GitHub "Require lockfile" policy; `gh actions-lock --verify` and `--verify-local`; zizmor lockfile support (experimental, v1.32.0+); Renovate and Dependabot regenerate entries. Scorecard v5.7.0 Pinned-Dependencies flags locked actions ([ossf/scorecard#5533](https://github.com/ossf/scorecard/issues/5533), open).
   - Stated by: GH-SecureUse, GH-Lockfiles, GH-WellArchitected, OWASP-Cheat, GH-Roadmap-2026, GH-CL-Lockfiles, Astral-Supply, Zizmor-Docs.
3. **Automated updates of pinned actions.** A bot opens pull requests that move SHA pins and their version comments.
   - Who: Dependabot `github-actions` ecosystem in 100 repositories. Renovate in 45, with 16 using a digest-pin preset. 25 have neither config file.
   - Checked by: Scorecard Dependency-Update-Tool; zizmor `ref-version-mismatch` (version comment against pinned commit); secure-repo adds a Dependabot config.
   - Stated by: GH-SecureUse, GH-Lockfiles, GH-WellArchitected, GSL-3, Scorecard-Checks, OpenSSF-2024, OpenSSF-2025, OWASP-Cheat, GH-OSS-Supply, GH-CL-Lockfiles, Chainguard-Ode (limit), Astral-Supply, Google-ScorecardsV2, Google-Upstream, Packagist.
4. **Dependency cooldown (minimum release age).** Updates wait until a release has aged. Dependabot applies 3 days by default since 2026-07-14. zizmor's `dependabot-cooldown` asks for 7 days by default. The defaults of the other tools differ: Renovate's `security:minimumReleaseAge*` presets and Harden-Runner's Secure Registry use 3 days and 2 days; pinact `--min-age` and ratchet `-bake-delay` are off.
   - Who: explicit Dependabot `cooldown` in 53 repositories (7 days in 44; 1 to 30 days in the rest). Renovate `minimumReleaseAge` in 22 (24 hours to 85 days). Code search found 40,512 `dependabot.yml` files containing `cooldown` and `default-days`.
   - Exceptions on file: getsentry/sentry ignores the audit: "We want version bumps as soon as they're published instead of waiting for a cooldown." argoproj/argo-cd disables it: "Dependabot cooldown is not yet configured for this repository." chainguard-dev/apko lowers the threshold to 3 days.
   - Checked by: zizmor `dependabot-cooldown`; Renovate pending `renovate/stability-days` status check.
   - Stated by: OWASP-Cheat, GH-CL-Cooldown, Wiz-Guide, StepSecurity-HardenRunner, Renovate-MRA, Astral-OSS, Astral-Supply, Woodruff-Cooldowns, Woodruff-Redux, Zizmor-Docs, Nesbitt-Cooldowns.
5. **Organization allowlist of actions.** Only listed actions may run. Since 2025-08-15 the policy also takes `!` entries that block an action.
   - Who: not measured (organization setting).
   - Checked by: GitHub allowed actions and reusable workflows policy; execution protections (actor and event rules, GA 2026-09-17).
   - Stated by: GH-WellArchitected, OpenSSF-SCM, OpenSSF-2025, GH-CL-SHAPolicy, Wiz-Guide, Wiz-tj.
6. **Repository denylist of specific actions.** zizmor's `forbidden-uses` denies named actions in the repository's own config.
   - Who: grafana/grafana denies `reviewdog/*`, "Policy-banned by our security team due to CVE-2025-30066 & CVE-2025-30154." astral-sh/ruff and astral-sh/uv deny `taiki-e/install-action` and `EmbarkStudios/cargo-deny-action`, "Forbidden because we prefer our own astral-dev-toolchain builds."
   - Checked by: zizmor `forbidden-uses`; GitHub policy `!` entries.
   - Stated by: GH-CL-SHAPolicy, Grafana-Zizmor.

## Token, credentials and secrets

7. **Least-privilege `GITHUB_TOKEN`.** A top-level `permissions` block, often `{}` or read-only, with writes granted per job.
   - Who: 79.6% of 3,204 workflows have top-level `permissions`, and 90.9% are covered at the top or in every job. Top-level values: read-only map 1,320, `{}` 701, has-write 401, `read-all` 129. 76 repositories set it in every workflow; 4 set it in none.
   - Scorecard Token-Permissions across 142 results: median 7, 48 at 10, 64 at 0.
   - Checked by: zizmor `excessive-permissions` and `undocumented-permissions` (pedantic); CodeQL `actions/missing-workflow-permissions`; poutine `default_permissions_on_risky_events`; Scorecard Token-Permissions; actionlint (scope names only); secure-repo.
   - Stated by: GH-SecureUse, GH-PRT, GH-WellArchitected, GSL-3, Scorecard-Checks, OpenSSF-SCM, OpenSSF-2024, OpenSSF-2025, OWASP-Cheat, GH-4Tips, Wiz-Guide, Datadog-Case, Unit42-ArtiPACKED, Synacktiv, Legit-Report, Chainguard-Ode, Astral-OSS, Google-ScorecardsV2, Google-Upstream, Packagist, Zizmor-Docs, Suzuki-Timeout, BH-USA-2024.
8. **`persist-credentials: false` on checkout.**
   - Who: 3,677 of 5,648 `actions/checkout` steps (65.1%). 51 repositories set it on every checkout; 38 on none. ruby/ruby's config ignores `artipacked` for jobs that "push back to the repo and need persisted credentials".
   - Checked by: zizmor `artipacked`; octoscan `dangerous-artefact`; CodeQL `actions/secrets-in-artifacts`. `actions/checkout` v6 moved persisted credentials out of `.git/config` to `$RUNNER_TEMP`.
   - Stated by: GSL-1, OWASP-Cheat, Wiz-Guide, Packagist, Zizmor-Docs, Suzuki-Timeout.
9. **Secrets behind deployment environments, environments with required reviewers.**
   - Who: zizmor `secrets-outside-env` is the most-disabled audit in the 26 configs (7). Reasons on file: "GitHub environments are not currently used, so secrets are accessed outside of them." (aquasecurity/trivy, trivy-action); "All committers with write access are trusted; no need for environment-scoped secrets." (ruby/ruby); "TODO: transition to environment-scoped secrets and re-enable this check." (argoproj/argo-cd). 16 inline ignores.
   - Checked by: zizmor `secrets-outside-env`, `secrets-inherit`, `overprovisioned-secrets`; poutine `job_all_secrets`; CodeQL `actions/excessive-secrets-exposure`.
   - Stated by: GH-WellArchitected, OpenSSF-2025, OWASP-Cheat, GH-CL-PRT, Wiz-Guide, StepSecurity-Grafana, PyPI-Ultralytics, Astral-OSS, Khan-Cache, Zizmor-Docs, BH-USA-2024.
10. **OIDC instead of long-lived cloud credentials.** OIDC `sub` claims carry immutable owner and repository IDs for new repositories since 2026-07-15.
    - Who: not measured.
    - Checked by: no rule found that reports a missing OIDC setup; octoscan's `debug-oidc-action` lists OIDC actions.
    - Stated by: GH-SecureUse, GH-WellArchitected, OpenSSF-2025, OWASP-CICD-Top10 (temporary credentials), OWASP-Cheat, GH-OSS-Supply, Wiz-Guide, Datadog-OIDC, Chainguard-Ode, ToB-TrustedPublishing, Khan-Cache.
11. **Trusted publishing to package registries.**
    - Who: not measured. open-telemetry/opentelemetry-python ignores the audit on two lines: "TestPyPI and PyPI publishing use existing tokens until trusted publishers are configured."
    - Checked by: zizmor `use-trusted-publishing`.
    - Stated by: OWASP-Cheat, GH-OSS-Supply, GH-npm-Plan, PyPI-Ultralytics, PyPI-TrustedPublishers, Astral-OSS, ToB-TrustedPublishing, ToB-Assumptions, Zizmor-Docs, Nesbitt-PyCon.
12. **Secret scanning and push protection, including workflow logs.** Workflow-log scanning has been GA since 2026-12-08. A ruleset rule that blocks pull requests introducing secret alerts has been in preview since 2026-09-09.
    - Who: not measured.
    - Checked by: GitHub secret scanning; actionlint "Hardcoded credentials"; zizmor `hardcoded-container-credentials`; octoscan `credentials`.
    - Stated by: OpenSSF-SCM, OWASP-CICD-Top10, OWASP-Cheat, GH-CL-PushProt.
13. **Stop GitHub Actions from creating or approving pull requests.**
    - Who: not measured (repository and organization setting).
    - Checked by: the setting itself.
    - Stated by: GH-SecureUse, GH-WellArchitected, OpenSSF-SCM, Wiz-Guide, Mercari.

## Triggers and untrusted input

14. **No checkout of untrusted code under `pull_request_target` or `workflow_run`.** GitHub has blocked `pull_request_target` by default in public repositories since 2026-12-02, unless an event policy allows it. `actions/checkout` v7 refuses fork PR checkout under both triggers unless `allow-unsafe-pr-checkout: true` is set.
    - Who: `pull_request_target` in 186 workflows in 68 repositories (19 of them run zizmor); `workflow_run` in 105 workflows in 44.
    - `dangerous-triggers` is the most-ignored zizmor audit: 72 inline comments, and config ignores or disables in 9 repositories. django/django's config sets the bar for an ignore: "Before ignoring a file, assume all inputs are malicious, assign explicit minimal permissions, and do not use actions/checkout."
    - Scorecard Dangerous-Workflow: 126 of 142 results at 10.
    - Checked by: zizmor `dangerous-triggers`, `dangerous-checkout`; poutine `untrusted_checkout_exec`; octoscan `dangerous-checkout`; CodeQL `actions/untrusted-checkout/*`, `actions/untrusted-checkout-toctou/*`; Scorecard Dangerous-Workflow.
    - Stated by: GH-SecureUse, GH-PRT, GH-WellArchitected, GSL-1, GSL-4, Scorecard-Checks, OpenSSF-2024, OpenSSF-ScorecardV4, OWASP-Cheat, GH-Roadmap-2026, GH-OSS-Supply, GH-CL-PRT, Wiz-Guide, StepSecurity-Grafana, Datadog-Case, Praetorian-PwnRequest, Sysdig, Legit-WorkflowRun, Grafana-PIR, PyPI-Ultralytics, Astral-OSS, ToB-Assumptions, Google-Upstream, Packagist, Khan-Cache, Zizmor-Docs.
15. **No `${{ }}` expansion of untrusted input inside `run:`.** The value is passed through an environment variable.
    - Who: 10 inline `template-injection` ignores and 25 `github-env` ignores.
    - Checked by: actionlint "Script injection by potentially untrusted inputs"; zizmor `template-injection`, `github-env`; poutine `injection`; octoscan `expression-injection`, `dangerous-write`; CodeQL `actions/code-injection/*`, `actions/envvar-injection/*`; Scorecard Dangerous-Workflow.
    - Stated by: GH-SecureUse, GH-WellArchitected, GSL-2, Scorecard-Checks, OpenSSF-2024, OWASP-Cheat, GH-OSS-Supply, GH-4Tips, StepSecurity-Grafana, Datadog-Case, Praetorian-PwnRequest, ToB-Assumptions, Packagist, Woodruff-Ultralytics, Zizmor-Docs, Actionlint.
16. **Approval before workflows run for outside contributors.** Since 2026-07-28 GitHub holds runs it identifies as potentially malicious in public repositories.
    - Who: not measured (repository setting).
    - Checked by: the fork pull request approval setting.
    - Stated by: GH-WellArchitected, OWASP-CICD-Top10, OWASP-Cheat, StepSecurity-Grafana, Praetorian-PwnRequest (limit), Sysdig (limit), Stawinski-PyTorch, BH-USA-2024.
17. **Cache poisoning.** GitHub has issued read-only default-branch cache tokens to untrusted triggers since 2026-06-26. Since 2026-09-10 `cache-mode` sets cache access per workflow or job.
    - Who: 31 inline `cache-poisoning` ignores. Config ignores in 8 repositories, with reasons such as "it is not used for publishing" (vitejs/vite) and "GitHub scopes caches per branch: a pull request can read the default branch's cache, but cannot write to it." (opencontainers/runc).
    - Checked by: zizmor `cache-poisoning`; CodeQL `actions/cache-poisoning/*`.
    - Stated by: GH-PRT, GH-WellArchitected, GSL-4, OpenSSF-2024, OWASP-Cheat, GH-CL-CacheRO, GH-CL-CacheMode, PyPI-Ultralytics, Astral-OSS, Khan-Cache, Zizmor-Docs.

## Workflow linting

18. **A workflow linter in CI or pre-commit.**
    - Who: zizmor in 52 repositories (47 in CI, 9 in pre-commit), with a config in 26. actionlint in 22 (12 with a config); both in 9. CodeQL's `actions` language in 10. poutine in 2 (boostsecurityio/poutine, Azure/azure-sdk-for-go) and octoscan in 1 (synacktiv/octoscan).
    - Code search: `rhysd/actionlint` in 20,896 workflow files; `zizmorcore/zizmor-action` in 8,800; `boostsecurityio/poutine-action` in 212.
    - Checked by: the linters in [tools.md](tools.md); see its overlap table.
    - Stated by: GH-SecureUse, GH-WellArchitected, GSL-4, OWASP-Cheat, GH-OSS-Supply, GH-4Tips, Wiz-Guide, Synacktiv, BoostSecurity-Poutine, Grafana-PIR, Grafana-Zizmor, PyPI-Ultralytics, Astral-OSS, Astral-Supply, ToB-Assumptions, ToB-ZizmorAnchors, Packagist, Woodruff-Ultralytics, Zizmor-Docs, Actionlint, Suzuki-Timeout, FOSDEM-2025, Nesbitt-PyCon.

## Runners and run time

19. **Egress filtering and runtime monitoring on the runner.**
    - Who: `step-security/harden-runner` in 15 repositories, including nodejs/node, pytorch/pytorch, bazelbuild/bazel, webpack/webpack, argoproj/argo-cd and ossf/scorecard.
    - Checked by: harden-runner `egress-policy: block` with `allowed-endpoints` (no-op on self-hosted runners without the Enterprise tier).
    - Stated by: GH-WellArchitected, OpenSSF-2025, OWASP-CICD-Top10, OWASP-Cheat, GH-Roadmap-2026, Wiz-Guide, StepSecurity-tj, StepSecurity-Grafana, StepSecurity-HardenRunner, Sysdig, BH-USA-2024.
20. **No self-hosted runners for public pull requests; ephemeral runners.**
    - Who: not measured.
    - Checked by: zizmor `self-hosted-runner` (pedantic or auditor); poutine `pr_runs_on_self_hosted`; octoscan `runner-label`.
    - Stated by: GH-SecureUse, GH-PRT, GH-WellArchitected, OpenSSF-SCM, OWASP-CICD-Top10, OWASP-Cheat, Wiz-Guide, Stawinski-PyTorch, Zizmor-Docs, BH-USA-2024, DEFCON-32.
21. **`timeout-minutes` on jobs.**
    - Who: 2,523 of 6,860 jobs (36.8%). 6 repositories set it on every job; 75 on none.
    - Checked by: no rule found in the linters covered.
    - Stated by: Suzuki-Timeout.
22. **`concurrency` on workflows.**
    - Who: 1,241 of 3,204 workflows (38.7%); 38 repositories have none. zizmor's `concurrency-limits` (pedantic) is disabled in 3 configs. argoproj/argo-cd's reason: "Many workflows here are triggered by schedules, tags, or workflow_dispatch, where concurrent runs are either impossible or intentionally allowed."
    - Checked by: zizmor `concurrency-limits`.
    - Stated by: Packagist (example workflow), Zizmor-Docs.

## Review and branch governance

23. **Protected default branch (classic protection or rulesets).**
    - Who: 166 of 168 default branches protected; 112 classic, 115 with ruleset rules. Rule counts: `pull_request` 84, `required_status_checks` 57, `required_signatures` 9, `merge_queue` 11, `workflows` 8, `code_scanning` 8.
    - Scorecard Branch-Protection: median 4, 43 of 142 inconclusive.
    - Checked by: Scorecard Branch-Protection (reads rulesets; five settings need an admin token); GitHub rulesets.
    - Stated by: GH-WellArchitected, Scorecard-Checks, OpenSSF-SCM, OpenSSF-2025, OWASP-CICD-Top10, OWASP-Cheat, Wiz-Guide, Grafana-Zizmor, Astral-OSS, Mercari, Figma.
24. **`CODEOWNERS` covering `.github`.** GitHub's lockfile enforcement page lists adding `.github/workflows/actions.lock` to `CODEOWNERS`.
    - Who: 32 repositories have a `CODEOWNERS` line for `.github` or `/.github`. 41 have a wildcard owner only; 78 have no `CODEOWNERS` file.
    - Checked by: no linter rule found; ruleset `pull_request` with code owner review.
    - Stated by: GH-SecureUse.

## Releases and posture

25. **Artifact attestations and build provenance.**
    - Who: `actions/attest` or `actions/attest-build-provenance` in 26 repositories. Of the tools in [tools.md](tools.md), the releases of actionlint, zizmor, gh-actions-lock, pinact and ratchet carry GitHub SLSA provenance attestations; Scorecard and frizbee ship SLSA provenance as an in-toto JSONL release asset.
    - Checked by: `gh attestation verify`; Scorecard Signed-Releases.
    - Stated by: Scorecard-Checks, GH-Attestations, GH-CL-Immutable, Sigstore-Cosign, PyPI-Ultralytics, Astral-OSS, ToB-Assumptions, Khan-Cache (limit).
26. **Immutable releases and tags.**
    - Who: of the tools in [tools.md](tools.md), the latest releases of zizmor, zizmor-action, poutine, harden-runner, secure-repo, gh-actions-lock, pinact, Renovate, `actions/attest`, `actions/attest-build-provenance` and the GitHub CLI are immutable.
    - Checked by: `gh release verify`. Scorecard v5.7.0 counts an immutable release as signed and its tag as pinned. CodeQL's `actions/unpinned-tag` is named "Unpinned tag for a non-immutable Action or reusable workflow".
    - Stated by: GH-WellArchitected, Scorecard-Checks, OpenSSF-2025, GH-Roadmap-2026, GH-CL-SHAPolicy, GH-CL-Immutable, Wiz-Guide, Chainguard-Ode, Astral-OSS.
27. **OpenSSF Scorecard run and published.**
    - Who: `ossf/scorecard-action` in 38 repositories. 29 READMEs show the Scorecard badge. api.scorecard.dev has results for 142 (median 7.1).
    - Checked by: Scorecard.
    - Stated by: GH-SecureUse, Scorecard-Checks, OpenSSF-SCM, OpenSSF-2025, OpenSSF-ScorecardV4, OWASP-Cheat, Google-ScorecardsV2, Google-Upstream.
