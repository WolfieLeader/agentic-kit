# GitHub Actions kit

Targets actionlint v1.7.12, zizmor v1.33.1 and GitHub.com as of December 2026, and nothing older. It reads workflows (`.github/workflows/*.y*ml`), composite actions (`.github/actions/**/action.y*ml`) and `.github/dependabot.y*ml`. The facts behind it are in the [atlas](../../atlases/github-actions/README.md).

The one rule: every zizmor audit, every actionlint check and every check of the kit is on or off in [`decisions.yaml`](decisions.yaml), with a one-sentence reason, and a project differs only in the `github-actions` section of its `agentic-kit.yaml`.

| File | What it is |
| --- | --- |
| `decisions.yaml` | The 42 zizmor audits, the 18 actionlint checks and the kit's 3 own, on or off with the reason; zizmor's settings; the actionlint findings the kit drops because the pinned release predates GitHub syntax (`actionlint-gaps`). |
| `rules.sh` | Writes `testdata/zizmor-audits.txt` (from zizmor's source at the pinned tag) and `testdata/actionlint-checks.txt` (from the installed actionlint). The tests fail on a rule there with no decision, or a decision that names nothing. |
| `testdata/fixtures/` | A workflow that must be flagged and one that must pass, per rule that is on. The tests run the pinned tools on each. |

## What it enforces

| Job | The pick | Who checks it |
| --- | --- | --- |
| Pin actions | A full commit hash with the release in a comment: `uses: actions/checkout@3d3c42e… # v7.0.1`. | zizmor `unpinned-uses` (every remote action, `hash-pin`); `ref-version-mismatch` in `kit audit` (a comment that names another release, or none). |
| Token permissions | `permissions: {}` or read-only at the top, each job asks for what it needs. | zizmor `excessive-permissions` (auditor). |
| Checkout credentials | `persist-credentials: false` on every `actions/checkout`. | zizmor `artipacked` (auditor: an explicit `true` fails too). |
| Pull request code | No `pull_request_target` or `workflow_run` unless the workflow needs it, and never `allow-unsafe-pr-checkout`. | zizmor `dangerous-triggers`, `unsafe-checkout`. |
| Concurrency | A `concurrency` group on every workflow, with `cancel-in-progress`. | zizmor `concurrency-limits` (pedantic). |
| Timeouts | `timeout-minutes` on every job that runs steps (a job with `uses:` takes the called workflow's). | the kit's `timeout-minutes`. |
| Update bot | Renovate, self-hosted and run by the project's CI. A `.github/dependabot.yml` fails; Dependabot alerts and security updates need no file and stay on. | the kit's `update-bot`. |
| Own actions | `uses: $/path`, which loads the action or reusable workflow from the repository at the running commit, not `./path`, which loads whatever the workspace holds. | zizmor `self-repository`. |
| Tool settings | None in the repository: the kit hands both tools their settings on standard input, so a `zizmor.yml` or `.github/actionlint.yaml` fails. | the kit's `tool-settings`. |

Everything else zizmor and actionlint report that is on: template injection through any `${{ }}` in a `run:` script, cache poisoning, secrets outside an `environment`, unpinned container images, expression and type errors, unknown keys, runner labels and inputs, and shellcheck over every `run:` script. Off, each with its reason: zizmor's `anonymous-definition`, `forbidden-uses`, `insecure-url-scheme`, `self-hosted-runner`, `stale-action-refs`, `undocumented-permissions`, and actionlint's `credentials` (zizmor's `hardcoded-container-credentials` owns it) and `pyflakes`.

## Steps

| Command | Step | What it runs |
| --- | --- | --- |
| `kit check` | `actionlint` | actionlint over the workflows with `-pyflakes=` and the kit's settings; fails without shellcheck, which checks the `run:` scripts. |
| `kit check` | `zizmor` | zizmor's offline audits with `--persona auditor --no-ignores --strict-collection`; keeps each finding at the persona its audit is decided at. An inline `# zizmor: ignore` fails. |
| `kit check` | `github actions` | The kit's own checks. |
| `kit audit` | `zizmor online` | `impostor-commit`, `known-vulnerable-actions`, `ref-confusion` and `ref-version-mismatch`, which ask the GitHub API. Needs `GH_TOKEN` (or `GITHUB_TOKEN`, or `gh auth login`); with none the step fails, where zizmor would skip them and pass. |

## actionlint lags GitHub

actionlint v1.7.12 (March 2026) is the newest release and does not know five things GitHub has since shipped: `uses: $/…`, `cache-mode`, `concurrency.queue`, the `ubuntu-26.04` and `ubuntu-26.04-arm` labels, and `job.workflow_ref` with its three siblings. Each is open in actionlint's tracker. An agent told to fix those findings would remove a security feature, so `decisions.yaml` lists each one under `actionlint-gaps`, matched by check and message, and the kit drops it. A clean fixture per gap runs without the list in `TestGapsStillApply`, which fails once actionlint reads the syntax, so a gap goes when the release that fixes it is pinned.

zizmor documents one audit as `dangerous-checkout` and reports it as `unsafe-checkout` (`crates/zizmor/src/audit/dangerous_checkout.rs:33` at v1.33.1). The kit names it as zizmor reports it.

## A project's settings

```yaml
github-actions:
  # Labels of the project's self-hosted runners, which actionlint does not know.
  runner-labels: [builder-arm64]
  # When set, actionlint fails on a vars.* name not in it.
  config-variables: [DEPLOY_REGION]
  exceptions:
    - rule: secrets-outside-env
      path: ^\.github/workflows/release\.yml$
      why: The release job signs with a repository secret that the signing environment cannot hold.
```

An exception names a rule that is on, a regular expression over the file's path from the top of the repository, and a reason of at least one sentence. It lifts that rule in those files alone; one that lifts nothing fails, so a fixed finding takes its exception with it. A comment in the file never lifts a finding. Inside a `run:` script, a `# shellcheck disable=SC2086 # why` comment is shellcheck's own, as in a script file.

## Upgrade a tool

1. Pin the new release in `tools/tools.tsv` and in `decisions.yaml`.
2. Run `sh kits/github-actions/rules.sh`, then `go test ./kits/github-actions/`: every new audit or check fails until it is decided, and every gap the release closes fails until it is removed.
3. Add a flagged and a clean fixture for each rule turned on. `KIT_ONLINE=1` also runs the online audits' fixtures.
