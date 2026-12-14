# Tools

The tools that lint, validate and scan Kubernetes manifests and Helm charts, read at their latest release as of 2026-12-13. Snapshot basis and method: [README.md](README.md).

Sources for this file:

- Each tool's source at its release tag, read from a shallow clone. Citations take the form `owner/repo@tag:path:line`.
- Release dates, release assets and licenses come from the GitHub API on 2026-12-13.
- Maintenance figures come from the GitHub API on 2026-12-13. "Commits" counts commits on the default branch since 2026-06-13, using the commits endpoint's page count with `per_page=1`. "Open issues" is the search count for `type:issue state:open`, which leaves out pull requests. "Releases 2026" counts non-draft releases published from 2026-01-01.
- Descriptions marked "verbatim" are the tool's own text.

## Summary

| Tool | Release (date) | License | What it checks | SARIF | Inline suppression | Flag that refuses inline suppression | Commits since 2026-06-13 | Open issues | Releases 2026 |
| --- | --- | --- | --- | --- | --- | --- | ---: | ---: | ---: |
| kubeconform | v0.8.0 (2026-06-04) | Apache-2.0 | JSON schemas, no rules | no | none | n/a | 1 | 68 | 1 |
| kube-linter | v0.8.3 (2026-03-10) | Apache-2.0 | 63 built-in checks, 31 on by default | yes, every result at line 1 | annotations | none found | 73 | 78 | 1 |
| kube-score | v1.20.0 (2025-04-28) | MIT | 39 checks, 6 optional | yes, line of the object | annotation | `--disable-ignore-checks-annotations` | 13 | 28 | 0 |
| Polaris | v10.2.8 (2026-12-10) | Apache-2.0 | 44 checks | no | annotations | `disallowAnnotationExemptions`, `disallowExemptions` | 82 | 13 | 14 |
| Kubescape | v4.0.21 (2026-11-13) | Apache-2.0 | 290 controls in 15 frameworks | yes, line and column | annotations | `--honor-inline-exceptions=false` | 2,484 | 104 | 22 |
| Trivy (KSV checks) | v0.77.0 (2026-12-01); checks v2.3.1 | Apache-2.0; checks MIT | 79 KSV checks, 4 deprecated | yes, start and end line | comments | none found | 296 | 197 | 14 |
| Checkov | 3.4.14 (2026-12-01) | Apache-2.0 | 113 `CKV_K8S` + 6 `CKV2_K8S` checks | yes | comments and annotations | none found | 129 | 125 | 60 |
| conftest | v0.71.1 (2026-10-06) | Apache-2.0 | user Rego | yes, line when the policy returns `_loc` | Rego `exception` rules | n/a | 107 | 28 | 10 |
| Kyverno CLI | v1.20.0 (2026-11-12) | Apache-2.0 | user policies, including ValidatingAdmissionPolicy | no | PolicyException files | exceptions are opt-in | 736 | 559 | 39 |
| Pluto | v5.24.7 (2026-12-10) | Apache-2.0 | 112 deprecated or removed API versions | no | none | n/a | 38 | 5 | 10 |
| helm lint / template | v4.3.3 (2026-12-06) | Apache-2.0 | chart structure, values schema, rendered YAML | no | none | n/a | 408 | 280 | 30 |
| chart-testing (`ct`) | v3.15.0 (2026-10-06) | Apache-2.0 | wraps `helm lint`, yamllint, Yamale, version and maintainer checks | no | none | n/a | 31 | 2 | 1 |

GitHub reports the conftest license as `NOASSERTION`. Its `LICENSE` file at v0.71.1 is the Apache License 2.0 text. The kubescape commit count includes unsquashed pull-request commits: the 100 most recent commits have 33 distinct authors.

## kubeconform

- **Release:** v0.8.0, 2026-06-04. Apache-2.0.
- **Rules:** none. It validates each object against a JSON schema of its kind. The default schema location is `https://raw.githubusercontent.com/yannh/kubernetes-json-schema/master/{{ .NormalizedKubernetesVersion }}-standalone{{ .StrictSuffix }}/{{ .ResourceKind }}{{ .KindSuffix }}.json` (`yannh/kubeconform@v0.8.0:pkg/registry/registry.go:72-73`, `pkg/validator/validator.go:76`). On 2026-12-13 the newest version directory in `yannh/kubernetes-json-schema` was `v1.37.4`.
- **Config:** flags only (`pkg/config/config.go:86-100`):
  - `-kubernetes-version`, default `master`.
  - `-schema-location`, repeatable.
  - `-skip` and `-reject`, which take kinds or GVKs.
  - `-strict`: "disallow additional properties not in schema or duplicated keys".
  - `-ignore-missing-schemas`, `-ignore-filename-pattern`, `-summary`.
  - `-output`, `-cache`, and `-insecure-skip-tls-verify`.
- **CRDs:** the README points to Datree's CRDs-catalog as an extra `-schema-location`. It also ships a Go converter, `openapi2jsonschema-go/`, that turns a CustomResourceDefinition into a JSON schema (`Readme.md:235-260`).
- **Output:** `json`, `junit`, `pretty`, `tap`, `text` (`pkg/output/output.go:17-28`). No SARIF.
  - A JSON result holds filename, kind, name, version, status, message and validation errors (`pkg/output/json.go:11-19`).
  - Each validation error has only `path` and `msg` (`pkg/validator/validator.go:35-38`). There is no line number.
- **Inline suppression:** none. The source under `pkg/` and `cmd/` never mentions annotations.
- **Offline:** offline only with a local `-schema-location`. By default it fetches schemas over HTTPS, and `-cache` stores them.
- **Distribution:** release assets are archives for Darwin, Linux and Windows plus one `CHECKSUMS` file. There are no signatures.
- **Maintenance:**
  - One commit landed on `master` between 2026-06-13 and 2026-12-13, on 2026-06-13 ("openapi2jsonschema-go: Delete binary (#361)").
  - Releases: v0.6.6 (2024-05-09), v0.6.7 (2024-07-30), v0.7.0 (2025-05-12), v0.8.0 (2026-06-04).
  - The schema repository's latest commit is dated 2026-12-10.

## kube-linter

- **Release:** v0.8.3, 2026-03-10. Apache-2.0.
  - Earlier releases: v0.7.4 (2025-06-18), v0.7.5 (2025-08-04), v0.7.6 (2025-09-12), v0.8.0 (2025-12-17), v0.8.1 (2025-12-19).
  - `go.mod` pins `github.com/yannh/kubeconform v0.7.0` and `helm.sh/helm/v3 v3.20.0` (`stackrox/kube-linter@v0.8.3:go.mod:24-25`). Charts are rendered with the Helm v3 library.
