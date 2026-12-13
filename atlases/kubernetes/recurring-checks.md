# Recurring checks

Practices that recur across published guidance, the tools, the surveyed repositories and the practitioner sources, with who states or runs each one.

Each item lists:

- **Guidance:** what the guidance sources below state, with the line in the pinned source.
- **Who:** what the [repository survey](repos.md) found. Counts out of 171 come from the sampled `values.yaml`, template and manifest files of the 171 repositories that had any (method in [repos.md](repos.md#detection)). Counts out of 303 are repositories in the code-search sample of kube-linter configs, each counted once ([repos.md](repos.md#kube-linter-configurations)).
- **Tools:** the matching built-in check in each tool is in the [overlap table](tools.md#overlap).
- **Stated by:** entries in [practitioners.md](practitioners.md) whose quote or summary states the practice. "—" means none of the 54 entries does.

## Guidance sources

All read on 2026-12-13. Line numbers refer to the pinned source.

| ID | Source | Version | Pinned source |
| --- | --- | --- | --- |
| G1 | [Kubernetes Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/) | website commit `9ae9a38` | [`pod-security-standards.md`](https://github.com/kubernetes/website/blob/9ae9a382993e4ff3809b32d7882189455fd7ec24/content/en/docs/concepts/security/pod-security-standards.md) |
| G2 | CIS Kubernetes Benchmark, section 5 "Kubernetes Policies", as encoded in kube-bench | kube-bench v0.17.0, `cis-2.0`; every control is "(Manual)" | [`cfg/cis-2.0/policies.yaml`](https://github.com/aquasecurity/kube-bench/blob/v0.17.0/cfg/cis-2.0/policies.yaml) |
| G3 | NSA/CISA Kubernetes Hardening Guidance, through the Kubernetes blog post on v1.0 (2021-10-05). The v1.2 PDF was not read. | v1.0 | [`nsa-cisa-hardening.md`](https://github.com/kubernetes/website/blob/9ae9a382993e4ff3809b32d7882189455fd7ec24/content/en/blog/_posts/2021/nsa-cisa-hardening.md) |
| G4 | Amazon EKS "Best Practices Guide", pod and image security | no date shown; commit `edc514f` | [`pods.adoc`](https://github.com/aws/aws-eks-best-practices/blob/edc514fac86518b50129401c0cffd1f7981d7ec5/latest/bpg/security/pods.adoc), [`image.adoc`](https://github.com/aws/aws-eks-best-practices/blob/edc514fac86518b50129401c0cffd1f7981d7ec5/latest/bpg/security/image.adoc) |
| G5 | AKS ["Developer best practices - Pod security"](https://learn.microsoft.com/en-us/azure/aks/developer-best-practices-pod-security) and the Deployment Safeguards policy initiative | page updated 2026-10-20; initiative v3.1.0, 27 policies | [`AKS_Safeguards.json`](https://github.com/Azure/azure-policy/blob/f00a11fea9d0ed9db48f9eed7d1fa04ff7a9810e/built-in-policies/policySetDefinitions/Kubernetes/AKS_Safeguards.json) |
| G6 | GKE ["Best practices for hardening your cluster's security"](https://docs.cloud.google.com/kubernetes-engine/docs/how-to/hardening-your-cluster) | last updated 2026-12-03 | the page |
| G7 | OpenShift security context constraints | openshift-docs commit `928dbea` (enterprise-4.22) | [`security-context-constraints-about.adoc`](https://github.com/openshift/openshift-docs/blob/928dbea28506cfdbac14cb98d09e16fb8af88218/modules/security-context-constraints-about.adoc) |
| G8 | Helm docs: the `chart_best_practices` pages, schema files, `helm lint` | Helm 4.3.3 docs, helm-www commit `841095a` | [`pods.md`](https://github.com/helm/helm-www/blob/841095a8a631fbd87c03639d3b91860d213231f4/docs/chart_best_practices/pods.md), [`charts.mdx`](https://github.com/helm/helm-www/blob/841095a8a631fbd87c03639d3b91860d213231f4/docs/topics/charts.mdx), [`helm_lint.md`](https://github.com/helm/helm-www/blob/841095a8a631fbd87c03639d3b91860d213231f4/docs/helm/helm_lint.md) |
| G9 | Kubernetes "Images" page, and the "Kubernetes Configuration Good Practices" blog (2025-11-25, Kirti Goyal) | website commit `9ae9a38` | [`images.md`](https://github.com/kubernetes/website/blob/9ae9a382993e4ff3809b32d7882189455fd7ec24/content/en/docs/concepts/containers/images.md), [`index.md`](https://github.com/kubernetes/website/blob/9ae9a382993e4ff3809b32d7882189455fd7ec24/content/en/blog/_posts/2025/kubernetes-configuration-best-practices/index.md) |

## Container security context

1. **Run as non-root.**
   - Guidance:
     - G1 Restricted, L402: "Containers must be required to run as non-root users."
     - G2 5.2.7 (L381): "Minimize the admission of root containers".
     - G3 L89-90: "The guide recommends setting non-root user at build time instead of relying on setting `runAsUser` at runtime in your Pod spec."
     - G4 `pods.adoc` L530: "Do not run processes in containers as root".
     - G5: "pods should run as a defined user or group and not as root."
   - Who: `runAsNonRoot: true` in 107 of 171 repositories.
   - Turned off: 90 of 303 kube-linter repositories exclude `run-as-non-root`, and 12 repositories set its ignore annotation. One stated reason: "Don't alert if containers don't explicitly define 'runAsNonRoot: true' (OpenShift default)".
   - Stated by: P7, P11, P26, P38.
2. **Read-only root filesystem.**
   - Guidance:
     - G4 `pods.adoc` L766-768: "Configuring your images with a read-only root file system prevents an attacker from overwriting a binary on the file system that your application uses."
     - G3 L132 says the guidance "highlights an often overlooked feature `readOnlyRootFileSystem`".
     - G7 L189: a custom SCC can restrict "`readOnlyRootFilesystem` to `true`".
     - G1 has no control for it.
   - Who: `readOnlyRootFilesystem: true` in 91 of 171 repositories.
     - actions/actions-runner-controller turns on kube-score's optional `container-security-context-readonlyrootfilesystem` test.
     - stakater/Reloader accepts Trivy's `KSV-0014` with `exp:2027-03-01`.
   - Turned off: `no-read-only-root-fs` is the most-excluded kube-linter check: 126 of 303 repositories exclude it, and 15 repositories set its ignore annotation. Reasons are quoted in [repos.md](repos.md#kube-linter-configurations).
   - Stated by: P26.
3. **`allowPrivilegeEscalation: false`.**
   - Guidance:
     - G1 Restricted, L386: "Privilege escalation (such as via set-user-ID or set-group-ID file mode) should not be allowed."
     - G2 5.2.6 (L346): "Minimize the admission of containers with allowPrivilegeEscalation".
     - G4 `pods.adoc` L688, heading: "Do not allow privileged escalation".
     - G5: "allowPrivilegeEscalation defines if the pod can assume root privileges. Design your applications so this setting is always set to false."
     - G7 L176, for `restricted-v2`: "`allowPrivilegeEscalation` must be unset or set to `false` in security contexts."
   - Who: `allowPrivilegeEscalation: false` in 102 of 171 repositories.
   - Turned off: 12 of the 22 repositories with Checkov skip annotations skip `CKV_K8S_20`.
   - Stated by: P26.
4. **Drop all capabilities.**
   - Guidance:
     - G1 Restricted, L466-467: "Containers must drop `ALL` capabilities, and are only permitted to add back the `NET_BIND_SERVICE` capability."
     - G7 L173, for `restricted-v2`: "`ALL` capabilities are dropped from containers."
     - G2 5.2.8 (L389) and 5.2.9 (L397) cover `NET_RAW` and added capabilities.
   - Who: `drop:` with `ALL` in 93 of 171 repositories.
   - Stated by: P37.
5. **Seccomp `RuntimeDefault`.**
   - Guidance:
     - G1 Baseline, L290: "Seccomp profile must not be explicitly set to `Unconfined`."
     - G1 Restricted, L441: "Both the `Unconfined` profile and the absence of a profile are prohibited."
     - G2 5.6.2 (L490) is titled "Ensure that the seccomp profile is set to docker/default in your Pod definitions"; its remediation example sets `type: RuntimeDefault`.
     - G7 L175, for `restricted-v2`: "`seccompProfile` is set to `runtime/default` by default."
   - Who: `type: RuntimeDefault` in 75 of 171 repositories. The pattern also matches AppArmor's `RuntimeDefault`.
   - Stated by: —.
6. **No privileged containers, host namespaces, `hostPath` or `hostPort`.**
   - Guidance:
     - G1 Baseline: "Sharing the host namespaces must be disallowed." (L78), "Privileged Pods disable most security mechanisms and must be disallowed." (L95), "HostPath volumes must be forbidden." (L141), "HostPorts should be disallowed entirely (recommended) or restricted to a known list" (L155).
     - G2 5.2.2-5.2.5, 5.2.11 and 5.2.12 (L225-423).
     - G4 `pods.adoc` L550: "Never run Docker in Docker or mount the socket in the container".
     - G9 blog L98: "Avoid `hostPort` and `hostNetwork` unless absolutely necessary".
   - Who:
     - Of the 303 kube-linter repositories, 26 add `privileged-container` to an include list; 20 add `host-network` and 20 add `docker-sock`.
     - prometheus-operator/kube-prometheus exempts node-exporter from Kubescape's "Container hostPort", "Host PID/IPC privileges" and "HostNetwork access" controls.
   - Stated by: —.
7. **Pod Security Admission on namespaces.**
   - Guidance:
     - G4 `pods.adoc` L494-495: "multiple PSA modes (audit, enforce, warn) should be used."
     - G6: "use an admission controller like Policy Controller or the PodSecurity admission controller to review incoming API requests and enforce policies on those requests."
     - G2 5.2.1 (L217): "Ensure that the cluster has at least one active policy control mechanism in place".
   - Who: `pod-security.kubernetes.io/enforce` appears in the sampled files of 5 of 171 repositories: NVIDIA/gpu-operator, kubeflow/spark-operator, open-policy-agent/gatekeeper, percona/percona-helm-charts, projectcalico/calico. Namespaces are mostly created outside charts, so the sample sees few of them.
   - Stated by: P31, P32, P33, P34, P35, P36.

## Resources and health

8. **CPU and memory requests and limits.**
   - Guidance:
     - G4 `pods.adoc` L597, heading: "Set requests and limits for each container to avoid resource contention and DoS attacks".
     - G5: the Safeguards initiative includes `containerResourceRequests`.
     - G3 L276: "In addition to configuring ResourceQuotas and limits, consider restricting how many process IDs (PIDs) a given Pod can use".
   - Who: `requests` with cpu or memory in 111 of 171 repositories, `limits` in 104. Of the 141 repositories with a sampled `values.yaml`, 88 ship `resources: {}`.
   - Turned off:
     - 102 of 303 kube-linter repositories exclude `unset-cpu-requirements`, and 94 exclude `unset-memory-requirements`.
     - 5 repositories pass kube-score `--ignore-container-cpu-limit`.
     - `CKV_K8S_11` "CPU limits should be set" is the most-skipped Checkov ID (13 of 22 repositories).
     - Reasons include "Karpenter handles resource-based scheduling via NodePools" and "qontract-server does not set cpu limits as it is harmful for its performance".
   - Stated by: P11.
9. **Liveness and readiness probes.**
   - Guidance: G5, where the Safeguards initiative includes `ensureProbesConfiguredInKubernetesCluster`.
   - Who: `livenessProbe` in 139 of 171 repositories, `readinessProbe` in 138.
   - Turned off: 21 of 197 kube-score workflow repositories ignore `pod-probes`; 11 repositories set kube-linter's `no-liveness-probe` annotation and 12 set `no-readiness-probe`. One annotation value: "probes not required on Job pods".
   - Stated by: —.
10. **PodDisruptionBudgets and replica counts.**
    - Guidance: none of G1-G9 names it.
    - Who: 97 of 174 repositories have a YAML or template file named for a PodDisruptionBudget (`poddisruptionbudget` or `pdb` in the file name).
    - Turned off:
      - 18 of 197 kube-score workflow repositories ignore `deployment-has-poddisruptionbudget`.
      - 60 of 303 kube-linter repositories exclude `minimum-three-replicas`, and it is the most-used ignore annotation (20 repositories).
      - One annotation value: "This deployment uses 1 pod at times for cost saving purposes".
    - Stated by: —.

## Images

11. **No `latest` tag; a fixed tag or a digest.**
    - Guidance:
      - G8 `pods.md` L20-22: "A container image should use a fixed tag or the SHA of the image. It should not use the tags `latest`, `head`, `canary`, or other tags that are designed to be "floating"."
      - G9 `images.md` L115: "You should avoid using the `:latest` tag when deploying containers in production". L119: "Instead, specify a meaningful tag such as `v1.42.0` and/or a digest." L130-131: "Specifying an image by digest pins the code that you run".
      - G5: the Safeguards initiative includes `imagesDoNotUseLatest`.
      - G4 `image.adoc` L375, heading: "Use immutable tags with ECR".
    - Who: 16 of 171 repositories pin at least one image by `sha256` digest. Of the 141 with a sampled `values.yaml`, 12 pin a digest there and 19 more carry an empty `digest:` field.
    - Turned off:
      - 47 of 303 kube-linter repositories exclude `latest-tag`.
      - 18 of 197 kube-score workflow repositories ignore `container-image-tag`.
      - 12 of 22 Checkov-annotation repositories skip `CKV_K8S_14`.
      - Reasons: "We use :latest for many local/dev images"; "The development manifests deploy the staging image by its latest tag, releases pin a version, see hack/release.sh."
    - Stated by: P13, P21, P22, P29, P48, P49, P50.

## Charts

12. **`values.schema.json` for each chart.**
    - Guidance: G8 `charts.mdx` L923-929: "Validation occurs when any of the following commands are invoked:" `helm install`, `helm upgrade`, `helm lint`, `helm template`.
    - Who:
      - 99 of 813 charts have a schema. 30 of 141 chart-holding repositories have one for every chart and 20 for some.
      - 19 repositories run a schema generator.
      - 5 `ct` configs set `validate-chart-schema: false`.
    - Stated by: P47.
13. **chart-testing lint and install on a throwaway cluster.**
    - Guidance: none of G1-G9 names `ct`. G8 `helm_lint.md` L13-14: "If the linter encounters things that will cause the chart to fail installation, it will emit [ERROR] messages."
    - Who:
      - 70 of 174 repositories run `ct`, and 57 of them also create a kind cluster.
      - `validate-maintainers: false` appears in `ct` configs of 14 surveyed repositories, and in 92 of 100 code-search `ct.yaml` files that set the key.
      - `helm lint` runs in 50 repositories; 11 pass `--strict` (G8 `helm_lint.md` L34: "fail on lint warnings").
    - Stated by: P42, P44, P45, P46, P47.
14. **Template unit tests with helm-unittest.**
    - Who: 40 of 174 repositories. Three `ct` configs run `helm unittest` through `additional-commands`: PostHog/charts-clickhouse, jenkinsci/helm-charts, prometheus-community/helm-charts.
    - Stated by: P43.

## Validation in CI

15. **Schema validation of each object.**
    - Guidance: G9 blog L21: "make sure you are using the latest stable API version."
    - Who:
      - 16 of 174 repositories run kubeconform and 3 name kubeval, one of them only as an install target; 18 name either.
      - Code search reports 7,096 workflow files that mention kubeconform, and 2,764 with `kubeconform -strict`.
      - In the 228-repository workflow sample, 158 pass `-strict`, 77 pass `-ignore-missing-schemas` and 43 point `-schema-location` at the Datree CRDs catalog.
    - Stated by: P1, P3, P12.
16. **Validate the rendered output, not the template source.**
    - Who:
      - 16 of 174 repositories render and validate in the same CI or build file ([list](repos.md#tools)).
      - grafana/mimir keeps rendered "golden records" of the chart and runs conftest on them.
      - stakater/Reloader's Makefile: "trivy skips a chart whose dependencies are not vendored and still exits 0."
    - Stated by: P2, P9, P10, P51, P52, P53, P54.
17. **Policy as code in CI.**
    - Guidance: G6 and G2 5.2.1 name admission control; none of G1-G9 names a CI policy step.
    - Who: 16 of 174 repositories run a policy or security linter on Kubernetes files:
      - conftest: deliveryhero/helm-charts, kubernetes/k8s.io, grafana/mimir.
      - Kubescape: bitnami/charts, prometheus-operator/kube-prometheus.
      - Checkov: cowboysysop/charts, sourcegraph/deploy-sourcegraph-helm.
      - trivy config: openebs/openebs, stakater/Reloader.
      - kube-score: actions/actions-runner-controller.
      - kube-linter: kumahq/kuma, Kong/charts, kubernetes-sigs/kubebuilder (the last two from a Makefile).
      - Kubescape also runs in kubescape/helm-charts.
      - Kyverno CLI: kyverno/kyverno. gator: open-policy-agent/gatekeeper.
      - Per repository: the [repository table](repos.md#per-repository-table).
    - Code search reports, in workflow files: 2,636 with trivy `scan-type: config`, 1,096 and 461 for Checkov on Kubernetes and Helm, 600 for kubescape, 594 for kube-linter, 141-146 for `kyverno apply`, 85 for `polaris audit`.
    - Stated by: P6, P7, P12, P16, P18, P19, P20, P28.
18. **Policy at admission.**
    - Guidance:
      - G6: "use an admission controller like Policy Controller or the PodSecurity admission controller".
      - G4 `image.adoc` L417-418: "admit deployments only when the security metadata of the artifacts comply with the admission controller policies."
      - G3 L143-144: "running a scanner at deploy time as an admission controller".
    - Who: admission policy lives in clusters, which the survey does not see.
    - Stated by: P18, P23, P24, P25, P26, P27, P29, P30, P31, P50.
19. **Deprecated and removed API detection.**
    - Guidance: G9 blog L21: "make sure you are using the latest stable API version."
    - Who:
      - kubernetes-sigs/aws-load-balancer-controller runs `pluto detect-files -d .`.
      - 38 of 228 kubeconform workflow repositories pin `-kubernetes-version`.
      - Code search reports 95 workflow files with `pluto detect`.
    - Stated by: —.

## Network and API access

20. **A NetworkPolicy for each workload.**
    - Guidance:
      - G2 5.3.2 (L443): "Ensure that all Namespaces have NetworkPolicies defined".
      - G6: "control Pod-to-Pod network traffic by using NetworkPolicies, a service mesh, or both."
    - Who: 73 of 174 repositories have a YAML or template file with `networkpolicy` or `network-policy` in its name.
    - Turned off:
      - `pod-networkpolicy` is the kube-score test ignored most often, by 40 of 197 workflow repositories.
      - 44 of 303 kube-linter repositories exclude `non-isolated-pod`.
      - One reason: "non-isolated-pod requires every workload to ship its own NetworkPolicy."
    - Stated by: P40.
21. **No automatic service account token mount.**
    - Guidance:
      - G2 5.1.5 remediation (L128): "`automountServiceAccountToken: false`".
      - G2 5.1.6 (L132): "Ensure that Service Account Tokens are only mounted where necessary".
      - G4 `pods.adoc` L706-707: "For pods that do not need to access the Kubernetes API, you can disable the automatic mounting of a ServiceAccount token".
    - Who: `automountServiceAccountToken: false` in 29 of 171 repositories. prometheus-operator/kube-prometheus exempts six components from Kubescape's "Automatic mapping of service account" control.
    - Stated by: —.
22. **Secrets mounted as files, not environment variables.**
    - Guidance: G2 5.4.1 (L453): "Prefer using Secrets as files over Secrets as environment variables".
    - Who: 25 of 303 kube-linter repositories exclude `read-secret-from-env-var`.
    - Stated by: P39.

## Suppressions and gates

23. **A written reason, or an expiry, on each suppression.**
    - Who:
      - 113 of 303 kube-linter repositories put a comment next to at least one exclusion (433 reasons).
      - stakater/Reloader's `.trivyignore` gives each entry a reason and an `exp:` date: "Each entry says why, and expires so it is reviewed again."
      - prometheus-operator/kube-prometheus keeps its Kubescape exceptions in a named, per-component file.
      - Kubescape's `kubescape.io/skip-expiry` annotation and Trivy's `exp:` section put a date on an inline suppression ([tools.md](tools.md)).
    - Stated by: —.
24. **Score thresholds and ratchets.**
    - Who:
      - bitnami/charts scans the PR chart and `main` with Kubescape and fails when "Kubescape score has worsened"; a `skip-score` label skips the step.
      - prometheus-operator/kube-prometheus runs Kubescape with `--compliance-threshold 1`.
    - Stated by: P6 (Polaris `--set-exit-code-below-score`).
25. **Scans that report without failing the build.**
    - Who:
      - cowboysysop/charts sets Checkov `soft-fail: true`.
      - sourcegraph/deploy-sourcegraph-helm runs Checkov with `continue-on-error: true`.
      - kyverno/policies ships `disallow-latest-tag` with `validationActions: [Audit]` (P21).
    - Stated by: P21, P34, P35.
