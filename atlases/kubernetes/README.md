# Kubernetes atlas

How public projects and companies lint, validate and secure Kubernetes manifests and Helm charts. It covers the tools and their rules, what CI runs in repositories that ship manifests or charts, which checks those repositories turn off and why, what published guidance asks for, and what practitioners write about it.

## Snapshot

- **Date:** 2026-12-13, for release tags, repository default branches, star counts, code-search results and fetched pages.
- **Reference versions:**
  - kubeconform v0.8.0, kube-linter v0.8.3, kube-score v1.20.0, Polaris v10.2.8.
  - Kubescape v4.0.21, Trivy v0.77.0 (trivy-checks v2.3.1), Checkov 3.4.14, conftest v0.71.1.
  - Kyverno v1.20.0, Pluto v5.24.7, Helm v4.3.3, chart-testing v3.15.0.

## Numbers

| Count | What was counted |
| ---: | --- |
| 12 | Tools described in full in [tools.md](tools.md), plus 6 more that are archived, unmaintained or out of scope. |
| 63 | kube-linter v0.8.3 built-in checks, 31 of them on by default. kube-score v1.20.0 has 39 checks, Polaris v10.2.8 has 44, and Trivy has 79 KSV checks. |
| 174 | Repositories surveyed: 52 chart repositories, 94 projects, 28 platform or sample repositories. They come from 193 hand-picked names, of which 189 could be read and 15 hold no chart, manifest or kustomization. |
| 70 | Surveyed repositories that run chart-testing (`ct`); 57 of them also start a kind cluster. |
| 16 | Surveyed repositories that run a policy or security linter on Kubernetes files: kube-linter, kube-score, Kubescape, `trivy config`, Checkov, conftest, Kyverno CLI or gator. 18 run kubeconform or kubeval. None run Polaris. |
| 16 | Surveyed repositories that render and validate in the same CI or build file. |
| 99 / 813 | Charts with a `values.schema.json`, out of 813 charts in 141 repositories. |
| 16 / 171 | Repositories that pin at least one image by `sha256` digest, out of 171 with sampled files. |
| 303 | Repositories with a kube-linter config in the code-search sample (319 configs). 126 of them exclude `no-read-only-root-fs`, the most-excluded check. |
| 54 | Practitioner sources: engineering blogs, project docs, one talk transcript and tutorials. |
| 25 | Recurring practices in [recurring-checks.md](recurring-checks.md), with 9 guidance sources. |

## Files

| File | Contents |
| --- | --- |
| [tools.md](tools.md) | Each tool: release, license, rules, config, output, inline suppression and whether it can be refused, offline behaviour, distribution and signatures, maintenance. Full check lists for kube-linter, kube-score, Polaris and Trivy KSV. An overlap table maps one practice to each tool's check. |
| [repos.md](repos.md) | The 174-repository survey: tools in CI, configs and stated reasons, schemas, chart testing, digests, resources, probes, security context, rendered checks. A code-search sample adds 303 kube-linter configs, ignore annotations, and kube-score, kubeconform and `ct` settings. |
| [recurring-checks.md](recurring-checks.md) | Practices that recur across guidance (Pod Security Standards, CIS, NSA/CISA, EKS, AKS, GKE, OpenShift, Helm, Kubernetes docs), the survey and the practitioner sources, with who states or runs each one. |
| [practitioners.md](practitioners.md) | 54 sources with URL, date, org or author, the practice stated and a verbatim quote, tagged by topic. |

## Method

- **Tools:** source read at each release tag; check lists generated from the source. Maintenance counts come from the GitHub API ([tools.md](tools.md) intro).
- **Survey:**
  - The GitHub API gave each repository's default branch, commit and full file tree.
  - CI, build and config files, plus a sample of charts and manifests, were fetched at that commit.
  - Tools and practices were detected by text match on non-comment lines. The method and its patterns are in [repos.md](repos.md#detection).
- **Code search:** GitHub code search, at most 300 files read per query, each at the commit in the result. Reported totals are GitHub's estimates.
- **Guidance and practitioner pages:** GitHub files were read at pinned commits; web pages were fetched with a headless browser. Each quote was matched against the fetched text.
- **Working notes:** a private notes file was used as input. Every fact taken from it was checked again against a primary source, and its choices and advice were dropped.

## Coverage limits

- **CI the survey cannot see:**
  - CI configured outside the repository: Prow jobs in kubernetes/test-infra, reusable workflows from other repositories, internal pipelines.
  - Checks inside Go or shell test harnesses that the file selection did not fetch.
- **Makefile and script matches:** a mention can be an install target rather than a run. Known cases are marked in [repos.md](repos.md).
- **Practice columns:** sampled from at most 8 charts and 25 manifests per repository, by text match. A value set by a helper template, an overlay or a CRD default is not seen.
- **Repository list:** hand-picked for prominence, not drawn at random. Counts describe this list only.
- **Code-search totals:** approximate. Samples follow GitHub's relevance ranking.
- **NSA/CISA Kubernetes Hardening Guidance v1.2:** the PDF returned 403 and was not read. The atlas cites the Kubernetes blog summary of v1.0 instead.
- **CIS Benchmark:** the PDF is gated. Section 5 is taken from kube-bench's `cis-2.0` encoding.
- **KubeCon talks:** abstract pages returned 403. The one talk cited is a QCon London transcript.
- **Cluster-side policy:** admission policies live in clusters, so the survey sees only what CI runs.
