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
| `cmd/kit` | `kit sync`: renders a project's `.golangci.yml` from its `agentic-kit.yaml`, and checks that the two still agree. |
| `agentic-kit.yaml`, `.golangci.yml` | The kit's own code as a project of the kit. |

## What the profiles enforce

- **Every linter is on or off, with a reason.** A linter is on when its findings are bugs and nearly always right, and no other linter already reports them.
- **The stack**: the standard library first (`errors`, `slices`, `log/slog`, `uuid`, `encoding/json/v2`, `net/http` routing), then one library per job (pgx with sqlc, goose, connect, franz-go, valkey-go, testify for assertions, go.uber.org/mock for mocks). The alternatives are banned, and the message names the pick.
- **Choices**: where the pick depends on what the project runs, the project chooses. A project on a Redis server takes go-redis instead of valkey-go. It gets one of the two and the other is banned: it has both only where a written exception says so.
- **Calls**: no `panic` outside `_test.go` files, no `os.Exit` outside `main`, no root context outside `main` and tests, no process-wide logger or HTTP client, no `time.Sleep` in tests.
- **Security**: gosec for the code (SAST). For dependencies (SCA), run `govulncheck ./...`.
- **Suppressions**: a `//nolint` names its linter, gives a reason and covers one line: it stands at the end of the line it is for, with nothing right under it. It may not name `depguard`, `forbidigo` or `nolintlint`: an exception to a pick is written in the project file.
- **Errors nobody can act on**: errcheck is told which calls those are (`Close` on an `io.ReadCloser` such as a response body, `Rollback` after `Commit`, a write to an `http.ResponseWriter`), each with its reason in `settings.yaml`. Any other dropped error is written `_ = f()` with a `//nolint:errcheck` and the reason.
- **Go 1.27** in `go.mod`.

The roles differ in a few rules: a command may print and may use the local time zone; a library's doc comments are checked.

## Use the kit in a project

1. Add the command to the project's module as a tool. `go.mod` pins the version of the kit.

   ```sh
   go get -tool github.com/WolfieLeader/agentic-kit/kits/go/cmd/kit@latest
   ```

2. Write `agentic-kit.yaml` next to `go.mod`. Only `role` is required.

   ```yaml
   go:
     role: service # service, library or cli
     choose: [redis] # a choice from STACK.md, instead of a default pick
     exceptions: # where the project differs from the kit, each with its reason
       - import: google.golang.org/grpc
         path: ^internal/vendorsdk/
         why: The vendor's client takes grpc dial options.
       - pick: panic
         path: ^internal/must/
         why: Must is called with constants at start-up.
       - linter: gosec
         text: ^G501
         path: ^internal/checksum/
         why: The checksum is not a security measure.
   ```

3. Run `go tool kit sync`. It writes `.golangci.yml`, which golangci-lint finds on its own. Commit both files.
4. Run `go tool kit sync -check` in CI and before a commit. It fails when `.golangci.yml` is not what the kit renders from `agentic-kit.yaml`.
5. Run golangci-lint in the folder of `go.mod`. Run from a folder above, it reads a configuration there before the module's; `kit sync -check` does not look above the module.

### Exceptions

An exception names one thing, and lifts that and nothing else.

