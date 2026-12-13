# GitHub Actions atlas

How public projects and companies harden, lint and govern GitHub Actions CI. It covers pinning and lockfiles, token permissions, dangerous triggers, dependency updates and cooldowns, branch protection and rulesets, and release provenance. It records the tools and GitHub features that check each practice, the incidents that shaped them, and who states them.

## Snapshot

- Date: 2026-12-13. Repository default branches, release tags, API results, code search counts, docs pages and posts were all read on that date.
- Reference versions: actionlint v1.7.12, zizmor v1.33.1, poutine v1.1.6, octoscan v0.1.7, OpenSSF Scorecard v5.7.0, harden-runner v2.24.0, gh-actions-lock v0.5.1 (lockfile format `v0.0.3`), pinact v5.0.2, ratchet v0.12.0, frizbee v0.1.12, Renovate 45.32.3, CodeQL 2.27.6, GitHub CLI 2.107.0.

## Numbers

| Count | What was counted |
| ---: | --- |
| 168 | Repositories surveyed, selected by hand in six groups ([repos.md](repos.md#selection)). 165 have workflows. |
| 3,204 | Workflow files in those repositories, all parsed. |
| 80.6% | Remote `uses` pinned to a full commit SHA (15,001 of 18,623). With lockfile entries: 86.2%. |
| 79.6% | Workflows with a top-level `permissions` block (2,551 of 3,204). |
| 65.1% | `actions/checkout` steps with `persist-credentials: false` (3,677 of 5,648). |
| 36.8% | Jobs with `timeout-minutes` (2,523 of 6,860). |
| 52 / 22 | Repositories running zizmor / actionlint, by text match in workflows and pre-commit configs. |
| 13 | Repositories with a workflow lockfile (`.github/workflows/actions.lock`). Code search found 5,872 such files GitHub-wide. |
| 53 / 22 | Repositories with an explicit Dependabot `cooldown` / Renovate `minimumReleaseAge`. |
| 68 | Repositories with a `pull_request_target` workflow (186 workflows). |
| 42 | zizmor audits; 4 need network access. |
| 27 | Recurring practices in [recurring-checks.md](recurring-checks.md). |
| 76 | Practitioner entries: guidance, company and vendor posts, researchers, talks. |
| 18 | Incidents, 2021 to 2026. |

## Files

| File | Contents |
| --- | --- |
| [tools.md](tools.md) | Linters, auditors, pinning tools, update bots and GitHub platform features: versions, licenses, rules, config, output, suppression, network use, release integrity. Ends with an overlap table of defects and the rules in each tool that report them. |
| [repos.md](repos.md) | The 168-repository survey: method, definitions, aggregates, lockfile adopters, zizmor configs with their stated reasons, update-tool settings, branch rules, Scorecard results and a per-repository table. |
| [recurring-checks.md](recurring-checks.md) | Practices that recur, with survey counts, the tools that check each one, and the practitioner sources that state it. |
| [practitioners.md](practitioners.md) | GitHub and OpenSSF guidance, company and vendor posts, researcher posts and talks, each with a URL, date, author or organization, and the practices it states. |
| [incidents.md](incidents.md) | Dated supply-chain incidents in Actions CI and tool releases, with advisories and the controls each source names. |

## Method

- **Tools.** Each tool was read at its latest release tag. Docs and README lines are cited at that tag, so a link and its line numbers stay valid. Release metadata came from the GitHub REST API: license, date, the `immutable` flag, asset digests, and attestation predicate types from `GET /repos/{owner}/{repo}/attestations/{digest}`.
- **Platform features.** GitHub features are cited to GitHub Docs pages and changelog posts. Each fact carries the post's date.
- **Survey.** One GraphQL query per repository read the default branch. Branch protection and ruleset rules came from the REST API, and published Scorecard results from api.scorecard.dev. The definitions behind each count are in [repos.md](repos.md#method).
- **Quotes.** Every quote in tools.md, repos.md and recurring-checks.md was checked by script against the fetched source text. Typographic apostrophes are kept as in the source.
- **Incidents and practitioners.** Each file states its own method at the top.

## Coverage limits

- The repository set is selected by hand and leans toward security-conscious projects. Its rates do not describe GitHub as a whole.
- The survey reads repository files only. It does not see repository or organization settings: default token permissions, allowed-actions policies, fork approval, execution protections, organization rulesets, or required workflows defined elsewhere. Tool-use counts are text matches and are lower bounds.
- Renovate presets loaded from other repositories (`github>…`) were not resolved. A `renovate` key in `package.json` was not read.
- Dependabot has applied a 3-day cooldown by default since 2026-07-14. The cooldown counts cover explicit settings only.
- Classic branch protection details need an admin token; the survey records only that classic protection exists.
- Scorecard results come from the public API. Some are old (the oldest is 2022-08), and the weekly scan omits three checks.
- zizmor's docs disagree on one point: audits.md calls `self-hosted-runner` pedantic-only, while usage.md says it gives auditor-level results only. Both are recorded.
- actionlint documents no inline suppression comment; its docs describe the `-ignore` flag and config `ignore` patterns only.
- Issue [ossf/scorecard#5533](https://github.com/ossf/scorecard/issues/5533) (open, filed 2026-12-03) reports that Pinned-Dependencies in Scorecard v5.7.0 flags actions pinned through `actions.lock`. Pinned-Dependencies scores of lockfile adopters are recorded as published.
