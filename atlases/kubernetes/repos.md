# Repositories

A survey of 174 public repositories that ship Kubernetes manifests or Helm charts: what their CI runs and what their charts and manifests set. Each repository was read at its default-branch commit on 2026-12-13, and each link below is pinned to that commit. A second section counts configurations found by GitHub code search. Snapshot basis and method: [README.md](README.md).

## Selection

The candidate list holds 193 repository names, chosen by hand in three groups:

- **Chart repositories:** repositories whose main content is Helm charts. Examples: bitnami/charts, prometheus-community/helm-charts, grafana/helm-charts, argoproj/argo-helm, and vendor chart repositories such as DataDog, New Relic, Kong, HashiCorp and Jenkins.
- **Projects:** CNCF and other open-source projects and operators that ship their own chart or manifests. Examples: cert-manager, Cilium, Istio, Kyverno, Argo CD, Strimzi, Rook.
- **Platform and sample repositories:** GitOps and infrastructure repositories (for example kubernetes/k8s.io, kubernetes/test-infra, onedr0p/home-ops) and vendor sample applications (for example GoogleCloudPlatform/microservices-demo, aws-samples/eks-workshop-v2, Azure-Samples/aks-store-demo).

From 193 names to 174 repositories:

1. Three names returned 404: jetstack/trust-manager, velero/velero and cncf/infra.
2. Two names redirected to the same repository, kubernetes-sigs/headlamp. That leaves 189 repositories read.
3. 15 were left out because no `Chart.yaml`, no workload manifest and no `kustomization.yaml` matched the selection rule below:
   - ahmetb/kubernetes-network-policy-recipes, getsentry/self-hosted, gitlabhq/gitlab-runner, goauthentik/authentik
   - keycloak/keycloak-k8s-resources, khuedoan/homelab, kubernetes-sigs/ingress2gateway, kubernetes-up-and-running/kuard
   - kubernetes/website, open-policy-agent/opa-envoy-plugin, open-telemetry/opentelemetry-demo, opencost/opencost
   - paperless-ngx/paperless-ngx, thanos-io/thanos, vitessio/vitess

The 174 surveyed are 52 chart repositories, 94 projects and 28 platform or sample repositories. Six are archived: PostHog/charts-clickhouse, elastic/helm-charts, kubernetes-retired/dashboard, kubernetes/ingress-nginx, minio/operator, spotahome/redis-operator. The commits read range from 2022-11-24 to 2026-12-13; 10 are older than 2026-06-13.

The list was not drawn at random. Projects were picked for prominence, not for the tools they run, so the tool counts below describe this list only.

## What was read

For each repository, the GitHub API returned the default branch, the commit and the full file tree. These files were then fetched at that commit:

- Every `.github/workflows/*.yml` and every `.github/actions/**/action.yml`.
- Up to 15 Makefiles or `*.mk` files at most two directories deep.
- Up to 40 scripts at most three directories deep:
  - `.sh`, `.bash`, `.py` or `.mk` files in `hack/`, `scripts/`, `script/`, `build/`, `ci/`, `.github/scripts/`, `tools/`, `test/`, `tests/` or `make/` whose names contain `lint`, `verify`, `check`, `valid`, `helm`, `chart`, `kube`, `manifest`, `schema`, `scan`, `secur`, `conform`, `polaris`, `score`, `trivy`, `template`, `render` or `ci`;
  - any `.sh` or `.bash` file under `.github/`, and any `.sh` file directly in `hack/`, `ci/`, `.ci/` or `scripts/`.
- Tool and CI configuration files by name, at most five directories deep:
  - kube-linter configs, `ct.yaml` and `ct-*.yaml`, `chart_schema.yaml`, `lintconf.yaml`;
  - Polaris, Checkov, Trivy, Kubescape, kubeconform, kube-score and Datree configs, `.trivyignore`, `.yamllint`, `conftest.toml`, `kyverno-test.yaml`;
  - `.pre-commit-config.yaml`, Taskfiles, MegaLinter configs, and the CI files of GitLab, CircleCI, Cirrus, Prow, Cloud Build, Jenkins, Azure Pipelines, Drone and Buildkite.
- For the first 8 charts by path depth: `Chart.yaml`, `values.yaml`, and up to 5 template files whose names contain `deployment`, `statefulset`, `daemonset`, `_pod`, `pod.`, `podspec`, `workload` or `_helpers`.
  - Vendored subcharts (`charts/<x>/charts/<y>`) are skipped.
  - Charts under `test`, `tests`, `example`, `examples` or `e2e` directories are skipped.
- Up to 25 YAML manifests, outside `.github/`, `templates/` and test, example, docs or website directories:
  - The directory is one of `deploy`, `deployment(s)`, `manifest(s)`, `config`, `k8s`, `kubernetes`, `kustomize`, `install`, `base`, `overlays`, `apps`, `cluster(s)`, `kube`, `yaml` or `release-manifests`.
  - The file name contains `deployment`, `statefulset`, `daemonset`, `cronjob`, `job`, `pod`, `manager`, `operator`, `controller`, `install`, `webhook`, `server`, `agent` or `workload`.
  - Up to 5 `kustomization.yaml` files.
  - If no file matched, any YAML file whose name matches.
- Paths under `testdata`, `fixtures`, `vendor`, `node_modules` and `third_party` were skipped, except workflows and actions.

In total: 432 `values.yaml` files, 838 template files and 1,426 manifests.

**Selection rule.** A repository ships manifests or charts if it has a `Chart.yaml` outside the skipped directories, a `kustomization.yaml`, or a fetched manifest with a top-level `kind:` of Deployment, StatefulSet, DaemonSet, CronJob, Job, Pod, CustomResourceDefinition, Service, ConfigMap, Namespace, HelmRelease or Kustomization.

## Detection

A tool counts when its pattern appears on a non-comment line of a CI or build file: a workflow, a composite action, a Makefile, a fetched script, `.pre-commit-config.yaml`, a Taskfile, a MegaLinter config, or another CI system's file. A tool marked "(m)" was found only outside `.github/` and the CI-system files, that is in a Makefile or a script that CI may call.

Lines that turn a linter off in super-linter or MegaLinter are dropped before matching, for example `VALIDATE_KUBERNETES_KUBECONFORM: false`.

| Column | Pattern |
| --- | --- |
| helm lint, helm template | `helm lint`, `helm template` |
| ct | `ct lint`, `ct install`, `ct lint-and-install`, `ct list-changed`, `chart-testing-action`, the chart-testing image |
| helm-unittest | `helm unittest`, `helm-unittest` |
| kind | `kind create cluster`, `helm/kind-action`, `setup-kind` |
| kubeconform, kubeval, kube-linter, kube-score, checkov, kubescape | the tool name; for Kubescape, `kubescape scan` or its action |
| Polaris | `polaris audit` or the Polaris action |
| trivy config | `trivy config`, `scan-type: config`, or `misconfig` in the scanner list |
| trivy | any `trivy` (image scans included) |
| conftest | `conftest <args> test` or `verify` |
| kyverno CLI | `kyverno apply`, `kyverno test`, or the CLI install action |
| gator | `gator test`, `gator verify` |
| pluto | `pluto detect…` |
| kubectl --dry-run | `kubectl apply` or `create` with `--dry-run` |
| schema generator | `helm-schema`, `helm-values-schema-json` and similar |
| chart-releaser, cosign, ah lint | `chart-releaser`, `cosign`, `ah lint` |

**Rendered check.** A single CI or build file both renders (`helm template`, `kustomize build`, `kubectl kustomize`, or `helm install|upgrade --dry-run`) and runs a validator or policy tool (kubeconform, kubeval, kube-linter, kube-score, conftest, kubectl-validate, Polaris, Kubescape, Checkov, trivy config, Pluto, Kyverno CLI, gator, or `kubectl --dry-run`). A repository that renders in one file and validates in another is missed.

**Practice columns.** These are read from the sampled `values.yaml`, template and manifest files only, so "—" means "not found in the sample". Comment lines are ignored.

- **Digest:**
  - `pinned` means a `values.yaml` or manifest has `@sha256:` plus 64 hex characters, or a `digest:` key with a full `sha256:` value.
  - `field` means `values.yaml` has a `digest:` key but nothing is pinned.
- **Resources:**
  - `L` means a `limits:` line is followed by a `cpu:` or `memory:` line with a value.
  - `R` means the same for `requests:`.
  - `{}` means `values.yaml` has `resources: {}`.
- **Probes:** `L` means `livenessProbe` appears; `R` means `readinessProbe` appears.
- **securityContext:**
  - `NR` means `runAsNonRoot: true`.
  - `RO` means `readOnlyRootFilesystem: true`.
  - `PE` means `allowPrivilegeEscalation: false`.
  - `CAP` means `drop:` lists `ALL`.
  - `SC` means `type: RuntimeDefault`. Seccomp uses this value; AppArmor's `RuntimeDefault` also matches.
- **n/s** means no file was sampled.
- **Charts (schema):** the number of charts, then how many have a `values.schema.json` next to `Chart.yaml`.

## Aggregates

### Tools

Counts of the 174 repositories. "Any CI or build file" includes Makefiles and scripts. "CI file" means any file under `.github/` (workflows, composite actions, scripts), `.pre-commit-config.yaml`, a Taskfile, or another CI system's file.

| Tool | Any CI or build file | CI file |
| --- | ---: | ---: |
| kind cluster | 85 | 81 |
| chart-testing (`ct`) | 70 | 63 |
| chart-releaser | 55 | 53 |
| helm lint | 50 | 32 |
| helm template | 50 | 27 |
| helm-docs | 50 | 30 |
| cosign | 42 | 40 |
| helm-unittest | 40 | 32 |
| trivy (any mode) | 28 | 23 |
| kustomize build | 27 | 7 |
| yamllint | 25 | 16 |
| values schema generator | 19 | 10 |
| kubeconform | 16 | 14 |
| kubectl `--dry-run` | 12 | 6 |
| Artifact Hub `ah lint` | 9 | 9 |
| conftest | 4 | 3 |
| trivy config | 3 | 2 |
| kubeval | 3 | 1 |
| kubescape | 3 | 2 |
| kube-linter | 3 | 1 |
| super-linter or MegaLinter | 3 | 3 |
| checkov | 2 | 2 |
| kube-score | 1 | 1 |
| pluto | 1 | 1 |
| Kyverno CLI | 1 | 1 |
| gator | 1 | 1 |
| Polaris | 0 | 0 |

Notes on these counts:

