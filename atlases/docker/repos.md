# Repos

A survey of how 232 public GitHub repos that build container images lint, scan, sign and harden them.
Snapshot: 2026-12-13.
Each repo was read at the head commit of its default branch on that day.
The per-repo table links that commit.
Every count below was produced by the scripts described in [Method](#method) and is a text match, not a build.

## Sample

252 repos came from three groups. 232 of them hold at least one Dockerfile or Containerfile.

| Group | How the repos were chosen | Repos | With a Dockerfile |
| --- | --- | ---: | ---: |
| CNCF graduated | Every `project: graduated` entry with a GitHub `repo_url` in [cncf/landscape `landscape.yml`](https://github.com/cncf/landscape/blob/4fd2075d387e93d5f1505ac4529e806333b6a07d/landscape.yml) | 41 | 31 |
| Top 100 | The 1000 repos returned by GitHub repository search `stars:>15000 fork:false archived:false pushed:>2026-09-01`, sorted by stars. 200 of them have a `Dockerfile` or `Containerfile` at the root. The group is the 100 most-starred of those 200. | 100 | 100 |
| Code search | 10 GitHub code-search queries (below) returned 6614 distinct repos. The group is every one with 1000 or more stars that is not a fork and not archived. | 116 | 106 |

Three repos sit in both Top 100 and Code search. Two sit in both Top 100 and CNCF graduated. A repo in two groups counts once in "All" and once in each group column.

Code-search queries, run on 2026-12-13 against the GitHub REST `search/code` endpoint. That endpoint returns at most 1000 results per query, ranked by relevance, so the 1000 fetched results are not a random sample of the total.

| Query | Total results reported | Results fetched |
| --- | ---: | ---: |
| `filename:.hadolint.yaml` | 3708 | 1000 |
| `filename:.hadolint.yml` | 474 | 474 |
| `hadolint path:.github/workflows` | 13920 | 1000 |
| `"check=skip" filename:Dockerfile` | 2764 | 1000 |
| `"check=error" filename:Dockerfile` | 20480 | 1000 |
| `"call=check" path:.github/workflows` | 15 | 15 |
| `"build --check" path:.github/workflows` | 1206 | 1000 |
| `grype path:.github/workflows` | 7024 | 1000 |
| `trivy-action path:.github/workflows` | 60672 | 1000 |
| `"trivy image" path:.github/workflows` | 12592 | 1000 |

The Code search group was found by searching for the tools themselves. Its tool counts are higher than the other two groups for that reason.

The 20 repos with no Dockerfile or Containerfile in their tree:
[in-toto/in-toto](https://github.com/in-toto/in-toto), [theupdateframework/python-tuf](https://github.com/theupdateframework/python-tuf), [spiffe/spiffe](https://github.com/spiffe/spiffe), [crossplane/crossplane](https://github.com/crossplane/crossplane), [knative/serving](https://github.com/knative/serving), [kubeflow/kubeflow](https://github.com/kubeflow/kubeflow), [cloudevents/spec](https://github.com/cloudevents/spec), [helm/helm](https://github.com/helm/helm), [fluent/fluentd](https://github.com/fluent/fluentd), [open-telemetry/community](https://github.com/open-telemetry/community), [HariSekhon/DevOps-Bash-tools](https://github.com/HariSekhon/DevOps-Bash-tools), [HariSekhon/Nagios-Plugins](https://github.com/HariSekhon/Nagios-Plugins), [WordPress/Requests](https://github.com/WordPress/Requests), [crest-browser/Crest](https://github.com/crest-browser/Crest), [denoland/std](https://github.com/denoland/std), [freelensapp/freelens](https://github.com/freelensapp/freelens), [msys2/MINGW-packages](https://github.com/msys2/MINGW-packages), [openebs/openebs](https://github.com/openebs/openebs), [reacher-z/Awesome-CUA](https://github.com/reacher-z/Awesome-CUA), [xinxuxin/keystone-bench](https://github.com/xinxuxin/keystone-bench).

## Method

- Metadata (stars, fork, archived, default branch, head commit) came from the GitHub GraphQL API.
- The full file list came from the git trees API at the head commit. One tree came back truncated: openclaw/openclaw.
- Files were read from `raw.githubusercontent.com` at that commit. Nothing was built, pulled or run.
- A Dockerfile is any file named `Dockerfile`, `Dockerfile.*`, `*.dockerfile`, `Containerfile` or `Containerfile.*`. Paths under `vendor/`, `node_modules/`, `third_party/`, `third-party/`, `testdata/`, `fixtures/`, `__fixtures__/` and `.git/` were skipped.
- Dockerfiles were sorted by depth, then path, and the first 60 per repo were read. 1884 of 2250 Dockerfiles found were read. Nine repos hit the cap: DataDog/integrations-core (62), HariSekhon/Dockerfiles (100), Human-Agent-Society/reef (168), Osmantic/ODS (127), apache/arrow (73), cdxgen/cdxgen (76), cisagov/thorium (63), cypress-io/cypress-docker-images (70), oxsecurity/megalinter (167).
- Test Dockerfiles are included. "Production path" means a path with no `test`, `tests`, `e2e`, `example(s)`, `testing`, `sample(s)`, `integration`, `fixture(s)`, `demo(s)` or `benchmark(s)` segment.
- `FROM` lines were classified after substituting global `ARG` defaults:
  - stage: names an earlier stage alias;
  - scratch;
  - digest: contains `@sha256:`;
  - variable: still contains `$` after substitution;
  - untagged: no `:` in the last path segment;
  - latest: the tag is `latest`;
  - tag: any other tag.
- External `FROM` lines are digest + tag + latest + untagged + variable.
- Final `USER` is the last `USER` in the final stage. When the final stage is `FROM <earlier stage>` with no `USER`, the earlier stage's `USER` is used. `root` or `0` (with any group) is root. A value with `$` is "variable". Any other value is non-root. A final stage with no `USER` whose base image name contains `nonroot` is counted as non-root. A `USER` set inside a base image is not seen.
- Multi-stage means two or more `FROM` lines.
- `.dockerignore` means any file named `.dockerignore` or ending in `.dockerignore` anywhere in the tree.
- CI files read: `.github/workflows/*.yml`, `.github/actions/**/action.yml`, `.gitlab-ci.yml`, `.circleci/config.yml`, `azure-pipelines.yml`, `.pre-commit-config.yaml`, `Jenkinsfile`, `.drone.yml`, `cloudbuild.yaml`, `.buildkite/**.yml`; `Makefile`, `Taskfile.yml`, `justfile`, `docker-bake.hcl`, `docker-bake.json`, `.goreleaser.yml` and `*.mk` at depth 2 or less; and `*.sh` directly under `hack/`, `scripts/`, `script/`, `build/` or `ci/`. Whole-line YAML comments were stripped first.
- hadolint configs are files named `.hadolint.yaml`, `.hadolint.yml`, `hadolint.yaml` or `hadolint.yml`, outside `.github/workflows/`, parsed with `yq`. Files whose keys include none of hadolint's config keys were skipped. A stated reason is a `#` comment on the same line as the rule code, or the comment block directly above it.
- A hadolint pragma is a Dockerfile comment matching `# hadolint [global|stage] ignore=...`.

Tool patterns (case-insensitive regex over the CI files above):

```text
hadolint                   hadolint
build --check              (docker|buildx) ... build ... --check | --call[= ]check | call: check | call=check
trivy                      \btrivy\b | trivy-action | setup-trivy
trivy image mode           scan-type: image | trivy image | image-ref: | trivy-action with no scan-type (its default is image)
grype                      \bgrype\b | anchore/scan-action
syft                       \bsyft\b | anchore/sbom-action
BuildKit SBOM flag         sbom: true | --sbom (not =false, not npm/syft/cyclonedx lines) | --attest type=sbom | sboms:
provenance                 provenance: true|mode= | --provenance (not =false, not npm) | --attest type=provenance | generator_container_slsa3 | actions/attest with subject-digest, subject-name or push-to-registry
cosign (any use)           \bcosign\b
cosign image signing       cosign sign|attest|verify|verify-attestation | docker_signs:
notation                   notation sign | notaryproject/notation
Docker Scout               docker/scout-action | docker scout
Snyk Container             snyk/actions/docker | snyk container
dockle / KICS / Checkov    \bdockle\b | \bkics\b | \bcheckov\b
dclint                     \bdclint\b | docker-compose-linter
compose config             docker compose|docker-compose [global flags] config
super-linter / MegaLinter  super-linter | megalinter
OpenSSF Scorecard          ossf/scorecard-action
```

## Totals by group

Counts are repos unless the row says Dockerfiles or `FROM` lines. Percentages use the group's repos with a Dockerfile as the base.

| Measure | All (232) | CNCF graduated (31) | Top 100 (100) | Code search (106) |
| --- | ---: | ---: | ---: | ---: |
| hadolint in CI (incl. super-linter, MegaLinter) | 45 (19.4%) | 1 (3.2%) | 8 (8.0%) | 38 (35.8%) |
| hadolint config file | 36 (15.5%) | 1 (3.2%) | 5 (5.0%) | 32 (30.2%) |
| BuildKit checks: `build --check` in CI or a `# check=` directive | 51 (22.0%) | 1 (3.2%) | 2 (2.0%) | 49 (46.2%) |
| trivy in CI (any mode) | 47 (20.3%) | 6 (19.4%) | 7 (7.0%) | 35 (33.0%) |
| Image scan in CI (trivy image, grype, Scout or Snyk) | 50 (21.6%) | 6 (19.4%) | 7 (7.0%) | 38 (35.8%) |
| SBOM in CI (syft or BuildKit SBOM flag) | 52 (22.4%) | 6 (19.4%) | 21 (21.0%) | 25 (23.6%) |
| Image signing in CI (cosign sign/attest/verify) | 35 (15.1%) | 10 (32.3%) | 10 (10.0%) | 16 (15.1%) |
| Image provenance in CI | 53 (22.8%) | 6 (19.4%) | 23 (23.0%) | 26 (24.5%) |
| `docker compose config` in CI | 13 (5.6%) | 0 (0.0%) | 6 (6.0%) | 7 (6.6%) |
| Compose file in the tree | 134 (57.8%) | 11 (35.5%) | 61 (61.0%) | 65 (61.3%) |
| Every external `FROM` pinned by digest | 19 (8.2%) | 2 (6.5%) | 6 (6.0%) | 11 (10.4%) |
| Some but not all external `FROM` pinned by digest | 61 (26.3%) | 10 (32.3%) | 24 (24.0%) | 30 (28.3%) |
| Multi-stage Dockerfile (at least one) | 175 (75.4%) | 20 (64.5%) | 72 (72.0%) | 86 (81.1%) |
| `.dockerignore` in the tree | 183 (78.9%) | 18 (58.1%) | 83 (83.0%) | 86 (81.1%) |
| External `FROM` lines pinned by digest | 629/3108 (20.2%) | 126/408 (30.9%) | 124/630 (19.7%) | 389/2116 (18.4%) |
| Dockerfiles whose final stage runs as non-root | 439/1884 (23.3%) | 67/278 (24.1%) | 115/391 (29.4%) | 263/1240 (21.2%) |

## Tools in CI

| Tool | All | CNCF graduated | Top 100 | Code search |
| --- | ---: | ---: | ---: | ---: |
| hadolint (direct) | 42 | 1 | 8 | 35 |
| super-linter | 3 | 0 | 0 | 3 |
| MegaLinter | 1 | 0 | 0 | 1 |
| `docker build --check` / `--call=check` | 16 | 0 | 1 | 16 |
| trivy (any mode) | 47 | 6 | 7 | 35 |
| grype | 16 | 1 | 1 | 15 |
| Docker Scout | 1 | 0 | 0 | 1 |
| Snyk Container | 1 | 1 | 0 | 0 |
| dockle | 1 | 0 | 0 | 1 |
| KICS | 1 | 0 | 0 | 1 |
| Checkov | 3 | 0 | 0 | 3 |
| dclint | 0 | 0 | 0 | 0 |
| `docker compose config` | 13 | 0 | 6 | 7 |
| syft | 26 | 5 | 5 | 16 |
| BuildKit SBOM flag | 34 | 4 | 17 | 13 |
| cosign (any use) | 47 | 15 | 12 | 21 |
| cosign image signing | 35 | 10 | 10 | 16 |
| notation | 0 | 0 | 0 | 0 |
| Image provenance | 53 | 6 | 23 | 26 |
| OpenSSF Scorecard action | 41 | 18 | 5 | 20 |

Repos for the tools that appear in three or fewer repos:

- Docker Scout: [fleetdm/fleet](https://github.com/fleetdm/fleet/tree/8bc49932b16400c35288cc40c896d53f67f73eac).
- Snyk Container: [argoproj/argo-cd](https://github.com/argoproj/argo-cd/tree/7f23cbb6d77d34ee1a1bc9f9e93840d1cff3eead).
- dockle: [fluent/fluent-bit](https://github.com/fluent/fluent-bit/tree/11b1abf9ce8eb925d648fd9f78ab688f18750592).
- KICS: [HariSekhon/Dockerfiles](https://github.com/HariSekhon/Dockerfiles/tree/b38ac95de8be22e481385ae220ea2949fe24ba51).
- Checkov: [HariSekhon/Dockerfiles](https://github.com/HariSekhon/Dockerfiles/tree/b38ac95de8be22e481385ae220ea2949fe24ba51), [super-linter/super-linter](https://github.com/super-linter/super-linter/tree/2ceff9bf7a7d19b102e71af6206fb0fd879f942e), [vllm-project/production-stack](https://github.com/vllm-project/production-stack/tree/405a2fa79992754d31f754c31b1eabb7183a540e).
- super-linter: [appleboy/CodeGPT](https://github.com/appleboy/CodeGPT/tree/fe85deb464a2fed3c6cc790f76be93e5c4df3b55), [schemacrawler/SchemaCrawler](https://github.com/schemacrawler/SchemaCrawler/tree/0785b314d856c9c8f212ff335163861c67a1ec30), [super-linter/super-linter](https://github.com/super-linter/super-linter/tree/2ceff9bf7a7d19b102e71af6206fb0fd879f942e). MegaLinter: [oxsecurity/megalinter](https://github.com/oxsecurity/megalinter/tree/efae87cd713e9f81a478b1122d7f2a58794351da).
- dclint and notation: no repo.

trivy scan modes, counted per repo (a repo can use more than one):

| Mode | Repos |
| --- | ---: |
| image | 35 |
| fs, rootfs or repo | 16 |
| config | 2 |
| sbom | 1 |
| mode not found in the CI text | 7 |

Scanner config files in the tree, counted per repo: `.trivyignore` 15, `.grype.yaml` 6, `trivy.yaml` 6, `.checkov.yaml` 2, `.checkov.yml` 1, `.trivyignore.yaml` 1.

## BuildKit check directives

37 repos carry a `# check=` directive in at least one Dockerfile. In 16 repos the CI runs `build --check` or `--call=check`.
Counts below are Dockerfiles and repos. A directive that skips two rules counts under each rule.

| Directive | Dockerfiles | Repos | Repos (when three or fewer) |
| --- | ---: | ---: | --- |
| `skip=InvalidDefaultArgInFrom` | 47 | 17 | — |
| `error=true` | 40 | 2 | [cilium/cilium](https://github.com/cilium/cilium/tree/debef23da7ba53694c46bad6080a589314c55e82), [vdaas/vald](https://github.com/vdaas/vald/tree/feed478eef5bbd4334afcaa98e604201c22fbb7b) |
| `skip=SecretsUsedInArgOrEnv` | 19 | 11 | — |
| `skip=FromPlatformFlagConstDisallowed` | 6 | 4 | — |
| `skip=RedundantTargetPlatform` | 4 | 2 | [dani-garcia/vaultwarden](https://github.com/dani-garcia/vaultwarden/tree/d181d2a2c5dcf0cb705194266463c32cd6fd56ee), [stalwartlabs/stalwart](https://github.com/stalwartlabs/stalwart/tree/6e832020a8f677af30f9b91535b7773a31f6e7fc) |
| `skip=InvalidBaseImagePlatform` | 2 | 2 | [docker/docs](https://github.com/docker/docs/tree/79433868d4795f4a5a72c5d036f22ef3f191e856), [fluent/fluent-bit](https://github.com/fluent/fluent-bit/tree/11b1abf9ce8eb925d648fd9f78ab688f18750592) |
| `skip=UndefinedVar` | 1 | 1 | [autowarefoundation/autoware](https://github.com/autowarefoundation/autoware/tree/796bc49b886c792d133983d3f75baa8beae86721) |
| `skip=CopyIgnoredFile` | 1 | 1 | [verdaccio/verdaccio](https://github.com/verdaccio/verdaccio/tree/9ada3b9062bf02dca26e387d27d2ee57e3df8fa1) |

Repos with a directive: DataDog/datadog-agent, GoogleCloudPlatform/cloud-foundation-toolkit, RackulaLives/Rackula, Stirling-Tools/Stirling-PDF, WordPress/openverse, airbytehq/airbyte, aleksilassila/reiverr, andrii-kryvoviaz/slink, arangodb/arangodb, autobrr/netronome, autowarefoundation/autoware, bojieli/ai-agent-book, bokeh/bokeh, browser-use/browser-use, cilium/cilium, cypress-io/cypress-docker-images, dani-garcia/vaultwarden, ddev/ddev, docker/docs, fluent/fluent-bit, freelabz/secator, imagegenius/docker-immich, kata-containers/kata-containers, lgse/strata, loomio/loomio, n8n-io/n8n, onyx-dot-app/onyx, pipe-cd/pipecd, projectcalico/calico, rpardini/docker-registry-proxy, scala-native/scala-native, serversideup/docker-php, stalwartlabs/stalwart, thechangelog/changelog.com, vdaas/vald, verdaccio/verdaccio, wasp-lang/wasp.

## Base-image pinning

| `FROM` kind | All Dockerfiles | Production path only |
| --- | ---: | ---: |
| tag | 1888 | 1647 |
| digest | 629 | 587 |
| variable | 297 | 242 |
| untagged | 166 | 111 |
| latest | 128 | 110 |
| stage | 642 | 598 |
| scratch | 146 | 133 |
| External total | 3108 | 2697 |

- 629 of 3108 external `FROM` lines (20.2%) pin a digest. Leaving out `variable` lines, it is 629 of 2811 (22.4%).
- On production paths only: 587 of 2697 (21.8%).
- By repo: every external `FROM` pinned 19, some pinned 61, none pinned 146, every external `FROM` set by a build arg 6. 80 of 232 repos (34.5%) pin at least one `FROM` by digest.
- A digest can also come in through a build arg default; those lines count as digest because the default is substituted. A digest passed only at build time counts as variable.

Repos with every external `FROM` pinned by digest: [dragonflyoss/dragonfly](https://github.com/dragonflyoss/dragonfly/tree/b2d3d85e1861d9f1fad57d918731235f33890455), [cubeFS/cubefs](https://github.com/cubeFS/cubefs/tree/9a10902822e6717fcf7b9e40582467a3e1430cc0), [JuliusBrussee/caveman](https://github.com/JuliusBrussee/caveman/tree/c5fea1e0b4f1a619f1c92f0ca5faa78d746bff97), [browser-use/browser-use](https://github.com/browser-use/browser-use/tree/b9e14693e63f32154d30ba1959d7f83ac35800ab), [koala73/worldmonitor](https://github.com/koala73/worldmonitor/tree/553dcd0051f63dba9ce1594ba661bb6fc2b1e9e2), [bilawalsidhu/gods-eye-view](https://github.com/bilawalsidhu/gods-eye-view/tree/f7b50a93991cc42da8712143a349d99b03cb254d), [zylon-ai/private-gpt](https://github.com/zylon-ai/private-gpt/tree/80be96c32428589979426c3fc9322275777f7c03), [gogs/gogs](https://github.com/gogs/gogs/tree/43bf2190ee540967c0564fddfd9ae8168a37d0c1), [ArcadeData/arcadedb](https://github.com/ArcadeData/arcadedb/tree/fe1c85eb1c8619f78dd3dc8c14a326eafdaaf3ed), [LycheeOrg/Lychee](https://github.com/LycheeOrg/Lychee/tree/3a52dd1b9717850f4523f992ad00b00190b7d93e), [NVIDIA/dcgm-exporter](https://github.com/NVIDIA/dcgm-exporter/tree/517dd340bea6a7af9688a0f39992b203aec21bfe), [Stirling-Tools/Stirling-PDF](https://github.com/Stirling-Tools/Stirling-PDF/tree/be83ff25cf37f9a72ef81f544f411e5c4769ff3a), [brave/brave-search-mcp-server](https://github.com/brave/brave-search-mcp-server/tree/11c2711b32429dc0e867edc9ba8de34ebd857f78), [favonia/cloudflare-ddns](https://github.com/favonia/cloudflare-ddns/tree/cfdd399601695661e95d2f0f6d49bfdfcf146ef6), [go-swagger/go-swagger](https://github.com/go-swagger/go-swagger/tree/0a9fe66c17c7f8bbd98fb3dd85af607ff82d5335), [lklynet/aurral](https://github.com/lklynet/aurral/tree/c6a7c9eb13a6241a668c1b7d3e561859284b4d22), [rmyndharis/OpenWA](https://github.com/rmyndharis/OpenWA/tree/ebdd6a77b13fe8473a5cef63bb6ac6bcfc020ab2), [seerr-team/seerr](https://github.com/seerr-team/seerr/tree/a60e1da63d94d28c417141ce49eeb25faaaf4b5a), [weaveworks/weave-gitops](https://github.com/weaveworks/weave-gitops/tree/936e848c4e001355fccdfee61c0d54e4a9917183).

## Final USER

| Final stage user | All Dockerfiles | Production path only |
| --- | ---: | ---: |
| no `USER` (runs as the base image's user) | 1376 | 1079 |
| non-root `USER` | 415 | 389 |
| no `USER`, base image name contains `nonroot` | 24 | 16 |
| `USER root` or `USER 0` | 43 | 37 |
| `USER` from a variable | 14 | 13 |
| no `FROM` parsed | 12 | 11 |

- Non-root (the two non-root rows): 439 of 1884 Dockerfiles (23.3%).
- By repo: every Dockerfile non-root 33, some 86, none 113.
- "No `USER`" includes images whose base image already sets a non-root user. The survey does not read base images.

## Multi-stage, .dockerignore, HEALTHCHECK

- Multi-stage: 723 of 1884 Dockerfiles (38.4%); 175 of 232 repos have at least one.
- `.dockerignore`: 183 of 232 repos have one. 1385 of 1884 Dockerfiles have a `.dockerignore` in their own directory or a parent, or a `<Dockerfile>.dockerignore` beside them.
- `HEALTHCHECK` in the final stage: 108 of 1884 Dockerfiles.
- Compose: 134 repos have a `compose*.yml` or `docker-compose*.yml` file. 13 run `docker compose config` in CI.

## hadolint configs

42 config files in 36 repos. Key use, counted per file:

| Key | Files |
| --- | ---: |
| `ignored` | 35 |
| `failure-threshold` | 10 |
| `trustedRegistries` | 7 |
| `override` | 3 |
| `no-color` | 1 |
| `disable-ignore-pragma` | 0 |
| `strict-labels` / `label-schema` | 0 |

- `failure-threshold` values: warning 6, error 3, none 1.
- `override` appears only in [kairos-io/kairos](https://github.com/kairos-io/kairos/tree/e448fb73c1094d9df727c4e87604920f85683707), in three files. Each moves rules down to `info`: DL3041 (3 files), DL3008 (3 files), DL3006 (3 files), DL3037 (2 files), DL3018 (2 files), DL3003 (2 files), DL3029 (2 files), DL3022 (1 file).
- `trustedRegistries`:
  - [istio/istio](https://github.com/istio/istio/blob/3e161262d2d2b2ed960ebe0cdc6821e8c0b8af15/common/config/.hadolint.yml): `gcr.io`, `docker.io`, `quay.io`, `registry.istio.io`, `*.pkg.dev`, `cgr.dev`
  - [NousResearch/hermes-agent](https://github.com/NousResearch/hermes-agent/blob/cb1298072fc9206c6ee5a2ad66f6d9857b231e93/.hadolint.yaml): `docker.io`, `ghcr.io`
  - [dani-garcia/vaultwarden](https://github.com/dani-garcia/vaultwarden/blob/d181d2a2c5dcf0cb705194266463c32cd6fd56ee/.hadolint.yaml): `docker.io`, `ghcr.io`, `quay.io`
  - [HariSekhon/Dockerfiles](https://github.com/HariSekhon/Dockerfiles/blob/b38ac95de8be22e481385ae220ea2949fe24ba51/.hadolint.yaml): `docker.io`
  - [The-DevOps-Daily/devops-daily](https://github.com/The-DevOps-Daily/devops-daily/blob/ad03bb0a5bd0e7b79c3160e68a5fbbc391c3d0ed/.hadolint.yaml): `docker.io`
  - [edgexfoundry/edgex-go](https://github.com/edgexfoundry/edgex-go/blob/083e25071ea04724a773a76833990efe08cf6e74/.hadolint.yml): `docker.io`, `ghcr.io`
  - [ipfs/kubo](https://github.com/ipfs/kubo/blob/8d5e17c3c12149831a3936ea711a51f54f3afead/.hadolint.yaml): `docker.io`, `gcr.io`
- 8 repos have a config but no hadolint call in the CI files read: apache/airflow, HariSekhon/Dockerfiles, apache/nutch, benbalter/word-to-markdown, imagegenius/docker-immich, ms-jpq/chadtree, qltysh/qlty, retspen/webvirtcloud. A hadolint call from a file outside the CI file list in [Method](#method) is not seen.

### Most-ignored rules

Repos whose config lists the rule under `ignored`. Messages and default severities are from hadolint v2.16.1 source.

| Rule | Repos | Default severity | Message (verbatim) | Repos ignoring it |
| --- | ---: | --- | --- | --- |
| [DL3008](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3008.hs#L19) | 26 | warning | Pin versions in apt get install. Instead of `apt-get install <package>` use `apt-get install <package>=<version>` | NVIDIA/dcgm-exporter, NousResearch/hermes-agent, The-DevOps-Daily/devops-daily, WordPress/openverse, apache/airflow, apache/arrow, appleboy/CodeGPT, autowarefoundation/autoware, dani-garcia/vaultwarden, edgexfoundry/edgex-go, gliderlabs/herokuish, home-assistant/core, homebridge/docker-homebridge, imagegenius/docker-immich, ipfs/kubo, istio/istio, jenkinsci/docker, kairos-io/kairos, maptiler/tileserver-gl, ms-jpq/chadtree, paperless-ngx/paperless-ngx, qltysh/qlty, retspen/webvirtcloud, schemacrawler/SchemaCrawler, serversideup/docker-php, super-linter/super-linter |
| [DL3018](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3018.hs#L18) | 17 | warning | Pin versions in apk add. Instead of `apk add <package>` use `apk add <package>=<version>` | HariSekhon/Dockerfiles, WordPress/openverse, apache/arrow, apache/nutch, appleboy/CodeGPT, bank-vaults/bank-vaults, dani-garcia/vaultwarden, darthnorse/dockmon, edgexfoundry/edgex-go, home-assistant/core, imagegenius/docker-immich, jenkinsci/docker, kairos-io/kairos, oxsecurity/megalinter, schemacrawler/SchemaCrawler, serversideup/docker-php, super-linter/super-linter |
| [DL3013](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3013.hs#L20) | 12 | warning | Pin versions in pip. Instead of `pip install <package>` use `pip install <package>==<version>` or `pip install --requirement <requirements … | WordPress/openverse, apache/airflow, apache/arrow, autowarefoundation/autoware, darthnorse/dockmon, home-assistant/core, imagegenius/docker-immich, paperless-ngx/paperless-ngx, retspen/webvirtcloud, schemacrawler/SchemaCrawler, super-linter/super-linter, vllm-project/production-stack |
| [DL3059](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3059.hs#L23) | 9 | info | Multiple consecutive `RUN` instructions. Consider consolidation. | NVIDIA/dcgm-exporter, NousResearch/hermes-agent, bank-vaults/bank-vaults, darthnorse/dockmon, edgexfoundry/edgex-go, istio/istio, kairos-io/kairos, oxsecurity/megalinter, serversideup/docker-php |
| [DL3003](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3003.hs#L12) | 5 | warning | Use WORKDIR to switch to a directory | NousResearch/hermes-agent, gliderlabs/herokuish, kairos-io/kairos, paperless-ngx/paperless-ngx, super-linter/super-linter |
| [DL3006](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3006.hs#L15) | 5 | warning | Always tag the version of an image explicitly | apache/airflow, edgexfoundry/edgex-go, home-assistant/core, jenkinsci/docker, kairos-io/kairos |
| [DL3041](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3041.hs#L31) | 5 | warning | Specify version with `dnf install -y <package>-<version>`. | NVIDIA/dcgm-exporter, WordPress/openverse, apache/arrow, jenkinsci/docker, kairos-io/kairos |
| [DL3002](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3002.hs#L27) | 4 | warning | Last USER should not be root | NVIDIA/dcgm-exporter, NousResearch/hermes-agent, autowarefoundation/autoware, gliderlabs/herokuish |
| [DL3007](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3007.hs#L11) | 4 | warning | Using latest is prone to errors if the image will ever update. Pin the version explicitly to a release tag | HariSekhon/Dockerfiles, apache/arrow, ms-jpq/chadtree, oxsecurity/megalinter |
| [DL3015](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3015.hs#L18) | 4 | info | Avoid additional packages by specifying `--no-install-recommends` | apache/arrow, autowarefoundation/autoware, maptiler/tileserver-gl, serversideup/docker-php |
| [DL3029](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3029.hs#L12) | 4 | warning | Do not use --platform flag with FROM | NVIDIA/dcgm-exporter, apache/arrow, dani-garcia/vaultwarden, kairos-io/kairos |
| [DL3016](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3016.hs#L28) | 3 | warning | Pin versions in npm. Instead of `npm install <package>` use `npm install <package>@<version>` | WordPress/openverse, oxsecurity/megalinter, schemacrawler/SchemaCrawler |
| [DL3028](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3028.hs#L19) | 3 | warning | Pin versions in gem install. Instead of `gem install <gem>` use `gem install <gem>:<version>` | apache/arrow, oxsecurity/megalinter, schemacrawler/SchemaCrawler |
| [DL3066](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3066.hs#L25) | 3 | info | Non-numeric user-id may not be resolvable by host system | autowarefoundation/autoware, imagegenius/docker-immich, serversideup/docker-php |
| [DL4006](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4006.hs#L25) | 3 | warning | Set the SHELL option -o pipefail before RUN with a pipe in it. If you are using /bin/sh in an alpine image or if your shell is symlinked to … | imagegenius/docker-immich, serversideup/docker-php, super-linter/super-linter |
| [SC1091](https://www.shellcheck.net/wiki/SC1091) | 3 | ShellCheck | — | apache/airflow, dani-garcia/vaultwarden, retspen/webvirtcloud |
| [SC2016](https://www.shellcheck.net/wiki/SC2016) | 3 | ShellCheck | — | The-DevOps-Daily/devops-daily, darthnorse/dockmon, super-linter/super-linter |
| DL3005 | 2 | — | Not a rule in hadolint v2.16.1 | apache/airflow, gliderlabs/herokuish |
| [DL3042](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3042.hs#L37) | 2 | warning | Avoid use of cache directory with pip. Use `pip install --no-cache-dir <package>` | home-assistant/core, retspen/webvirtcloud |
| [DL4001](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4001.hs#L17) | 2 | warning | Either use Wget or Curl but not both | HariSekhon/Dockerfiles, super-linter/super-linter |
| [SC2086](https://www.shellcheck.net/wiki/SC2086) | 2 | ShellCheck | — | NVIDIA/dcgm-exporter, oxsecurity/megalinter |
| [DL3004](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3004.hs#L17) | 1 | error | Do not use sudo as it leads to unpredictable behavior. Use a tool like gosu to enforce root | autowarefoundation/autoware |
| [DL3009](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3009.hs#L29) | 1 | info | Delete the apt lists (/var/lib/apt/lists) after installing something | autowarefoundation/autoware |
| [DL3025](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3025.hs#L11) | 1 | warning | Use arguments JSON notation for CMD and ENTRYPOINT arguments | serversideup/docker-php |
| [DL3033](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3033.hs#L32) | 1 | warning | Specify version with `yum install -y <package>-<version>`. | jenkinsci/docker |
| [DL3037](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3037.hs#L18) | 1 | warning | Specify version with `zypper install -y <package>=<version>`. | kairos-io/kairos |
| [DL3040](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3040.hs#L17) | 1 | warning | `dnf clean all` missing after dnf command. | kairos-io/kairos |
| [DL3044](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3044.hs#L13) | 1 | error | Do not refer to an environment variable within the same `ENV` statement where it is defined. | super-linter/super-linter |
| [DL3048](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3048.hs#L13) | 1 | style | Invalid label key. | gliderlabs/herokuish |
| [DL3064](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3064.hs#L17) | 1 | warning | Potentially sensitive data should not be used in the `ARG` or `ENV` commands | serversideup/docker-php |
| [SC2035](https://www.shellcheck.net/wiki/SC2035) | 1 | ShellCheck | — | gliderlabs/herokuish |
| [SC2039](https://www.shellcheck.net/wiki/SC2039) | 1 | ShellCheck | — | oxsecurity/megalinter |
| [SC3046](https://www.shellcheck.net/wiki/SC3046) | 1 | ShellCheck | — | oxsecurity/megalinter |
| [SC3060](https://www.shellcheck.net/wiki/SC3060) | 1 | ShellCheck | — | imagegenius/docker-immich |

DL3005 has no rule file in hadolint v2.16.1 ([src/Hadolint/Rule/](https://github.com/hadolint/hadolint/tree/v2.16.1/src/Hadolint/Rule)). It is still ignored in two configs and named in five inline pragmas in two repos.

hadolint ignores set on the command line or as action inputs in CI files, counted per repo: DL3008 5, DL3006 1, DL3067 1, DL3015 1, DL3003 1.

### Stated reasons in configs

Every reason found next to an ignored rule. Comment blocks that span several lines are joined with spaces. Links go to the pinned file and lines.

| Repo | Rule | Reason (verbatim) |
| --- | --- | --- |
| NVIDIA/dcgm-exporter | [DL3002](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/.hadolint.yaml#L19) | USER root |
| NousResearch/hermes-agent | [DL3002](https://github.com/NousResearch/hermes-agent/blob/cb1298072fc9206c6ee5a2ad66f6d9857b231e93/.hadolint.yaml#L27-L30) | Last USER should not be root. /init (s6-overlay) runs as root so the stage2 hook can usermod/groupmod and chown the data volume per HERMES_UID at runtime; each supervised service then drops to the hermes user via `s6-setuidgid`. |
| autowarefoundation/autoware | [DL3002](https://github.com/autowarefoundation/autoware/blob/796bc49b886c792d133983d3f75baa8beae86721/.hadolint.yaml#L6) | Last USER should not be root (multi-stage builds need root in intermediate stages) |
| NousResearch/hermes-agent | [DL3003](https://github.com/NousResearch/hermes-agent/blob/cb1298072fc9206c6ee5a2ad66f6d9857b231e93/.hadolint.yaml#L17-L20) | Use WORKDIR to switch to a directory. The image uses `(cd web && …)` / `(cd ../ui-tui && …)` inline subshells for one-off build steps because they don't affect later RUN commands; promoting them to full WORKDIR switches with restores would obscure intent. |
| super-linter/super-linter | [DL3003](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/.github/linters/.hadolint.yaml#L10) | Ignore workdir so we don't add layers |
| autowarefoundation/autoware | [DL3004](https://github.com/autowarefoundation/autoware/blob/796bc49b886c792d133983d3f75baa8beae86721/.hadolint.yaml#L7) | Do not use sudo (our images use passwordless sudo by design) |
| HariSekhon/Dockerfiles | [DL3007](https://github.com/HariSekhon/Dockerfiles/blob/b38ac95de8be22e481385ae220ea2949fe24ba51/.hadolint.yaml#L16) | dev images build on upstream latest tag |
| apache/arrow | [DL3007](https://github.com/apache/arrow/blob/d74964a344af7891ae101f756633555f161d4b42/.hadolint.yaml#L24) | r-sanitizer must use latest |
| NVIDIA/dcgm-exporter | [DL3008](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/.hadolint.yaml#L17) | apt-get version pinning |
| NousResearch/hermes-agent | [DL3008](https://github.com/NousResearch/hermes-agent/blob/cb1298072fc9206c6ee5a2ad66f6d9857b231e93/.hadolint.yaml#L11-L15) | We intentionally don't pin common tools (curl, git, openssh-client, etc.) — security updates flow in via the periodic base-image rebuild, and pinning would lock us to superseded patch releases. |
| dani-garcia/vaultwarden | [DL3008](https://github.com/dani-garcia/vaultwarden/blob/d181d2a2c5dcf0cb705194266463c32cd6fd56ee/.hadolint.yaml#L4) | disable explicit version for apt install |
| homebridge/docker-homebridge | [DL3008](https://github.com/homebridge/docker-homebridge/blob/145a4db728c72ce25c0fc44eec4e4989c7749d02/.hadolint.yaml#L3-L6) | DL3008 asks for a fixed version of every apt package. The packages come from the Ubuntu release of the base image, and the build runs "apt-get upgrade" on purpose to pick up security updates. Fixed versions would stop those updates and break the build each time Ubuntu replaces one. |
| ipfs/kubo | [DL3008](https://github.com/ipfs/kubo/blob/8d5e17c3c12149831a3936ea711a51f54f3afead/.hadolint.yaml#L6-L7) | DL3008: Pin versions in apt-get install We use stable base images and prefer smaller layers over version pinning |
| ms-jpq/chadtree | [DL3008](https://github.com/ms-jpq/chadtree/blob/0a2e1a21c95cd4512190a2cb7d692749e8e115a8/.hadolint.yaml#L5) | Allow Unpinned Apt Packages |
| serversideup/docker-php | [DL3008](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L4) | apt packages are intentionally unpinned: weekly rebuilds pick up security updates |
| darthnorse/dockmon | [DL3013](https://github.com/darthnorse/dockmon/blob/cc6cc13dfe8d1bba18c94927f2aa8f0321b8126a/.hadolint.yaml#L4) | pip install --upgrade pip doesn't need pinning (we want latest) |
| super-linter/super-linter | [DL3013](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/.github/linters/.hadolint.yaml#L9) | We do pin version in pipfile.lock |
| serversideup/docker-php | [DL3015](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L6) | --no-install-recommends is handled inside docker-php-serversideup-dep-install-debian |
| HariSekhon/Dockerfiles | [DL3018](https://github.com/HariSekhon/Dockerfiles/blob/b38ac95de8be22e481385ae220ea2949fe24ba51/.hadolint.yaml#L18) | apk add versions need not be pinned |
| darthnorse/dockmon | [DL3018](https://github.com/darthnorse/dockmon/blob/cc6cc13dfe8d1bba18c94927f2aa8f0321b8126a/.hadolint.yaml#L2) | Alpine removes old package versions quickly, pinning breaks builds |
| serversideup/docker-php | [DL3018](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L5) | apk packages are intentionally unpinned for the same reason |
| super-linter/super-linter | [DL3018](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/.github/linters/.hadolint.yaml#L8) | We do pin version in pipfile.lock |
| serversideup/docker-php | [DL3025](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L11) | shell-form CMD is intentional so the entrypoint can expand environment variables |
| dani-garcia/vaultwarden | [DL3029](https://github.com/dani-garcia/vaultwarden/blob/d181d2a2c5dcf0cb705194266463c32cd6fd56ee/.hadolint.yaml#L2) | To prevent issues and make clear some images only work on linux/amd64, we ignore this |
| NVIDIA/dcgm-exporter | [DL3041](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/.hadolint.yaml#L20) | dnf version pinning (same reasoning as DL3008) |
| super-linter/super-linter | [DL3044](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/.github/linters/.hadolint.yaml#L12) | Ignore using env in env |
| NVIDIA/dcgm-exporter | [DL3059](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/.hadolint.yaml#L21) | Multiple consecutive RUN (acceptable for clarity) |
| NousResearch/hermes-agent | [DL3059](https://github.com/NousResearch/hermes-agent/blob/cb1298072fc9206c6ee5a2ad66f6d9857b231e93/.hadolint.yaml#L22-L25) | Multiple consecutive RUN instructions. The `touch README.md` + `uv sync` split is intentional — `touch` is cheap, `uv sync` is the expensive layer-cached step we want isolated, and merging them would invalidate the cache for trivial changes. |
| darthnorse/dockmon | [DL3059](https://github.com/darthnorse/dockmon/blob/cc6cc13dfe8d1bba18c94927f2aa8f0321b8126a/.hadolint.yaml#L6) | Consecutive RUN instructions in build stages are acceptable for readability |
| serversideup/docker-php | [DL3059](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L10) | consecutive RUN steps are kept separate on purpose for cache granularity |
| serversideup/docker-php | [DL3064](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L8) | false positive: build args named *_KEY_* hold public signing key URLs and fingerprints |
| autowarefoundation/autoware | [DL3066](https://github.com/autowarefoundation/autoware/blob/796bc49b886c792d133983d3f75baa8beae86721/.hadolint.yaml#L8) | Non-numeric user-id (the entrypoint sets the UID/GID of the named user at runtime) |
| serversideup/docker-php | [DL3066](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L9) | USER www-data by name is intentional; the entrypoint remaps the UID at runtime |
| HariSekhon/Dockerfiles | [DL4001](https://github.com/HariSekhon/Dockerfiles/blob/b38ac95de8be22e481385ae220ea2949fe24ba51/.hadolint.yaml#L20) | fine to use curl and wget, many images have both packages due to being dev builds |
| serversideup/docker-php | [DL4006](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml#L7) | pipefail is unavailable in the Alpine /bin/sh these RUN steps must also support |
| super-linter/super-linter | [DL4006](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/.github/linters/.hadolint.yaml#L7) | ignore pipefail as we don't want to add layers |
| darthnorse/dockmon | [SC2016](https://github.com/darthnorse/dockmon/blob/cc6cc13dfe8d1bba18c94927f2aa8f0321b8126a/.hadolint.yaml#L8) | Single quotes are intentional in entrypoint scripts (no variable expansion wanted) |

The NousResearch/hermes-agent DL3008 quote leaves out its first sentence (the rule message) and its last sentence.

## Inline pragmas

323 `# hadolint ignore=` pragmas in 30 repos: line 320, global 3, stage 0.
No pragma carries a trailing `# reason`. 165 of 323 have a comment line directly above them; some of those comments are unrelated to the pragma.

| Rule | Pragmas | Repos |
| --- | ---: | ---: |
| DL3008 | 70 | 10 |
| DL3044 | 59 | 1 |
| DL3006 | 47 | 9 |
| DL3015 | 30 | 2 |
| DL3033 | 28 | 3 |
| DL3009 | 15 | 3 |
| DL3003 | 11 | 5 |
| DL3007 | 10 | 4 |
| DL3059 | 10 | 4 |
| DL3013 | 9 | 5 |
| DL3029 | 9 | 1 |
| DL3018 | 8 | 4 |
| DL3041 | 8 | 3 |
| DL3064 | 7 | 4 |
| DL3032 | 6 | 1 |

Selected comments directly above a pragma, verbatim:

| Repo | Rule | Comment (verbatim) |
| --- | --- | --- |
| NVIDIA/dcgm-exporter | [DL3006](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/docker/package-validation.Dockerfile#L12-L13) | Hadolint cannot resolve the digest-pinned image supplied through this ARG. |
| apache/arrow | [DL3006](https://github.com/apache/arrow/blob/d74964a344af7891ae101f756633555f161d4b42/ci/docker/python-wheel-windows-test-vs2022.dockerfile#L23-L24) | (Hadolint does not expand variables and thinks '${base}' is an untagged image) |
| kata-containers/kata-containers | [DL3006](https://github.com/kata-containers/kata-containers/blob/371c078706be4adfcc90ba4269bd99019e7b1f3c/tools/osbuilder/dracut/Dockerfile.in#L6-L7) | openSUSE Tumbleweed image has only 'latest' tag so ignore DL3006 rule. |
| kata-containers/kata-containers | [DL3007](https://github.com/kata-containers/kata-containers/blob/371c078706be4adfcc90ba4269bd99019e7b1f3c/tests/integration/kubernetes/runtimeclass_workloads/stress/Dockerfile#L6-L7) | The image has only the 'latest' tag so it needs to ignore DL3007 |
| dani-garcia/vaultwarden | [DL3065](https://github.com/dani-garcia/vaultwarden/blob/d181d2a2c5dcf0cb705194266463c32cd6fd56ee/docker/Dockerfile.debian#L168-L169) | We need to add `--platform` here, because of a podman bug: https://github.com/containers/buildah/issues/4742 |
| secretlint/secretlint | [DL3064](https://github.com/secretlint/secretlint/blob/1ef7689b9fbe1c2e4a13081ef7345332b9eae21a/publish/docker/Dockerfile#L8-L9) | DL3064 flags names containing "SECRET"; these are a version and a config path, not secrets. |
| NVIDIA/dcgm-exporter | [DL3064](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/.devcontainer/Dockerfile#L3-L4) | This is the local development account name, not a credential. |
| bank-vaults/bank-vaults | [DL3067](https://github.com/bank-vaults/bank-vaults/blob/1f70cabc75b66844c2b59eb33e7dc60bb44e8806/Dockerfile#L5-L6) | xx ships its cross-compilation helpers across the whole filesystem |
| serversideup/docker-php | [DL3002, DL3067 (global)](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.oss-scanner/Dockerfile#L6-L7) | The intermediate stages are copied as whole filesystems and never run, so they stay root. |
| istio/istio | [DL3002](https://github.com/istio/istio/blob/3e161262d2d2b2ed960ebe0cdc6821e8c0b8af15/samples/bookinfo/src/reviews/Dockerfile#L17-L18) | Not sure why but we need root to build. Ignore lint error, this is for a multistage builder so it doesn't matter. |
| super-linter/super-linter | [DL3059](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/dev-dependencies/Dockerfile#L21-L22) | Split this from the previous RUN instruction so we can cache the costly installation step |
| fluent/fluent-bit | [DL3025](https://github.com/fluent/fluent-bit/blob/11b1abf9ce8eb925d648fd9f78ab688f18750592/dockerfiles/Dockerfile.windows#L257-L258) | Hadolint gets confused by Windows it seems |

## Per-repo table

Sorted by stars. Columns:

- Group: `cncf` (CNCF graduated), `top` (Top 100), `search` (Code search).
- Dockerfiles: read, and found when more than 60 were found.
- Tools: tools matched in CI files. trivy modes in brackets.
- hadolint config: up to two config files with up to eight ignored rules each.
- Digest: external `FROM` lines pinned by digest / all external `FROM` lines.
- Non-root: Dockerfiles whose final stage is non-root / Dockerfiles read.
- Multi-stage: multi-stage Dockerfiles / Dockerfiles read.
- SBOM: syft or a BuildKit SBOM flag in CI. Signing: cosign sign, attest or verify in CI. Provenance: as in [Method](#method).

| Repo (pinned commit) | Group | Stars | Dockerfiles | Tools in CI | hadolint config | Digest | Non-root | Multi-stage | .dockerignore | SBOM | Signing | Provenance |
| --- | --- | ---: | ---: | --- | --- | ---: | ---: | ---: | --- | --- | --- | --- |
| [openclaw/openclaw](https://github.com/openclaw/openclaw/tree/4e7a51d64243e659c7c718e467cd590cebdf258e) | top | 396114 | 15 | — | — | 20/21 | 8/15 | 3/15 | yes | yes | — | yes |
| [NousResearch/hermes-agent](https://github.com/NousResearch/hermes-agent/tree/cb1298072fc9206c6ee5a2ad66f6d9857b231e93) | top | 271603 | 4 | hadolint | [.hadolint.yaml](https://github.com/NousResearch/hermes-agent/blob/cb1298072fc9206c6ee5a2ad66f6d9857b231e93/.hadolint.yaml): DL3008 DL3003 DL3059 DL3002 | 2/6 | 1/4 | 2/4 | yes | — | — | — |
| [n8n-io/n8n](https://github.com/n8n-io/n8n/tree/cdce6304b4de6474d70f0e5e7e6b081c219a33ca) | search | 214048 | 18 | trivy (image), compose config | — | 3/35 | 12/18 | 11/18 | yes | yes | cosign | yes |
| [microsoft/markitdown](https://github.com/microsoft/markitdown/tree/06dd724d5ea980f03a25de87a02f5d25c68addd3) | top | 201488 | 2 | — | — | 0/2 | 2/2 | 0/2 | yes | — | — | — |
| [ultraworkers/claw-code](https://github.com/ultraworkers/claw-code/tree/00483de424af3a8d47ca2088fec22fdea1795ea2) | top | 194538 | 2 | — | — | 0/3 | 0/2 | 1/2 | yes | — | — | — |
| [ollama/ollama](https://github.com/ollama/ollama/tree/6c4c2f5299689ae20fda5a140368c459159185e8) | top | 190109 | 1 | — | — | 0/7 | 0/1 | 1/1 | yes | — | — | — |
| [open-webui/open-webui](https://github.com/open-webui/open-webui/tree/f8e9e6cef585b4bb83029d717ac4bef47ddb2a28) | top | 160978 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | yes | — | — |
| [Graphify-Labs/graphify](https://github.com/Graphify-Labs/graphify/tree/464e551a0dea57f821965c5b2085ab0aa99dfc53) | top | 160574 | 1 | — | — | 0/1 | 1/1 | 0/1 | yes | — | — | — |
| [harry0703/MoneyPrinterTurbo](https://github.com/harry0703/MoneyPrinterTurbo/tree/0e8c80f92707f8ec421909db6c77ec52fd293006) | top | 149046 | 3 | trivy (image) | — | 0/3 | 0/3 | 0/3 | yes | yes | — | yes |
| [excalidraw/excalidraw](https://github.com/excalidraw/excalidraw/tree/3eeb6026bc7f25884491fbadc1941aaffe0ed104) | top | 137365 | 3 | — | — | 2/4 | 0/3 | 1/3 | yes | — | — | — |
| [rustdesk/rustdesk](https://github.com/rustdesk/rustdesk/tree/db75331268219adedc271704aab150f109ed751c) | top | 135140 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | yes | — | — |
| [kubernetes/kubernetes](https://github.com/kubernetes/kubernetes/tree/b63bb470f728d1215ebf2aa9c11c91ca3cdcd210) | cncf | 128895 | 40 | — | — | 0/47 | 3/40 | 8/40 | — | — | — | — |
| [JuliusBrussee/caveman](https://github.com/JuliusBrussee/caveman/tree/c5fea1e0b4f1a619f1c92f0ca5faa78d746bff97) | top | 126564 | 1 | — | — | 2/2 | 1/1 | 1/1 | yes | yes | — | yes |
| [browser-use/browser-use](https://github.com/browser-use/browser-use/tree/b9e14693e63f32154d30ba1959d7f83ac35800ab) | top | 123382 | 1 | — | — | 1/1 | 1/1 | 0/1 | yes | — | — | — |
| [sherlock-project/sherlock](https://github.com/sherlock-project/sherlock/tree/8d04b636979db6f0895c16e2526e7e21f0184526) | top | 122752 | 2 | — | — | 0/3 | 0/2 | 1/2 | yes | — | — | — |
| [paperclipai/paperclip](https://github.com/paperclipai/paperclip/tree/1d83638776f61f9623101764fe0016aba4823567) | top | 121558 | 17 | — | — | 11/25 | 12/17 | 4/17 | yes | — | cosign | yes |
| [jaywcjlove/awesome-mac](https://github.com/jaywcjlove/awesome-mac/tree/922bb6c267e98c6a9b32916d0fbf6930d83e3701) | top | 120899 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [google-gemini/gemini-cli](https://github.com/google-gemini/gemini-cli/tree/1ae374fd57f77d95d0860c506b7e0c235cc0e085) | top | 109945 | 8 | — | — | 0/10 | 3/8 | 2/8 | yes | — | — | — |
| [D4Vinci/Scrapling](https://github.com/D4Vinci/Scrapling/tree/47eb841fe5c8873d629f9dc5b5a09dddedc0f259) | top | 109302 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [pytorch/pytorch](https://github.com/pytorch/pytorch/tree/8f7b4eabdf8df8d8f5751646ac91b595bda3e669) | top | 105968 | 10 | — | — | 0/13 | 7/10 | 5/10 | yes | — | — | — |
| [Stirling-Tools/Stirling-PDF](https://github.com/Stirling-Tools/Stirling-PDF/tree/be83ff25cf37f9a72ef81f544f411e5c4769ff3a) | search | 98766 | 8 | — | — | 21/21 | 1/8 | 7/8 | yes | yes | cosign | yes |
| [odysseus-dev/odysseus](https://github.com/odysseus-dev/odysseus/tree/57c3bcea9fab5a45b3b5a3f6b122cc7fa8471f16) | top | 96411 | 2 | hadolint, trivy (image), compose config | — | 0/2 | 1/2 | 2/2 | yes | — | — | — |
| [nvm-sh/nvm](https://github.com/nvm-sh/nvm/tree/2c3c81460220c3164d991cfcd68f130dc85e25e2) | top | 96324 | 1 | — | — | 0/1 | 1/1 | 0/1 | yes | — | — | — |
| [infiniflow/ragflow](https://github.com/infiniflow/ragflow/tree/2602ade900fc866f54327c0d8ecc377a8de4d557) | top | 95499 | 2 | — | — | 0/5 | 0/2 | 1/2 | yes | — | — | — |
| [koala73/worldmonitor](https://github.com/koala73/worldmonitor/tree/553dcd0051f63dba9ce1594ba661bb6fc2b1e9e2) | top | 94087 | 14 | — | — | 22/22 | 10/14 | 5/14 | yes | yes | — | yes |
| [cheaper-inference/OmniRoute](https://github.com/cheaper-inference/OmniRoute/tree/9a00b7035317afc51eea6d4d127b18cb1256b639) | top | 93906 | 5 | hadolint, trivy (image) | — | 4/8 | 4/5 | 2/5 | yes | yes | — | yes |
| [astral-sh/uv](https://github.com/astral-sh/uv/tree/ef6938584465a296df0ea5bd901147747e274411) | top | 93271 | 3 | — | — | 2/3 | 0/3 | 2/3 | — | yes | — | yes |
| [home-assistant/core](https://github.com/home-assistant/core/tree/c136f8685063d2d55f4e40191b400f1e431e5ed4) | top,search | 92845 | 3 | hadolint | [.hadolint.yaml](https://github.com/home-assistant/core/blob/c136f8685063d2d55f4e40191b400f1e431e5ed4/.hadolint.yaml): DL3006 DL3008 DL3013 DL3018 DL3042 | 0/3 | 1/3 | 0/3 | yes | — | cosign | yes |
| [syncthing/syncthing](https://github.com/syncthing/syncthing/tree/933423ea4394036d7011ece57955bd7a24c2b830) | top | 91673 | 8 | — | — | 0/11 | 0/8 | 3/8 | — | — | cosign | — |
| [gohugoio/hugo](https://github.com/gohugoio/hugo/tree/f236948f925152e947bc4c64d1a8b92ab140da11) | top | 90712 | 1 | — | — | 0/4 | 1/1 | 1/1 | yes | yes | — | yes |
| [ChatGPTNextWeb/NextChat](https://github.com/ChatGPTNextWeb/NextChat/tree/1d3dc331512929a4b1d3e82354e72acce33b5c7a) | top | 88975 | 1 | — | — | 0/1 | 0/1 | 1/1 | yes | — | — | — |
| [unclecode/crawl4ai](https://github.com/unclecode/crawl4ai/tree/4e4bab5d44a7557eb403f137ec589833368a3e38) | top | 88945 | 1 | — | — | 0/1 | 1/1 | 0/1 | yes | yes | — | — |
| [career-ops-hq/career-ops](https://github.com/career-ops-hq/career-ops/tree/c668ece43e22f992a4c4f4a7e27c6a18d66ee588) | top | 88272 | 2 | — | — | 1/2 | 0/2 | 0/2 | yes | yes | — | — |
| [666ghj/MiroFish](https://github.com/666ghj/MiroFish/tree/7657031ac01184afe2cb220f5ee3545573b5e843) | top | 88175 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [lobehub/lobehub](https://github.com/lobehub/lobehub/tree/3500fde5e3629d6852f5593699237992e88127c1) | top | 86647 | 3 | — | — | 1/5 | 1/3 | 1/3 | yes | — | — | — |
| [junegunn/fzf](https://github.com/junegunn/fzf/tree/9fe00e0d787d792deabfc246bb9b8a6aa94f8c04) | top | 84961 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [jesseduffield/lazygit](https://github.com/jesseduffield/lazygit/tree/1b9b9c4289f1dc62db863c7ebb3914a5e5cc4bc6) | top | 84484 | 2 | — | — | 0/3 | 0/2 | 1/2 | — | — | — | — |
| [storytold/photocraft](https://github.com/storytold/photocraft/tree/3436fbb94916f703f3595b483ed4da4505b8ea54) | top | 84382 | 1 | — | — | 0/2 | 1/1 | 1/1 | yes | — | — | — |
| [Z4nzu/hackingtool](https://github.com/Z4nzu/hackingtool/tree/0bd4a71553e6c8db5a33fe3dc52f30b2b732a4ce) | top | 82661 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [tonsky/FiraCode](https://github.com/tonsky/FiraCode/tree/5374c782344b36eaf1dda39247f9140bc653aa98) | top | 82239 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [headroomlabs-ai/headroom](https://github.com/headroomlabs-ai/headroom/tree/5bb695a68a4775f595914b26ad1a0971eb2939d6) | top | 82030 | 6 | compose config | — | 1/14 | 1/6 | 4/6 | yes | — | cosign | — |
| [netdata/netdata](https://github.com/netdata/netdata/tree/6d65b892e025be7f810da5bdcbc8cf8e1bcbab7a) | top | 81893 | 5 | hadolint | — | 1/5 | 0/5 | 1/5 | yes | — | — | — |
| [ventoy/Ventoy](https://github.com/ventoy/Ventoy/tree/a54d7d296a4045dc019fee477dcf33eaa97ac7ef) | top | 81867 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [grafana/grafana](https://github.com/grafana/grafana/tree/bf03b55810bff19ddecbf38e6c0d7f663395cc60) | top | 78528 | 34 | — | — | 1/38 | 5/34 | 6/34 | yes | — | — | — |
| [apache/superset](https://github.com/apache/superset/tree/bb00c0fd504434238c5b3f78bfb6fe6615bb505e) | top,search | 75911 | 8 | grype | — | 5/13 | 3/8 | 2/8 | yes | — | — | — |
| [dani-garcia/vaultwarden](https://github.com/dani-garcia/vaultwarden/tree/d181d2a2c5dcf0cb705194266463c32cd6fd56ee) | top,search | 72540 | 7 | hadolint, build --check, trivy (fs) | [.hadolint.yaml](https://github.com/dani-garcia/vaultwarden/blob/d181d2a2c5dcf0cb705194266463c32cd6fd56ee/.hadolint.yaml): DL3029 DL3008 DL3018 SC1091 | 3/21 | 0/7 | 4/7 | yes | — | — | yes |
| [moby/moby](https://github.com/moby/moby/tree/b006e92f1dfd32a3e61dd444c71d451a7ae67d33) | top | 72378 | 15 | — | — | 0/30 | 0/15 | 5/15 | yes | — | — | — |
| [docling-project/docling](https://github.com/docling-project/docling/tree/8020a63ab69d73335a8f2d50ff5a58f24eca3fb4) | top | 71925 | 2 | — | — | 0/3 | 1/2 | 1/2 | yes | — | — | — |
| [bilawalsidhu/gods-eye-view](https://github.com/bilawalsidhu/gods-eye-view/tree/f7b50a93991cc42da8712143a349d99b03cb254d) | top | 69236 | 1 | — | — | 1/1 | 1/1 | 0/1 | yes | — | — | — |
| [prometheus/prometheus](https://github.com/prometheus/prometheus/tree/d1b193ef81573662daefb7d03f52f08eb9f25d11) | cncf,top | 68432 | 2 | — | — | 0/2 | 2/2 | 0/2 | yes | — | — | — |
| [HKUDS/DeepTutor](https://github.com/HKUDS/DeepTutor/tree/1961fbe95a16f03c9e0b79834c4b9344454e42a0) | top | 67228 | 2 | — | — | 0/9 | 1/2 | 1/2 | yes | yes | — | yes |
| [traefik/traefik](https://github.com/traefik/traefik/tree/6b49c6ccf77487cdbf05b3ff225d0b0721797d50) | top | 66040 | 4 | — | — | 0/4 | 0/4 | 0/4 | yes | — | — | — |
| [ryanoasis/nerd-fonts](https://github.com/ryanoasis/nerd-fonts/tree/adbd16ab7ca911eaca7ce3b0f2b7994207c7ecae) | top | 65468 | 2 | — | — | 0/2 | 0/2 | 0/2 | yes | — | — | — |
| [tashfeenahmed/freellmapi](https://github.com/tashfeenahmed/freellmapi/tree/dc8228cd45f498ffe37f20920af480207cc3745e) | top | 65249 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | — | — | — |
| [bilibili/GPT-SoVITS](https://github.com/bilibili/GPT-SoVITS/tree/6d51ffceafbf240145619af4c92408a6e54b7924) | top | 64586 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [tw93/Pake](https://github.com/tw93/Pake/tree/c71382688cb2559e5ba66ac6bf8c5e27da3ca6f2) | top | 64428 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | yes | — | — |
| [jamiepine/voicebox](https://github.com/jamiepine/voicebox/tree/1b81777c8567b6dea519defa256d5073b201079d) | top | 62764 | 1 | — | — | 0/3 | 0/1 | 1/1 | yes | — | — | — |
| [rclone/rclone](https://github.com/rclone/rclone/tree/ef60470c51e7256375de14f0cf7276f2b32e230a) | top | 61743 | 4 | — | — | 0/6 | 0/4 | 2/4 | — | — | — | — |
| [bojieli/ai-agent-book](https://github.com/bojieli/ai-agent-book/tree/2531d2b58129fb6d625ddcb6f924e068b8fcd076) | search | 61451 | 9 | — | — | 1/9 | 6/9 | 0/9 | yes | — | — | — |
| [MemPalace/mempalace](https://github.com/MemPalace/mempalace/tree/41f7f068b83d2c922f55d7a36b4c5e44ebeb04c4) | top | 60930 | 2 | compose config | — | 0/4 | 2/2 | 2/2 | yes | yes | — | yes |
| [router-for-me/CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI/tree/4481f79016da72643d06e06989b570cef92de95e) | top | 60601 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | — | — | — |
| [multica-ai/multica](https://github.com/multica-ai/multica/tree/99481315bdb3e0dc54ae9d44bf88d8d776257000) | top | 60304 | 3 | compose config | — | 0/7 | 2/3 | 3/3 | yes | — | — | — |
| [meilisearch/meilisearch](https://github.com/meilisearch/meilisearch/tree/0f6d9a31754406c36b9414e56edaa3fb189d0d0c) | top | 60208 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | — | cosign | — |
| [go-gitea/gitea](https://github.com/go-gitea/gitea/tree/dd4b163422088fbb11f1c810889347f0194e67be) | top | 59613 | 2 | — | — | 0/6 | 1/2 | 2/2 | yes | yes | — | — |
| [agalwood/Motrix](https://github.com/agalwood/Motrix/tree/75b86a70dd6faa1dcd97510068b7f4d31dfc455f) | top | 59602 | 3 | — | — | 5/7 | 1/3 | 1/3 | yes | yes | cosign | yes |
| [FoundationAgents/OpenManus](https://github.com/FoundationAgents/OpenManus/tree/3309bf4e416fb1c74b008f3e86494439a31bad53) | top | 59102 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [appwrite/appwrite](https://github.com/appwrite/appwrite/tree/65f90f60ce82a04e67f6a3592dc34d1fb5f0d45a) | top | 58891 | 14 | trivy (image/fs), compose config | — | 5/27 | 7/14 | 10/14 | yes | — | — | — |
| [typst/typst](https://github.com/typst/typst/tree/1af45c6794f447ea298468aaf4fe651997987d3d) | top | 57911 | 1 | — | — | 0/3 | 0/1 | 1/1 | — | — | — | — |
| [freqtrade/freqtrade](https://github.com/freqtrade/freqtrade/tree/d1371556002beecd1dafb9aac22c9d49859d816e) | top | 57911 | 7 | — | — | 0/7 | 2/7 | 1/7 | yes | — | — | — |
| [zylon-ai/private-gpt](https://github.com/zylon-ai/private-gpt/tree/80be96c32428589979426c3fc9322275777f7c03) | top | 57682 | 1 | — | — | 2/2 | 0/1 | 1/1 | yes | yes | — | yes |
| [aaif-goose/goose](https://github.com/aaif-goose/goose/tree/b87aff279222ebf269f228651120043023c749bf) | top | 57610 | 4 | — | — | 1/6 | 1/4 | 3/4 | yes | — | — | yes |
| [wagoodman/dive](https://github.com/wagoodman/dive/tree/a998451ea66676a37ec7fe690e0256db0f839004) | top | 54809 | 4 | — | — | 0/3 | 0/4 | 0/4 | yes | — | — | — |
| [dockur/windows](https://github.com/dockur/windows/tree/013ea27498e0e820a46b3861a0fa047d5b19d846) | top | 54555 | 1 | hadolint | — | 0/2 | 0/1 | 1/1 | yes | — | — | — |
| [jesseduffield/lazydocker](https://github.com/jesseduffield/lazydocker/tree/596fd59df6b088bb1e38c5bb08cd4fbf28b3ebfb) | top | 53637 | 3 | — | — | 0/4 | 0/3 | 1/3 | yes | — | — | — |
| [QuantumNous/new-api](https://github.com/QuantumNous/new-api/tree/75bc8dcf80e506f6b10667a4729bac5037f32a70) | top | 53434 | 2 | — | — | 3/5 | 0/2 | 2/2 | yes | yes | cosign | yes |
| [KeygraphHQ/shannon](https://github.com/KeygraphHQ/shannon/tree/ccd96a286f635c6d1d7ccab1e353f7146ed81fc0) | top | 53332 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | yes | cosign | yes |
| [etcd-io/etcd](https://github.com/etcd-io/etcd/tree/f889d44fa78234bce067f6df2521b84718bd373a) | cncf,top | 52718 | 5 | — | — | 2/7 | 0/5 | 3/5 | — | — | — | — |
| [astral-sh/ruff](https://github.com/astral-sh/ruff/tree/91fe6ce3f2c4b0e3a819c0831651e5b279ce93a9) | top | 51949 | 1 | — | — | 0/1 | 0/1 | 1/1 | — | — | — | yes |
| [MHSanaei/3x-ui](https://github.com/MHSanaei/3x-ui/tree/4359c15f827659a24d583c487808408996cf0d3f) | top | 51617 | 2 | — | — | 0/5 | 0/2 | 2/2 | yes | yes | — | yes |
| [ethereum/go-ethereum](https://github.com/ethereum/go-ethereum/tree/64a186f61afc25f99232189835c56b2f41bf91f5) | top | 51505 | 3 | — | — | 0/5 | 0/3 | 2/3 | yes | — | — | — |
| [microsoft/qlib](https://github.com/microsoft/qlib/tree/8a165037314818e6d6b93dc165841e5582063a74) | top | 51051 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [metabase/metabase](https://github.com/metabase/metabase/tree/fff87583179f0c628ad317a611a0012c72f5b6b2) | top | 50923 | 5 | trivy (image) | — | 0/6 | 1/5 | 1/5 | yes | — | — | — |
| [mudler/LocalAI](https://github.com/mudler/LocalAI/tree/077f2948f49dbb8d9f506fdbba3e684d7332f082) | top | 50857 | 19 | compose config | — | 5/35 | 2/19 | 15/19 | yes | — | cosign | — |
| [calcom/cal.diy](https://github.com/calcom/cal.diy/tree/ae027bb70e694e2d2c44569f398d6cbcee0389b1) | top | 50801 | 2 | — | — | 0/4 | 0/2 | 1/2 | yes | — | — | — |
| [HKUDS/nanobot](https://github.com/HKUDS/nanobot/tree/1421c2f26b26b000705af75f0fb4f177d40ef21c) | top | 50738 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | — | — | — |
| [mastodon/mastodon](https://github.com/mastodon/mastodon/tree/a86e3ea2f8f4cdaf5c6bb648703fb8b4c7fc8c9d) | top | 50658 | 3 | — | — | 0/5 | 2/3 | 1/3 | yes | — | — | — |
| [Homebrew/brew](https://github.com/Homebrew/brew/tree/386b59f4a673057c7c34b4b6fa139b48d4720ef0) | top | 50571 | 3 | — | — | 0/4 | 2/3 | 1/3 | yes | — | — | — |
| [AlistGo/alist](https://github.com/AlistGo/alist/tree/1411c096d88c6027245ec87bdd83bf57b5cb02e7) | top | 50538 | 3 | — | — | 0/5 | 0/3 | 2/3 | — | — | — | — |
| [hashicorp/terraform](https://github.com/hashicorp/terraform/tree/ff79b3b490ca06ec4acc0003212f46a0e89c9008) | top | 50483 | 2 | — | — | 0/2 | 0/2 | 0/2 | — | — | — | — |
| [paperless-ngx/paperless-ngx](https://github.com/paperless-ngx/paperless-ngx/tree/8afd3d5a56d6e254d46444c28c9fb8ed3e0def40) | top | 49266 | 2 | hadolint | [.hadolint.yml](https://github.com/paperless-ngx/paperless-ngx/blob/8afd3d5a56d6e254d46444c28c9fb8ed3e0def40/.hadolint.yml): DL3008 DL3013 DL3003 | 1/3 | 0/2 | 1/2 | yes | — | — | — |
| [yetone/magpie](https://github.com/yetone/magpie/tree/f67ea7cb4f175e5976f49cbcf0b52d6c784c5dc9) | top | 48393 | 1 | — | — | 0/4 | 1/1 | 1/1 | yes | — | — | yes |
| [AstrBotDevs/AstrBot](https://github.com/AstrBotDevs/AstrBot/tree/2c317f6f0257dbdfe6b85c78d6080f9a3ca36127) | top | 48370 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [zhayujie/CowAgent](https://github.com/zhayujie/CowAgent/tree/7cae4ca009429b42ceb78ceb5c17887ba54b8129) | top | 48331 | 2 | — | — | 0/2 | 0/2 | 0/2 | yes | — | — | — |
| [LibreChat-AI/LibreChat](https://github.com/LibreChat-AI/LibreChat/tree/bb784041205eae78eeb96060e8bd9ef45b3cb63a) | top | 48171 | 6 | — | — | 1/8 | 3/6 | 3/6 | yes | — | — | — |
| [gogs/gogs](https://github.com/gogs/gogs/tree/43bf2190ee540967c0564fddfd9ae8168a37d0c1) | top | 48049 | 2 | trivy (image) | — | 6/6 | 1/2 | 2/2 | yes | — | — | — |
| [acmesh-official/acme.sh](https://github.com/acmesh-official/acme.sh/tree/b7fc1d710c5706e6c9224494da24d807752fb7df) | top | 48045 | 1 | — | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [apache/airflow](https://github.com/apache/airflow/tree/b94e1109e9d0e0e6ded2b90063bdf68cef3718d2) | top | 47917 | 31 | — | [.hadolint.yaml](https://github.com/apache/airflow/blob/b94e1109e9d0e0e6ded2b90063bdf68cef3718d2/.hadolint.yaml): DL3006 DL3008 DL3005 DL3013 SC1091 | 5/48 | 9/31 | 5/31 | yes | — | — | yes |
| [siyuan-note/siyuan](https://github.com/siyuan-note/siyuan/tree/b490d02338e40b2e3b48f92120b0db8f63d99c82) | top | 47681 | 1 | — | — | 7/8 | 0/1 | 1/1 | yes | — | — | yes |
| [DIYgod/RSSHub](https://github.com/DIYgod/RSSHub/tree/86e92edcb5bb278e67170d4914a809eb188a0be8) | top | 47670 | 1 | — | — | 0/5 | 0/1 | 1/1 | yes | — | — | — |
| [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api/tree/b0d97176144fddc6e860a011bb43e10397650165) | top | 47371 | 4 | — | — | 0/10 | 0/4 | 3/4 | yes | — | — | — |
| [THU-MAIC/OpenMAIC](https://github.com/THU-MAIC/OpenMAIC/tree/7bb9782af9cfac8481d967d2140d5b81f53b9cbf) | top | 47149 | 2 | — | — | 1/3 | 1/2 | 2/2 | yes | — | — | — |
| [v2ray/v2ray-core](https://github.com/v2ray/v2ray-core/tree/d80440f3d57b45c829dbf513306f7adf9a0f3f76) | top | 46901 | 1 | — | — | 0/2 | 0/1 | 1/1 | — | — | — | — |
| [juspay/hyperswitch](https://github.com/juspay/hyperswitch/tree/afdf00ca9774270971e1401b255ae7de0de5a16a) | top | 46805 | 10 | — | — | 0/15 | 6/10 | 6/10 | yes | — | — | — |
| [reactive-resume/reactive-resume](https://github.com/reactive-resume/reactive-resume/tree/649d04bc5e832822f12f6603e1c0ca8187254ea3) | top | 46590 | 1 | — | — | 0/2 | 0/1 | 1/1 | yes | yes | cosign | yes |
| [istio/istio](https://github.com/istio/istio/tree/3e161262d2d2b2ed960ebe0cdc6821e8c0b8af15) | cncf | 38587 | 30 | hadolint | [common/config/.hadolint.yml](https://github.com/istio/istio/blob/3e161262d2d2b2ed960ebe0cdc6821e8c0b8af15/common/config/.hadolint.yml): DL3008 DL3059 | 2/36 | 7/30 | 10/30 | yes | — | — | — |
| [trycua/cua](https://github.com/trycua/cua/tree/35a52b1cc816f6b4f227ada223587ea7f91a4c53) | search | 35643 | 43 | — | — | 8/48 | 9/43 | 6/43 | yes | — | — | yes |
| [onyx-dot-app/onyx](https://github.com/onyx-dot-app/onyx/tree/16f0473d8496adf90c5ff3aaa97208e226d55cf5) | search | 33778 | 16 | — | — | 21/29 | 7/16 | 9/16 | yes | yes | — | — |
| [zeroclaw-labs/zeroclaw](https://github.com/zeroclaw-labs/zeroclaw/tree/618a63a1344e2157aa894868359d7c0331064fe0) | search | 33763 | 9 | trivy (image), compose config | — | 26/30 | 7/9 | 7/9 | yes | yes | cosign | — |
| [goharbor/harbor](https://github.com/goharbor/harbor/tree/356a844fa5530c9fc5af33f41a41f6fd46a2e9ab) | cncf | 30173 | 38 | trivy (image) | — | 0/45 | 12/38 | 6/38 | yes | — | — | — |
| [envoyproxy/envoy](https://github.com/envoyproxy/envoy/tree/2f1e7404f6c0c20172f0cc634a65daa55fa3b104) | cncf | 29374 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [dapr/dapr](https://github.com/dapr/dapr/tree/5d28ef822fca8c2d104d0ee33d8b64c0c4c47bb4) | cncf | 26246 | 20 | — | — | 0/37 | 9/20 | 15/20 | yes | — | — | — |
| [cilium/cilium](https://github.com/cilium/cilium/tree/debef23da7ba53694c46bad6080a589314c55e82) | cncf | 26008 | 15 | — | — | 32/37 | 3/15 | 13/15 | yes | yes | cosign | — |
| [argoproj/argo-cd](https://github.com/argoproj/argo-cd/tree/7f23cbb6d77d34ee1a1bc9f9e93840d1cff3eead) | cncf | 24812 | 8 | Snyk | — | 15/17 | 1/8 | 3/8 | yes | — | cosign | yes |
| [jaegertracing/jaeger](https://github.com/jaegertracing/jaeger/tree/cca5f3df2f63362c09c74e63ad10d5645fc18145) | cncf | 23509 | 10 | — | — | 5/11 | 7/10 | 4/10 | — | yes | — | — |
| [NVIDIA/NemoClaw](https://github.com/NVIDIA/NemoClaw/tree/314b5e22a33451f7e93f2ea857b4fb7c69fed505) | search | 23203 | 7 | grype | — | 17/18 | 2/7 | 4/7 | yes | yes | — | yes |
| [airbytehq/airbyte](https://github.com/airbytehq/airbyte/tree/853541dc2f0cf70777911c4e2f4fdd8988ec200f) | search | 22520 | 26 | grype | — | 1/27 | 4/26 | 1/26 | yes | — | — | — |
| [containerd/containerd](https://github.com/containerd/containerd/tree/864f18765a74fe4042fa7faf299496c9b4c247e7) | cncf | 21596 | 6 | — | — | 1/9 | 0/6 | 2/6 | yes | — | — | — |
| [vitessio/vitess](https://github.com/vitessio/vitess/tree/11b13b1ce30d00a3392bd7a5751b7a86815a8f22) | cncf | 21450 | 25 | — | — | 48/49 | 10/25 | 20/25 | yes | — | — | — |
| [nats-io/nats-server](https://github.com/nats-io/nats-server/tree/1d46c4915de5fbed38993454baa9f0d9e9cca09d) | cncf | 21427 | 1 | — | — | 0/2 | 0/1 | 1/1 | — | yes | — | — |
| [bokeh/bokeh](https://github.com/bokeh/bokeh/tree/ae5af5a9972607d95cd6bedc593a1758ca931217) | search | 20509 | 2 | — | — | 1/2 | 0/2 | 0/2 | yes | — | — | yes |
| [nexu-io/openmotion](https://github.com/nexu-io/openmotion/tree/e71c2b6c21e99085bcd6e338b6f3af7a5b37a18c) | search | 19822 | 1 | build --check, compose config | — | 0/3 | 0/1 | 1/1 | yes | — | — | — |
| [wasp-lang/wasp](https://github.com/wasp-lang/wasp/tree/b986248a69e4d8c3f8216bd2558ff26ec4f17254) | search | 18829 | 9 | — | — | 0/7 | 0/9 | 5/9 | yes | — | — | — |
| [verdaccio/verdaccio](https://github.com/verdaccio/verdaccio/tree/9ada3b9062bf02dca26e387d27d2ee57e3df8fa1) | search | 18048 | 20 | — | — | 0/24 | 1/20 | 4/20 | yes | yes | — | yes |
| [rmyndharis/OpenWA](https://github.com/rmyndharis/OpenWA/tree/ebdd6a77b13fe8473a5cef63bb6ac6bcfc020ab2) | search | 17833 | 1 | trivy (image) | — | 2/2 | 0/1 | 1/1 | yes | yes | — | yes |
| [apache/arrow](https://github.com/apache/arrow/tree/d74964a344af7891ae101f756633555f161d4b42) | search | 17507 | 60 of 73 | hadolint | [.hadolint.yaml](https://github.com/apache/arrow/blob/d74964a344af7891ae101f756633555f161d4b42/.hadolint.yaml): DL3008 DL3013 DL3015 DL3018 DL3028 DL3007 DL3029 DL3041 | 0/60 | 1/60 | 0/60 | yes | — | — | — |
| [ipfs/kubo](https://github.com/ipfs/kubo/tree/8d5e17c3c12149831a3936ea711a51f54f3afead) | search | 17204 | 5 | hadolint | [.hadolint.yaml](https://github.com/ipfs/kubo/blob/8d5e17c3c12149831a3936ea711a51f54f3afead/.hadolint.yaml): DL3008 | 0/7 | 0/5 | 1/5 | yes | — | — | — |
| [tikv/tikv](https://github.com/tikv/tikv/tree/f259d419080a9982b96abfb49472dee9914144e2) | cncf | 17003 | 3 | — | — | 0/5 | 0/3 | 2/3 | yes | — | — | — |
| [stalwartlabs/stalwart](https://github.com/stalwartlabs/stalwart/tree/6e832020a8f677af30f9b91535b7773a31f6e7fc) | search | 16900 | 2 | trivy (fs) | — | 0/5 | 2/2 | 2/2 | yes | — | cosign | yes |
| [coredns/coredns](https://github.com/coredns/coredns/tree/b1a3bf0f751c57c8947ae212bdf95a269248e79f) | cncf | 14514 | 1 | — | — | 0/2 | 1/1 | 1/1 | yes | — | — | — |
| [arangodb/arangodb](https://github.com/arangodb/arangodb/tree/ce35856800fac019cb59974a8e1b90a2433c608e) | search | 14312 | 16 | trivy | — | 1/21 | 1/16 | 6/16 | — | — | — | — |
| [cert-manager/cert-manager](https://github.com/cert-manager/cert-manager/tree/81a4be03153ef9f5dd391b19f0c3da59e87d961a) | cncf | 14208 | 7 | trivy | — | 0/7 | 2/7 | 0/7 | — | yes | — | — |
| [rook/rook](https://github.com/rook/rook/tree/0ceb8845c74cf54ca881cb99f9c5104ed053ba03) | cncf | 13735 | 2 | — | — | 0/2 | 1/2 | 0/2 | — | — | cosign | — |
| [seerr-team/seerr](https://github.com/seerr-team/seerr/tree/a60e1da63d94d28c417141ce49eeb25faaaf4b5a) | search | 13519 | 2 | trivy (image) | — | 3/3 | 1/2 | 1/2 | yes | — | cosign | — |
| [anchore/grype](https://github.com/anchore/grype/tree/8f7a55e8bb649d0920b071238d8734fbf72bec9d) | search | 13453 | 3 | grype | — | 0/3 | 2/3 | 1/3 | yes | yes | — | — |
| [openreplay/openreplay](https://github.com/openreplay/openreplay/tree/81884078b76828677116ff2562fe50832900be24) | search | 13278 | 22 | trivy (image/fs) | — | 0/28 | 12/22 | 5/22 | yes | — | — | — |
| [open-policy-agent/opa](https://github.com/open-policy-agent/opa/tree/2a9196d117a0e4aca67eb4866dbda2cd445e19ee) | cncf | 12582 | 3 | — | — | 1/2 | 1/3 | 0/3 | — | — | — | — |
| [autowarefoundation/autoware](https://github.com/autowarefoundation/autoware/tree/796bc49b886c792d133983d3f75baa8beae86721) | search | 12312 | 4 | hadolint | [.hadolint.yaml](https://github.com/autowarefoundation/autoware/blob/796bc49b886c792d133983d3f75baa8beae86721/.hadolint.yaml): DL3008 DL3013 DL3015 DL3009 DL3002 DL3004 DL3066 | 0/6 | 0/4 | 3/4 | yes | — | — | — |
| [linkerd/linkerd2](https://github.com/linkerd/linkerd2/tree/106cccd03328acd010056751d1854b2598002097) | cncf | 11562 | 6 | — | — | 0/11 | 1/6 | 6/6 | yes | — | cosign | — |
| [kedacore/keda](https://github.com/kedacore/keda/tree/86e92828b5537a06bfddc8dd0807b28c27e58e2a) | cncf | 10774 | 4 | trivy (image/fs) | — | 6/7 | 3/4 | 3/4 | yes | — | cosign | — |
| [super-linter/super-linter](https://github.com/super-linter/super-linter/tree/2ceff9bf7a7d19b102e71af6206fb0fd879f942e) | search | 10700 | 9 | hadolint, super-linter, build --check, trivy, Checkov | [.github/linters/.hadolint.yaml](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/.github/linters/.hadolint.yaml): DL4001 DL4006 DL3018 DL3013 DL3003 SC2016 DL3044 DL3008; [TEMPLATES/.hadolint.yaml](https://github.com/super-linter/super-linter/blob/2ceff9bf7a7d19b102e71af6206fb0fd879f942e/TEMPLATES/.hadolint.yaml): no ignores | 0/32 | 2/9 | 1/9 | yes | — | — | — |
| [go-swagger/go-swagger](https://github.com/go-swagger/go-swagger/tree/0a9fe66c17c7f8bbd98fb3dd85af607ff82d5335) | search | 10008 | 1 | hadolint, trivy (image) | [.hadolint.yml](https://github.com/go-swagger/go-swagger/blob/0a9fe66c17c7f8bbd98fb3dd85af607ff82d5335/.hadolint.yml): no ignores | 1/1 | 0/1 | 1/1 | yes | yes | — | yes |
| [falcosecurity/falco](https://github.com/falcosecurity/falco/tree/7b0da58d853ca24d1a0284d18ec8e5941dc76710) | cncf | 9686 | 4 | — | — | 0/4 | 0/4 | 0/4 | yes | — | cosign | yes |
| [kata-containers/kata-containers](https://github.com/kata-containers/kata-containers/tree/371c078706be4adfcc90ba4269bd99019e7b1f3c) | search | 9326 | 41 | — | — | 1/48 | 1/41 | 6/41 | yes | — | — | yes |
| [kubernetes/autoscaler](https://github.com/kubernetes/autoscaler/tree/a79fdcf38d45b92e124357730b412355847b1cc8) | search | 9019 | 11 | trivy (image) | — | 0/16 | 5/11 | 6/11 | yes | — | — | — |
| [fluxcd/flux2](https://github.com/fluxcd/flux2/tree/6aedc27d4ce7a3966234b8b9be194245ce41103f) | cncf | 8797 | 1 | — | — | 0/2 | 1/1 | 1/1 | — | yes | cosign | yes |
| [ogx-ai/ogx](https://github.com/ogx-ai/ogx/tree/cea849ffae7411df24a02d772ad8ac25a3b85070) | search | 8477 | 2 | trivy (image/fs/config) | — | 0/2 | 2/2 | 0/2 | yes | — | — | — |
| [kyverno/kyverno](https://github.com/kyverno/kyverno/tree/0a3088169761dc324b6885344dd20c925ac9d7d9) | cncf | 8442 | 1 | trivy (fs) | — | 0/1 | 0/1 | 0/1 | — | — | cosign | yes |
| [Osmantic/ODS](https://github.com/Osmantic/ODS/tree/84dd3f169bdfd6da82ecd26f95c869af0add097e) | search | 8272 | 60 of 127 | compose config | — | 75/77 | 49/60 | 16/60 | yes | yes | — | — |
| [fluent/fluent-bit](https://github.com/fluent/fluent-bit/tree/11b1abf9ce8eb925d648fd9f78ab688f18750592) | search | 8238 | 44 | hadolint, trivy (image), dockle | — | 3/120 | 0/44 | 29/44 | yes | — | cosign | — |
| [APIs-guru/graphql-voyager](https://github.com/APIs-guru/graphql-voyager/tree/656b8ddb4e7bec958d7300e2d737f632c7b5ba30) | search | 8177 | 3 | hadolint | — | 0/3 | 0/3 | 0/3 | — | — | — | — |
| [jenkinsci/docker](https://github.com/jenkinsci/docker/tree/3c4dfb0e7a3b9a620a102c44eec4dd3aa53ac8c4) | search | 7719 | 13 | hadolint | [.hadolint.yml](https://github.com/jenkinsci/docker/blob/3c4dfb0e7a3b9a620a102c44eec4dd3aa53ac8c4/.hadolint.yml): DL3008 DL3018 DL3033 DL3041 DL3006 | 0/17 | 6/13 | 4/13 | — | — | — | — |
| [kubeedge/kubeedge](https://github.com/kubeedge/kubeedge/tree/116fd32b090deb0537ddef230a5b637095011b75) | cncf | 7652 | 15 | — | — | 0/26 | 0/15 | 13/15 | yes | — | — | yes |
| [Human-Agent-Society/reef](https://github.com/Human-Agent-Society/reef/tree/ba32194428a84e35212d9c05a177b04c2c8fa57f) | search | 7566 | 60 of 168 | build --check | — | 1/60 | 0/60 | 1/60 | yes | — | — | — |
| [projectcalico/calico](https://github.com/projectcalico/calico/tree/194474357c0e68fbf85644a2b0f261ee66f990f3) | search | 7450 | 24 | trivy, grype | — | 0/33 | 8/24 | 12/24 | yes | — | — | — |
| [fleetdm/fleet](https://github.com/fleetdm/fleet/tree/8bc49932b16400c35288cc40c896d53f67f73eac) | search | 7358 | 17 | trivy (image/fs), Scout | — | 20/22 | 5/17 | 5/17 | yes | — | — | yes |
| [kubevirt/kubevirt](https://github.com/kubevirt/kubevirt/tree/ff298f8764e85564f7d21ea5eb452cda44225249) | cncf | 7299 | 5 | — | — | 0/5 | 1/5 | 0/5 | — | — | — | — |
| [github/gh-aw](https://github.com/github/gh-aw/tree/6cdc58418904e5429ea518f5c96f427c6a9036cb) | search | 5831 | 3 | grype | — | 1/3 | 0/3 | 0/3 | — | yes | — | — |
| [Pouzor/homelable](https://github.com/Pouzor/homelable/tree/2ab8d375cef40e4e64127f2d86451d06c532e2c4) | search | 5805 | 3 | hadolint | — | 0/4 | 0/3 | 1/3 | yes | — | — | — |
| [karmada-io/karmada](https://github.com/karmada-io/karmada/tree/b01806a8ccdfa4623ba7c78b5c797f02f28b182a) | cncf | 5791 | 2 | trivy (image/fs) | — | 0/2 | 0/2 | 0/2 | yes | — | cosign | — |
| [cubeFS/cubefs](https://github.com/cubeFS/cubefs/tree/9a10902822e6717fcf7b9e40582467a3e1430cc0) | cncf | 5712 | 2 | — | — | 2/2 | 0/2 | 0/2 | — | — | — | — |
| [cri-o/cri-o](https://github.com/cri-o/cri-o/tree/ea6478c9c4620a86bc85d196681ac138adccce40) | cncf | 5705 | 3 | — | — | 0/2 | 0/3 | 0/3 | yes | — | — | — |
| [scala-native/scala-native](https://github.com/scala-native/scala-native/tree/2b3271c067c646ac3966596556f51a33e4a89ed7) | search | 4721 | 3 | — | — | 1/3 | 1/3 | 0/3 | — | — | — | — |
| [docker/docs](https://github.com/docker/docs/tree/79433868d4795f4a5a72c5d036f22ef3f191e856) | search | 4712 | 4 | build --check | — | 0/12 | 1/4 | 2/4 | yes | — | — | — |
| [Mesh-LLM/mesh-llm](https://github.com/Mesh-LLM/mesh-llm/tree/7bde18d373879f6e88a3e0e7e4b4747259d61b49) | search | 4362 | 4 | build --check | — | 0/8 | 0/4 | 2/4 | yes | — | — | — |
| [LycheeOrg/Lychee](https://github.com/LycheeOrg/Lychee/tree/3a52dd1b9717850f4523f992ad00b00190b7d93e) | search | 4348 | 1 | hadolint, trivy (image) | — | 4/4 | 0/1 | 1/1 | yes | — | — | — |
| [ddev/ddev](https://github.com/ddev/ddev/tree/4561692c6336c4cf33f3fcbf7580f881ac350fc4) | search | 3979 | 8 | — | — | 0/6 | 0/8 | 1/8 | yes | — | — | — |
| [DataDog/datadog-agent](https://github.com/DataDog/datadog-agent/tree/b68edbbeeb57d4f6b31e9e42197613e40a1a3068) | search | 3790 | 16 | — | — | 0/19 | 5/16 | 10/16 | yes | — | — | — |
| [mpromonet/webrtc-streamer](https://github.com/mpromonet/webrtc-streamer/tree/ff39da26791c1531d7fa1be468f97fafee54cc9e) | search | 3590 | 4 | trivy (image) | — | 0/8 | 1/4 | 4/4 | — | yes | — | — |
| [dragonflyoss/dragonfly](https://github.com/dragonflyoss/dragonfly/tree/b2d3d85e1861d9f1fad57d918731235f33890455) | cncf | 3381 | 6 | trivy (image) | — | 11/11 | 0/6 | 2/6 | — | yes | cosign | yes |
| [apache/nutch](https://github.com/apache/nutch/tree/5ca33ccec758dd1f1abd6db0ecef178887ace4a3) | search | 3315 | 1 | — | [.hadolint.yaml](https://github.com/apache/nutch/blob/5ca33ccec758dd1f1abd6db0ecef178887ace4a3/.hadolint.yaml): DL3018 | 0/1 | 1/1 | 0/1 | — | — | — | — |
| [qltysh/qlty](https://github.com/qltysh/qlty/tree/d47a378e3f663372eaf368e3ee183603eb500b9b) | search | 3247 | 1 | — | [.qlty/configs/.hadolint.yaml](https://github.com/qltysh/qlty/blob/d47a378e3f663372eaf368e3ee183603eb500b9b/.qlty/configs/.hadolint.yaml): DL3008; [qlty-plugins/plugins/linters/hadolint/.hadolint.yaml](https://github.com/qltysh/qlty/blob/d47a378e3f663372eaf368e3ee183603eb500b9b/qlty-plugins/plugins/linters/hadolint/.hadolint.yaml): DL3008 | 0/2 | 0/1 | 1/1 | yes | — | cosign | yes |
| [Xpra-org/xpra](https://github.com/Xpra-org/xpra/tree/211191684e482c1734104c04b253692cf8f3f16f) | search | 3115 | 6 | grype | — | 0/6 | 0/6 | 0/6 | — | — | — | — |
| [snapotter-hq/SnapOtter](https://github.com/snapotter-hq/SnapOtter/tree/2023223ac60ca5f7f14f4842449ed5472f539b7c) | search | 3093 | 2 | build --check, trivy (image/fs) | — | 12/15 | 0/2 | 2/2 | yes | yes | — | yes |
| [stellargraph/stellargraph](https://github.com/stellargraph/stellargraph/tree/3c2c8c18ab4c5c16660f350d8e23d7dc39e738de) | search | 3068 | 4 | hadolint | — | 0/5 | 2/4 | 1/4 | yes | — | — | — |
| [buildpacks/pack](https://github.com/buildpacks/pack/tree/c28af527510195d78a6cc157a690c3de688390e0) | cncf | 3032 | 1 | grype | — | 0/2 | 0/1 | 1/1 | — | — | — | — |
| [favonia/cloudflare-ddns](https://github.com/favonia/cloudflare-ddns/tree/cfdd399601695661e95d2f0f6d49bfdfcf146ef6) | search | 3012 | 1 | hadolint | — | 2/2 | 1/1 | 1/1 | yes | — | cosign | yes |
| [maptiler/tileserver-gl](https://github.com/maptiler/tileserver-gl/tree/5378cfa02b9c7b6e9c6ef37da75aad2b9d1c69a6) | search | 2931 | 1 | hadolint | [.hadolint.yml](https://github.com/maptiler/tileserver-gl/blob/5378cfa02b9c7b6e9c6ef37da75aad2b9d1c69a6/.hadolint.yml): DL3008 DL3015 | 0/2 | 1/1 | 1/1 | yes | — | — | — |
| [lklynet/aurral](https://github.com/lklynet/aurral/tree/c6a7c9eb13a6241a668c1b7d3e561859284b4d22) | search | 2829 | 2 | build --check, trivy (image) | — | 6/6 | 1/2 | 2/2 | yes | yes | — | yes |
| [thechangelog/changelog.com](https://github.com/thechangelog/changelog.com/tree/31c433019df946a309896a69ddc787d590ef9850) | search | 2775 | 3 | — | — | 1/6 | 1/3 | 1/3 | yes | — | — | — |
| [vllm-project/production-stack](https://github.com/vllm-project/production-stack/tree/405a2fa79992754d31f754c31b1eabb7183a540e) | search | 2760 | 4 | hadolint, Checkov | [.hadolint.yaml](https://github.com/vllm-project/production-stack/blob/405a2fa79992754d31f754c31b1eabb7183a540e/.hadolint.yaml): DL3013 | 0/5 | 1/4 | 1/4 | yes | — | — | — |
| [krakend/krakend-ce](https://github.com/krakend/krakend-ce/tree/143c08f4f608df8ef799e58e843f7746f6b6fd1c) | search | 2714 | 1 | trivy (image/fs) | — | 0/2 | 1/1 | 1/1 | — | — | — | — |
| [homebridge/docker-homebridge](https://github.com/homebridge/docker-homebridge/tree/145a4db728c72ce25c0fc44eec4e4989c7749d02) | search | 2694 | 1 | hadolint | [.hadolint.yaml](https://github.com/homebridge/docker-homebridge/blob/145a4db728c72ce25c0fc44eec4e4989c7749d02/.hadolint.yaml): DL3008 | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [oxsecurity/megalinter](https://github.com/oxsecurity/megalinter/tree/efae87cd713e9f81a478b1122d7f2a58794351da) | search | 2675 | 60 of 167 | MegaLinter, trivy (image), grype | [.github/linters/.hadolint.yml](https://github.com/oxsecurity/megalinter/blob/efae87cd713e9f81a478b1122d7f2a58794351da/.github/linters/.hadolint.yml): DL3007 DL3016 DL3028 DL3059 SC2086 SC2039 SC3046; [TEMPLATES/.hadolint.yaml](https://github.com/oxsecurity/megalinter/blob/efae87cd713e9f81a478b1122d7f2a58794351da/TEMPLATES/.hadolint.yaml): DL3018 | 0/428 | 0/60 | 60/60 | yes | — | — | — |
| [spiffe/spire](https://github.com/spiffe/spire/tree/d10326659eb6d795d4f73b91e5ff4b56d57e4d72) | cncf | 2666 | 11 | — | — | 1/15 | 2/11 | 3/11 | yes | — | — | — |
| [flaskbb/flaskbb](https://github.com/flaskbb/flaskbb/tree/e7b220e0a17e66a31a5bc2b88029483c9dabc882) | search | 2663 | 3 | build --check, compose config | — | 0/5 | 3/3 | 2/3 | yes | — | — | — |
| [loomio/loomio](https://github.com/loomio/loomio/tree/78c2ddd847de99f464b8530bd3acf5c34cb5ba43) | search | 2639 | 4 | — | — | 2/7 | 1/4 | 3/4 | yes | — | — | — |
| [harry0703/AudioNotes](https://github.com/harry0703/AudioNotes/tree/9a580707eb9258ce53c59a5edd70e834a5d8098d) | search | 2585 | 1 | build --check, compose config | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [serversideup/docker-php](https://github.com/serversideup/docker-php/tree/96178addfc7317a9d6ca633fa79ca322839c5150) | search | 2569 | 6 | hadolint, grype | [.hadolint.yaml](https://github.com/serversideup/docker-php/blob/96178addfc7317a9d6ca633fa79ca322839c5150/.hadolint.yaml): DL3008 DL3018 DL3015 DL4006 DL3064 DL3066 DL3059 DL3025 | 0/15 | 6/6 | 4/6 | yes | — | cosign | — |
| [aleksilassila/reiverr](https://github.com/aleksilassila/reiverr/tree/5923207efa3a537f1c9b6eec6364ad884ce1d06e) | search | 2367 | 3 | — | — | 0/6 | 0/3 | 3/3 | yes | — | — | — |
| [bank-vaults/bank-vaults](https://github.com/bank-vaults/bank-vaults/tree/1f70cabc75b66844c2b59eb33e7dc60bb44e8806) | search | 2292 | 2 | hadolint, trivy (image) | [.hadolint.yaml](https://github.com/bank-vaults/bank-vaults/blob/1f70cabc75b66844c2b59eb33e7dc60bb44e8806/.hadolint.yaml): DL3018 DL3059 | 3/4 | 2/2 | 1/2 | yes | — | cosign | — |
| [qemus/qemu](https://github.com/qemus/qemu/tree/aa2fb2c294e03157ba5e1bb464b779c7ff90b92f) | search | 2205 | 1 | hadolint | — | 0/1 | 0/1 | 1/1 | yes | — | — | — |
| [matrixorigin/matrixone](https://github.com/matrixorigin/matrixone/tree/914921c46e553975283d8419ccda15ca0ea7c626) | search | 2071 | 12 | build --check | — | 2/23 | 1/12 | 7/12 | yes | — | — | — |
| [NVIDIA/dcgm-exporter](https://github.com/NVIDIA/dcgm-exporter/tree/517dd340bea6a7af9688a0f39992b203aec21bfe) | search | 1953 | 4 | hadolint | [.hadolint.yaml](https://github.com/NVIDIA/dcgm-exporter/blob/517dd340bea6a7af9688a0f39992b203aec21bfe/.hadolint.yaml): DL3008 DL3029 DL3002 DL3041 DL3059 SC2086 | 6/6 | 0/4 | 2/4 | yes | — | — | — |
| [retspen/webvirtcloud](https://github.com/retspen/webvirtcloud/tree/ccc6473e7484cc1dc1b3947d2575a862e5413e51) | search | 1891 | 1 | — | [.hadolint.yaml](https://github.com/retspen/webvirtcloud/blob/ccc6473e7484cc1dc1b3947d2575a862e5413e51/.hadolint.yaml): DL3008 DL3013 DL3042 SC1091 | 0/1 | 0/1 | 1/1 | yes | — | — | — |
| [kairos-io/kairos](https://github.com/kairos-io/kairos/tree/e448fb73c1094d9df727c4e87604920f85683707) | search | 1886 | 17 | hadolint, trivy (image), grype | [.hadolint.yaml](https://github.com/kairos-io/kairos/blob/e448fb73c1094d9df727c4e87604920f85683707/.hadolint.yaml): no ignores; [images/.hadolint.yaml](https://github.com/kairos-io/kairos/blob/e448fb73c1094d9df727c4e87604920f85683707/images/.hadolint.yaml): DL3003 DL3006 DL3008 DL3018 DL3037 DL3040 DL3041 DL3059 … (+2) | 8/28 | 2/17 | 7/17 | yes | yes | cosign | yes |
| [OpenCCU/OpenCCU](https://github.com/OpenCCU/OpenCCU/tree/535281727e0148b190cca12e2273865e78ae501a) | search | 1872 | 3 | hadolint | — | 0/3 | 0/3 | 1/3 | yes | — | — | yes |
| [lgse/strata](https://github.com/lgse/strata/tree/4a25aa564bdfec20abfea83e3f2c789b9d60ef4c) | search | 1859 | 2 | — | — | 1/2 | 0/2 | 1/2 | yes | — | — | — |
| [schemacrawler/SchemaCrawler](https://github.com/schemacrawler/SchemaCrawler/tree/0785b314d856c9c8f212ff335163861c67a1ec30) | search | 1841 | 2 | super-linter, build --check | [.github/linters/.hadolint.yml](https://github.com/schemacrawler/SchemaCrawler/blob/0785b314d856c9c8f212ff335163861c67a1ec30/.github/linters/.hadolint.yml): DL3008 DL3018 DL3013 DL3016 DL3028 | 0/2 | 1/2 | 0/2 | — | yes | — | yes |
| [RackulaLives/Rackula](https://github.com/RackulaLives/Rackula/tree/074907fe3d7e479020f686d9874a08215f4ee2d9) | search | 1838 | 2 | trivy (image/fs) | — | 0/3 | 2/2 | 2/2 | yes | — | — | — |
| [variety/variety](https://github.com/variety/variety/tree/228f0650f43f64f4e8f7f95e0c1aa02a30eb2e54) | search | 1760 | 1 | hadolint | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [OpenBankProject/OBP-API](https://github.com/OpenBankProject/OBP-API/tree/5971de2f42bce397388735ae2ba8e37d599cc358) | search | 1744 | 2 | trivy (image/fs) | — | 0/3 | 2/2 | 1/2 | yes | — | cosign | — |
| [vdaas/vald](https://github.com/vdaas/vald/tree/feed478eef5bbd4334afcaa98e604201c22fbb7b) | search | 1736 | 27 | hadolint, trivy (image) | — | 28/50 | 22/27 | 22/27 | — | yes | cosign | yes |
| [ms-jpq/chadtree](https://github.com/ms-jpq/chadtree/tree/0a2e1a21c95cd4512190a2cb7d692749e8e115a8) | search | 1687 | 3 | — | [.hadolint.yaml](https://github.com/ms-jpq/chadtree/blob/0a2e1a21c95cd4512190a2cb7d692749e8e115a8/.hadolint.yaml): DL3007 DL3008 | 0/3 | 0/3 | 0/3 | yes | — | — | — |
| [kvmem/kvmem](https://github.com/kvmem/kvmem/tree/002ca789bc4b88fa00ea1ef6fd1cbb8137cead22) | search | 1672 | 1 | build --check | — | 0/2 | 1/1 | 1/1 | yes | — | — | — |
| [andrii-kryvoviaz/slink](https://github.com/andrii-kryvoviaz/slink/tree/abafd463ccc58fbe1410e8a1b48bb193fc2f63dd) | search | 1640 | 6 | — | — | 0/17 | 0/6 | 4/6 | yes | yes | — | yes |
| [brave/brave-search-mcp-server](https://github.com/brave/brave-search-mcp-server/tree/11c2711b32429dc0e867edc9ba8de34ebd857f78) | search | 1633 | 1 | build --check | — | 2/2 | 1/1 | 1/1 | yes | — | — | — |
| [zama-ai/concrete](https://github.com/zama-ai/concrete/tree/ecb729bb0a6d516c7742593b66e1db11122f0db9) | search | 1585 | 4 | hadolint, trivy (image/fs) | [.hadolint.yaml](https://github.com/zama-ai/concrete/blob/ecb729bb0a6d516c7742593b66e1db11122f0db9/.hadolint.yaml): no ignores | 0/4 | 1/4 | 1/4 | yes | — | — | — |
| [lissy93/domain-locker](https://github.com/lissy93/domain-locker/tree/9236db70f8928176ecbf8230f4ff4e8901b03f98) | search | 1576 | 1 | trivy (image) | — | 0/2 | 1/1 | 1/1 | yes | yes | — | — |
| [edgexfoundry/edgex-go](https://github.com/edgexfoundry/edgex-go/tree/083e25071ea04724a773a76833990efe08cf6e74) | search | 1561 | 16 | hadolint | [.hadolint.yml](https://github.com/edgexfoundry/edgex-go/blob/083e25071ea04724a773a76833990efe08cf6e74/.hadolint.yml): DL3006 DL3008 DL3018 DL3059 | 0/35 | 0/16 | 15/16 | yes | — | — | — |
| [benbalter/word-to-markdown](https://github.com/benbalter/word-to-markdown/tree/69194c4566b9b4ca2f97d80094bec9445e15000b) | search | 1555 | 1 | — | [.hadolint.yml](https://github.com/benbalter/word-to-markdown/blob/69194c4566b9b4ca2f97d80094bec9445e15000b/.hadolint.yml): no ignores | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [darthnorse/dockmon](https://github.com/darthnorse/dockmon/tree/cc6cc13dfe8d1bba18c94927f2aa8f0321b8126a) | search | 1552 | 4 | hadolint, trivy (fs) | [.hadolint.yaml](https://github.com/darthnorse/dockmon/blob/cc6cc13dfe8d1bba18c94927f2aa8f0321b8126a/.hadolint.yaml): DL3018 DL3013 DL3059 SC2016 | 0/9 | 1/4 | 4/4 | yes | — | — | — |
| [secretlint/secretlint](https://github.com/secretlint/secretlint/tree/1ef7689b9fbe1c2e4a13081ef7345332b9eae21a) | search | 1515 | 1 | hadolint | — | 0/1 | 0/1 | 0/1 | — | — | — | — |
| [appleboy/CodeGPT](https://github.com/appleboy/CodeGPT/tree/fe85deb464a2fed3c6cc790f76be93e5c4df3b55) | search | 1504 | 1 | super-linter, trivy (image/fs) | [.hadolint.yaml](https://github.com/appleboy/CodeGPT/blob/fe85deb464a2fed3c6cc790f76be93e5c4df3b55/.hadolint.yaml): DL3018 DL3008 | 0/1 | 1/1 | 0/1 | — | — | — | — |
| [gliderlabs/herokuish](https://github.com/gliderlabs/herokuish/tree/32f1f2ec1ea9fdc5828a6ef1e832bf0db9d35d19) | search | 1490 | 1 | hadolint | [.github/linters/.hadolint.yml](https://github.com/gliderlabs/herokuish/blob/32f1f2ec1ea9fdc5828a6ef1e832bf0db9d35d19/.github/linters/.hadolint.yml): DL3002 DL3003 DL3005 DL3008 DL3048 SC2035 | 0/2 | 0/1 | 1/1 | yes | — | — | — |
| [autobrr/netronome](https://github.com/autobrr/netronome/tree/65fd82a4411af4f18693b979ab84ef37420ed367) | search | 1476 | 2 | — | — | 0/5 | 2/2 | 2/2 | — | — | — | — |
| [Lifailon/lazyjournal](https://github.com/Lifailon/lazyjournal/tree/95585124bdcef116772940a1c78b0fb29cc9ca88) | search | 1465 | 2 | hadolint, build --check | — | 0/5 | 0/2 | 2/2 | yes | — | — | — |
| [HariSekhon/Dockerfiles](https://github.com/HariSekhon/Dockerfiles/tree/b38ac95de8be22e481385ae220ea2949fe24ba51) | search | 1383 | 60 of 100 | trivy, grype, KICS, Checkov | [.hadolint.yaml](https://github.com/HariSekhon/Dockerfiles/blob/b38ac95de8be22e481385ae220ea2949fe24ba51/.hadolint.yaml): DL3007 DL3018 DL4001 | 0/63 | 5/60 | 3/60 | yes | — | — | — |
| [pipe-cd/pipecd](https://github.com/pipe-cd/pipecd/tree/b13b24e9defd420b32db49afdb9d41a8b2c4fd99) | search | 1382 | 14 | — | — | 4/25 | 2/14 | 9/14 | — | — | — | — |
| [freelabz/secator](https://github.com/freelabz/secator/tree/3eba3afbae5008870eefd403acf8df28bcff4fc2) | search | 1349 | 9 | trivy, grype | — | 0/9 | 7/9 | 1/9 | yes | — | — | — |
| [ArcadeData/arcadedb](https://github.com/ArcadeData/arcadedb/tree/fe1c85eb1c8619f78dd3dc8c14a326eafdaaf3ed) | search | 1296 | 4 | grype | — | 5/5 | 3/4 | 2/4 | — | yes | cosign | yes |
| [dsx-ai-factory/nvke](https://github.com/dsx-ai-factory/nvke/tree/598ad6149d0c4210fa23363e97b23090f15441ac) | search | 1266 | 15 | build --check, grype | — | 15/24 | 6/15 | 8/15 | yes | yes | — | yes |
| [The-DevOps-Daily/devops-daily](https://github.com/The-DevOps-Daily/devops-daily/tree/ad03bb0a5bd0e7b79c3160e68a5fbbc391c3d0ed) | search | 1252 | 1 | hadolint, compose config | [.hadolint.yaml](https://github.com/The-DevOps-Daily/devops-daily/blob/ad03bb0a5bd0e7b79c3160e68a5fbbc391c3d0ed/.hadolint.yaml): DL3008 SC2016 | 0/2 | 0/1 | 1/1 | yes | — | — | — |
| [rpardini/docker-registry-proxy](https://github.com/rpardini/docker-registry-proxy/tree/cf0127d08e9fcba33b7628390f4b8dc6dc8d0575) | search | 1199 | 1 | — | — | 0/1 | 0/1 | 0/1 | yes | — | — | — |
| [DataDog/integrations-core](https://github.com/DataDog/integrations-core/tree/7f18281ffb1dcfa94407b000a9f2645c66654023) | search | 1156 | 60 of 62 | — | — | 0/63 | 6/60 | 4/60 | yes | — | — | — |
| [cdxgen/cdxgen](https://github.com/cdxgen/cdxgen/tree/9a85f8000c425b546fa8e47e0ce68a64fbbf6624) | search | 1156 | 60 of 76 | trivy | — | 60/69 | 1/60 | 58/60 | yes | yes | — | — |
| [GoogleCloudPlatform/cloud-foundation-toolkit](https://github.com/GoogleCloudPlatform/cloud-foundation-toolkit/tree/e9740ccdfc297de0705766c0ba41cd684ed948fd) | search | 1141 | 4 | hadolint | — | 0/4 | 0/4 | 0/4 | — | — | — | — |
| [weaveworks/weave-gitops](https://github.com/weaveworks/weave-gitops/tree/936e848c4e001355fccdfee61c0d54e4a9917183) | search | 1136 | 3 | — | — | 7/7 | 0/3 | 2/3 | yes | yes | cosign | yes |
| [WordPress/openverse](https://github.com/WordPress/openverse/tree/be2807891209c9daed0e6f6cda423e3061ceba21) | search | 1133 | 9 | hadolint | [.hadolint.yaml](https://github.com/WordPress/openverse/blob/be2807891209c9daed0e6f6cda423e3061ceba21/.hadolint.yaml): DL3008 DL3013 DL3016 DL3018 DL3041 | 0/16 | 4/9 | 4/9 | yes | — | — | — |
| [imagegenius/docker-immich](https://github.com/imagegenius/docker-immich/tree/1405c7c8fa66084827bd1bccd5265ae13910ed91) | search | 1124 | 1 | grype | [.hadolint.yaml](https://github.com/imagegenius/docker-immich/blob/1405c7c8fa66084827bd1bccd5265ae13910ed91/.hadolint.yaml): DL3018 DL3013 DL3008 DL3066 DL4006 SC3060 | 0/8 | 0/1 | 1/1 | yes | yes | — | yes |
| [cypress-io/cypress-docker-images](https://github.com/cypress-io/cypress-docker-images/tree/3a2d5d68c59bf1bcc641319dd152310f2bcb3722) | search | 1056 | 60 of 70 | — | — | 0/61 | 0/60 | 1/60 | — | — | — | — |
| [cisagov/thorium](https://github.com/cisagov/thorium/tree/d25ce203c3a6144a4a84ac9ee6e0de3bf906f7af) | search | 1037 | 60 of 63 | hadolint, trivy (config) | [.hadolint.yaml](https://github.com/cisagov/thorium/blob/d25ce203c3a6144a4a84ac9ee6e0de3bf906f7af/.hadolint.yaml): no ignores | 0/69 | 1/60 | 8/60 | yes | — | — | — |
| [controlplaneio/simulator](https://github.com/controlplaneio/simulator/tree/90c4602d9a3bee46a34ca338f18b8ceba817b7d2) | search | 1011 | 23 | trivy (image) | — | 5/36 | 11/23 | 10/23 | yes | yes | — | — |
