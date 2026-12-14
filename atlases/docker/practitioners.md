# Practitioners

Sources outside repo configs that state a Dockerfile, Compose or image practice: standards, vendor and company docs, engineering blogs, project docs and tutorials.
Snapshot: 2026-12-13. Every page was fetched on that day.

- "Name in Who" is the name used in the "Who" lines of [recurring-checks.md](recurring-checks.md). Variants there, such as "CIS 4.1" or "Semgrep rule `privileged-service`", point to the same row.
- "Entries" are the numbered practices in recurring-checks.md that cite the source.
- "Date" is as printed on the page. "undated" means the fetched text shows no date. For a file on GitHub, the date is the commit date of the pinned commit.
- Quotes are verbatim from the fetched text. Quotes that contain "should" or "recommend" are the source's words.

## Standards and benchmarks

| Name in "Who" | Source | Author or org | Date | Entries | Quote (verbatim) |
| --- | --- | --- | --- | --- | --- |
| CIS | [CIS Docker Benchmark v1.6.0, as implemented in docker-bench-security](https://github.com/docker/docker-bench-security/tree/154869da6418089decf7e1ab0cfca0e1cdfc5c49) | Center for Internet Security; implementation by Docker | commit 154869d, 2026-06-04 | 1, 2, 5, 8, 9, 10, 12, 13, 14, 15, 17, 19, 20, 21, 22, 23, 24, 26, 31, 32, 35 | “Ensure that a user for the container has been created (Automated)” ([4.1](https://github.com/docker/docker-bench-security/blob/154869da6418089decf7e1ab0cfca0e1cdfc5c49/tests/4_container_images.sh#L13-L14)) |
| NIST SP 800-190 | [Application Container Security Guide](https://nvlpubs.nist.gov/nistpubs/SpecialPublications/NIST.SP.800-190.pdf) | NIST (Murugiah Souppaya, John Morello, Karen Scarfone) | September 2017 | 1, 2, 3, 5, 8, 14, 17, 23, 24, 26, 27, 28, 29, 31, 32, 34 | “Secrets should be stored outside of images and provided dynamically at runtime as needed.” |
| OWASP Docker Cheat Sheet | [Docker Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Docker_Security_Cheat_Sheet.html) | OWASP Cheat Sheet Series | undated | 3, 5, 6, 8, 9, 10, 12, 17, 19, 20, 21, 22, 23, 24, 25, 26, 28, 30, 31, 33, 35, 36 | “Mounting the socket read-only does not make the Docker API read-only” |
| OWASP Kubernetes Cheat Sheet | [Kubernetes Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Kubernetes_Security_Cheat_Sheet.html) | OWASP Cheat Sheet Series | undated | 1, 2, 5, 13, 23, 26, 28, 29 | “do not include OS package managers or shells in CIs” |
| OWASP CI/CD Cheat Sheet | [CI/CD Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/CI_CD_Security_Cheat_Sheet.html) | OWASP Cheat Sheet Series | undated | 20 | “If pipeline steps are executed in Docker image, avoid using the `--privileged` flag” |
| OWASP DevSecOps Guideline | [Container Scanning](https://owasp.github.io/DevSecOpsGuideline/2-Process/2-3-Build/2-3-3-Container-Security/2-3-3-1-Container-Scanning/) | OWASP DevSecOps Guideline | undated | 4, 5, 26, 27, 28, 30 | “Block on critical severity” |
| Kubernetes Pod Security Standards | [Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/) | Kubernetes | undated | 17, 19, 20, 22, 24 | “Containers must be required to run as non-root users.” |
| OpenSSF Scorecard | [docs/checks.md, Pinned-Dependencies](https://github.com/ossf/scorecard/blob/v5.7.0/docs/checks.md#L527) | OpenSSF | v5.7.0, 2026-11-19 | 4 | “For Dockerfiles used in building and releasing your project, pin dependencies by hash” |
| SLSA | [SLSA v1.1 security levels](https://slsa.dev/spec/v1.1/levels) | OpenSSF SLSA | undated | 33 | “Provenance showing how the package was built” |

## Vendor and company docs

| Name in "Who" | Source | Author or org | Date | Entries | Quote (verbatim) |
| --- | --- | --- | --- | --- | --- |
| Docker docs | [Building best practices](https://docs.docker.com/build/building/best-practices/) | Docker | undated | 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 16, 17, 18, 25, 30, 33, 35 | “rebuild your images regularly with updated dependencies” |
| Docker build checks | [Build checks reference](https://docs.docker.com/reference/build-checks/) | Docker | undated | 7, 16 | “Attempting to Copy file that is excluded by .dockerignore” |
| Docker Scout | [Policy Evaluation](https://docs.docker.com/scout/policy/) | Docker | undated | 2, 4, 17, 26, 27, 28, 30, 33 | “detects images configured to run as the root user” |
| Docker Hardened Images | [Docker Hardened Images](https://docs.docker.com/dhi/) | Docker | undated | 1, 5, 17, 30, 31, 33 | “Non-root execution: containers run as non-root by default” |
| Docker Engine security docs | [Docker Engine security](https://docs.docker.com/engine/security/) | Docker | undated | 17, 19, 21, 24, 31, 32 | “remove all capabilities except those explicitly required for their processes” |
| Docker Compose docs | [Manage secrets securely in Docker Compose](https://docs.docker.com/compose/how-tos/use-secrets/) | Docker | undated | 8 | “Docker Compose provides a way for you to use secrets without having to use environment variables to store information.” |
| Google Artifact Analysis | [Container scanning overview](https://docs.cloud.google.com/artifact-analysis/docs/container-scanning-overview) | Google Cloud | undated | 8, 28 | “continuously monitors the metadata for scanned images in Artifact Registry for new vulnerabilities” |
| Google Binary Authorization | [Binary Authorization overview](https://docs.cloud.google.com/binary-authorization/docs/overview) | Google Cloud | undated | 29, 32, 33 | “enforces deploy-time security controls” |
| Google Cloud GKE docs | [About container image digests](https://docs.cloud.google.com/kubernetes-engine/docs/concepts/about-container-images) | Google Cloud | undated | 4, 34 | “uniquely and immutably identifies a container image” |
| AWS EKS guide | [EKS best practices: Image security](https://docs.aws.amazon.com/eks/latest/best-practices/image-security.html) | AWS | undated | 1, 2, 6, 10, 11, 13, 17, 26, 27, 29, 30, 31, 32, 33, 34, 35 | “Using multi-stage builds is a way to create minimal images.” |
| Amazon ECR | [Scan images for software vulnerabilities](https://docs.aws.amazon.com/AmazonECR/latest/userguide/image-scanning.html) | AWS | undated | 28, 31, 34 | “automated, continuous scanning of your repositories” |
| Microsoft AKS docs | [Container image management and security in AKS](https://learn.microsoft.com/en-us/azure/aks/operator-best-practices-container-image-management) | Microsoft | updated 2026-10-20 | 5, 26, 29 | “Only deploy validated images.” |
| Microsoft Azure Container Registry | [Recommendations for tagging and versioning container images](https://learn.microsoft.com/en-us/azure/container-registry/container-registry-image-tag-version) | Microsoft | updated 2026-06-12 | 3, 6, 31, 32, 34 | “lock any deployed image tag” |
| Microsoft Defender for Cloud | [Container vulnerability assessment](https://learn.microsoft.com/en-us/azure/defender-for-cloud/agentless-vulnerability-assessment-azure) | Microsoft | updated 2026-10-09 | 28 | “Registry vulnerability assessment identifies vulnerabilities in container images stored in supported registries before deployment.” |
| Microsoft Containers Secure Supply Chain framework | [Introduction to the Containers secure supply chain framework](https://learn.microsoft.com/en-us/azure/security/container-secure-supply-chain/articles/container-secure-supply-chain-implementation/containers-secure-supply-chain-overview) | Microsoft | updated 2023-09-08 | 2 | “Offer approved container images for internal consumption including builds and deployments.” |
| Red Hat OpenShift docs | [OpenShift Container Platform 4.18: Creating images](https://docs.redhat.com/en/documentation/openshift_container_platform/4.18/html/images/creating-images) | Red Hat | undated | 2, 3, 5, 8, 10, 14, 16, 18, 23 | “Do not start multiple services, such as a database and SSHD, inside one container.” |
| GitHub docs | [Using artifact attestations to establish provenance for builds](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/use-artifact-attestations) | GitHub | undated | 30, 31, 32, 33 | “You can use GitHub Actions to generate artifact attestations that establish build provenance for artifacts such as binaries and container images.” |
| GitHub Dependabot | [Dependabot supported ecosystems and repositories](https://docs.github.com/en/code-security/reference/supply-chain-security/supported-ecosystems-and-repositories) | GitHub | undated | 4, 16, 36 | “maintainers of Docker images must add the org.opencontainers.image.source label to their Dockerfile” |
| Kubernetes docs | [Verify Signed Kubernetes Artifacts](https://kubernetes.io/docs/tasks/administer-cluster/verify-signed-artifacts/) | Kubernetes | last modified November 04, 2026 | 32 | “signatures can also be verified at deploy time using sigstore policy-controller admission controller” |
| GitLab | [Container scanning](https://docs.gitlab.com/user/application_security/container_scanning/) | GitLab | undated | 4, 5, 17, 26, 27, 30, 34 | “GitLab integrates with the Trivy security scanner to perform vulnerability static analysis in containers.” |
| GitLab | [Pipeline security](https://docs.gitlab.com/ci/pipeline_security/) | GitLab | undated | 4, 5, 17, 26, 27, 30, 34 | “Use SHA digests for Docker images whenever possible to ensure client-side integrity verification.” |
| GitLab | [Sec section analyzer development](https://docs.gitlab.com/development/sec/analyzer_development_guide/) | GitLab | undated | 4, 5, 17, 26, 27, 30, 34 | “The Dockerfile should use an unprivileged user with the name GitLab.” |
| Grafana Labs | [Configure a Grafana Docker image](https://grafana.com/docs/grafana/latest/setup-grafana/configure-docker/) | Grafana Labs | undated | 1, 15 | “Each edition is available with an Alpine, Ubuntu, or Distroless base image.” |
| Grafana Labs | [Tempo: Command line flags](https://grafana.com/docs/tempo/latest/set-up-for-tracing/setup-tempo/command-line-flags/) | Grafana Labs | undated | 1, 15 | “uses a distroless base image that doesn’t include a shell, curl, wget, or other utilities” |
| Grafana Labs | [Grafana Enterprise Metrics v2.13 release notes](https://grafana.com/docs/enterprise-metrics/latest/release-notes/v2-13/) | Grafana Labs | undated | 1, 15 | “The grafana/enterprise-metrics docker image is now based on gcr.io/distroless/static-debian12 image.” |
| Elastic | [Start a single-node Elasticsearch cluster in Docker](https://www.elastic.co/docs/deploy-manage/deploy/self-managed/install-elasticsearch-docker-basic) | Elastic | undated | 1, 31, 32 | “Then use Cosign to verify the Elasticsearch image’s signature.” |
| HashiCorp | [Vault on Kubernetes security considerations](https://developer.hashicorp.com/vault/tutorials/kubernetes/kubernetes-security-concerns) | HashiCorp | undated | 17 | “The default Vault container image runs as the non-root vault user” |
| Fly.io | [Working with Docker on Fly.io](https://docs.fly.io/blueprints/working-with-docker) | Fly.io | undated | 3, 7, 8, 10, 17, 26 | “Run as non-root. Use USER to limit container privileges.” |
| Chainguard | [Inspecting Chainguard Containers](https://www.chainguard.dev/docs/chainguard/containers/troubleshooting/inspecting-containers) | Chainguard | last updated 2026-10-08 | 1, 4, 5, 30, 31, 34 | “Note the tradeoff: a pinned digest stops receiving patches, because the whole point is that it never changes.” |
| Chainguard | [Overview of Chainguard Containers](https://www.chainguard.dev/docs/chainguard/containers/overview) | Chainguard | last updated 2026-12-11 | 1, 4, 5, 30, 31, 34 | “Automated nightly builds to ensure container images are completely up-to-date and contain all available security patches” |
| Chainguard | [Getting started with distroless container images](https://www.chainguard.dev/docs/chainguard/containers/concepts/getting-started-distroless) | Chainguard | undated | 1, 4, 5, 30, 31, 34 | “development (or -dev) images, which feature development tools like a shell or package manager” |
| Equinor AppSec | [Dockerfile linting](https://equinor.github.io/appsec/toolbox/guidelines/dockerfile-linting/) | Equinor AppSec | undated | 35 | “Linting will be part of the development lifecycle in both the local development environment and any CI process.” |

## Engineering and company blogs

| Name in "Who" | Source | Author or org | Date | Entries | Quote (verbatim) |
| --- | --- | --- | --- | --- | --- |
| Snyk | [10 Docker Security Best Practices](https://snyk.io/blog/10-docker-image-security-best-practices/) | Snyk (Liran Tal, Omer Levi Hevroni) | 2025-01-08 | 1, 3, 4, 6, 7, 8, 9, 16, 17, 26, 31, 35 | “only include the absolute minimum that your application requires” |
| Sysdig | [Top 21 Dockerfile best practices for container security](https://www.sysdig.com/learn-cloud-native/dockerfile-best-practices) | Sysdig | Dec 02, 2026 (as shown) | 1, 2, 5, 6, 7, 8, 9, 13, 15, 16, 17, 18, 19, 21, 26, 31, 34, 35 | “Tags can change unexpectedly, and at any moment.” |
| Aqua | [Top 22 Docker Security Best Practices: Ultimate Guide](https://www.aquasec.com/blog/docker-security-best-practices/) | Aqua Security (Rani Osnat) | July 1, 2021 | 1, 3, 6, 8, 9, 15, 16, 20, 21, 23, 25, 26, 27 | “Images with vulnerabilities that exceed a severity threshold should fail the build.” |
| Google Cloud blog | [7 Google best practices for building containers](https://cloud.google.com/blog/products/containers-kubernetes/7-best-practices-for-building-containers) | Google Cloud (Théo Chamley) | July 11, 2018 | 1, 2, 6, 14 | “include just your application in a distroless or scratch image” |
| GitHub blog | [Introducing Artifact Attestations–now in public beta](https://github.blog/news-insights/product-news/introducing-artifact-attestations-now-in-public-beta/) | GitHub (Trevor Rosen) | May 2, 2024 | 33 | “Artifact Attestations is powered by Sigstore” |
| Docker blog | [Intro Guide to Dockerfile Best Practices](https://www.docker.com/blog/intro-guide-to-dockerfile-best-practices/) | Docker (Tibor Vass) | Jul 2, 2019 | 1, 2, 3, 6, 10, 35 | “Do not use the latest tag.” |
| Docker blog | [Introducing Docker Build Checks](https://www.docker.com/blog/introducing-docker-build-checks/) | Docker (Colin Hemmings) | Jul 29, 2024 | 1, 2, 3, 6, 10, 35 | “to catch any regressions in your CI builds, add the following declarations to instruct the checks to generate errors” |
| Kubernetes blog | [Verifying Container Image Signatures Within CRI Runtimes](https://kubernetes.io/blog/2023/06/29/container-image-signature-verification/) | Kubernetes (Sascha Grunert) | June 29, 2023 | 32 | “The Kubernetes community has been signing their container image-based artifacts since release v1.24.” |
| Datadog Security Labs | [Container security fundamentals: Exploring containers as processes](https://securitylabs.datadoghq.com/articles/container-security-fundamentals-part-1/) | Datadog Security Labs (Rory McCune) | February 23, 2023 | 8, 17, 19 | “access a container’s environment variables, which often store secret information” |
| Datadog Security Labs | [Container security fundamentals part 3: Capabilities](https://securitylabs.datadoghq.com/articles/container-security-fundamentals-part-3/) | Datadog Security Labs (Rory McCune) | April 17, 2023 | 8, 17, 19 | “you can just drop all capabilities and it should work fine” |
| Microsoft .NET | [Secure your .NET cloud apps with rootless Linux Containers](https://devblogs.microsoft.com/dotnet/securing-containers-with-rootless/) | Microsoft .NET (Richard Lander) | March 21st, 2023 | 1, 17 | “Hosting containers as non-root aligns with principle of least privilege.” |
| Trail of Bits | [Understanding Docker container escapes](https://blog.trailofbits.com/2019/07/19/understanding-docker-container-escapes/) | Trail of Bits (Dominik Czarnota) | July 19, 2019 | 2, 5, 17, 19, 20, 21, 22, 24, 25, 36 | “Regularly rebuild your images to apply security patches.” |
| Trail of Bits | [30 new Semgrep rules: Ansible, Java, Kotlin, shell scripts, and more](https://blog.trailofbits.com/2024/01/17/30-new-semgrep-rules-ansible-java-kotlin-shell-scripts-and-more/) | Trail of Bits (Matt Schwager, Sam Alws) | January 17, 2024 | 2, 5, 17, 19, 20, 21, 22, 24, 25, 36 | “Service port is exposed on all interfaces” |
| Red Hat blog | [Introducing the Red Hat Universal Base Image](https://www.redhat.com/en/blog/introducing-red-hat-universal-base-image) | Red Hat (Scott McCarty) | March 31, 2026 (as shown) | 2 | “A product security team dedicated to making sure the same libraries and languages receive timely security fixes” |

## Project docs, specs and rule sets

| Name in "Who" | Source | Author or org | Date | Entries | Quote (verbatim) |
| --- | --- | --- | --- | --- | --- |
| hadolint | [hadolint README](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md) | hadolint project | v2.16.1, 2026-12-07 | 2, 3, 9, 10, 16, 17, 27, 35 | “Last user should not be root.” |
| Trivy | [trivy-checks `checks/docker`](https://github.com/aquasecurity/trivy-checks/tree/5d3d34e0664aaf3cf582ea04e67dfb36c39c9b0f/checks/docker) | Aqua Security | commit 5d3d34e, 2026-12-08 | 3, 8, 9, 10, 11, 14, 15, 16, 17, 35 | “Running containers with 'root' user can lead to a container escape situation.” |
| Checkov | [dockerfile resource scans (auto generated)](https://www.checkov.io/5.Policy%20Index/dockerfile.html) | Checkov (Bridgecrew, Palo Alto Networks) | undated | 3, 9, 10, 12, 14, 15, 16, 17, 35 | “Ensure that a user for the container has been created” |
| Semgrep | [semgrep-rules `yaml/docker-compose/security`](https://github.com/semgrep/semgrep-rules/tree/42b26ef1bb1f6335270e25cc27133deb16edd416/yaml/docker-compose/security) | Semgrep | commit 42b26ef, 2026-12-13 | 20, 21, 22, 23, 24, 36 | “Exposing host's Docker socket to containers via a volume.” |
| GoogleContainerTools distroless | [distroless README](https://github.com/GoogleContainerTools/distroless/blob/33072e7a2364b72d7f0eca96cc7486876bca1a80/README.md) | GoogleContainerTools | commit 33072e7, 2026-12-13 | 1, 17, 31, 32 | “Restricting what's in your runtime container to precisely what's necessary for your app is a best practice employed by Google” |
| Shopify kubeaudit | [kubeaudit README](https://github.com/Shopify/kubeaudit/blob/92c3147139a73eab8f6c9cbf9a1ee4d9c4196bd8/README.md) | Shopify | commit 92c3147, 2024-08-21 | 3, 17, 19, 20, 22, 23, 24 | “kubeaudit makes sure you deploy secure containers!” |
| Mozilla Dockerflow | [Dockerflow README](https://github.com/mozilla-services/Dockerflow/blob/8f8771b1ff54a563d46621c2c4c955877b6fd622/README.md) | Mozilla (mozilla-services) | commit 8f8771b, 2025-04-29 | 15, 17, 18 | “Create an app user with a UID of 10001 and is a member of the app group.” |
| Node.js docker-node | [Docker and Node.js Best Practices](https://github.com/nodejs/docker-node/blob/d196aa5a0585028bbda2d8d1e0ae8027f8874efe/docs/BestPractices.md) | Node.js Docker team | commit d196aa5, 2026-12-13 | 14, 17, 18 | “You want to run the container as an unprivileged user whenever possible.” |
| Docker Official Images | [docker-library/official-images README](https://github.com/docker-library/official-images/blob/4fa1c4ca85151740e81f57537624cfbdab814175/README.md) | Docker (docker-library) | commit 4fa1c4c, 2026-12-12 | 5, 10, 12, 19, 20 | “Actively rebuild for updates and security fixes” |
| Kubernetes SIG Release | [go-runner image README](https://github.com/kubernetes/release/blob/ad4751d164e89e16743ed2b06ac8d10ace08d5a9/images/build/go-runner/README.md) | Kubernetes SIG Release | commit ad4751d, 2026-12-09 | 1, 5, 30, 31, 33 | “wraps the gcr.io/distroless/static image” |
| Kubernetes SIG Release | [KEP-1729: Rebase Kubernetes Main Master and Node Images to Distroless/static](https://github.com/kubernetes/enhancements/blob/0401c21e513817f9488b979a6f344b0688e7b39c/keps/sig-release/1729-rebase-images-to-distroless/README.md) | Kubernetes SIG Release | commit 0401c21, 2026-12-11 | 1, 5, 30, 31, 33 | “Rebasing the k8s images to distroless/static can make the images thinner, safer and less vulnerable.” |
| Kubernetes SIG Release | [KEP-3031: Signing release artifacts](https://github.com/kubernetes/enhancements/blob/0401c21e513817f9488b979a6f344b0688e7b39c/keps/sig-release/3031-signing-release-artifacts/README.md) | Kubernetes SIG Release | commit 0401c21, 2026-12-11 | 1, 5, 30, 31, 33 | “cosign will be the tool of our choice” |
| Renovate | [Renovate docs: Docker](https://docs.renovatebot.com/docker/) | Renovate | undated | 4 | “We recommend that you pin your Docker images to an exact digest.” |
| Kyverno | [Verify images: Sigstore (1.18 docs)](https://release-1-18-0.kyverno.io/docs/policy-types/cluster-policy/verify-images/sigstore/) | Kyverno | undated | 4, 32 | “Using an image digest has the benefit of making image references immutable.” |
| Sigstore | [Signing Containers](https://docs.sigstore.dev/cosign/signing/signing_with_containers/) | Sigstore | undated | 4, 31, 32 | “You can use Cosign to sign containers with ephemeral keys by authenticating with an OIDC (OpenID Connect) protocol supported by Sigstore.” |
| Sigstore | [Kubernetes Policy Controller](https://docs.sigstore.dev/policy-controller/overview/) | Sigstore | undated | 4, 31, 32 | “resolves the image tags to ensure the image being ran is not different from when it was admitted” |
| Notary Project | [Notary Project documentation](https://notaryproject.dev/docs/) | Notary Project | undated | 31 | “a set of specifications and tools intended to provide a cross-industry standard for securing software supply chains” |

## Tutorials and guides

| Name in "Who" | Source | Author or org | Date | Entries | Quote (verbatim) |
| --- | --- | --- | --- | --- | --- |
| Python Speed | [The worst so-called "best practice" for Docker](https://pythonspeed.com/articles/security-updates-in-docker/) | Python Speed (Itamar Turner-Trauring) | 23 Mar 2021, updated 30 Jan 2026 | 5, 8, 11 | “first you install security updates, then you switch to another user” |
| Python Speed | [Don’t leak your Docker image’s build secrets](https://pythonspeed.com/articles/docker-build-secrets/) | Python Speed (Itamar Turner-Trauring) | 21 Apr 2021, updated 21 Mar 2023 | 5, 8, 11 | “Deleting a file does not actually remove it from the image” |
| Wiz | [Docker Container Security Best Practices for Modern Applications](https://www.wiz.io/academy/container-security/docker-container-security-best-practices) | Wiz | undated | 1, 2, 3, 5, 17, 19, 26, 31 | “Avoid using the latest tag” |

## Talks

No talk with a transcript or slides was fetched, so none is listed. The distroless README links a 2017 swampUP talk; only its schedule page and video exist, and neither was fetched.

## Counts

| Kind | Rows |
| --- | ---: |
| Standards and benchmarks | 9 |
| Vendor and company docs | 32 |
| Engineering and company blogs | 14 |
| Project docs, specs and rule sets | 17 |
| Tutorials and guides | 3 |
| Talks | 0 |
| Total | 75 |

Sources most often named in the "Who" lines, by number of entries:

| Source | Entries |
| --- | ---: |
| OWASP Docker Cheat Sheet | 22 |
| CIS | 21 |
| Docker docs | 20 |
| Sysdig | 18 |
| NIST SP 800-190 | 16 |
| AWS EKS guide | 16 |
| Aqua | 13 |
| Snyk | 12 |
| Trivy | 10 |
| Trail of Bits | 10 |

## Not found or not fetched

- The CIS Docker Benchmark PDF needs a registration. Check IDs and titles come from docker-bench-security.
- Two Google Cloud architecture pages on building and operating containers now redirect to a landing page. The 2018 Google Cloud blog post is used instead.
- The Bitnami tutorial on non-root containers redirects to the Broadcom TechDocs home page.
- The Kyverno `disallow-latest-tag` policy page returned an empty page.
- The Microsoft Azure security fundamentals page on containers returned 404.
- Engineering blogs of Spotify, Netflix, Uber, Airbnb, Lyft, Monzo, Stripe, Slack, Pinterest and Cloudflare were searched. No post on Dockerfile linting, image hardening, digest pinning, SBOM or signing turned up.
