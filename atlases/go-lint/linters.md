# Linters

The 115 linters of golangci-lint v2.15.0 (unchanged linter count in v2.16.0, checked 2026-12-10) and how the 281 surveyed configurations use them. Snapshot basis and method: [README.md](README.md).

- **On**: configurations in which the linter is effectively enabled, after resolving the default set, `enable` and `disable` against the v2.15.0 linter list. A repository pinned to an older golangci-lint runs fewer.
- **Named**: configurations that list the linter by name under `enable`. The rest of **On** comes from a default set: 21 configurations use `default: all` or `enable-all`, which adds every linter they do not disable. Names from older golangci-lint versions (for example `gomnd`, `goerr113`) are not counted.
- **Off**: configurations that list the linter under `disable`.
- **Flags**: `standard` is golangci-lint's default set; `auto-fix`, `fast` and `deprecated` are golangci-lint's own labels.
- Descriptions are golangci-lint's own.

| Linter | What it checks | Flags | On | Named | Off |
| --- | --- | --- | ---: | ---: | ---: |
| `govet` | Vet examines Go source code and reports suspicious constructs. It is roughly the same as 'go vet' and uses its passes. | standard, auto-fix | 268 | 165 | 3 |
| `ineffassign` | Detects when assignments to existing variables are not used. | standard, fast | 263 | 152 | 1 |
| `staticcheck` | It's the set of rules from staticcheck. | standard, auto-fix | 254 | 166 | 8 |
| `unused` | Checks Go code for unused constants, variables, functions and types. | standard | 250 | 144 | 4 |
| `errcheck` | Errcheck is a program for checking for unchecked errors in Go code. These unchecked errors can be critical bugs in some cases. | standard | 216 | 121 | 20 |
| `misspell` | Finds commonly misspelled English words. | auto-fix, fast | 202 | 181 | 1 |
| `unconvert` | Remove unnecessary type conversions. | — | 177 | 155 | 1 |
| `revive` | Fast, configurable, extensible, flexible, and beautiful linter for Go. Drop-in replacement of golint. | auto-fix | 170 | 154 | 9 |
| `gocritic` | Provides diagnostics that check for bugs, performance and style issues. | auto-fix | 134 | 117 | 6 |
| `bodyclose` | Checks whether HTTP response body is closed successfully. | — | 128 | 109 | 5 |
| `gosec` | Inspects source code for security problems. | — | 121 | 106 | 11 |
| `nolintlint` | Reports ill-formed or insufficient nolint directives. | auto-fix, fast | 120 | 101 | 4 |
| `whitespace` | Whitespace is a linter that checks for unnecessary newlines at the start and end of functions, if, for, etc. | auto-fix, fast | 109 | 89 | 5 |
| `unparam` | Reports unused function parameters. | — | 106 | 89 | 11 |
| `errorlint` | Find code that can cause problems with the error wrapping scheme introduced in Go 1.13. | auto-fix | 103 | 90 | 8 |
| `copyloopvar` | A linter detects places where loop variables are copied. | auto-fix, fast | 100 | 83 | 4 |
| `nakedret` | Checks that functions with naked returns are not longer than a maximum size (can be zero). | auto-fix, fast | 93 | 77 | 7 |
| `asciicheck` | Checks that all code identifiers does not have non-ASCII symbols in the name. | fast | 92 | 71 | 0 |
| `depguard` | Go linter that checks if package imports are in a list of acceptable packages. | fast | 92 | 82 | 15 |
| `durationcheck` | Check for two durations multiplied together. | — | 84 | 63 | 1 |
| `testifylint` | Checks usage of github.com/stretchr/testify. | auto-fix | 84 | 67 | 6 |
| `modernize` | A suite of analyzers that suggest simplifications to Go code, using modern language and library features. | auto-fix | 79 | 61 | 3 |
| `bidichk` | Checks for dangerous unicode character sequences. | fast | 78 | 57 | 1 |
| `usetesting` | Reports uses of functions with replacement inside the testing package. | auto-fix | 78 | 59 | 3 |
| `prealloc` | Find slice declarations that could potentially be pre-allocated. | — | 76 | 63 | 15 |
| `dogsled` | Checks assignments with too many blank identifiers (e.g. x, _, _, _, := f()). | fast | 71 | 56 | 9 |
| `forbidigo` | Forbids identifiers. | — | 71 | 56 | 8 |
| `wastedassign` | Finds wasted assignment statements. | — | 71 | 53 | 8 |
| `nilerr` | Find the code that returns nil even if it checks that the error is not nil. | — | 70 | 52 | 8 |
| `importas` | Enforces consistent import aliases. | auto-fix | 66 | 44 | 1 |
| `goprintffuncname` | Checks that printf-like functions are named with `f` at the end. | fast | 65 | 47 | 4 |
| `makezero` | Find slice declarations with non-zero initial length. | — | 64 | 45 | 4 |
| `usestdlibvars` | A linter that detect the possibility to use variables/constants from the Go standard library. | auto-fix, fast | 64 | 44 | 5 |
| `reassign` | Checks that package variables are not reassigned. | — | 63 | 41 | 1 |
| `asasalint` | Check for pass []any as any in variadic func(...any). | — | 62 | 42 | 1 |
| `predeclared` | Find declarations that shadow Go's predeclared identifiers. | — | 60 | 41 | 6 |
| `perfsprint` | Checks that fmt.Sprintf can be replaced with a faster alternative. | auto-fix | 59 | 47 | 11 |
| `gocheckcompilerdirectives` | Checks that go compiler directive comments (//go:) are valid. | fast | 58 | 38 | 1 |
| `noctx` | Detects function and method with missing usage of context.Context. | — | 55 | 41 | 9 |
| `mirror` | Reports wrong mirror patterns of bytes/strings usage. | auto-fix | 54 | 32 | 1 |
| `goconst` | Finds repeated strings that could be replaced by a constant. | — | 53 | 43 | 14 |
| `nosprintfhostport` | Checks for misuse of Sprintf to construct a host with port in a URL. | fast | 52 | 31 | 1 |
| `exhaustive` | Check that expression switches and type switches are exhaustive. | — | 51 | 41 | 13 |
| `goheader` | Check if file header matches to pattern. | auto-fix, fast | 50 | 29 | 1 |
| `dupl` | Detects duplicate fragments of code. | fast | 49 | 39 | 14 |
| `rowserrcheck` | Checks whether Rows.Err of rows is checked successfully. | — | 49 | 32 | 6 |
| `errname` | Checks that sentinel errors are prefixed with the `Err` and error types are suffixed with the `Error`. | — | 48 | 31 | 5 |
| `tparallel` | Tparallel detects inappropriate usage of t.Parallel() method in your Go test codes. | — | 48 | 33 | 10 |
| `sqlclosecheck` | Checks that sql.Rows, sql.Stmt, sqlx.NamedStmt, pgx.Query are closed. | — | 47 | 31 | 6 |
| `gocyclo` | Computes and checks the cyclomatic complexity of functions. | fast | 45 | 40 | 21 |
| `sloglint` | Ensures consistent code style when using log/slog. | auto-fix | 45 | 24 | 0 |
| `loggercheck` | Checks key value pairs for common logger libraries (kitlog,klog,logr,slog,zap). | — | 44 | 23 | 1 |
| `nilnesserr` | Reports constructs that checks for err != nil, but returns a different nil value error. | — | 44 | 22 | 0 |
| `exptostd` | Detects functions from golang.org/x/exp/ that can be replaced by std functions. | auto-fix | 43 | 23 | 2 |
| `dupword` | Checks for duplicate words in the source code. | auto-fix, fast | 42 | 24 | 4 |
| `fatcontext` | Detects nested contexts in loops and function literals. | auto-fix | 42 | 22 | 1 |
| `decorder` | Check declaration order and count of types, constants, variables and functions. | fast | 41 | 20 | 1 |
| `godot` | Check if comments end in a period. | auto-fix, fast | 41 | 32 | 16 |
| `errchkjson` | Checks types passed to the json encoding functions. Reports unsupported types and reports occurrences where the check for the returned error can be omitted. | — | 40 | 22 | 4 |
| `gochecksumtype` | Check exhaustiveness of sum type switch statements. | — | 40 | 19 | 0 |
| `intrange` | Intrange is a linter to find places where for loops could make use of an integer range. | auto-fix | 40 | 25 | 7 |
| `promlinter` | Check Prometheus metrics naming via promlint. | fast | 39 | 19 | 3 |
| `contextcheck` | Check whether the function uses a non-inherited context. | — | 37 | 23 | 9 |
| `ginkgolinter` | Enforces standards of using ginkgo and gomega. | auto-fix | 36 | 15 | 0 |
| `testableexamples` | Linter checks if examples are testable (have an expected output). | fast | 36 | 17 | 4 |
| `thelper` | Thelper detects tests helpers which do not start with the t.Helper() method. | — | 36 | 26 | 13 |
| `gomodguard_v2` | Allow and blocklist linter for direct Go module dependencies. This is different from depguard where there are different block types for example version constraints and module recommendations. | fast | 35 | 17 | 0 |
| `grouper` | Analyze expression groups. | fast | 35 | 14 | 1 |
| `iface` | Detect the incorrect use of interfaces, helping developers avoid interface pollution. | auto-fix | 33 | 12 | 2 |
| `lll` | Reports long lines. | fast | 33 | 28 | 22 |
| `spancheck` | Checks for mistakes with OpenTelemetry/Census spans. | — | 33 | 16 | 2 |
| `forcetypeassert` | Find forced type assertions. | — | 31 | 17 | 10 |
| `musttag` | Enforce field tags in (un)marshaled structs. | — | 31 | 15 | 8 |
| `gomoddirectives` | Manage the use of 'replace', 'retract', and 'excludes' directives in go.mod. | fast | 30 | 16 | 10 |
| `zerologlint` | Detects the wrong usage of `zerolog` that a user forgets to dispatch with `Send` or `Msg`. | — | 30 | 9 | 2 |
| `iotamixing` | Checks if iotas are being used in const blocks with other non-iota declarations. | fast | 29 | 9 | 1 |
| `protogetter` | Reports direct reads from proto message fields when getters should be used. | auto-fix | 29 | 14 | 8 |
| `containedctx` | Containedctx is a linter that detects struct contained context.Context field. | — | 28 | 13 | 8 |
| `canonicalheader` | Canonicalheader checks whether net/http.Header uses canonical header. | auto-fix | 27 | 10 | 4 |
| `gochecknoinits` | Checks that no init functions are present in Go code. | fast | 27 | 16 | 16 |
| `nilnil` | Checks that there is no simultaneous return of `nil` error and an invalid value. | — | 26 | 17 | 14 |
| `godoclint` | Checks Golang's documentation practice (godoc). | fast | 25 | 7 | 3 |
| `paralleltest` | Detects missing usage of t.Parallel() method in your Go test. | — | 24 | 17 | 19 |
| `arangolint` | Opinionated best practices for arangodb client. | — | 23 | 2 | 0 |
| `clickhouselint` | Detects common mistakes with the ClickHouse native Go driver API. | — | 23 | 2 | 0 |
| `gosmopolitan` | Report certain i18n/l10n anti-patterns in your Go codebase. | — | 23 | 8 | 8 |
| `tagalign` | Check that struct tags are well aligned. | auto-fix, fast | 23 | 9 | 9 |
| `recvcheck` | Checks for receiver type consistency. | — | 22 | 7 | 9 |
| `interfacebloat` | A linter that checks the number of methods inside an interface. | fast | 21 | 6 | 8 |
| `embeddedstructfieldcheck` | Embedded types should be at the top of the field list of a struct, and there must be an empty line separating embedded fields from regular fields. | fast | 20 | 4 | 5 |
| `funlen` | Checks for long functions. | fast | 20 | 17 | 22 |
| `gomodguard` | Allow and blocklist linter for direct Go module dependencies. This is different from depguard where there are different block types for example version constraints and module recommendations. | deprecated, fast | 20 | 12 | 15 |
| `unqueryvet` | Detects SELECT * in SQL queries and SQL builders, preventing performance issues and encouraging explicit column selection. | fast | 20 | 3 | 1 |
| `nestif` | Reports deeply nested if statements. | fast | 19 | 14 | 19 |
| `inamedparam` | Reports interfaces with unnamed method parameters. | fast | 17 | 5 | 10 |
| `tagliatelle` | Checks the struct tags. | — | 16 | 6 | 15 |
| `godox` | Detects usage of FIXME, TODO and other keywords inside comments. | fast | 13 | 5 | 20 |
| `nonamedreturns` | Reports all named returns. | — | 13 | 6 | 18 |
| `gocognit` | Computes and checks the cognitive complexity of functions. | fast | 11 | 9 | 21 |
| `exhaustruct_v5` | Checks if all structure fields are initialized. | — | 10 | 3 | 11 |
| `mnd` | An analyzer to detect magic numbers. | fast | 10 | 7 | 23 |
| `err113` | Check errors handling expressions. | auto-fix | 8 | 4 | 22 |
| `funcorder` | Checks the order of functions, methods, and constructors. | fast | 8 | 1 | 15 |
| `gochecknoglobals` | Check that no global variables exist. | — | 8 | 2 | 20 |
| `nlreturn` | Checks for a new line before return and branch statements to increase code clarity. | auto-fix, fast | 8 | 5 | 22 |
| `testpackage` | Linter that makes you use a separate _test package. | fast | 8 | 6 | 25 |
| `wrapcheck` | Checks that errors returned from external packages are wrapped. | — | 8 | 4 | 22 |
| `exhaustruct` | Checks if all structure fields are initialized. | deprecated | 7 | 5 | 23 |
| `maintidx` | Maintidx measures the maintainability index of each function. | fast | 7 | 3 | 19 |
| `wsl_v5` | Add or remove empty lines. | auto-fix | 7 | 5 | 16 |
| `noinlineerr` | Disallows inline error handling (`if err := ...; err != nil {`). | auto-fix | 5 | 0 | 16 |
| `cyclop` | Checks function and package cyclomatic complexity. | fast | 4 | 3 | 23 |
| `varnamelen` | Checks that the length of a variable's name matches its scope. | — | 4 | 0 | 21 |
| `ireturn` | Accept Interfaces, Return Concrete Types. | — | 3 | 1 | 22 |
| `wsl` | Add or remove empty lines. | auto-fix, deprecated, fast | 2 | 1 | 25 |

## Stated reasons for turning a linter off

Quoted from the comments next to each entry of a configuration's `disable` list. Linters with the most `disable` entries come first. A linter that no configuration explains is not listed. A quote longer than 240 characters is cut there and ends with an ellipsis.

### `testpackage`

Off in 25 configurations.

- bufbuild/protovalidate-go: "internal tests are fine"
- connectrpc/connect-go: "internal tests are fine"
- form3tech-oss/go-pact-testing: "Requires massive test rewrite"
- google/osv-scanner: "will re-add later (another-rex)"
- lightningnetwork/lnd: "Allow tests to be put in the same package."
- riverqueue/river: "requires tests in test packages like `river_test`"
- traefik/traefik: "Too strict"

### `wsl`

Off in 25 configurations.

- bufbuild/protovalidate-go: "over-generous whitespace violates house style"
- connectrpc/connect-go: "generous whitespace violates house style"
- crossplane/crossplane: "Below are linters that lint for things we don't value. Each entry below this line must have a comment explaining the rationale. These linters add whitespace in an attempt to make code more readable. This isn't a widely accepted Go best prac …"
- form3tech-oss/f1: "Whitespace/line rules (conflicts with readability)"
- google/osv-scanner: "disagree with, for now (g-rath)"
- lightningnetwork/lnd: "Disable whitespace linters as it has conflict rules against our contribution guidelines."
- riverqueue/river: "a bunch of style/whitespace stuff; annoying"
- traefik/traefik: "Too strict"

### `cyclop`

Off in 23 configurations.

- bufbuild/protovalidate-go: "covered by gocyclo"
- connectrpc/connect-go: "covered by gocyclo"
- form3tech-oss/f1: "Complexity metrics - often noisy; prefer smaller functions via code review"
- riverqueue/river: "screams into the void at "cyclomatic complexity""
- traefik/traefik: "duplicate of gocyclo"

### `exhaustruct`

Off in 23 configurations.

- bufbuild/protovalidate-go: "don't _always_ need to exhaustively create struct"
- connectrpc/connect-go: "deprecated, replaced by exhaustruct_v5"
- crossplane/crossplane: "Warns about struct instantiations that don't specify every field. Could be useful in theory to catch fields that are accidentally omitted. Seems like it would have many more false positives than useful catches, though."
- form3tech-oss/f1: "Deprecated - replaced by exhaustruct_v5 (configured below)"
- form3tech-oss/go-pact-testing: "Too many false positives for structs with optional fields"
- google/osv-scanner: "overkill (g-rath)"
- lightningnetwork/lnd: "Allow using default empty values."
- riverqueue/river: "checks that properties in structs are exhaustively defined; may be a good idea"
- traefik/traefik: "Not relevant"

### `mnd`

Off in 23 configurations.

- bufbuild/protovalidate-go: "some unnamed constants are okay"
- connectrpc/connect-go: "status codes are clearer than constants"
- crossplane/crossplane: "Warns about using magic numbers. We do think it's best to avoid magic numbers, but we should not be strict about it."
- form3tech-oss/f1: "Magic numbers - too strict for config values, test fixtures"
- google/osv-scanner: "not every number is magic (g-rath)"
- lightningnetwork/lnd: "The linter is too aggressive and doesn't add much value since reviewers will also catch magic numbers that make sense to extract."
- riverqueue/river: "detects "magic numbers", which it defines as any number; annoying"
- traefik/traefik: "Too strict"

### `err113`

Off in 22 configurations.

- bufbuild/protovalidate-go: "internal error causes may be dynamic"
- crossplane/crossplane: "This linter: 1. Requires errors.Is/errors.As to test equality. 2. Requires all errors be wrapped with fmt.Errorf specifically. 3. Disallows errors.New inline - requires package level errors. 1 is covered by other linters. 2 is covered by …"
- form3tech-oss/f1: "Error handling - requires sentinel for every validation; too verbose for config/parsing errors"
- google/osv-scanner: "will re-add later (another-rex)"
- lightningnetwork/lnd: "Allow dynamic errors."
- riverqueue/river: "wants all errors to be defined as variables at the package level; quite obnoxious"
- traefik/traefik: "Too strict"

### `funlen`

Off in 22 configurations.

- bufbuild/protovalidate-go: "rely on code review to limit function length"
- connectrpc/connect-go: "rely on code review to limit function length"
- form3tech-oss/go-pact-testing: "Style guides that are very subjective"
- riverqueue/river: "screams when functions are more than 60 lines long; what are we even doing here guys"

### `ireturn`

Off in 22 configurations.

- bufbuild/protovalidate-go: ""accept interfaces, return structs" isn't ironclad"
- connectrpc/connect-go: ""accept interfaces, return structs" isn't ironclad"
- crossplane/crossplane: "Warns about returning interfaces rather than concrete types. We do think it's best to avoid returning interfaces where possible. However, at the time of writing enabling this linter would only catch the (many) cases where we must return an …"
- google/osv-scanner: "disagree with, sort of (g-rath)"
- lightningnetwork/lnd: "Allow customized interfaces to be returned from functions."
- riverqueue/river: "bans returning interfaces; questionable as is, but also buggy as hell; very, very annoying"
- traefik/traefik: "Not relevant"

### `lll`

Off in 22 configurations.

- bufbuild/protovalidate-go: "don't want hard limits for line length"
- connectrpc/connect-go: "don't want hard limits for line length"
- crossplane/crossplane: "Enforces max line length. It's not idiomatic to enforce a strict limit on line length in Go. We'd prefer to lint for things that often cause long lines, like functions with too many parameters or long parameter names that duplicate their ty …"
- google/osv-scanner: "line length is hard (g-rath)"
- lightningnetwork/lnd: "We instead use our own custom line length linter called `ll` since then we can ignore log lines."
- riverqueue/river: "restricts maximum line length; annoying"
- samber/do: "line length — handled by gfmt/gofumpt"
- samber/lo: "line length — handled by gofmt/gofumpt"
- samber/oops: "line length — handled by gfmt/gofumpt"
- traefik/traefik: "Not relevant"

### `nlreturn`

Off in 22 configurations.

- bufbuild/protovalidate-go: "generous whitespace violates house style"
- connectrpc/connect-go: "generous whitespace violates house style"
- form3tech-oss/f1: "Blank line before return (we prefer compact)"
- riverqueue/river: "requires a blank line before returns; annoying"
- traefik/traefik: "Not relevant"

### `wrapcheck`

Off in 22 configurations.

- bufbuild/protovalidate-go: "don't _always_ need to wrap errors"
- connectrpc/connect-go: "don't _always_ need to wrap errors"
- crossplane/crossplane: "These are linters we'd like to enable, but that will be labor intensive to make existing code compliant."
- google/osv-scanner: "too difficult, will re-add later (another-rex)"
- lightningnetwork/lnd: "We don't wrap errors."
- riverqueue/river: "checks that errors are wrapped; currently not done anywhere"
- traefik/traefik: "Too strict"

### `gocognit`

Off in 21 configurations.

- bufbuild/protovalidate-go: "dubious "cognitive overhead" quantification"
- connectrpc/connect-go: "dubious "cognitive overhead" quantification"
- lightningnetwork/lnd: "Don't run the cognitive related linters."
- riverqueue/river: "yells that "cognitive complexity" is too high; why"
- traefik/traefik: "Too strict"

### `gocyclo`

Off in 21 configurations.

- crossplane/crossplane: "These linters duplicate gocognit, but calculate complexity differently."
- docker/compose: "gocognit deliberately replaced gocyclo — do not re-enable. Cyclomatic complexity charges a flat guard clause the same as a nested branch, so our fail-fast style accumulated //nolint suppressions on functions that are long but flat. Cognitiv …"
- riverqueue/river: "ANOTHER "cyclomatic complexity" checker (see also "cyclop" and "gocyclo")"
- traefik/traefik: "FIXME must be fixed"

### `varnamelen`

Off in 21 configurations.

- form3tech-oss/f1: "Variable name length (too strict for tests/loops)"
- google/osv-scanner: "maybe later (g-rath)"
- lightningnetwork/lnd: "We want to allow short variable names."
- traefik/traefik: "Not relevant"

### `errcheck`

Off in 20 configurations.

- google/syzkaller: "errcheck would be good to enable, but we need to fix existing warnings first."
- planetscale/cli: "TODO: reenable after fixing all existing issues"
- segmentio/kafka-go: "Temporarily disabling so it can be addressed in a dedicated PR."

### `gochecknoglobals`

Off in 20 configurations.

- google/osv-scanner: "disagree with, for non changing variables (another-rex)"
- lightningnetwork/lnd: "Global variables are used in many places throughout the code base."

### `godox`

Off in 20 configurations.

- crossplane/crossplane: "Warns about TODO comments. The rationale being they should be issues instead. We're okay with using TODO to track minor cleanups for next time we touch a particular file."
- google/osv-scanner: "to-do comments are fine (g-rath)"
- lightningnetwork/lnd: "We want to allow TODOs."
- riverqueue/river: "bans TODO statements; total non-starter at the moment"

### `maintidx`

Off in 19 configurations.

- bufbuild/protovalidate-go: "covered by gocyclo"
- connectrpc/connect-go: "covered by gocyclo"
- riverqueue/river: "ANOTHER ANOTHER "cyclomatic complexity" lint (see also "cyclop" and "gocyclo")"
- traefik/traefik: "kind of duplicate of gocyclo"

### `nestif`

Off in 19 configurations.

- riverqueue/river: "yells when if blocks are nested; what planet do these people come from?"
- traefik/traefik: "Too many false-positive."

### `paralleltest`

Off in 19 configurations.

- form3tech-oss/go-pact-testing: "Most tests can't run in parallel"
- lightningnetwork/lnd: "Some of the tests cannot be parallelized. On the other hand, we don't gain much performance with this check so we disable it for now until unit tests become our CI bottleneck."
- traefik/traefik: "Not relevant"

### `nonamedreturns`

Off in 18 configurations.

- bufbuild/protovalidate-go: "usage of named returns should be selective"
- connectrpc/connect-go: "named returns are fine; it's *bare* returns that are bad"
- crossplane/crossplane: "Warns about returning named variables. We do think it's best to avoid returning named variables where possible. However, at the time of writing enabling this linter would only catch the (many) cases where returning named variables is useful …"
- google/osv-scanner: "disagree with, for now (another-rex)"
- traefik/traefik: "Too strict"

### `gochecknoinits`

Off in 16 configurations.

- lightningnetwork/lnd: "Init functions are used by loggers throughout the codebase."

### `godot`

Off in 16 configurations.

- form3tech-oss/f1: "Sentence style in comments (we use varied styles)"
- google/osv-scanner: "comments are fine without full stops (g-rath)"

### `noinlineerr`

Off in 16 configurations.

- bufbuild/protovalidate-go: "inline is fine"
- connectrpc/connect-go: "inline is fine"
- crossplane/crossplane: "Warns about if err := Foo(); err != nil style error checks. Seems to go against idiomatic Go programming, which encourages this approach - e.g. to scope errors."
- form3tech-oss/f1: "Inline error returns"
- lightningnetwork/lnd: "Disable noinlineerr linter because we use it to inline errors."
- riverqueue/river: "disallows `if err := ...`; because why miss an opportunity to leak variables out of scope?"
- traefik/traefik: "Too strict"

### `wsl_v5`

Off in 16 configurations.

- bufbuild/protovalidate-go: "over-generous whitespace violates house style"
- connectrpc/connect-go: "generous whitespace violates house style"
- form3tech-oss/f1: "WSL v5 variant"
- google/osv-scanner: "disagree with, for now (g-rath)"
- riverqueue/river: "a second version of the first annoying wsl; how nice"
- traefik/traefik: "Too strict"

### `depguard`

Off in 15 configurations.

- alecthomas/kong: "nothing to guard against yet"
- bufbuild/protovalidate-go: "we can manage dependencies strictly if the need arises in the future"
- connectrpc/connect-go: "unnecessary for small libraries"

### `funcorder`

Off in 15 configurations.

- bufbuild/protovalidate-go: "consider enabling in the future"
- connectrpc/connect-go: "consider enabling in the future"
- lightningnetwork/lnd: "Disable function order linter because we structure exported and unexported functions differently."
- riverqueue/river: "very particular about where unexported functions can go, lots of churn."

### `gomodguard`

Off in 15 configurations.

- bufbuild/protovalidate-go: "not compatible with go workspaces"
- connectrpc/connect-go: "deprecated, replaced by gomodguard_v2"
- crossplane/crossplane: "Deprecated in favour of gomodguard_v2, which is enabled by default: all"
- form3tech-oss/f1: "Deprecated - module rules are enforced via depguard (configured below)"
- google/osv-scanner: "deprecated"
- lightningnetwork/lnd: "Use the v2 replacement instead of the deprecated implementation."
- mattermost/mattermost: "deprecated since v2.12.0; replaced by gomodguard_v2 (enabled via default: all)"
- riverqueue/river: "disabled because it's deprecated, and `default: all` already enables its replacement (`gomodguard_v2`)"
- traefik/traefik: "is deprecated (since v2.12.0) due to: new major version. Replaced by gomodguard_v2"

### `prealloc`

Off in 15 configurations.

- lightningnetwork/lnd: "Instances of table driven tests that don't pre-allocate shouldn't trigger the linter."
- traefik/traefik: "Too many false-positive."

### `tagliatelle`

Off in 15 configurations.

- google/osv-scanner: "we're parsing data from external sources (g-rath)"
- traefik/traefik: "Too strict"

### `dupl`

Off in 14 configurations.

- crossplane/crossplane: "Warns about duplicated code blocks within the same file. Could be useful to prompt folks to think about whether code should be broken out into a function, but generally we're less worried about DRY and fine with a little copying. We don't w …"
- form3tech-oss/f1: "Code duplication - can produce false positives; use sparingly"
- traefik/traefik: "Too strict"

### `goconst`

Off in 14 configurations.

- connectrpc/connect-go: "too many false positives"
- google/osv-scanner: "not everything should be a constant"
- riverqueue/river: "wants repeated test strings and other obvious literals to be constants; lots of churn."

### `nilnil`

Off in 14 configurations.

- lightningnetwork/lnd: "Disable nil check to allow returning multiple nil values."
- traefik/traefik: "Not relevant"

### `exhaustive`

Off in 13 configurations.

- bufbuild/protovalidate-go: "don't _always_ need to exhaustively test all enum values"
- lightningnetwork/lnd: "Allow exiting case select faster by putting everything in default."
- traefik/traefik: "Not relevant"

### `thelper`

Off in 13 configurations.

- bufbuild/protovalidate-go: "overzealous breaking of stack traces"
- lightningnetwork/lnd: "We often split tests into separate test functions. If we are forced to call t.Helper() within those functions, we lose the information where exactly a test failed in the generated failure stack trace."

### `exhaustruct_v5`

Off in 11 configurations.

- google/osv-scanner: "overkill"
- mattermost/mattermost: "replaces exhaustruct; leaving struct fields at their zero value is intentional"
- riverqueue/river: "they actually did another one"
- traefik/traefik: "Not relevant"

### `gosec`

Off in 11 configurations.

- traefik/traefik: "Too strict"

### `perfsprint`

Off in 11 configurations.

- crossplane/crossplane: "Warns about uses of fmt.Sprintf that are less performant than alternatives such as string concatenation. We value readability more than performance unless performance is measured to be an issue."

### `unparam`

Off in 11 configurations.

- lightningnetwork/lnd: "unparam has a sizeable backlog of unused parameters to clean up before it can be enabled."

### `forcetypeassert`

Off in 10 configurations.

- google/osv-scanner: "too hard (g-rath)"
- traefik/traefik: "Too strict"

### `gomoddirectives`

Off in 10 configurations.

- bufbuild/protovalidate-go: "we use go modules replacements intentionally"
- form3tech-oss/go-pact-testing: "We don't need to limit dependencies or replacements"
- mattermost/mattermost: "replace directives in go.mod are intentional forks"

### `inamedparam`

Off in 10 configurations.

- connectrpc/connect-go: "convention is not followed"

### `tparallel`

Off in 10 configurations.

- lightningnetwork/lnd: "tparallel requires adding t.Parallel() to a large number of existing subtests, which can surface shared-state races. Disabled until we can address it carefully."
- traefik/traefik: "Not relevant"

### `contextcheck`

Off in 9 configurations.

- lightningnetwork/lnd: "contextcheck requires threading context.Context through many existing function signatures (including test harnesses), so we leave it off for now."
- traefik/traefik: "too many false-positive"

### `dogsled`

Off in 9 configurations.

- lightningnetwork/lnd: "Disable too many blank identifiers check. We won't be able to run this unless a large refactor has been applied to old code."
- mattermost/mattermost: "test helpers return many values; blank-heavy destructuring is idiomatic"

### `noctx`

Off in 9 configurations.

- lightningnetwork/lnd: "noctx would only flag a couple of interface methods and a test helper that have no context to thread through, so it adds little value for now."
- traefik/traefik: "Too strict"

### `recvcheck`

Off in 9 configurations.

- alecthomas/kong: "value receivers are intentionally used for copies"

### `tagalign`

Off in 9 configurations.

- alecthomas/kong: "hurts readability of kong tags"

### `containedctx`

Off in 8 configurations.

- mattermost/mattermost: "storing context.Context in a struct is an established pattern here"
- traefik/traefik: "too many false-positive"

### `gosmopolitan`

Off in 8 configurations.

- traefik/traefik: "not relevant"

### `interfacebloat`

Off in 8 configurations.

- riverqueue/river: "we do in fact want >10 methods on the Adapter interface or wherever we see fit."

### `nilerr`

Off in 8 configurations.

- lightningnetwork/lnd: "nilerr is too noisy for our code base: most reports are intentional error swallowing (documented with comments) or false positives where a boolean check is mistaken for an error check."
- mattermost/mattermost: "intentionally dropping errors is common here (graceful degradation, security non-disclosure, fallbacks)"

### `protogetter`

Off in 8 configurations.

- connectrpc/connect-go: "too many false positives"

### `predeclared`

Off in 6 configurations.

- mattermost/mattermost: "variable named 'copy' is intentional; already suppressed for revive"

### `rowserrcheck`

Off in 6 configurations.

- erigontech/erigon: "we don't use SQL"
- traefik/traefik: "not relevant (SQL)"

### `sqlclosecheck`

Off in 6 configurations.

- erigontech/erigon: "we don't use SQL"
- mattermost/mattermost: "wrapper functions return *sqlx.Rows to callers who close them; not a real leak"
- traefik/traefik: "not relevant (SQL)"

### `bodyclose`

Off in 5 configurations.

- ory/kratos: "too many false negatives"
- traefik/traefik: "too many false-positive"

### `embeddedstructfieldcheck`

Off in 5 configurations.

- bufbuild/protovalidate-go: "over-generous whitespace violates house style"
- dapr/dapr: "TODO Enforce the below new v2 linters later"
- lightningnetwork/lnd: "Disable embeddedstructfieldcheck linter because we use it to align structs. Because sometimes we have atomic fields that need to be aligned with means we need to assure that the field is at the beginning of the struct."

### `errname`

Off in 5 configurations.

- lightningnetwork/lnd: "We use ErrXXX instead."

### `canonicalheader`

Off in 4 configurations.

- lightningnetwork/lnd: "canonicalheader prefers registered initialism spellings such as Sec-WebSocket-Protocol, which can differ from the keys produced by net/http.CanonicalHeaderKey. Using those spellings as direct http.Header map keys can therefore break lookups …"

### `goprintffuncname`

Off in 4 configurations.

- mattermost/mattermost: "Ephemeral → Ephemeralf rename is a plugin API breaking change; deferred"

### `makezero`

Off in 4 configurations.

- traefik/traefik: "Not relevant"

### `modernize`

Off in 3 configurations.

- lightningnetwork/lnd: "New linters and expanded checks that we haven't had time to address yet."

### `promlinter`

Off in 3 configurations.

- mattermost/mattermost: "metric renames are a breaking change; deferred"

### `usetesting`

Off in 3 configurations.

- kubernetes-sigs/cluster-api: "TODO: It will be dropped when the Go version migration is done."
- syncthing/syncthing: "go 1.24"

### `iface`

Off in 2 configurations.

- mattermost/mattermost: "identical job interfaces are intentional — type-safe scheduling without coupling"

### `spancheck`

Off in 2 configurations.

- erigontech/erigon: "we don't use OpenTelemetry"
- moby/moby: "FIXME"

### `zerologlint`

Off in 2 configurations.

- erigontech/erigon: "not don't use Zerolog"
- gitleaks/gitleaks: "doesn't seem to catch gitleaks/v8/logging mistakes"

### `gocheckcompilerdirectives`

Off in 1 configurations.

- mattermost/mattermost: "//go:fix is a valid directive in Go 1.24+; linter doesn't know it yet"

### `iotamixing`

Off in 1 configurations.

- mattermost/mattermost: "const blocks intentionally mix iota with explicit values (ABI stability, ASCII)"

### `unconvert`

Off in 1 configurations.

- erigontech/erigon: "not enough profit from always enabling"

### `unqueryvet`

Off in 1 configurations.

- riverqueue/river: "bans all use of `SELECT *`; just ... sigh"

## Stated reasons for turning off a check inside a linter

The same comments, for entries that are not golangci-lint v2.15.0 linters: analyzers and checks that a configuration disables inside a linter's settings, and linter names from older golangci-lint versions.

### `any`

- kubernetes/kubernetes: "Replace interface{} with any. Disabled because developers may prefer to use `interface{}` for consistency with existing code and it's just syntactic sugar."

### `atomictypes`

- kubernetes/kubernetes: "go 1.19: can simplify atomic int assignment/access"

### `deadcode`

- form3tech-oss/go-pact-testing: "Deprecated (see https://golangci-lint.run/usage/linters/)"

### `embedlit`

- argoproj/argo-workflows: "Promoted fields in composite literals need Go 1.27; code rewritten this way will not compile on release branches still on Go 1.26, breaking cherry-picks."
- containerd/containerd: "see https://github.com/containerd/containerd/pull/14268#discussion_r4147027776"
- kubernetes/kubernetes: "go 1.27: can declare embedded fields inline TODO Kubernetes 1.39: limit to base config"
- runatlantis/atlantis: "Keep the Go 1.27 upgrade separate from repository-wide literal rewrites."

### `encoded-compare`

- open-telemetry/opentelemetry-collector-contrib: "has false positives that cannot be fixed with testifylint-fix"

### `errorsastype`

- gitlab-org/cli: "TODO: new in golangci-lint 2.13.x; re-enable once the tree is cleaned up."
- kubernetes/kubernetes: "go 1.26: can simplify with errors.AsType"

### `fieldalignment`

- cashapp/hermit: "too strict"
- go-git/go-git: "An optimization check, not something we strictly need enabled."
- moby/moby: "TODO: evaluate which ones should be updated."
- open-telemetry/opentelemetry-collector: "We want to order fields according to readability and grouping them by use cases. This linter does not offer a discernible performance improvement as the structs defined in this repository are not in the execution hot path. See …"
- shopspring/decimal: "field order follows readability, not padding"

### `go-require`

- elastic/beats: "Disabled: too many false positives, can be used to exit a goroutine"

### `goerr113`

- form3tech-oss/go-pact-testing: "Dynamic errors are OK here"

### `inline`

- grafana/alloy: "Reports generic call sites it can't rewrite yet ("type parameter inference is not yet supported"), which we can't fix on our side."
- m3db/m3: "new analyzer, did not run under v1.56"

### `mapsloop`

- kubernetes/kubernetes: "Replace explicit loops over maps with calls to maps package. Completely disabled because the benefit isn't immediately obvious."

### `minmax`

- kubernetes/kubernetes: "Replace if/else statements with calls to min or max. A useful hint for new code."
- rabbitmq/amqp091-go: "enable when"

### `newexpr`

- argoproj/argo-cd: "Simplify code by using go1.26's new(expr). - generates lots of false positives."
- kubernetes/kubernetes: "go 1.26: can simplify with new(expr)"
- prometheus/prometheus: "Disable newexpr check for now since it introduces too many changes in our existing codebase. To be re-enabled as a part of https://github.com/prometheus/prometheus/issues/18066."

### `omitzero`

- argoproj/argo-cd: "Suggest replacing omitempty with omitzero for struct fields."
- karmada-io/karmada: "Suggest replacing omitempty with omitzero for struct fields. Disable this check for now since it introduces too many changes in our existing codebase. It suggests changing metav1.ObjectMeta json tags from "metadata,omitempty" to "metadata,o …"
- kubernetes-sigs/kubebuilder: "Suggest replacing omitempty with omitzero for struct fields. Disable this check for now since it introduces too many changes in our existing codebase. See …"
- kubernetes/kubernetes: "Suggest replacing omitempty with omitzero for struct fields. Disabled because might interfere with encoding of API structs."
- prometheus/prometheus: "Suggest replacing omitempty with omitzero for struct fields. Disable this check for now since it introduces too many changes in our existing codebase. See …"
- pulumi/pulumi: "Some code reads omitempty tags at runtime, making this rewrite unsafe."

### `rangeint`

- kubernetes/kubernetes: "Replace 3-clause for loops with for-range over integers. A useful hint for new code (makes it shorter)."

### `reflecttypeassert`

- kubernetes/kubernetes: "go 1.25: can simplify with reflect.TypeAssert"

### `reflecttypefor`

- kubernetes/kubernetes: "Replace reflect.TypeOf(x) with TypeFor[T]\(). A useful hint for new code, it could be more efficient."

### `require-error`

- elastic/beats: "Disabled: using assert for error checks lets the test continue, maximizing context on failure"

### `shadow`

- DataDog/dd-trace-go: "TODO: Enable this once we've fixed all the shadowing issues."
- go-git/go-git: "Produces a large number of findings and would require quite a bit of cleanup."
- shopspring/decimal: "shadowing err and loop variables is common and harmless here"

### `slicesbackward`

- kubernetes/kubernetes: "go 1.23: can simplify with slices.Backward"
- microsoft/typescript-go: "https://github.com/golang/go/issues/78829"
- open-policy-agent/opa: "this should be enabled only outside of hot paths, as it's likely less performant (and there have been reports of that)"

### `slicescontains`

- kubernetes/kubernetes: "Replace loops with slices.Contains or slices.ContainsFunc. A useful hint because it can make code more obvious and/or avoid helper functions."

### `stditerators`

- gofiber/fiber: "reflect's Fields()/Methods() iterators cost a closure per loop (~40B, 3 allocs); the index form stays allocation-free"
- kubernetes/kubernetes: "go 1.26: can use iterators instead of Len/At-style APIs"

### `stringsbuilder`

- kubernetes/kubernetes: "Replace += with strings.Builder. Disabled because in code which isn't performance-sensitive += can be a bit more readable."

### `stringscut`

- kubernetes/kubernetes: "Replace strings.Index etc. with strings.Cut A useful hint because it can make code more obvious."

### `stringscutprefix`

- kubernetes/kubernetes: "Replace HasPrefix/TrimPrefix with CutPrefix. A useful hint because the code becomes shorter."

### `stringsseq`

- kubernetes/kubernetes: "Replace ranging over Split/Fields with SplitSeq/FieldsSeq. A useful hint because it's more efficient."

### `suite-method-signature`

- temporalio/temporal: "parallelsuite.Run supports extra args passed to Test* methods"

### `tenv`

- alecthomas/kong: "deprecated since v1.64, but not removed yet"

### `testingcontext`

- containerd/containerd: "TODO(thaJeztah): enable testingcontext once github.com/AdamKorcz/go-118-fuzz-build is updated. see https://github.com/containerd/containerd/pull/13022#discussion_r2937038804"
- kubernetes/kubernetes: "Replace context.WithCancel with t.Context in tests. Disabled because in Kubernetes, k8s.io/ktesting handles context cancellation and also addresses other pain points."

### `unsafefuncs`

- pulumi/pulumi: "This modernizer is not enabled by Go 1.26's go fix."

### `unsafeptr`

- go-git/go-git: "TODO: Requires Windows environment to fix."

### `unusedwrite`

- open-policy-agent/opa: "definitely look into these isses when given time"

### `waitgroupgo`

- kubernetes/kubernetes: "Replace wg.Add(1)/go/wg.Done() with wg.Go. A useful hint leading to shorter code. Makes wait.Group obsolete."
