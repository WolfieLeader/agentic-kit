# Go toolchain and packages

Data as of 2026-11-03, from command output (`go1.27.3`, `golangci-lint 2.15.0`, `gopls v0.22.0`), `gh api`, and pages fetched on 2026-11-03. Toolchain update on 2026-12-10 verified against installed `go1.27.5` and `golangci-lint v2.16.0`.

## Summary

- **Toolchain:** Go 1.27.5 is current as of 2026-12-10 (following Go 1.27.4 on 2026-11-10 and Go 1.27.5 security fixes on 2026-12-08; snapshot tables below were dumped from `go1.27.3`). `go vet` runs 35 analyzers. `go fix` runs 26 modernizers. `go help test` lists an 11-analyzer vet subset, which gained `stdversion` in 1.27; the `go test` source also passes `-slog`.
- **No new vet analyzers landed in 1.26 or 1.27.** 1.24 added `tests`. 1.25 added `waitgroup` and `hostport`. 1.27 made `printf` flag `%w` on a `*E` whose `E` already implements `error`.
- **`go fix`:** it rewrites code to modern idioms. The Go blog post on it (Donovan, 2026-02-17) states the aim of modernizing the open-source corpus that future models train on. `go fix -diff ./...` exits non-zero when a modernization is pending.
- **gopls:** v0.24.0 (2026-10-14) adds analyzers that neither vet nor golangci-lint run: `ptrtoerror`, `recursiveiter`, `yield`, `unusedfunc`, `errorsastypeshadow`, `writestring`, and more. gopls also embeds about 155 staticcheck checks. The gopls MCP server (experimental since v0.20) gives agents 12 tools, including `go_diagnostics`, `go_vulncheck` and `go_rename_symbol`.
- **Go 1.27 standard-library additions:** `uuid` is now in the standard library. Its `uuid.UUID` (`[16]byte`) has no `Scan` or `Value` method; pgx handles `[16]byte`, and `sqlc` needs an explicit type override to map Postgres `uuid` columns to stdlib `uuid`. `encoding/json/v2` is GA, and `encoding/json` runs on the v2 engine while keeping v1 behavior; v2 matches names case-sensitively, rejects duplicate names and invalid UTF-8, omits zero values (`0`, `false`, `time.Time{}`) only with `omitzero` (`omitempty` omits only JSON `null`, `""`, `{}` and `[]`), encodes nil slices/maps as `[]`/`{}`, and gives `time.Duration` no default format. Go 1.27 also ships generic methods (for example `(*math/rand/v2.Rand).N[Int]`), `testing/synctest.Sleep` (`time.Sleep` + `synctest.Wait`), `net/http/httptest.NewTestServer(t, handler)` (in-memory network, auto-cleanup, `synctest`-compatible), and the GA `goroutineleak` profile in `runtime/pprof`. `math/big.Int.Divide` takes an explicit rounding mode, but accepts only `Trunc`, `Floor`, `Round` and `Ceil`. `Round` is half-to-even (5/2 = 2, 7/2 = 4), and `ToNearestAway` and `AwayFromZero` panic with "unsupported rounding mode" (go1.27.3), so it has no half-up rounding.
- **golangci-lint:** v2.16.0 (2026-12-09) upgrades `gosec` to v2.30.0 (adding `G125` for unescaped `url.JoinPath` traversal), `errchkjson` to v0.5.0 (adding `encoding/json/v2` support on dropped errors), `depguard` to v2.3.0, `exhaustive` to v0.18.0, and `govet-modernize` (`x/tools`) to v0.53.0. Its `modernize` linter follows x/tools, not `go fix`, so it also has `slicesclip`, `reflecttypeassert` and `importcomment`. Its `govet` still lacks the public x/tools passes `scannererr` and `sqlrowserr`.
- **Agent guidance:** JetBrains `go-modern-guidelines` (official JetBrains, 3,937 stars, `use-modern-go` skill, Claude Code plugin). `samber/cc-skills-golang` (3,773 stars, 46 skills, including skills for samber's own libraries). `cxuu/golang-skills` (189 stars, distilled from Google, Uber and Effective Go). The official Claude Code `gopls-lsp` plugin. The pkg.go.dev API (`/v1beta`, launched 2026-05-21, built with AI tools in mind).

## Go toolchain checks

### `go vet` analyzers in Go 1.27 (all 35, from `go tool vet help`)

"In `go test`" marks the high-confidence subset that `go test` runs by default (`go help test`: atomic, bools, buildtag, directive, errorsas, ifaceassert, nilfunc, printf, stdversion, stringintconv, tests). The source at tag `go1.27.3` (`defaultVetFlags` in `src/cmd/go/internal/test/test.go`) has a twelfth entry, `-slog`, that the help text does not list.

| Analyzer | Catches | Added / changed | In `go test` |
| --- | --- | --- | --- |
| appends | `append(s)` with no values | 1.22 |  |
| asmdecl | asm/Go declaration mismatch | long-standing |  |
| assign | `x = x` | long-standing |  |
| atomic | `x = atomic.AddInt64(&x, 1)` | long-standing | yes |
| bools | redundant or suspicious `&&`/`\|\|` | long-standing | yes |
| buildtag | bad `//go:build`; 1.24 flags point-release tags like `go1.23.1` | 1.24 change | yes |
| cgocall | cgo pointer-passing violations | long-standing |  |
| composites | unkeyed fields in imported struct literals | long-standing |  |
| copylocks | locks copied by value; 1.24 adds 3-clause for-loop vars | 1.24 change |  |
| defers | `defer f(time.Since(start))` evaluated too early | 1.22 |  |
| directive | misplaced `//go:debug` | long-standing | yes |
| errorsas | non-pointer or non-error target in `errors.As` | long-standing | yes |
| framepointer | asm that clobbers the frame pointer | long-standing |  |
| hostport | `fmt.Sprintf("%s:%d")` passed to `net.Dial` (breaks IPv6) | **1.25** |  |
| httpresponse | `defer resp.Body.Close()` before the error check | long-standing |  |
| ifaceassert | impossible interface-to-interface assertions | long-standing | yes |
| loopclosure | loop variable captured by a goroutine (pre-1.22 semantics) | long-standing |  |
| lostcancel | `cancel` from `context.WithCancel` never called | long-standing |  |
| nilfunc | `f == nil` on a func declaration | long-standing | yes |
| printf | format/argument mismatch; 1.24 flags non-constant format; **1.27 flags `%w` on `*E` when `E` implements `error`** | 1.24 and 1.27 changes | yes |
| shift | shift wider than the int width | long-standing |  |
| sigchanyzer | unbuffered `os.Signal` channel | long-standing |  |
| slog | bad key/value pairs in `log/slog` calls | 1.22 | yes (in the source, not in `go help test`) |
| stdmethods | wrong signature on `String`, `MarshalJSON`, and similar | long-standing |  |
| stdversion | stdlib symbol newer than the file's Go version | 1.23; **in `go test` since 1.27** | yes |
| stringintconv | `string(int)`; becomes a compile error in Go 1.28 (golang/go#3939, milestone Go1.28) | long-standing | yes |
| structtag | malformed struct tags | long-standing |  |
| testinggoroutine | `t.Fatal` called from a goroutine the test started | long-standing |  |
| tests | bad names or signatures on Test/Benchmark/Fuzz/Example | **1.24** | yes |
| timeformat | `2006-02-01` layout | long-standing |  |
| unmarshal | non-pointer passed to Unmarshal | long-standing |  |
| unreachable | unreachable code | long-standing |  |
| unsafeptr | invalid `uintptr` to `unsafe.Pointer` conversion | long-standing |  |
| unusedresult | ignored result of `fmt.Sprintf`, `errors.New`, `context.WithCancel`, `slices.*`, `maps.*` | list grows each release |  |
| waitgroup | `wg.Add(1)` inside the new goroutine | **1.25** |  |

Run every analyzer with `go vet ./...`, or with `go test -vet=all`. `go vet -fix` and `go vet -diff` apply or print suggested fixes. `go vet -vettool=PROG` runs a custom unitchecker binary. Custom analyzers can run this way outside golangci-lint.

### Analyzers added in Go 1.24 to 1.27

| Release | Vet change | Source |
| --- | --- | --- |
| 1.24 | New `tests`; `printf` flags `fmt.Printf(s)` with non-constant `s`; `buildtag` flags point-release tags; `copylocks` covers 3-clause loops | go.dev/doc/go1.24#vet |
| 1.25 | New `waitgroup` and `hostport` | go.dev/doc/go1.25#vet |
| 1.26 | No vet changes. `go fix` rebuilt on the analysis framework. | go.dev/doc/go1.26#go-command |
| 1.27 | `printf` flags `%w` on `*E` when `E` implements `error`; `go test` adds `stdversion` | go.dev/doc/go1.27#vet, #go-test |

Pending: golang/go#76918, "cmd/go: fix: include selected staticcheck analyzers", is still an open proposal (updated 2026-03-19). The `go fix` blog had planned it for 1.27. It did not ship.

### `go fix` modernizers in Go 1.27 (all 26, from `go tool fix help`)

Each fix applies only when the file's Go version allows it (`go` directive or `//go:build go1.N`). `go fix` skips generated files. The blog recommends running it twice, because fixes enable further fixes.

| Fixer | Rewrites | Needs Go | Behavior risk |
| --- | --- | --- | --- |
| any | `interface{}` to `any` | 1.18 | none |
| atomictypes | `atomic.AddInt32(&x,1)` to `atomic.Int32` (**new in 1.27**) | 1.19 | changes declarations |
| buildtag | checks `//go:build` (shared with vet) | n/a | none |
| embedlit | `T{U: U{x: 1}}` to `T{x: 1}` (**new in 1.27**) | 1.27 | none |
| errorsastype | `errors.As(err, &e)` to `errors.AsType[*E](err)` | 1.26 | none; applies only when the var is local to the `if` |
| forvar | drops `x := x` in range loops | 1.22 | none |
| hostport | `Sprintf("%s:%d")` to `net.JoinHostPort` | n/a | none |
| inline | inlines calls to `//go:fix inline` functions and constants | 1.26 tool | depends on the annotated API |
| mapsloop | map copy loops to `maps.Copy/Insert/Clone/Collect` | 1.23 | Clone keeps nil-ness (documented) |
| minmax | if/else to `min`/`max`; skips floats because of NaN | 1.21 | none |
| newexpr | `func p(x T) *T { return &x }` to `new(x)` | 1.26 | none |
| omitzero | `omitempty` on struct fields to `omitzero` | 1.24 | **changes JSON output** |
| plusbuild | removes `// +build` lines | 1.17 | none |
| rangeint | `for i := 0; i < n; i++` to `for i := range n` | 1.22 | none |
| reflecttypefor | `reflect.TypeOf(x)` to `reflect.TypeFor[T]()` | 1.22 | none |
| slicesbackward | reverse index loops to `slices.Backward` (**new in 1.27**) | 1.23 | none |
| slicescontains | search loops to `slices.Contains(Func)` | 1.21 | side effects in the target expression run once |
| slicessort | `sort.Slice` on basic types to `slices.Sort` | 1.21 | none |
| stditerators | `Len()/At(i)` loops to iterator methods | varies | none |
| stringsbuilder | `s +=` in loops to `strings.Builder` | 1.10 | none (fixes quadratic time) |
| stringscut | `strings.Index` + slicing to `strings.Cut` | 1.18 | none |
| stringscutprefix | `HasPrefix`+`TrimPrefix` to `CutPrefix`/`CutSuffix` | 1.20 | none |
| stringsseq | `range strings.Split/Fields` to `SplitSeq/FieldsSeq` | 1.24 | none |
| testingcontext | `context.WithCancel` in tests to `t.Context()` | 1.24 | none |
| unsafefuncs | `uintptr` arithmetic to `unsafe.Add` (**new in 1.27**) | 1.17 | none |
| waitgroupgo | `wg.Add(1); go func(){defer wg.Done()}` to `wg.Go` (renamed from `waitgroup` in 1.27) | 1.25 | f must not panic (`go doc sync.WaitGroup.Go`) |

Removed in 1.27: `fmtappendf`, "due to stylistic concerns" (go.dev/doc/go1.27#go-fix). It remains in gopls v0.22 and in x/tools `passes/modernize`.

Modernizers in x/tools v0.52.0 or gopls but not in `go fix` 1.27: `bloop` (`b.N` to `b.Loop()`), `fmtappendf`, `appendclipped` (gopls default off), `slicesdelete` (default off), `slicesclip`, `reflecttypeassert` and `importcomment` (gopls v0.24 and golangci-lint `modernize`).

`x/exp/slices`, `x/exp/maps` and `x/crypto/sha3` now carry `//go:fix inline` wrappers. `go fix` therefore rewrites callers to the stdlib (checked in source on 2026-11-03). The "self-service" plan (Go blog, 2026-02-17) is to load project-defined checkers into gopls and `go fix`. Its tracking issue, golang/go#59869, is open in gopls/backlog.

### gopls analyzers (v0.22.0; latest v0.24.0)

`gopls api-json` on v0.22.0 lists 242 analyzers: 87 Go-team analyzers plus 155 staticcheck checks (SA, S1, ST, QF). Analyzers beyond vet and `go fix`, with gopls default in brackets:

- Bugs: `nilness` [on], `unusedwrite` [on], `deepequalerrors` [on], `sortslice` [on], `atomicalign` [on], `yield` (iterator ignores `yield` returning false) [on], `recursiveiter` [on], `scannererr` (missing `bufio.Scanner.Err`, v0.22) [on], `sqlrowserr` (missing `sql.Rows.Err`, v0.23) [on], `ptrtoerror` (mixed `E`/`*E` as error, v0.24) [on], `errorsastypeshadow` (v0.23 rename) [on], `deprecated` [on], `shadow` [**off**], `fieldalignment` [**off**].
- Dead code: `unusedfunc` (also unused types, vars, consts since v0.20) [on], `unusedparams` [on], `unusedvariable` [on].
- Style and fixes: `infertypeargs`, `simplifycompositelit/range/slice` (gofmt -s), `maprange`, `writestring`, `fillreturns`, `nonewvars`, `noresultvalues`.

`scannererr` and `sqlrowserr` are public in `golang.org/x/tools/go/analysis/passes` (present at tag v0.52.0), so a custom unitchecker can import them. `yield`, `recursiveiter`, `unusedfunc`, `ptrtoerror`, `errorsastypeshadow`, `writestring` and `maprange` live in `gopls/internal/analysis`, which other modules cannot import. The code is under the BSD-3 license.

### gopls MCP server

- Status: "experimental" (go.dev/gopls/features/mcp). Shipped in gopls v0.20.0 (Jul 2025). v0.21.0 added `go_rename_symbol` and vulncheck.
- Modes: `gopls mcp` (detached, stdio, saved files only) or `gopls serve -mcp.listen=localhost:8092` (attached, SSE, shares the editor's unsaved state).
- Tools on x/tools master: `go_workspace`, `go_search`, `go_file_context`, `go_package_api`, `go_symbol_references`, `go_references`, `go_diagnostics`, `go_file_diagnostics`, `go_file_metadata`, `go_rename_symbol`, `go_vulncheck`, `go_context`.
- Instructions: `gopls mcp -instructions` prints a workflow. It is not auto-published. Read: `go_workspace`, then `go_search`, then `go_file_context` after every first read. Edit: `go_symbol_references` before changing a symbol, `go_diagnostics` after every edit, `go_vulncheck` after go.mod changes, then run tests for the changed packages only.
- Claude Code setup (official doc): `claude mcp add gopls -- gopls mcp`. Separately, Claude Code ships an official `gopls-lsp` plugin (`/plugin install gopls-lsp@claude-plugins-official`). It returns diagnostics after each edit and adds a read-only LSP tool (code.claude.com/docs/en/plugins/code-intelligence). Plugin language servers do not start in cloud sessions.
- Security (official doc): gopls reads files, runs `go` (which may reach proxy.golang.org), writes caches, and uploads telemetry only after opt-in. It does not make arbitrary network calls.
- The MCP server is built on `modelcontextprotocol/go-sdk`, the official Go MCP SDK. The Go team maintains it with Anthropic (Go blog "Go's Sweet 16"). v1.8.0 shipped 2026-09-14.

### Testing toolchain

| Feature | Since | Notes |
| --- | --- | --- |
| `go test -race` | long-standing | — |
| `-shuffle=on`, `-count=1` | 1.17 / long-standing | Detect order dependence and cached passes |
| `-cover`, `-coverpkg`, `go build -cover` + `GOCOVERDIR` | 1.20 for binaries | Integration coverage for `cmd/` binaries |
| Native fuzzing `go test -fuzz` | 1.18 | go.dev/doc/security/fuzz |
| `testing/synctest` (`Test`, `Wait`; `Sleep` added 1.27) | GA 1.25 | Time and concurrency tests; replaces fake-clock libraries |
| `httptest.NewTestServer` (in-memory network for synctest) | 1.27 | — |
| `T.Context()` | 1.24 | Replaces hand-built cancel contexts (`testingcontext` fixer) |
| `B.Loop()` | 1.24; 1.26 stopped it blocking inlining | — |
| `T.Attr`, `T.Output` | 1.25 | — |
| `T.ArtifactDir` + `go test -artifacts` | 1.26 | — |
| `testing/cryptotest.SetGlobalRandom` | 1.26 | Deterministic crypto tests; `tls.Config.Rand` deprecated in 1.27 |
| `go test -json` build events (1.24), `OutputType` (1.27) | 1.24 / 1.27 | Used by gotestsum and CI annotations |
| `goroutineleak` pprof profile | GA 1.27 | Reports only goroutines blocked on unreachable primitives; complements `uber-go/goleak`, does not replace it |
| `runtime/trace.FlightRecorder` | 1.25 | Incident capture |

### PGO

`default.pgo` in the main package directory is picked up automatically (`-pgo=auto`, default since 1.21). The guide cites 2–14% CPU gains (go.dev/doc/pgo).

### `GOEXPERIMENT` and `GODEBUG` settings relevant to safety (Go 1.27)

Flags compiled into 1.27 (`internal/goexperiment/flags.go`): StaticLockRanking, RegabiWrappers, RegabiArgs, HeapMinimum512KiB, Arenas, CgoCheck2, LoopVar, NewInliner, Dwarf5, JSONv2, GreenTeaGC, RandomizedHeapBase64, RuntimeFreegc, SizeSpecializedMalloc, SIMD, RuntimeSecret, MapSplitGroup.

| Setting | State in 1.27 |
| --- | --- |
| `jsonv2` | On by default. `GOEXPERIMENT=nojsonv2` restores v1; the opt-out "is expected to be removed" |
| `randomizedheapbase64` | On by default since 1.26 (heap ASLR); opt-out `norandomizedheapbase64` |
| `greenteagc` | Default since 1.26. Go 1.27.4 still has the `GreenTeaGC` experiment flag (`src/internal/goexperiment/flags.go`), on by default |
| `runtimesecret` (`runtime/secret.Do`) | Still experimental; `go doc runtime/secret` finds no files without it |
| `cgocheck2` | Opt-in strict cgo pointer checks |
| `arenas` | Experimental, unsupported |
| `simd` | Experimental API |
| `GODEBUG=fips140=on/only`, `GOFIPS140` | FIPS 140-3 module, 1.24+ |
| Removed in 1.27: `asynctimerchan`, `gotypesalias`, `tlsunsafeekm`, `tlsrsakex`, `tls10server`, `tls3des`, `x509keypairleaf` | Accepted only at their final default |

### Module hygiene and pinning

| Practice | Command or directive | Since | Notes |
| --- | --- | --- | --- |
| Untidy go.mod check | `go mod tidy -diff` (non-zero exit on a diff) | 1.23 | — |
| Module cache verification | `go mod verify` | long-standing | — |
| Tidy merges duplicate require blocks | automatic at `go 1.27` | 1.27 | — |
| Language version pin | `go 1.27.x` in go.mod; `go mod init` writes the previous minor since 1.26 | 1.21 | — |
| Toolchain pin | `toolchain go1.27.3` plus `GOTOOLCHAIN=auto` (default). Since 1.25 the go command no longer writes `toolchain` lines when it bumps `go` | 1.21 | — |
| Go tool pins | `tool` directive; `go get -tool pkg@vX`; `go tool name`; `go get tool` upgrades all | 1.24 | Tool deps share the main module graph. golangci-lint's install page: "When using the 'tools pattern' or tool command/directives, the dependencies of a tool can modify the dependencies of another tool or your project." |
| Separate tool module | `go tool -modfile=tools/go.mod …` | 1.24 | — |
| Directories excluded from `./...` | `ignore` directive | 1.25 | — |
| Private modules | `GOPRIVATE`; `GOAUTH` | 1.24 for GOAUTH | — |
| Binary inspection | `go version -m [-json]` (json since 1.25); `govulncheck -mode=binary` | 1.25 | — |
| Docs at an exact version | `go doc pkg@v1.2.3`, `go doc -ex` | 1.27 | — |
| Telemetry | `go telemetry local` is the default; `on` uploads | 1.23 | — |

## golang.org/x packages and commands

The Go team maintains every x repo, and issues go to golang/go. The Go 1 compatibility promise does not cover them: "sub-repositories … may be developed under looser compatibility requirements" (go.dev/doc/go1compat). All are v0 modules except x/vuln. x/exp says: "Packages here are experimental and unreliable… may be modified arbitrarily or even disappear altogether."

| Module | Latest tag (date) | Purpose | Notes |
| --- | --- | --- | --- |
| x/tools | v0.52.0 (2026-10-10); gopls/v0.24.0 (2026-10-14) | `go/analysis` framework and passes, `cmd/deadcode`, `cmd/stringer`, `cmd/bisect`, `cmd/stress`, `cmd/goimports`, `cmd/gonew`, `cmd/callgraph`, `cmd/eg`, gopls | — |
| x/vuln | v1.9.0 tag (2026-10-11). The GitHub "latest release" (v1.1.4, 2025-01) is older. | `govulncheck`: reachability-based vulnerability scan for source and binaries | — |
| x/sync | v0.24.0 (2026-09-23) | `errgroup` (`Go`, `TryGo`, `SetLimit`; does not recover panics), `semaphore`, `singleflight`; `syncmap` is obsolete | `WaitGroup.Go` covers the no-error case |
| x/time | v0.16.0 (2026-08-19) | `rate.Limiter` token bucket | Limits per process |
| x/crypto | v0.58.0 (2026-10-09) | bcrypt, argon2, scrypt, chacha20poly1305, ssh, acme/autocert. `sha3`, `hkdf` and `pbkdf2` now forward to std. | `crypto/sha3`, `crypto/hkdf` and `crypto/pbkdf2` are in std since 1.24 |
| x/net | v0.62.0 (2026-10-27) | idna, publicsuffix, netutil, http2 extras, html, websocket, quic | — |
| x/text | v0.43.0 (2026-10-09) | `currency` (ISO 4217 units and rounding), `language`, `message`, `unicode/norm`, `cases` | — |
| x/oauth2 | v0.37.0 (2026-08-25) | OAuth2 client and token sources | — |
| x/sys | v0.49.0 (2026-10-06) | OS syscalls (`unix`, `windows`, `cpu`) | — |
| x/mod | v0.42.0 (2026-10-09) | `semver`, `modfile`, `module`, `zip` | — |
| x/exp | no tags; HEAD 2026-10-14 | Still holds `apidiff`, `cmd/gorelease`, `cmd/modgraphviz`, `cmd/txtar`, `event`, `jsonrpc2`, `stats`, `trace`, `shiny`. `slices`, `maps`, `slog` and `constraints` were promoted; `rand` is deprecated in favor of math/rand/v2. | golangci `exptostd` flags it |
| x/telemetry | no tags; HEAD 2026-10-21 | Backs `go telemetry` and gopls telemetry | — |
| x/perf | no tags; HEAD 2026-10-09 | `cmd/benchstat` (statistical benchmark comparison) | — |
| x/term, x/image | v0.47.0 | Terminal and image helpers | — |

## Standard-library additions (Go 1.21 to 1.27)

Versions are checked against `$GOROOT/api/go1.N.txt` in Go 1.27.3.

| Feature | Go | Replaces | Related check |
| --- | --- | --- | --- |
| `log/slog` (+`NewMultiHandler` 1.26, `GroupAttrs` 1.25) | 1.21 | zap, zerolog, logrus | vet `slog`; golangci `sloglint`; depguard |
| `min`, `max`, `clear` builtins | 1.21 | hand-written helpers | `minmax` fixer |
| `slices`, `maps`, `cmp` (+`cmp.Or`, `slices.Concat` 1.22; iterators 1.23) | 1.21–1.23 | samber/lo, x/exp/slices, x/exp/maps | modernizers; depguard |
| `sync.OnceFunc`, `OnceValue`, `OnceValues` | 1.21 | `sync.Once` + package globals | — |
| `context.AfterFunc`, `WithoutCancel`, `WithDeadlineCause` | 1.21 | goroutine-based watchers | — |
| `errors.Join` | 1.20 | hashicorp/go-multierror, uber/multierr | depguard |
| `errors.AsType[E]` | 1.26 | `errors.As` with a pointer var | `errorsastype` fixer |
| `%w` wrapping; 1.27 vet flags `%w` on a pointer-to-error type | 1.13 / 1.27 | pkg/errors | golangci `errorlint`, `wrapcheck` |
| Per-iteration loop vars; range over int | 1.22 | `x := x`, 3-clause loops | `forvar`, `rangeint`; golangci `copyloopvar`, `intrange` |
| `net/http` ServeMux methods and wildcards (`PathValue`) | 1.22 | chi, gorilla/mux, gin, echo routing | depguard |
| `http.CrossOriginProtection` (CSRF) | 1.25 | gorilla/csrf | — |
| `math/rand/v2` (+`Rand.N` generic method 1.27) | 1.22 | `math/rand` | depguard |
| `crypto/rand.Text`; `crypto/rand.Read` never fails | 1.24 | custom token generators | forbidigo |
| `database/sql.Null[T]` | 1.22 | sql.NullString and friends | — |
| Iterators: `iter.Seq`, `range func`, `strings.SplitSeq`, `maps.Keys`, `slices.Collect/Sorted` | 1.23–1.24 | callback APIs | `stringsseq`, `stditerators`, gopls `yield` |
| `unique` (interning) | 1.23 | string-interning libraries | — |
| `weak` pointers; `runtime.AddCleanup` | 1.24 | `runtime.SetFinalizer` | forbidigo |
| `os.Root` / `OpenRoot` (traversal-resistant; more methods in 1.25) | 1.24 | `filepath.Clean` checks | — |
| `encoding/json` `omitzero` | 1.24 | `omitempty` on structs and `time.Time` | `omitzero` fixer (changes JSON output) |
| `encoding/json/v2` + `jsontext` (GA; rejects invalid UTF-8 and duplicate names; `RejectUnknownMembers`) | **1.27** | goccy/go-json, json-iterator, segmentio/encoding | depguard |
| `testing.T.Context`, `B.Loop`, `T.Chdir` | 1.24 | manual setup | fixers |
| `testing/synctest` | 1.25 | benbjohnson/clock, jonboulle/clockwork, fake-clock injection | — |
| `sync.WaitGroup.Go` | 1.25 | `Add`/`Done` pairs | `waitgroupgo` fixer; vet `waitgroup` |
| Container-aware `GOMAXPROCS` | 1.25 | uber-go/automaxprocs | depguard |
| `reflect.TypeFor` (1.22), `reflect.TypeAssert` (1.25) | 1.22/1.25 | `TypeOf((*T)(nil)).Elem()` | fixers |
| `new(expr)` | 1.26 | `ptr(x)` helpers, `proto.Int64` | `newexpr` fixer |
| Generic methods; field-selector keys in struct literals; wider type inference | **1.27** | free generic funcs, nested literals | `embedlit` fixer |
| `uuid` package (`New` = v4, `NewV7`, `Parse`, `MustParse`, `Nil`, `Max`) | **1.27** | google/uuid, gofrs/uuid, oklog/ulid | depguard |
| `math/big.Int.Divide(x, y, r, mode)`; accepts only `Trunc`, `Floor`, `Round` (half-to-even) and `Ceil` | **1.27** | hand-rolled rounding on int64 | — |
| `strings.CutLast`, `bytes.CutLast` | 1.27 | `LastIndex` + slicing | — |
| `crypto/hkdf`, `crypto/pbkdf2`, `crypto/sha3`, `crypto/mlkem` (1.24), `crypto/hpke` (1.26), `crypto/mldsa` (1.27) | 1.24–1.27 | x/crypto equivalents | depguard |
| `net/http` 1.27: Response.Body auto-drains on Close; `Server.MaxHeaderValueCount` | 1.27 | manual `io.Copy(io.Discard)` | golangci `bodyclose` |
| `httputil.ReverseProxy.Director` deprecated (security) | 1.26 | replaced by `Rewrite` | staticcheck SA1019 / gopls `deprecated` |

No stdlib replacement exists for decimals, a router-agnostic middleware chain, retries/backoff, circuit breakers, Postgres drivers, Kafka, Redis, or tracing exporters.

## CLI tools

Latest releases from `gh api repos/<o>/<r>/releases/latest` (tags where no release exists), checked 2026-11-03.

| Tool | Latest (date) | Activity | Catches / does | Overlap with golangci-lint |
| --- | --- | --- | --- | --- |
| golangci-lint | v2.15.0 (2026-10-16) | Yes | Runs 115 linters and 6 formatters. Default set: errcheck, govet, ineffassign, staticcheck, unused. Bundles staticcheck v0.8.2, gosec v2.29.0, gofumpt v0.12.0, gci v0.13.7, revive v1.17.1, go-critic v0.15.0, errcheck v1.30.0, x/tools v0.52.0. Custom linters via `golangci-lint custom` and `.custom-gcl.yml` (module plugins). Docs recommend binary installs, not `go install` or `tool` directives. | n/a |
| staticcheck | 2026.2.2 / v0.8.2 (2026-10-12) | Yes (Dominik Honnef) | SA bugs, S1 simplifications, ST style, QF quick fixes | Fully inside golangci-lint (`staticcheck`, `unused`); gopls also embeds it |
| gofumpt | v0.12.0 (2026-09-07) | Yes | Stricter gofmt | golangci formatter |
| gci / goimports | gci v0.14.0 (2026-02-28); goimports in x/tools | Yes | Import grouping | golangci formatters |
| golines | v0.13.0 (2025-08-21) | Slow | Wraps long lines | golangci formatter |
| govulncheck | x/vuln v1.9.0 (2026-10-11); `golang/govulncheck-action` v1.1.0 | Yes (Go team) | Reachable CVEs in deps and stdlib | none; gopls MCP `go_vulncheck` |
| gosec | v2.30.0 (2026-10-23) | Yes | G1xx–G7xx. G115 integer-overflow conversion (SSA; type conversions only, never `+`, `-` or `*`, as of v2.29.0), G7xx taint rules (SQLi, SSRF, path traversal, open redirect) | Inside golangci (v2.29.0 bundled) |
| nilaway | no releases or tags; last commit 2026-09-18 | Active, "false positives and breaking changes can happen" | Interprocedural nil-panic analysis | Not in golangci; needs a custom build (module plugin) |
| deadcode | x/tools v0.52.0 | Yes (Go team) | Unreachable functions from `main` (whole program, RTA) | gopls `unusedfunc` (package-local); golangci `unused` |
| stringer | x/tools | Yes | Enum `String()` generation | n/a |
| gotestsum | v1.13.0 (2025-09-11) | Slow but alive (pushed 2026-04-15) | Readable test output, JUnit, reruns | n/a |
| benchstat | x/perf (HEAD 2026-10-09) | Yes (Go team) | Statistical benchmark diffs | n/a |
| gremlins | v0.6.0 (2025-12-06) | Small (456 stars) | Mutation testing | n/a |
| avito-tech/go-mutesting | v2.3.1 (2025-12-26) | Small (283 stars); zimmski original dead since 2021 | Mutation testing | n/a |
| semgrep | v1.183.0 (2026-10-29), LGPL-2.1 engine | Yes | Pattern rules. semgrep-rules uses a non-OSI license (GitHub reports NOASSERTION). dgryski/semgrep-go is MIT, last push 2024-11. | Overlaps gocritic/ruleguard and forbidigo |
| ast-grep | 0.51.1 (2026-11-02) | Yes | Tree-sitter structural search and rewrite | Not type-aware |
| ruleguard | v0.4.5 (2025-09-25) | Slow | Typed pattern rules in Go DSL | Runs inside golangci via `gocritic` `ruleguard` |
| buf | v1.75.0 (2026-10-22) | Yes | Proto lint, breaking-change detection, codegen | n/a |
| sqlc | v1.31.1 (2026-04-22) | Yes (592 open issues) | SQL to typed Go; `sqlc vet` with CEL rules | n/a |
| oapi-codegen | v2.8.2 (2026-10-31) | Yes | OpenAPI 3 to net/http server and client | n/a |
| mockery / uber-go/mock / moq / counterfeiter | v3.9.0 (2026-10-28) / v0.6.0 (2025-08-18) / v0.8.1 / v6.14.0 | Yes; golang/mock archived (last release 2021), uber-go/mock is its maintained fork | Mock generation | n/a |
| go-licenses | v2.0.1 (2025-09-08) | Slow (Google) | Dependency license report and check | n/a |
| goreleaser | v2.19.0 (2026-10-22) | Yes | Release packaging | n/a |
| ko | v0.19.1 (2026-06-29) | Yes | Dockerfile-free Go images | n/a |
| testcontainers-go | v0.44.0 (2026-08-07) | Yes | Real Postgres, Kafka and Redis in tests | n/a |
| Task / Make | task v3.54.0 (2026-10-01) | Yes | Task runner | n/a |
| capslock (Google) | v0.3.4 tag (2026-10-14) | Yes | Capability analysis: which deps reach network, exec, unsafe | none |
| osv-scanner | v2.7.0 (2026-10-12) | Yes (Google) | Lockfile CVE scan, no reachability | Overlaps govulncheck, which adds reachability |
| gitleaks | v8.30.1 (2026-03-21) | Yes | Secret scanning | n/a |
| actionlint | v1.7.12 (2026-03-30) | Yes | GitHub Actions lint | n/a |

golangci-lint v2.15 `govet` accepts: appends, asmdecl, assign, atomic, atomicalign, bools, buildtag, cgocall, composites, copylocks, deepequalerrors, defers, directive, errorsas, fieldalignment, findcall, framepointer, hostport, httpmux, httpresponse, ifaceassert, inline, loopclosure, lostcancel, nilfunc, nilness, printf, reflectvaluecompare, shadow, shift, sigchanyzer, slog, sortslice, stdmethods, stdversion, stringintconv, structtag, testinggoroutine, tests, timeformat, unmarshal, unreachable, unsafeptr, unusedresult, unusedwrite, waitgroup. Missing: `scannererr`, `sqlrowserr`.

golangci-lint v2.15 `modernize` accepts: any, atomictypes, embedlit, errorsastype, forvar, importcomment, mapsloop, minmax, newexpr, omitzero, plusbuild, rangeint, reflecttypeassert, reflecttypefor, slicesbackward, slicesclip, slicescontains, slicessort, stditerators, stringscut, stringscutprefix, stringsseq, stringsbuilder, testingcontext, unsafefuncs, waitgroupgo.

## Agent skills, MCP and guidance for Go

### Go team position

- "Using go fix to modernize Go code" (Alan Donovan, 2026-02-17): in December 2024 the team saw LLM tools emit dated Go. The tools "often refused to use the newer ways even when directed… In some cases… the model would deny that it existed." The post's stated aim is modernizing the open-source corpus that future models train on. The proposal review group "now considers whether [each change] should be accompanied by a modernizer." The post names gopls' MCP server as a way to give agents "more robust guardrails". HN thread: 432 points, 83 comments (item 47049479).
- "//go:fix inline and the source-level inliner" (2026-03-10): annotating deprecated wrappers lets `go fix` migrate callers.
- "Introducing the pkg.go.dev API" (2026-05-21): GET-only `/v1beta` endpoints (package, module, versions, symbols, imported-by, vulns, search) and an OpenAPI spec. The post cites "the rise of AI-assisted coding". `pkgsite-cli` lives in an `internal` path and may change.
- "Go's Sweet 16" (2025-11-14): the official MCP Go SDK v1.0.0 was built "in collaboration with Anthropic" and "underpins the new MCP functionality in gopls"; the team is working on "deeper support for AI coding assistants".
- 2025 Go Developer Survey (2026-01-21): 53% use AI tools daily, with "middling" satisfaction due to quality concerns. 17% use agents as their primary mode; 40% try agentic modes occasionally.
- Go 1.27 `go doc pkg@version` and `go doc -ex` let an agent read the exact docs and examples for a pinned version, offline.

### Skills and plugins (checked with `gh api`, 2026-11-03)

| Repo | Stars | Last push | License | What it is |
| --- | --- | --- | --- | --- |
| JetBrains/go-modern-guidelines | 3,937 | 2026-10-15 | Apache-2.0 | Official JetBrains plugin with a `use-modern-go` skill for Claude Code, Codex, Cursor and Junie. Reads the go.mod version and runs a CLI (`list`, `explain`) that returns version-gated idioms through Go 1.27. On first use it runs `go install …@v0.1.1` into `~/.cache`. JetBrains blog posts 2026-02-20 and 2026-08-24. |
| samber/cc-skills-golang | 3,773 | 2026-11-01 | MIT | 46 skills: lint, modernize, safety, security, testing, concurrency, database, gopls, observability, pkg.go.dev. Also 9 skills for samber libraries (lo, do, mo, oops, ro, hot, slog). `golang-safety` and `golang-concurrency` cross-link to other samber skills and `samber/ro`. |
| cxuu/golang-skills | 189 | 2026-06-20 | Apache-2.0 | 20 skills distilled from the Google and Uber guides, Effective Go and CodeReviewComments, with scripts and references |
| Djarvur/go-ultimate | 31 | 2026-11-01 | MIT | Opinionated all-in-one Go skill |
| HoangNguyen0403/agent-skills-standard | 582 | 2026-11-03 | — | Multi-language skills, Go included |
| Claude Code `gopls-lsp` plugin | official | — | — | Diagnostics after each edit plus a read-only LSP tool |
| Third-party gopls MCP wrappers (hloiseau/mcp-gopls 105 stars, xieyuschen/gopls-mcp 60) | — | — | — | Pre-date or duplicate `gopls mcp` |

### Discussion sources

- HN: "Using go fix to modernize Go code" (432 points). Comments split between "LLM Go is average, mid-level code" and "modernizers help clear stale idioms that never leave model weights". HN "Skills for writing modern Go code" (2026-08-28, 2 points) links to JetBrains go-modern-guidelines. A commenter there notes the analysis framework would suit LLMs better than prose.
- Reddit r/golang and X are not covered.

## Best-practice documents

| Doc | Status | Guidance and the lint rule that covers it |
| --- | --- | --- |
| Effective Go (go.dev/doc/effective_go) | Self-described "written for Go's release in 2009 and is not actively updated"; no generics or modules | Naming (MixedCaps, short receivers), `errors` returned last, no getters with a `Get` prefix. revive `var-naming`, `receiver-naming`, `error-return`. |
| Go Code Review Comments (go.dev/wiki/CodeReviewComments) | Living wiki | Error strings lowercase without punctuation (revive `error-strings`); `ctx` first param (`context-as-argument`); no `context.Context` in structs (`containedctx`); no `panic` for errors; initialisms (`ID`, `URL`). |
| Go Test Comments (go.dev/wiki/TestComments) | Living wiki | "Avoid the use of 'assert' libraries"; use `cmp.Diff` with got/want messages. |
| Google Go Style Guide (guide, decisions, best practices) | Guide is normative and canonical; Decisions normative; Best Practices advisory; repo `go/` last commit 2026-11-03 | Guide: clarity first. Decisions: `cmp.Diff`, "got X, want Y", no `Must` outside init, avoid `init`. Best practices: error wrapping with `%w` at boundaries, leave concurrency to the caller. |
| Uber Go Style Guide (github.com/uber-go/guide) | 17,754 stars; last commit 2026-04-15 | Verify interface compliance (`var _ I = (*T)(nil)`); start enums at 1 (`iota + 1`); use `time.Duration`/`time.Time`, never ints; no mutable globals (`gochecknoglobals`); handle type-assertion failures (`errcheck check-type-assertions`, `forcetypeassert`); no fire-and-forget goroutines. |
| Go Proverbs (go-proverbs.github.io) | Static | Cultural, not lint rules: "A little copying is better than a little dependency"; "Errors are values"; "Don't panic"; "interface{} says nothing" (related: `iface`, `ireturn`). |
| Go Wiki: Common Mistakes | Short; mostly loop-variable capture, fixed in 1.22 | Covered by Go 1.22 semantics and `forvar`/`copyloopvar` |
| 100 Go Mistakes (Teiva Harsanyi, 100go.co) | 101 mistakes; repo last commit 2026-04-21 | Shadowing (govet `shadow`), init misuse (`gochecknoinits`), interface pollution (`iface`), `any` overuse, time.After leaks in loops, `defer` in loops, map/slice aliasing, string iteration bytes vs runes, float comparisons. |
| Dave Cheney, "Practical Go" (QCon China) | 2019 | Small interfaces at the consumer; "return early"; "eliminate error handling by eliminating errors"; avoid package-level state. Review guidance, not lint. |
| Go Security Best Practices (go.dev/doc/security/best-practices) | Official | Six rules: govulncheck in CI; keep Go and deps current; fuzz; `-race`; `go vet`; subscribe to golang-announce. |
| Go Module Layout (go.dev/doc/modules/layout) | Official | `cmd/` for binaries; `internal/` for everything not meant for import. |

## Package ecosystem

Data from GraphQL and REST `gh api` on 2026-11-03. "Deps" means direct/indirect `require` lines in the library's root go.mod (the module graph, not what a binary links). x repos have GitHub issues disabled; their issues live in golang/go (9,286 open).

### golang.org/x (compat guarantee: looser than std; v0)

| Package | Latest | Notes |
| --- | --- | --- |
| x/sync/errgroup | v0.24.0 (2026-09-23) | Fan-out that returns errors; `WaitGroup.Go` covers the no-error case |
| x/sync/singleflight | same | Cache-stampede protection |
| x/sync/semaphore | same | Weighted limits; `errgroup.SetLimit` covers simple caps |
| x/time/rate | v0.16.0 (2026-08-19) | Token bucket; limits per process |
| x/crypto | v0.58.0 (2026-10-09) | sha3, hkdf and pbkdf2 forward to `crypto/*`; 100 open PRs |
| x/net | v0.62.0 (2026-10-27) | — |
| x/text | v0.43.0 (2026-10-09) | `currency` for ISO 4217 scales |
| x/oauth2 | v0.37.0 (2026-08-25) | 36 open issues (enabled on this repo) |
| x/sys | v0.49.0 (2026-10-06) | — |
| x/tools | v0.52.0 (2026-10-10) | — |
| x/exp | untagged | — |

### HTTP and RPC

| Package | Maintainer | Latest | Issues / PRs | Deps | Notes |
| --- | --- | --- | --- | --- | --- |
| net/http ServeMux (std) | Go team | 1.27 | — | 0 | — |
| go-chi/chi v5 | go-chi org | v5.5.0 (2026-10-14) | 51 / 93 | 0/0 | Standard handler signature; no dependencies. ServeMux has had methods and wildcards since 1.22. |
| gin-gonic/gin | community | v1.12.0 (2026-02-28) | 607 / 215 | 15/17 | Non-std handler signature |
| labstack/echo | LabStack | v5.4.4 (2026-10-30) | 11 / 64 | 3/4 | Non-std handler signature |
| gofiber/fiber | community | v3.6.1 (2026-10-14) | 16 / 8 | 14/6 | fasthttp, not `net/http` compatible |
| connectrpc/connect-go | connectrpc org | v2.0.2 (2026-10-21) | 8 / 3 | 2/0 | Serves Connect, gRPC and gRPC-Web on `net/http`; pairs with buf |
| grpc/grpc-go | gRPC project | v1.85.0 (2026-10-27) | 129 / 63 | 23/11 | — |

### Database

| Package | Maintainer | Latest | Issues / PRs | Deps | Notes |
| --- | --- | --- | --- | --- | --- |
| jackc/pgx v5 | Jack Christensen (single maintainer) | v5.12.0 tag (2026-10-31) | 186 / 37 | 6/5 | Pool: `pgxpool`. Helpers `BeginFunc`/`BeginTxFunc` and `CollectRows`/`ForEachRow` |
| sqlc-dev/sqlc | sqlc org | v1.31.1 (2026-04-22) | 592 / 119 | tool | Generated code imports only pgx and checks `rows.Err()` |
| pressly/goose v3 | Pressly | v3.29.0 (2026-10-11) | 95 / 51 | 20/74 (drivers) | Root `go.mod` requires modules including ClickHouse, MSSQL, YDB, moby and libsql |
| golang-migrate/migrate | community | v4.20.1 (2026-09-09) | 317 / 185 | 38/169 | — |
| jmoiron/sqlx | single maintainer | v1.4.0 (2024-04-23); last push 2024-08 | 317 / 80 | 3/0 | — |
| go-gorm/gorm | Jinzhu | v1.31.2 (2026-06-25) | 457 / 99 | 3/2 | ORM |
| ent/ent | ent org | v0.14.6 (2026-03-23) | 502 / 132 | 16/33 | Code-generating ORM |
| Masterminds/squirrel | Masterminds | v1.5.4 (2023-03-17); last push 2024-04 | 69 / 33 | 2/3 | — |

### Testing

| Package | Maintainer | Latest | Issues / PRs | Deps | Notes |
| --- | --- | --- | --- | --- | --- |
| std `testing` + google/go-cmp | Google | v0.7.0 (2025-02-21) | 44 / 21 | 0/0 | Go TestComments wiki and Google style both say to use `cmp.Diff` |
| stretchr/testify | stretchr | v1.12.1 (2026-08-19) | 231 / 176 | 2/0 | Used by 272 of the 431 readable open-source repos surveyed. `testify/suite` cannot run tests in parallel (issues #187 and #1109 are open). |
| testcontainers/testcontainers-go | testcontainers org | v0.44.0 (2026-08-07) | 126 / 76 | 16/33 | — |
| uber-go/mock | Uber | v0.6.0 (2025-08-18) | 68 / 56 | 3/5 | Maintained fork of golang/mock |
| golang/mock | archived | v1.6.0 (2021-06-11) | — | — | Archived; uber-go/mock is its maintained fork |
| vektra/mockery, matryer/moq, counterfeiter | community | v3.9.0 / v0.8.1 / v6.14.0 | — | tools | — |
| onsi/ginkgo (+gomega) | Onsi Fakhouri | v2.34.0 (2026-11-02) | 96 / 32 | 10/18 | BDD DSL |
| uber-go/goleak | Uber | v1.3.0 (2023-10-24); push 2026-09-15 | 12 / 14 | 1/1 | `VerifyTestMain`. The Go 1.27 `goroutineleak` profile reports only goroutines blocked on unreachable primitives: it complements goleak, it does not replace it. |

### Config, IDs, auth, utilities, money

| Package | Maintainer | Latest | Issues / PRs | Deps | Notes |
| --- | --- | --- | --- | --- | --- |
| caarlos0/env v11 | Carlos Becker | v11.4.2 (2026-11-03) | 17 / 26 | 0/0 | Reflection plus struct tags |
| spf13/viper | spf13 org | v1.21.0 (2025-09-08); last push 2026-01-12 | 8 / 157 | 10/7 | Global state |
| go-playground/validator v10 | Dean Karn | v10.30.6 (2026-11-02) | 241 / 103 | 7/1 | — |
| google/uuid | Google | v1.6.0 (2024-01-23); last push 2024-11 | 31 / 41 | 0 | Std counterpart: `uuid` (1.27) |
| gofrs/uuid, oklog/ulid | community | v5.5.1 / v2.1.2 | — | 0–1 | Std counterpart for sortable IDs: `uuid.NewV7()` (1.27) |
| golang-jwt/jwt v5 | golang-jwt org | v5.3.1 (2026-01-28) | 30 / 22 | 0/0 | — |
| go-jose/go-jose v4, lestrrat-go/jwx | community | v4.1.8 (2026-11-02) / v4.6.0 (2026-10-23) | 39/22, 1/4 | 0/0, 3/4 | JWE and JWKS parsing |
| samber/lo | Samuel Berthe | v1.53.0 (2026-03-02) | 125 / 140 | 4/1 | Overlaps std `slices`, `maps`, `cmp`, `iter` |
| shopspring/decimal | Shopspring | v1.6.0 (2026-10-18) | 35 / 18 | 0/0 | Package-level settings: `DivisionPrecision = 16` and `MarshalJSONWithoutQuotes`. Other gotchas: `Div` without rounding, `NewFromFloat`, `Float64`. |
| cockroachdb/apd v3 | Cockroach Labs | v3.2.3 (2026-03-23) | 10 / 8 | 1/0 | Explicit Context, condition flags, no panics |
| govalues/decimal | single maintainer | v0.1.36 (2025-01-18); no push since | 5 / 3 | 0 | — |
| Rhymond/go-money | single maintainer | v1.0.15 (2025-04-30) | 15 / 17 | 0 | Exposes `NewFromFloat` |

### Infra and observability

| Package | Maintainer | Latest | Issues / PRs | Deps | Notes |
| --- | --- | --- | --- | --- | --- |
| twmb/franz-go | Travis Bischel (primary maintainer) | v1.22.2 tag (2026-10-13) | 8 / 15 | 3/0 | — |
| IBM/sarama | IBM | v1.61.1 (2026-09-27) | 18 / 52 | 12/6 | — |
| segmentio/kafka-go | Segment | v0.4.51 (2026-04-23); no push since | 183 / 92 | 5/6 | — |
| confluentinc/confluent-kafka-go v2 | Confluent | v2.16.1 (2026-10-27) | 203 / 75 | 30/66 | cgo (librdkafka) |
| redis/go-redis v9 | Redis Inc. | v9.23.0 (2026-10-05) | 43 / 50 | 6/1 | README lists support for Redis CE 8.0 to 8.10 and says other versions are "not officially supported"; it does not name Valkey |
| valkey-io/valkey-go | Valkey (LF) | v1.0.79 (2026-10-15) | 4 / 11 | 2/4 | The Valkey project's own Go client; pure Go; dd-trace-go ships a tracer for it (`contrib/valkey-io/valkey-go`). GLIDE, the other official Valkey client, needs cgo. |
| nats-io/nats.go | NATS / Synadia | v1.55.0 (2026-10-23) | 91 / 30 | 3/2 | — |
| DataDog/dd-trace-go v2 | Datadog | v2.12.0 (2026-11-03) | 134 / 156 | 49/47 | Tracing and APM. DogStatsD metrics use `DataDog/datadog-go/v5`. |
| open-telemetry/opentelemetry-go | CNCF | v1.47.0 (2026-10-02) | 120 / 65 | 9/1 | dd-trace-go has OTel support |
| prometheus/client_golang | CNCF | v1.25.0 (2026-10-08) | 87 / 62 | 12/13 | — |
| aws/aws-sdk-go-v2 | AWS | release-2026-10-30 | 119 / 32 | per-service modules | `aws/aws-sdk-go` v1 is archived (last push 2025-07-31) |

### Logging and CLI

| Package | Maintainer | Latest | Issues / PRs | Deps |
| --- | --- | --- | --- | --- |
| log/slog (std) | Go team | 1.21+ | — | 0 |
| uber-go/zap | Uber | v1.28.0 (2026-04-28) | 124 / 79 | 4/0 |
| rs/zerolog | Olivier Poitrey | v1.35.1 tag (2026-04-20) | 113 / 56 | 4/2 |
| sirupsen/logrus | maintainers | v1.10.2 (2026-08-25); README says "maintenance mode" | 9 / 50 | 2/1 |
| flag (std) | Go team | — | — | 0 |
| spf13/cobra | spf13 org | v1.10.2 (2025-12-04) | 261 / 230 | 4/0 |
| urfave/cli v3 | urfave org | v3.14.0 (2026-10-02) | 15 / 19 | 1/1 |
| charmbracelet/bubbletea v2 | Charm | v2.1.1 (2026-10-28) | 125 / 151 | 8/9 |

## Official Go guidance next to widely used packages

The packages in the right column are described in the tables above.

| Topic | Official Go side | Widely used |
| --- | --- | --- |
| Router | ServeMux (1.22+) | gin, chi |
| Assertions | TestComments wiki: "Avoid the use of 'assert' libraries"; Google style: no assertion libraries | testify |
| Mocks | Google style favors fakes | gomock, mockery |
| Logging | slog | zap, zerolog |
| UUID | std `uuid` (1.27) | google/uuid |
| Redis client | none | go-redis |
| Decimal | none (`math/big`) | shopspring |
| Tool installs | `tool` directive (go 1.24+) | binary installs |

## Limits of public tooling

- `scannererr` and `sqlrowserr` are public x/tools passes, but golangci-lint v2.16 `govet` cannot enable them.
- `sqlrowserr` covers `database/sql` only, not `pgx.Rows`.
- `yield`, `recursiveiter`, `unusedfunc`, `ptrtoerror`, `errorsastypeshadow` and `writestring` are gopls-internal: they run only in gopls, and other modules cannot import them.
- staticcheck-in-`go fix` (golang/go#76918) and self-service analyzers (golang/go#59869) are both still open.
- nilaway has no releases and is not in golangci-lint.

## Paired CLI tools for Go, SQL, Protobuf, docs, debugging, and security (checked 2026-12-10)

| Tool | Repository | Latest (2026-12-10) | Distribution | Role |
| --- | --- | --- | --- | --- |
| `squawk` | https://github.com/sbdchd/squawk | `v2.75.0` | Direct GitHub release binaries (`linux-x64`, `linux-arm64`, `darwin-arm64`, `darwin-x64`); not in Homebrew core | PostgreSQL migration DDL/lock linter (Rust CST parser) |
| `buf` | https://github.com/bufbuild/buf | `v1.76.0` | GitHub releases + Homebrew (`buf`) | Protobuf lint, format, and breaking-change detection |
| `sqlc` | https://github.com/sqlc-dev/sqlc | `v1.31.1` | GitHub releases + Homebrew (`sqlc`) | Compile SQL to typed Go (`pgx/v5`) + `sqlc vet` query linting |
| `rumdl` | https://github.com/rvben/rumdl | `v0.4.1` | GitHub releases + Homebrew (`rumdl`) | Fast Rust Markdown linter and formatter |
| `delve` (`dlv`) | https://github.com/go-delve/delve | `v1.27.2` | Homebrew (`delve`) + `go install` | Go debugger (CLI and DAP) for breakpoint/runtime root-cause analysis |
| `osv-scanner` | https://github.com/google/osv-scanner | `v2.7.1` | GitHub releases + Homebrew (`osv-scanner`) | Multi-ecosystem SCA vulnerability scanner |
| `capslock` | https://github.com/google/capslock | `v0.3.4` | `go install` / source tag | Go transitive dependency capability analysis (`NETWORK`, `FILES`, `OPERATING_SYSTEM`, `ARBITRARY_EXECUTION`) |
| `opengrep` | https://github.com/opengrep/opengrep | `v2.1.0` | GitHub releases | LGPL-2.1 open-source fork of Semgrep (cross-file AST/taint SAST) |

## Sources

All fetched 2026-11-03 unless noted.

**Commands run:** `go version` (go1.27.3; re-checked on go1.27.5 on 2026-12-10), `go tool vet help`, `go tool fix help` plus per-analyzer help, `go help test|vet|fix|tool|mod tidy|mod verify`, `go doc uuid|errors.AsType|math/big.Int.Divide|math/rand/v2.Rand.N|sync.WaitGroup.Go|encoding/json/v2|testing/synctest|net/http/httptest.NewTestServer`, `$GOROOT/api/go1.*.txt`, `$GOROOT/src/internal/goexperiment/flags.go`, `gopls version|api-json|mcp -instructions` (v0.22.0), `golangci-lint version|linters --json|formatters` (2.15.0 and 2.16.0).

**Go release notes:** https://go.dev/doc/go1.21 · https://go.dev/doc/go1.22 · https://go.dev/doc/go1.23 · https://go.dev/doc/go1.24 · https://go.dev/doc/go1.25 · https://go.dev/doc/go1.26 · https://go.dev/doc/go1.27 · https://go.dev/doc/go1compat

**Go blog:** https://go.dev/blog/all · https://go.dev/blog/gofix (2026-02-17) · https://go.dev/blog/inliner (2026-03-10) · https://go.dev/blog/pkgsite-api (2026-05-21) · https://go.dev/blog/go1.27 (2026-08-19) · https://go.dev/blog/go1.26 · https://go.dev/blog/generic-methods · https://go.dev/blog/goroutine-leak-profiles (2026-09-02) · https://go.dev/blog/http-connection-reuse (2026-10-14) · https://go.dev/blog/interactive-refactoring (2026-10-16) · https://go.dev/blog/16years (2025-11-14) · https://go.dev/blog/survey2025 (2026-01-21) · https://go.dev/blog/jsonv2-exp · https://go.dev/blog/testing-time · https://go.dev/blog/deadcode · https://go.dev/blog/emudhra-incident

**Go docs:** https://go.dev/gopls/features/mcp · https://go.dev/gopls/release/v0.20.0 … v0.24.0 · https://go.dev/doc/security/best-practices · https://go.dev/doc/security/fuzz/ · https://go.dev/doc/tutorial/govulncheck · https://go.dev/doc/pgo · https://go.dev/doc/toolchain · https://go.dev/doc/modules/managing-dependencies · https://go.dev/doc/modules/layout · https://go.dev/doc/telemetry · https://go.dev/doc/effective_go · https://go.dev/wiki/CodeReviewComments · https://go.dev/wiki/TestComments · https://go.dev/wiki/CommonMistakes

**Style guides and books:** https://google.github.io/styleguide/go/ (+ /decisions, /best-practices) · https://github.com/uber-go/guide · https://go-proverbs.github.io/ · https://100go.co/ · https://dave.cheney.net/practical-go/presentations/qcon-china.html

**golangci-lint:** https://golangci-lint.run/docs/plugins/module-plugins/ · https://golangci-lint.run/docs/welcome/install/local/ · `jsonschema/golangci.jsonschema.json` and `go.mod` at tag v2.15.0 (via gh api)

**Agent tooling:** https://github.com/JetBrains/go-modern-guidelines (README, SKILL.md, run-tool.sh, VERSION) · https://blog.jetbrains.com/go/2026/08/24/help-ai-coding-agents-write-up-to-date-code-with-modern-golang-skills/ · https://blog.jetbrains.com/go/2026/02/20/write-modern-go-code-with-junie-and-claude-code/ · https://github.com/samber/cc-skills-golang · https://github.com/cxuu/golang-skills · https://code.claude.com/docs/en/plugins/code-intelligence · https://news.ycombinator.com/item?id=47049479 · https://news.ycombinator.com/item?id=49476502 · gopls MCP tool names from `golang/tools/gopls/internal/mcp/mcp.go` (master)

**GitHub metadata** (`gh api` GraphQL and REST, `git ls-remote --tags`): every repo in the CLI tools and Package ecosystem tables; golang/go issues #76918, #59869, #71859, #3939, #77273; x/tools `go/analysis/passes` and `gopls/internal/analysis` listings at master and v0.52.0; x/exp and x/crypto `//go:fix inline` markers; securego/gosec README and RULES.md; uber-go/nilaway README; shopspring/decimal `decimal.go`; cockroachdb/apd and Rhymond/go-money READMEs; sirupsen/logrus README; aws/aws-sdk-go archived flag.

**Not checked:** Reddit and X; the exact semgrep-rules license text; Uber guide adoption of Go 1.27 features; whether connect-go is formally a CNCF project.
