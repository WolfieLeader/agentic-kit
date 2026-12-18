# Core developer and verification CLIs

Command-line tools for code search, structural rewriting, structured data, git/GitHub, docs and security checking, benchmarking, and task running. Metadata queried via the GitHub REST API on 2026-12-18 (`NONE` indicates no SPDX license detected; `NOASSERTION` indicates a custom or multi-license file).

## Search, AST, and structured data

| Repository | Binary | Stars | License | Language | Last push | Pinned in `tools.tsv` | Stated role |
| --- | --- | ---: | --- | --- | --- | --- | --- |
| [BurntSushi/ripgrep](https://github.com/BurntSushi/ripgrep) | `rg` | 71,097 | Unlicense | Rust | 2026-11-24 | `16.0.0` | Recursive regex search respecting `.gitignore`. |
| [sharkdp/fd](https://github.com/sharkdp/fd) | `fd` | 45,424 | Apache-2.0 | Rust | 2026-12-13 | `v10.5.2` | Fast file-path finder respecting `.gitignore`. |
| [ast-grep/ast-grep](https://github.com/ast-grep/ast-grep) | `ast-grep` | 17,137 | MIT | Rust | 2026-12-18 | `0.51.4` | Structural AST search, linting, and code rewriting. |
| [jqlang/jq](https://github.com/jqlang/jq) | `jq` | 36,615 | NOASSERTION | C | 2026-12-17 | `jq-1.8.2` | Command-line JSON processor. |
| [mikefarah/yq](https://github.com/mikefarah/yq) | `yq` | 16,480 | MIT | Go | 2026-12-17 | `v4.55.1` | Portable YAML, JSON, XML, CSV, TOML, and HCL processor. |

## Git, GitHub, diffs, and benchmarking

| Repository | Binary | Stars | License | Language | Last push | Pinned in `tools.tsv` | Stated role |
| --- | --- | ---: | --- | --- | --- | --- | --- |
| [cli/cli](https://github.com/cli/cli) | `gh` | 47,609 | MIT | Go | 2026-12-18 | `v2.107.0` | Official GitHub CLI (PRs, issues, API, actions, skills). |
| [dandavison/delta](https://github.com/dandavison/delta) | `delta` | 33,087 | MIT | Rust | 2026-12-18 | — | Syntax-highlighting pager for git diffs, blame, and grep. |
| [Wilfred/difftastic](https://github.com/Wilfred/difftastic) | `difft` | 26,401 | MIT | Rust | 2026-12-03 | — | Syntax-aware structural diff across languages. |
| [sharkdp/hyperfine](https://github.com/sharkdp/hyperfine) | `hyperfine` | 29,516 | Apache-2.0 | Rust | 2026-11-01 | — | Statistical command-line benchmarking with warmup and outlier detection. |
| [boyter/scc](https://github.com/boyter/scc) | `scc` | 8,953 | MIT | Go | 2026-12-18 | `v4.1.0` | Fast line, complexity, and language counter. |

## Security, Markdown, and repository checks

| Repository | Binary | Stars | License | Language | Last push | Pinned in `tools.tsv` | Stated role |
| --- | --- | ---: | --- | --- | --- | --- | --- |
| [gitleaks/gitleaks](https://github.com/gitleaks/gitleaks) | `gitleaks` | 31,927 | MIT | Go | 2026-12-09 | `v8.30.1` | Secret scanner for git history and working trees. |
| [google/osv-scanner](https://github.com/google/osv-scanner) | `osv-scanner` | 11,819 | Apache-2.0 | Go | 2026-12-17 | `v2.7.1` | Multi-ecosystem vulnerability scanner backed by OSV.dev. |
| [crate-ci/typos](https://github.com/crate-ci/typos) | `typos` | 4,254 | Apache-2.0 | Rust | 2026-12-17 | `v1.53.0` | Source-code spell checker. |
| [lycheeverse/lychee](https://github.com/lycheeverse/lychee) | `lychee` | 4,216 | Apache-2.0 | Rust | 2026-12-15 | `lychee-v0.24.2` | Async link checker (supports `--offline` for repo-relative links and anchors). |
| [rvben/rumdl](https://github.com/rvben/rumdl) | `rumdl` | 1,757 | NOASSERTION | Rust | 2026-12-18 | `v0.4.2` | Fast Markdown linter and formatter. |

## Environments, package managers, and task runners

| Repository | Binary | Stars | License | Language | Last push | Stated role |
| --- | --- | ---: | --- | --- | --- | --- |
| [astral-sh/uv](https://github.com/astral-sh/uv) | `uv` | 93,419 | Apache-2.0 | Rust | 2026-12-18 | Fast Python package, virtualenv, and project manager. |
| [sharkdp/bat](https://github.com/sharkdp/bat) | `bat` | 61,841 | Apache-2.0 | Rust | 2026-12-16 | Syntax-highlighted file viewer (`cat` replacement with git integration). |
| [ajeetdsouza/zoxide](https://github.com/ajeetdsouza/zoxide) | `zoxide` | 41,100 | MIT | Rust | 2026-12-03 | Frecency-based directory jumper. |
| [jdx/mise](https://github.com/jdx/mise) | `mise` | 37,166 | MIT | Rust | 2026-12-18 | Polyglot dev-tool version manager, env vars, and task runner. |
| [casey/just](https://github.com/casey/just) | `just` | 37,133 | CC0-1.0 | Rust | 2026-12-16 | Project command runner (`Justfile`). |
| [eza-community/eza](https://github.com/eza-community/eza) | `eza` | 24,293 | EUPL-1.2 | Rust | 2026-08-06 | Modern `ls` replacement with tree and git status views. |

## Interactive TUIs (human terminal only)

These tools expect an interactive TTY and are not suitable for non-interactive agent subprocesses:

| Repository | Binary | Stars | License | Language | Last push | Stated role |
| --- | --- | ---: | --- | --- | --- | --- |
| [junegunn/fzf](https://github.com/junegunn/fzf) | `fzf` | 84,942 | MIT | Go | 2026-12-17 | Interactive command-line fuzzy finder. |
| [jesseduffield/lazygit](https://github.com/jesseduffield/lazygit) | `lazygit` | 84,516 | MIT | Go | 2026-12-17 | Terminal UI for git operations. |
| [derailed/k9s](https://github.com/derailed/k9s) | `k9s` | 35,261 | Apache-2.0 | Go | 2026-12-18 | Terminal UI for Kubernetes cluster inspection. |
| [kitlangton/ghui](https://github.com/kitlangton/ghui) | `ghui` | 1,173 | MIT | — | 2026-10-25 | GitHub terminal UI. |
