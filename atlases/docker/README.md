# Docker atlas

How public projects and companies lint, check and secure Dockerfiles, Compose files and container images: the tools and their rules, what 232 public repos run and turn off, the practices that recur across standards and company docs, and who states them.

## Snapshot

- Date: 2026-12-13, for release tags, repository default branches, star counts and fetched pages.
- Reference versions:
  - hadolint v2.16.1;
  - BuildKit Dockerfile frontend 1.29.0, BuildKit v0.35.2 and buildx v0.39.1;
  - docker compose v5.8.1;
  - trivy v0.77.0 with trivy-checks v2.3.1;
  - grype v0.122.1, syft v1.57.2 and cosign v3.1.6;
  - dockle v0.4.15, dclint v3.1.0 and KICS v2.2.3;
  - Checkov 3.4.14.

## Numbers

| Count | What was counted |
| ---: | --- |
| 252 | Repos sampled: 41 CNCF graduated, the 100 most-starred with a root Dockerfile, and 116 found by code search. Five sit in two groups. 232 have a Dockerfile or Containerfile. |
| 1884 | Dockerfiles read, of 2250 found. At most 60 were read per repo. |
| 20.2% | External `FROM` lines pinned by digest: 629 of 3108. 80 of 232 repos pin at least one. 19 pin all of them. |
| 23.3% | Dockerfiles whose final stage runs as non-root: 439 of 1884. |
| 45 | Repos that run hadolint in CI, including through super-linter or MegaLinter. 36 repos have a hadolint config. |
| 26 | Repos whose hadolint config ignores DL3008 (apt pinning), the most-ignored rule. |
| 51 | Repos with a BuildKit check signal: 16 run `build --check` in CI and 37 carry a `# check=` directive. |
| 50 | Repos that scan images for CVEs in CI. |
| 52 | Repos that produce an SBOM in CI. |
| 35 | Repos that sign or verify images with cosign in CI. No repo uses notation. |
| 53 | Repos that produce image provenance in CI. |
| 73 | hadolint `DL` rules at v2.16.1. |
| 22 | BuildKit build checks at Dockerfile frontend 1.29.0. The docs reference lists 21. |
| 11 | Tools described in [tools.md](tools.md). |
| 36 | Recurring practices in [recurring-checks.md](recurring-checks.md). |
| 75 | Sources in [practitioners.md](practitioners.md). No talks. |

## Files

| File | Contents |
| --- | --- |
| [tools.md](tools.md) | hadolint, BuildKit build checks, `docker compose config`, trivy, grype, syft, cosign, dockle, dclint, KICS and Checkov. Release, license, every rule, config, output formats, inline suppression, network use, distribution and maintenance. Ends with the rule overlap across tools. |
| [repos.md](repos.md) | The 232 repos: tools in CI, hadolint configs and the reasons they give, `# check=` directives, digest pinning, final `USER`, multi-stage builds, `.dockerignore`, SBOM, signing and provenance. Totals by group and a row per repo. |
| [recurring-checks.md](recurring-checks.md) | 36 practices that recur across sources, with verbatim quotes, the sources that state each one, and the matching survey count. |
| [practitioners.md](practitioners.md) | Standards, vendor and company docs, engineering blogs, project docs and tutorials, with date, author, the practices each states and a verbatim quote. |

## Method

- Tools: release metadata came from the GitHub REST API. Rule lists were read from source at the release tag. Line links point to that tag.
- Repos: files were read through the GitHub API at each repo's default-branch head commit. Nothing was built or run. The sample, patterns and classification rules are in [repos.md](repos.md#method).
- Practices and practitioners: pages were fetched as text on 2026-12-13. Every quote in recurring-checks.md and practitioners.md was matched against the fetched copy. One NIST quote spans a hyphenated line break and was checked by hand.

## Coverage limits

- Tool detection is a text match over a fixed list of CI files. A tool called from another script, from a reusable workflow in another repo, or from CI outside the repo is not seen.
- A `USER` set inside a base image is not read. "No `USER`" can still mean the image runs as non-root.
- Test and example Dockerfiles are counted. [repos.md](repos.md#base-image-pinning) also gives production-path counts.
- Nine repos had more than 60 Dockerfiles and were capped. One repo tree (openclaw/openclaw) came back truncated.
- GitHub code search returns at most 1000 results per query, ranked by relevance. The Code search group was found through the tools themselves, so its tool counts run higher.
- Star thresholds (over 15000 for the top group, 1000 or more for the code-search group) leave out smaller projects.
- No company publishes its internal Dockerfile lint config. Configuration evidence comes from open-source repos.
- CIS check IDs and titles come from docker-bench-security, not the registration-walled PDF.
- Talks are not covered. Several large engineering blogs had no relevant post; [practitioners.md](practitioners.md#not-found-or-not-fetched) lists them.
- No tool was run. Network use and offline behaviour come from source and docs.
- recurring-checks.md links trivy-checks at commit `5d3d34e` (2026-12-08). tools.md uses tag v2.3.1, which trivy v0.77.0 pins.
- Each file states its own limits where it has more.
