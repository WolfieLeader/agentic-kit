# Tools

The command-line tools the kits call and agents work with, the same set on macOS and on Ubuntu.

| Tool | For |
| --- | --- |
| `go`, `golangci-lint` | The [Go kit](../kits/go/README.md), at the versions it pins. |
| `rg`, `fd`, `ast-grep` | Search: text, files, syntax. |
| `jq`, `yq` | Read and change JSON and YAML. |
| `gh` | GitHub. |
| `shellcheck`, `shfmt` | Lint and format shell scripts. |
| `actionlint`, `zizmor` | Lint and audit GitHub Actions workflows. |
| `hadolint`, `checkmake` | Lint Dockerfiles and Makefiles. |
| `gitleaks` | Find secrets. |
| `typos` | Find misspelled words, in code and in prose. |
| `lychee` | Check links. |
| `scc` | Count code. |

## Install

macOS, with Homebrew:

```sh
brew bundle --file tools/Brewfile
```

Ubuntu, amd64 or arm64:

```sh
sudo sh tools/ubuntu.sh                 # into /usr/local
PREFIX="$HOME/.local" sh tools/ubuntu.sh
```

`ubuntu.sh` needs `curl`, `tar`, `unzip` and `sha256sum`, and installs nothing else. It downloads each tool's release from its publisher, at the version in `tools.tsv`, and installs a file only after its sha256 matches the pinned one.

Homebrew installs its current version of each formula, so macOS can be ahead of `tools.tsv`. The Go kit's tests fail when Go or golangci-lint is not the pinned release.

## Change the list

1. Add or change the tool in `Brewfile` and in `tools.tsv`: one row per architecture, with the release URL, its sha256, and the path of the binary inside the archive.
2. Run `sh tools/check.sh`. It fails when the two lists name different tools, a tool lacks an architecture, or the pins differ from the Go kit's.

CI installs the list on Ubuntu amd64 and arm64, runs every tool, and lints these scripts with the tools it just installed.