| Key | What it lifts |
| --- | --- |
| `import` | One banned import path, written the way [STACK.md](STACK.md) bans it: the package and everything under it, or with `$` that package only. The other paths of the same pick stay banned. |
| `pick` | A call ban, by its id in [STACK.md](STACK.md#calls). |
| `linter` | Findings of one linter, narrowed by a `text`, a `path` or both. |

`path` is a pattern over the file's path, relative to `go.mod`; without it the exception holds in every file. `text` is a pattern over the linter's message. `why` is required.

Refused:

- an exception that names nothing the kit reports: an import no pick bans, a pick that is not in the role's profile, a linter that is off;
- a `linter` exception without a `text` or a `path`, or with patterns that match everything, such as `.`;
- a `linter` exception for `depguard`, `forbidigo` or `nolintlint`.

The kit cannot tell a narrow pattern from one that happens to cover the whole project, such as `^(cmd|internal)/`. Whoever reviews `agentic-kit.yaml` reads the pattern and the reason.

### What the check catches

- `.golangci.yml` was edited by hand.
- `agentic-kit.yaml` changed and `kit sync` was not run.
- The kit's version in `go.mod` changed and it renders something else. Run `kit sync` and review the difference.
- Another golangci-lint configuration is in the module. golangci-lint v2.15.0 reads `.golangci.json`, `.golangci.toml` and `.golangci.yaml` before `.golangci.yml` in the same folder, and a configuration in a folder below when it runs there. A folder with its own `go.mod` is another project and is left alone.
- A godoclint file (`.godoclint.yaml`, `.godoc-lint.yaml`, or either as `.yml` or `.json`) is in the module. godoclint v0.11.4 reads it in place of the settings golangci-lint hands it: next to `go.mod` for the whole module, in a folder below for that folder. golangci-lint's cache does not see the file, so a change to it shows only after `golangci-lint cache clean`.
- A `//nolint` comment goes around `agentic-kit.yaml`: it names `depguard`, `forbidigo` or `nolintlint`, every linter, or none. nolintlint accepts `//nolint:depguard // reason`, and golangci-lint has no setting that refuses it, so the check reads the code.
- A `//nolint` comment covers more than its line. golangci-lint v2.15.0 stretches a suppression over everything that begins on the line below the comment, in the comment's column: a function, an `if` or a `for` with its body, and above `package` the whole file. That also happens at the end of a line, when a closure begins right under the comment, or when gofmt aligns the comment of the next import, constant or field under it. The check reads the file the same way and refuses exactly those; put a blank line or a line without a comment between the two.

The check reads no generated file, no `testdata` folder and no file that does not parse: golangci-lint takes no suppression from them.

A finding on a comment line (godoclint, godox, gocheckcompilerdirectives) has no `//nolint` form that covers that line only: a suppression inside the comment covers the declaration below it. Fix the comment, or write a `linter` exception with a `text` and a `path`.

`kit sync` does not overwrite a `.golangci.yml` it did not write.

### Without the command

golangci-lint reads one configuration file and has no `extends`, so a profile is complete. Run one against a module:

```sh
golangci-lint run --config <path to>/kits/go/profiles/service.golangci.yml ./...
golangci-lint fmt --config <path to>/kits/go/profiles/service.golangci.yml ./...
```

A profile holds the default picks and no exceptions. A profile and a synced configuration set `run.relative-path-mode: gomod`: the paths in findings and in exceptions are relative to the project's `go.mod`, wherever the configuration file is.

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
- a defect that two checks know is reported by one linter (`fixtures/flagged/owners.go`);
- a source file with a mistake does not load: a path banned twice or under another banned path, two picks with one message, settings for a linter that is off;
- every project a pick cites bans the same thing in the atlas;
- a `go.mod` on an older Go release is rejected, and so is one with an `exclude`, `godebug` or `ignore` directive;
- a choice and the pick it replaces each ban what the other keeps, or the kit does not load;
- a profile that takes a choice reports what the choice bans and accepts what it keeps, including the package the default bans, and reports everything else the default profile reports;
- an exception lifts exactly the findings it names: no other finding goes, and none is added;
- a project file with a mistake is refused: an unknown key or role, a second YAML document, an exception without a reason, one that names nothing the kit reports, an import exception wider than its ban, a linter turned off;
- `kit sync -check` fails after a hand edit and after a change of the project file, and `kit sync` refuses a configuration it did not write, one that golangci-lint would read instead, whatever the case of its name, and a file godoclint would read instead;
- godoclint does read its own file, next to `go.mod` and in a folder below;
- `kit sync -check` fails for a `//nolint` comment that names a guarded linter, every linter or none, and for one that golangci-lint stretches past its line: above a function, a statement or the package clause, inside a doc comment, and at the end of a line when a closure or an aligned comment begins right under it;
- the installed golangci-lint does stretch a `//nolint` on a line of its own over the function below it, above `package` over the file, and one at the end of an import line over the next import when that has a comment too;
- the installed golangci-lint does read those other configurations first, and does let `//nolint:depguard` hide an import ban;
- the kit's own code passes the configuration synced from its `agentic-kit.yaml`;
- online: every path in `picks.yaml` is a module the Go module proxy knows, or a folder in the newest version of one.

## Import bans are exact

depguard matches a pattern as a string prefix: a ban on `github.com/pkg/errors` also bans `github.com/pkg/errorsx`, and a ban on `log` bans `log/slog`. The kit renders every banned path as two rules: the package itself (`path$`) and everything under it (`path/`). `fixtures/clean/imports.go` holds the paths that a prefix match would catch by accident.

depguard also tests an import against one rule only, the nearest before it in sorted order. With rules for both `a/b` and `a/b/c`, an import of `a/b/d` is tested against `a/b/c` and passes. A banned path under another banned path therefore does not load.

## One owner per finding

staticcheck, govet, gocritic and gosec know some of the same defects. The profiles were run over the test data of golangci-lint, staticcheck, go-critic, the go vet analyzers and revive, and every pair of checks that reported the same line was compared. Where one check reported every line of the other, for the same defect, the other is off: `settings.yaml` names each one and its owner. Where two checks overlap only in part, both stay on, and `settings.yaml` lists the pairs.

gocritic runs its `diagnostic` checks only. Naming the tag is not enough: `enabled-tags` adds to gocritic's default checks, and the defaults hold style checks, so the profiles turn the `style` tag off as well.

## Known limits

- Inside govet, staticcheck, gocritic, gosec, testifylint and modernize, the checks that run are those of the pinned release, minus the ones `settings.yaml` turns off with a reason. The kit does not name the rest one by one, so a new release can bring a check that nobody decided.
- golangci-lint does not lint a file that carries a `// Code generated ... DO NOT EDIT.` line, or one behind a build tag. `kit sync -check` skips the first kind too, and reads the second for `//nolint` comments only. Nothing checks yet that a generator wrote the first kind, or that every tag is linted.
- A call ban sees names, not arguments: `time.LoadLocation("Local")` passes the ban on the local zone. So does a method reached through an embedded type, such as `Local` on a struct that embeds `time.Time`.
- musttag reports a struct without tags even when the type marshals itself (`MarshalJSON`, `MarshalJSONTo`, `MarshalText`, `MarshalYAML`). It skips such types only for the functions it knows by itself; for the ones a configuration names, here those of `encoding/json/v2` and `go.yaml.in/yaml/v4`, golangci-lint has no setting to say which interfaces excuse a type. Add the tags.
- gocheckcompilerdirectives v1.4.0 reports an unknown `//go:` directive only when something follows it: `//go:noinlin` alone passes.
- gomoddirectives refuses `godebug` in `go.mod`; a `//go:debug` line in a `main` package does the same thing and nothing reports it.
- errcheck reports `defer f.Close()` on a file that was only read: it cannot tell that file from one that was written, where the error means lost data. Write `_ = f.Close()` with a `//nolint:errcheck` and the reason.
- musttag does not know `sigs.k8s.io/yaml`, the choice for types with JSON tags.
- rowserrcheck reports rows from pgx only in a package that imports `github.com/jackc/pgx/v5` itself. A package that reaches pgx through `pgxpool` alone is not checked.
- musttag v0.14.0 stops the whole run with an error on `json.Unmarshal(f())`, where `f` returns both arguments. The error names musttag; pass the two values as two arguments.

## Moving to a new golangci-lint or Go

Change the version in `decisions.yaml` and in the workflow, then run the tests. They fail on every linter that is new or gone until it is decided.
