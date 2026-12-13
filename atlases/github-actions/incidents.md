# Incidents

Public supply-chain incidents in GitHub Actions CI and in tool releases, 2021 to 2026. For each one: the dates, what was compromised, the attack path, the stated impact, the advisories, and the controls that the source itself names.

## Method

- Snapshot: 2026-12-13. Every source was read on that date.
- Advisories were read with `gh api`: global entries from `/advisories/<GHSA-ID>`, and repository advisories from `repos/<owner>/<repo>/security-advisories`. PyPI records come from the PyPA advisory database (`github.com/pypa/advisory-database`). "Published" dates are the API's `published_at`.
- KEV dates come from CISA's Known Exploited Vulnerabilities JSON feed, catalog version 2026.12.11.
- Post-mortems, maintainer statements and research posts were read as published. Each section lists its sources with their dates, and each fact carries a source tag such as (S1).
- "Controls named by the source" lists only controls that the cited advisory, post-mortem or research post names, quoted where short. It does not judge whether a control would have worked. If a source names none, the section says so.
- Times are UTC unless the source gives another zone. A count is the source's own count, and the bullet says what was counted.
- An incident is included only when an advisory, a maintainer or vendor post, or the researchers' own write-up confirms it. Items left out are listed under [Coverage limits](#coverage-limits).

## Summary

