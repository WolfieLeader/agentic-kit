# Docker kit

What it is: the rules `kit check` holds every Dockerfile and Compose file to, decided one by one with a fact for each.
Why: an image that builds today and pulls other code tomorrow, runs as root, or ships the `.env` file is the mistake agents make most often with Docker, and no single tool catches all of it.
The one rule: a project never turns a check off in the file. It lifts one rule for the files a pattern names, in `agentic-kit.yaml`, with a reason.

## What runs

The `docker` step of `kit check` runs whenever the repository has a Dockerfile or a Compose file. It needs no Docker daemon and asks no network, so every run on every machine gives the same answer.

| Part | What it reads | Decided in |
| --- | --- | --- |
| hadolint v2.16.1 | every Dockerfile, and the shell of each `RUN` through the ShellCheck 0.12.0 it is built with | [hadolint.yaml](hadolint.yaml) (74 rules), [shellcheck.yaml](shellcheck.yaml) (515 codes) |
| BuildKit v0.35.2 checks | every Dockerfile, turned into a build inside `kit`, with each image read as an empty one | [buildkit.yaml](buildkit.yaml) (22 checks) |
| The kit's own checks | Dockerfiles, their `.dockerignore`, and Compose files loaded with compose-go v2.18.0 | [checks.yaml](checks.yaml) (12 checks) |

The kit's own checks:

| Check | Fails on |
| --- | --- |
| `pinned-image` | a `FROM`, `COPY --from`, `RUN --mount=from=` or `# syntax=` image without a tag and a digest, or with `latest` |
| `final-user` | a deployed stage that ends with no `USER`, or one that is not a number other than 0; a deployed stage the Dockerfile does not have |
| `dockerignore` | a build with no `.dockerignore` or `<Dockerfile>.dockerignore` |
| `dockerfile-build` | a Dockerfile BuildKit cannot read or build |
| `compose-schema` | a Compose file Docker Compose would refuse |
| `compose-privileged` | `privileged: true`, a privileged hook, `cap_add: [ALL]` |
| `compose-unconfined` | `seccomp:unconfined`, `apparmor:unconfined`, `label:disable`, `systempaths=unconfined` |
| `compose-docker-socket` | a bind mount of `docker.sock` or `podman.sock` |
| `compose-host-namespace` | `network_mode`, `pid`, `ipc`, `uts`, `cgroup` or `userns_mode` set to `host` |
| `compose-pinned-image` | a service image without a tag and a digest; one named by a variable is the deployer's to pin |
| `compose-inline-dockerfile` | `dockerfile_inline`, which no Dockerfile check reads |

A Compose file is loaded with no environment and no `.env` file. A variable the file requires (`${PORT:?}`) gets a stand-in value. A file a Compose file names under `include:` is checked as a Compose file, and a Dockerfile a service builds is checked as a Dockerfile, whatever their names. A local include the repository does not have is a `compose-schema` finding; a remote one is skipped.

Every finding of hadolint fails, whatever its level (`failure-threshold: style`). The kit gives hadolint its settings on standard input, rendered from the decisions; a `.hadolint.yaml` or `.hadolint.yml` anywhere in the repository fails the step, since hadolint run by the kit never reads it. A `# hadolint` comment (`ignore=`, `global ignore=`, `shell=`) or a `# check=` directive fails the step too.

## The calls a project may notice