- **Polaris.** The only Polaris match was `kubectl wait --for=condition=complete job/polaris --timeout=120s --namespace insights-agent` in FairwindsOps/charts `scripts/fleet-install-test.sh:52`. It waits for a Polaris job of an installed chart, so it is not counted.
- **mlflow/mlflow** runs conftest on `.github/(workflows|actions)/*.yml`, not on Kubernetes files (`.pre-commit-config.yaml:231-234`).
- **Azure-Samples/aks-store-demo** runs `trivy config` on `./infra/terraform` only.
- **kubernetes-sigs/kustomize** has a Makefile target that installs kubeval (`Makefile-tools.mk:53-55`).
- **Policy and security linters.** 16 repositories run at least one of kube-linter, kube-score, Kubescape, trivy config (on Kubernetes files), Checkov, conftest, Kyverno CLI or gator.
- **Schema validators.** 18 run kubeconform or kubeval.
- **Rendered check.** 16 repositories have one: SonarSource/helm-chart-sonarqube, actions/actions-runner-controller, apache/pulsar-helm-chart, argoproj/argo-cd, argoproj/argo-workflows, aws/eks-charts, deliveryhero/helm-charts, envoyproxy/gateway, kubecost/kubecost, kubeshark/kubeshark, n8n-io/n8n-hosting, openebs/openebs, kuberay-project/kuberay, sourcegraph/deploy-sourcegraph-helm, stakater/Reloader, zitadel/zitadel-charts.

### Helm charts

- **Charts:** 141 repositories hold 813 charts.
- **`values.schema.json`:** 99 of those charts have one. By repository: 30 have one for every chart, 20 for some, 91 for none.
- **Largest chart repositories:**
  - bitnami/charts: 115 charts, 20 with a schema.
  - deliveryhero/helm-charts: 53, 1 with a schema.
  - prometheus-community/helm-charts: 44, 7 with a schema.
- **chart-testing:** 70 repositories invoke `ct`, and 57 of them also create a kind cluster.
  - 46 repositories hold 55 `ct` configuration files.
  - In those files: `validate-maintainers: false` appears 16 times (14 repositories) and `true` 4 times.
  - `check-version-increment: false` appears 17 times (15 repositories). `validate-chart-schema: false` appears 5 times. `additional-commands` appears 3 times, and all three run `helm unittest`.
- **`helm lint`:** 50 repositories call it. 11 pass `--strict`:
  - GoogleCloudPlatform/microservices-demo, NVIDIA/k8s-device-plugin, PostHog/charts-clickhouse, elastic/helm-charts
  - istio/istio, istio/tools, jupyterhub/zero-to-jupyterhub-k8s, kedacore/charts
  - kubernetes-sigs/external-dns, kubernetes-sigs/node-feature-discovery, kyverno/kyverno
  - None of the 50 passes `--kube-version`.

### Manifest and values practice

171 repositories had at least one sampled file. In those:

- **Probes:** `livenessProbe` in 139, `readinessProbe` in 138.
- **Resources:** `requests` with cpu or memory in 111, `limits` with cpu or memory in 104.
- **securityContext:**
  - `runAsNonRoot: true` in 107.
  - `allowPrivilegeEscalation: false` in 102.
  - `drop: [ALL]` in 93.
  - `readOnlyRootFilesystem: true` in 91.
  - `RuntimeDefault` seccomp in 75.
- **Digests:** 16 have an image pinned by `sha256` digest:
  - NVIDIA/gpu-operator, SonarSource/helm-chart-sonarqube, argoproj/argo-workflows, aws/karpenter-provider-aws
  - billimek/k8s-gitops, cilium/cilium, grafana/mimir, immich-app/immich-charts
  - kubeflow/community-distribution, kubernetes/ingress-nginx, kubernetes/k8s.io, kumahq/kuma
  - mattermost/mattermost-helm, opencost/opencost-helm-chart, sourcegraph/deploy-sourcegraph-helm, tektoncd/pipeline
- **`values.yaml` only** (141 repositories had one sampled):
  - 88 contain `resources: {}`.
  - 12 pin a digest.
  - 19 more have an empty `digest:` field.

### CI systems

Detected from file paths in each tree: `.github/workflows/` for GitHub Actions, and the config file name of each other system.

- GitHub Actions 162, Cloud Build 26, Cirrus 8, Azure Pipelines 6, GitLab 5, Buildkite 5, CircleCI 3, Jenkins 3, Drone 2.
- 12 repositories have no GitHub Actions workflow: argoproj/argocd-example-apps, argoproj/argoproj-deployments, authelia/chartrepo, billimek/k8s-gitops, bjw-s-labs/home-ops, elastic/helm-charts, istio/istio, istio/tools, kubernetes-sigs/prow, kubernetes/examples, kubernetes/k8s.io, kubernetes/test-infra.

## Configurations in the surveyed repositories

Exclusions, ignore files and flags found in the surveyed repositories. Quotes are verbatim; comment markers are removed.

