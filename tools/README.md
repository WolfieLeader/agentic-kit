# Tools

The command-line tools the kits call and agents work with, the same set on macOS and on Ubuntu.

| Tool | For |
| --- | --- |
| `go`, `golangci-lint`, `delve` (`dlv`) | The [Go kit](../kits/go/README.md): compiler, linter, and debugger, at the versions it pins. |
| `node`, `pnpm` | The [TypeScript kit](../kits/typescript/README.md): the runtime its tools and tests run on, and the package manager that installs them. The npm tools themselves (oxlint, oxfmt, tsrs, Vitest) are pinned in each project's `package.json`. |
| `rg`, `fd`, `ast-grep` | Search: text, files, syntax. |
| `jq`, `yq` | Read and change JSON and YAML. |
| `gh` | GitHub. |
| `shellcheck`, `shfmt` | Lint and format shell scripts. |
| `actionlint`, `zizmor` | Lint and audit GitHub Actions workflows and composite actions. |
| `hadolint`, `checkmake` | Lint Dockerfiles and Makefiles. |
| `helm`, `kubeconform`, `kube-linter` | The [Kubernetes kit](../kits/kubernetes/README.md): render charts, validate objects against the pinned release's schemas, and lint them. |
| `buf` | Lint and format Protocol Buffers (`.proto`). |
| `sqlc`, `squawk` | Vet SQL queries (`sqlc vet`) and lint PostgreSQL migrations (`squawk`). |
| `gitleaks`, `osv-scanner` | Find secrets and scan multi-ecosystem dependency vulnerabilities. |
| `typos`, `lychee`, `rumdl` | Spelling, offline Markdown links, and Markdown linting. |
| `scc` | Count code. |

Two Go tools come from the project's `go.mod` instead, at the version it requires: `kit-vet` and `deadcode` (`go get -tool golang.org/x/tools/cmd/deadcode@v0.54.0`). `kit check` runs `go tool <name>`, or the one on `PATH` when `go.mod` has no such tool.

## Install

macOS (Homebrew + direct checksum-verified releases for tools not in Homebrew core, such as `squawk`):

```sh
sh tools/macos.sh
```

Ubuntu, amd64 or arm64:

```sh
sudo sh tools/ubuntu.sh                 # into /usr/local
PREFIX="$HOME/.local" sh tools/ubuntu.sh
```

`ubuntu.sh` needs `curl`, `tar`, `unzip` and `sha256sum`, and installs nothing else. It downloads each tool's release from its publisher, at the version in `tools.tsv`, and installs a file only after its sha256 matches the pinned one.

Homebrew installs its current version of each formula, so macOS can be ahead of `tools.tsv`. The Go kit's tests fail when Go or golangci-lint is not the pinned release, and `kit check` fails a TypeScript project when `node` is not the pinned release.

## Change the list

1. Add or change the tool in `Brewfile` (or `# direct: <name>` + `macos.sh` when not in Homebrew core) and in `tools.tsv`: one row per architecture, with the release URL, its sha256, and the path of the binary inside the archive.
2. Run `sh tools/check.sh`. It fails when the two lists name different tools, a tool lacks an architecture, or the pins differ from the Go kit's.

CI installs the list on Ubuntu amd64 and arm64, runs every tool, and lints these scripts with the tools it just installed.
