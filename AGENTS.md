# AGENTS.md

This repository is public. Keep all code, comments, fixtures, docs, commit messages, and PR text self-contained and free of private project names or internal references.

## Commands

The repository is one Go module and runs the kit on itself: the kit's commands are in its section below. Also, from the root:

- `KIT_ONLINE=1 go test ./...` — also verifies third-party paths in `kits/go/picks.yaml` against `proxy.golang.org`, the `govulncheck` tests, and the MCP tools of the pinned gopls. The Online workflow runs it.
- `go run ./cmd/kit eval run` — two-arm evals of instruction lines and skills (`evals/README.md`). It calls the model: a manual lane, never in `kit check` or CI.
- `sh tools/check.sh` — verify `tools/tools.tsv`, `tools/Brewfile`, `tools/macos.sh`, and `kits/go/decisions.yaml` agree.
- In `kits/go`: `go run ./cmd/render` — regenerate `profiles/`, `LINTERS.md`, `STACK.md`, and generated fixtures after changing `decisions.yaml`, `checks.yaml`, `picks.yaml`, or `settings.yaml`.
- In `harness`: `go test -update` — rewrite `testdata/render` after changing what the harness renders.

## Landmines

- Do not hand-edit generated files: `.golangci.yml` and the harness files the kit's section lists, which `kit sync` writes from `agentic-kit.yaml`; `kits/go/profiles/*`, `kits/go/LINTERS.md`, `kits/go/STACK.md`, `kits/go/testdata/fixtures/flagged/imports.go`, `kits/go/testdata/fixtures/clean/imports.go`, `kits/go/testdata/fixtures/go.mod`, `kits/go/testdata/fixtures/vendor/*`. Edit their sources and run `go tool kit sync` or, in `kits/go`, `go run ./cmd/render`.
- Keep `kits/go/decisions.yaml`, `kits/go/checks.yaml`, and `tools/tools.tsv` pinned to the exact same `golangci-lint` release; `TestToolsArePinned`, `TestEveryLinterIsDecided`, and `TestEveryCheckIsDecided` fail on drift.
- A gopls bump changes `GoplsVersion` in `harness/mcp.go`: decide each new tool, then run `KIT_ONLINE=1 go test ./harness`.

<!-- agentic-kit:begin. Written by kit sync from agentic-kit.yaml. Do not edit: change agentic-kit.yaml and run `go tool kit sync`. -->
## Agentic kit

### Commands

- `go tool kit check -fast -quiet`: the offline checks that read files. Run it after each change.
- `go tool kit check`: every offline check, the tests too. The pre-push hook runs it.
- `go tool kit fix`: the safe mechanical fixes.
- `go tool kit sync`: rewrite the kit's files after a change to `agentic-kit.yaml`.
- `go tool kit hooks`: write the git hooks, and install the kit that the agent hooks run, once per clone.

### Rules

- The kit writes `.codex/config.toml`, `.github/workflows/kit.yml`, `.github/workflows/audit.yml`, `.github/rulesets/main.json`, the section of this file between the `agentic-kit` markers, and the entries of `.claude/settings.json` and `.mcp.json` that their `//kit` key counts and names. Do not edit them: change `agentic-kit.yaml` and run `go tool kit sync`. `kit check` fails when one differs. Add the project's own entries after the kit's.
- Claude Code v2.1.332 or later. Before v2.1.295 a guard that fails to run lets the call through (code.claude.com/docs/en/hooks#block-the-action-when-a-hook-fails), and before v2.1.332 a skill's injected commands skip it (code.claude.com/docs/en/hooks#preskillshellcommand).
- No comment turns a check off. An exception goes in `agentic-kit.yaml`, names what it lifts, and says why.
- When `agent-guard` blocks a command, do what its message says instead. Rewording a command until the guard lets it pass is not a fix.
- When a stop hands back a failing `kit check`, fix the cause, or say plainly that the check is red and why you stop.
- Commits: Conventional Commits, no AI attribution, never on `main`. The `commit-msg` hook checks them.
- Pull requests: one that changes a workflow, the agents' settings, `agentic-kit.yaml`, a lockfile or a migration needs the `critical` label, which the owner adds after reading it.

### Go picks

One pick per job. The linter refuses what a pick replaces, and its message names the pick.

- Wrap, join and match errors: errors and fmt.Errorf with %w.
- Work with slices and maps: slices, maps and cmp.
- Random numbers: math/rand/v2, or crypto/rand for anything secret.
- Logging: log/slog, with the *slog.Logger passed in.
- Unique identifiers: uuid from the standard library (uuid.New, or uuid.NewV7 for identifiers that sort by time).
- JSON: encoding/json/v2.
- YAML: go.yaml.in/yaml/v4.
- SHA-3, HKDF and PBKDF2: crypto/sha3, crypto/hkdf and crypto/pbkdf2.
- Atomic values: the typed values of sync/atomic, such as atomic.Int64 and atomic.Pointer[T].
- Size GOMAXPROCS in a container: the Go runtime's default.
- Protocol Buffers: google.golang.org/protobuf.
- AWS SDK: github.com/aws/aws-sdk-go-v2.
- HTTP routing: net/http, with method and wildcard patterns on http.ServeMux.
- RPC: connectrpc.com/connect/v2.
- Query PostgreSQL: github.com/jackc/pgx/v5, with queries written in SQL and compiled by sqlc.
- Database migrations: github.com/pressly/goose/v3, with migrations written in SQL.
- Test code that uses a database: a real PostgreSQL, started by github.com/testcontainers/testcontainers-go.
- Kafka client: github.com/twmb/franz-go.
- Valkey client: github.com/valkey-io/valkey-go.
- Wire dependencies: constructors called from main.
- JSON Web Tokens: github.com/golang-jwt/jwt/v5.
- Test assertions: the testing package with github.com/stretchr/testify.
- Generated mocks: go.uber.org/mock.
- Mocks written by hand: a mock generated by go.uber.org/mock, or a small fake type.
- Test setup and teardown: the testing package, with t.Cleanup and subtests.
- Find the goroutines a test leaves running: go.uber.org/goleak, with goleak.VerifyTestMain in TestMain.
- Write output: a *slog.Logger, or fmt.Fprint to a writer the caller passes.
- Get a logger: the *slog.Logger passed to the constructor.
- Report a failure: a returned error.
- End the process: a returned error; only main decides to exit.
- Get a context: the caller's context, or context.WithoutCancel when work must outlive the caller.
- Send an HTTP request: an http.Client with a Timeout, passed in.
- Wait in a test: testing/synctest (synctest.Sleep inside its bubble), or a wait on a channel with a deadline.

### Codex

Codex runs the guard only before shell commands, and runs the command when the guard fails to start. Do not read secret files (`.env`, keys, credentials) with any tool, and do not edit files under `.git`.
<!-- agentic-kit:end -->
