# AGENTS.md

This repository is public. Keep all code, comments, fixtures, docs, commit messages, and PR text self-contained and free of private project names or internal references.

## Commands

Run from `kits/go`:

- `go run ./cmd/render` — regenerate `profiles/`, `LINTERS.md`, `STACK.md`, `.golangci.yml`, and generated fixtures after changing `decisions.yaml`, `checks.yaml`, `picks.yaml`, or `settings.yaml`.
- `go run ./cmd/kit check -fast -quiet` — fast offline checks (quiet on pass).
- `go run ./cmd/kit check` — full check suite (`kit sync -check`, `modules`, `golangci-lint`, `kit-vet`, `gitleaks`, `typos`, `lychee`, `rumdl`, `skills`, `hidden text`, `actionlint`, `zizmor`, `shellcheck`, `shfmt`, `hadolint`, `checkmake`, `squawk`, `migration history`, `sqlc`, `buf`, `go mod tidy -diff`, `go generate`, `go test -json -race -count=1 -shuffle=on` in the `Pacific/Chatham` zone, `govulncheck`).
- `go run ./cmd/kit fix` — sync `.golangci.yml` and apply safe offline Go, shell, Protobuf, and Markdown fixes.
- `KIT_ONLINE=1 go test ./...` — also verifies third-party paths in `picks.yaml` against `proxy.golang.org` and runs `govulncheck` tests.

Run from `kits/go/analyzers` and `guard`:

- `go mod tidy -diff && go test -race -count=1 -shuffle=on ./...`

Run from the repository root:

- `sh tools/check.sh` — verify `tools/tools.tsv`, `tools/Brewfile`, `tools/macos.sh`, and `kits/go/decisions.yaml` agree.

## Landmines

- Do not hand-edit generated files (`kits/go/profiles/*`, `kits/go/.golangci.yml`, `kits/go/LINTERS.md`, `kits/go/STACK.md`, `kits/go/testdata/fixtures/flagged/imports.go`, `kits/go/testdata/fixtures/clean/imports.go`, `kits/go/testdata/fixtures/go.mod`, `kits/go/testdata/fixtures/vendor/*`). Edit their YAML sources and run `go run ./cmd/render`.
- Keep `kits/go/decisions.yaml`, `kits/go/checks.yaml`, and `tools/tools.tsv` pinned to the exact same `golangci-lint` release; `TestToolsArePinned`, `TestEveryLinterIsDecided`, and `TestEveryCheckIsDecided` fail on drift.
