# AGENTS.md

This repository is public. Keep all code, comments, fixtures, docs, commit messages, and PR text self-contained and free of private project names or internal references.

## Commands

The repository is one Go module. Run from its root:

- `go run ./cmd/kit check -fast -quiet` — fast offline checks (quiet on pass).
- `go run ./cmd/kit check` — every offline check (`kit sync -check`, `modules`, `golangci-lint`, `kit-vet`, `gitleaks`, `typos`, `lychee`, `rumdl`, `skills`, `eval results`, `hidden text`, `actionlint`, `zizmor`, `github actions`, `shellcheck`, `shfmt`, `docker` (hadolint, BuildKit checks, Compose), `checkmake`, `squawk`, `goose`, `drizzle`, `migration runner`, `migration history`, `sqlc`, `buf`, `go mod tidy -diff`, `go generate`, `go test -json -race -count=1 -shuffle=on` in the `Pacific/Chatham` zone).
- `go run ./cmd/kit audit` — the checks that ask the network: `govulncheck`, `osv-scanner` on the other lockfiles, `docker images` on the images the repository deploys, and `zizmor online` (needs `GH_TOKEN` or `gh auth login`).
- `go run ./cmd/kit eval run` — two-arm evals of instruction lines and skills (`evals/README.md`). It calls the model: a manual lane, never in `kit check` or CI.
- `go run ./cmd/kit fix` — sync `.golangci.yml`, apply safe offline Go, shell, Protobuf, and Markdown fixes, and derive goose files from drizzle-kit migrations.
- `KIT_ONLINE=1 go test ./...` — also verifies third-party paths in `kits/go/picks.yaml` against `proxy.golang.org` and runs the `govulncheck` tests.
- `sh tools/check.sh` — verify `tools/tools.tsv`, `tools/Brewfile`, `tools/macos.sh`, and `kits/go/decisions.yaml` agree.

Run from `kits/go`:

- `go run ./cmd/render` — regenerate `profiles/`, `LINTERS.md`, `STACK.md`, and generated fixtures after changing `decisions.yaml`, `checks.yaml`, `picks.yaml`, or `settings.yaml`.

## Landmines

- Do not hand-edit generated files (`.golangci.yml`, which `kit sync` writes from `agentic-kit.yaml`, `kits/go/profiles/*`, `kits/go/LINTERS.md`, `kits/go/STACK.md`, `kits/go/testdata/fixtures/flagged/imports.go`, `kits/go/testdata/fixtures/clean/imports.go`, `kits/go/testdata/fixtures/go.mod`, `kits/go/testdata/fixtures/vendor/*`). Edit their YAML sources and run `go run ./cmd/kit sync` or, in `kits/go`, `go run ./cmd/render`.
- Keep `kits/go/decisions.yaml`, `kits/go/checks.yaml`, and `tools/tools.tsv` pinned to the exact same `golangci-lint` release; `TestToolsArePinned`, `TestEveryLinterIsDecided`, and `TestEveryCheckIsDecided` fail on drift.
