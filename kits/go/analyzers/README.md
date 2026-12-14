# Go kit analyzers (`kit-vet`)

Separate Go module holding custom `go/analysis` passes and upstream `golang.org/x/tools` passes not yet wired into `golangci-lint`'s `govet`. Living in its own `go.mod` keeps `golang.org/x/tools` out of consumer application dependency graphs.

## Install

```sh
# Pinned in the project's go.mod as a tool: `kit check` runs this one first
go get -tool github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet

# Or a standalone binary on PATH, which `kit check` runs when go.mod has none
go install github.com/WolfieLeader/agentic-kit/kits/go/analyzers/cmd/kit-vet@latest
```

`kit check` fails when it finds neither.

Run directly on any module:

```sh
kit-vet ./...
```

Disable a single analyzer when investigating:

```sh
kit-vet -slogsafe=false ./...
```

## Included analyzers (14)

| Analyzer | Source | What it catches |
| --- | --- | --- |
| `scannererr` | `golang.org/x/tools` | `bufio.Scanner` loop missing a final `sc.Err()` check. |
| `sqlrowserr` | `golang.org/x/tools` | `sql.Rows` loop missing a final `rows.Err()` check. |
| `boundedio` | custom | Unbounded reads of `http.Request.Body` (missing `http.MaxBytesReader`/`io.LimitReader`), `io.ReadAll(resp.Body)`, and `*gzip.Reader` (decompression bombs). |
| `httpclienttimeout` | custom | `http.Client{}` / `new(http.Client)` / zero-value `http.Client` with missing or zero `Timeout` (clients setting a custom `Transport` are allowed unless `Timeout: 0` is explicit). |
| `jsonduration` | custom | Exported `time.Duration` struct fields with a `json` tag missing `,format:` (fails at run time in Go 1.27 `encoding/json/v2`). |
| `jsonv2omitempty` | custom | `json:"...,omitempty"` on `bool`, numeric, or `time.Time` fields in files importing `encoding/json/v2` (does not omit zero values; suggests `omitzero`). |
| `mainrootctx` | custom | `context.Background()` / `context.TODO()` in `package main` outside `func main()` (closes `forbidigo`'s `main.go` allow-list loophole). |
| `pgxrowsaffected` | custom | Discarding `pgconn.CommandTag` or `sql.Result` (`_, err := ...`) on `UPDATE`/`DELETE` SQL literals or `Update*`/`Delete*`/`Remove*`/`Revoke*`/`Archive*` methods. |
| `secretequal` | custom | A secret compared with `==`, `!=`, `bytes.Equal` or `strings.EqualFold`, which stop at the first differing byte and leak timing (use `subtle.ConstantTimeCompare` or `hmac.Equal`). A secret is text or bytes in a name holding `secret`, `token`, `password`, `passwd`, `signature`, `hmac` or `apikey`; comparisons with constants and test files are skipped. |
| `shutdown` | custom | `signal.Notify`/`NotifyContext` catching `SIGINT`/`os.Interrupt` without `SIGTERM`, `http.Server.Shutdown(context.Background()/TODO())`, and `http.Server.Close()` without `Shutdown`. |
| `slogsafe` | custom | Logging raw URL strings/queries (`r.URL.String()`, `r.URL.RawQuery`, `r.URL.Query()`, `r.RequestURI`), `net/http.Header`, or structs without `slog.LogValuer`/`error`/`fmt.Stringer`. |
| `testclock` | custom | Wall-clock sleep/ticker disguises in unit `*_test.go` (`<-time.After`, `time.Tick`, `time.NewTicker`) outside `testing/synctest` bubbles and integration/e2e tests. |
| `timeequal` | custom | `time.Time` compared with `!=` (closes `staticcheck QF1009`'s `==`-only blind spot). |
| `txscope` | custom | Calling an outer DB/pool/queries handle inside a transaction callback closure instead of the callback's transaction parameter. |

Every custom analyzer skips generated files (`ast.IsGenerated`).
