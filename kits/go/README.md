# Go kit

Targets Go 1.27 and golangci-lint v2.15.0, and nothing older.

| File | What it is |
| --- | --- |
| [LINTERS.md](LINTERS.md) | Every linter of golangci-lint, on or off, with the reason and its adoption in the atlas. Generated. |
| [STACK.md](STACK.md) | The stack: one pick per job, what it replaces, and why. Generated. |
| `profiles/` | One complete golangci-lint configuration per role: `service`, `library`, `cli`. Generated. |
| `decisions.yaml` | The source of the linter decisions. |
| `picks.yaml` | The source of the stack. |
| `settings.yaml` | Linter settings shared by every profile. |
| `fixtures/` | A Go module the profiles are tested on: code that must be flagged, and code that must pass. |

## What the profiles enforce

- **Every linter is on or off, with a reason.** A linter is on when its findings are bugs and nearly always right.
- **The stack**: the standard library first (`errors`, `slices`, `log/slog`, `uuid`, `encoding/json/v2`, `net/http` routing), then one library per job (pgx with sqlc, goose, connect, franz-go, valkey-go, testify). The alternatives are banned, and the message names the pick.
- **Calls**: no `panic`, no `os.Exit` outside `main`, no root context outside `main` and tests, no process-wide logger or HTTP client, no `time.Sleep` in tests.
- **Security**: gosec for the code (SAST). For dependencies (SCA), run `govulncheck ./...`.
- **Suppressions**: a `//nolint` names its linter and gives a reason.
- **Go 1.27** in `go.mod`.

The roles differ in a few rules: a command may print and may use the local time zone; a library's doc comments are checked.

## Use a profile

golangci-lint reads one configuration file and has no `extends`, so a profile is complete. Run one against a module:

```sh
golangci-lint run --config <path to>/kits/go/profiles/service.golangci.yml ./...
golangci-lint fmt --config <path to>/kits/go/profiles/service.golangci.yml ./...
```

Installing a profile into a project, with the project's own exceptions and a check that it has not drifted, is the kit sync step of the [roadmap](../../ROADMAP.md).

## Change the kit

1. Edit `decisions.yaml`, `picks.yaml` or `settings.yaml`.
2. Run `go run ./cmd/render` in this folder. It writes the profiles, the two pages and the generated part of the fixtures.
3. Add a line to `fixtures/flagged/` that the change must report, ending in `// want <linter>`, and code to `fixtures/clean/` that it must accept.
4. Run `go test ./...`. Run `KIT_ONLINE=1 go test ./...` after changing a path in `picks.yaml`.

The tests prove that:

- every linter of the installed golangci-lint is decided, and the pinned versions are the installed ones;
- the generated files match their sources;
- each profile reports exactly the lines the fixtures mark, and nothing in `fixtures/clean/`;
- every linter that is on reports at least once, apart from the few listed in the test with the reason;
- every pick is broken by a fixture, every banned path is reported, and every path a pick keeps is accepted;
- a `go.mod` on an older Go release is rejected;
- the kit's own code passes the `cli` profile;
- online: every path in `picks.yaml` belongs to a module the Go module proxy knows.

## Import bans are exact

depguard matches a pattern as a string prefix: a ban on `github.com/pkg/errors` also bans `github.com/pkg/errorsx`, and a ban on `log` bans `log/slog`. The kit renders every banned path as two rules: the package itself (`path$`) and everything under it (`path/`). `fixtures/clean/imports.go` holds the paths that a prefix match would catch by accident.

## Moving to a new golangci-lint or Go

Change the version in `decisions.yaml` and in the workflow, then run the tests. They fail on every linter that is new or gone until it is decided.