- **Rules:**
  - 63 built-in checks, one YAML file each under `pkg/builtinchecks/yamls/`, embedded at build time (`pkg/builtinchecks/built_in_checks.go:15-16`).
  - 31 are on by default (`internal/defaultchecks/default_checks.go:9-41`).
  - `kube-linter checks list --format {plain,markdown,json}` prints them, sorted by name (`pkg/command/checks/command.go:67-99`).
  - Custom checks reuse 65 templates (`docs/generated/templates.md`, 65 `##` headings), including a `CEL` template (line 66). Full list: [kube-linter built-in checks](#kube-linter-built-in-checks).
- **Config:** `.kube-linter.yaml` or `.kube-linter.yml` (`pkg/config/config.go:42`). Keys under `checks:` (`pkg/config/config.go:14-32`):
  - `addAllBuiltIn`.
  - `doNotAutoAddDefaults`.
  - `exclude`.
  - `include`: "If a check is in both Include and Exclude, Exclude wins."
  - `ignorePaths`.
  - Top-level `customChecks` holds custom checks (`:37`).
  - Default checks are added unless `doNotAutoAddDefaults` is set (`pkg/configresolver/config_resolver.go:28-29`).
- **Schema validation:** the `schema-validation` check runs kubeconform with `strict: true` and `ignoreMissingSchemas: true` (`pkg/builtinchecks/yamls/schema-validation.yaml`).
  - It is not in the default set.
  - With no `SchemaLocations` it uses kubeconform's default network location (`pkg/templates/kubeconform/internal/params/params.go:5-7`).
- **Output:** `plain`, `json`, `sarif`; the flag can repeat (`pkg/command/lint/command.go:38-42, 210-212`).
  - The diagnostic type carries `// TODO: add line number/col number` (`pkg/diagnostic/diagnostic.go:11`).
  - SARIF regions are fixed at line 1 (`pkg/command/lint/sarif_format.go:136`).
- **Inline suppression:** two object annotations (`pkg/ignore/ignore.go:9-12`):
  - `ignore-check.kube-linter.io/<check-name>`.
  - `kube-linter.io/ignore-all`.
  - The run loop skips an annotated object before calling the check (`pkg/run/run.go:60`). No flag or config key turns this off.
  - The match is exact on the check name (`pkg/ignore/ignore.go:22`).
- **Offline:** lints local files, Helm charts and Kustomize directories. No network access unless `schema-validation` uses a remote schema location.
- **Distribution:**
  - Bare binaries and `.tar.gz` archives for Darwin, Linux and Windows on amd64 and arm64.
  - A `.sigstore.json` bundle comes with each bare binary.
  - There is no checksums file and no bundle for the `.tar.gz` archives.

### kube-linter built-in checks

The 63 checks at v0.8.3, sorted by name as `kube-linter checks list` prints them. "Default" means the check is in `internal/defaultchecks/default_checks.go`. Descriptions are verbatim from `pkg/builtinchecks/yamls/<file>.yaml`.

| Check | Default | Template | Object kinds | Description (verbatim) |
| --- | --- | --- | --- | --- |
| `access-to-create-pods` | no | `access-to-resources` | ClusterRoleBinding, RoleBinding | Indicates when a subject (Group/User/ServiceAccount) has create access to Pods. CIS Benchmark 5.1.4: The ability to create pods in a cluster opens up possibilities for privilege escalation and should be restricted, where possible. |
| `access-to-secrets` | no | `access-to-resources` | ClusterRoleBinding, RoleBinding | Indicates when a subject (Group/User/ServiceAccount) has access to Secrets. CIS Benchmark 5.1.2: Access to secrets should be restricted to the smallest possible group of users to reduce the risk of privilege escalation. |
| `cluster-admin-role-binding` | no | `cluster-admin-role-binding` | ClusterRoleBinding | CIS Benchmark 5.1.1 Ensure that the cluster-admin role is only used where required |
| `dangling-horizontalpodautoscaler` | no | `dangling-horizontalpodautoscaler` | HorizontalPodAutoscaler | Indicates when HorizontalPodAutoscalers target a missing resource. |
| `dangling-ingress` | no | `dangling-ingress` | Ingress | Indicates when ingress do not have any associated services. |
| `dangling-networkpolicy` | no | `dangling-networkpolicy` | NetworkPolicy | Indicates when networkpolicies do not have any associated deployments. |
| `dangling-networkpolicypeer-podselector` | no | `dangling-networkpolicypeer-podselector` | NetworkPolicy | Indicates when NetworkPolicyPeer in Egress/Ingress rules -in the Spec of NetworkPolicy- do not have any associated deployments. Applied on peer specified with podSelectors only. |
| `dangling-service` | yes | `dangling-service` | Service | Indicates when services do not have any associated deployments. |
| `dangling-servicemonitor` | no | `dangling-servicemonitor` | ServiceMonitor | Indicates when a service monitor's selectors don't match any service. ServiceMonitors are a custom resource only used by the Prometheus operator (https://prometheus-operator.dev/docs/operator/design/#servicemonitor). |
| `default-service-account` | no | `service-account` | DeploymentLike | Indicates when pods use the default service account. |
| `deprecated-service-account-field` | yes | `deprecated-service-account-field` | DeploymentLike | Indicates when deployments use the deprecated serviceAccount field. |
| `dnsconfig-options` | no | `dnsconfig-options` | DeploymentLike | Alert on deployments that have no specified dnsConfig options |
| `docker-sock` | yes | `host-mounts` | DeploymentLike | Alert on deployments with docker.sock mounted in containers. |
| `drop-net-raw-capability` | yes | `verify-container-capabilities` | DeploymentLike | Indicates when containers do not drop NET_RAW capability |
| `duplicate-env-var` | yes | `duplicate-env-var` | DeploymentLike | Check that duplicate named env vars aren't passed to a deployment like. |
| `env-value-from` | no | `env-value-from` | DeploymentLike | Indicates when objects use a secret or configmap not included in the deployment. |
| `env-var-secret` | yes | `env-var` | DeploymentLike | Indicates when objects use a secret in an environment variable. |
| `exposed-services` | no | `forbidden-service-types` | Service | Alert on services for forbidden types |
| `host-ipc` | yes | `host-ipc` | DeploymentLike | Alert on pods/deployment-likes with sharing host's IPC namespace |
| `host-network` | yes | `host-network` | DeploymentLike | Alert on pods/deployment-likes with sharing host's network namespace |
| `host-pid` | yes | `host-pid` | DeploymentLike | Alert on pods/deployment-likes with sharing host's process namespace |
| `hpa-minimum-three-replicas` | no | `hpa-minimum-replicas` | HorizontalPodAutoscaler | Indicates when a HorizontalPodAutoscaler specifies less than three minReplicas |
| `invalid-target-ports` | yes | `target-port` | DeploymentLike, Service | Indicates when deployments or services are using port names that are violating specifications. |
| `job-ttl-seconds-after-finished` | yes | `job-ttl-seconds-after-finished` | JobLike | Indicates when standalone jobs do not set ttlSecondsAfterFinished and when jobs managed by cronjob do set ttlSecondsAfterFinished. |
| `latest-tag` | yes | `latest-tag` | DeploymentLike | Indicates when a deployment-like object is running a container with an invalid container image |
| `liveness-port` | yes | `liveness-port` | DeploymentLike | Indicates when containers have a liveness probe to a not exposed port. |
| `minimum-three-replicas` | no | `minimum-replicas` | DeploymentLike | Indicates when a deployment uses less than three replicas |
| `mismatching-selector` | yes | `mismatching-selector` | DeploymentLike | Indicates when deployment selectors fail to match the pod template labels. |
| `no-anti-affinity` | yes | `anti-affinity` | DeploymentLike | Indicates when deployments with multiple replicas fail to specify inter-pod anti-affinity, to ensure that the orchestrator attempts to schedule replicas on different nodes. |
| `no-extensions-v1beta` | yes | `disallowed-api-obj` | Any | Indicates when objects use deprecated API versions under extensions/v1beta. |
| `no-liveness-probe` | no | `liveness-probe` | DeploymentLike | Indicates when containers fail to specify a liveness probe. |
| `no-node-affinity` | no | `no-node-affinity` | DeploymentLike | Alert on deployments that have no node affinity defined |
| `no-read-only-root-fs` | yes | `read-only-root-fs` | DeploymentLike | Indicates when containers are running without a read-only root filesystem. |
| `no-readiness-probe` | no | `readiness-probe` | DeploymentLike | Indicates when containers fail to specify a readiness probe. |
| `no-rolling-update-strategy` | no | `update-configuration` | DeploymentLike | Indicates when a deployment doesn't use a rolling update strategy |
| `non-existent-service-account` | yes | `non-existent-service-account` | DeploymentLike | Indicates when pods reference a service account that is not found. |
| `non-isolated-pod` | no | `non-isolated-pod` | DeploymentLike | Alert on deployment-like objects that are not selected by any NetworkPolicy. |
| `pdb-max-unavailable` | yes | `pdb-max-unavailable` | PodDisruptionBudget | Indicates when a PodDisruptionBudget has a maxUnavailable value that will always prevent disruptions of pods created by related deployment-like objects. |
| `pdb-min-available` | yes | `pdb-min-available` | PodDisruptionBudget | Indicates when a PodDisruptionBudget sets a minAvailable value that will always prevent disruptions of pods created by related deployment-like objects. |
| `pdb-unhealthy-pod-eviction-policy` | yes | `pdb-unhealthy-pod-eviction-policy` | PodDisruptionBudget | Indicates when a PodDisruptionBudget does not explicitly set the unhealthyPodEvictionPolicy field. |
| `priority-class-name` | no | `priority-class-name` | DeploymentLike | Indicates when a deployment-like object does not use a valid priority class name |
| `privilege-escalation-container` | yes | `privilege-escalation-container` | DeploymentLike | Alert on containers of allowing privilege escalation that could gain more privileges than its parent process. |
| `privileged-container` | yes | `privileged` | DeploymentLike | Indicates when deployments have containers running in privileged mode. |
| `privileged-ports` | no | `privileged-ports` | DeploymentLike | Alert on deployments with privileged ports mapped in containers |
| `read-secret-from-env-var` | no | `read-secret-from-env-var` | DeploymentLike | Indicates when a deployment reads secret from environment variables. CIS Benchmark 5.4.1: "Prefer using secrets as files over secrets as environment variables. " |
| `readiness-port` | yes | `readiness-port` | DeploymentLike | Indicates when containers have a readiness probe to a not exposed port. |
| `required-annotation-email` | no | `required-annotation` | DeploymentLike | Indicates when objects do not have an email annotation with a valid email address. |
| `required-label-owner` | no | `required-label` | DeploymentLike | Indicates when objects do not have an email annotation with an owner label. |
| `restart-policy` | no | `restart-policy` | DeploymentLike | Indicates when a deployment-like object does not use a restart policy |
| `run-as-non-root` | yes | `run-as-non-root` | DeploymentLike | Indicates when containers are not set to runAsNonRoot. |
| `scc-deny-privileged-container` | no | `scc-deny-privileged-container` | SecurityContextConstraints | Indicates when allowPrivilegedContainer SecurityContextConstraints set to true |
| `schema-validation` | no | `kubeconform` | Any | Validate Kubernetes resources against their schemas using kubeconform |
| `sensitive-host-mounts` | yes | `host-mounts` | DeploymentLike | Alert on deployments with sensitive host system directories mounted in containers |
| `sorted-keys` | no | `sorted-keys` | Any | Check that YAML keys are sorted in alphabetical order wherever possible. |
| `ssh-port` | yes | `ports` | DeploymentLike | Indicates when deployments expose port 22, which is commonly reserved for SSH access. |
| `startup-port` | yes | `startup-port` | DeploymentLike | Indicates when containers have a startup probe to a not exposed port. |
| `unsafe-proc-mount` | no | `unsafe-proc-mount` | DeploymentLike | Alert on deployments with unsafe /proc mount (procMount=Unmasked) that will bypass the default masking behavior of the container runtime |
| `unsafe-sysctls` | yes | `unsafe-sysctls` | DeploymentLike | Alert on deployments specifying unsafe sysctls that may lead to severe problems like wrong behavior of containers |
| `unset-cpu-requirements` | yes | `cpu-requirements` | DeploymentLike | Indicates when containers do not have CPU requests and limits set. |
| `unset-memory-requirements` | yes | `memory-requirements` | DeploymentLike | Indicates when containers do not have memory requests and limits set. |
| `use-namespace` | no | `use-namespace` | DeploymentLike, Service | Indicates when a resource is deployed to the default namespace. CIS Benchmark 5.7.1: Create administrative boundaries between resources using namespaces. CIS Benchmark 5.7.4: The default namespace should not be used. |
| `wildcard-in-rules` | no | `wildcard-in-rules` | ClusterRole, Role | Indicate when a wildcard is used in Role or ClusterRole rules. CIS Benchmark 5.1.3 Use of wildcards is not optimal from a security perspective as it may allow for inadvertent access to be granted when new resources are added to the Kubernetes API either as CRDs or in later versions of the product. |
| `writable-host-mount` | no | `writable-host-mount` | DeploymentLike | Indicates when containers mount a host path as writable. |

## kube-score

- **Release:** v1.20.0, 2025-04-28. MIT.
  - Earlier releases: v1.17.0 (2023-07-06), v1.18.0 (2024-02-05), v1.19.0 (2024-10-01).
  - 13 commits on `master` since 2026-06-13, and no release in 2026.
- **Rules:**
  - `kube-score list` prints a CSV of ID, target, comment and `default`/`optional` (`zegl/kube-score@v1.20.0:cmd/kube-score/main.go:288-313`).
  - The generated `README_CHECKS.md` lists 39 checks, 6 of them optional (lines 4-42).
- **Config:** flags only (`cmd/kube-score/main.go:103-116`):
  - `--ignore-test` and `--enable-optional-test`, both repeatable.
  - `--kubernetes-version`, default `v1.18`.
  - `--exit-one-on-warning`.
  - `--ignore-container-cpu-limit` and `--ignore-container-memory-limit`.
- **Output:** `human`, `json`, `ci`, `sarif`, `junit` (`cmd/kube-score/main.go:131-133`).
  - SARIF `startLine` is the line where the object starts (`renderer/sarif/sarif.go:66`).
  - Input from Helm gets line 1, with the comment "the line definition gets lost in Helm" (`parser/parse.go:243`).
- **Inline suppression:**
  - The `kube-score/ignore` annotation skips listed checks, and `kube-score/enable` turns on optional ones (`scorecard/scorecard.go:12-13`).
  - `--disable-ignore-checks-annotations` and `--disable-optional-checks-annotations` turn both off (`cmd/kube-score/main.go:113-114`).
- **Offline:** reads local files or stdin. The `parser/`, `score/` and `cmd/` packages do not import `net/http`.
- **Distribution:** binaries and archives for Darwin, Linux and Windows, plus `checksums.txt`. No signatures.

### kube-score checks

Verbatim from `zegl/kube-score@v1.20.0:README_CHECKS.md:4-42`.

| Check | Target | Description (verbatim) | Enabled |
| --- | --- | --- | --- |
| `deployment-strategy` | Deployment | Makes sure that all Deployments targeted by service use RollingUpdate strategy | default |
| `deployment-replicas` | Deployment | Makes sure that Deployment has multiple replicas. The --min-replicas-deployment flag can be used to specify the required minimum. Default is 2. | default |
| `ingress-targets-service` | Ingress | Makes sure that the Ingress targets a Service | default |
| `cronjob-has-deadline` | CronJob | Makes sure that all CronJobs has a configured deadline | default |
| `cronjob-restartpolicy` | CronJob | Makes sure CronJobs have a valid RestartPolicy | default |
| `container-resources` | Pod | Makes sure that all pods have resource limits and requests set. The --ignore-container-cpu-limit flag can be used to disable the requirement of having a CPU limit | default |
| `container-resource-requests-equal-limits` | Pod | Makes sure that all pods have the same requests as limits on resources set. | optional |
| `container-cpu-requests-equal-limits` | Pod | Makes sure that all pods have the same CPU requests as limits set. | optional |
| `container-memory-requests-equal-limits` | Pod | Makes sure that all pods have the same memory requests as limits set. | optional |
| `container-image-tag` | Pod | Makes sure that a explicit non-latest tag is used | default |
| `container-image-pull-policy` | Pod | Makes sure that the pullPolicy is set to Always. This makes sure that imagePullSecrets are always validated. | default |
| `container-ephemeral-storage-request-and-limit` | Pod | Makes sure all pods have ephemeral-storage requests and limits set | default |
| `container-ephemeral-storage-request-equals-limit` | Pod | Make sure all pods have matching ephemeral-storage requests and limits | optional |
| `container-ports-check` | Pod | Container Ports Checks | optional |
| `environment-variable-key-duplication` | Pod | Makes sure that duplicated environment variable keys are not duplicated | default |
| `statefulset-has-poddisruptionbudget` | StatefulSet | Makes sure that all StatefulSets are targeted by a PDB | default |
| `deployment-has-poddisruptionbudget` | Deployment | Makes sure that all Deployments are targeted by a PDB | default |
| `poddisruptionbudget-has-policy` | PodDisruptionBudget | Makes sure that PodDisruptionBudgets specify minAvailable or maxUnavailable | default |
| `pod-networkpolicy` | Pod | Makes sure that all Pods are targeted by a NetworkPolicy | default |
| `networkpolicy-targets-pod` | NetworkPolicy | Makes sure that all NetworkPolicies targets at least one Pod | default |
| `pod-probes` | Pod | Makes sure that all Pods have safe probe configurations | default |
| `pod-probes-identical` | Pod | Makes sure that readiness and liveness probes are not identical | default |
| `container-security-context-user-group-id` | Pod | Makes sure that all pods have a security context with valid UID and GID set | default |
| `container-security-context-privileged` | Pod | Makes sure that all pods have a unprivileged security context set | default |
| `container-security-context-readonlyrootfilesystem` | Pod | Makes sure that all pods have a security context with read only filesystem set | default |
| `container-seccomp-profile` | Pod | Makes sure that all pods have at a seccomp policy configured. | optional |
| `service-targets-pod` | Service | Makes sure that all Services targets a Pod | default |
| `service-type` | Service | Makes sure that the Service type is not NodePort | default |
| `stable-version` | all | Checks if the object is using a deprecated apiVersion | default |
| `deployment-has-host-podantiaffinity` | Deployment | Makes sure that a podAntiAffinity has been set that prevents multiple pods from being scheduled on the same node. https://kubernetes.io/docs/concepts/configuration/assign-pod-node/ | default |
| `statefulset-has-host-podantiaffinity` | StatefulSet | Makes sure that a podAntiAffinity has been set that prevents multiple pods from being scheduled on the same node. https://kubernetes.io/docs/concepts/configuration/assign-pod-node/ | default |
| `deployment-targeted-by-hpa-does-not-have-replicas-configured` | Deployment | Makes sure that Deployments using a HorizontalPodAutoscaler doesn't have a statically configured replica count set | default |
| `statefulset-has-servicename` | StatefulSet | Makes sure that StatefulSets have an existing headless serviceName. | default |
| `deployment-pod-selector-labels-match-template-metadata-labels` | Deployment | Ensure the StatefulSet selector labels match the template metadata labels. | default |
| `statefulset-pod-selector-labels-match-template-metadata-labels` | StatefulSet | Ensure the StatefulSet selector labels match the template metadata labels. | default |
| `label-values` | all | Validates label values | default |
| `horizontalpodautoscaler-has-target` | HorizontalPodAutoscaler | Makes sure that the HPA targets a valid object | default |
| `horizontalpodautoscaler-replicas` | HorizontalPodAutoscaler | Makes sure that the HPA has multiple replicas. The --min-replicas-hpa flag can be used to specify the required minimum. Default is 2. | default |
| `pod-topology-spread-constraints` | Pod | Pod Topology Spread Constraints | default |

## Polaris

- **Release:** v10.2.8, 2026-12-10. Apache-2.0. 14 releases in 2026.
- **Rules:**
  - 44 checks, one YAML schema each under `pkg/config/checks/`.
  - Each check's default severity is in `pkg/config/default.yaml`.
  - Severities are `ignore`, `warning` and `danger`.
  - Custom checks are JSON-schema checks under `customChecks` (`FairwindsOps/polaris@v10.2.8:pkg/config/config.go:34`).
- **Config:** a YAML file with these keys (`pkg/config/config.go:31-42`):
  - `checks`.
  - `customChecks`.
  - `exemptions`, which holds `rules`, `controllerNames`, `containerNames` and `namespace`.
  - `disallowExemptions`, `disallowConfigExemptions` and `disallowAnnotationExemptions`.
- **CI exit codes** (`cmd/polaris/audit.go:57-59`):
  - `--set-exit-code-on-danger` exits 3.
  - `--set-exit-code-below-score` exits 4.
- **Output:** `json` (default), `yaml`, `pretty`, `score` (`cmd/polaris/audit.go:62`). The Go source has no SARIF code.
- **Inline suppression:**
  - The annotations `polaris.fairwinds.com/exempt: "true"` and `polaris.fairwinds.com/<checkID>-exempt: "true"` (`pkg/validator/schema.go:154-166`).
  - They are honored unless `disallowExemptions` or `disallowAnnotationExemptions` is set (`pkg/validator/schema.go:65-66`).
  - Config exemptions are turned off by `disallowExemptions` or `disallowConfigExemptions` (`pkg/config/exemptions.go:28`).
- **Offline:** `polaris audit --audit-path` reads local files. `--helm-chart` runs `helm dependency update` through the `helm` binary before it renders (`cmd/polaris/audit.go:141`), and that can fetch dependencies.
- **Distribution:** archives for Darwin, Linux and Windows, plus `checksums.txt`. Each asset, including the checksums file, has a `.sigstore.json` bundle.

### Polaris checks

From `FairwindsOps/polaris@v10.2.8:pkg/config/checks/*.yaml` (category) and `pkg/config/default.yaml` (severity).

| Check | Category | Default severity |
| --- | --- | --- |
| `automountServiceAccountToken` | Security | warning |
| `clusterrolebindingClusterAdmin` | Security | danger |
| `clusterrolebindingPodExecAttach` | Security | danger |
| `clusterrolePodExecAttach` | Security | danger |
| `cpuLimitsMissing` | Efficiency | warning |
| `cpuRequestsMissing` | Efficiency | warning |
| `dangerousCapabilities` | Security | danger |
| `deploymentMissingReplicas` | Reliability | warning |
| `hostIPCSet` | Security | danger |
| `hostNetworkSet` | Security | danger |
| `hostPathSet` | Security | warning |
| `hostPIDSet` | Security | danger |
| `hostPortSet` | Security | warning |
| `hostProcess` | Security | warning |
| `hpaMaxAvailability` | Reliability | warning |
| `hpaMinAvailability` | Reliability | warning |
| `insecureCapabilities` | Security | warning |
| `linuxHardening` | Security | warning |
| `livenessProbeMissing` | Reliability | warning |
| `memoryLimitsMissing` | Efficiency | warning |
| `memoryRequestsMissing` | Efficiency | warning |
| `metadataAndInstanceMismatched` | Reliability | warning |
| `missingNetworkPolicy` | Security | warning |
| `missingPodDisruptionBudget` | Reliability | warning |
| `notReadOnlyRootFilesystem` | Security | warning |
| `pdbDisruptionsIsZero` | Reliability | warning |
| `pdbMinAvailableGreaterThanHPAMinReplicas` | Reliability | warning |
| `priorityClassNotSet` | Reliability | warning |
| `privilegeEscalationAllowed` | Security | danger |
| `procMount` | Security | warning |
| `pullPolicyNotAlways` | Reliability | warning |
| `readinessProbeMissing` | Reliability | warning |
| `rolebindingClusterAdminClusterRole` | Security | danger |
| `rolebindingClusterAdminRole` | Security | danger |
| `rolebindingClusterRolePodExecAttach` | Security | danger |
| `rolebindingRolePodExecAttach` | Security | danger |
| `rolePodExecAttach` | Security | danger |
| `runAsPrivileged` | Security | danger |
| `runAsRootAllowed` | Security | danger |
| `sensitiveConfigmapContent` | Security | danger |
| `sensitiveContainerEnvVar` | Security | danger |
| `tagNotSpecified` | Reliability | danger |
| `tlsSettingsMissing` | Security | warning |
| `topologySpreadConstraint` | Reliability | warning |

## Kubescape

- **Release:** v4.0.21, 2026-11-13. Apache-2.0. 22 releases in 2026.
- **Rules:** controls and frameworks are downloaded from the release assets of `kubescape/regolibrary` (`kubescape/kubescape@v4.0.21:core/cautils/getter/doc.go:7`).
  - On 2026-12-13 the `controls` asset of the rolling release `v2` was last updated 2026-10-20. It held 290 controls.
  - The `frameworks` asset held 15 frameworks:
    - NSA (26 controls), MITRE (27), ArmoBest (40), DevOpsBest (25), SOC2 (7), ISM (15) and AgentRuntimeHardening (9).
    - AllControls (290).
    - cis-v1.10.0 (129), cis-v1.12.0 (131).
    - cis-aks-t1.2.0 (52), cis-aks-t1.8.0 (56).
    - cis-eks-t1.7.0 (45), cis-eks-t1.8.0 (49).
    - cis-gke-v1.9.0 (40).
  - `kubescape list controls` prints controls, with `--framework` and `--search` filters (`cmd/list/list.go:24-27`).
- **Config:** these flags (`cmd/scan/scan.go:268, 320`):
  - `--use-from` loads local policy objects.
  - `--use-artifacts-from` loads a directory written by `kubescape download artifacts` (`cmd/download/download.go:18-23`).
  - Exceptions can also come from a file.
- **Output:** 16 formats (`core/pkg/resultshandling/printer/printresults.go:19-38`): `pretty-printer`, `json`, `junit`, `prometheus`, `pdf`, `html`, `sarif`, `gitlab-sast`, `github-actions`, `yaml`, `csv`, `markdown`, `cyclonedx-json`, `spdx-json`, `policyreport`, `exceptions`.
  - SARIF regions carry start line and start column (`core/pkg/resultshandling/printer/v2/sarifprinter.go:146`).
- **Inline suppression:** three annotations (`core/pkg/opaprocessor/processorhandlerutils.go:231-233`):
  - `kubescape.io/skip-controls`.
  - `kubescape.io/skip-reason`.
  - `kubescape.io/skip-expiry`.
  - A malformed expiry timestamp is ignored with a warning (`:291`).
  - The flag `--honor-inline-exceptions` has this help text: "By default this is enabled when scanning local manifest files and disabled for live-cluster scans" (`cmd/scan/scan.go:301`).
  - The default is set from whether input paths were given (`core/cautils/datastructures.go:166-167`).
  - `--honor-inline-exceptions=false` refuses the annotations.
- **Offline:**
  - Policies are downloaded unless `--use-from` or `--use-artifacts-from` is given.
  - A version check runs unless `--keep-local` is set. The code comment says "Skip version check in air-gapped mode (when keep-local flag is set)" (`core/core/scan.go:143-147`).
  - The `KS_SKIP_UPDATE_CHECK` environment variable also turns the version check into a no-op, according to the comment at `cmd/update/update.go:36-40`.
  - Results go to the SaaS only with `--submit` (`cmd/scan/scan.go:323`).
  - Telemetry is exported only when `--otel-endpoint` or the OTLP environment variable is set (`:352`).
- **ValidatingAdmissionPolicy:** `kubescape vap` has the help text "Helper commands for managing Validating Admission Policies in a Kubernetes cluster". Its subcommands install a CEL admission policy library and create bindings (`cmd/vap/vap.go:59, 84, 122`).
- **Distribution:**
  - Binaries, archives, `.deb`, `.rpm` and `.apk` packages.
  - A `.sbom.json` for each binary.
  - `checksums.sha256` with `checksums.sha256.sig` and `checksums.sha256.pem`.

## Trivy (Kubernetes misconfiguration checks)

- **Release:** Trivy v0.77.0, 2026-12-01. Apache-2.0.
  - The checks live in `aquasecurity/trivy-checks`, which is MIT-licensed.
  - Trivy's `go.mod` pins `github.com/aquasecurity/trivy-checks v1.12.2-0.20261130103318-671ed08f30d4` (`aquasecurity/trivy@v0.77.0:go.mod:26`). Commit `671ed08f30d4` is the commit tagged `v2.3.1` in trivy-checks (released 2026-11-30).
- **Rules:**
  - 79 Rego checks with `KSV` IDs under `checks/kubernetes/` in trivy-checks v2.3.1. Each has a `# METADATA` block.
  - 4 are marked `deprecated: true`. Severities: 13 CRITICAL, 21 HIGH, 25 MEDIUM, 20 LOW.
  - IDs use the form `KSV-0011`. Each check lists older forms under `aliases`; for example, `KSV-0011` lists `AVD-KSV-0011`, `KSV011`, `limit-cpu` and `kubernetes-limit-cpu` (`checks/kubernetes/CPU_not_limited.rego:9-16`).
  - No check covers liveness or readiness probes, and none covers image digests. No title in the table below mentions either.
  - Full list: [Trivy KSV checks](#trivy-ksv-checks).
- **Check bundle:**
  - At run time Trivy pulls a check bundle from `mirror.gcr.io/aquasec/trivy-checks:2` (`pkg/policy/policy.go:24-25`, `pkg/flag/misconf_flags.go:88-91`).
  - It refreshes the bundle every 24 hours (`pkg/policy/policy.go:27`).
- **Config:**
  - `trivy.yaml`, or flags.
  - `.trivyignore` is the default ignore file (`pkg/result/filter.go:24`), and `--ignorefile` points to another.
  - `--include-deprecated-checks` and `--check-namespaces` (`pkg/flag/rego_flags.go:15, 70`).
  - Helm rendering inputs: `--helm-values`, `--helm-set`, `--helm-api-versions`, `--helm-kube-version` (`pkg/flag/misconf_flags.go:42-68`).
- **Output:** `table`, `json`, `template`, `sarif`, `cyclonedx`, `spdx`, `spdx-json`, `github`, `cosign-vuln` (`pkg/types/report.go:94-103`).
  - SARIF regions carry start and end line (`pkg/report/sarif.go:195, 295`).
- **Inline suppression:**
  - Comments that start with `trivy:` or `tfsec:` followed by `ignore:<id>`, with optional sections such as `exp:` (`pkg/iac/ignore/parse.go:75-84`).
  - Kubernetes YAML goes through the generic scanner, which applies these rules (`pkg/iac/scanners/kubernetes/scanner.go:13-15`, `pkg/iac/scanners/generic/scanner.go:197-198`).
  - Rendered Helm files are parsed the same way (`pkg/iac/scanners/helm/scanner.go:200, 225`).
  - No flag in `pkg/flag/` turns inline ignores off.
- **Offline:** these flags remove the network calls:
  - `--skip-check-update` (`pkg/flag/rego_flags.go:21`).
  - `--skip-version-check` (`pkg/flag/scan_flags.go:130`).
  - `--disable-telemetry` (`pkg/flag/scan_flags.go:136`).
- **Distribution:**
  - Archives, `.deb` and `.rpm` packages for several platforms.
  - `trivy_0.77.0_checksums.txt`.
  - A `.sigstore.json` bundle for every asset.
  - A `bom.json`.

### Trivy KSV checks

The 79 checks in `aquasecurity/trivy-checks@v2.3.1:checks/kubernetes/`. Each row gives the `id`, the first `KSV` alias, the severity and the title from the check's `# METADATA`.

| ID | Older ID | Severity | Title | Deprecated |
| --- | --- | --- | --- | --- |
| `KSV-0001` | `KSV001` | MEDIUM | Can elevate its own privileges | — |
| `KSV-0002` | `KSV002` | LOW | Runtime/Default AppArmor profile not set | — |
| `KSV-0003` | `KSV003` | LOW | Default capabilities: some containers do not drop all | — |
| `KSV-0004` | `KSV004` | LOW | Default capabilities: some containers do not drop any | — |
| `KSV-0005` | `KSV005` | HIGH | SYS_ADMIN capability added | — |
| `KSV-0006` | `KSV006` | HIGH | hostPath volume mounted with docker.sock | — |
| `KSV-0007` | `KSV007` | LOW | Manages /etc/hosts | — |
| `KSV-0008` | `KSV008` | HIGH | Access to host IPC namespace | — |
| `KSV-0009` | `KSV009` | HIGH | Access to host network | — |
| `KSV-0010` | `KSV010` | HIGH | Access to host PID | — |
| `KSV-0011` | `KSV011` | LOW | CPU not limited | — |
| `KSV-0012` | `KSV012` | MEDIUM | Runs as root user | — |
| `KSV-0013` | `KSV013` | MEDIUM | Image tag ":latest" used | — |
| `KSV-0014` | `KSV014` | HIGH | Root file system is not read-only | — |
| `KSV-0015` | `KSV015` | LOW | CPU requests not specified | — |
| `KSV-0016` | `KSV016` | LOW | Memory requests not specified | — |
| `KSV-0017` | `KSV017` | HIGH | Privileged | — |
| `KSV-0018` | `KSV018` | LOW | Memory not limited | — |
| `KSV-0020` | `KSV020` | LOW | Runs with UID <= 10000 | — |
| `KSV-0021` | `KSV021` | LOW | Runs with GID <= 10000 | — |
| `KSV-0022` | `KSV022` | MEDIUM | Specific capabilities added | — |
| `KSV-0023` | `KSV023` | MEDIUM | hostPath volumes mounted | — |
| `KSV-0024` | `KSV024` | HIGH | Access to host ports | — |
| `KSV-0025` | `KSV025` | MEDIUM | SELinux custom options set | — |
| `KSV-0026` | `KSV026` | MEDIUM | Unsafe sysctl options set | — |
| `KSV-0027` | `KSV027` | MEDIUM | Non-default /proc masks set | — |
| `KSV-0028` | `KSV028` | LOW | Non-core volume types used. | — |
| `KSV-0030` | `KSV030` | LOW | Runtime/Default Seccomp profile not set | — |
| `KSV-0032` | `KSV032` | MEDIUM | All container images must start with the *.azurecr.io domain | yes |
| `KSV-0033` | `KSV033` | MEDIUM | All container images must start with a GCR domain | yes |
| `KSV-0034` | `KSV034` | MEDIUM | Container images from public registries used | yes |
| `KSV-0035` | `KSV035` | MEDIUM | All container images must start with an ECR domain | yes |
| `KSV-0036` | `KSV036` | MEDIUM | Protecting Pod service account tokens | — |
| `KSV-0037` | `KSV037` | MEDIUM | User resources should not be placed in kube-system namespace | — |
| `KSV-0038` | `KSV038` | MEDIUM | Selector usage in network policies | — |
| `KSV-0039` | `KSV039` | LOW | limit range usage | — |
| `KSV-0040` | `KSV040` | LOW | resource quota usage | — |
| `KSV-0041` | `KSV041` | CRITICAL | Manage secrets | — |
| `KSV-0042` | `KSV042` | MEDIUM | Delete pod logs | — |
| `KSV-0043` | `KSV043` | CRITICAL | Do not allow impersonation of privileged groups | — |
| `KSV-0044` | `KSV044` | CRITICAL | No wildcard verb and resource roles | — |
| `KSV-0045` | `KSV045` | CRITICAL | No wildcard verb roles | — |
| `KSV-0046` | `KSV046` | CRITICAL | Manage all resources | — |
| `KSV-0047` | `KSV047` | HIGH | Do not allow privilege escalation from node proxy | — |
| `KSV-0048` | `KSV048` | MEDIUM | Manage Kubernetes workloads and pods | — |
| `KSV-0049` | `KSV049` | MEDIUM | Manage configmaps | — |
| `KSV-0050` | `KSV050` | CRITICAL | Do not allow privilege escalation via RBAC resources | — |
| `KSV-0051` | `KSV051` | HIGH | Do not allow role binding creation and association with privileged role/clusterrole | — |
| `KSV-0052` | `KSV052` | HIGH | Do not allow role to create ClusterRoleBindings and association with privileged role | — |
| `KSV-0053` | `KSV053` | HIGH | Exec into Pods | — |
| `KSV-0054` | `KSV054` | HIGH | Do not allow attaching to shell on pods | — |
| `KSV-0055` | `KSV055` | LOW | Do not allow users in a rolebinding to add other users to their rolebindings | — |
| `KSV-0056` | `KSV056` | HIGH | Manage Kubernetes networking | — |
| `KSV-0102` | `KSV102` | CRITICAL | Tiller Is Deployed | — |
| `KSV-0103` | `KSV103` | MEDIUM | Access to host process | — |
| `KSV-0104` | `KSV104` | MEDIUM | Seccomp policies disabled | — |
| `KSV-0105` | `KSV105` | LOW | Containers must not set runAsUser to 0 | — |
| `KSV-0106` | `KSV106` | LOW | Container capabilities must only include NET_BIND_SERVICE | — |
| `KSV-0107` | `KSV107` | LOW | The deprecated 'apiVersion' and 'kind' should not be used | — |
| `KSV-0108` | — | HIGH | Service with External IP | — |
| `KSV-0109` | — | HIGH | ConfigMap with secrets | — |
| `KSV-0110` | `KSV110` | LOW | Workloads in the default namespace | — |
| `KSV-0111` | `KSV111` | MEDIUM | User with admin access | — |
| `KSV-0112` | `KSV112` | CRITICAL | Manage all resources at the namespace | — |
| `KSV-0113` | `KSV113` | MEDIUM | Manage namespace secrets | — |
| `KSV-0114` | `KSV114` | CRITICAL | Manage webhookconfigurations | — |
| `KSV-0115` | `KSV115` | CRITICAL | Manage EKS IAM Auth ConfigMap | — |
| `KSV-0116` | `KSV116` | LOW | Runs with a root primary or supplementary GID | — |
| `KSV-0117` | `KSV117` | MEDIUM | Prevent binding to privileged ports | — |
| `KSV-0118` | `KSV118` | HIGH | Default security context configured | — |
| `KSV-0119` | `KSV119` | HIGH | NET_RAW capability added | — |
| `KSV-0120` | `KSV120` | HIGH | SYS_MODULE capability added | — |
| `KSV-0121` | `KSV121` | HIGH | Kubernetes resource with disallowed volumes mounted | — |
| `KSV-0122` | `KSV122` | CRITICAL | Anonymous user access binding | — |
| `KSV-0123` | `KSV0123` | CRITICAL | system:masters group access binding | — |
| `KSV-0124` | — | HIGH | Gatekeeper repo reference is ambiguously open-ended | — |
| `KSV-0125` | `KSV0125` | MEDIUM | Restrict container images to trusted registries | — |
| `KSV-01010` | — | MEDIUM | ConfigMap with sensitive content | — |
| `KSV-01011` | `KSV01011` | CRITICAL | system:authenticate group access binding | — |

## Checkov

- **Release:** 3.4.14, 2026-12-01. Apache-2.0. 60 releases in 2026.
- **Rules:**
  - 113 distinct `CKV_K8S_*` IDs in 115 Python files under `checkov/kubernetes/checks/resource/k8s/` (`bridgecrewio/checkov@3.4.14`).
  - 6 graph checks under `checkov/kubernetes/checks/graph_checks/`. Their files: ImpersonatePermissions, ModifyServicesStatus, NoCreateNodesProxyOrPodsExec, ReadAllSecrets, RequireAllPodsToHaveNetworkPolicy, RoleBindingPE.
  - `--list` prints the checks.
  - Digest pinning is `CKV_K8S_43` "Image should use digest".
  - Some IDs check kube-apiserver and kubelet flags rather than workload manifests; for example, `CKV_K8S_70` is "Ensure that the --token-auth-file argument is not set".
- **Frameworks:** `kubernetes`, `helm` and `kustomize`.
  - The Helm runner shells out to `helm` (`checkov/helm/runner.py:209`).
  - It blocks remote dependency repositories unless they match the `CHECKOV_HELM_ALLOWED_REMOTE_REPOS` allowlist (`checkov/helm/runner.py:97-102`).
  - The Kustomize runner skips a build that has blocked remote references (`checkov/kustomize/runner.py:631`).
- **Config:** `--check` and `--skip-check` (mutually exclusive, `checkov/main.py:445`), `--framework` and `--skip-framework`. A config file can set the same keys (`checkov/common/util/ext_argument_parser.py:101-102`).
- **Output:** `cli`, `csv`, `cyclonedx`, `cyclonedx_json`, `json`, `junitxml`, `github_failed_only`, `gitlab_sast`, `sarif`, `spdx` (`checkov/common/runners/runner_registry.py:65-76`).
- **Inline suppression:**
  - Comments matching `(checkov:skip=|bridgecrew:skip=|cortex:skip=)` with optional IDs and a reason (`checkov/common/comment/enum.py:3`).
  - Annotations whose key contains `checkov.io/skip`, `bridgecrew.io/skip` or `cortex.io/skip`, with the value `<ID>=<reason>` (`checkov/kubernetes/kubernetes_utils.py:27, 100-104`).
  - A missing reason is recorded as "No comment provided".
  - The argument parser has no flag that turns suppressions off. Its only mention of suppressions is in the `--skip-download` help (`ext_argument_parser.py:373-377`).
- **Offline:** `--skip-download` stops downloads from Prisma Cloud (`ext_argument_parser.py:373`).
- **Distribution:** the GitHub release has no assets. The README installs it with `pip3 install checkov` (line 77), `brew install checkov` (line 98) or `docker pull bridgecrew/checkov` (line 196).

## conftest

- **Release:** v0.71.1, 2026-10-06. Apache-2.0 per its `LICENSE` file.
- **Rules:** none built in. It evaluates user Rego against parsed files. `conftest verify` runs Rego unit tests.
  - `conftest pull` fetches policies from URLs or OCI registries (`open-policy-agent/conftest@v0.71.1:internal/commands/pull.go:31-43`).
  - `conftest test --update` re-fetches them (`internal/commands/test.go:60-63`).
- **Output:** `stdout`, `json`, `tap`, `table`, `junit`, `github`, `azuredevops`, `sarif` (`output/output.go:33-40`).
  - A result has a location only when the rule's result object carries a `_loc` field (`output/result.go:12, 30, 55`).
  - SARIF writes a region only when that location exists (`output/sarif.go:94-97`).
- **Exceptions:** Rego rules named `exception`, queried as `data.<namespace>.exception[_][_] == "<rule>"` (`policy/engine.go:353`). There is no annotation syntax.
- **Offline:** offline unless `pull` or `--update` is used.
- **Distribution:**
  - Archives, `.deb` and `.rpm` packages.
  - A `.sbom.json` for each archive.
  - `checksums.txt`. No signatures.

## Kyverno CLI

- **Release:** v1.20.0, 2026-11-12. Apache-2.0. 39 releases in 2026.
- **Rules:** none built in. It applies the policies it is given; the Kyverno project keeps a separate library in `kyverno/policies`.
- **Policy kinds:** `kyverno apply` loads the following (`kyverno/kyverno@v1.20.0:cmd/cli/kubectl-kyverno/commands/apply/command.go:309-321`):
  - ValidatingAdmissionPolicy and its bindings.
  - MutatingAdmissionPolicy and its bindings.
  - Kyverno's ValidatingPolicy, ImageValidatingPolicy, GeneratingPolicy, DeletingPolicy and MutatingPolicy.
  - Envoy and HTTP authorization policies.
- **Offline ValidatingAdmissionPolicy:**
  - VAP evaluation calls `admissionpolicy.Validate(..., !p.Cluster)` (`cmd/cli/kubectl-kyverno/processor/policy_processor.go:463-472`). The last argument is true when `--cluster` is not set.
  - `--parameter-resource` supplies parameter objects for VAP and MAP (`apply/command.go:260`).
  - Fixtures for this case live under `test/cli/test-validating-admission-policy/` and `test/cli/test-mutating-admission-policy/`.
- **Testing:** `kyverno test` reads `kyverno-test.yaml` by default and filters cases with `--test-case-selector` (`commands/test/command.go:50-59`).
  - Its output formats are `json`, `yaml`, `markdown` and `junit` (`:53`).
  - `--require-tests` fails when no tests are found (`:58`).
- **Exceptions:**
  - PolicyException documents count only when passed with `--exception` (`apply/command.go:261-262`), or when one of three flags is set: `--exceptions-with-resources`, `--exceptions-within-resources`, `--exceptions-within-policies`.
  - All three flags default to `false` (`:264-266`).
  - `--generate-exceptions` writes an exception per violation (`:267`).
  - The CLI has no annotation-based skip.
- **Offline:** offline unless these flags are used:
  - `--cluster` (`:231`).
  - `--registry` (`:246`), "access the image registry using local docker credentials".
  - `--git-branch` (`:249`).
- **Output:** policy reports in `json` or `yaml`, or `table` for evaluation results (`:243`). No SARIF.
- **Distribution:** `checksums.txt`, a `.sigstore.json` bundle for every asset, and CycloneDX SBOMs. The CLI ships as archives for Darwin, Linux and Windows.

## Pluto

- **Release:** v5.24.7, 2026-12-10. Apache-2.0.
- **Rules:**
  - `versions.yaml` lists 112 deprecated or removed `apiVersion`/`kind` entries, each with `deprecated-in`, `removed-in`, `replacement-api` and `component` (`FairwindsOps/pluto@v5.24.7:versions.yaml`).
  - The file is embedded in the binary (`embed.go:10`).
  - Default targets are `k8s: v1.25.0`, `istio: v1.11.0` and `cert-manager: v1.5.3` (`versions.yaml:725-728`).
  - `pluto list-versions` prints the list (`cmd/root.go:448`).
- **Config:** these flags (`cmd/root.go:87-94`):
  - `--target-versions`, for example `k8s=v1.33.0`: "This flag supersedes all defaults in version files".
  - `--ignore-deprecations` (exit 2) and `--ignore-removals` (exit 3).
  - `--only-show-removed`.
- **Commands** (`cmd/root.go:298-387`):
  - `detect-files` reads a directory.
  - `detect` reads a file or stdin.
  - `detect-helm` reads Helm releases "(in cluster)".
  - `detect-api-resources` and `detect-all-in-cluster` read a live cluster.
- **Output:** `normal`, `wide`, `custom`, `json`, `yaml`, `markdown`, `csv` (`cmd/root.go:94`). Results name the file, not a line.
- **Offline:** `detect-files` and `detect` are offline.
- **Distribution:** archives, `checksums.txt`, and a `.sigstore.json` bundle for every asset.

## Helm (`helm lint`, `helm template`)

- **Release:** v4.3.3, 2026-12-06. Apache-2.0.
- **Rules:** `helm lint` has no rule IDs. It runs these rule groups in order (`helm/helm@v4.3.3:pkg/chart/v2/lint/lint.go:58-67`), each finding marked INFO, WARNING or ERROR:
  - **Chartfile**, `rules/chartfile.go:39-70`: name, API version, version and appVersion types, SemVer, maintainers, sources, icon, type, dependencies. SemVer v2 strictness is a WARNING.
  - **Values**, `rules/values.go:39-45`.
  - **Templates**, `rules/template.go:91-199`:
    - Each file renders.
    - Allowed extensions.
    - Top indent level.
    - YAML parses.
    - `metadata.name`.
    - Deprecated APIs for `--kube-version`, as a WARNING (`:196`).
    - Selector matches.
    - List annotations.
  - **Dependencies**, `rules/dependencies.go:33-39`.
  - **CRDs**, `rules/crds.go:44-84`.
  - Charts with `apiVersion: v3` have their own lint package under `internal/chart/v3/lint/`.
- **values.schema.json:**
  - `helm lint` validates values against `values.schema.json` only when the file exists. An empty or missing schema returns early (`rules/values.go:70-75`).
  - `--skip-schema-validation` turns schema validation off (`pkg/cmd/lint.go:150`).
  - The validator library is `github.com/santhosh-tekuri/jsonschema/v6 v6.0.3` (`go.mod:32`).
- **Lint flags** (`pkg/cmd/lint.go:147-151`):
  - `--strict`, "fail on lint warnings".
  - `--with-subcharts`.
  - `--quiet`.
  - `--skip-schema-validation`.
  - `--kube-version`.
- **Template flags** (`pkg/cmd/template.go:204-213`):
  - `--show-only`.
  - `--output-dir`.
  - `--include-crds`.
  - `--skip-tests`.
  - `--is-upgrade`.
  - `--kube-version`.
  - `--api-versions`.
  - `--release-name`.
  - `--validate` is registered with the help text "deprecated" (`:206`).
- **Output:** text only.
- **Distribution:**
  - Release notes link archives on `get.helm.sh`, each with a `.sha256sum` file.
  - The GitHub release holds PGP signatures (`.asc`) for each archive and for its `.sha256` and `.sha256sum` files.

## chart-testing (`ct`)

- **Release:** v3.15.0, 2026-10-06. Apache-2.0.
- **What `ct lint` runs,** in order (`helm/chart-testing@v3.15.0:pkg/chart/chart.go:463-510`):
  1. A chart version increment check.
  2. Yamale against `Chart.yaml`.
  3. yamllint on `Chart.yaml`, `values.yaml` and each `ci/*-values.yaml`.
  4. Maintainer validation.
  5. `additional-commands`.
  6. `helm lint` once per values file.
- **External tools:**
  - `yamllint` and `yamale` are run as external processes (`pkg/tool/linter.go:30, 34`).
  - yamllint is GPL-3.0 and Yamale is MIT, according to the GitHub API.
  - The `Dockerfile` installs both on Alpine, with Yamale pinned at 6.0.0, plus `kubectl` v1.32.0 and `helm` v3.16.4 (`Dockerfile:1-35`).
- **CI values files:** a chart is linted and installed once for each `ci/*-values.yaml` (`pkg/chart/chart.go:193, 244`).
- **Flags with defaults** (`ct/cmd/lint.go:56-74`):
  - `validate-maintainers=true`.
  - `check-version-increment=true`.
  - `validate-chart-schema=true`.
  - `validate-yaml=true`.
  - `lint-conf`, `chart-yaml-schema` and `additional-commands`.
- **Maintainer validation:** sends an HTTP `HEAD` to `https://<git host>/<maintainer name>` and fails on any status other than 200 (`pkg/tool/account.go:28-41`).
- **`ct install`:** installs changed charts into the cluster in the current kube context.
- **Output:** text only.
- **Offline:**
  - `ct lint` needs network for maintainer validation and for remote chart dependencies.
  - It diffs against the target branch of a git remote.
- **Distribution:**
  - Archives with `.sigstore.json` bundles and SBOMs.
  - `checksums.txt` with its own bundle.
  - The `helm/chart-testing-action` GitHub Action is at v2.9.0 (2026-10-09).

## Other tools

Tools that are archived, unmaintained, or outside the list above. Status read from the GitHub API on 2026-12-13.

| Tool | Last release | Repository status | Note |
| --- | --- | --- | --- |
| kubeval (`instrumenta/kubeval`) | v0.16.1, 2021-03-30 | not archived | The README says: "NOTE: This project is no longer maintained, a good replacement is kubeconform". |
| Datree (`datreeio/datree`) | 1.9.19, 2023-07-23 | archived | The README says: "Since July 2023, the commercial company that supports and actively maintains this project has been closed." |
| kubectl-validate (`kubernetes-sigs/kubectl-validate`) | v0.0.4, 2024-05-29 | not archived, last push 2026-10-14 | — |
| kubeaudit (`Shopify/kubeaudit`) | — | archived, last push 2024-08-21 | The README marks it planned for deprecation. |
| kubesec (`controlplaneio/kubesec`) | v2.15.0, 2026-10-08 | not archived | — |
| helm-unittest (`helm-unittest/helm-unittest`) | v1.3.0, 2026-11-27 | not archived | Helm plugin that renders templates and asserts on the output, with no cluster. |

The README quotes come from the pages listed in [practitioners.md](practitioners.md) (entries P3, P4 and P8).

## Overlap

The check in each tool for the same manifest practice. IDs are from the releases above. "—" means none of that tool's built-in checks matches the practice. Kubescape IDs come from the regolibrary `controls` asset of 2026-10-20.

| Practice | kube-linter | kube-score | Polaris | Trivy | Checkov | Kubescape | Other |
| --- | --- | --- | --- | --- | --- | --- | --- |
| Schema validity of each object | `schema-validation` (not default) | — | — | — | — | — | kubeconform; `helm lint` checks only that YAML parses |
| Deprecated or removed `apiVersion` | `no-extensions-v1beta` | `stable-version` | — | `KSV-0107` | — | — | Pluto; `helm lint` deprecation warning; kubeconform finds no schema for a removed API at a pinned `-kubernetes-version` |
| Image tag missing or `latest` | `latest-tag` | `container-image-tag` | `tagNotSpecified` | `KSV-0013` | `CKV_K8S_14` | `C-0075` (pull policy on `latest` tag) | — |
| Image pinned by digest | — (custom check with `latest-tag` template) | — | — | — | `CKV_K8S_43` | `C-0306` | — |
| CPU and memory requests/limits | `unset-cpu-requirements`, `unset-memory-requirements` | `container-resources` | `cpuRequestsMissing`, `cpuLimitsMissing`, `memoryRequestsMissing`, `memoryLimitsMissing` | `KSV-0011`, `KSV-0015`, `KSV-0016`, `KSV-0018` | `CKV_K8S_10` to `CKV_K8S_13` | `C-0004`, `C-0009`, `C-0050` | — |
| Liveness and readiness probes | `no-liveness-probe`, `no-readiness-probe` (not default) | `pod-probes` | `livenessProbeMissing`, `readinessProbeMissing` | — | `CKV_K8S_8`, `CKV_K8S_9` | `C-0056`, `C-0018` | — |
| `runAsNonRoot` / non-root UID | `run-as-non-root` | `container-security-context-user-group-id` | `runAsRootAllowed` | `KSV-0012`, `KSV-0105` | `CKV_K8S_23`, `CKV_K8S_40` | `C-0013` | — |
| `readOnlyRootFilesystem` | `no-read-only-root-fs` | `container-security-context-readonlyrootfilesystem` | `notReadOnlyRootFilesystem` | `KSV-0014` | `CKV_K8S_22` | `C-0017` | — |
| `allowPrivilegeEscalation: false` | `privilege-escalation-container` | — | `privilegeEscalationAllowed` | `KSV-0001` | `CKV_K8S_20` | `C-0016` | — |
| Privileged container | `privileged-container` | `container-security-context-privileged` | `runAsPrivileged` | `KSV-0017` | `CKV_K8S_16` | `C-0057` | — |
| Capabilities: drop ALL, no NET_RAW | `drop-net-raw-capability` | — | `dangerousCapabilities`, `insecureCapabilities` | `KSV-0003`, `KSV-0022`, `KSV-0106`, `KSV-0119` | `CKV_K8S_28`, `CKV_K8S_37` | `C-0046` | — |
| Seccomp `RuntimeDefault` | — | `container-seccomp-profile` (optional) | `linuxHardening` (any of AppArmor, seccomp, SELinux or dropped capabilities) | `KSV-0030`, `KSV-0104` | `CKV_K8S_31` | `C-0210` | — |
| Host network, PID, IPC | `host-network`, `host-pid`, `host-ipc` | — | `hostNetworkSet`, `hostPIDSet`, `hostIPCSet` | `KSV-0009`, `KSV-0010`, `KSV-0008` | `CKV_K8S_19`, `CKV_K8S_17`, `CKV_K8S_18` | `C-0041`, `C-0038` | — |
| Pod selected by a NetworkPolicy | `non-isolated-pod` (not default) | `pod-networkpolicy` | `missingNetworkPolicy` | `KSV-0038` (NetworkPolicy selectors) | `RequireAllPodsToHaveNetworkPolicy` (graph) | `C-0260` | — |
| Service account token automount | — | — | `automountServiceAccountToken` | `KSV-0036` | `CKV_K8S_38` | `C-0034` | — |
| Secrets in environment variables | `env-var-secret`, `read-secret-from-env-var` | — | `sensitiveContainerEnvVar` | — | `CKV_K8S_35` | `C-0207` | — |
| Image pull policy `Always` | — | `container-image-pull-policy` | `pullPolicyNotAlways` | — | `CKV_K8S_15` | — | — |
| PodDisruptionBudget | `pdb-max-unavailable`, `pdb-min-available`, `pdb-unhealthy-pod-eviction-policy` | `deployment-has-poddisruptionbudget`, `statefulset-has-poddisruptionbudget` | `missingPodDisruptionBudget`, `pdbDisruptionsIsZero` | — | — | — | — |
| Replica count | `minimum-three-replicas` (not default) | `deployment-replicas` | `deploymentMissingReplicas` | — | — | — | — |
| Workloads in the default namespace | `use-namespace` (not default) | — | — | `KSV-0110` | `CKV_K8S_21` | `C-0061` | — |