- **Package versions.** Unpinned `apt-get`, `apk`, `yum`, `dnf` and `zypper` installs pass (DL3008, DL3018, DL3033, DL3037, DL3041 off): those archives keep one version per release, so a pin breaks the build when it is replaced. Unpinned `pip`, `npm`, `gem`, `pecl` and `composer` installs fail (DL3013, DL3016, DL3028, DL3068, DL3069 on): those registries keep every version, so a pin never breaks, and an unpinned install takes whatever was published last.
- **The user.** Only deployed stages count, and each needs a numeric user: Kubernetes refuses to start an image with `runAsNonRoot` when the user is a name. Build stages may run as root or as a named user (DL3002, DL3066 off). See [Deployed stages](#deployed-stages).
- **Images.** A tag and a digest, both: the digest holds the build, the tag says which release it is.

## Exceptions

An exception lifts one rule that is on, in the files whose path (from the top of the repository) matches a pattern:

```yaml
docker:
  exceptions:
    - rule: final-user
      path: ^deploy/debug/Dockerfile$
      why: The debug image runs as root to attach to other processes.
```

`rule` is a DL rule, a ShellCheck code (`SC2086`), a BuildKit check (`SecretsUsedInArgOrEnv`), a check above, or a vulnerability id (`DEBIAN-CVE-2026-1234`, `GHSA-xxxx-xxxx-xxxx`) that `kit audit` reports. A rule that is off, a path that matches every file, a missing reason, and an exception that lifts nothing all fail the step. `kit check` judges the exceptions for rules, and `kit audit` those for vulnerabilities, so neither calls the other's unused.

## Deployed stages

A stage is deployed when a build ships it:

- the last stage, which a build with no `--target` makes;
- a stage a Compose service names as `build.target`;
- a stage the project names in `agentic-kit.yaml`:

```yaml
docker:
  targets:
    - dockerfile: deploy/Dockerfile
      stage: debug
```

`final-user` checks each deployed stage, and `kit audit` scans the image each is built on. A stage only a local build makes, such as a test stage, is left alone. A target whose Dockerfile the repository does not have fails the step.

## Image vulnerabilities

The `docker images` step of `kit audit` scans the images the repository deploys: the base of each deployed stage, followed through the stages it builds on, and each Compose service image with no build. An image named by a variable is the deployer's, and is skipped. Each image is scanned once with osv-scanner v2.7.1:

```sh
osv-scanner scan image --format=json --config=/dev/stdin --allow-no-lockfiles <image>
```

- osv-scanner pulls an image it does not have with `docker pull` and reads it with `docker save` (`pkg/osvscanner/internal/imagehelpers/imagehelpers.go:77-90`), so the step needs a Docker daemon. The pulled image stays. It is pulled for the machine's platform.
- `--config=/dev/stdin` gets empty settings, so an `osv-scanner.toml` in the repository lifts nothing (`pkg/osvscanner/osvscanner.go:180`). Images carry no inline suppressions.
- `--allow-no-lockfiles` lets an image with no package osv-scanner knows pass (`cmd/osv-scanner/scan/image/command.go:98-101`).
- The JSON output holds every vulnerability, unfiltered (`internal/output/machinejson.go:11-16`). The vulnerabilities come from OSV.dev over the audit's network.

The step fails on a vulnerability the package's own distribution has fixed, such as one Debian 13 has fixed for a Debian 13 package: moving the image to a newer release brings the fix. A vulnerability with no fix has nothing to move to, and is left out. An exception lifts one by its id.

## Templates

[templates/](templates) holds a Dockerfile for a Go service and one for a Node.js service with pnpm, each with its `.dockerignore`. Both pass the kit, build, and run as `65532:65532` on a distroless base. Copy one next to `go.mod` or `package.json` as `Dockerfile`.

## Picks

| Job | Pick | Refused, and why |
| --- | --- | --- |
| Dockerfile lint | hadolint v2.16.1 | trivy v0.77.0: its inline `#trivy:ignore` cannot be turned off, and its release pipeline was compromised in March 2026 (GHSA-69fq-xp46-6x23). dockle v0.4.15: no release since 2025-01-06. Checkov: pip only, 11 Dockerfile checks. |
| Build checks | BuildKit v0.35.2, inside `kit` | `docker build --check`: needs a daemon and pulls every base image. |
| Compose validation | compose-go v2.18.0, inside `kit` | `docker compose config`: reads the environment and `.env`. dclint v3.1.0: no release since 2025-07-24, inline disables cannot be turned off. KICS v2.2.3: no release binaries. |
| Image vulnerabilities | osv-scanner v2.7.1 (the repository's SCA pick), the `docker images` step of `kit audit` | trivy: its release pipeline was compromised in March 2026 (GHSA-69fq-xp46-6x23). grype: a second scanner for the same job. |

The facts behind each refusal are in [atlases/docker/tools.md](../../atlases/docker/tools.md).

## Upgrades

`sh kits/docker/rules.sh` writes the rules hadolint, ShellCheck and BuildKit have at the pinned releases into [testdata/rules](testdata/rules). The tests fail when one has no decision, or a decision names one that is gone. [testdata/fixtures](testdata/fixtures) holds a Dockerfile or Compose file that breaks each rule that is on, and correct ones that must pass, those the off rules would flag among them.
