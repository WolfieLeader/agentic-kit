# Kubernetes kit

`kit check` checks every Kubernetes manifest and Helm chart of the repository, offline, against Kubernetes `v1.37.4`. The rule: what a check reports is fixed in the file, or excepted in `agentic-kit.yaml` with its reason. No comment or annotation in a manifest turns a check off.

## What runs

| Step | Tool | What it catches |
| --- | --- | --- |
| Render | Helm `v4.3.3` | `helm template` renders each chart once per values file the project names. A chart that does not render fails the step with Helm's message. |
| Chart lint | `helm lint --strict` | A Chart.yaml Helm cannot parse strictly, a version that is not SemVer, a dependency missing from `charts/`, an object name Kubernetes refuses. |
| Schemas | kubeconform `v0.8.0` | Every object, of manifests and renders, against the strict schema of its kind in Kubernetes `v1.37.4`: a misspelt or unknown field, a wrong type, a removed API version. A custom resource is checked against the schema of its CRD, when the repository holds the CRD. |
| Lint | kube-linter `v0.8.3` | The 18 checks [decisions.yaml](decisions.yaml) turns on, and none it adds by itself. |
| Pod Security | `k8s.io/pod-security-admission` `v0.37.4` | The restricted level of the Pod Security Standards, by the code the API server admits pods with. |
| Own checks | this package | Suppressions, a Service's container without a readiness probe, an unstated service account token, a chart without a strict values schema, a dependency version range, a duplicate object. A committed Secret is gitleaks' to report. |

Every check is decided in [decisions.yaml](decisions.yaml): the 63 of kube-linter, the 19 of Pod Security, and the 7 of the kit, each on or off with a reason. The tests fail when kube-linter or the Pod Security code gains or drops a check.

## Picks

| Job | Pick | Not used, and why |
| --- | --- | --- |
| Packaging | Helm charts and plain manifests | Kustomize: a `kustomization.yaml` fails the check. Commit the manifests it builds, or make a chart. |
| Schema validation | kubeconform, with schemas in this package | kube-linter's `schema-validation` skips a kind it has no schema for and fetches schemas from the network. kubeval's README says it is no longer maintained. |
| Policy lint | kube-linter | kube-score, Polaris, Kubescape, Trivy and Checkov overlap it and honor inline suppressions none of them can turn off for all (atlas [tools.md](../../atlases/kubernetes/tools.md)). |
| Pod security | the API server's own Pod Security code | kube-linter's checks of the same fields, which it splits differently and which are off. |

## Findings

A finding names the file, the object and, for a chart, the values file of the render:

```text
deploy/web.yaml:1: latest-tag: The container "web" is using an invalid container image, "nginx:latest". ... (Deployment/web)
chart/templates/deployment.yaml: no-read-only-root-fs: container "shop" does not have a read-only root file system: ... (Deployment/shop) [render: chart/values.yaml]
```

An object of a chart has no line: Helm does not keep the template's line.

When a check's fix is wrong in a known case, the finding names it, such as "a node agent that needs the host takes an exception with its reason" (see [How the checks were tried](#how-the-checks-were-tried)).

## The project file

```yaml
kubernetes:
  charts:
    - path: deploy/chart            # the chart's folder
      values: [deploy/values-prod.yaml, deploy/values-staging.yaml]
      release: shop                 # default: the chart's name
      namespace: shop               # default: Helm's
  skip:
    - path: ^kind/cluster\.yaml$    # a file with apiVersion and kind that is no Kubernetes object
      why: kind reads it to make the test cluster.
  exceptions:
    - check: pod-security/restrictedVolumes
      object: DaemonSet/logging/log-shipper   # Kind/name or Kind/namespace/name
      why: It reads the node's container logs from /var/log.
    - check: kubeconform
      path: ^deploy/monitoring/                # a pattern over the path
      why: The Prometheus Operator chart installs the ServiceMonitor CRD.
```

- A chart not listed renders once, with its own `values.yaml`. Each listed values file is one render, on top of `values.yaml`.
- An exception names a check, an object, a path or both, and a reason. It lifts that check's findings there and nowhere else.
- An exception that lifts nothing fails the check: what it excepted is gone, and so must it be.
- `suppression` cannot be excepted. An exception never lifts a whole check.
- A file in a `testdata` folder is test data and is not checked.

## What it finds manifests by

- A chart is a folder with a `Chart.yaml`. A chart in another chart's `charts/` folder renders with its parent; its own files are still checked.
- A manifest is a `.yaml` or `.yml` file outside every chart, with a document that has `apiVersion` and `kind`. A file that does not parse and has both at the top of a line is a manifest too, and kubeconform says why it does not parse.
- Objects in one folder, or in one render, are one group: a Service finds its pods, and a duplicate is found, within the group.

## How the checks were tried

Each check that is on was run over public code, and its fix applied as written: 67 charts and manifest folders from 9 repositories (podinfo, the Prometheus community charts, ingress-nginx, metrics-server, external-secrets, Traefik, Grafana's charts, the microservices demo and the Kubernetes examples). 12 did not render: a dependency missing from `charts/`, or a value the chart requires.

| Finding | What the fix broke | What changed |
| --- | --- | --- |
| hostNamespaces, hostPorts, privileged, restrictedVolumes, runAsUser, windowsHostProcess | Node exporters and log shippers read the host on purpose. | The finding names the node-agent case and the exception. |
| no-read-only-root-fs | ingress-nginx writes its configuration at run time. | The finding asks for an `emptyDir` where the container writes. |
| runAsNonRoot | An image whose user is root does not start. | The finding asks for `runAsUser` too. |
| capabilities_restricted | A server that binds port 80 needs `NET_BIND_SERVICE`. | The finding says to add it back. |
| latest-tag | The demo's images are names a deploy step tags. | The finding names that case's exception. |
| duplicate-object | The examples keep one file per cloud in one folder. | The finding says to give alternatives folders of their own. |
| kubeconform, no schema | A ServiceMonitor whose CRD another chart installs. | The finding names that case's exception. |

The run also found two bugs of the kit, each fixed with a fixture that fails without the fix: a template with more than one document, and a pod with a field of the wrong type.

## Limits

- Pod templates of custom resources, such as an Argo Rollout, are checked by their CRD's schema alone, not by Pod Security or kube-linter.
- An image is not required to be pinned by digest: a project's own images are tagged when they deploy, and 16 of 171 surveyed repositories pin any image by digest.
- Liveness probes are not required: the Kubernetes docs say they "should be used with caution", since a wrong one restarts healthy containers, and an application that exits when it breaks needs none.
- The schema repository has no schema for `CustomResourceDefinition` itself ([yannh/kubernetes-json-schema#39](https://github.com/yannh/kubernetes-json-schema/issues/39)): a CRD is read for the schemas of its kinds, and not validated.
- `helm dependency update` needs the network: dependencies are vendored into `charts/`, or the chart does not render.

## Upgrading a pin

1. Change the version in [decisions.yaml](decisions.yaml), and for the schemas the commit and folder of [yannh/kubernetes-json-schema](https://github.com/yannh/kubernetes-json-schema).
2. Install the pinned kube-linter, then run `go run ./cmd/refresh` in this folder. It rewrites [testdata/kube-linter-checks.json](testdata/kube-linter-checks.json) and the schema archive, byte for byte the same for the same commit.
3. Run the tests: a check kube-linter added or dropped fails until it is decided. For Pod Security, bump `k8s.io/pod-security-admission` in the root `go.mod`.
4. Update the pins in [tools/tools.tsv](../../tools/tools.tsv).