- **[kumahq/kuma](https://github.com/kumahq/kuma/tree/99d8b270067b5464cf8543777d05645d0e88558b)** `.kube-linter.yaml`:
  - `addAllBuiltIn: true`, with 16 checks excluded and one custom check, `unset-cpu-requests` (`cpu-requirements` template, requests only).
  - Reason for `sorted-keys` (line 4): "disabled to unblock kube-linter upgrade".
  - Reason for the other 14 (line 6): "Look at https://github.com/kumahq/kuma/issues/8908 to reenable all these".
  - `mk/check.mk` runs kube-linter.
- **[Kong/charts](https://github.com/Kong/charts/tree/e66d82df310a433adb60f7d5bf8acbdba8126572)** `.kube-linter.yaml`:
  - Excludes `unset-cpu-requirements` and `unset-memory-requirements`, with no stated reason.
  - `make lint` runs `$(KUBE_LINTER) lint charts/` (`Makefile:64-68`).
  - `charts/kong/values.yaml` carries `ignore-check.kube-linter.io/no-read-only-root-fs: "writable fs is required"`.
- **[actions/actions-runner-controller](https://github.com/actions/actions-runner-controller/tree/eca1a62a7fbe50bb1b21ba55fe923bde653c6f9e)** `charts/.ci/scripts/local-kube-score.sh`:
  - Pipes `helm template` into `kube-score score -` (line 5).
  - Ignores `pod-networkpolicy`, `deployment-has-poddisruptionbudget`, `deployment-has-host-podantiaffinity`, `pod-probes`, `container-image-tag` and `container-security-context`.
  - Enables `container-security-context-privileged` and `container-security-context-readonlyrootfilesystem`.
  - `.github/workflows/arc-publish-chart.yaml:58` runs the same flags with kube-score 1.10.0 (line 25).
  - `container-security-context` is not an ID in kube-score v1.20.0's `README_CHECKS.md`.
- **[cowboysysop/charts](https://github.com/cowboysysop/charts/tree/5a6a728ee77f3e35dcd519670201e7c5510a4cd2)** `checkov.yaml`:
  - `framework: helm`, `soft-fail: true`.
  - `skip-check` lists 22 IDs: `CKV_K8S_8` to `_15`, `_20` to `_23`, `_28` to `_31`, `_35`, `_37`, `_38`, `_40`, `_43`, `_49`.
- **[stakater/Reloader](https://github.com/stakater/Reloader/tree/627abc28545074cafefdcacd7c8eecb1c16845da)** `.trivyignore`:
  - Line 1: "Accepted trivy findings. Each entry says why, and expires so it is reviewed again."
  - `KSV-0041 exp:2027-06-01`, with the reason: "the ClusterRole reads Secrets cluster-wide. Reloader must watch Secrets to do its job; installs that need less set watchGlobally=false (namespace-scoped Roles)." (lines 4-6)
  - `KSV-0014 exp:2027-03-01`, with the reason: "readOnlyRootFilesystem is not on by default in the chart. Turning it on changes every install, so it is its own change." (lines 8-10)
  - The `scan-chart` Makefile target renders the chart twice (cluster-wide and namespaced) and runs `trivy config --exit-code 1 --severity HIGH,CRITICAL` on the output (`Makefile:122-128`).
  - The Makefile comment on line 120: "trivy skips a chart whose dependencies are not vendored and still exits 0."
- **[bitnami/charts](https://github.com/bitnami/charts/tree/2aac71a990b7e7c9a882bdce59855022894ac361)** `.github/workflows/ci-verify.yml`:
  - Runs `kubescape scan framework "${FRAMEWORKS}"` with `FRAMEWORKS="MITRE,NSA,SOC2,cis-v1.10.0"` on the PR chart and on `main` (lines 170-177).
  - Fails with "Kubescape score has worsened" (line 186).
  - A `skip-score` label skips the step (lines 160-165).
- **[prometheus-operator/kube-prometheus](https://github.com/prometheus-operator/kube-prometheus/tree/40d2b5f2c6a308411dd014636640018e1a45288a)** `Makefile`:
  - Runs kubeconform with `-schema-location 'default'`, a local `crdschemas/` location and `-skip CustomResourceDefinition` (line 113).
  - Runs `kubescape scan framework nsa --compliance-threshold $(KUBESCAPE_THRESHOLD)` with `--exceptions 'kubescape-exceptions.json'` (line 117), where `KUBESCAPE_THRESHOLD=1` (line 20).
  - The exceptions file exempts "Automatic mapping of service account" for six components, and "Container hostPort", "Host PID/IPC privileges" and "HostNetwork access" for node-exporter.
- **[deliveryhero/helm-charts](https://github.com/deliveryhero/helm-charts/tree/bf54f7f9ac235fd1f57c1474faeda0d7a7034bef)** `ci/helm-conftest.sh`: for each chart, deletes the dependencies and runs `helm template "${chart}" | conftest -p ci/helm-conftest-policies test -` (line 15).
- **[kubernetes/k8s.io](https://github.com/kubernetes/k8s.io/tree/7037a350800145578155c0f12e40462fee509646)** `hack/verify-conftest.sh`: runs `conftest test` with `--policy "${REPO_ROOT}/policy"` over the repository's Kubernetes YAML paths (lines 43-49).
- **[grafana/mimir](https://github.com/grafana/mimir/tree/8fc552493410f08c3b1692b92fd96ccd0dcb75d2)**:
  - `.github/workflows/helm-ci.yml` runs `make check-conftest-fmt` and `make conftest-verify`, which runs Rego unit tests over `operations/policies`.
  - The Makefile also builds "helm golden records" into `operations/helm/tests`, and its `helm-conftest-test` target runs conftest on the rendered manifests (`Makefile:704-730`).
- **[openebs/openebs](https://github.com/openebs/openebs/tree/4f34a3ead60047bbab512de810a3bf96fd205cbd)** `.github/workflows/trivy-ci.yml`: renders the chart to `charts/rendered.yaml`, then runs trivy with `scan-type: config` on that file at `severity: HIGH,CRITICAL` (lines 40-51).
- **[sourcegraph/deploy-sourcegraph-helm](https://github.com/sourcegraph/deploy-sourcegraph-helm/tree/f95e772eefba162a50eb9082424c1a46b46a5824)**:
  - `.github/workflows/checkov.yml` writes the GitHub variable `CHECKOV_SKIP_CHECKS` into `.checkov.yaml` before it runs `checkov -d ./charts` (lines 25-31). The skip list is therefore not in the repository. The scan step has `continue-on-error: true` (line 32).
  - `scripts/ci/validate-schema.sh` runs `kubeconform -verbose -summary -strict`.
- **kubeconform flags elsewhere:**
  - [argoproj/argo-cd](https://github.com/argoproj/argo-cd/tree/7f23cbb6d77d34ee1a1bc9f9e93840d1cff3eead) `Makefile:466`: `kubeconform -strict -summary -skip CustomResourceDefinition -kubernetes-version $$version`.
  - [kubeshark/kubeshark](https://github.com/kubeshark/kubeshark/tree/b79aa01afc280f4b377c36ad96527b8d063dbfb7) `Makefile:145`: `helm template … | kubeconform -strict -kubernetes-version 1.35.0 -summary`, repeated for several values fixtures.
  - [zitadel/zitadel-charts](https://github.com/zitadel/zitadel-charts/tree/0c9ca93d0a1cfc1294ee2e569e0314206de4bdda) `Makefile:27`: `kubeconform -strict -ignore-missing-schemas -summary`.
- **[kubernetes-sigs/aws-load-balancer-controller](https://github.com/kubernetes-sigs/aws-load-balancer-controller/tree/2899b71cfe8aa2a94c44a659ea45789bcae42f2b)** `.github/workflows/deprecated-api-detect.yaml`: downloads the latest Pluto release and runs `pluto detect-files -d .` (line 21).
- **[open-policy-agent/gatekeeper](https://github.com/open-policy-agent/gatekeeper/tree/134f98cab3e6adc4bb6fc4fa7bacde51e281cda0)** `.github/workflows/test-gator.yaml`: a step named `gator test` runs `make test-gator-containerized` (lines 48-49). That target runs `./test/image/gator-test.sh` in a container (`Makefile:244-246`); a separate `test-gator-verify` target runs `./bin/gator verify test/gator/verify/suite.yaml` (line 250).
- **[kubernetes/ingress-nginx](https://github.com/kubernetes/ingress-nginx/tree/dbb11b92ddb77bee9c35e462479129354c84f939)** `charts/ingress-nginx/values.yaml:756` holds this commented example: `# ignore-check.kube-linter.io/no-read-only-rootfs: "This deployment needs write access to root filesystem".`
  - kube-linter v0.8.3 has no check named `no-read-only-rootfs`; the check is `no-read-only-root-fs`.
  - Annotation matching is exact on the check name ([tools.md](tools.md#kube-linter)).

## Code-search sample

GitHub code search, run on 2026-12-13, found configurations across GitHub beyond the 174 repositories above.

- The API returns at most 100 results per page, and three pages were read per query, so at most 300 files.
- Files were read at the commit in each result. Repositories of the tool itself (for example forks named `kube-linter`) were dropped.
- Code search totals are estimates. The kube-score query reported 237 on two pages and 243 on the third.
- "Repositories" counts repositories with a match on a non-comment line of a file read. A match means:
  - for the workflow queries, a line that names the tool (for kubeconform, `kubeconform` followed by a space);
  - for the annotation queries, the annotation used as a YAML key;
  - for `ct.yaml`, a top-level `validate-maintainers:` key.
- For the Polaris annotation query, repositories of the FairwindsOps organization were also dropped.

| Query | Reported total | Files read | Repositories |
| --- | ---: | ---: | ---: |
| `filename:.kube-linter.yaml` and `filename:.kube-linter.yml` | 388 + 20 | 319 configurations | 303 |
| `"ignore-check.kube-linter.io"` | 3,464 | 200 | 73 |
| `kube-score path:.github/workflows` | 237–243 | 243 | 197 |
| `kubeconform path:.github/workflows` | 7,096 | 300 | 228 |
| `"kubeconform -strict" path:.github/workflows` | 2,764 | — | — |
| `kube-linter path:.github/workflows` | 594 | — | — |
| `chart-testing-action path:.github/workflows` | 3,424 | — | — |
| `trivy "scan-type: config" path:.github/workflows` | 2,636 | — | — |
| `checkov framework kubernetes path:.github/workflows` | 1,096 | — | — |
| `checkov framework helm path:.github/workflows` | 461 | — | — |
| `kubescape path:.github/workflows` | 600 | — | — |
| `"kyverno apply" path:.github/workflows` | 141–146 | — | — |
| `"pluto detect" path:.github/workflows` | 95 | — | — |
| `"polaris audit" path:.github/workflows` | 85 | — | — |
| `"kube-score/ignore"` | 345 | 100 | 37 |
| `"polaris.fairwinds.com" exempt` | 108 | 100 | 18 |
| `"checkov.io/skip"` | 1,256 | 100 | 22 |
| `filename:ct.yaml validate-maintainers` | 914 | 100 | 98 |

### kube-linter configurations

The 319 configurations in 303 repositories:

- **Keys:**
  - 89 set `addAllBuiltIn: true`.
  - 29 set `doNotAutoAddDefaults: true`.
  - 247 have an `exclude` list.
  - 62 have an `include` list.
  - 25 define `customChecks`.
- **Custom check templates,** counted once per repository:
  - `required-label` 6, `cel-expression` 4, `cpu-requirements` 3.
  - `latest-tag`, `memory-requirements` and `required-annotation` 2 each.
  - Ten others 1 each.
- **Concentration:** 76 of the 303 repositories belong to the `giantswarm` organization.

Most-excluded checks, counted once per repository:

| Check | Repositories excluding it (of 303) | Excluding it, without `giantswarm` (of 227) | Default check |
| --- | ---: | ---: | --- |
| `no-read-only-root-fs` | 126 | 81 | yes |
| `unset-cpu-requirements` | 102 | 63 | yes |
| `unset-memory-requirements` | 94 | 59 | yes |
| `run-as-non-root` | 90 | 60 | yes |
| `required-annotation-email` | 61 | 49 | no |
| `minimum-three-replicas` | 60 | 54 | no |
| `required-label-owner` | 59 | 47 | no |
| `no-node-affinity` | 50 | 42 | no |
| `use-namespace` | 50 | 40 | no |
| `latest-tag` | 47 | 42 | yes |
| `dnsconfig-options` | 46 | 38 | no |
| `non-isolated-pod` | 44 | 37 | no |
| `no-anti-affinity` | 38 | 29 | yes |
| `no-rolling-update-strategy` | 38 | 32 | no |
| `read-secret-from-env-var` | 25 | 22 | no |

Most-included checks, by repository:

- `run-as-non-root` 28.
- `privileged-container` and `privilege-escalation-container` 26 each.
- `latest-tag` 26.
- `no-read-only-root-fs` 22.
- `unset-memory-requirements` 21.
- `host-network` and `docker-sock` 20 each.

**Stated reasons.** 113 repositories put a comment next to at least one exclusion: 433 reasons for 56 checks. These quotes come from organization repositories, with comment markers removed:

- **`no-read-only-root-fs`:**
  - "Some components need writable root fs" ([google/syzkaller `.kube-linter.yaml:12`](https://github.com/google/syzkaller/blob/f54be6a2f87cc0d1fa7c4ecf4202cc59b78a49f2/.kube-linter.yaml)).
  - "Many infra containers legitimately need writable root" ([pytorch/ci-infra `osdc/.kube-linter.yaml:10`](https://github.com/pytorch/ci-infra/blob/73537b83df38e5fc368aca1f34e36ec1a46e6598/osdc/.kube-linter.yaml)).
  - "Required for Alloy to be able to start, otherwise the following error is thrown: Error: failed to create the remotecfg service: mkdir /tmp/alloy: read-only file system" ([giantswarm/alloy-app `.kube-linter.yaml:3-4`](https://github.com/giantswarm/alloy-app/blob/208e3f9ca379fe192119e29419d2d64d1259b6a4/.kube-linter.yaml)).
  - "Don't alert if containers don't have 'readOnlyRootFilesystem: true' SCC" ([SchweizerischeBundesbahnen/container-platform-base `.kube-linter.yaml:11`](https://github.com/SchweizerischeBundesbahnen/container-platform-base/blob/0cfb167c70050edeff53359ced42a9c411eff6dd/.kube-linter.yaml)).
- **`unset-cpu-requirements`:**
  - "Resource limits are not strictly enforced in all envs" (google/syzkaller, line 14).
  - "Karpenter handles resource-based scheduling via NodePools" (pytorch/ci-infra, line 7).
- **`unset-memory-requirements`:** "NOTE: resources should be set during installation time IF it is required." ([linode/linode-cosi-driver `helm/.kube-linter.yaml:66`](https://github.com/linode/linode-cosi-driver/blob/b115e2ef4c3ab7c2c7c12d3521f349fe457e3fd5/helm/.kube-linter.yaml)).
- **`run-as-non-root`:**
  - "syz-agent and others often run as root" (google/syzkaller, line 13).
  - "Don't alert if containers don't explicitly define 'runAsNonRoot: true' (OpenShift default)" (SchweizerischeBundesbahnen/container-platform-base, line 19).
- **`required-annotation-email` and `required-label-owner`:**
  - "NOTE: annotations are on the customer side, as we do not annotate by default." (linode/linode-cosi-driver, line 63).
  - "Project labels use app.kubernetes.io/part-of, not a bare "owner" label." ([akamai-consulting/lke-landing-zone `.kube-linter.yaml:15`](https://github.com/akamai-consulting/lke-landing-zone/blob/3b4f3f39122cf0ad4df5b1b2242753dd81eda27b/.kube-linter.yaml)).
- **`minimum-three-replicas`:** "Don't alert if Deployments only use 1 replicas" (SchweizerischeBundesbahnen/container-platform-base, line 7).
- **`use-namespace`:** "NOTE: namespace is handled by helm." (linode/linode-cosi-driver, line 67).
- **`latest-tag`:**
  - "We use :latest for many local/dev images" (google/syzkaller, line 11).
  - "The development manifests deploy the staging image by its latest tag, releases pin a version, see hack/release.sh." ([kubernetes-sigs/security-profiles-operator `.kube-linter.yaml:5-6`](https://github.com/kubernetes-sigs/security-profiles-operator/blob/23fcdb70c0c497fc42fc38815a2b115a4fbc5224/.kube-linter.yaml)).
- **`no-anti-affinity`:** "The operator spreads its replicas with topologySpreadConstraints, which this check does not know." (kubernetes-sigs/security-profiles-operator, lines 8-9).
- **`non-isolated-pod`:** "non-isolated-pod requires every workload to ship its own NetworkPolicy." (akamai-consulting/lke-landing-zone; the comment runs over lines 37-41).
- **`sorted-keys`:** "Manifests are rendered from Helm charts (template-scripts/ci/render-charts.sh), so key order follows the chart templates, not alphabetical." (akamai-consulting/lke-landing-zone, lines 10-12).

### kube-linter ignore annotations

- **Annotation keys.** In the 200 files, 73 repositories use an `ignore-check.kube-linter.io/<check>` key on a non-comment line. Keys by repository:
  - `minimum-three-replicas` 20, `no-read-only-root-fs` 15.
  - `run-as-non-root` 12, `no-readiness-probe` 12, `no-liveness-probe` 11.
  - `unset-cpu-requirements` 9, `latest-tag` 6, `dangling-service` 5, `privileged-container` 4.
- **Unknown key.** One key, `privileged`, matches no v0.8.3 check name (one repository).
- **Other mentions.** Five more repositories name the annotation on a non-comment line but not as a YAML key: in notes, READMEs, Go code, or a Helm helper template.
- **Commented-out annotations.** 33 repositories have only commented-out annotations. All 33 carry `# ignore-check.kube-linter.io/no-read-only-rootfs`, the same line as the ingress-nginx chart's commented example. kube-linter v0.8.3 has no check of that name.
- **Annotation values that state a reason:**
  - "qontract-server does not set cpu limits as it is harmful for its performance" (app-sre/qontract-server).
  - "probes not required on Job pods" (RedHatInsights/yuptoo).
  - "This deployment uses 1 pod at times for cost saving purposes" (project-koku/koku).

### kube-score flags and annotations

**`--ignore-test` in the 243 workflow files (197 repositories),** by repository:

| Check | Repositories |
| --- | ---: |
| `pod-networkpolicy` | 40 |
| `pod-probes` | 21 |
| `deployment-has-poddisruptionbudget` | 18 |
| `container-image-tag` | 18 |
| `container-image-pull-policy` | 17 |
| `deployment-has-host-podantiaffinity` | 16 |
| `container-security-context` | 16 |
| `container-security-context-user-group-id` | 11 |
| `container-resources` | 7 |
| `container-ephemeral-storage-request-and-limit` | 6 |
| `container-security-context-readonlyrootfilesystem` | 5 |

Other flags in the same files:

- `--enable-optional-test container-security-context-privileged`: 14 repositories.
- `--enable-optional-test container-security-context-readonlyrootfilesystem`: 8 repositories.
- `--ignore-container-cpu-limit`: 5 repositories.
- Output formats, counted per repository and format: `ci` 21, `json` 20, `sarif` 7, `human` 2, `junit` 1.

**`kube-score/ignore` annotations** in 37 repositories name these checks, by repository:

- `service-type` 14, `pod-networkpolicy` 9.
- `container-security-context-user-group-id` 7, `pod-probes` 7.
- `container-ephemeral-storage-request-and-limit` 6, `container-resources` 5.

### kubeconform flags

The 300 workflow files from 228 repositories. Counts are per repository:

- `-strict`: 158.
- `-summary`: 142.
- `-ignore-missing-schemas`: 77.
- `-schema-location`: 55. 43 of these point at `datreeio/CRDs-catalog`.
- `-kubernetes-version`: 38. Values, counted per occurrence: 1.29 (13), 1.31 (7), 1.30 (6), 1.36 (4), 1.33 (3), 1.27 (2), 1.28 (1), 1.34 (1).
- `-output`: 30.
- `-skip`: 20.

### Polaris, Checkov and chart-testing

- **Polaris:** 18 repositories set `polaris.fairwinds.com/<check>-exempt: "true"`. The most common checks are `runAsRootAllowed`, `tagNotSpecified`, `livenessProbeMissing`, `readinessProbeMissing`, `deploymentMissingReplicas`, `clusterrolebindingClusterAdmin` and `clusterrolebindingPodExecAttach`, 3 repositories each.
- **Checkov:** 22 repositories use `checkov.io/skip*` annotations. The most common IDs:
  - `CKV_K8S_11` "CPU limits should be set": 13.
  - `CKV_K8S_20` "Containers should not run with allowPrivilegeEscalation": 12.
  - `CKV_K8S_14` "Image Tag should be fixed - not latest or blank": 12.
  - `CKV_K8S_16` "Container should not be privileged": 6.
  - The quoted names are Checkov's own check names at 3.4.14.
- **chart-testing:** of the 100 `ct.yaml` files that mention `validate-maintainers`, 92 set it to `false` and 8 to `true`. The default is `true` ([tools.md](tools.md#chart-testing-ct)).

## Per-repository table

Legend: see [Detection](#detection). "Stars" is the star count on 2026-12-13. "ct config" means a chart-testing configuration file is present.

### Chart repository (52)

| Repository | Stars | Charts (schema) | Lint, validate, test | Publish, sign | ct config | Rendered check | Digest | Resources | Probes | securityContext |
| --- | ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [bitnami/charts](https://github.com/bitnami/charts/tree/2aac71a990b7e7c9a882bdce59855022894ac361) | 10,446 | 115 (20) | helm lint, kubescape | — | — | — | field | {} | L R | NR RO PE CAP SC |
| [prometheus-community/helm-charts](https://github.com/prometheus-community/helm-charts/tree/ec1e39297e63d8e5afb7b470523c772a16804ac5) | 6,245 | 44 (7) | ct, helm-unittest, kind, super-linter/MegaLinter, schema generator | chart-releaser | yes | — | field | L R {} | L R | NR RO PE CAP SC |
| [argoproj/argo-helm](https://github.com/argoproj/argo-helm/tree/b4e4387cc72b557e4814cb264b3c7eeda64823d2) | 2,403 | 6 (0) | helm template, ct, kind, helm-docs | chart-releaser, ah lint | yes | — | — | {} | L R | NR RO PE CAP SC |
| [grafana/helm-charts](https://github.com/grafana/helm-charts/tree/29fb9c2a883bea6526684fdc1a3bb7e385fba790) | 2,016 | 14 (0) | ct, kind, super-linter/MegaLinter, helm-docs | chart-releaser | yes | — | — | L R {} | L R | NR RO PE CAP |
| [elastic/helm-charts (archived)](https://github.com/elastic/helm-charts/tree/2fd64d0af65f14df7aa01da591919460dabac4b3) | 1,908 | 6 (0) | helm lint (m), helm template (m) | — | — | — | — | L R | L R | NR CAP |
| [goharbor/harbor-helm](https://github.com/goharbor/harbor-helm/tree/9f4c8d33cb5dc53459d60de6f6f14d2606a93fc9) | 1,543 | 1 (0) | helm lint, helm template, helm-unittest, kind, trivy | — | — | — | — | L R | L R | NR PE CAP SC |
| [traefik/traefik-helm-chart](https://github.com/traefik/traefik-helm-chart/tree/70f11ba5fcf151b0c6d2b5d3ce8d40b28b268203) | 1,434 | 2 (2) | helm template, ct (m), helm-unittest, kind, schema generator, helm-docs (m) | chart-releaser | — | — | field | {} | L R | NR RO PE CAP SC |
| [sentry-kubernetes/charts](https://github.com/sentry-kubernetes/charts/tree/427545e1c327a0fc55d5fe70c5fefe611aa4b3c7) | 1,390 | 3 (0) | helm lint, ct, kind | — | — | — | — | L R {} | L R | NR RO PE CAP |
| [aws/eks-charts](https://github.com/aws/eks-charts/tree/dab4b288be2f0800524d88dadf961a1c7048f59d) | 1,312 | 16 (0) | helm lint (m), helm template (m), kubeval (m) | — | — | yes | — | L R | L R | NR RO |
| [hashicorp/vault-helm](https://github.com/hashicorp/vault-helm/tree/8b0e2d168de41601e23add314139627875bed9d5) | 1,264 | 1 (1) | kind, schema generator (m) | — | — | — | — | {} | L R | NR RO PE CAP |
| [bjw-s-labs/helm-charts](https://github.com/bjw-s-labs/helm-charts/tree/3b5a2085ddc987b8387c6be2fa4109e2c9916cbf) | 1,104 | 4 (3) | schema generator | cosign | yes | — | — | {} | — | — |
| [grafana/k8s-monitoring-helm](https://github.com/grafana/k8s-monitoring-helm/tree/40bf2ef1e661205a3433cc26252095eb34d6acc7) | 709 | 2 (1) | helm lint (m), ct, helm-unittest (m), kind, yamllint, schema generator (m) | cosign | — | — | field | {} | — | NR RO PE CAP SC |
| [kubecost/kubecost](https://github.com/kubecost/kubecost/tree/be824e4197ebffcdc37ff11b2358822a906f4f7c) | 682 | 1 (0) | helm lint, helm template, ct, helm-unittest, kind, kubeconform | — | — | yes | — | L R {} | L R | NR RO PE CAP SC |
| [jenkinsci/helm-charts](https://github.com/jenkinsci/helm-charts/tree/a74d84f61dd8943524aede76758810fa273e6937) | 662 | 1 (0) | ct, helm-unittest, kind, super-linter/MegaLinter, helm-docs | chart-releaser | yes | — | — | L R {} | L R | NR RO PE CAP SC |
| [cloudnative-pg/charts](https://github.com/cloudnative-pg/charts/tree/39b3484e311a778db40fbebecfd0017c553fc3e2) | 648 | 3 (3) | ct, kind, schema generator (m), helm-docs (m) | chart-releaser, cosign | — | — | — | {} | L R | NR RO PE CAP SC |
| [open-telemetry/opentelemetry-helm-charts](https://github.com/open-telemetry/opentelemetry-helm-charts/tree/995b51a7a9bd50a2dbb21cb245e3ce06c3343276) | 584 | 6 (6) | helm lint, helm template (m), ct, helm-unittest, kind, helm-docs | chart-releaser | yes | — | field | L R {} | L R | NR RO PE CAP SC |
| [temporalio/helm-charts](https://github.com/temporalio/helm-charts/tree/a8fa6ba5f7f6ad4f652c15f0c0f965a854ab1434) | 578 | 2 (0) | ct, helm-unittest, kind | chart-releaser | — | — | — | {} | L R | — |
| [VictoriaMetrics/helm-charts](https://github.com/VictoriaMetrics/helm-charts/tree/22bb4d285c39bc826be0973867be0e4108f1d0ad) | 577 | 25 (0) | ct (m), helm-unittest (m), kind, helm-docs (m) | chart-releaser, cosign | yes | — | — | {} | L R | NR RO PE CAP |
| [deliveryhero/helm-charts](https://github.com/deliveryhero/helm-charts/tree/bf54f7f9ac235fd1f57c1474faeda0d7a7034bef) | 567 | 53 (1) | helm lint, helm template (m), ct, kind, conftest, helm-docs | ah lint | yes | yes | — | L R {} | L R | NR RO PE |
| [nextcloud/helm](https://github.com/nextcloud/helm/tree/3d92e1448018dbbc3f6a295c7458b1dc082b7857) | 542 | 1 (0) | ct, kind | chart-releaser | yes | — | — | {} | L R | NR |
| [fluent/helm-charts](https://github.com/fluent/helm-charts/tree/8d6d4608d6cd1083916096bb99aefa4ed774e80c) | 473 | 8 (0) | kubeconform | — | yes | — | field | L R {} | L R | NR RO PE CAP SC |
| [DataDog/helm-charts](https://github.com/DataDog/helm-charts/tree/16bf54bba354b42fa72696cc8ca37235eb332b85) | 421 | 10 (3) | helm lint, ct, kind, kubeconform, helm-docs | chart-releaser | yes | — | field | L R {} | L R | NR RO PE CAP SC |
| [jaegertracing/helm-charts](https://github.com/jaegertracing/helm-charts/tree/f448f288d9813b58197584ab232938efe6701bd0) | 318 | 1 (0) | ct, kind | chart-releaser | yes | — | field | {} | L R | — |
| [vmware-tanzu/helm-charts](https://github.com/vmware-tanzu/helm-charts/tree/cd8980cd6dbf002d63b1da6860cd8813a3764dbb) | 317 | 1 (1) | ct, kind, kubectl --dry-run | chart-releaser | yes | — | — | {} | L R | — |
| [Kong/charts](https://github.com/Kong/charts/tree/e66d82df310a433adb60f7d5bf8acbdba8126572) | 304 | 5 (0) | ct, kube-linter (m), kustomize build (m) | chart-releaser | yes | — | field | L R {} | L R | NR RO PE CAP SC |
| [SonarSource/helm-chart-sonarqube](https://github.com/SonarSource/helm-chart-sonarqube/tree/466af10a9e1c1f237eab8304a44ad91c2814ad53) | 300 | 3 (2) | helm template, ct, kind, kubeconform, kubectl --dry-run, yamllint | ah lint | yes | yes | pinned | L R {} | L R | NR RO PE CAP SC |
| [falcosecurity/charts](https://github.com/falcosecurity/charts/tree/a7d05bb9cb839349f5b830f6c2919ae309104579) | 299 | 7 (0) | ct, kind, helm-docs | chart-releaser, cosign | yes | — | field | L R {} | L R | NR RO PE CAP SC |
| [open-webui/helm-charts](https://github.com/open-webui/helm-charts/tree/a6b8ba967cad764e6be783b07f1f45c2f515b066) | 297 | 3 (0) | helm lint, helm template, kind, helm-docs | chart-releaser | — | — | — | L R {} | L R | — |
| [langfuse/langfuse-k8s](https://github.com/langfuse/langfuse-k8s/tree/055518f41a4ee138a9ee8ee26b427ee02112860b) | 291 | 1 (0) | helm lint, helm-unittest, helm-docs | chart-releaser | — | — | — | L R {} | L R | SC |
| [oauth2-proxy/manifests](https://github.com/oauth2-proxy/manifests/tree/8c3f76ca9d87349a2b90084dd28723de9afddf0d) | 267 | 1 (0) | ct, kind | chart-releaser, cosign | yes | — | — | {} | L R | NR RO PE CAP SC |
| [apache/pulsar-helm-chart](https://github.com/apache/pulsar-helm-chart/tree/952ad5ea515c9aa25c4da25e70376d85009405c7) | 242 | 1 (0) | helm template, ct, kind (m), kubeconform, kustomize build (m), yamllint | chart-releaser (m) | — | yes | — | L R | L R | PE |
| [kedacore/charts](https://github.com/kedacore/charts/tree/ba591aed2e891a2ee107b1761ce36077149ae711) | 228 | 3 (1) | helm lint, helm template, kind | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [haproxytech/helm-charts](https://github.com/haproxytech/helm-charts/tree/8a88201e22794287a0049bac834ae882bb6fafe9) | 212 | 3 (0) | helm lint, ct, kind | chart-releaser | yes | — | — | L R {} | L R | NR PE CAP SC |
| [opensearch-project/helm-charts](https://github.com/opensearch-project/helm-charts/tree/f14747d2be7693f23bf1bc215f2d15d29875d5e8) | 211 | 3 (0) | ct, kind | — | yes | — | — | L R {} | L R | NR CAP |
| [backstage/charts](https://github.com/backstage/charts/tree/d7bcccce27493532b6cadb9fc8d745f4364d0d40) | 208 | 1 (1) | ct, helm-unittest, kind, helm-docs | chart-releaser, cosign | yes | — | field | {} | L R | — |
| [mattermost/mattermost-helm](https://github.com/mattermost/mattermost-helm/tree/d80a96729e11ddb34e9589f289e52ef475d920e9) | 202 | 9 (0) | ct (m) | chart-releaser (m) | yes | — | pinned | R {} | L R | — |
| [gabe565/charts](https://github.com/gabe565/charts/tree/7849a42525f2d505d8b315ec836f01f9b96bca0a) | 191 | 38 (0) | helm-docs | chart-releaser, ah lint | — | — | — | — | — | NR RO |
| [percona/percona-helm-charts](https://github.com/percona/percona-helm-charts/tree/a281dd97efe291592d18321d680b08a65a1a3490) | 167 | 14 (0) | helm lint, helm template, ct, helm-unittest, kind | chart-releaser | yes | — | — | L R {} | L R | NR RO PE CAP SC |
| [FairwindsOps/charts](https://github.com/FairwindsOps/charts/tree/ec4abf4b0cf094e61ccd9f5fbf8acf75808c6fe8) | 155 | 36 (1) | ct, kind (m), helm-docs | — | yes | — | — | L R | L R | NR RO PE CAP |
| [cowboysysop/charts](https://github.com/cowboysysop/charts/tree/5a6a728ee77f3e35dcd519670201e7c5510a4cd2) | 154 | 28 (4) | ct, kind, checkov | chart-releaser | yes | — | — | {} | L R | — |
| [PrefectHQ/prefect-helm](https://github.com/PrefectHQ/prefect-helm/tree/db2c6c57c030376e12311acc41df2d1a4bedb27d) | 153 | 3 (3) | ct, helm-unittest, kind, yamllint, helm-docs | — | — | — | — | L R {} | L R | NR RO PE SC |
| [cloudflare/helm-charts](https://github.com/cloudflare/helm-charts/tree/76f20fe9ca41d8c40fb138635cf23e545df8d45b) | 143 | 2 (0) | — | chart-releaser | — | — | — | {} | L | NR RO PE CAP |
| [mongodb/helm-charts](https://github.com/mongodb/helm-charts/tree/fe8acd0b8582bf32523ac4901d8e60f4dffc124a) | 138 | 12 (0) | ct, kubeconform | chart-releaser | yes | — | — | L R | L R | NR PE |
| [opencost/opencost-helm-chart](https://github.com/opencost/opencost-helm-chart/tree/f28311fce142e5f84f2efbb0f710d277cfa20d52) | 111 | 2 (0) | ct, helm-unittest, kind, helm-docs | chart-releaser, cosign | yes | — | pinned | L R {} | L R | NR RO PE CAP SC |
| [newrelic/helm-charts](https://github.com/newrelic/helm-charts/tree/a6968be45938b09ea244d1025798b68e0c1ed589) | 110 | 19 (0) | helm lint, helm template (m), ct, helm-unittest, trivy, helm-docs (m) | chart-releaser | yes | — | — | L R {} | L | RO PE CAP |
| [authelia/chartrepo](https://github.com/authelia/chartrepo/tree/efcd5f4d04e41edb1b00e0554668d987aedec19b) | 109 | 1 (1) | yamllint, schema generator (m), helm-docs (m) | — | yes | — | — | — | L R | — |
| [cockroachdb/helm-charts](https://github.com/cockroachdb/helm-charts/tree/43f4f0c19957faba74e145bf7d29167d2c90118f) | 104 | 8 (2) | helm lint (m), helm template (m), ct (m) | — | yes | — | — | L R {} | L R | NR RO PE CAP SC |
| [kiali/helm-charts](https://github.com/kiali/helm-charts/tree/6c9d70ec260e6bedad688630b231363399fff362) | 74 | 2 (0) | helm template (m), ct (m), kind, kubectl --dry-run (m) | — | — | — | field | L R | L R | NR RO PE CAP SC |
| [dexidp/helm-charts](https://github.com/dexidp/helm-charts/tree/bafe9258e234a59b048b0bddfd78b5b7e5619c40) | 69 | 1 (0) | ct, kind, helm-docs (m) | chart-releaser | yes | — | field | {} | L R | — |
| [bitwarden/helm-charts](https://github.com/bitwarden/helm-charts/tree/4ca932a701adf71edf4923c6f9d7964986de9d46) | 62 | 2 (2) | helm template, ct, helm-unittest, kind, schema generator | — | — | — | — | L R | L R | NR PE CAP SC |
| [pascaliske/helm-charts](https://github.com/pascaliske/helm-charts/tree/561397aa145b42b697d63c22a1a51e047f2a89aa) | 50 | 23 (0) | ct, kind | chart-releaser | yes | — | — | {} | — | NR RO |
| [kubescape/helm-charts](https://github.com/kubescape/helm-charts/tree/fc5eb69ca3d5309f1037ec8aba1ebe605352b421) | 42 | 3 (0) | helm-unittest, kind, kubescape, trivy | chart-releaser | — | — | — | L R {} | L R | NR RO PE CAP SC |

### Project (94)

| Repository | Stars | Charts (schema) | Lint, validate, test | Publish, sign | ct config | Rendered check | Digest | Resources | Probes | securityContext |
| --- | ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [apache/superset](https://github.com/apache/superset/tree/bb00c0fd504434238c5b3f78bfb6fe6615bb505e) | 75,911 | 1 (1) | ct, helm-unittest, helm-docs | chart-releaser | — | — | — | L R {} | L R | — |
| [apache/airflow](https://github.com/apache/airflow/tree/b94e1109e9d0e0e6ded2b90063bdf68cef3718d2) | 47,917 | 1 (1) | helm lint (m), helm template, kubeconform, yamllint, schema generator | — | — | — | field | {} | L R | PE CAP |
| [istio/istio](https://github.com/istio/istio/tree/3e161262d2d2b2ed960ebe0cdc6821e8c0b8af15) | 38,587 | 10 (1) | helm lint (m), yamllint (m) | — | — | — | — | L R | R | NR RO PE CAP |
| [grafana/loki](https://github.com/grafana/loki/tree/5e75c5df94590a76c33a282cc2930fd051741c51) | 29,656 | 1 (1) | helm template, ct, kind | — | yes | — | field | R {} | L R | NR RO PE CAP SC |
| [mlflow/mlflow](https://github.com/mlflow/mlflow/tree/f193b15c73ccc4aadf2e62711e90e38d8fad2a4a) | 29,218 | 1 (0) | helm lint, helm template, kind, conftest (on GitHub workflow files) | — | — | — | — | L R {} | L R | NR RO PE CAP SC |
| [dapr/dapr](https://github.com/dapr/dapr/tree/5d28ef822fca8c2d104d0ee33d8b64c0c4c47bb4) | 26,246 | 1 (0) | kind, kubectl --dry-run | — | — | — | — | — | — | — |
| [cilium/cilium](https://github.com/cilium/cilium/tree/debef23da7ba53694c46bad6080a589314c55e82) | 26,008 | 1 (1) | helm template, kind, kubectl --dry-run, helm-docs (m) | cosign | — | — | pinned | L R {} | L R | NR RO PE CAP SC |
| [argoproj/argo-cd](https://github.com/argoproj/argo-cd/tree/7f23cbb6d77d34ee1a1bc9f9e93840d1cff3eead) | 24,812 | 2 (0) | kubeconform, kustomize build (m) | cosign | — | yes | — | — | L R | NR RO PE CAP SC |
| [kubernetes/ingress-nginx (archived)](https://github.com/kubernetes/ingress-nginx/tree/dbb11b92ddb77bee9c35e462479129354c84f939) | 19,417 | 1 (0) | helm template (m), ct, helm-unittest, kind, trivy, helm-docs | chart-releaser, ah lint | — | — | pinned | L R {} | L R | NR RO PE CAP SC |
| [argoproj/argo-workflows](https://github.com/argoproj/argo-workflows/tree/84d494489c5124e3a72f721d9cbffad908525169) | 17,155 | 0 | kubectl --dry-run (m), kustomize build (m) | cosign | — | yes | pinned | — | L R | NR RO PE CAP SC |
| [dagster-io/dagster](https://github.com/dagster-io/dagster/tree/d30dd5014e1804363f22e5971ae42558c15bc369) | 16,545 | 2 (2) | — | — | — | — | — | {} | L R | — |
| [kubernetes-retired/dashboard (archived)](https://github.com/kubernetes-retired/dashboard/tree/0ba796d9b85f7070dbd4a5c88354fc79f88763bb) | 15,402 | 1 (0) | ct, kind | chart-releaser | — | — | — | L R | L | NR RO PE CAP SC |
| [cert-manager/cert-manager](https://github.com/cert-manager/cert-manager/tree/81a4be03153ef9f5dd391b19f0c3da59e87d961a) | 14,208 | 3 (1) | ct (m), helm-unittest (m), trivy (m), schema generator (m), helm-docs (m) | cosign (m) | — | — | — | L R {} | L R | NR RO PE CAP SC |
| [rook/rook](https://github.com/rook/rook/tree/0ceb8845c74cf54ca881cb99f9c5104ed053ba03) | 13,735 | 3 (0) | helm lint (m), ct (m), helm-unittest, kind, yamllint (m), helm-docs (m) | cosign | — | — | — | L R | L | NR CAP |
| [crossplane/crossplane](https://github.com/crossplane/crossplane/tree/9212a89bbc5b41eaf42427b8fae73ba61081a68d) | 12,318 | 1 (0) | — | — | — | — | — | L R | L R | RO PE |
| [kubeshark/kubeshark](https://github.com/kubeshark/kubeshark/tree/b79aa01afc280f4b377c36ad96527b8d063dbfb7) | 12,177 | 1 (0) | helm lint, helm template, helm-unittest, kubeconform | chart-releaser | — | yes | — | L R | L R | — |
| [linkerd/linkerd2](https://github.com/linkerd/linkerd2/tree/106cccd03328acd010056751d1854b2598002097) | 11,562 | 8 (0) | helm-docs | cosign | — | — | — | {} | L R | NR RO PE CAP SC |
| [loft-sh/vcluster](https://github.com/loft-sh/vcluster/tree/8c7471de7affe19b75e92ff0f6eb32d7ce8a02f1) | 11,441 | 1 (1) | helm-unittest | — | — | — | — | L R | L R | PE |
| [kedacore/keda](https://github.com/kedacore/keda/tree/86e92828b5537a06bfddc8dd0807b28c27e58e2a) | 10,774 | 0 | kind, trivy | cosign | — | — | — | L R | L R | NR RO PE CAP SC |
| [stakater/Reloader](https://github.com/stakater/Reloader/tree/627abc28545074cafefdcacd7c8eecb1c16845da) | 10,630 | 1 (1) | helm lint, helm template (m), helm-unittest, kind, trivy config (m), kustomize build (m) | cosign | — | yes | — | L R {} | L R | NR SC |
| [velero-io/velero](https://github.com/velero-io/velero/tree/1e0222c7d9ff4e8e9bc7aa7640533a7613b370a7) | 10,410 | 0 | kind, trivy | — | — | — | — | L R | — | — |
| [prometheus-operator/prometheus-operator](https://github.com/prometheus-operator/prometheus-operator/tree/516da9bda1bbab57ad68ae30148416a9513f1691) | 10,003 | 0 | kind | cosign | — | — | — | — | — | — |
| [openebs/openebs](https://github.com/openebs/openebs/tree/4f34a3ead60047bbab512de810a3bf96fd205cbd) | 9,859 | 2 (0) | helm template, ct, kind, trivy config, helm-docs | chart-releaser | yes | yes | — | — | — | — |
| [cloudnative-pg/cloudnative-pg](https://github.com/cloudnative-pg/cloudnative-pg/tree/efaaacca9e2345c00f42749bb42eefdfb56aaa13) | 9,738 | 0 | kind | cosign | — | — | — | L R | L R | NR RO PE CAP SC |
| [falcosecurity/falco](https://github.com/falcosecurity/falco/tree/7b0da58d853ca24d1a0284d18ec8e5941dc76710) | 9,686 | 1 (0) | ct, kind, helm-docs | cosign | yes | — | — | L R {} | L R | — |
| [kubernetes-sigs/kubebuilder](https://github.com/kubernetes-sigs/kubebuilder/tree/2aaeb2bb78ca0f0c5f65fd95d595d2a1d908daf3) | 9,391 | 0 | helm lint, kind, kube-linter (m), yamllint (m) | — | — | — | n/s | n/s | n/s | n/s |
| [bitnami/sealed-secrets](https://github.com/bitnami/sealed-secrets/tree/53625dfe02d8e807122f08f53fd6d9ee774b131b) | 9,381 | 1 (0) | helm template | chart-releaser, cosign | — | — | — | — | L R | NR RO PE CAP SC |
| [kubernetes-sigs/external-dns](https://github.com/kubernetes-sigs/external-dns/tree/0bf4c53eb8ee832770411273ad95b1ee4bba2b10) | 9,185 | 1 (1) | helm lint (m), helm template (m), ct, helm-unittest, kind, kustomize build (m), schema generator, helm-docs | chart-releaser, ah lint | — | — | — | {} | L R | NR RO PE CAP SC |
| [tektoncd/pipeline](https://github.com/tektoncd/pipeline/tree/5dcfe84669e30b5bf3f73b2bf969077b065ab244) | 9,127 | 0 | kind (m), kustomize build, yamllint | — | — | — | pinned | L R | L R | NR RO PE CAP SC |
| [kubernetes/autoscaler](https://github.com/kubernetes/autoscaler/tree/a79fdcf38d45b92e124357730b412355847b1cc8) | 9,019 | 2 (0) | ct, helm-unittest, kind, trivy, helm-docs | chart-releaser | — | — | — | L R {} | L R | NR RO PE CAP SC |
| [fluxcd/flux2](https://github.com/fluxcd/flux2/tree/6aedc27d4ce7a3966234b8b9be194245ce41103f) | 8,797 | 0 | kind, kustomize build | cosign | — | — | — | — | — | — |
| [kyverno/kyverno](https://github.com/kyverno/kyverno/tree/0a3088169761dc324b6885344dd20c925ac9d7d9) | 8,442 | 2 (0) | helm lint, helm template (m), ct, kind, trivy, kyverno CLI, helm-docs (m) | cosign, ah lint | — | — | — | L R | L R | NR RO PE CAP SC |
| [metallb/metallb](https://github.com/metallb/metallb/tree/3db6aab926c976e64c9c091787ab887d5a78eae4) | 8,434 | 1 (1) | ct, helm-docs | chart-releaser, cosign | yes | — | — | {} | L R | NR RO PE |
| [longhorn/longhorn](https://github.com/longhorn/longhorn/tree/0d80af92743c1023431458134c3f8caa8cc5bad5) | 8,109 | 1 (0) | helm template (m), yamllint, helm-docs (m) | — | — | — | — | — | L R | — |
| [chaos-mesh/chaos-mesh](https://github.com/chaos-mesh/chaos-mesh/tree/7cd8c452109b252dba31a377d9090a368befa7c0) | 8,014 | 1 (1) | helm lint (m), helm template (m), kustomize build (m), schema generator (m) | cosign | — | — | — | L R {} | L R | RO PE |
| [prometheus-operator/kube-prometheus](https://github.com/prometheus-operator/kube-prometheus/tree/40d2b5f2c6a308411dd014636640018e1a45288a) | 7,767 | 0 | kind, kubeconform (m), kubescape (m) | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [kubernetes-sigs/headlamp](https://github.com/kubernetes-sigs/headlamp/tree/1905becbccc1d5f93fe95a5df51e45d3cd51900b) | 7,761 | 1 (1) | ct, kind, kubectl --dry-run | chart-releaser, cosign | yes | — | — | {} | L R | NR RO |
| [aws/karpenter-provider-aws](https://github.com/aws/karpenter-provider-aws/tree/0d26bcdd78222a419ae64f637ecc016f4258ed17) | 7,741 | 2 (0) | helm-docs (m) | cosign (m) | — | — | pinned | {} | L R | NR RO PE CAP SC |
| [projectcalico/calico](https://github.com/projectcalico/calico/tree/194474357c0e68fbf85644a2b0f261ee66f990f3) | 7,450 | 4 (0) | yamllint | — | — | — | — | {} | L R | — |
| [kubevirt/kubevirt](https://github.com/kubevirt/kubevirt/tree/ff298f8764e85564f7d21ea5eb452cda44225249) | 7,299 | 0 | — | — | — | — | — | L R | — | — |
| [external-secrets/external-secrets](https://github.com/external-secrets/external-secrets/tree/117a4162f9a622536094e27e6fe5e616c324184d) | 6,999 | 1 (1) | helm template (m), ct, helm-unittest (m), kind, trivy, schema generator (m), helm-docs (m) | chart-releaser, cosign | yes | — | — | {} | L R | NR RO PE CAP SC |
| [kubernetes-sigs/metrics-server](https://github.com/kubernetes-sigs/metrics-server/tree/0dab6e951a8b9a694e3755cf319b59f12f58b745) | 6,811 | 1 (0) | ct, kind, kustomize build (m) | chart-releaser, ah lint | — | — | — | L R | L R | NR RO PE CAP SC |
| [actions/actions-runner-controller](https://github.com/actions/actions-runner-controller/tree/eca1a62a7fbe50bb1b21ba55fe923bde653c6f9e) | 6,712 | 5 (1) | helm template, ct, helm-unittest, kind, kube-score, kustomize build (m) | chart-releaser | yes | yes | — | L R {} | L R | — |
| [kserve/kserve](https://github.com/kserve/kserve/tree/3fe2d16592cd72a5f4db2905b5fbf1e95b821822) | 6,316 | 10 (1) | helm lint (m), helm template (m), kustomize build (m), helm-docs | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [kubernetes/kube-state-metrics](https://github.com/kubernetes/kube-state-metrics/tree/4bd2e6e98281fe2b9601e76bd94601a46a303469) | 6,253 | 0 | — | — | — | — | — | — | — | — |
| [knative/serving](https://github.com/knative/serving/tree/2d1171e636583644dbc1fa1bc0a0ba7d9d723dd1) | 6,137 | 0 | — | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [strimzi/strimzi-kafka-operator](https://github.com/strimzi/strimzi-kafka-operator/tree/72b7bf104ac1cfbf14b89c6d437bf63314bb1951) | 5,997 | 2 (0) | helm-unittest (m) | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [grafana/tempo](https://github.com/grafana/tempo/tree/2f850d1ed8538de93a2db5bf4fe7282dd6b6e5f8) | 5,623 | 0 | — | cosign | — | — | — | L R | R | — |
| [kubernetes-sigs/descheduler](https://github.com/kubernetes-sigs/descheduler/tree/52c9378b294870e735d255d4cbac4c1873182c2e) | 5,600 | 1 (0) | helm lint (m), ct, helm-unittest, kind, trivy | chart-releaser | yes | — | — | L R | L | NR RO PE CAP |
| [fluxcd/flagger](https://github.com/fluxcd/flagger/tree/69b129fb43882591078454ecdb56765e4c149545) | 5,443 | 4 (0) | kind | cosign | — | — | — | L R {} | L R | RO |
| [grafana/mimir](https://github.com/grafana/mimir/tree/8fc552493410f08c3b1692b92fd96ccd0dcb75d2) | 5,309 | 1 (0) | kind, conftest, helm-docs (m) | — | yes | — | pinned | L R {} | L R | NR RO PE CAP SC |
| [zalando/postgres-operator](https://github.com/zalando/postgres-operator/tree/71468a022e27cc8a0b62466115a4d37f78ab823b) | 5,276 | 2 (0) | — | — | — | — | — | L R | L R | NR RO PE |
| [nginx/kubernetes-ingress](https://github.com/nginx/kubernetes-ingress/tree/5159f84a8ad55b9b042d75da0cb4bbe3a0e7554f) | 5,120 | 1 (1) | helm lint, kind, kustomize build (m), yamllint, schema generator | cosign | — | — | — | R {} | R | NR RO PE CAP SC |
| [emissary-ingress/emissary](https://github.com/emissary-ingress/emissary/tree/1d2efd69cfa1e0996ba3bb82cbc83c0d6999bc32) | 4,529 | 2 (0) | trivy | — | yes | — | — | L R {} | L R | PE |
| [kubernetes-sigs/cluster-api](https://github.com/kubernetes-sigs/cluster-api/tree/12912d1e072dbe7197eb585ecf1308189e893988) | 4,493 | 0 | trivy | — | — | — | — | — | L R | NR PE CAP SC |
| [kubernetes-sigs/aws-load-balancer-controller](https://github.com/kubernetes-sigs/aws-load-balancer-controller/tree/2899b71cfe8aa2a94c44a659ea45789bcae42f2b) | 4,349 | 1 (0) | pluto | — | — | — | — | L R {} | L R | NR RO PE |
| [open-policy-agent/gatekeeper](https://github.com/open-policy-agent/gatekeeper/tree/134f98cab3e6adc4bb6fc4fa7bacde51e281cda0) | 4,309 | 3 (0) | helm lint, helm template, kind, trivy, gator | — | — | — | — | L R {} | L R | NR RO PE CAP SC |
| [kumahq/kuma](https://github.com/kumahq/kuma/tree/99d8b270067b5464cf8543777d05645d0e88558b) | 4,025 | 1 (0) | kube-linter, helm-docs (m) | — | — | — | pinned | L R | L R | NR RO PE CAP SC |
| [projectcontour/contour](https://github.com/projectcontour/contour/tree/33ed744ca805265a65760e145ec158bd40f92187) | 3,977 | 0 | trivy, yamllint | — | — | — | n/s | n/s | n/s | n/s |
| [NVIDIA/k8s-device-plugin](https://github.com/NVIDIA/k8s-device-plugin/tree/e7b363ce3bbba7d6950ecebb4e0f61900a6dd38f) | 3,941 | 1 (1) | helm lint (m), schema generator | — | — | — | — | {} | — | PE CAP |
| [argoproj/argo-rollouts](https://github.com/argoproj/argo-rollouts/tree/6ed0041767fd22d9e3e12dd1848a5d4915c5dadc) | 3,649 | 0 | trivy (m), kustomize build (m) | cosign | — | — | — | — | L R | NR RO PE CAP SC |
| [kubernetes-sigs/kueue](https://github.com/kubernetes-sigs/kueue/tree/37b60a419bd5ea54910530dc4619ca02121f7b75) | 3,265 | 3 (2) | helm-unittest (m), helm-docs (m) | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [kubernetes-sigs/kwok](https://github.com/kubernetes-sigs/kwok/tree/8f3901d9b51bcab6abdfe10d4d713a030f60831e) | 3,243 | 4 (0) | ct, helm-unittest (m), kind, kustomize build (m), yamllint (m), helm-docs (m) | ah lint | — | — | field | {} | L R | — |
| [envoyproxy/gateway](https://github.com/envoyproxy/gateway/tree/c90c36b65b162cc9fa6b419b431106446946dc4b) | 3,214 | 3 (0) | helm lint (m), helm template (m), trivy, kubectl --dry-run (m), kustomize build (m), yamllint (m), helm-docs (m) | cosign | — | yes | — | — | L R | — |
| [kubeflow/spark-operator](https://github.com/kubeflow/spark-operator/tree/ded3f8ee2b74649e58600ec5cbd284693988ba14) | 3,164 | 1 (0) | ct, helm-unittest, kustomize build, helm-docs | — | — | — | — | L R {} | L R | NR RO PE CAP SC |
| [kubernetes-sigs/gateway-api](https://github.com/kubernetes-sigs/gateway-api/tree/47ac29f17b503821ae42a9271341e2d4dd3a2aac) | 3,087 | 0 | kustomize build (m), yamllint (m) | — | — | — | — | — | — | — |
| [NVIDIA/gpu-operator](https://github.com/NVIDIA/gpu-operator/tree/8b81defb9d7d92761c2dc55dda10c9aed7f12171) | 3,009 | 2 (1) | helm lint, helm template | — | — | — | pinned | L R {} | L R | NR RO PE CAP SC |
| [elastic/cloud-on-k8s](https://github.com/elastic/cloud-on-k8s/tree/3f83654618f7a6a62677de56393318e9fac268b6) | 2,855 | 13 (0) | kustomize build (m) | — | — | — | field | L R | L R | NR RO PE CAP SC |
| [kuberay-project/kuberay](https://github.com/kuberay-project/kuberay/tree/bc543fd9a6235f7d5a19db3cdafaacb8c19ccb57) | 2,795 | 3 (0) | helm template (m), ct, helm-unittest, kind, kubeconform, helm-docs | — | — | yes | — | L R | L R | NR RO PE CAP SC |
| [spiffe/spire](https://github.com/spiffe/spire/tree/d10326659eb6d795d4f73b91e5ff4b56d57e4d72) | 2,666 | 0 | — | cosign | — | — | n/s | n/s | n/s | n/s |
| [Altinity/clickhouse-operator](https://github.com/Altinity/clickhouse-operator/tree/9048b9576679c857613b57621874a7fa5874b2c7) | 2,590 | 1 (1) | helm-docs | chart-releaser, cosign | — | — | — | L R {} | L R | NR PE CAP SC |
| [kubeovn/kube-ovn](https://github.com/kubeovn/kube-ovn/tree/c71dcb0060dec1940138442b8174c58c03713539) | 2,428 | 2 (0) | ct, kind, trivy | chart-releaser | yes | — | — | L R | L R | NR PE CAP SC |
| [openfaas/faas-netes](https://github.com/openfaas/faas-netes/tree/4d9a953178da54752bc14c4bca2a4793c49aa013) | 2,172 | 13 (0) | helm lint, kubeconform, kubeval | — | — | — | — | L R | L R | — |
| [aquasecurity/trivy-operator](https://github.com/aquasecurity/trivy-operator/tree/afd392c9a699385c68e0956db439d96f09a4f8f2) | 2,041 | 1 (0) | helm template (m), ct, kind, trivy, yamllint | cosign | — | — | — | L R {} | L R | NR RO PE CAP |
| [open-telemetry/opentelemetry-operator](https://github.com/open-telemetry/opentelemetry-operator/tree/316b75c4a094eb49d52f356d477e11c6cb877d49) | 1,780 | 0 | — | cosign | — | — | — | R | L R | — |
| [jupyterhub/zero-to-jupyterhub-k8s](https://github.com/jupyterhub/zero-to-jupyterhub-k8s/tree/41a3a3d952f1c7f5d1d31ddd3c7ce180bc51d499) | 1,729 | 1 (0) | helm lint, helm template, trivy, yamllint | — | — | — | — | {} | L R | NR PE CAP SC |
| [spotahome/redis-operator (archived)](https://github.com/spotahome/redis-operator/tree/632aa3da88ee2a28ccb9fc4f571ddcb556dbd713) | 1,662 | 1 (0) | helm lint (m), helm template (m) | chart-releaser | — | — | — | L R {} | L R | NR RO |
| [kubernetes-sigs/secrets-store-csi-driver](https://github.com/kubernetes-sigs/secrets-store-csi-driver/tree/d1e707335cfe73cc757bfba98fab8948a914b1d7) | 1,577 | 2 (0) | helm lint (m), kind, trivy (m) | — | — | — | — | L R {} | L | — |
| [OT-CONTAINER-KIT/redis-operator](https://github.com/OT-CONTAINER-KIT/redis-operator/tree/7dd3f3dc5eee2ec264c3b080037ad881c60a6844) | 1,496 | 5 (0) | ct, kind, kubectl --dry-run, kustomize build (m), yamllint, helm-docs | chart-releaser, cosign | yes | — | — | L R {} | L R | NR PE |
| [minio/operator (archived)](https://github.com/minio/operator/tree/34dc3980190390f4ed2f4b4355dbcb936f667a10) | 1,420 | 2 (0) | — | — | — | — | — | R {} | — | NR PE CAP SC |
| [pingcap/tidb-operator](https://github.com/pingcap/tidb-operator/tree/cc2d519cfb3838cd81608c688156bf7d5cfad613) | 1,339 | 1 (0) | — | — | — | — | — | R | L R | NR PE CAP |
| [stackrox/stackrox](https://github.com/stackrox/stackrox/tree/d5828611dd7685fdd525f1dbd3d95d4713b67271) | 1,314 | 3 (0) | kind | — | — | — | — | L R | L R | NR RO PE CAP |
| [kubernetes-sigs/node-feature-discovery](https://github.com/kubernetes-sigs/node-feature-discovery/tree/284c1607fd9dcb1314823a1e70d18a1d9427db6a) | 1,097 | 2 (1) | helm lint (m), helm-unittest (m), schema generator (m), helm-docs (m) | — | — | — | — | L R | L R | NR RO PE CAP SC |
| [kubeflow/community-distribution](https://github.com/kubeflow/community-distribution/tree/9f5f3e06f69ea12391b89497c2cd4be9f22916e5) | 1,050 | 26 (3) | helm lint (m), helm template (m), kustomize build, yamllint | — | — | — | pinned | L R | L R | NR RO PE CAP SC |
| [mariadb-operator/mariadb-operator](https://github.com/mariadb-operator/mariadb-operator/tree/42cd98935cae2445b6fd4d1069472bcaa07518c2) | 1,046 | 3 (0) | ct, kustomize build (m), helm-docs (m) | chart-releaser | — | — | — | L R {} | L R | NR PE CAP |
| [nats-io/k8s](https://github.com/nats-io/k8s/tree/88388130bb46cc996429483b99b860bc886a967a) | 669 | 6 (0) | ct | chart-releaser | — | — | field | {} | L R | — |
| [kubernetes-csi/external-snapshotter](https://github.com/kubernetes-csi/external-snapshotter/tree/92b774947e36e1168b6afffc901ce70eafae8872) | 647 | 0 | trivy | — | — | — | — | — | R | — |
| [percona/percona-xtradb-cluster-operator](https://github.com/percona/percona-xtradb-cluster-operator/tree/4c68fc5bc2af6033bee964d347ce572ee48d82aa) | 624 | 0 | — | — | — | — | — | L R | L | — |
| [k8sgpt-ai/k8sgpt-operator](https://github.com/k8sgpt-ai/k8sgpt-operator/tree/26348ff45bff0139c569e3c5bcaaac92faa33808) | 494 | 1 (0) | ct, kind, kustomize build | — | — | — | — | L R | L R | NR PE CAP |
| [cert-manager/trust-manager](https://github.com/cert-manager/trust-manager/tree/1850f439ae1d4b1a8eaa63145fabb4d276c928a1) | 412 | 1 (1) | trivy (m) | — | — | — | — | {} | R | NR RO PE CAP SC |
| [cloudflare/origin-ca-issuer](https://github.com/cloudflare/origin-ca-issuer/tree/0027b1fd2d00ae6a0e98bfcf5bc134baf28d8966) | 338 | 1 (0) | ct, kind | cosign | — | — | — | L R | — | — |
| [kubewarden/adm-controller](https://github.com/kubewarden/adm-controller/tree/c5969fa520c37a1a0623cbe936af77878c715d62) | 250 | 1 (1) | helm-unittest, schema generator | cosign | — | — | — | L R | L R | NR RO PE CAP SC |
| [signalfx/splunk-otel-collector-chart](https://github.com/signalfx/splunk-otel-collector-chart/tree/a89dc61bd8ccce42adb55ac7753d93dcf98eb366) | 160 | 3 (1) | ct, helm-unittest, kind, kubeconform | chart-releaser | yes | — | — | L R | L R | NR RO PE CAP SC |
| [mattermost/mattermost-operator](https://github.com/mattermost/mattermost-operator/tree/70425df4d937f2db47677324a9f14c5e223d378f) | 143 | 0 | kind (m), kubectl --dry-run (m) | — | — | — | — | — | L R | — |

### Platform/sample (28)

| Repository | Stars | Charts (schema) | Lint, validate, test | Publish, sign | ct config | Rendered check | Digest | Resources | Probes | securityContext |
| --- | ---: | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [GoogleCloudPlatform/microservices-demo](https://github.com/GoogleCloudPlatform/microservices-demo/tree/d2e4dbdd50def1eb3afd8a73e0900628fd95fa53) | 21,267 | 1 (0) | helm lint, helm template, kustomize build | — | — | — | — | L R | — | SC |
| [gitpod-io/gitpod](https://github.com/gitpod-io/gitpod/tree/ff45a268da911d5884f01668648ac3be688f5d3c) | 13,806 | 1 (0) | — | — | — | — | — | L R | L R | NR PE |
| [kubernetes-sigs/kustomize](https://github.com/kubernetes-sigs/kustomize/tree/046e4a1610746b2c8223985b1190463f56c9f2f7) | 12,235 | 0 | kubeval (install target) (m) | — | — | — | — | — | — | — |
| [kubernetes/examples](https://github.com/kubernetes/examples/tree/22934a040acbb0c0aa103023ccbd871507bf17f6) | 6,840 | 0 | — | — | — | — | — | L R | L R | — |
| [stefanprodan/podinfo](https://github.com/stefanprodan/podinfo/tree/1846c91c241ceee4f026ebfd90120ceff269f287) | 6,060 | 1 (1) | helm lint, helm template, kind, kubectl --dry-run (m), kustomize build, schema generator (m) | cosign | — | — | — | L R | L R | CAP |
| [kubernetes/test-infra](https://github.com/kubernetes/test-infra/tree/d4bcaae50f1fc1fbdb27b809f0ad18f7ec06478c) | 4,028 | 0 | kubectl --dry-run (m), yamllint (m) | — | — | — | — | L R | — | — |
| [dotdc/grafana-dashboards-kubernetes](https://github.com/dotdc/grafana-dashboards-kubernetes/tree/2437f16eeef78e1cdd6599c751c4fc2364931239) | 3,839 | 0 | — | — | — | — | — | — | — | — |
| [onedr0p/home-ops](https://github.com/onedr0p/home-ops/tree/53862bdf173e6747b3bbdb5c14901f0057ca16ae) | 2,947 | 0 | — | — | — | — | — | — | — | — |
| [argoproj/argocd-example-apps](https://github.com/argoproj/argocd-example-apps/tree/8088f4c0d970abb09e250248cc97e35623447cb5) | 2,219 | 5 (0) | — | — | — | — | — | {} | L R | — |
| [n8n-io/n8n-hosting](https://github.com/n8n-io/n8n-hosting/tree/417595accea71ceab17a89fe7e329b1b724ad94c) | 1,785 | 1 (1) | helm lint, helm template, ct, helm-unittest, kind, kubeconform, trivy | cosign | yes | yes | field | L R | L R | NR PE CAP SC |
| [GoogleCloudPlatform/kubernetes-engine-samples](https://github.com/GoogleCloudPlatform/kubernetes-engine-samples/tree/1747fb40cae84b962325f2e2ef63b6a9b7ecdd56) | 1,364 | 8 (0) | helm lint, helm template, kustomize build (m) | — | — | — | — | L R | L R | NR RO PE |
| [fluxcd/flux2-kustomize-helm-example](https://github.com/fluxcd/flux2-kustomize-helm-example/tree/4f1a5b1051b469108d1bdf0ebec6c814427e3834) | 1,307 | 0 | helm template (m), kind, kustomize build (m) | — | — | — | — | — | — | — |
| [kubernetes/k8s.io](https://github.com/kubernetes/k8s.io/tree/7037a350800145578155c0f12e40462fee509646) | 993 | 0 | conftest (m), yamllint (m) | — | — | — | pinned | L R | L R | NR RO PE CAP SC |
| [bjw-s-labs/home-ops](https://github.com/bjw-s-labs/home-ops/tree/b3a341d54603ce13544aacb8e159b6d1b5e4eb14) | 875 | 0 | — | — | — | — | — | L R | — | — |
| [supabase-community/supabase-kubernetes](https://github.com/supabase-community/supabase-kubernetes/tree/14cbe96a17b281a8668cdd255caa3a5f9ff9acb8) | 847 | 3 (0) | helm lint, helm template, ct | — | — | — | — | L R {} | L R | NR RO PE CAP SC |
| [billimek/k8s-gitops](https://github.com/billimek/k8s-gitops/tree/fc782f58821a55ef7922a37ea1628c03339bbd55) | 785 | 0 | — | — | — | — | pinned | L R | — | NR RO PE CAP SC |
| [aws-containers/retail-store-sample-app](https://github.com/aws-containers/retail-store-sample-app/tree/d7a380b843e0759e58754f74188ea18252a51415) | 632 | 6 (0) | kind, trivy (m) | — | — | — | — | L R | R | NR RO CAP |
| [aws-samples/eks-workshop-v2](https://github.com/aws-samples/eks-workshop-v2/tree/aaf7c948e945983c0ef9ea244d1eeb9de89c4978) | 631 | 6 (0) | — | — | — | — | — | L R | L R | NR RO CAP |
| [fluxcd/flux2-multi-tenancy](https://github.com/fluxcd/flux2-multi-tenancy/tree/16752eb2929feb1d0e7de6ad4fa0a2e1972825ac) | 613 | 0 | kind | — | — | — | — | — | — | — |
| [istio/tools](https://github.com/istio/tools/tree/ba2bd3c92683ee2ce7348807f66830f5ba8d958d) | 376 | 9 (0) | helm lint (m), yamllint (m) | — | — | — | — | R {} | L R | — |
| [immich-app/immich-charts](https://github.com/immich-app/immich-charts/tree/a3d67b091061b5bd9fe904cb62c2a1235b631518) | 367 | 1 (1) | helm lint | cosign | — | — | pinned | — | — | — |
| [kubernetes-sigs/prow](https://github.com/kubernetes-sigs/prow/tree/6e8f2cf1a5987fa09416b26b560c55a5d86408a4) | 340 | 0 | — | — | — | — | — | — | L R | — |
| [Azure-Samples/aks-store-demo](https://github.com/Azure-Samples/aks-store-demo/tree/1d61b202d1e6dc9a78389c15e4bb9d529e5499d3) | 319 | 1 (0) | trivy config (Terraform dir) | — | — | — | — | L R | L R | — |
| [argoproj/argoproj-deployments](https://github.com/argoproj/argoproj-deployments/tree/4daf8a91d8396c7417d8dcebf352e497d3806ce9) | 312 | 3 (0) | — | — | — | — | — | — | — | — |
| [mastodon/chart](https://github.com/mastodon/chart/tree/33876154ce9f16d5ef68c6725a1dee698a534c6b) | 196 | 1 (0) | helm lint, helm template, yamllint | — | — | — | — | L R {} | L R | — |
| [zitadel/zitadel-charts](https://github.com/zitadel/zitadel-charts/tree/0c9ca93d0a1cfc1294ee2e569e0314206de4bdda) | 163 | 1 (1) | helm template (m), ct, kubeconform, schema generator, helm-docs | chart-releaser | — | yes | — | {} | L R | NR RO |
| [PostHog/charts-clickhouse (archived)](https://github.com/PostHog/charts-clickhouse/tree/7daf90bf9361c17f677aa87142361dc1ae54592a) | 71 | 1 (0) | helm lint, helm-unittest, helm-docs | chart-releaser | yes | — | — | {} | L R | — |
| [sourcegraph/deploy-sourcegraph-helm](https://github.com/sourcegraph/deploy-sourcegraph-helm/tree/f95e772eefba162a50eb9082424c1a46b46a5824) | 20 | 4 (0) | helm lint, helm template (m), ct, helm-unittest, kind, kubeconform (m), checkov, helm-docs | — | — | yes | pinned | L R {} | L R | NR RO PE |

## Coverage limits

- **CI the survey cannot see:**
  - CI that runs outside the repository: Prow jobs configured in kubernetes/test-infra, internal pipelines.
  - Reusable workflows from other repositories.
  - Go or Bats test harnesses that call a tool as a library.
  - Examples: bjw-s-labs/helm-charts and authelia/chartrepo have `ct` configuration files but no `ct` call in the fetched files. fluent/helm-charts runs kubeconform through a reusable workflow input (`kubeconform: true`); that one was counted because the input name matched.
- **Practice columns:** they come from a sample of at most 8 charts and 25 manifests per repository, so a repository with many charts is described by its first 8 charts by path depth.
- **Text matching:** a value set only through a Helm helper template, an overlay or a CRD default is not seen, and a match in an unused file counts.
- **Code-search sample:** the queries return at most 300 files each. GitHub ranks results by relevance, so the sample is not uniform.
