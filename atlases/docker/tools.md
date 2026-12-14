# Tools

The tools that lint, check, scan, describe and sign Dockerfiles, Compose files and container images, as of 2026-12-13. Snapshot basis and method: [README.md](README.md).

- Versions, dates, licenses and asset lists come from the GitHub REST API (`/releases`, `/repos`, `/commits`) on 2026-12-13.
- Source links are pinned to the release tag named in each section, and line numbers refer to that tag.
- "Releases in 12 months" counts non-draft, non-prerelease GitHub releases published from 2025-12-13 to 2026-12-13.
- "Open issues" is GitHub's `open_issues_count`, which includes pull requests, unless a section says otherwise.
- "Refusable" answers one question: does the tool have a config key or flag that makes it ignore suppression comments written in the scanned file?

## Summary

| Tool | What it reads | Version (date) | License | Rules | SARIF | Inline suppression | Refusable | Network at run time |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| [hadolint](#hadolint) | Dockerfile text; `RUN` bodies through ShellCheck | v2.16.1 (2026-12-07) | GPL-3.0 | 73 `DL` rules plus ShellCheck `SC` codes | yes | `# hadolint ignore=`, `global ignore=`, `stage ignore=` | yes: `disable-ignore-pragma` | no HTTP dependency in the library |
| [BuildKit build checks](#buildkit-build-checks) | Dockerfile, during a build or with `--check` | Dockerfile frontend 1.29.0 (2026-11-11); BuildKit v0.35.2 (2026-12-10); buildx v0.39.1 (2026-11-19) | Apache-2.0 | 22 (1 experimental) | no format found | `# check=skip=…` as a file directive or as a comment on a stage or instruction | file directive: replaced by `BUILDKIT_DOCKERFILE_CHECK`; stage and instruction comments: no option found | resolves base-image metadata from the registry |
| [`docker compose config`](#docker-compose-config) | Compose files | v5.8.1 (2026-11-27) | Apache-2.0 | schema and model validation, no rule list | no | none | — | not tested |
| [trivy](#trivy) | Dockerfile (misconfiguration checks); images, filesystems, SBOMs (CVEs) | v0.77.0 (2026-12-01) | Apache-2.0; checks MIT | 28 Dockerfile checks (1 deprecated) | yes | `#trivy:ignore:<id>` | no option found | vulnerability DB, Java DB, checks bundle, version check |
| [grype](#grype) | images, filesystems, SBOMs (CVEs) | v0.122.1 (2026-11-18) | Apache-2.0 | no rule list | yes | none | — | vulnerability DB, update check |
| [syft](#syft) | images, filesystems (SBOM) | v1.57.2 (2026-11-16) | Apache-2.0 | no rule list | no | none | — | update check |
| [cosign](#cosign) | image signatures and attestations | v3.1.6 (2026-11-25) | Apache-2.0 | no rule list | no | none | — | transparency log and CA unless given a bundle and trusted root |
| [dockle](#dockle) | built images | v0.4.15 (2025-01-06) | Apache-2.0 (package metadata says AGPL) | 16 checkpoints | yes | none | — | Docker daemon, registry or tar input |
| [dclint](#dclint) | Compose files | v3.1.0 (2025-07-24) | MIT | 15 | no built-in | `# dclint disable…` | no option found | none found in the files read |
| [KICS](#kics) | Dockerfile, Compose and other IaC | v2.2.3 (2026-12-04) | Apache-2.0 | 48 Dockerfile and 21 Compose queries | yes | `# kics-scan ignore`, `ignore-line`, `ignore-block`, `disable=` | no option found | crash reporting unless turned off |
| [Checkov](#checkov) | Dockerfile and other IaC | 3.4.14 on GitHub (2026-12-01); 3.4.15 on PyPI (2026-12-13) | Apache-2.0 | 28 Dockerfile checks | yes | `checkov:skip=` | no option found | guidelines download, package-update check |

## hadolint

[hadolint/hadolint](https://github.com/hadolint/hadolint) parses a Dockerfile, checks it against `DL` rules and runs ShellCheck on the shell in `RUN` instructions.

- **Release.** [v2.16.1](https://github.com/hadolint/hadolint/releases/tag/v2.16.1), published 2026-12-07. Tag `v2.16.0` (2026-12-07) has no GitHub release. License GPL-3.0. Language Haskell.
- **Rules.** 73 `DL` rules. [`Process.hs`](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Process.hs#L12-L85) imports 73 `Hadolint.Rule.DL*` modules and chains all of them, plus `Hadolint.Rule.Shellcheck`, in `failures` ([L140-L214](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Process.hs#L140-L214)). hadolint has no command that lists its rules. The README calls its own table "An incomplete list of implemented rules" ([README L474](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L474)).
- **ShellCheck.** The library depends on `ShellCheck >=0.11.0 && <0.13` ([hadolint.cabal L168](https://github.com/hadolint/hadolint/blob/v2.16.1/hadolint.cabal#L168)). The `SC` codes a build reports come from the ShellCheck version it was built with.
- **Off by default.** DL1001 and DL3057 have severity `DLIgnoreC`, so they report nothing unless a config raises them.

The table lists every `DL` rule at v2.16.1. Severity and message are copied from each rule's source file; the link points to the `message` line. `<label>` and `<allowedRegistriesSuffix>` are filled in at run time.

| Rule | Default severity | Message (verbatim) |
| --- | --- | --- |
| [DL1001](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL1001.hs#L14) | ignore (off) | Please refrain from using inline ignore pragmas  `# hadolint ignore=DLxxxx`. |
| [DL3000](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3000.hs#L13) | error | Use absolute WORKDIR |
| [DL3001](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3001.hs#L18) | info | For some bash commands it makes no sense running them in a Docker container like `ssh`, `vim`, `shutdown`, `service`, `ps`, `free`, `top`, `kill`, `mount`, `ifconfig` |
| [DL3002](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3002.hs#L27) | warning | Last USER should not be root |
| [DL3003](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3003.hs#L12) | warning | Use WORKDIR to switch to a directory |
| [DL3004](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3004.hs#L17) | error | Do not use sudo as it leads to unpredictable behavior. Use a tool like gosu to enforce root |
| [DL3006](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3006.hs#L15) | warning | Always tag the version of an image explicitly |
| [DL3007](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3007.hs#L11) | warning | Using latest is prone to errors if the image will ever update. Pin the version explicitly to a release tag |
| [DL3008](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3008.hs#L19) | warning | Pin versions in apt get install. Instead of `apt-get install <package>` use `apt-get install <package>=<version>` |
| [DL3009](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3009.hs#L29) | info | Delete the apt lists (/var/lib/apt/lists) after installing something |
| [DL3010](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3010.hs#L25) | info | Use `ADD` for extracting archives into an image |
| [DL3011](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3011.hs#L11) | error | Valid UNIX ports range from 0 to 65535 |
| [DL3012](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3012.hs#L12) | error | Multiple `HEALTHCHECK` instructions |
| [DL3013](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3013.hs#L20) | warning | Pin versions in pip. Instead of `pip install <package>` use `pip install <package>==<version>` or `pip install --requirement <requirements file>` |
| [DL3014](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3014.hs#L18) | warning | Use the `-y` switch to avoid manual input `apt-get -y install <package>` |
| [DL3015](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3015.hs#L18) | info | Avoid additional packages by specifying `--no-install-recommends` |
| [DL3016](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3016.hs#L28) | warning | Pin versions in npm. Instead of `npm install <package>` use `npm install <package>@<version>` |
| [DL3018](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3018.hs#L18) | warning | Pin versions in apk add. Instead of `apk add <package>` use `apk add <package>=<version>` |
| [DL3019](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3019.hs#L19) | info | Use the `--no-cache` switch to avoid the need to use `--update` and remove `/var/cache/apk/*` when done installing packages |
| [DL3020](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3020.hs#L13) | error | Use COPY instead of ADD for files and folders |
| [DL3021](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3021.hs#L12) | error | COPY with more than 2 arguments requires the last argument to end with / |
| [DL3022](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3022.hs#L19) | warning | `COPY --from` should reference a previously defined `FROM` alias |
| [DL3023](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3023.hs#L11) | error | `COPY --from` cannot reference its own `FROM` alias |
| [DL3024](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3024.hs#L12) | error | FROM aliases (stage names) must be unique |
| [DL3025](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3025.hs#L11) | warning | Use arguments JSON notation for CMD and ENTRYPOINT arguments |
| [DL3026](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3026.hs#L15) | error | Use only an allowed registry<allowedRegistriesSuffix> in the FROM image |
| [DL3027](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3027.hs#L17) | warning | Do not use apt as it is meant to be an end-user tool, use apt-get or apt-cache instead |
| [DL3028](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3028.hs#L19) | warning | Pin versions in gem install. Instead of `gem install <gem>` use `gem install <gem>:<version>` |
| [DL3029](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3029.hs#L12) | warning | Do not use --platform flag with FROM |
| [DL3030](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3030.hs#L17) | warning | Use the -y switch to avoid manual input `yum install -y <package>` |
| [DL3032](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3032.hs#L16) | warning | `yum clean all` missing after yum command. |
| [DL3033](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3033.hs#L32) | warning | Specify version with `yum install -y <package>-<version>`. |
| [DL3034](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3034.hs#L17) | warning | Non-interactive switch missing from `zypper` command: `zypper install -y` |
| [DL3035](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3035.hs#L17) | warning | Do not use `zypper dist-upgrade`. |
| [DL3036](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3036.hs#L18) | warning | `zypper clean` missing after zypper use. |
| [DL3037](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3037.hs#L18) | warning | Specify version with `zypper install -y <package>=<version>`. |
| [DL3038](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3038.hs#L17) | warning | Use the -y switch to avoid manual input `dnf install -y <package>` |
| [DL3040](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3040.hs#L17) | warning | `dnf clean all` missing after dnf command. |
| [DL3041](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3041.hs#L31) | warning | Specify version with `dnf install -y <package>-<version>`. |
| [DL3042](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3042.hs#L37) | warning | Avoid use of cache directory with pip. Use `pip install --no-cache-dir <package>` |
| [DL3043](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3043.hs#L11) | error | `ONBUILD`, `FROM` or `MAINTAINER` triggered from within `ONBUILD` instruction. |
| [DL3044](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3044.hs#L13) | error | Do not refer to an environment variable within the same `ENV` statement where it is defined. |
| [DL3045](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3045.hs#L31) | warning | `COPY` to a relative destination without `WORKDIR` set. |
| [DL3046](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3046.hs#L19) | warning | `useradd` without flag `-l` and high UID will result in excessively large Image. |
| [DL3047](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3047.hs#L18) | info | Avoid use of wget without progress bar. Use `wget --progress=dot:giga <url>`. Or consider using `-q` or `-nv` (shorthands for `--quiet` or `--no-verbose`). |
| [DL3048](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3048.hs#L13) | style | Invalid label key. |
| [DL3049](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3049.hs#L34) | info | Label `<label>` is missing. |
| [DL3050](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3050.hs#L13) | info | Superfluous label(s) present. |
| [DL3051](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3051.hs#L18) | warning | label `<label>` is empty. |
| [DL3052](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3052.hs#L21) | warning | Label `<label>` is not a valid URL. |
| [DL3053](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3053.hs#L21) | warning | Label `<label>` is not a valid time format - must conform to RFC3339. |
| [DL3054](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3054.hs#L22) | warning | Label `<label>` is not a valid SPDX identifier. |
| [DL3055](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3055.hs#L19) | warning | Label `<label>` is not a valid git hash. |
| [DL3056](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3056.hs#L21) | warning | Label `<label>` does not conform to semantic versioning. |
| [DL3057](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3057.hs#L26) | ignore (off) | `HEALTHCHECK` instruction missing. |
| [DL3058](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3058.hs#L21) | warning | Label `<label>` is not a valid email format - must conform to RFC5322. |
| [DL3059](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3059.hs#L23) | info | Multiple consecutive `RUN` instructions. Consider consolidation. |
| [DL3060](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3060.hs#L28) | info | `yarn cache clean` missing after `yarn install` was run. |
| [DL3061](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3061.hs#L12) | error | Invalid instruction order. Dockerfile must begin with `FROM`, `ARG` or comment. |
| [DL3062](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3062.hs#L17) | warning | Pin versions in go. Instead of `go install <package>` use `go install <package>@<version>` |
| [DL3063](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3063.hs#L12) | warning | stage name should not be a reserved word |
| [DL3064](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3064.hs#L17) | warning | Potentially sensitive data should not be used in the `ARG` or `ENV` commands |
| [DL3065](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3065.hs#L11) | warning | Setting `FROM --platform` to predefined `$TARGETPLATFORM` in is redundant as this is the default behavior |
| [DL3066](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3066.hs#L25) | info | Non-numeric user-id may not be resolvable by host system |
| [DL3067](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3067.hs#L11) | warning | Do not copy an entire filesystem from another stage |
| [DL3068](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3068.hs#L33) | warning | Pin versions in pecl. Instead of `pecl install <package>` use `pecl install <package>-<version>` |
| [DL3069](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3069.hs#L32) | warning | Pin versions in composer. Instead of `composer require <vendor>/<package>` use `composer require <vendor>/<package>:<version>` |
| [DL4000](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4000.hs#L11) | error | MAINTAINER is deprecated |
| [DL4001](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4001.hs#L17) | warning | Either use Wget or Curl but not both |
| [DL4003](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4003.hs#L13) | warning | Multiple `CMD` instructions found. If you list more than one `CMD` then only the last `CMD` will take effect |
| [DL4004](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4004.hs#L13) | error | Multiple `ENTRYPOINT` instructions found. If you list more than one `ENTRYPOINT` then only the last `ENTRYPOINT` will take effect |
| [DL4005](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4005.hs#L17) | warning | Use SHELL to change the default shell |
| [DL4006](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL4006.hs#L25) | warning | Set the SHELL option -o pipefail before RUN with a pipe in it. If you are using /bin/sh in an alpine image or if your shell is symlinked to busybox then consider explicitly setting your SHELL to /bin/ash, or disable this check |

**Configuration**

- Discovery: hadolint "uses the first one exclusively" of `$PWD/.hadolint.yaml`, `$XDG_CONFIG_HOME/hadolint.yaml`, `$HOME/.config/hadolint.yaml`, `$HOME/.hadolint/hadolint.yaml or $HOME/hadolint/config.yaml` and `$HOME/.hadolint.yaml` ([README L213-L226](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L213-L226)). `-c/--config` names a file.
- Keys ([README L228-L252](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L228-L252)): `failure-threshold`, `format`, `ignored`, `label-schema`, `no-color`, `no-fail`, `override` (with `error`, `warning`, `info`, `style`), `strict-labels`, `disable-ignore-pragma`, `trustedRegistries`. The parser also reads `formats` and `verbose` ([Configuration.hs L200-L204](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Config/Configuration.hs#L200-L204)).
- Environment variables mirror the keys, for example `HADOLINT_IGNORE`, `HADOLINT_OVERRIDE_ERROR`, `HADOLINT_DISABLE_IGNORE_PRAGMA` and `HADOLINT_TRUSTED_REGISTRIES` ([README L325-L342](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L325-L342)).
- Command-line, file and environment settings are merged; ignore lists are joined ([Configuration.hs L75](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Config/Configuration.hs#L75)).
- `ignored:` entries are read as text and coerced to `RuleCode` ([Configuration.hs L207-L212](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Config/Configuration.hs#L207-L212)). `RuleCode` is a `newtype` over `Text` ([Rule.hs L74-L81](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule.hs#L74-L81)). No check against the rule list was found on that path.
- `failure-threshold` "only affects the exit code; all findings are still printed" ([README L297](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L297)).

**Output.** `tty`, `json`, `checkstyle`, `codeclimate`, `gitlab_codeclimate`, `gnu`, `codacy`, `sonarqube`, `sarif`, `junit` ([README L186-L188](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L186-L188)). The JSON formatter writes `file`, `line`, `column`, `level`, `code` and `message`; for rule findings `column` is the constant `1` ([Json.hs L31-L38](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Formatter/Json.hs#L31-L38)).

**Inline suppression**

- `# hadolint ignore=DL3006,SC1081` applies to the next instruction. `# hadolint global ignore=…` applies to the whole file. A reason can follow after a second `#` ([README L357-L389](https://github.com/hadolint/hadolint/blob/v2.16.1/README.md#L357-L389)).
- The parser also accepts `# hadolint stage ignore=…` ([Pragma.hs L65-L75](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Pragma.hs#L65-L75)). The README does not document it.
- Refusable: yes. With `disable-ignore-pragma` set (or `--disable-ignore-pragma`, or `HADOLINT_DISABLE_IGNORE_PRAGMA`), `shouldKeep` keeps every finding before it looks at line, stage or global pragmas ([Process.hs L104-L108](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Process.hs#L104-L108)).
- DL1001 reports the line form only. It calls `parseIgnorePragma` ([DL1001.hs L16-L19](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL1001.hs#L16-L19)), whose grammar is `hadolintPragma >> ignore`; the `global` and `stage` forms have their own parsers ([Pragma.hs L62-L69](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Pragma.hs#L62-L69)).

**Network.** The library's `build-depends` ([hadolint.cabal L145-L176](https://github.com/hadolint/hadolint/blob/v2.16.1/hadolint.cabal#L145-L176)) list no HTTP client. `network-uri` there is a URI parser. Behaviour without a network was not tested.

**Distribution.** v2.16.1 has seven assets: Linux x86_64 and arm64, macOS x86_64 and arm64, Windows x86_64, a WASI build and `checksums.sha256`. The release workflow builds static Linux binaries ([release.yml L70](https://github.com/hadolint/hadolint/blob/v2.16.1/.github/workflows/release.yml#L70)), writes the checksum file with `sha256sum -b hadolint* > checksums.sha256` (L486) and runs `actions/attest@v4` over it with `subject-checksums: checksums.sha256` ([L504-L507](https://github.com/hadolint/hadolint/blob/v2.16.1/.github/workflows/release.yml#L504-L507)). Images are pushed to `ghcr.io/hadolint/hadolint` and Docker Hub (L268-L349).

**Maintenance.** Three GitHub releases in 12 months: v2.15.0 (2026-07-30), v2.15.1 (2026-07-31) and v2.16.1 (2026-12-07). Last commit on `master`: 2026-12-08. 169 open issues, counted with the search API (`is:issue is:open`, pull requests excluded).

**GitHub Action.** [hadolint/hadolint-action v3.5.0](https://github.com/hadolint/hadolint-action/blob/v3.5.0/action.yml) takes `config` (L9-L12), `failure-threshold` (L42-L45) and `ignore`, "A comma separated string of rules to ignore" (L68-L71).

## BuildKit build checks

Docker's build checks run inside the BuildKit Dockerfile frontend. They report during a normal build, or alone with `docker build --check`.

- **Release.** BuildKit [v0.35.2](https://github.com/moby/buildkit/releases/tag/v0.35.2) (2026-12-10). Dockerfile frontend [dockerfile/1.29.0](https://github.com/moby/buildkit/releases/tag/dockerfile%2F1.29.0) (2026-11-11). buildx [v0.39.1](https://github.com/docker/buildx/releases/tag/v0.39.1) (2026-11-19). All Apache-2.0, Go.
- **Rules.** 22 `LinterRule` values in [`linter/ruleset.go`](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go). The file is identical at `v0.35.2`. One rule, `InvalidDefinitionDescription`, is `Experimental: true` (L174). Experimental rules run only when enabled ([linter.go L57-L61](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/linter.go#L57-L61)).
- **Docs.** The [build checks reference](https://docs.docker.com/reference/build-checks/), read 2026-12-13, lists 21 rules. `InvalidBaseImagePlatform` is in the source and not on that page.

| Rule | Description (verbatim) | Experimental | Reported at | In the docs reference |
| --- | --- | --- | --- | --- |
| [StageNameCasing](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L9) | Stage names should be lowercase | no | [parse.go#L121](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/instructions/parse.go#L121) | yes |
| [FromAsCasing](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L17) | The 'as' keyword should match the case of the 'from' keyword | no | [parse.go#L125](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/instructions/parse.go#L125) | yes |
| [NoEmptyContinuation](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L25) | Empty continuation lines will become errors in a future release | no | [convert.go#L271](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L271) | yes |
| [ConsistentInstructionCasing](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L33) | All commands within the Dockerfile should use the same casing (either upper or lower) | no | [validations.go#L133](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L133) | yes |
| [DuplicateStageName](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L41) | Stage names should be unique | no | [validations.go#L182](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L182) | yes |
| [ReservedStageName](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L49) | Reserved words should not be used as stage names | no | [validations.go#L177](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L177) | yes |
| [JSONArgsRecommended](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L57) | JSON arguments recommended for ENTRYPOINT/CMD to prevent unintended behavior related to OS signals | no | [convert.go#L1699](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L1699) | yes |
| [MaintainerDeprecated](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L65) | The MAINTAINER instruction is deprecated, use a label instead to define an image author | no | [parse.go#L110](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/instructions/parse.go#L110) | yes |
| [UndefinedArgInFrom](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L73) | FROM command must use declared ARGs | no | [validations.go#L221](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L221) | yes |
| [WorkdirRelativePath](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L85) | Relative workdir without an absolute workdir declared within the build can have unexpected results if the base image changes | no | [convert.go#L1609](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L1609) | yes |
| [UndefinedVar](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L93) | Variables should be defined before their use | no | [validations.go#L206](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L206) | yes |
| [MultipleInstructionsDisallowed](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L105) | Multiple instructions of the same type should not be used in the same stage | no | [validations.go#L283](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L283) | yes |
| [LegacyKeyValueFormat](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L113) | Legacy key/value format with whitespace separator should not be used | no | [convert.go#L1366](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L1366) | yes |
| [InvalidBaseImagePlatform](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L121) | Base image platform does not match expected target platform | no | [validations.go#L295](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L295) | no |
| [RedundantTargetPlatform](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L128) | Setting platform to predefined $TARGETPLATFORM in FROM is redundant as this is the default behavior | no | [validations.go#L240](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L240) | yes |
| [SecretsUsedInArgOrEnv](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L136) | Sensitive data should not be used in the ARG or ENV commands | no | [validations.go#L335](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L335) | yes |
| [InvalidDefaultArgInFrom](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L144) | Default value for global ARG results in an empty or invalid base image name | no | [validations.go#L359](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L359) | yes |
| [FromPlatformFlagConstDisallowed](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L152) | FROM --platform flag should not use a constant value | no | [validations.go#L267](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L267) | yes |
| [CopyIgnoredFile](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L160) | Attempting to Copy file that is excluded by .dockerignore | no | [validations.go#L62](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L62) | yes |
| [InvalidDefinitionDescription](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L168) | Comment for build stage or argument should follow the format: `# <arg/stage name> <description>`. If this is not intended to be a description comment, add an empty line or comment between the instruction and the comment. | yes | [parse.go#L1011](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/instructions/parse.go#L1011) | yes |
| [ExposeProtoCasing](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L177) | Protocol in EXPOSE instruction should be lowercase | no | [convert_expose.go#L96](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert_expose.go#L96) | yes |
| [ExposeInvalidFormat](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/ruleset.go#L185) | IP address and host-port mapping should not be used in EXPOSE instruction. This will become an error in a future release | no | [convert_expose.go#L100](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert_expose.go#L100) | yes |

**Configuration**

- The `# check=` parser directive takes `skip=<rules>|all`, `error=true|false` and `experimental=<rules>|all`, separated by `;` ([`ParseLintOptions`, linter.go L187-L238](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/linter.go#L187-L238)).
- The build argument `BUILDKIT_DOCKERFILE_CHECK` takes the same string ([dockerui/config.go L58, L312-L317](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerui/config.go#L312-L317)). When it is set, it replaces the file's `# check=` directive; the directive is parsed only when no client config exists ([`newRuleLinter`, convert.go L192-L206](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L192-L206)).
- Experimental rules ignore `skip`: `Run` checks the experimental list for experimental rules and the skip list only for the others ([linter.go L57-L67](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/linter.go#L57-L67)). The [docs](https://docs.docker.com/build/checks/) say the same: "the `experimental` directive takes precedence over the `skip` directive".
- Violations are warnings with exit code 0 by default; `check=error=true` fails the build. With `--check`, "if any violations are reported … the command exits with a non-zero status code" ([docs](https://docs.docker.com/build/checks/), read 2026-12-13).

**Output.** `--check` is "Shorthand for `--call=check`" ([buildx_build.md L29](https://github.com/docker/buildx/blob/v0.39.1/docs/reference/buildx_build.md#L29)). `--call=check,format=json` prints the check result as JSON ([commands/build.go L911](https://github.com/docker/buildx/blob/v0.39.1/commands/build.go#L911); used in [tests/build.go L1632](https://github.com/docker/buildx/blob/v0.39.1/tests/build.go#L1632)). The docs show results as GitHub Actions annotations through `docker/build-push-action` 6.6.0 and later. No SARIF format appears in the buildx build reference.

**Inline suppression**

- File level: `# check=skip=<rules>` as a parser directive at the top of the Dockerfile.
- Stage and instruction level: a `# check=…` comment attached to a stage or an instruction is merged on top of the file config (`WithMergedConfigFromComments`, called at [convert.go L411](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L411) for stages and [L1054](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L1054) for instructions). The merge only adds `skip` and `experimental` entries ([`WithMergedConfig`, linter.go L73-L97](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/linter/linter.go#L73-L97)). The feature came with commit [a248d48d](https://github.com/moby/buildkit/commit/a248d48d0a7fd9b400ea90de84d9523a66b64051), "dockerfile: add syntax to skip a check" (2025-11-13). The build checks docs page, read 2026-12-13, does not describe it.
- Refusable: `BUILDKIT_DOCKERFILE_CHECK` replaces the file-level directive only. No option was found that drops stage or instruction comments.

**Network.** Base-image config is resolved through `ResolveImageConfig` during conversion ([convert.go L712](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L712)). The docs' sample `--check` output shows `[internal] load metadata for docker.io/library/node:22` and `[auth] library/node:pull token for registry-1.docker.io`. `InvalidBaseImagePlatform` compares the platform of the resolved base image. Behaviour without a network was not tested.

**Distribution.** BuildKit ships inside Docker Engine and Docker Desktop. buildx v0.39.1 assets have a binary per platform, each with `.provenance.json` and `.sbom.json`; Linux and BSD binaries also have `.sigstore.json` bundles, macOS and Windows binaries do not. `checksums.txt` and `checksums-signed.txt` cover the set.

**Maintenance.** BuildKit published ten `dockerfile/*` frontend releases (not counting `-labs`) in 12 months, 1.21.0 through 1.29.0. Last commit on `master`: 2026-12-11.

## docker compose config

`docker compose config` "renders the actual data model to be applied on the Docker Engine. It merges the Compose files set by `-f` flags, resolves variables in the Compose file, and expands short-notation into the canonical format" ([compose_config.md](https://github.com/docker/compose/blob/v5.8.1/docs/reference/compose_config.md)).

- **Release.** [v5.8.1](https://github.com/docker/compose/releases/tag/v5.8.1) (2026-11-27). Apache-2.0. 20 releases in 12 months. Last push 2026-12-11.
- **Checks.** Compose v5.8.1 loads files with `compose-spec/compose-go/v2 v2.17.0` ([go.mod L10](https://github.com/docker/compose/blob/v5.8.1/go.mod#L10)). The loader validates the model against `schema/compose-spec.json` unless `SkipValidation` is set ([loader.go L456, L648-L651](https://github.com/compose-spec/compose-go/blob/v2.17.0/loader/loader.go#L648-L651)). There is no rule list.
- **Flags** ([compose_config.md](https://github.com/docker/compose/blob/v5.8.1/docs/reference/compose_config.md)): `-q, --quiet` "Only validate the configuration, don't print anything"; `--format` `yaml | json`; `--images` prints image names; `--resolve-image-digests` "Pin image tags to digests"; `--lock-image-digests` "Produces an override file with image digests"; `--no-consistency` "Don't check model consistency - warning: may produce invalid Compose output"; `--no-interpolate`, `--no-normalize`, `--no-path-resolution`, `--no-env-resolution`.
- **Inline suppression.** None.
- **Distribution.** v5.8.1 assets carry, per binary, a `.sha256`, a `.sigstore.json` bundle, a `.provenance.json` and a `.sbom.json`, plus `checksums.txt`.

## trivy

**Release and repo**
- Latest release: [v0.77.0](https://github.com/aquasecurity/trivy/releases/tag/v0.77.0), published 2026-12-01T10:54:41Z.
- The GitHub API marks this release `immutable: true`.
- License Apache-2.0. Language Go.
- The Dockerfile checks live in [aquasecurity/trivy-checks](https://github.com/aquasecurity/trivy-checks), which is MIT ([LICENSE](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/LICENSE)).

**Pinned checks version**
- Trivy's go.mod pins `github.com/aquasecurity/trivy-checks v1.12.2-0.20261130103318-671ed08f30d4` ([go.mod#L26](https://github.com/aquasecurity/trivy/blob/v0.77.0/go.mod#L26)).
- `compare/671ed08f30d4...v2.3.1` returns `identical`, so the pin is the [v2.3.1](https://github.com/aquasecurity/trivy-checks/releases/tag/v2.3.1) tag (2026-11-30).
- That pin only feeds the embedded fallback. At run time Trivy pulls the floating bundle `mirror.gcr.io/aquasec/trivy-checks:2` ([policy.go#L24-L27](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/policy/policy.go#L24-L27)).
- On 2026-12-13 the newest 2.x release is v2.3.1, so the two match.

**Dockerfile checks: 28 files in [`checks/docker/*.rego`](https://github.com/aquasecurity/trivy-checks/tree/v2.3.1/checks/docker) (excluding `_test`)**
- DS-0024 carries `deprecated: true`.
- Deprecated checks only run with `--include-deprecated-checks` ([rego_flags.go#L15-L17](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/rego_flags.go#L15-L17)).

| ID | Title (METADATA `title`) | Severity | Source |
|---|---|---|---|
| DS-0001 | ':latest' tag used | MEDIUM | [latest_tag.rego#L2-L8](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/latest_tag.rego#L2-L8) |
| DS-0002 | Image user should not be 'root' | HIGH | [root_user.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/root_user.rego#L2-L10) |
| DS-0004 | Port 22 exposed | MEDIUM | [port22.rego#L2-L8](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/port22.rego#L2-L8) |
| DS-0005 | ADD instead of COPY | LOW | [add_instead_of_copy.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/add_instead_of_copy.rego#L2-L10) |
| DS-0006 | COPY '--from' referring to the current image | CRITICAL | [copy_from_references_current_from_alias.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/copy_from_references_current_from_alias.rego#L2-L10) |
| DS-0007 | Multiple ENTRYPOINT instructions listed | CRITICAL | [multiple_entrypoint_instructions_listed.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/multiple_entrypoint_instructions_listed.rego#L2-L10) |
| DS-0008 | Exposed port out of range | CRITICAL | [unix_ports_out_of_range.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/unix_ports_out_of_range.rego#L2-L10) |
| DS-0009 | WORKDIR path not absolute | HIGH | [workdir_path_not_absolute.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/workdir_path_not_absolute.rego#L2-L10) |
| DS-0010 | RUN using 'sudo' | CRITICAL | [run_using_sudo.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/run_using_sudo.rego#L2-L10) |
| DS-0011 | COPY with more than two arguments not ending with slash | CRITICAL | [copy_with_more_than_two_arguments_not_ending_with_slash.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/copy_with_more_than_two_arguments_not_ending_with_slash.rego#L2-L10) |
| DS-0012 | Duplicate aliases defined in different FROMs | CRITICAL | [same_alias_in_different_froms.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/same_alias_in_different_froms.rego#L2-L10) |
| DS-0013 | 'RUN cd ...' to change directory | MEDIUM | [run_command_cd_instead_of_workdir.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/run_command_cd_instead_of_workdir.rego#L2-L10) |
| DS-0014 | RUN using 'wget' and 'curl' | LOW | [run_using_wget_and_curl.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/run_using_wget_and_curl.rego#L2-L10) |
| DS-0015 | 'yum clean all' missing | HIGH | [yum_clean_all_missing.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/yum_clean_all_missing.rego#L2-L10) |
| DS-0016 | Multiple CMD instructions listed | HIGH | [multiple_cmd_instructions_listed.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/multiple_cmd_instructions_listed.rego#L2-L10) |
| DS-0017 | 'RUN <package-manager> update' instruction alone | HIGH | [update_instruction_alone.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/update_instruction_alone.rego#L2-L10) |
| DS-0019 | 'dnf clean all' missing | HIGH | [missing_dnf_clean_all.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/missing_dnf_clean_all.rego#L2-L10) |
| DS-0020 | 'zypper clean' missing | HIGH | [missing_zypper_clean.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/missing_zypper_clean.rego#L2-L10) |
| DS-0021 | 'apt-get' missing '-y' to avoid manual input | HIGH | [apt_get_missing_yes_flag_to_avoid_manual_input.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/apt_get_missing_yes_flag_to_avoid_manual_input.rego#L2-L10) |
| DS-0022 | Deprecated MAINTAINER used | HIGH | [maintainer_is_deprecated.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/maintainer_is_deprecated.rego#L2-L10) |
| DS-0023 | Multiple HEALTHCHECK defined | MEDIUM | [multiple_healthcheck_instructions.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/multiple_healthcheck_instructions.rego#L2-L10) |
| DS-0024 | 'apt-get dist-upgrade' used | HIGH (deprecated: true) | [run_apt_get_dist_upgrade.rego#L2-L15](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/run_apt_get_dist_upgrade.rego#L2-L15) |
| DS-0025 | 'apk add' is missing '--no-cache' | HIGH | [missing_apk_no_cache.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/missing_apk_no_cache.rego#L2-L10) |
| DS-0026 | No HEALTHCHECK defined | LOW | [no_healthcheck_instruction.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/no_healthcheck_instruction.rego#L2-L10) |
| DS-0027 | 'microdnf clean all' missing | HIGH | [missing_microdnf_clean_all.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/missing_microdnf_clean_all.rego#L2-L10) |
| DS-0029 | 'apt-get' missing '--no-install-recommends' | HIGH | [apt_get_missing_no_install_recommends.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/apt_get_missing_no_install_recommends.rego#L2-L10) |
| DS-0030 | WORKDIR should not be mounted on system dirs | HIGH | [prevent_sys_workdir_mounts.rego#L2-L10](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/prevent_sys_workdir_mounts.rego#L2-L10) |
| DS-0031 | Secrets passed via `build-args` or envs or copied secret files | CRITICAL | [leaked_secrets.rego#L2-L9](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/leaked_secrets.rego#L2-L9) |

**Compose**
- The built-in misconfig file types are AzureARM, CloudFormation, Dockerfile, Helm, Kubernetes, Terraform (incl. plan JSON/snapshot), YAML, JSON and Ansible ([analyzer/const.go#L274-L287](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/fanal/analyzer/const.go#L274-L287)). None is a Compose type.
- trivy-checks ships one *example* custom check, `USR-COMPOSE-0001`, under [examples/docker-compose/latest_tag.rego#L1-L18](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/examples/docker-compose/latest_tag.rego#L1-L18). It is not in `checks/`.

**Image vulnerability scanning**
- The vulnerability DB is pulled from `mirror.gcr.io/aquasec/trivy-db:<schema>`, then `ghcr.io/aquasecurity/trivy-db:<schema>` ([db.go#L31-L35](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/db/db.go#L31-L35); `--db-repository` at [db_flags.go#L54-L57](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/db_flags.go#L54-L57)).
- A separate Java DB is also pulled (`--java-db-repository`, L60-L63).

**Config and selecting/ignoring rules**
- Config file defaults to `trivy.yaml` ([global_flags.go#L16-L23](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/global_flags.go#L16-L23)).
- Ignore file defaults to `.trivyignore` ([filter.go#L23-L24](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/result/filter.go#L23-L24)).
- `.trivyignore.yaml` has `vulnerabilities`, `misconfigurations`, `secrets`, `licenses` and `crypto` sections ([ignore.go#L143-L150](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/result/ignore.go#L143-L150)).
- `--ignorefile` usage text: "specify .trivyignore file (empty string disables loading)". `--ignore-policy` takes a Rego ignore policy ([report_flags.go#L67-L77](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/report_flags.go#L67-L77)).
- Other selection flags: `--severity` (L101-L108), `--exit-code` (L78-L83) and `--misconfig-scanners` ([misconf_flags.go#L101-L109](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/misconf_flags.go#L101-L109)).

**Output formats**
- `table`, `json`, `template`, `sarif`, `cyclonedx`, `spdx`, `spdx-json`, `github`, `cosign-vuln` ([report.go#L94-L102](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/types/report.go#L94-L102)).
- SARIF: yes.

**Inline suppression**
- Syntax is a comment token `trivy:` or `tfsec:` followed by `ignore:<id>` ([parse.go#L75-L87](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/ignore/parse.go#L75-L87), `ignore` key at L100). An optional `:exp:<date>` section is supported (L162-L164).
- Leading `#`, `/` and `*` are stripped first (L38-L50), so `#trivy:ignore:DS-0002` works.
- The Dockerfile scanner hard-codes `WithSupportsInlineIgnore(true)` ([dockerfile/scanner.go#L11-L14](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/scanners/dockerfile/scanner.go#L11-L14)).
- `applyIgnoreRules` only checks that boolean ([generic/scanner.go#L182-L199](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/iac/scanners/generic/scanner.go#L182-L199)).
- No flag or config key that sets it to false was found. Files searched: `misconf_flags.go`, `rego_flags.go`, `report_flags.go`, `scan_flags.go`, `global_flags.go` and `pkg/misconf/scanner.go`. The last one calls `dfscanner.NewScanner(opts...)` at [L118-L119](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/misconf/scanner.go#L118-L119) and never mentions inline ignore.

**Offline behaviour**
- At run time Trivy downloads the vulnerability DB, the Java DB and the checks bundle as OCI artifacts. It may also call VEX Hub, Maven Central and remote Terraform modules ([air-gap.md#L1-L30](https://github.com/aquasecurity/trivy/blob/v0.77.0/docs/guide/advanced/air-gap.md#L1-L30)).
- The checks bundle is refreshed when more than 24h old: `updateInterval = 24 * time.Hour` ([policy.go#L27](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/policy/policy.go#L27)), checked at L235-L237.
- `--skip-check-update` loads the bundle from cache ([operation.go#L89-L97](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/commands/operation/operation.go#L89-L97)). If that fails, Trivy logs "Falling back to embedded checks" ([run.go#L729-L735](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/commands/artifact/run.go#L729-L735)).
- Other offline flags:
  - `--checks-bundle-repository` ([misconf_flags.go#L89-L92](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/misconf_flags.go#L89-L92))
  - `--skip-db-update` and `--skip-java-db-update` ([db_flags.go#L27-L46](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/db_flags.go#L27-L46))
  - `--offline-scan` ([scan_flags.go#L31-L36](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/scan_flags.go#L31-L36))
- Trivy also calls `https://check.trivy.dev/updates` ([notice.go#L39](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/notification/notice.go#L39)). The request is skipped only when both `--skip-version-check` and `--disable-telemetry` are set ([scan_flags.go#L129-L139](https://github.com/aquasecurity/trivy/blob/v0.77.0/pkg/flag/scan_flags.go#L129-L139); notice.go L51-L58).

**Distribution** ([v0.77.0 assets](https://github.com/aquasecurity/trivy/releases/tag/v0.77.0))
- Archives (tar.gz, zip on Windows): FreeBSD 64bit; Linux 32bit, 64bit, ARM, ARM64, PPC64LE, s390x; macOS 64bit and ARM64; Windows 64bit.
- Linux packages: `.deb` and `.rpm` for each Linux arch.
- Every asset has a `.sigstore.json` cosign bundle ([goreleaser.yml#L175-L184](https://github.com/aquasecurity/trivy/blob/v0.77.0/goreleaser.yml#L175-L184)).
- `trivy_0.77.0_checksums.txt` is included, plus a `bom.json` SBOM.
- Images go to docker.io/aquasec/trivy, ghcr.io/aquasecurity/trivy and public.ecr.aws/aquasecurity/trivy (L137-L151). They are cosign-signed (`docker_signs`, L186-L193).
- GitHub build-provenance attestations come from `actions/attest` over the checksums file ([reusable-release.yaml#L137-L141](https://github.com/aquasecurity/trivy/blob/v0.77.0/.github/workflows/reusable-release.yaml#L137-L141)).
- Homebrew core has 0.77.0 (formulae.brew.sh API). The advisory notes the official formula builds from source.

**Maintenance**
- 14 releases in the 12-month window (v0.69.2 through v0.77.0).
- Last default-branch commit: `775a5e4`, 2026-12-11.
- 370 open issues + PRs.
- trivy-checks: 6 releases in the window; last commit `5d3d34e`, 2026-12-08.

**Advisories on the distribution** — [GHSA-69fq-xp46-6x23](https://github.com/aquasecurity/trivy/security/advisories/GHSA-69fq-xp46-6x23) (critical, published 2026-03-21):
- Quote: "On March 19, 2026, a threat actor used compromised credentials to publish a malicious Trivy v0.69.4 release, force-push 76 of 77 version tags in `aquasecurity/trivy-action` … and replace all 7 tags in `aquasecurity/setup-trivy`".
- Quote: "On March 22, 2026, a threat actor used compromised credentials to publish a malicious Trivy v0.69.5 and v0.69.6 DockerHub images".
- The March 22 images were "pushed directly to Docker Hub using separately-compromised Docker Hub credentials (not via GitHub)".
- The advisory traces the root cause to an attack that "began in late February 2026".
- Other trivy advisories concern the tool's own code, not its distribution:
  - GHSA-mcj4-mphf-j9ff: path traversal via a crafted DB, fixed in 0.71.1.
  - GHSA-8rc5-4fr6-64pw: plugin manager, fixed in 0.72.0.
  - GHSA-q3fv-x8vg-qqm4: Helm tar bomb, fixed in 0.71.0.
  - GHSA-xcq4-m2r3-cmrj: registry credential leakage, fixed in 0.51.2.

## grype

**Release and repo**
- Latest release: [v0.122.1](https://github.com/anchore/grype/releases/tag/v0.122.1), 2026-11-18T14:14:20Z, `immutable: true`.
- License Apache-2.0. Language Go.

**What it checks**
- Known vulnerabilities in packages found in container images, filesystems and SBOMs ([README#L24](https://github.com/anchore/grype/blob/v0.122.1/README.md#L24)).
- It uses Syft v1.57.2 as a library ([go.mod#L80](https://github.com/anchore/grype/blob/v0.122.1/go.mod#L80)).
- There is no rule list.

**Config file**
- Search order is `./.grype.<ext>`, `./.grype/config.<ext>`, `~/.grype.<ext>`, then XDG `grype/config.<ext>`, via anchore/fangs v0.1.1 ([config.go#L48-L56](https://github.com/anchore/fangs/blob/v0.1.1/config.go#L48-L56), [finders.go#L20-L49](https://github.com/anchore/fangs/blob/v0.1.1/finders.go#L20-L49)). Grype pins fangs at [go.mod#L14](https://github.com/anchore/grype/blob/v0.122.1/go.mod#L14).

**Ignoring findings**
- The `ignore:` key takes a list of rules. Fields are `vulnerability`, `namespace`, `fix-state`, `match-type`, `reason`, `include-aliases`, `package.{name,version,language,type,location,upstream-name}`, `vex-status` and `vex-justification` ([grype.go#L27](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/options/grype.go#L27), [L201-L219](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/options/grype.go#L201-L219)).
- Also available: `exclude`, `ignore-states`, `only-fixed`, `only-notfixed`, `vex-documents` (L22-L41).

**Failing a build**
- `--fail-on` / `-f`, config key `fail-on-severity` (L31, L118-L121).
- The two help texts disagree on the exit code. The flag says "set the return code to 2" (L120); the config description says "the return code will be 1" (L199).

**Output formats**
- `json`, `table`, `cyclonedx`, `cyclonedx-json`, `sarif`, `template` ([format.go#L58-L65](https://github.com/anchore/grype/blob/v0.122.1/internal/format/format.go#L58-L65)).
- SARIF: yes.

**Inline suppression**
- None. Grype scans images and SBOMs, not source text.

**Offline behaviour**
- The DB listing is `https://grype.anchore.io/databases` ([client.go#L54-L61](https://github.com/anchore/grype/blob/v0.122.1/grype/db/v6/distribution/client.go#L54-L61)).
- `db.auto-update` defaults to true ([database.go#L17](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/options/database.go#L17), L33-L46; `db` key at [database_command.go#L10](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/options/database_command.go#L10)).
- `validate-age: true` and `max-allowed-built-age: 24h*5` (120h) ([curator.go#L53-L61](https://github.com/anchore/grype/blob/v0.122.1/grype/db/v6/installation/curator.go#L53-L61)).
- `grype db import FILE | URL` accepts an optional `checksum` query parameter ([db_import.go#L19-L21](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/commands/db_import.go#L19-L21)).
- An app-update check (`check-for-app-update`, default true, [grype.go#L72](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/options/grype.go#L72)) calls `https://toolbox-data.anchore.io` ([update.go#L18](https://github.com/anchore/grype/blob/v0.122.1/cmd/grype/cli/commands/update.go#L18)).

**Distribution** ([v0.122.1 assets](https://github.com/anchore/grype/releases/tag/v0.122.1))
- darwin amd64/arm64 tar.gz; linux amd64/arm64/ppc64le/s390x as tar.gz, deb and rpm; windows amd64 zip.
- `checksums.txt` plus `checksums.txt.sigstore.json`. Only the checksum file is cosign-signed (`artifacts: checksum`, [.goreleaser.yaml#L359-L368](https://github.com/anchore/grype/blob/v0.122.1/.goreleaser.yaml#L359-L368)).
- macOS binaries are signed and notarized with quill (L47).
- Docker Hub and GHCR images are built with `--provenance=false` (L100-L110). There is no `docker_signs` section.
- The release workflow has no `actions/attest` step ([release.yaml#L67-L118](https://github.com/anchore/grype/blob/v0.122.1/.github/workflows/release.yaml#L67-L118)).
- Homebrew: a cask in anchore/homebrew-grype (goreleaser L84-L88), and homebrew-core at 0.122.1.

**Maintenance**
- 29 releases in the window. Last commit `8f7a55e`, 2026-12-11. 491 open issues + PRs.

**Advisories**
- None concern the distribution.
- [GHSA-6gxw-85q2-q646](https://github.com/anchore/grype/security/advisories/GHSA-6gxw-85q2-q646): credential disclosure in JSON output, fixed in 0.104.1.

## syft

**Release and repo**
- Latest release: [v1.57.2](https://github.com/anchore/syft/releases/tag/v1.57.2), 2026-11-16T20:05:41Z, `immutable: true`.
- License Apache-2.0. Language Go.

**What it produces**
- SBOMs in these encoders ([encoders.go#L32-L67](https://github.com/anchore/syft/blob/v1.57.2/syft/format/encoders.go#L32-L67)):
  - `syft-json`
  - `cyclonedx-json` and `cyclonedx-xml`: versions 1.2–1.7, default 1.7 ([cyclonedxutil/versions.go#L16-L28](https://github.com/anchore/syft/blob/v1.57.2/syft/format/internal/cyclonedxutil/versions.go#L16-L28))
  - `spdx-json`: 2.2 and 2.3, default 2.3
  - `spdx-tag-value`: adds 2.1 ([spdxutil/versions.go#L8-L23](https://github.com/anchore/syft/blob/v1.57.2/syft/format/internal/spdxutil/versions.go#L8-L23))
  - `github-json`, `syft-table`, `syft-text`, `purls`, `template`
- Syft has no SARIF output, rule list or inline suppression.

**BuildKit**
- BuildKit v0.35.2 sets `defaultSBOMGenerator = "docker/buildkit-syft-scanner:stable-1"` ([parse.go#L17](https://github.com/moby/buildkit/blob/v0.35.2/frontend/attestations/parse.go#L17)). Its docs call that the "builtin default scanner" ([sbom.md#L20-L21](https://github.com/moby/buildkit/blob/v0.35.2/docs/attestations/sbom.md#L20-L21)).
- docker/buildkit-syft-scanner v1.13.0 (2026-11-24) depends on `github.com/anchore/syft v1.57.2` ([go.mod#L8](https://github.com/docker/buildkit-syft-scanner/blob/v1.13.0/go.mod#L8)).

**Config**
- Same fangs v0.1.1 search order as grype, with the app name `syft` ([go.mod#L15-L16](https://github.com/anchore/syft/blob/v1.57.2/go.mod#L15-L16)).

**Offline behaviour**
- There is no vulnerability DB.
- `check-for-app-update` defaults to true ([update_check.go#L6-L11](https://github.com/anchore/syft/blob/v1.57.2/cmd/syft/internal/options/update_check.go#L6-L11)) and calls `https://toolbox-data.anchore.io` ([update.go#L26](https://github.com/anchore/syft/blob/v1.57.2/cmd/syft/internal/commands/update.go#L26)).
- Remote license lookups default to false unless turned on via `enrich` ([catalog.go#L45](https://github.com/anchore/syft/blob/v1.57.2/cmd/syft/internal/options/catalog.go#L45), L199-L221).

**Distribution** ([v1.57.2 assets](https://github.com/anchore/syft/releases/tag/v1.57.2))
- darwin amd64/arm64; linux amd64/arm64/ppc64le/riscv64/s390x as tar.gz, deb and rpm; windows amd64/arm64 zip.
- One `.sbom` per archive ([.goreleaser.yaml#L160-L169](https://github.com/anchore/syft/blob/v1.57.2/.goreleaser.yaml#L160-L169)).
- `checksums.txt` plus a `.sigstore.json` on the checksums only (L172-L180).
- Images built with `--provenance=false` (L112-L114).
- No `actions/attest` step in [release.yaml](https://github.com/anchore/syft/blob/v1.57.2/.github/workflows/release.yaml); only `id-token: write` for keyless signing (L76).
- homebrew-core at 1.57.2.

**Maintenance**
- 29 releases in the window. Last commit `b13b411`, 2026-12-11. 817 open issues + PRs.

**Advisories**
- None concern the distribution.
- GHSA-rjcw-vg7j-m9rc: temp-file cleanup, fixed in 1.42.3.
- GHSA-mw2c-m758-9v5q: memory exhaustion, fixed in 1.52.0.
- GHSA-jp7v-3587-2956: 2023, fixed in 0.70.0.

## cosign

**Release and repo**
- Latest per `/releases/latest`: [v3.1.6](https://github.com/sigstore/cosign/releases/tag/v3.1.6), 2026-11-25T22:06:06Z, `immutable: true`.
- The v2 line published v2.6.6 later, on 2026-12-03.
- License Apache-2.0. Language Go.

**What it checks and produces**
- It signs and verifies image signatures and in-toto attestations.
- `verify-attestation`: "Verify an attestation on the supplied container image" ([verify.go#L160-L163](https://github.com/sigstore/cosign/blob/v3.1.6/cmd/cosign/cli/verify.go#L160-L163)).
- `--type` defaults to `custom`. Accepted values: "slsaprovenance|slsaprovenance02|slsaprovenance1|link|spdx|spdxjson|cyclonedx|vuln|openvex|custom) or an URI" ([predicate.go#L65-L66](https://github.com/sigstore/cosign/blob/v3.1.6/cmd/cosign/cli/options/predicate.go#L65-L66)).
- `--policy`: "specify CUE or Rego files with policies to be used for validation" ([verify.go#L187-L189](https://github.com/sigstore/cosign/blob/v3.1.6/cmd/cosign/cli/options/verify.go#L187-L189)).
- There is no rule list, config file, SARIF output or inline suppression.

**Offline behaviour**
- `--offline` is deprecated with the message "To verify in an airgapped environment, provide a --bundle with the signature and verification material, and a --trusted-root file with the service keys and certificates" ([verify.go#L42-L44](https://github.com/sigstore/cosign/blob/v3.1.6/cmd/cosign/cli/options/verify.go#L42-L44); `--trusted-root` at L71).

**Distribution** ([v3.1.6 assets](https://github.com/sigstore/cosign/releases/tag/v3.1.6))
- Raw binaries: linux amd64/arm/arm64/ppc64le/riscv64/s390x plus pivkey-pkcs11 amd64/arm64; darwin amd64/arm64; windows amd64.
- Packages: rpm, deb and apk.
- Each binary has a keyless `.sigstore.json`, a GCP-KMS-key `-kms.sigstore.json` and a `.sbom.json`. Packages and the checksums file carry keyless bundles ([.goreleaser.yml#L184-L205](https://github.com/sigstore/cosign/blob/v3.1.6/.goreleaser.yml#L184-L205)).
- `cosign_checksums.txt` and `release-cosign.pub` are included.
- Images are signed with both the KMS key and keyless ([ko-sign-release-images.sh#L40-L50](https://github.com/sigstore/cosign/blob/v3.1.6/release/ko-sign-release-images.sh#L40-L50)).
- The release runs in Google Cloud Build via `sigstore/community` reusable-release.yml@main ([cut-release.yml#L33-L45](https://github.com/sigstore/cosign/blob/v3.1.6/.github/workflows/cut-release.yml#L33-L45)).
- No SLSA provenance asset is in the asset list.
- homebrew-core at 3.1.6.

**Maintenance**
- 14 releases in the window: 9 on v3, 5 on v2. Last commit `0958676`, 2026-12-10. 164 open issues + PRs.

**Advisories**
- None concern the distribution.
- Verification advisories in 2026:
  - Four published 2026-12-03, fixed in 3.1.6 / 2.6.6: GHSA-8984-84r5-8mvx ("`cosign verify` did not require an attestation with the predicate type generated by `cosign sign`"), GHSA-m887-h3mp-ww97, GHSA-vv3j-mww7-7h5p, GHSA-2x42-5f92-cm4x.
  - GHSA-fx35-mq7g-6g98 (high, fixed in 3.1.3 / 2.6.5).
  - Three earlier in 2026.
- Older: GHSA-vjxv-45g9-9296 (2022), "`cosign verify-attestation --type` can report a false positive if any attestation exists".

## dockle

**Release and repo**
- Latest release: [v0.4.15](https://github.com/goodwithtech/dockle/releases/tag/v0.4.15), 2025-01-06T06:08:16Z, `immutable: false`.
- No release since. 0 releases in the window.
- Commits continue: the last is `676188b` on 2026-12-01 on `master`. 50 open issues + PRs.
- GitHub reports Apache-2.0 and the [LICENSE](https://github.com/goodwithtech/dockle/blob/v0.4.15/LICENSE) is Apache 2.0. The nfpm package metadata says `license: "AGPL"` ([goreleaser.yaml#L34](https://github.com/goodwithtech/dockle/blob/v0.4.15/goreleaser.yaml#L34)).
- Language Go.

**What it checks**
- Built images (config plus filesystem), not Dockerfile text.
- 16 checkpoints in [checkpoint.go](https://github.com/goodwithtech/dockle/blob/v0.4.15/pkg/types/checkpoint.go): codes at L5-L24, levels at L37-L55, titles at L59-L75.

| Code | Title | Default level |
|---|---|---|
| CIS-DI-0001 | Create a user for the container | Warn |
| CIS-DI-0005 | Enable Content trust for Docker | Info |
| CIS-DI-0006 | Add HEALTHCHECK instruction to the container image | Info |
| CIS-DI-0007 | Do not use update instructions alone in the Dockerfile | Fatal |
| CIS-DI-0008 | Confirm safety of setuid/setgid files | Info |
| CIS-DI-0009 | Use COPY instead of ADD in Dockerfile | Fatal |
| CIS-DI-0010 | Do not store credential in environment variables/files | Fatal |
| DKL-DI-0001 | Avoid sudo command | Fatal |
| DKL-DI-0002 | Avoid sensitive directory mounting | Fatal |
| DKL-DI-0003 | Avoid "apt-get dist-upgrade" | Warn |
| DKL-DI-0004 | Use "apk add" with --no-cache | Fatal |
| DKL-DI-0005 | Clear apt-get caches | Fatal |
| DKL-DI-0006 | Avoid latest tag | Warn |
| DKL-LI-0001 | Avoid empty password | Fatal |
| DKL-LI-0002 | Be unique UID/GROUP | Fatal |
| DKL-LI-0003 | Only put necessary files | Info |

**Ignoring checks**
- `.dockleignore` file ([config.go#L14-L16](https://github.com/goodwithtech/dockle/blob/v0.4.15/config/config.go#L14-L16), read at L53-L77).
- `-i/--ignore` or `DOCKLE_IGNORES` ([app.go#L48-L50](https://github.com/goodwithtech/dockle/blob/v0.4.15/pkg/app.go#L48-L50)).
- `--exit-code` and `--exit-level` (L94-L103).
- No inline suppression, since dockle scans images.

**Output formats**
- "output format (list, json, sarif)" (app.go L83-L86). SARIF: yes.

**Offline behaviour**
- No DB.
- Needs a Docker daemon, a registry, or `--input` with a tar file (app.go L44-L46).
- `--version-check` is an opt-in bool. It fetches `https://github.com/goodwithtech/dockle/releases/latest` ([fetch.go#L46](https://github.com/goodwithtech/dockle/blob/v0.4.15/pkg/utils/fetch.go#L46); [run.go#L42-L48](https://github.com/goodwithtech/dockle/blob/v0.4.15/pkg/run.go#L42-L48)).

**Distribution**
- Linux 386/64bit/ARM/ARM64/loong64 as tar.gz, deb, rpm and apk; macOS 64bit and ARM64 ([goreleaser goos darwin/linux, L12-L21](https://github.com/goodwithtech/dockle/blob/v0.4.15/goreleaser.yaml#L12-L21)). No Windows build.
- `checksums.txt` is included. There are no signatures or attestations.
- Homebrew tap `goodwithtech/homebrew-r` (L72-L80). homebrew-core has no formula (404).
- Docker Hub and GHCR images.

**Advisories**
- None published on the repo.

## dclint

**Release and repo**
- Latest release: [v3.1.0](https://github.com/zavoloklom/docker-compose-linter/releases/tag/v3.1.0), 2025-07-24T15:41:59Z, `immutable: false`.
- 0 releases in the window.
- License MIT ([package.json](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/package.json), [LICENSE](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/LICENSE)). Language TypeScript.
- Last commit on `main`: `c49696e`, 2025-09-15 ("ci(deps): bump actions/download-artifact…"). 39 open issues + PRs.

**Rules: 15** ([src/rules/](https://github.com/zavoloklom/docker-compose-linter/tree/v3.1.0/src/rules))

| Rule name | Description (`meta.description`) | type / severity | fixable | Source |
|---|---|---|---|---|
| `no-build-and-image` | Each service must use either `build` or `image`, not both. | error / major | false | [#L18-L32](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/no-build-and-image-rule.ts#L18-L32) |
| `no-duplicate-container-names` | Container names must be unique to prevent conflicts and ensure proper container management. | error / critical | false | [#L10-L24](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/no-duplicate-container-names-rule.ts#L10-L24) |
| `no-duplicate-exported-ports` | Exported ports must be unique to avoid conflicts. | error / critical | false | [#L11-L25](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/no-duplicate-exported-ports-rule.ts#L11-L25) |
| `no-quotes-in-volumes` | Values in the `volumes` section should not be enclosed in quotes. | warning / info | true | [#L10-L24](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/no-quotes-in-volumes-rule.ts#L10-L24) |
| `no-unbound-port-interfaces` | Exported ports must be bound to specific interfaces to avoid unintentional exposure. | error / major | false | [#L11-L25](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/no-unbound-port-interfaces-rule.ts#L11-L25) |
| `no-version-field` | The `version` field must be absent in the configuration. | error / minor | true | [#L7-L21](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/no-version-field-rule.ts#L7-L21) |
| `require-project-name-field` | The `name` field should be included in the configuration. | warning / minor | false | [#L5-L19](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/require-project-name-field-rule.ts#L5-L19) |
| `require-quotes-in-ports` | Ports in `ports` and `expose` sections should be enclosed in quotes. | warning / minor | true | [#L19-L33](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/require-quotes-in-ports-rule.ts#L19-L33) |
| `service-container-name-regex` | Container names must match the pattern `${…containerNameRegex}` to comply with Docker naming conventions. (regex L24: `/^[a-zA-Z0-9][a-zA-Z0-9_.-]+$/u`) | error / critical | false | [#L10-L27](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/service-container-name-regex-rule.ts#L10-L27) |
| `service-dependencies-alphabetical-order` | Services in the `depends_on` section should be sorted alphabetically. | warning / info | true | [#L10-L24](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/service-dependencies-alphabetical-order-rule.ts#L10-L24) |
| `service-image-require-explicit-tag` | Services must use a specific image tag instead of "latest", "stable" or similar or no tag. | error / major | false | [#L18-L32](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/service-image-require-explicit-tag-rule.ts#L18-L32) |
| `service-keys-order` | Keys within each service should follow a specific order. | warning / minor | true | [#L32-L46](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/service-keys-order-rule.ts#L32-L46) |
| `service-ports-alphabetical-order` | The list of ports in a service should be sorted alphabetically. | warning / info | true | [#L11-L25](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/service-ports-alphabetical-order-rule.ts#L11-L25) |
| `services-alphabetical-order` | Services should be sorted alphabetically. | warning / minor | true | [#L10-L24](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/services-alphabetical-order-rule.ts#L10-L24) |
| `top-level-properties-order` | Top-level properties should follow a specific order. | warning / major | true | [#L30-L44](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/rules/top-level-properties-order-rule.ts#L30-L44) |

**Config**
- Loaded with `cosmiconfigSync('dclint')` ([config-loader.ts#L35](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/config/config-loader.ts#L35)).
- README lists `.dclintrc`, `dclint.config.js` and a `dclint` key in package.json ([README#L260-L270](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/README.md#L260-L270)).
- Keys: `rules` (level `0 | 1 | 2`, optionally with options), `quiet`, `debug`, `exclude` ([config.types.ts](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/config/config.types.ts)).
- CLI: `--disable-rule` ([cli.ts#L85-L89](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/cli/cli.ts#L85-L89)) and `-c/--config` (L48).

**Output formats**
- Built-ins: codeclimate, compact, github, json, junit, rdjson, stylish ([formatters/index.ts](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/formatters/index.ts)).
- No built-in SARIF.
- Custom formatters load from a `./path` or a `dclint-formatter-*` module ([formatter-loader.ts#L17-L41](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/util/formatter-loader.ts#L17-L41)).

**Inline suppression** ([comments-handler.ts](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/util/comments-handler.ts))
- `# dclint disable-file` (L6).
- `# dclint disable [rules]` on the first non-empty line (L18).
- `# dclint disable-line [rules]` (L47).
- `lintContent` applies them unconditionally ([linter.ts#L33-L55](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/linter/linter.ts#L33-L55); disable-file at L137-L139).
- The `Config` type has no key for this, and no CLI option for it exists in cli.ts.

**Offline behaviour**
- The Compose schema is bundled ([schema-loader.ts#L1-L13](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/src/util/schema-loader.ts#L1-L13)). No network fetch was found in the files read.

**Distribution**
- [v3.1.0 assets](https://github.com/zavoloklom/docker-compose-linter/releases/tag/v3.1.0): `dclint-alpine-amd64`, `dclint-alpine-arm64`, `dclint-bullseye-amd64`, `dclint-bullseye-arm64`, plus CHANGELOG.md and README.md.
- These are Node SEA builds produced by a `build_sea` job (matrix: alpine and bullseye × amd64 and arm64; [main.yml#L143-L180](https://github.com/zavoloklom/docker-compose-linter/blob/v3.1.0/.github/workflows/main.yml#L143-L180)). All are Linux.
- No checksums and no signatures.
- npm `dclint` 3.1.0 (2025-07-24) has the npm registry signature but `attestations: null` (no provenance; registry.npmjs.org/dclint).
- Docker Hub `zavoloklom/dclint`, built in main.yml L286-L325 with no signing step.

**Advisories**
- None published on the repo.

## KICS

**Release and repo**
- Latest release: [v2.2.3](https://github.com/Checkmarx/kics/releases/tag/v2.2.3), 2026-12-04T17:46:22Z, `immutable: true`.
- License Apache-2.0. GitHub reports the language as "Open Policy Agent" (the engine is Go).

**Queries**
- [assets/queries/dockerfile](https://github.com/Checkmarx/kics/tree/v2.2.3/assets/queries/dockerfile): 48 directories.
- [assets/queries/dockerCompose](https://github.com/Checkmarx/kics/tree/v2.2.3/assets/queries/dockerCompose): 21 directories.
- Each has a `metadata.json` and a `query.rego` (69 `query.rego` files in total).
- The platform-agnostic query `common/passwords_and_secrets` (ID `a88baa34-e2ad-44ea-ad6f-8cac87bc7c71`, titled "Passwords And Secrets") also applies.

Dockerfile (48):

| Query ID | `queryName` | Severity | metadata.json |
|---|---|---|---|
| `9513a694-aa0d-41d8-be61-3271e056f36b` | Add Instead of Copy | MEDIUM | [add_instead_of_copy](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/add_instead_of_copy/metadata.json) |
| `ae9c56a6-3ed1-4ac0-9b54-31267f51151d` | Apk Add Using Local Cache Path | INFO | [apk_add_using_local_cache_path](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/apk_add_using_local_cache_path/metadata.json) |
| `df746b39-6564-4fed-bf85-e9c44382303c` | Apt Get Install Lists Were Not Deleted | INFO | [apt_get_install_lists_were_not_deleted](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/apt_get_install_lists_were_not_deleted/metadata.json) |
| `965a08d7-ef86-4f14-8792-4a3b2098937e` | Apt Get Install Pin Version Not Defined | MEDIUM | [apt_get_install_pin_version_not_defined](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/apt_get_install_pin_version_not_defined/metadata.json) |
| `77783205-c4ca-4f80-bb80-c777f267c547` | APT-GET Missing Flags To Avoid Manual Input | LOW | [apt_get_missing_flags_to_avoid_manual_input](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/apt_get_missing_flags_to_avoid_manual_input/metadata.json) |
| `7384dfb2-fcd1-4fbf-91cd-6c44c318c33c` | APT-GET Not Avoiding Additional Packages | INFO | [apt_get_not_avoiding_additional_packages](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/apt_get_not_avoiding_additional_packages/metadata.json) |
| `8a301064-c291-4b20-adcb-403fe7fd95fd` | Changing Default Shell Using RUN Command | MEDIUM | [changing_default_shell_using_run_command](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/changing_default_shell_using_run_command/metadata.json) |
| `aa93e17f-b6db-4162-9334-c70334e7ac28` | Chown Flag Exists | LOW | [chown_flag_exists](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/chown_flag_exists/metadata.json) |
| `cdddb86f-95f6-4fc4-b5a1-483d9afceb2b` | COPY '--from' References Current FROM Alias | LOW | [copy_from_references_current_from_alias](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/copy_from_references_current_from_alias/metadata.json) |
| `6db6e0c2-32a3-4a2e-93b5-72c35f4119db` | Copy With More Than Two Arguments Not Ending With Slash | LOW | [copy_with_more_than_two_arguments_not_ending_with_slash](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/copy_with_more_than_two_arguments_not_ending_with_slash/metadata.json) |
| `4b410d24-1cbe-4430-a632-62c9a931cf1c` | Curl or Wget Instead of Add | LOW | [curl_or_wget_instead_of_add](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/curl_or_wget_instead_of_add/metadata.json) |
| `5907595b-5b6d-4142-b173-dbb0e73fbff8` | Exposing Port 22 (SSH) | LOW | [exposing_port_22](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/exposing_port_22/metadata.json) |
| `22cd11f7-9c6c-4f6e-84c0-02058120b341` | Gem Install Without Version | MEDIUM | [gem_install_without_version](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/gem_install_without_version/metadata.json) |
| `b03a748a-542d-44f4-bb86-9199ab4fd2d5` | Healthcheck Instruction Missing | LOW | [healthcheck_instruction_missing](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/healthcheck_instruction_missing/metadata.json) |
| `9efb0b2d-89c9-41a3-91ca-dcc0aec911fd` | Image Version Not Explicit | MEDIUM | [image_version_not_explicit](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/image_version_not_explicit/metadata.json) |
| `f45ea400-6bbe-4501-9fc7-1c3d75c32067` | Image Version Using 'latest' | MEDIUM | [image_version_using_latest](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/image_version_using_latest/metadata.json) |
| `67fd0c4a-68cf-46d7-8c41-bc9fba7e40ae` | Last User Is 'root' | HIGH | [last_user_is_root](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/last_user_is_root/metadata.json) |
| `99614418-f82b-4852-a9ae-5051402b741c` | MAINTAINER Instruction Being Used | LOW | [maintainer_instruction_being_used](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/maintainer_instruction_being_used/metadata.json) |
| `295acb63-9246-4b21-b441-7c1f1fb62dc0` | Missing Dnf Clean All | LOW | [missing_dnf_clean_all](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/missing_dnf_clean_all/metadata.json) |
| `7ebd323c-31b7-4e5b-b26f-de5e9e477af8` | Missing Flag From Dnf Install | LOW | [missing_flag_from_dnf_install](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/missing_flag_from_dnf_install/metadata.json) |
| `fd54f200-402c-4333-a5a4-36ef6709af2f` | Missing User Instruction | HIGH | [missing_user_instruction](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/missing_user_instruction/metadata.json) |
| `93d88cf7-f078-46a8-8ddc-178e03aeacf1` | Missing Version Specification In dnf install | MEDIUM | [missing_version_specification_in_dnf_install](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/missing_version_specification_in_dnf_install/metadata.json) |
| `38300d1a-feb2-4a48-936a-d1ef1cd24313` | Missing Zypper Clean | LOW | [missing_zypper_clean](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/missing_zypper_clean/metadata.json) |
| `45e1fca5-f90e-465d-825f-c2cb63fa3944` | Missing Zypper Non-interactive Switch | MEDIUM | [missing_zypper_non_interactive_switch](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/missing_zypper_non_interactive_switch/metadata.json) |
| `41c195f4-fc31-4a5c-8a1b-90605538d49f` | Multiple CMD Instructions Listed | LOW | [multiple_cmd_instructions_listed](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/multiple_cmd_instructions_listed/metadata.json) |
| `6938958b-3f1a-451c-909b-baeee14bdc97` | Multiple ENTRYPOINT Instructions Listed | LOW | [multiple_entrypoint_instructions_listed](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/multiple_entrypoint_instructions_listed/metadata.json) |
| `0008c003-79aa-42d8-95b8-1c2fe37dbfe6` | Multiple RUN, ADD, COPY, Instructions Listed | LOW | [multiple_run_add_copy_instructions_listed](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/multiple_run_add_copy_instructions_listed/metadata.json) |
| `34945ae8-730d-424c-8279-b064d9f108de` | Not Using Proper Exec Form In CMD And ENTRYPOINT Arguments | MEDIUM | [not_using_proper_exec_form_in_cmd_and_entrypoint_arguments](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/not_using_proper_exec_form_in_cmd_and_entrypoint_arguments/metadata.json) |
| `e36d8880-3f78-4546-b9a1-12f0745ca0d5` | NPM Install Command Without Pinned Version | MEDIUM | [npm_install_without_pinned_version](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/npm_install_without_pinned_version/metadata.json) |
| `f2f903fb-b977-461e-98d7-b3e2185c6118` | Pip install Keeping Cached Packages | LOW | [pip_install_keeping_cached_packages](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/pip_install_keeping_cached_packages/metadata.json) |
| `f4a6bcd3-e231-4acf-993c-aa027be50d2e` | RUN Instruction Using 'cd' Instead of WORKDIR | LOW | [run_command_cd_instead_of_workdir](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/run_command_cd_instead_of_workdir/metadata.json) |
| `b84a0b47-2e99-4c9f-8933-98bcabe2b94d` | Run Using apt | LOW | [run_using_apt](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/run_using_apt/metadata.json) |
| `8ada6e80-0ade-439e-b176-0b28f6bce35a` | Run Using Sudo | MEDIUM | [run_using_sudo](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/run_using_sudo/metadata.json) |
| `fc775e75-fcfb-4c98-b2f2-910c5858b359` | Run Using 'wget' and 'curl' | LOW | [run_using_wget_and_curl](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/run_using_wget_and_curl/metadata.json) |
| `9b6b0f38-92a2-41f9-b881-3a1083d99f1b` | Run Utilities And POSIX Commands | INFO | [run_utilities_and_posix_commands](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/run_utilities_and_posix_commands/metadata.json) |
| `f2daed12-c802-49cd-afed-fe41d0b82fed` | Same Alias In Different Froms | LOW | [same_alias_in_different_froms](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/same_alias_in_different_froms/metadata.json) |
| `efbf148a-67e9-42d2-ac47-02fa1c0d0b22` | Shell Running A Pipe Without Pipefail Flag | LOW | [shell_running_a_pipe_without_pipefail_flag](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/shell_running_a_pipe_without_pipefail_flag/metadata.json) |
| `71bf8cf8-f0a1-42fa-b9d2-d10525e0a38e` | UNIX Ports Out Of Range | INFO | [unix_ports_out_of_range](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/unix_ports_out_of_range/metadata.json) |
| `d3499f6d-1651-41bb-a9a7-de925fea487b` | Unpinned Package Version in Apk Add | MEDIUM | [unpinned_package_version_in_apk_add](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/unpinned_package_version_in_apk_add/metadata.json) |
| `02d9c71f-3ee8-4986-9c27-1a20d0d19bfc` | Unpinned Package Version in Pip Install | MEDIUM | [unpinned_package_version_in_pip_install](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/unpinned_package_version_in_pip_install/metadata.json) |
| `9bae49be-0aa3-4de5-bab2-4c3a069e40cd` | Update Instruction Alone | LOW | [update_instruction_alone](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/update_instruction_alone/metadata.json) |
| `b16e8501-ef3c-44e1-a543-a093238099c9` | Using Platform Flag with FROM Command | INFO | [using_platform_with_from](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/using_platform_with_from/metadata.json) |
| `68a51e22-ae5a-4d48-8e87-b01a323605c9` | Using Unnamed Build Stages | LOW | [using_unnamed_build_stages](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/using_unnamed_build_stages/metadata.json) |
| `6b376af8-cfe8-49ab-a08d-f32de23661a4` | WORKDIR Path Not Absolute | LOW | [workdir_path_not_absolute](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/workdir_path_not_absolute/metadata.json) |
| `00481784-25aa-4a55-8633-3136dfcf4f37` | Yum Clean All Missing | LOW | [yum_clean_all_missing](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/yum_clean_all_missing/metadata.json) |
| `6e19193a-8753-436d-8a09-76dcff91bb03` | Yum Install Allows Manual Input | LOW | [yum_install_allows_manual_input](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/yum_install_allows_manual_input/metadata.json) |
| `6452c424-1d92-4deb-bb18-a03e95d579c4` | Yum install Without Version | MEDIUM | [yum_install_without_version](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/yum_install_without_version/metadata.json) |
| `562952e4-0348-4dea-9826-44f3a2c6117b` | Zypper Install Without Version | LOW | [zypper_install_without_version](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerfile/zypper_install_without_version/metadata.json) |

dockerCompose (21):

| Query ID | `queryName` | Severity | metadata.json |
|---|---|---|---|
| `4d9f44c6-2f4a-4317-9bb5-267adbea0232` | Cgroup Not Default | MEDIUM | [cgroup_not_default](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/cgroup_not_default/metadata.json) |
| `ce76b7d0-9e77-464d-b86f-c5c48e03e22d` | Container Capabilities Unrestricted | MEDIUM | [container_capabilities_unrestricted](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/container_capabilities_unrestricted/metadata.json) |
| `451d79dc-0588-476a-ad03-3c7f0320abb3` | Container Traffic Not Bound To Host Interface | MEDIUM | [container_traffic_not_bound_to_host_interface](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/container_traffic_not_bound_to_host_interface/metadata.json) |
| `6b610c50-99fb-4ef0-a5f3-e312fd945bc3` | Cpus Not Limited | LOW | [cpus_not_limited](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/cpus_not_limited/metadata.json) |
| `404fde2c-bc4b-4371-9747-7054132ac953` | Default Seccomp Profile Disabled | MEDIUM | [default_seccomp_profile_disabled](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/default_seccomp_profile_disabled/metadata.json) |
| `d6355c88-1e8d-49e9-b2f2-f8a1ca12c75b` | Docker Socket Mounted In Container | HIGH | [docker_socket_mounted_in_container](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/docker_socket_mounted_in_container/metadata.json) |
| `698ed579-b239-4f8f-a388-baa4bcb13ef8` | Healthcheck Not Set | MEDIUM | [healthcheck_not_set](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/healthcheck_not_set/metadata.json) |
| `4f31dd9f-2cc3-4751-9b53-67e4af83dac0` | Host Namespace is Shared | MEDIUM | [host_namespace_is_shared](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/host_namespace_is_shared/metadata.json) |
| `bb9ac4f7-e13b-423d-a010-c74a1bfbe492` | Memory Not Limited | MEDIUM | [memory_not_limited](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/memory_not_limited/metadata.json) |
| `27fcc7d6-c49b-46e0-98f1-6c082a6a2750` | No New Privileges Not Set | HIGH | [no_new_privileges_not_set](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/no_new_privileges_not_set/metadata.json) |
| `221e0658-cb2a-44e3-b08a-db96a341d6fa` | Pids Limit Not Set | MEDIUM | [pids_limit_not_set](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/pids_limit_not_set/metadata.json) |
| `ae5b6871-7f45-42e0-bb4c-ab300c4d2026` | Privileged Containers Enabled | HIGH | [privileged_containers_enabled](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/privileged_containers_enabled/metadata.json) |
| `bc2908f3-f73c-40a9-8793-c1b7d5544f79` | Privileged Ports Mapped In Container | MEDIUM | [privileged_ports_mapped_in_container](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/privileged_ports_mapped_in_container/metadata.json) |
| `2fc99041-ddad-49d5-853f-e35e70a48391` | Restart Policy On Failure Not Set To 5 | MEDIUM | [restart_policy_on_failure_not_set_to_5](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/restart_policy_on_failure_not_set_to_5/metadata.json) |
| `610e266e-6c12-4bca-9925-1ed0cd29742b` | Security Opt Not Set | MEDIUM | [security_opt_not_set](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/security_opt_not_set/metadata.json) |
| `baa3890f-bed7-46f5-ab8f-1da8fc91c729` | Shared Host IPC Namespace | MEDIUM | [shared_host_ipc_namespace](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/shared_host_ipc_namespace/metadata.json) |
| `071a71ff-f868-47a4-ac0b-3c59e4ab5443` | Shared Host Network Namespace | MEDIUM | [shared_host_network_namespace](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/shared_host_network_namespace/metadata.json) |
| `8af7162d-6c98-482f-868e-0d33fb675ca8` | Shared Host User Namespace | MEDIUM | [shared_host_user_namespace](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/shared_host_user_namespace/metadata.json) |
| `8c978947-0ff6-485c-b0c2-0bfca6026466` | Shared Volumes Between Containers | INFO | [shared_volumes_between_containers](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/shared_volumes_between_containers/metadata.json) |
| `1c1325ff-831d-43a1-973e-839ae57dfcc0` | Volume Has Sensitive Host Directory | HIGH | [volume_has_sensitive_host_directory](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/volume_has_sensitive_host_directory/metadata.json) |
| `baa452f0-1f21-4a25-ace5-844e7a5f410d` | Volume Mounted In Multiple Containers | HIGH | [volume_mounted_in_multiple_containers](https://github.com/Checkmarx/kics/blob/v2.2.3/assets/queries/dockerCompose/volume_mounted_in_multiple_containers/metadata.json) |


**Config**
- Default file is `kics.config` ([constants.go#L105-L106](https://github.com/Checkmarx/kics/blob/v2.2.3/internal/constants/constants.go#L105-L106)). JSON, TOML, YAML and HCL are accepted ([configuration-file.md#L6](https://github.com/Checkmarx/kics/blob/v2.2.3/docs/configuration-file.md#L6)).
- Selection keys and flags: `include-queries`, `exclude-queries`, `exclude-categories`, `exclude-severities`, `exclude-results` (by similarity ID), `exclude-paths`, `fail-on`, `type` / `exclude-type` ([scan-flags.json](https://github.com/Checkmarx/kics/blob/v2.2.3/internal/console/assets/scan-flags.json)).

**Output formats**
- json, sarif, html, glsast, pdf, sonarqube, cyclonedx, junit, asff, csv, codeclimate ([helpers.go#L28-L39](https://github.com/Checkmarx/kics/blob/v2.2.3/internal/console/helpers/helpers.go#L28-L39)).
- SARIF: yes.

**Inline suppression**
- File-start comments `# kics-scan ignore`, `enable=<ids>` and `disable=<ids>`, plus `ignore-line` and `ignore-block` anywhere ([running-kics.md#L155-L214](https://github.com/Checkmarx/kics/blob/v2.2.3/docs/running-kics.md#L155-L214)).
- Code paths:
  - Header commands are parsed in [parser.go#L89-L122](https://github.com/Checkmarx/kics/blob/v2.2.3/pkg/parser/parser.go#L89-L122).
  - A file is dropped when `Commands["ignore"]` is set ([model.go#L271-L278](https://github.com/Checkmarx/kics/blob/v2.2.3/pkg/model/model.go#L271-L278)).
  - `ShouldSkipVulnerability` and `checkComment` apply the rest ([inspector.go#L595](https://github.com/Checkmarx/kics/blob/v2.2.3/pkg/engine/inspector.go#L595), L608, L618-L625, L655-L662).
  - The Dockerfile parser handles ignore-line/block at [docker/parser.go#L55-L75](https://github.com/Checkmarx/kics/blob/v2.2.3/pkg/parser/docker/parser.go#L55-L75).
- None of these paths reads a flag. `scan-flags.json` and `kics-flags.json` contain no option to turn comment commands off.

**Offline behaviour**
- Queries are read from disk; the image copies `assets/queries` ([Dockerfile#L43-L46](https://github.com/Checkmarx/kics/blob/v2.2.3/Dockerfile#L43-L46)). There is no vulnerability DB.
- The official image is built with `SENTRY_DSN` and `DESCRIPTIONS_URL` from secrets (Dockerfile L11-L12, L28; [release-dkr-image.yml#L150-L151](https://github.com/Checkmarx/kics/blob/v2.2.3/.github/workflows/release-dkr-image.yml#L150-L151)).
- Sentry crash reporting is turned off only when `DISABLE_CRASH_REPORT` is `"0"` or `"false"` ([kics.go#L107-L114](https://github.com/Checkmarx/kics/blob/v2.2.3/internal/console/kics.go#L107-L114)). That is the code's literal check.
- The code that uses `BaseURL` (the descriptions endpoint) was not located.

**Distribution**
- v2.2.3, v2.2.2, v2.2.1, v2.2.0 and v2.1.21 have 0 release assets.
- The last release with binaries is [v2.1.20](https://github.com/Checkmarx/kics/releases/tag/v2.1.20) (2026-03-03). It had darwin/linux/windows amd64 and arm64 archives, `checksums.txt`, `checksums.txt.asc` (GPG) and `kics-signing-key.asc`.
- Current channels:
  - Docker Hub `checkmarx/kics`, linux/amd64 and arm64. The workflow has no signing or attestation step; `id-token: write` is used only for the Docker Hub OIDC login ([release-dkr-image.yml#L48-L53](https://github.com/Checkmarx/kics/blob/v2.2.3/.github/workflows/release-dkr-image.yml#L48-L53)).
  - homebrew-core `kics` 2.2.3, built from the source tarball ([kics.rb@ae58cb5](https://github.com/Homebrew/homebrew-core/blob/ae58cb52ca11278589ba784e0d3745f7ddebff45/Formula/k/kics.rb#L4-L6)).

**Maintenance**
- 8 releases in the window. Last commit on `master`: `7970629`, 2026-12-04. 376 open issues + PRs.

**Advisories**
- Checkmarx/kics and Checkmarx/kics-github-action have no published GHSAs.
- The vendor incident page [checkmarx.com/blog/ongoing-security-updates](https://checkmarx.com/blog/ongoing-security-updates/) is unversioned; it was read on 2026-12-13. It states:
  - The attacker injected malicious payloads into `checkmarx/kics-github-action`, "available between 12:58 and 16:50 UTC" on 2026-03-23. The safe release is "kics-github-action — v2.1.20 (released March 23, 2026)".
  - A second wave on 2026-04-22 affected the "Checkmarx public DockerHub KICS image". The listed "Malicious tags: v2.1.20-debian, v2.1.21-debian, debian, v2.1.21, v2.1.20, alpine, v2.1.20, v2.1.21, latest" were present "From 2026-04-22 12:31:35 UTC to 2026-04-22 12:59:46 UTC".
  - Access "occurred on March 19, 2026 due to the Trivy Supply Chain Attack".

## Checkov

**Release and repo**
- Latest GitHub release: [3.4.14](https://github.com/bridgecrewio/checkov/releases/tag/3.4.14), 2026-12-01T23:03:17Z.
- PyPI already has 3.4.15 (uploaded 2026-12-13T09:47Z). The git tag `3.4.15` = `cff67cf` exists, but there is no GitHub release for it.
- `compare/3.4.14...3.4.15` touches no dockerfile paths.
- License Apache-2.0. Language Python.

**Dockerfile checks: 28**
- 11 Python checks in [checkov/dockerfile/checks/](https://github.com/bridgecrewio/checkov/tree/3.4.14/checkov/dockerfile/checks).
- 17 YAML graph checks in [graph_checks/](https://github.com/bridgecrewio/checkov/tree/3.4.14/checkov/dockerfile/checks/graph_checks).

| ID | `name` | Source |
|---|---|---|
| CKV_DOCKER_1 | Ensure port 22 is not exposed | [ExposePort22.py#L14-L15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/ExposePort22.py#L14-L15) |
| CKV_DOCKER_2 | Ensure that HEALTHCHECK instructions have been added to container images | [HealthcheckExists.py#L14-L15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/HealthcheckExists.py#L14-L15) |
| CKV_DOCKER_3 | Ensure that a user for the container has been created | [UserExists.py#L14-L15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/UserExists.py#L14-L15) |
| CKV_DOCKER_4 | Ensure that COPY is used instead of ADD in Dockerfiles | [AddExists.py#L14-L15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/AddExists.py#L14-L15) |
| CKV_DOCKER_5 | Ensure update instructions are not use alone in the Dockerfile | [UpdateNotAlone.py#L27-L28](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/UpdateNotAlone.py#L27-L28) |
| CKV_DOCKER_6 | Ensure that LABEL maintainer is used instead of MAINTAINER (deprecated) | [MaintainerExists.py#L14-L15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/MaintainerExists.py#L14-L15) |
| CKV_DOCKER_7 | Ensure the base image uses a non latest version tag | [ReferenceLatestTag.py#L17-L18](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/ReferenceLatestTag.py#L17-L18) |
| CKV_DOCKER_8 | Ensure the last USER is not root | [RootUser.py#L14-L15](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/RootUser.py#L14-L15) |
| CKV_DOCKER_9 | Ensure that APT isn't used | [RunUsingAPT.py#L17-L18](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/RunUsingAPT.py#L17-L18) |
| CKV_DOCKER_10 | Ensure that WORKDIR values are absolute paths | [WorkdirIsAbsolute.py#L20-L21](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/WorkdirIsAbsolute.py#L20-L21) |
| CKV_DOCKER_11 | Ensure From Alias are unique for multistage builds. | [AliasIsUnique.py#L17-L18](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/AliasIsUnique.py#L17-L18) |
| CKV2_DOCKER_1 | Ensure that sudo isn't used | [RunUsingSudo.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunUsingSudo.yaml#L2-L3) |
| CKV2_DOCKER_2 | Ensure that certificate validation isn't disabled with curl | [RunUnsafeCurl.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunUnsafeCurl.yaml#L2-L3) |
| CKV2_DOCKER_3 | Ensure that certificate validation isn't disabled with wget | [RunUnsafeWget.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunUnsafeWget.yaml#L2-L3) |
| CKV2_DOCKER_4 | Ensure that certificate validation isn't disabled with the pip '--trusted-host' option | [RunPipTrustedHost.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunPipTrustedHost.yaml#L2-L3) |
| CKV2_DOCKER_5 | Ensure that certificate validation isn't disabled with the PYTHONHTTPSVERIFY environment variable | [EnvPythonHttpsVerify.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/EnvPythonHttpsVerify.yaml#L2-L3) |
| CKV2_DOCKER_6 | Ensure that certificate validation isn't disabled with the NODE_TLS_REJECT_UNAUTHORIZED environment variable | [EnvNodeTlsRejectUnauthorized.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/EnvNodeTlsRejectUnauthorized.yaml#L2-L3) |
| CKV2_DOCKER_7 | Ensure that packages with untrusted or missing signatures are not used by apk via the '--allow-untrusted' option | [RunApkAllowUntrusted.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunApkAllowUntrusted.yaml#L2-L3) |
| CKV2_DOCKER_8 | Ensure that packages with untrusted or missing signatures are not used by apt-get via the '--allow-unauthenticated' option | [RunAptGetAllowUnauthenticated.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunAptGetAllowUnauthenticated.yaml#L2-L3) |
| CKV2_DOCKER_9 | Ensure that packages with untrusted or missing GPG signatures are not used by dnf, tdnf, or yum via the '--nogpgcheck' option | [RunYumNoGpgCheck.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunYumNoGpgCheck.yaml#L2-L3) |
| CKV2_DOCKER_10 | Ensure that packages with untrusted or missing signatures are not used by rpm via the '--nodigest', '--nosignature', '--noverify', or '--nofiledigest' options | [RunRpmNoSignature.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunRpmNoSignature.yaml#L2-L3) |
| CKV2_DOCKER_11 | Ensure that the '--force-yes' option is not used, as it disables signature validation and allows packages to be downgraded which can leave the system in a broken or inconsistent state | [RunAptGetForceYes.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunAptGetForceYes.yaml#L2-L3) |
| CKV2_DOCKER_12 | Ensure that certificate validation isn't disabled for npm via the 'NPM_CONFIG_STRICT_SSL' environment variable | [EnvNpmConfigStrictSsl.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/EnvNpmConfigStrictSsl.yaml#L2-L3) |
| CKV2_DOCKER_13 | Ensure that certificate validation isn't disabled for npm or yarn by setting the option strict-ssl to false | [RunNpmConfigSetStrictSsl.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunNpmConfigSetStrictSsl.yaml#L2-L3) |
| CKV2_DOCKER_14 | Ensure that certificate validation isn't disabled for git by setting the environment variable 'GIT_SSL_NO_VERIFY' to any value | [EnvGitSslNoVerify.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/EnvGitSslNoVerify.yaml#L2-L3) |
| CKV2_DOCKER_15 | Ensure that the yum and dnf package managers are not configured to disable SSL certificate validation via the 'sslverify' configuration option | [RunYumConfigManagerSslVerify.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunYumConfigManagerSslVerify.yaml#L2-L3) |
| CKV2_DOCKER_16 | Ensure that certificate validation isn't disabled with pip via the 'PIP_TRUSTED_HOST' environment variable | [EnvPipTrustedHost.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/EnvPipTrustedHost.yaml#L2-L3) |
| CKV2_DOCKER_17 | Ensure that 'chpasswd' is not used to set or remove passwords | [RunChpasswd.yaml#L2-L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/checks/graph_checks/RunChpasswd.yaml#L2-L3) |

**Compose**
- There is no Compose framework in `CheckType` ([check_type.py#L6-L40](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/bridgecrew/check_type.py#L6-L40)). There is a generic `yaml` type (L23).

**Config and selecting/ignoring checks**
- Default config files are `.checkov.yaml` and `.checkov.yml` in the scanned directory ([config_utils.py#L9-L14](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/util/config_utils.py#L9-L14)). Keys mirror the CLI flags.
- Flags: `--check` and `--skip-check` ([ext_argument_parser.py#L264-L293](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/util/ext_argument_parser.py#L264-L293)), `--soft-fail-on` / `--hard-fail-on` (L309-L333), `--baseline` (L463), `--framework` (L240), `--config-file` (L437-L441).

**Output formats**
- cli, csv, cyclonedx, cyclonedx_json, json, junitxml, github_failed_only, gitlab_sast, sarif, spdx ([runner_registry.py#L65-L76](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/runners/runner_registry.py#L65-L76)).
- SARIF: yes.

**Inline suppression**
- Regex: `(checkov:skip=|bridgecrew:skip=|cortex:skip=) *([A-Za-z_\d-]+(?:,…)*)?(:[^\n]*)?` ([comment/enum.py#L3](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/comment/enum.py#L3)).
- For Dockerfiles, comments are collected file-wide, with the code comment "line number doesn't matter" ([dockerfile/parser.py#L36-L44](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/parser.py#L36-L44)).
- `Runner.run` takes `collect_skip_comments: bool = True` ([runner.py#L83](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/dockerfile/runner.py#L83)), but it calls `collect_skipped_checks(instructions)` unconditionally (L155).
- No CLI flag exists for it: main.py never passes `collect_skip_comments`, and `ext_argument_parser.py` has no such option.

**Offline behaviour**
- Without `--skip-download`, Checkov GETs `{api_url}/api/v2/guidelines`. The default `api_url` is `https://api0.prismacloud.io/bridgecrew` ([platform_integration.py#L136](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/bridgecrew/platform_integration.py#L136), L233-L240, L1264-L1281).
- `--skip-download` (ext_argument_parser.py L373-L378) or `BC_SKIP_MAPPING=TRUE` skips it ([main.py#L448-L450](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/main.py#L448-L450)).
- A package-update check runs at import ([banner.py#L19](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/util/banner.py#L19)). `CKV_SKIP_PACKAGE_UPDATE_CHECK` disables it ([env_vars_config.py#L76](https://github.com/bridgecrewio/checkov/blob/3.4.14/checkov/common/util/env_vars_config.py#L76)).

**Distribution**
- The GitHub release has 0 assets.
- PyPI wheel and sdist via trusted publishing ([build.yml#L205-L206](https://github.com/bridgecrewio/checkov/blob/3.4.14/.github/workflows/build.yml#L205-L206), L308-L309).
  - The PyPI integrity API returns a provenance attestation for `checkov-3.4.14-py3-none-any.whl`: publisher `bridgecrewio/checkov`, `build.yml`, environment `release`.
- Docker Hub `bridgecrew/checkov` and `ghcr.io/bridgecrewio/checkov` (build.yml L316-L333), via `bridgecrewio/gha-reusable-workflows/.../publish-image.yaml@main`.
  - At main `6e3e69f` that workflow runs `cosign sign` on the GHCR digest and `cosign attest --type cyclonedx` on both registries ([publish-image.yaml#L135-L148](https://github.com/bridgecrewio/gha-reusable-workflows/blob/6e3e69fcd3ece37dc4262cd3ce950f7418d02681/.github/workflows/publish-image.yaml#L135-L148)).
  - Because the reference is `@main`, the code that actually ran for 3.4.14 is not pinned.
- homebrew-core `checkov` 3.4.14, built from the PyPI sdist ([checkov.rb@e717df3](https://github.com/Homebrew/homebrew-core/blob/e717df3af34ca6ef115254c2d4eb0e611c8f5ed7/Formula/c/checkov.rb#L6-L8)).

**Maintenance**
- 62 GitHub releases in the window; PyPI has 85 versions in the same window (pypi.org/pypi/checkov/json).
- Last commit `cff67cf`, 2026-12-13. 320 open issues + PRs.

**Advisories**
- None published on the repo.

## Overlap

### BuildKit checks and hadolint

9 of the 22 BuildKit rules report a construct that a hadolint rule also reports. The pairing is by rule logic, read in both sources; "partial" names the difference.

| BuildKit rule | hadolint rule | Match | Difference, from the source |
| --- | --- | --- | --- |
| `DuplicateStageName` | DL3024 | same | — |
| `ReservedStageName` | DL3063 | same | Both reserve `scratch` and `context` ([validations.go L29-L32](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L29-L32); [DL3063.hs L14-L15](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3063.hs#L14-L15)). |
| `JSONArgsRecommended` | DL3025 | same | — |
| `MaintainerDeprecated` | DL4000 | same | — |
| `MultipleInstructionsDisallowed` | DL4003, DL4004, DL3012 | same | BuildKit checks `CMD`, `ENTRYPOINT` and `HEALTHCHECK` in one rule ([convert.go L1694, L1710, L1728](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L1694)); hadolint has one rule for each. |
| `RedundantTargetPlatform` | DL3065 | same | — |
| `SecretsUsedInArgOrEnv` | DL3064 | partial | BuildKit matches name tokens such as `password`, `token`, `key` and `secret`, and allows `public`, `file` and `version` ([validations.go L300-L338](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L300-L338)). hadolint uses a list of known names plus substrings and skips names ending in `_FILE` ([DL3064.hs L24-L90](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3064.hs#L24-L90)). |
| `WorkdirRelativePath` | DL3000 | partial | BuildKit reports only the first relative `WORKDIR` set before any absolute one ([convert.go L1608-L1613](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/convert.go#L1608-L1613)); hadolint reports every `WORKDIR` that does not start with `$` or `/` and is not a Windows absolute path ([DL3000.hs L14-L17](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3000.hs#L14-L17)). |
| `FromPlatformFlagConstDisallowed` | DL3029 | partial | BuildKit reports a constant `--platform` value unless the stage name contains its OS or architecture ([`reportConstPlatformDisallowed`, validations.go L246-L269](https://github.com/moby/buildkit/blob/dockerfile/1.29.0/frontend/dockerfile/dockerfile2llb/validations.go#L246-L269)); hadolint reports any `--platform` that does not mention `BUILDPLATFORM` or `TARGETPLATFORM` ([DL3029.hs L14](https://github.com/hadolint/hadolint/blob/v2.16.1/src/Hadolint/Rule/DL3029.hs#L14)). |

The other 13 BuildKit rules have no hadolint counterpart: `StageNameCasing`, `FromAsCasing`, `NoEmptyContinuation`, `ConsistentInstructionCasing`, `UndefinedArgInFrom`, `UndefinedVar`, `LegacyKeyValueFormat`, `InvalidBaseImagePlatform`, `InvalidDefaultArgInFrom`, `CopyIgnoredFile`, `InvalidDefinitionDescription`, `ExposeProtoCasing` and `ExposeInvalidFormat`.

### Dockerfile rules across tools

Rows pair rules with the same meaning. Pairs other than hadolint–BuildKit are matched by rule title and message; their logic was not compared, except DS-0002, whose source reports both a missing `USER` and a root last `USER` ([root_user.rego L36-L64](https://github.com/aquasecurity/trivy-checks/blob/v2.3.1/checks/docker/root_user.rego#L36-L64)). dockle reads built images, not Dockerfiles. "—" means no rule with that meaning is in the tool's list above.

| Construct | hadolint | BuildKit | trivy | KICS | Checkov | dockle |
| --- | --- | --- | --- | --- | --- | --- |
| Last `USER` is root | DL3002 | — | DS-0002 | Last User Is 'root' | CKV_DOCKER_8 | — |
| No `USER` at all | — | — | DS-0002 | Missing User Instruction | CKV_DOCKER_3 | CIS-DI-0001 |
| Base image without a tag | DL3006 | — | — | Image Version Not Explicit | — | — |
| Base image tagged `latest` | DL3007 | — | DS-0001 | Image Version Using 'latest' | CKV_DOCKER_7 | DKL-DI-0006 |
| Base image without a digest | — | — | — | — | — | — |
| `ADD` where `COPY` works | DL3020 | — | DS-0005 | Add Instead of Copy | CKV_DOCKER_4 | CIS-DI-0009 |
| `sudo` in `RUN` | DL3004 | — | DS-0010 | Run Using Sudo | CKV2_DOCKER_1 | DKL-DI-0001 |
| No `HEALTHCHECK` | DL3057 (off by default) | — | DS-0026 | Healthcheck Instruction Missing | CKV_DOCKER_2 | CIS-DI-0006 |
| More than one `HEALTHCHECK` | DL3012 | MultipleInstructionsDisallowed | DS-0023 | — | — | — |
| More than one `CMD` | DL4003 | MultipleInstructionsDisallowed | DS-0016 | Multiple CMD Instructions Listed | — | — |
| More than one `ENTRYPOINT` | DL4004 | MultipleInstructionsDisallowed | DS-0007 | Multiple ENTRYPOINT Instructions Listed | — | — |
| Shell form `CMD`/`ENTRYPOINT` | DL3025 | JSONArgsRecommended | — | Not Using Proper Exec Form In CMD And ENTRYPOINT Arguments | — | — |
| `MAINTAINER` | DL4000 | MaintainerDeprecated | DS-0022 | MAINTAINER Instruction Being Used | CKV_DOCKER_6 | — |
| Relative `WORKDIR` | DL3000 | WorkdirRelativePath | DS-0009 | WORKDIR Path Not Absolute | CKV_DOCKER_10 | — |
| `RUN cd …` | DL3003 | — | DS-0013 | RUN Instruction Using 'cd' Instead of WORKDIR | — | — |
| Duplicate stage name | DL3024 | DuplicateStageName | DS-0012 | Same Alias In Different Froms | CKV_DOCKER_11 | — |
| `COPY --from` its own stage | DL3023 | — | DS-0006 | COPY '--from' References Current FROM Alias | — | — |
| `COPY` of several sources without a trailing `/` | DL3021 | — | DS-0011 | Copy With More Than Two Arguments Not Ending With Slash | — | — |
| Port out of range | DL3011 | — | DS-0008 | UNIX Ports Out Of Range | — | — |
| Port 22 exposed | — | — | DS-0004 | Exposing Port 22 (SSH) | CKV_DOCKER_1 | — |
| Both `wget` and `curl` | DL4001 | — | DS-0014 | Run Using 'wget' and 'curl' | — | — |
| Secret-like `ARG`/`ENV` names | DL3064 | SecretsUsedInArgOrEnv | DS-0031 | Passwords And Secrets (common query) | — | CIS-DI-0010 |
| `apt-get install` without `-y` | DL3014 | — | DS-0021 | APT-GET Missing Flags To Avoid Manual Input | — | — |
| Without `--no-install-recommends` | DL3015 | — | DS-0029 | APT-GET Not Avoiding Additional Packages | — | — |
| apt lists not deleted | DL3009 | — | — | Apt Get Install Lists Were Not Deleted | — | DKL-DI-0005 |
| apt packages not pinned | DL3008 | — | — | Apt Get Install Pin Version Not Defined | — | — |
| `apt` instead of `apt-get` | DL3027 | — | — | Run Using apt | CKV_DOCKER_9 | — |
| Package `update` alone | — | — | DS-0017 | Update Instruction Alone | CKV_DOCKER_5 | CIS-DI-0007 |
| `apk add` without `--no-cache` | DL3019 | — | DS-0025 | Apk Add Using Local Cache Path | — | DKL-DI-0004 |
| `apk` packages not pinned | DL3018 | — | — | Unpinned Package Version in Apk Add | — | — |
| `pip` packages not pinned | DL3013 | — | — | Unpinned Package Version in Pip Install | — | — |
| `pip` cache kept | DL3042 | — | — | Pip install Keeping Cached Packages | — | — |
| `npm` packages not pinned | DL3016 | — | — | NPM Install Command Without Pinned Version | — | — |
| `gem` packages not pinned | DL3028 | — | — | Gem Install Without Version | — | — |
| `yum clean all` missing | DL3032 | — | DS-0015 | Yum Clean All Missing | — | — |
| `yum install` without `-y` | DL3030 | — | — | Yum Install Allows Manual Input | — | — |
| `yum` packages not pinned | DL3033 | — | — | Yum install Without Version | — | — |
| `dnf clean all` missing | DL3040 | — | DS-0019 | Missing Dnf Clean All | — | — |
| `dnf install` without `-y` | DL3038 | — | — | Missing Flag From Dnf Install | — | — |
| `dnf` packages not pinned | DL3041 | — | — | Missing Version Specification In dnf install | — | — |
| `zypper clean` missing | DL3036 | — | DS-0020 | Missing Zypper Clean | — | — |
| `zypper install` without `-y` | DL3034 | — | — | Missing Zypper Non-interactive Switch | — | — |
| `zypper` packages not pinned | DL3037 | — | — | Zypper Install Without Version | — | — |
| Pipe without `pipefail` | DL4006 | — | — | Shell Running A Pipe Without Pipefail Flag | — | — |
| Shell changed with `RUN ln` | DL4005 | — | — | Changing Default Shell Using RUN Command | — | — |
| `FROM --platform` | DL3029 | FromPlatformFlagConstDisallowed (constant values) | — | Using Platform Flag with FROM Command | — | — |
| `--platform=$TARGETPLATFORM` | DL3065 | RedundantTargetPlatform | — | — | — | — |
| Reserved stage name | DL3063 | ReservedStageName | — | — | — | — |
| Commands such as `ssh`, `vim`, `ps` | DL3001 | — | — | Run Utilities And POSIX Commands | — | — |
| Consecutive `RUN` | DL3059 | — | — | Multiple RUN, ADD, COPY, Instructions Listed | — | — |

Rules with no counterpart in the other five tools, by tool:

- hadolint: DL1001, DL3010, DL3022, DL3026, DL3035 (`zypper dist-upgrade`), DL3043 to DL3047, DL3048 to DL3058 (labels), DL3060 to DL3062, DL3066 to DL3069.
- BuildKit: the 13 rules listed above.
- trivy: DS-0024 (`apt-get dist-upgrade`, deprecated; dockle DKL-DI-0003 covers the same command in images), DS-0027 (`microdnf clean all`), DS-0030 (`WORKDIR` on system directories).
- KICS: Chown Flag Exists, Curl or Wget Instead of Add, Using Unnamed Build Stages.
- Checkov: CKV2_DOCKER_2 to CKV2_DOCKER_17 (disabled TLS or signature checks in package managers and tools, and `chpasswd`).
- dockle: CIS-DI-0005, CIS-DI-0008, DKL-DI-0002, DKL-LI-0001 to DKL-LI-0003 (image contents and metadata).

### Compose rules across tools

| Construct | dclint | KICS (dockerCompose) | `docker compose config` |
| --- | --- | --- | --- |
| Image without an explicit tag | `service-image-require-explicit-tag` | — | — |
| Port bound to all interfaces | `no-unbound-port-interfaces` | Container Traffic Not Bound To Host Interface | — |
| Duplicate container names | `no-duplicate-container-names` | — | — |
| Schema validity | — | — | validates against `compose-spec.json` |
| Privileged container | — | Privileged Containers Enabled | — |
| Unrestricted capabilities | — | Container Capabilities Unrestricted | — |
| Docker socket mounted | — | Docker Socket Mounted In Container | — |
| `no-new-privileges` not set | — | No New Privileges Not Set | — |
| Seccomp profile disabled | — | Default Seccomp Profile Disabled | — |
| Host namespaces shared | — | Host Namespace is Shared; Shared Host IPC, Network and User Namespace | — |
| No CPU, memory or PID limits | — | Cpus Not Limited; Memory Not Limited; Pids Limit Not Set | — |
| No healthcheck | — | Healthcheck Not Set | — |
| `version` field present | `no-version-field` | — | — |
| `build` and `image` both set | `no-build-and-image` | — | — |
| Ordering and quoting style | 7 rules (`*-order`, `*-alphabetical-order`, `*quotes*`) | — | — |