| Date | Target | Vector | Advisory | Controls named by source |
| --- | --- | --- | --- | --- |
| 2021-01-31 to 2021-04-01 | [Codecov Bash Uploader](#codecov-bash-uploader-2021) and the uploaders built on it, including the GitHub Action | Credential extracted from a Docker image; hosted script modified | None found; vendor post | Checksum comparison of the downloaded uploader |
| 2023-08-09 (reported), 2024-01-11 (published) | [pytorch/pytorch self-hosted runners](#pytorch-self-hosted-runners-2023) (research) | Fork pull request on non-ephemeral self-hosted runners; no approval for prior contributors | None; bug bounty | Approval for all outside collaborators; GitHub-hosted or isolated ephemeral runners |
| 2024-08-13 (published) | [Tokens in public workflow artifacts](#artipacked-artifact-token-leaks-2024) (ArtiPACKED research) | Persisted checkout token and runtime token uploaded in artifacts; v4 download race | None; GitHub rated it informational | Least-privilege runner tokens; review of artifact creation |
| 2024-12 | [ultralytics on PyPI](#ultralytics-2024) | `pull_request_target` plus branch-name template injection; Actions cache poisoning; leftover PyPI token | [PYSEC-2024-154](https://github.com/pypa/advisory-database/blob/main/vulns/ultralytics/PYSEC-2024-154.yaml); [GHSA-7x29-qqmq-v6qc](https://github.com/advisories/GHSA-7x29-qqmq-v6qc) | Workflow audit; no `pull_request_target` or shared caches in release; pins with checksums; Trusted Publishers |
| 2024-12-23 to 2025-01-02 | [Kong Ingress Controller 3.4.0 image](#kong-ingress-controller-2024) | `pull_request_target` on an old branch (Dependabot actor confusion); CI PAT | [GHSA-58mg-ww7q-xw3p](https://github.com/Kong/kubernetes-ingress-controller/security/advisories/GHSA-58mg-ww7q-xw3p) | Read-only `workflow_permissions`; no cache reuse in deploy; split build and deploy; Workload Identity Federation |
| 2025-03-11 | [reviewdog/action-setup v1](#reviewdog-action-setup-2025) and five reviewdog actions | Maintainer PAT leaked from spotbugs CI; `v1` tag moved to a fork commit | [GHSA-qmg3-hpqr-gqvc](https://github.com/advisories/GHSA-qmg3-hpqr-gqvc), CVE-2025-30154 | SHA pinning, including inside actions; fewer write contributors |
| 2025-03-14 to 2025-03-15 | [tj-actions/changed-files](#tj-actions-changed-files-2025) | Bot PAT stolen through reviewdog; all tags moved to a malicious commit | [GHSA-mrrh-fwg8-r2c3](https://github.com/advisories/GHSA-mrrh-fwg8-r2c3), CVE-2025-30066 | SHA pinning; tag protection; least privilege; action allow-list; egress monitoring |
| 2025-04-26 | [Grafana Labs repositories](#grafana-labs-workflow-2025) | `pull_request_target` plus branch-name injection | None; vendor posts | Gato-X, zizmor and TruffleHog in CI; vaults; short-lived tokens |
| 2025-08-24 to 2025-08-26 | [nx and `@nx/*` on npm](#nx-s1ngularity-2025) | `pull_request_target` plus PR-title injection; triggered publish workflow leaked npm token | [GHSA-cxm3-wv7p-598c](https://github.com/advisories/GHSA-cxm3-wv7p-598c), CVE-2025-10894 | npm Trusted Publisher; 2FA; approval for external workflows; CodeQL |
| 2025-09-02 to 2025-09-05 | [817 repositories (GhostAction)](#ghostaction-2025) | Compromised accounts pushed a secret-exfiltration workflow | None | Review of write access; branch protection for workflow changes |
| 2025-09-14 | [npm packages (Shai-Hulud)](#shai-hulud-2025) | Maintainer account takeover; self-spreading worm that pushes a workflow | [GHSA-qjqf-7j6f-82c4](https://github.com/advisories/GHSA-qjqf-7j6f-82c4) (one package) | Trusted publishing; phishing-resistant MFA; pin to pre-2025-09-16 releases |
| 2025-11-18 to 2025-11-24 | [PostHog npm SDKs (Shai-Hulud 2.0)](#shai-hulud-second-wave-and-posthog-2025) | `pull_request_target` with PR-head checkout; bot PAT; npm token | None found | Trusted publisher; security review of workflow files; pnpm `minimumReleaseAge` |
| 2026-02-27 to 2026-03-23 | [trivy, trivy-action, setup-trivy](#trivy-2026) | `pull_request_target` secret theft; non-atomic rotation; tags force-pushed; imposter commit | [GHSA-69fq-xp46-6x23](https://github.com/advisories/GHSA-69fq-xp46-6x23), CVE-2026-33634 | Immutable releases; SHA pinning; image digests; tag protection; SLSA provenance |
| 2026-03-23 to 2026-05-10 | [Checkmarx kics-github-action, ast-github-action and other artifacts](#checkmarx-actions-2026) | Credentials taken in the Trivy attack; tags moved | None found | SHA pinning; CI egress allow-list; OIDC; classic PATs revoked |
| 2026-03-24 | [litellm on PyPI](#litellm-2026) | Unpinned Trivy in CI exposed static PyPI credentials | [PYSEC-2026-2](https://github.com/pypa/advisory-database/blob/main/vulns/litellm/PYSEC-2026-2.yaml); [GHSA-92x9-889m-jgmw](https://github.com/advisories/GHSA-92x9-889m-jgmw) | Pinned SHAs; upgrade cooldown; Trusted Publisher; isolated CI environments |
| 2026-03-27 | [telnyx on PyPI](#telnyx-2026) | Stolen PyPI API token; direct upload | [GHSA-955r-262c-33jc](https://github.com/advisories/GHSA-955r-262c-33jc) | None named beyond version pinning |
| 2026-05-11 | [42 `@tanstack/*` packages on npm](#tanstack-2026) | `pull_request_target`, cache poisoning, OIDC token read from runner memory | [GHSA-g7cv-rxg3-hmpx](https://github.com/advisories/GHSA-g7cv-rxg3-hmpx), CVE-2026-45321 | `pull_request_target` removed; caches off in release; SHA pinning; zizmor; install cooldown |
| 2026-05-11 to 2026-05-16 | [Grafana Labs GitHub organization](#grafana-labs-tanstack-follow-on-2026) | TanStack payload on self-hosted runners; one credential left unrotated | None; vendor posts | Token broker; short-lived scoped tokens; split organizations |

## Codecov Bash Uploader 2021

- **Dates:** "beginning January 31, 2021, there were periodic, unauthorized alterations of our Bash Uploader script by a third party" (S1). Codecov learned of it on April 1, 2021 (S1). "Between Jan 31 and Apr 1, there were 108 windows of time while the malicious Bash Uploader was affected." (S1)
- **Compromised:** the Bash Uploader script and "these related uploaders: Codecov-actions uploader for Github, the Codecov CircleCl Orb, and the Codecov Bitrise Step" (S1).
- **Attack path:** a long-lived credential leaked through a build artifact. "The actor gained access because of an error in Codecov's Docker image creation process that allowed the actor to extract the credential required to modify our Bash Uploader script." (S1) The altered script sent the output of `git remote -v` and `env` to a third-party server (S1).
- **Impact as stated:** "Any credentials, tokens, or keys that our customers were passing through their CI runner that would be accessible when the Bash Uploader script was executed." Also the git remote URL of each repository that used the uploaders (S1).
- **Advisory:** no CVE or GHSA found. The vendor post is the advisory (S1).
- **Controls named by the source:** "If you conducted a checksum comparison before using our Bash Uploaders as part of your CI processes, this issue may not impact you." (S1) Codecov's own steps: rotating internal credentials, "auditing where and how the key was accessible", and monitoring "to ensure that this kind of unintended change cannot occur to the Bash Uploader again" (S1).
- **Sources:**
  - S1: Codecov, [Bash Uploader Security Update](https://about.codecov.io/security-update/), dated April 15, 2021, last update 2021-04-29.

## PyTorch self-hosted runners 2023

This is a research disclosure, not a malicious compromise.

- **Dates:** reported to the Meta bug bounty on August 9, 2023; write-up published January 11, 2024 by John Stawinski, working with Adnan Khan (S1).
- **Target:** GitHub Actions in the PyTorch repository, which used self-hosted runners (S1).
- **Attack path:** self-hosted runners reachable from fork pull requests. "By default, when a self-hosted runner is attached to a repository, any of that repository's workflows can use that runner. This setting also applies to workflows from fork pull requests." (S1) A runner set up with the default steps "will be a non-ephemeral self-hosted runner" (S1). "The default setting for workflow execution from fork PRs requires approval only for accounts that have not previously contributed to the repository." (S1) The researchers became contributors by fixing a typo in a markdown file (S1).
- **Impact as stated:** "Our exploit path resulted in the ability to upload malicious PyTorch releases to GitHub, upload releases to AWS, potentially add code to the main repository branch, backdoor PyTorch dependencies" (S1). The secrets reached included the PATs `GH_PYTORCHBOT_TOKEN` and `UPDATEBOT_TOKEN` and AWS keys (S1).
- **Advisory:** none. On December 15, 2023, "Meta awarded a $5000 bounty, plus 10% due to the delay in payout." (S1) "Rather than require approval for contributor's fork PRs, PyTorch opted to implement a layer of controls to prevent abuse." (S1)
- **Controls named by the source:** changing the setting "Require approval for first-time contributors" to "Require approval for all outside collaborators"; GitHub-hosted runners for fork pull request workflows; "use isolated, ephemeral runners" where self-hosted runners are also needed (S1).
- **Sources:**
  - S1: John Stawinski, [Playing with Fire: How We Executed a Critical Supply Chain Attack on PyTorch](https://johnstawinski.com/2024/01/11/playing-with-fire-how-we-executed-a-critical-supply-chain-attack-on-pytorch/), 2024-01-11.

## ArtiPACKED artifact token leaks 2024

This is research by Yaron Avital (Palo Alto Networks Unit 42), not a single malicious compromise.

- **Date:** published August 13, 2024 (S1).
- **Targets:** public repositories whose workflow artifacts held tokens. The disclosed list includes firebase/firebase-js-sdk (Google), microsoft/TypeScript-repos-automation and Azure/draft (Microsoft), ubuntu/adsys (Canonical), quay/clair (Red Hat), CycloneDX/cdxgen (OWASP) and opensearch-project/security (AWS) (S1). The post says the research "allowed me to compromise dozens of projects" (S1).
- **Attack path:**
  - "The default behavior of actions/checkout is to persist credentials, which means the GITHUB_TOKEN is written to the local git directory" (S1).
  - "users commonly — and mistakenly — upload their entire checkout directory as an artifact", and that directory holds the `.git` folder with the token (S1).
  - Artifacts also exposed `ACTIONS_RUNTIME_TOKEN`, a JWT valid for about six hours, which the researcher used to replace an artifact with his own (S1).
  - Version 4 of the artifacts feature allowed downloads while a run was in progress. This "suggests that a race condition was just made possible, allowing the leaked GITHUB_TOKEN to be downloaded, extracted and used before the job finished and the token expired" (S1).
- **Impact as stated:** the researcher created a branch in quay/clair to show write access (S1). Of the workflows that leaked a `GITHUB_TOKEN`, "Most of them did" have the `contents: write` permission (S1).
- **Advisory:** none. "This research was reported to GitHub's bug bounty program. They categorized the issue as informational, placing the onus on users to secure their uploaded artifacts." (S1)
- **Controls named by the source:** "Reduce workflow permissions of runner tokens according to least privilege and review artifact creation in your CI/CD pipelines." (S1) A proof-of-concept action, upload-secure-artifact, scans the upload for secrets and blocks it (S1). The post describes the `actions/checkout` credential default but names no setting that changes it.
- **Sources:**
  - S1: Yaron Avital, Unit 42, [ArtiPACKED: Hacking Giants Through a Race Condition in GitHub Actions Artifacts](https://unit42.paloaltonetworks.com/github-repo-artifacts-leak-tokens/), 2024-08-13.

## Ultralytics 2024

- **Dates:** a first malicious release, v8.3.41, then v8.3.42; a second compromise "within 36 hours of the last compromise" produced v8.3.45 and v8.3.46 (S2, post dated 2024-12-06, updated 2024-12-07). PYSEC-2024-154 was published 2024-12-10 (S1).
- **Compromised:** the `ultralytics` package on PyPI. PyPI's analysis says "Versions 8.3.41, 8.3.42, 8.3.45, and 8.3.46 were affected and have been removed from PyPI." (S3) The PYSEC record lists 8.3.41 through 8.3.46, fixed in 8.3.47 (S1). "This code was injected into the PyPI release artifacts and was not present in the public GitHub repository." (S1)
- **Attack path:**
  - "The attacker obtained code execution in the parent (ultralytics/ultralytics) CI context via an insecure workflow trigger (`pull_request_target`) combined with a template injection in a custom composite GitHub Action." (S2) The injected value was a malicious branch name (S2).
  - The same injection in `ultralytics/actions` had been reported in August 2024 as GHSA-7x29-qqmq-v6qc: "`github.head_ref` and `github.event.pull_request.head.ref` are user controlled and can be used to inject code" (S4).
  - "With the stolen cache token, they likely effected a cache poisoning attack on the `pip` cache used by `setup-python`, injecting their changes into the release distributions." (S2)
  - PyPI: "the first set of injected packages were published through the existing GitHub Actions workflow, not by an API token" (S3). "The second round of malicious releases came from the attacker using an unrevoked PyPI API token that was still available to the GitHub Actions workflow, potentially a hold-over from before the project adopted Trusted Publishing." (S3)
- **Impact as stated:** "unauthorized code that downloaded and executed cryptocurrency mining software when instantiating YOLO models" (S1).
- **Advisories:** [PYSEC-2024-154](https://github.com/pypa/advisory-database/blob/main/vulns/ultralytics/PYSEC-2024-154.yaml); related [GHSA-7x29-qqmq-v6qc](https://github.com/ultralytics/actions/security/advisories/GHSA-7x29-qqmq-v6qc), published 2024-08-14 (S1, S4).
- **Controls named by the source:**
  - PyPI (S3): "Audit the existing workflow definitions for insecure configurations." "Avoid the use of commonly insecure patterns, such as GitHub Action's "pull_request_target" or shared caches during the build and release process." "Lock or pin dependencies to explicit versions with checksums". "Use Trusted Publishers if available for your platform". Revoking API tokens left unused alongside Trusted Publishers. 2FA on all accounts.
  - PyPI also notes that Trusted Publishing and provenance attestations let staff tell the two release rounds apart (S3).
  - Woodruff (S2): zizmor "would have caught the vulnerability that caused this…mostly". Fix PR #18052 "removes `cache: "pip"` from one of the `setup-python` sites".
  - GHSA-7x29-qqmq-v6qc (S4): "Sanitize the user-controlled variables using environment vars."
- **Sources:**
  - S1: PyPA advisory database, [PYSEC-2024-154](https://github.com/pypa/advisory-database/blob/main/vulns/ultralytics/PYSEC-2024-154.yaml), published 2024-12-10.
  - S2: William Woodruff (Trail of Bits), [zizmor would have caught the Ultralytics workflow vulnerability](https://blog.yossarian.net/2024/12/06/zizmor-ultralytics-injection), 2024-12-06, updated 2024-12-07.
  - S3: PyPI blog, [Supply-chain attack analysis: Ultralytics](https://blog.pypi.org/posts/2024-12-11-ultralytics-attack-analysis/), 2024-12-11.
  - S4: [GHSA-7x29-qqmq-v6qc](https://github.com/ultralytics/actions/security/advisories/GHSA-7x29-qqmq-v6qc), published 2024-08-14.

## Kong Ingress Controller 2024

- **Dates:** a workflow trigger was changed to `pull_request_target` on August 28, 2024; an anonymous report arrived November 25, 2024; the attacker's pull request came "at 3:09 AM UTC on December 23, 2024"; the unauthorized image was published December 24; Kong confirmed the issue January 2, 2025 (S2). The advisory dates the upload December 23, 2024 (S1).
- **Compromised:** the `kong/kubernetes-ingress-controller` image v3.4.0 on Docker Hub, hash `sha256:a00659df0771d076fc9d0baf1f2f45e81ec9f13179f499d4cd940f57afc75d43`; patched in 3.4.1 (S1). "The :latest, :3.4 and :3.4.0 tags in DockerHub were now pointing to the compromised image." (S2)
- **Attack path:**
  - "a "Pwn Request" exploit that was enabled through a Dependabot actor confusion attack" (S2).
  - In November, Kong reverted the trigger, but "we failed to apply the fix to some old unused branches. As a result, branches with workflows triggered by the `pull_request_target` remained in the KIC repository." (S2)
  - The December 23 pull request "triggered the "Cacheract" tool to be downloaded from a Gist" and "targeted an old branch of the KIC repository which still had the pull_request_target vulnerability" (S2).
  - Among the stolen secrets was "a GitHub personal access token used by a number of KIC automated processes for CI that had the ability to trigger other workflows on the KIC repository, as well as create and delete pull requests" (S2).
  - Kong concludes "the malicious payload was inserted through a transiently compromised GitHub Action pipeline rather than a leaked access token to DockerHub itself" (S2).
- **Impact as stated:** cryptojacking code calling `pool.supportxmr.com` (S1). "The unauthorized image was downloaded 202 times." (S2) "the only malicious payload was the XMRig cryptominer" (S2).
- **Advisory:** [GHSA-58mg-ww7q-xw3p](https://github.com/Kong/kubernetes-ingress-controller/security/advisories/GHSA-58mg-ww7q-xw3p), published 2025-01-07; no CVE; no global Advisory Database entry found (S1).
- **Controls named by the source:** Kong's list (S2):
  - "Updating `workflow_permissions` on all of Kong's public repositories to read-only."
  - "Verifying that no other public repositories had reachable workflows triggered by `pull_request_target` events."
  - Manual review and lockdown of the `pull_request_target` workflows Kong still needs.
  - "Manual verification using scanning tools of Actions workflows for exploitability against Dependabot actor confusion."
  - "Auditing of the scope and necessity of all DockerHub push access tokens used at Kong."
  - "Eliminating cache reuse for deployment workflows to mitigate GitHub cache poisoning attacks."
  - "De-coupling build and deploy workflows", with deploy credentials split from build credentials by a "human air gap".
  - "Running build artifacts in an isolated environment for a period of time to test for anomalous behavior, before releasing."
  - "Migrating from static access tokens to Workload Identity Federation."
- **Sources:**
  - S1: [GHSA-58mg-ww7q-xw3p](https://github.com/Kong/kubernetes-ingress-controller/security/advisories/GHSA-58mg-ww7q-xw3p), published 2025-01-07, updated 2025-01-14.
  - S2: Kong, [December 2024 Unauthorized Kong Ingress Controller 3.4.0 Build](https://konghq.com/blog/product-releases/december-2024-unauthorized-kong-ingress-controller-3-4-0-build), 2025-01-14.

## reviewdog action-setup 2025

- **Dates:** "`reviewdog/action-setup@v1` was compromised March 11, 2025, between 18:42 and 20:31 UTC" (S1).
- **Compromised:**
  - The `v1` tag of reviewdog/action-setup. The advisory names malicious commit [f0d342d](https://github.com/reviewdog/action-setup/commit/f0d342d24037bb11d26b9bd8496e0808ba32e9ec) and fix commit [3f401fe](https://github.com/reviewdog/action-setup/commit/3f401fe1d58fe77e10d665ab713057375e39b887) (S1). The Unit 42 timeline records the `v1` tag pushed to `b833eecdf13c615cd60d5dede6f6593a4b3b4376` at 18:42:09 and force-pushed to `3f401fe` at 20:31:49 (S4).
  - "Other reviewdog actions that use `reviewdog/action-setup@v1` would also be compromised, regardless of version or pinning method": action-shellcheck, action-composite-template, action-staticcheck, action-ast-grep and action-typos (S1). The maintainer lists the affected ranges as action-shellcheck below v1.29.2, action-composite-template below v0.20.2, action-staticcheck below v1.26.2, action-ast-grep below v1.26.2 and action-typos below v1.17.2 (S2).
- **Attack path:**
  - Mutable tag pointed at a commit from a fork. The attacker "gained sufficient access to update the v1 tag to the malicious code they had placed on a fork of the repository" (S3, quoted in S2).
  - The payload "was base64 encoded and directly inserted into the install.sh file used by the workflow" (S3).
  - The maintainer's first statement: contributors to `reviewdog/action-*` repositories "were automatically invited to the `@reviewdog/actions-maintainer` team, which had write access to these repositories. The team consisted of 118 members at the time of writing." (S2)
  - Wiz update of March 21, 2025: "The implicated account was not maliciously added via the previously discussed Invite workflow, but rather itself compromised." (S3)
  - Unit 42 update of April 2, 2025: "reviewdog was compromised due to a reviewdog maintainer's leaked PAT", leaked from the spotbugs/spotbugs secrets (S4). See [the root cause chain](#root-cause-chain).
- **Impact as stated:** "malicious code added that dumps exposed secrets to Github Actions Workflow Logs" (S1).
- **Advisories:** [GHSA-qmg3-hpqr-gqvc](https://github.com/advisories/GHSA-qmg3-hpqr-gqvc), published 2025-03-19; CVE-2025-30154; added to CISA KEV 2025-03-24 (S1, S5).
- **Controls named by the source:**
  - Maintainer actions (S2): "Disabled automated inviter workflow." "Removed write access from most contributors except a select few trusted maintainers." "Updated all reviewdog repositories to explicitly specify GitHub Actions by commit SHA." "Pinned reviewdog binary installation scripts explicitly with commit SHAs." Rotated or deleted PATs of the maintainer and bot accounts.
  - Maintainer guidance to users (S2): "Pin all GitHub Actions explicitly to commit hashes instead of version tags to protect against future supply chain attacks. Ensure actions do not internally use other actions by version tags." reviewdog used the pinact tool for its own pins. Installing the reviewdog binary directly instead of `reviewdog/action-*` removes the GitHub Action layer.
  - Wiz (S3): "Customers who were using a hash-pinned version of reviewdog/action-setup or who were pinned to a different tag would not be impacted." GitHub's allow-listing feature "to block unauthorized GitHub Actions from running".
- **Sources:**
  - S1: [GHSA-qmg3-hpqr-gqvc](https://github.com/advisories/GHSA-qmg3-hpqr-gqvc), published 2025-03-19.
  - S2: reviewdog maintainer, [reviewdog/reviewdog#2079](https://github.com/reviewdog/reviewdog/issues/2079), opened 2025-03-18, last edited 2025-04-02.
  - S3: Wiz Research, [New GitHub Action supply chain attack: reviewdog/action-setup](https://www.wiz.io/blog/new-github-action-supply-chain-attack-reviewdog-action-setup), 2025-03-17, updates to 2025-03-21.
  - S4: Palo Alto Networks Unit 42, [GitHub Actions Supply Chain Attack: A Targeted Attack on Coinbase Expanded to the Widespread tj-actions/changed-files Incident](https://unit42.paloaltonetworks.com/github-actions-supply-chain-attack/), 2025-03-20, updated 2025-04-02.
  - S5: CISA KEV catalog, version 2026.12.11.

## tj-actions changed-files 2025

- **Dates:** "The vulnerability existed between **March 14 and March 15, 2025**" (S1). Unit 42 records a push at 16:57 UTC on March 14, 2025 "replacing all the tags with malicious commits" (S4). CISA's audit window is "2025-03-12 00:00 UTC to 2025-03-15 12:00 UTC" (S6).
- **Compromised:**
  - tj-actions/changed-files, vulnerable range "<= 45.0.7", first patched 46.0.1 (S1).
  - Malicious commit `0e58ed8671d6b60d0890c21b07f8835ace038e67`; GitHub no longer serves it (HTTP 404 on 2026-12-13). The advisory gives `v1.0.0`, `v35.7.7-sec` and `v44.5.1` as examples of "Retroactively updated tags pointing to the malicious commit" (S1).
  - Wiz: "As of March 15, 2025, all versions of `tj-actions/changed-files` were found to be affected" (S3). By extension `tj-actions/eslint-changed-files` was compromised too (S7).
- **Attack path:**
  - Mutable tags rewritten with a stolen token. The maintainer wrote that the attack "appears to have been conducted from a PAT token linked to" the `tj-actions-bot` account, and quoted GitHub: "GitHub is not able to determine how this PAT was compromised." (S2)
  - The payload downloaded a Python script that read the Runner Worker process memory and printed secrets, base64-encoded twice, to the build log (S1).
  - How the PAT leaked: see [the root cause chain](#root-cause-chain).
- **Impact as stated:** "impacting over 23,000 repositories" (S1); StepSecurity says the action "is currently used in over 23,000 repositories" (S5). The count is repositories that used the action. "Organizations with public repositories are at the highest risk, as their logs may already be compromised." (S1) Wiz: "no external exfiltration of secrets to an attacker-controlled server were observed; secrets were only observable within the affected repositories themselves" (S3). Coinbase told Unit 42 "that the attack was unsuccessful at causing any damage to the agentkit project, or any other Coinbase asset" (S4).
- **Advisories:** [GHSA-mrrh-fwg8-r2c3](https://github.com/advisories/GHSA-mrrh-fwg8-r2c3), published 2025-03-15; repository advisory [GHSA-mw4p-6x4p-x5m5](https://github.com/tj-actions/changed-files/security/advisories/GHSA-mw4p-6x4p-x5m5), published 2025-03-22; CVE-2025-30066; added to CISA KEV 2025-03-18 (S1, S8). CISA alert, last revised 2025-03-26 (S6).
- **Controls named by the source:**
  - Maintainer (S2): "Pin your dependencies to specific commit SHAs to avoid unexpected updates." "We have introduced tag protection rules to prevent tags linked to unverified commits from being pushed." The bot account moved to a passkey, and its role "has been updated to ensure it has only the minimum necessary permissions".
  - Advisory (S1): detection through Harden-Runner, "which detects unauthorized outbound requests to" `gist.githubusercontent.com`. "This attack was detected by **StepSecurity** when anomaly detection flagged an unauthorized outbound network call".
  - Wiz (S3): "Customers who were using a hash-pinned version of `tj-actions/changed-files` would not be impacted, unless they had updated to an impacted hash during the exploitation timeframe." GitHub's allow-listing feature "to block unauthorized GitHub Actions from running".
  - Unit 42 (S4): pin actions "to a full-length commit SHA-1 hash"; "Reduce the permissions granted to GitHub Actions workflows to the minimum necessary. Use fine-grained and short-lived tokens instead of long-term and broadly scoped secrets."; vetting procedures so "external actions receive approval before being integrated into workflows".
  - StepSecurity (S5): pin actions "to full-length commit SHAs to make sure that your workflows always use immutable references".

### Root cause chain

As published by Unit 42 (S4, update of 2025-04-02), with maintainer statements where they exist.

1. **2024-11-28 09:45:13 UTC.** A spotbugs maintainer "modified one of the spotbugs/sonar-findbugs workflows to use their own PAT, as they were having technical difficulties in a part of their CI/CD process" (S4).
2. **2024-12-06 02:39:00 UTC.** "the attacker submitted a malicious pull request to spotbugs/sonar-findbugs, which exploited a GitHub Actions workflow that used the pull_request_target trigger" (S4). The pull request, [spotbugs/sonar-findbugs#1116](https://github.com/spotbugs/sonar-findbugs/pull/1116), "modified the repository's mvnw file, which was later used during the CI's invocation" (S4). The GitHub API shows the pull request created 2024-12-06T02:39:00Z by a deleted account.
3. **2025-03-11 10:50:16 UTC.** With that PAT, the attacker invited a throwaway account to spotbugs/spotbugs "just two minutes prior to pushing the malicious branch and workflow" (S4). The workflow leaked "all spotbugs/spotbugs secrets, which included" the PAT of a maintainer of both spotbugs and reviewdog (S4). Malicious commit: [f5434e3](https://github.com/spotbugs/spotbugs/commit/f5434e31b6259b4e08684618a305bae127b6d784).
4. **2025-03-11 18:42 to 20:31 UTC.** With the reviewdog maintainer's PAT, the attacker moved reviewdog/action-setup `v1` to a commit made in a fork (S4, S7). See [reviewdog](#reviewdog-action-setup-2025).
5. **Date not stated by Unit 42.** Wiz: "The reviewdog Action was compromised during roughly the same time window as the tj-actions PAT compromise." (S7) tj-actions/changed-files' CI "uses the tj-actions/eslint-changed-files GitHub action as a pipeline dependency, which in turn depends on and runs the malicious code at reviewdog/action-setup". The code "stole a GitHub token that had write permission to tj-actions/changed-files" (S4). Wiz: "the `tj-actions/changed-files` repository runs this `tj-actions/eslint-changed-files` Action with a Personal Access Token" (S7).
6. **2025-03-14 15:10 UTC.** A tag in tj-actions/changed-files pointed at a commit "specifically targeting the coinbase/agentkit repository". coinbase/agentkit's workflow ran it and leaked "a token with write permissions" (S4). The workflow "was executed with write-all permissions in the repository" (S4).
7. **2025-03-14 16:57 UTC.** "Push event in tj-actions/changed-files, replacing all the tags with malicious commits" (S4).

The Unit 42 post leaves one gap open: "there is a three-month gap between when the attackers leaked SPTBGS_MNTNR's PAT and when they abused it" (S4). No spotbugs maintainer statement was found; Unit 42 says the maintainer confirmed the pull request and the PAT to them (S4).

- **Sources:**
  - S1: [GHSA-mrrh-fwg8-r2c3](https://github.com/advisories/GHSA-mrrh-fwg8-r2c3), published 2025-03-15, updated 2025-10-22.
  - S2: tj-actions maintainer, [statement](https://github.com/tj-actions/changed-files/issues/2464#issuecomment-2727015352) and [PAT comment](https://github.com/tj-actions/changed-files/issues/2464#issuecomment-2727020537) on tj-actions/changed-files#2464, 2025-03-15.
  - S3: Wiz Research, [GitHub Action tj-actions/changed-files supply chain attack](https://www.wiz.io/blog/github-action-tj-actions-changed-files-supply-chain-attack-cve-2025-30066), 2025-03-15.
  - S4: Palo Alto Networks Unit 42, [GitHub Actions Supply Chain Attack: A Targeted Attack on Coinbase Expanded to the Widespread tj-actions/changed-files Incident](https://unit42.paloaltonetworks.com/github-actions-supply-chain-attack/), 2025-03-20, updated 2025-04-02.
  - S5: StepSecurity, [Harden-Runner detection: tj-actions/changed-files action is compromised](https://www.stepsecurity.io/blog/harden-runner-detection-tj-actions-changed-files-action-is-compromised), 2025-03-14.
  - S6: CISA, [Supply Chain Compromise of Third-Party tj-actions/changed-files (CVE-2025-30066) and `reviewdog/action-setup@v1` (CVE-2025-30154)](https://www.cisa.gov/news-events/alerts/2025/03/18/supply-chain-compromise-third-party-tj-actionschanged-files-cve-2025-30066-and-reviewdogaction), 2025-03-18, last revised 2025-03-26.
  - S7: Wiz Research, [New GitHub Action supply chain attack: reviewdog/action-setup](https://www.wiz.io/blog/new-github-action-supply-chain-attack-reviewdog-action-setup), 2025-03-17.
  - S8: CISA KEV catalog, version 2026.12.11.

## Grafana Labs workflow 2025

- **Dates:** canary-token alerts fired on Saturday, April 26, 2025 (S1). The investigation "wrapped up May 12, 2025" (S2).
- **Compromised:** a Grafana repository's workflow, then "four private repositories" reached with a compromised credential (S1). "The compromised workflow exposed some credentials and a tools repository." (S2)
- **Attack path:** "A vulnerable GitHub Action, utilizing `pull-request-target` instead of the safer `pull-request`, led to a security incident. This allowed an unauthorized user to execute code from a malicious branch within a trusted environment." (S2) The branch name triggered a command that ran a remote script, which "exposed environment variables, including credentials" (S2). The attacker forked the repository, dumped environment variables "to a file encrypted with a private key", then "deleted their fork to conceal the activity" (S1).
- **Impact as stated:** "no code modification, unauthorized access to production systems, exposure of customer data, or access to personal information" (S2). "The unauthorized access was limited to automation systems and did not impact production environments or release artifacts." (S1)
- **Advisory:** none; vendor posts only.
- **Controls named by the source:**
  - Detection: "One of the thousands of canary tokens we have deployed across our code and infrastructure had been triggered" (S1).
  - Response: removed the vulnerable action and "disabled all workflows across public repositories"; rotated exposed tokens (S1).
  - Gato-X is now required "on all our actions"; zizmor and TruffleHog are mandatory steps in CI/CD (S2).
  - "we've implemented compartmentalized vaults and short-lived tokens, reducing the potential impact of any future credential leaks" (S2).
  - In progress: Semgrep across all repositories, credentials moved to dedicated vaults, "separating the open source GitHub organization from private repositories, and restricting token privileges" (S2).
- **Sources:**
  - S1: Grafana Labs, [Grafana security update: no customer impact from GitHub workflow vulnerability](https://grafana.com/blog/grafana-security-update-no-customer-impact-from-github-workflow-vulnerability/), dated 2025-04-28 on the page (manually posted April 27 per S2).
  - S2: Grafana Labs, [Grafana security update: post-incident review for GitHub workflow vulnerability and what's next](https://grafana.com/blog/grafana-security-update-post-incident-review-for-github-workflow-vulnerability-and-whats-next/), 2025-05-16.

## Nx s1ngularity 2025

All times in this section are EDT, as in the advisory (S1).

- **Dates:** August 21, 2025, 4:31 PM, a pull request "introduced a Github Actions workflow with an injection vulnerability"; August 22, 3:45 PM, the workflow was reverted on `master`; August 24, 5:04 PM, an attacker's pull request triggered it; August 26, 6:32 PM to 8:37 PM, malicious versions were published; 10:44 PM, npm removed them (S1).
- **Compromised:** `nx` 21.5.0, 20.9.0, 20.10.0, 21.6.0, 20.11.0, 21.7.0, 21.8.0 and 20.12.0; `@nx/devkit`, `@nx/js`, `@nx/workspace` and `@nx/node` 21.5.0 and 20.9.0; `@nx/eslint` 21.5.0; `@nx/key` and `@nx/enterprise-cloud` 3.2.0 (S1).
- **Attack path:**
  - Template injection: the workflow ran `echo "Validating PR title: ${{ github.event.pull_request.title }}"`, so a PR title such as `$(echo "You've been compromised")` executed (S1).
  - `pull_request_target`: "this trigger, unlike the standard `pull_request` trigger, runs workflows with elevated permissions including a `GITHUB_TOKEN` which has read/write repository permission" (S1).
  - The revert was not enough: "outdated PR branches being the remaining avenue how the vulnerable pipeline continued to be utilized" (S1).
  - "We believe the `GITHUB_TOKEN` from this workflow was utilized to trigger another workflow, the `publish.yml` workflow." A malicious commit changed `publish.yml` "to send the npm token to a webhook" (S1).
- **Impact as stated:** a `postinstall` script "scanned user's file system for text files, collected paths, and credentials" and posted them to a GitHub repository named with `s1ngularity-repository` under the user's account (S1). It also appended `sudo shutdown -h 0` to `.zshrc` and `.bashrc` (S1). Nx Console for VS Code 18.6.30 to 18.65.1 installed `nx@latest`, so opening the editor ran the script (S1).
- **Advisories:** [GHSA-cxm3-wv7p-598c](https://github.com/nrwl/nx/security/advisories/GHSA-cxm3-wv7p-598c), published 2025-08-27; the global entry, type malware, carries CVE-2025-10894 (S1, S2).
- **Controls named by the source** (S1):
  - In place before: 2FA for maintainer logins ("2FA was not required to publish"); provenance on recent versions, which "does not prevent installing the package".
  - After: "The `nx` package now requires Trusted Providers methodology of publishing via our `.github/publish.yml` workflow"; npm tokens removed from the pipeline; all Nx packages "set to require 2FA and cannot be published with access tokens".
  - "The nx repo now also will require team members to approve workflows triggered by external contributors."
  - "CodeQL was enabled in the Nx repo. This will catch similar vulnerabilities in PRs before they are merged."
  - All branches carrying the vulnerable workflow were updated; all GitHub secrets on `nrwl/nx` rotated.
- **Sources:**
  - S1: Nx, [GHSA-cxm3-wv7p-598c](https://github.com/nrwl/nx/security/advisories/GHSA-cxm3-wv7p-598c), published 2025-08-27, updated 2025-08-30.
  - S2: GitHub Advisory Database, [GHSA-cxm3-wv7p-598c](https://github.com/advisories/GHSA-cxm3-wv7p-598c), read 2026-12-13.

## GhostAction 2025

Research and disclosure by GitGuardian (Gaetan Ferry and Guillaume Valadon).

- **Dates:** the first known malicious commit was pushed September 2, 2025; GitGuardian found it September 5, 2025 (S1).
- **Compromised:** "327 GitHub users across 817 repositories" (S1). The first case was the FastUUID project, where PyPI made the project read-only the same day (S1).
- **Attack path:** compromised accounts pushed a workflow named "Github Actions Security", on `push` and `workflow_dispatch`, that posted named secrets to an attacker endpoint. "The attacker first enumerated secrets from legitimate workflow files, then hardcoded these secret names into malicious workflows" (S1). On how accounts were taken: "Although the initial attack vector remains unknown, the malicious IP address has recently been used to host phishing payloads." (S1, update section)
- **Impact as stated:** "We identified 3,325 leaked secrets across the campaign" (count of secrets), with "DockerHub credentials, GitHub tokens, and NPM tokens representing the most common types" (S1). "9 NPM and 15 PyPI packages are at risk of compromise" (S1). The page's update section reports a second wave "On September 9th" in which "only 14 new repositories have been compromised" (S1).
- **Advisory:** none; research post only.
- **Controls named by the source:** the post's FAQ names reviewing repository access, monitoring "for unexpected commits or workflow changes", using "environment-specific secrets with minimal permissions", secret scanning, and "branch protection rules that require reviews for workflow changes" (S1).
- **Sources:**
  - S1: GitGuardian, [The GhostAction Campaign: 3,325 Secrets Stolen Through Compromised GitHub Workflows](https://blog.gitguardian.com/ghostaction-campaign-3-325-secrets-stolen/), 2025-09-05, with later updates.

## Shai-Hulud 2025

- **Dates:** "On September 14, 2025, we were notified of the Shai-Hulud attack" (S2). CISA's alert is dated September 23, 2025 (S1).
- **Compromised:** "A self-replicating worm—publicly known as "Shai-Hulud"—has compromised over 500 packages." (S1) GitHub removed "500+ compromised packages" (S2). One of the first named packages, `@ctrl/tinycolor`, has malware advisory GHSA-qjqf-7j6f-82c4, published 2025-09-15 (S5).
- **Attack path:**
  - Account takeover: the worm "infiltrated the npm ecosystem via compromised maintainer accounts by injecting malicious post-install scripts into popular JavaScript packages" (S2). Unit 42: "The attack may originate from a credential-harvesting phishing campaign spoofing npm" (S3).
  - Spread: the malware authenticated to npm "as the compromised developer, injecting code into other packages, and publishing compromised versions" (S1).
  - CI aspect, per StepSecurity: "The malware establishes persistence by injecting a GitHub Actions workflow file (.github/workflows/shai-hulud-workflow.yml)". The workflow "triggers on push events and exfiltrates repository secrets using the expression `${{ toJSON(secrets) }}`" (S4).
- **Impact as stated:** the malware targeted "GitHub Personal Access Tokens (PATs) and application programming interface (API) keys for cloud services" and uploaded them "to a public repository named `Shai-Hulud`" (S1).
- **Advisory:** no single advisory; CISA alert (S1); per-package malware advisories such as [GHSA-qjqf-7j6f-82c4](https://github.com/advisories/GHSA-qjqf-7j6f-82c4) (S5).
- **Controls named by the source:**
  - CISA (S1): "Pin npm package dependency versions to known safe releases produced prior to Sept. 16, 2025." "Mandate phishing-resistant multifactor authentication (MFA) on all developer accounts". "Block outbound connections to `webhook.site` domains." "Enable branch protection rules, GitHub Secret Scanning alerts, and Dependabot security updates."
  - GitHub (S2): "Use npm trusted publishing instead of tokens." Require 2FA for writes and publishing; "use WebAuthn instead of TOTP". GitHub's announced changes include granular tokens with "a limited lifetime of seven days", deprecated classic tokens, and publishing that disallows tokens by default.
- **Sources:**
  - S1: CISA, [Widespread Supply Chain Compromise Impacting npm Ecosystem](https://www.cisa.gov/news-events/alerts/2025/09/23/widespread-supply-chain-compromise-impacting-npm-ecosystem), 2025-09-23.
  - S2: GitHub, [Our plan for a more secure npm supply chain](https://github.blog/security/supply-chain-security/our-plan-for-a-more-secure-npm-supply-chain/), 2025-09-22.
  - S3: Palo Alto Networks Unit 42, ["Shai-Hulud" Worm Compromises npm Ecosystem in Supply Chain Attack](https://unit42.paloaltonetworks.com/npm-supply-chain-attack/), 2025-09-17, updated 2025-11-26.
  - S4: StepSecurity, [Shai-Hulud: Self-Replicating Worm Compromises 500+ NPM Packages](https://www.stepsecurity.io/blog/ctrl-tinycolor-and-40-npm-packages-compromised), 2025-09-15.
  - S5: GitHub Advisory Database, [GHSA-qjqf-7j6f-82c4](https://github.com/advisories/GHSA-qjqf-7j6f-82c4), published 2025-09-15.

## Shai-Hulud second wave and PostHog 2025

- **Dates:** PostHog's packages were published "At 4:11 AM UTC on November 24th"; the theft began with a pull request "At 5:40PM on November 18th" (S1). The vulnerable workflow change "was merged on the 11th of September" (S1).
- **Compromised:** PostHog npm packages including `posthog-node` 4.18.1, 5.13.3 and 5.11.3, `posthog-js` 1.297.3 and `posthog-react-native` 4.11.1 (S1). Campaign-wide, Unit 42 counts "over 25,000 malicious repositories across about 350 unique users" (count of GitHub repositories created by the malware) (S2).
- **Attack path (PostHog):**
  - A workflow that auto-assigned reviewers moved from `on: pull_request` to `on: pull_request_target` and was changed to check out "the git commit of the PR head, rather than the PR base", so "the code being run was controlled by the PR author" (S1).
  - The November 18 pull request changed the script the workflow ran to send its secrets to a webhook. "These secrets included the GitHub Personal Access Token of one of our bots, which had broad repo write permissions across our organization." (S1)
  - On November 23, with the bot PAT, the attacker pushed a detached commit that "modified an arbitrary `Lint PR` workflow directly to exfiltrate all of our GitHub secrets", including the npm publishing token (S1).
  - "This workflow change was even flagged by one of our static analysis tools before merge, but we explicitly dismissed the alert because we mistakenly thought our usage was safe." (S1)
- **Attack path (worm, CI aspect):** the second wave "attempts persistence by creating a GitHub Actions workflow file named discussion.yaml. This workflow registers the infected machine as a self-hosted runner and allows attackers to execute arbitrary commands by opening GitHub discussions." (S2)
- **Impact as stated:** the preinstall script scanned for credentials with Trufflehog, pushed them to a new public GitHub repository, and used npm credentials found to publish more malicious packages (S1). By 9:30 AM UTC PostHog had deleted the packages and revoked the publishing tokens (S1).
- **Advisory:** no GHSA or CVE found for the PostHog packages; the post-mortem is the primary source.
- **Controls named by the source** (S1):
  - "We've significantly tightened our package release workflows (moving to the trusted publisher model)."
  - Any PR that modifies a workflow file now needs a review from the security team.
  - "Switched to pnpm 10 (to disable `preinstall`/`postinstall` scripts and use `minimumReleaseAge`)." For users, the post names `minimumReleaseAge` in yarn and pnpm, set "to a high enough value (like 3 days)".
  - GitHub's announced `pull_request_target` changes "would not have protected us against the initial attack" but "would have prevented those copycats automatically for us".
- **Sources:**
  - S1: PostHog, [Shai-Hulud supply chain attack](https://posthog.com/handbook/company/post-mortems/2025-11-26-shai-hulud-attack), post-mortem, 2025-11-26.
  - S2: Palo Alto Networks Unit 42, ["Shai-Hulud" Worm Compromises npm Ecosystem in Supply Chain Attack](https://unit42.paloaltonetworks.com/npm-supply-chain-attack/), updated 2025-11-26.

## Trivy 2026

- **Dates** (S2):
  - February 27, 2026: initial access and credential theft; a malicious Trivy VS Code extension released to OpenVSX.
  - February 28: more secret-dumping workflows.
  - March 1: the attacker deleted earlier GitHub Releases, renamed `aquasecurity/trivy` to `aquasecurity/private-trivy`, made it private and created an empty public repository in its place.
  - March 19: malicious trivy v0.69.4 built and distributed; the compromised PAT revoked at 22:42 UTC.
  - March 22: another organization's service account ran secret-dumping workflows; malicious Docker Hub tags 0.69.5 and 0.69.6 pushed.
  - Exposure windows from the advisory (S1): trivy v0.69.4 "2026-03-19 18:22" to "~21:42"; trivy-action "~17:43" to "2026-03-20 ~05:40"; setup-trivy "~17:43" to "~21:44"; Docker Hub v0.69.5 and v0.69.6 "2026-03-22 15:43" to "2026-03-23 ~01:40".
- **Compromised:**
  - "a malicious Trivy v0.69.4 release", distributed through "GHCR, ECR Public, Docker Hub (both `0.69.4` and `latest` tags), deb/rpm packages, and `get.trivy.dev`" (S1).
  - "76 of 77 version tags in `aquasecurity/trivy-action`" force-pushed; "all 7 tags in `aquasecurity/setup-trivy`" replaced (S1).
  - Docker Hub images `aquasec/trivy:0.69.5` and `0.69.6`, pushed "using separately-compromised Docker Hub credentials (not via GitHub)" (S1).
  - The custom Homebrew tap `aquasecurity/homebrew-trivy` (S1).
  - Trivy VS Code Extension 1.8.12 on OpenVSX, which "contained malicious code designed to leverage local AI coding agent to collect and exfiltrate sensitive information" (S3).
- **Attack path:**
  - February 27: "The attacker exploited a workflow vulnerable through a "pull_request_target" invocation in aquasecurity/trivy" and "Exfiltrated organization-level and repo-level secrets" (S2).
  - February 28: activity by an account named hackerbot-claw, which "appears to be an automated penetration testing bot that scans GitHub for vulnerable projects" (S2).
  - Non-atomic rotation: "Following the initial disclosure on March 1, credential rotation was performed but was not atomic (not all credentials were revoked simultaneously)." (S1) "We later saw that while we rotated credentials of a specific compromised user, that attacker was still present in the system with another user." (S2)
  - v0.69.4: a commit "swapped the `actions/checkout` reference to an imposter commit (`70379aad`) containing a composite action that downloaded malicious Go source files from a typosquatted domain"; `--skip=validate` was added to goreleaser; the tag `v0.69.4` triggered the release pipeline (S1).
  - Shared service accounts: "Highly privileged service accounts were used across the org without scope or isolation and without adhering to the principle of least privilege." (S2)
- **Impact as stated:** the trivy-action payload "Dumps `Runner.Worker` process memory via `/proc/<pid>/mem` to extract secrets" and sweeps "50+ filesystem paths" for credentials, then encrypts and sends them out; if that fails and `INPUT_GITHUB_PAT` is set, it "creates a public `tpcp-docs` repository on the victim's GitHub account" (S1). On March 22 a stolen service account made "43 repositories in aquasec-com" public with names containing "tpcp-docs" (S2).
- **Not affected, per the advisory** (S1):
  - trivy v0.69.3, which "is protected by GitHub's immutable releases feature (enabled March 3, before v0.69.3 was published)".
  - trivy-action 0.35.0, also "protected by GitHub's immutable releases feature (enabled March 4, before 0.35.0 was published)".
  - "trivy images referenced by digest", trivy built from source, and the official Homebrew formula.
  - trivy-action "SHA pinning to a safe commit commit after 2025-04-09". A pin to an older trivy-action commit still pulled a malicious setup-trivy during its window, because trivy-action only began pinning it in PR #456 (S1).
  - A side effect of the attack: "Because the attacker's force-push caused these tags to be treated as immutable releases by GitHub, they cannot be re-created with the same names." Restored tags carry a `v` prefix (S1).
- **Advisories:** [GHSA-69fq-xp46-6x23](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23), repository advisory published 2026-03-21, global entry 2026-03-24; CVE-2026-33634; added to CISA KEV 2026-03-26 (S1, S5). [GHSA-8mr6-gf9x-j8qg](https://github.com/aquasecurity/trivy-vscode-extension/security/advisories/GHSA-8mr6-gf9x-j8qg), CVE-2026-28353, published 2026-02-27 (S3).
- **Controls named by the source:**
  - Advisory (S1): immutable releases; references by image digest; SHA pinning; signature checks with `cosign verify-blob` and `cosign verify` against the Sigstore bundle; "Pin GitHub Actions to Full SHA Hashes".
  - Conclusion post (S2), actions taken:
    - "Revoked all GitHub tokens across all Trivy repositories"; "Ensure no new tokens were issued until existing access was fully revoked"; "Migrate to GitHub Apps and fine-grained tokens (in progress)".
    - "Removed all vulnerable instances of "pull_request_target" workflow trigger"; "Added pipeline linters to enforce secure CI/CD configuration"; "Ensured GitHub Actions are pinned to specific commit SHAs".
    - "Enforced immutable releases where supported (Docker Hub, GitHub Releases)"; "Enforced git tag protection for artifact repositories"; "Added SLSA provenance attestations to Trivy releases", on top of Sigstore signing.
    - "Enforced SSO and IP allow-listing across the organization"; "Require approval before running certain workflows"; "Enforce signed commits (in progress)".
    - Audit log monitoring across GitHub and registries, and artifact monitoring for anomalies.
  - Conclusion post (S2), lesson: "Trivy and its related projects were not uniformly hardened using all available controls, which could have reduced the impact of this attack."
- **Sources:**
  - S1: Aqua Security, [GHSA-69fq-xp46-6x23](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23), published 2026-03-21, global entry updated 2026-03-30.
  - S2: Aqua Security, [Trivy Security incident 2026-03-19 conclusion](https://github.com/aquasecurity/trivy/discussions/10462), 2026-03-30. Earlier thread: [discussion #10425](https://github.com/aquasecurity/trivy/discussions/10425), 2026-03-20.
  - S3: [GHSA-8mr6-gf9x-j8qg](https://github.com/aquasecurity/trivy-vscode-extension/security/advisories/GHSA-8mr6-gf9x-j8qg), published 2026-02-27, updated 2026-03-01.
  - S4: Aqua Security, [Trivy supply chain attack: what you need to know](https://www.aquasec.com/blog/trivy-supply-chain-attack-what-you-need-to-know/), linked from S2 as the customer post; not used for facts here.
  - S5: CISA KEV catalog, version 2026.12.11.

## Checkmarx actions 2026

- **Dates** (S1):
  - March 23, 2026: malicious OpenVSX plugins from about 02:53 to 15:41 UTC; malicious GitHub Actions "available between 12:58 and 16:50 UTC".
  - April 22, 2026: a second wave. Malicious KICS Docker Hub image "from 2026-04-22 12:31:35.883 UTC to 2026-04-22 12:59:46.562 UTC"; ast-github-action tag 2.3.35 "from 2026-04-22 14:17:59 UTC to 2026-04-22 15:41:31 UTC"; VS Code extensions on two marketplaces.
  - May 9, 2026: a modified Jenkins AST plugin; "The malicious window was 2026-05-09 01:25 UTC to 2026-05-10 08:47 UTC."
- **Compromised:** `checkmarx/kics-github-action` and `checkmarx/ast-github-action`; OpenVSX extensions `ast-results` 2.53.0 and `cx-dev-assist` 1.7.0; later the `checkmarx/kics` Docker Hub image, more extension versions and the Jenkins AST plugin (S1). Wiz counts 35 hijacked tags in kics-github-action (S2).
- **Attack path:**
  - Checkmarx: "On March 23, 2026, Checkmarx identified that attackers gained unauthorized access to Checkmarx's GitHub repositories. This access occurred on March 19, 2026 due to the Trivy Supply Chain Attack." (S1)
  - Second wave: "Cached credentials enable publication of malicious KICS Docker image, updated VSCode & DevAssist extensions, and GitHub Action" (S1).
  - Jenkins: "External service account modified Jenkins AST plugin and published to Jenkins Marketplace" (S1).
  - Wiz: the attacker staged imposter commits on a fork and then "used what appears to be a compromised identity to directly update all 35 tags in the project and point them to those staged commits". The identity was the `cx-plugins-releases` service account (S2).
- **Impact as stated:** data "exfiltrated from Checkmarx GitHub repos March 30 using compromised credentials from March wave" was published on the dark web on April 25, 2026 (S1). Mandiant's findings, as Checkmarx reports them: "The AWS production environment was not impacted" and activity was "limited to the Checkmarx GitHub environment, a limited number of infected workstations, and initial reconnaissance of Checkmarx AWS credentials" (S1).
- **Advisory:** no GHSA or CVE found for the two actions (`gh api` returned no repository or global advisories on 2026-12-13). The vendor incident page is the primary source (S1).
- **Controls named by the source:**
  - Checkmarx's own changes (S1): "we have revoked all publishing permissions, revoked all classic GitHub personal access tokens, moved to OIDC authentication across the SDLC, and deployed additional monitoring and forensic tooling". Mandiant's validated work includes "elimination of long-lived static credentials in favor of stronger authentication methods".
  - Checkmarx's customer list (S1): "Pin to specific SHAs rather than mutable tags (latest, debian, alpine)"; "Disable auto-update on IDE extensions"; "Scan images at pull time and validate signatures"; "Restrict egress from CI runners to an allowlist; monitor outbound connections for unexpected domains"; "Treat CI runner credentials as short-lived and tightly scoped."
- **Sources:**
  - S1: Checkmarx, [Update: Ongoing Checkmarx Supply Chain Security Incident](https://checkmarx.com/blog/ongoing-security-updates/), first update 2026-03-23, last updated 2026-07-06.
  - S2: Wiz Research, [KICS GitHub Action Compromised: TeamPCP Strikes Again in Supply Chain Attack](https://www.wiz.io/blog/teampcp-attack-kics-github-action), 2026-03-23, updated 2026-03-24.

## LiteLLM 2026

- **Dates:** "On March 24, 2026 at 10:39 UTC, LiteLLM v1.82.7 was pushed to PyPI. Version v1.82.8 was published soon after. Those packages were live for about 40 minutes before being quarantined by PyPI." (S2)
- **Compromised:** `litellm` 1.82.7 and 1.82.8 on PyPI (S1, S3).
- **Attack path:**
  - PYSEC record: "After an API Token exposure from an exploited Trivy dependency, two new releases of `litellm` were uploaded to PyPI" (S1).
  - Maintainers: "In our security scanning component, we had an unpinned Trivy dependency. Our present understanding is that a compromised Trivy package ran during the scan, had access to environment variables, and enabled attackers to obtain those credentials." (S2)
  - "At the time, everything was running on CircleCI, and all steps shared a common environment." "Release credentials, including credentials for PyPI, GHCR, and Docker publishing, were available as static secrets in the environment." (S2)
  - "Initial evidence suggests the attacker bypassed official CI/CD workflows and uploaded malicious packages directly to PyPI." (S3)
- **Impact as stated:** the code "runs during importing any module from the package" and collects SSH keys, Git and Docker credentials, dotenv files, Kubernetes tokens and more, and sets up persistence (S1). "Customers running the official LiteLLM Proxy Docker image were not impacted. That deployment path pins dependencies in requirements.txt and does not rely on the compromised PyPI packages." (S3)
- **Advisories:** [PYSEC-2026-2](https://github.com/pypa/advisory-database/blob/main/vulns/litellm/PYSEC-2026-2.yaml), published 2026-03-24 (S1). Global malware entry [GHSA-92x9-889m-jgmw](https://github.com/advisories/GHSA-92x9-889m-jgmw), published 2026-07-21, says "LiteLLM was compromised through trivy security scan in a GitHub workflow" and lists 1.82.7, 1.82.8 and 1.107.0 (S4).
- **Controls named by the source** (S2):
  - "Move to pinned, verified SHAs for packages and actions used in CI/CD, avoiding `latest` wherever possible."
  - "Add a cooldown period before upgrading to a new version of a package - allows more time to investigate and verify the new version."
  - "We've pinned all Github Actions, and are working on pinning all CircleCI dependencies as well."
  - Planned "ephemeral credentials for PyPI (Trusted Publisher) and GHCR (Token-based authentication)", isolated CI/CD environments, and cosign-signed Docker images.
  - zizmor added "to help us catch issues such as unpinned dependencies and credential leakage".
- **Sources:**
  - S1: PyPA advisory database, [PYSEC-2026-2](https://github.com/pypa/advisory-database/blob/main/vulns/litellm/PYSEC-2026-2.yaml), published 2026-03-24.
  - S2: LiteLLM, [Security Townhall Updates](https://docs.litellm.ai/blog/security-townhall-updates), 2026-03-27.
  - S3: LiteLLM, [Security Update: Suspected Supply Chain Incident](https://docs.litellm.ai/blog/security-update-march-2026), 2026-03-24, updated to 2026-03-30.
  - S4: GitHub Advisory Database, [GHSA-92x9-889m-jgmw](https://github.com/advisories/GHSA-92x9-889m-jgmw), published 2026-07-21.

## Telnyx 2026

- **Dates:** 4.87.1 published "2026-03-27 03:51", 4.87.2 "2026-03-27 04:07", both "quarantined by PyPI at 2026-03-27 10:13 UTC" (S1).
- **Compromised:** `telnyx` 4.87.1 and 4.87.2 on PyPI (S1).
- **Attack path:** "The attacker obtained the PyPI API token and uploaded malicious packages directly to PyPI, bypassing the GitHub release pipeline entirely. No malicious commits exist in the GitHub repository." (S1) The advisory does not say how the token was obtained.
- **Link to the Trivy campaign:** the advisory attributes the attack "to **TeamPCP** with high confidence", citing an "Identical RSA-4096 public key as the LiteLLM compromise (March 24, 2026)" (S1). The Trivy advisory GHSA-69fq-xp46-6x23 lists this advisory among its references.
- **Impact as stated:** the code runs "on `import telnyx`", harvests SSH keys, cloud credentials, Kubernetes tokens and more, and on Linux and macOS deploys privileged pods if Kubernetes access is found (S1).
- **Advisory:** [GHSA-955r-262c-33jc](https://github.com/team-telnyx/telnyx-python/security/advisories/GHSA-955r-262c-33jc), published 2026-03-27; no CVE (S1).
- **Controls named by the source:** none for the release pipeline. For users the advisory names pinning: "You pinned to version 4.87.0 or earlier" means not affected (S1).
- **Sources:**
  - S1: Telnyx, [GHSA-955r-262c-33jc](https://github.com/team-telnyx/telnyx-python/security/advisories/GHSA-955r-262c-33jc), published 2026-03-27.

## TanStack 2026

- **Dates:** the attacker's fork was created 2026-05-10; the pull request opened "2026-05-11 ~10:49"; the cache entry was saved at 11:29; the malicious publishes happened "between approximately 19:20 and 19:26 UTC" on 2026-05-11 (S1, S2).
- **Compromised:** "84 malicious versions across 42 `@tanstack/*` packages", two versions per package (S1).
- **Attack path:**
  - Summary: "The attacker chained three known vulnerability classes — a `pull_request_target` "Pwn Request" misconfiguration, GitHub Actions cache poisoning across the fork↔base trust boundary, and runtime memory extraction of the OIDC token from the Actions runner process" (S1).
  - `bundle-size.yml` and `labeler.yml`, both `pull_request_target`, ran for the PR with "no first-time-contributor approval required because pull_request_target bypasses that gate" (S2).
  - Permissions did not block the cache: "`actions/cache@v5`'s post-job save is not gated by permissions:. Cache writes use a runner-internal token, not the workflow GITHUB_TOKEN. Setting permissions: contents: read does not block cache mutation." (S2)
  - "Cache scope is per-repo, shared across pull_request_target runs (which use the base repo's cache scope) and pushes to main." (S2)
  - `release.yml` restored the poisoned pnpm store. The malware minted "an OIDC token via the workflow's id-token: write permission and POSTs directly to registry.npmjs.org" (S2). "The publishes were authenticated via the legitimate GitHub Actions OIDC trusted-publisher binding for `TanStack/router`, but the publish workflow itself was not modified." (S1)
  - The memory-extraction script is "the same memory-extraction technique (and verbatim Python script, with attribution comment) used in the tj-actions/changed-files compromise of March 2025" (S2).
- **Impact as stated:** the payload harvests credentials from cloud metadata, Kubernetes, Vault, `~/.npmrc`, GitHub tokens and SSH keys. It "Enumerates packages that the victim maintains" and republishes them "with the same injection, propagating the compromise across npm" (S1). "No npm tokens were stolen and the npm publish workflow itself was not compromised." (S2) Detected publicly "within 20 to 26 minutes" by an external researcher at StepSecurity (S2).
- **Advisories:** [GHSA-g7cv-rxg3-hmpx](https://github.com/TanStack/router/security/advisories/GHSA-g7cv-rxg3-hmpx), published 2026-05-11; CVE-2026-45321; added to CISA KEV 2026-05-27 (S1, S4). Tracking issue [TanStack/router#7383](https://github.com/TanStack/router/issues/7383), opened 2026-05-11.
- **Controls named by the source:**
  - Post-mortem, what could have been better (S2): "pull_request_target workflows had not been audited despite being a long-known dangerous pattern". "Floating refs (`@v6.0.2`, `@main`) on third-party actions create standing supply-chain risk independent of this incident". "OIDC trusted-publisher binding has no per-publish review. Once configured, any code path in the workflow can mint a publish-capable token." "No internal alerting. We learned about the compromise from a third party."
  - Same-day response (S2): all cache entries purged; `bundle-size.yml` restructured; "repository_owner guards added, third-party action refs pinned to SHAs".
  - Follow-up post, done (S3): "Disabled the pnpm cache in our release pipeline." "Removed all caches from GitHub Actions across the affected workflows." "Pinned every action in the org to a commit SHA." "Enforced non-SMS 2FA across npm and GitHub." "Removed every use of pull_request_target from our CI." "Upgraded every repo to pnpm 11, so we inherit the ecosystem install-cooldown behaviour."
  - Follow-up post, planned (S3): zizmor "as a required PR check on every repo"; CODEOWNERS on `.github` folders; replacing the setup cache with `actions/cache/restore`, which has "no implicit write-on-exit".
  - Advisory workaround (S1): `npm config set ignore-scripts true` "as a temporary defense-in-depth measure".
- **Sources:**
  - S1: TanStack, [GHSA-g7cv-rxg3-hmpx](https://github.com/TanStack/router/security/advisories/GHSA-g7cv-rxg3-hmpx), published 2026-05-11, updated 2026-05-12.
  - S2: Tanner Linsley, TanStack, [Postmortem: TanStack npm supply-chain compromise](https://tanstack.com/blog/npm-supply-chain-compromise-postmortem), 2026-05-11, last updated 2026-05-15.
  - S3: Sarah Gerrard, TanStack, [Hardening TanStack After the npm Compromise](https://tanstack.com/blog/incident-followup), 2026-05-12.
  - S4: CISA KEV catalog, version 2026.12.11.

## Grafana Labs TanStack follow-on 2026

- **Dates** (S1): "19:21 11 May - First malicious code executed on self-hosted runners by Shai Hulud threat actors, leaking credentials." "07:21 14 May - First malicious commit made by the threat actor using grafana-delivery-bot". "13:28 14 May - Data exfiltration of repos begins." "17:39 16 May - Compromise confirmed; incident declared."
- **Compromised:** Grafana Labs' GitHub environment. "A bad actor utilized that overlooked credential to clone our entire repository collection. They then reached out on May 16, demanding a ransom to prevent a code leak." (S1)
- **Attack path:** "The TanStack supply chain attack hit us on May 11 via the Mini Shai-Hulud campaign. At the time, we believed we had successfully rotated every credential involved in this incident. We missed one." (S1)
- **Impact as stated:** "The incident was strictly limited to Grafana Labs' GitHub environment. There was no unauthorized access to customer production systems, and the Grafana Cloud platform was not affected." (S1) The downloaded content included internal repositories with "business contact names and email addresses" (S1). Grafana did not pay (S1).
- **Advisory:** none; vendor posts only.
- **Controls named by the source** (S1):
  - "high-impact controls, including a token broker, fine-grained access controls, additional alerting, and static analysis".
  - "we have moved off of certain GitHub Actions and now use more tightly scoped actions with short-lived tokens".
  - Before a repository was unfrozen it had to be "transitioned to use a GitHub application token broker for short-term, finely-scoped credentials".
  - Image pushes moved from Docker Hub to Google Cloud Artifact Registry.
  - "compartmentalizing our GitHub organizations and isolating all archived repos into a dedicated organization with actions disabled".
- **Sources:**
  - S1: Joe McManus, Grafana Labs, [Post-incident review for TanStack npm supply chain ransom incident](https://grafana.com/blog/post-incident-review-for-tanstack-npm-supply-chain-ransom-incident/), 2026-06-23.
  - S2: Grafana Labs, [Grafana Labs security update: Latest on TanStack npm supply chain ransomware incident](https://grafana.com/blog/grafana-labs-security-update-latest-on-tanstack-npm-supply-chain-ransomware-incident/), May 2026; listed for completeness, not used for facts here.

## Coverage limits

- No spotbugs maintainer statement was found. The spotbugs steps of the tj-actions chain rest on Unit 42, which says the maintainer confirmed them.
- The reviewdog advisory and Unit 42 name different malicious commits for the `v1` tag (`f0d342d` and `b833eecd`). Both are recorded as each source states them.
- The Ultralytics PYSEC record lists 8.3.43 and 8.3.44 as affected; PyPI's analysis names only 8.3.41, 8.3.42, 8.3.45 and 8.3.46.
- GHSA-92x9-889m-jgmw also lists `litellm` 1.107.0. That version was not checked against a maintainer statement, so it is not described here.
- The GhostAction page carries later updates headed "September 15, 2026" and "October 6, 2026", the second linking to a new wave. Neither was checked, and only the September 2025 campaign is described.
- Other packages and organizations named in Shai-Hulud second-wave reporting are not covered; only PostHog published a post-mortem that was read.
- The Microsoft and Aqua customer posts on Trivy were not used; the Aqua advisory and the maintainers' GitHub discussion are the primary sources.
