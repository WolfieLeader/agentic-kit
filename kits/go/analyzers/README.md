# Go kit analyzers (`kit-vet`)

Custom `go/analysis` passes and upstream `golang.org/x/tools` passes not yet wired into `golangci-lint`'s `govet`. They are part of the repository's one Go module.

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
| `boundedio` | custom | Unbounded reads of `http.Request.Body`, `io.ReadAll(resp.Body)`, and `*gzip.Reader` (decompression bombs). The fix it names: `http.MaxBytesReader` for request bodies, which fails past the limit; elsewhere read at most n+1 bytes and fail when more than n arrive, since `io.LimitReader` alone cuts the data with no error. |
| `httpclienttimeout` | custom | `http.Client{}` / `new(http.Client)` / zero-value `http.Client` with missing or zero `Timeout` (clients setting a custom `Transport` are allowed unless `Timeout: 0` is explicit). |
| `jsonduration` | custom | Exported `time.Duration` struct fields with a `json` tag missing `,format:`, in packages where a file imports `encoding/json/v2` (fails at run time there; `encoding/json` writes nanoseconds and is fine). |
| `jsonv2omitempty` | custom | `json:"...,omitempty"` on `bool`, numeric, or `time.Time` fields in files importing `encoding/json/v2` (does not omit zero values; suggests `omitzero`). |
| `mainrootctx` | custom | `context.Background()` / `context.TODO()` in `package main` outside `func main()` (closes `forbidigo`'s `main.go` allow-list loophole). |
| `pgxrowsaffected` | custom | Discarding `pgconn.CommandTag` or `sql.Result` (`_, err := ...`) on `UPDATE` SQL literals or `Update*` methods. Deletes are left out: a delete that matches no row is usually the wanted, idempotent result. |
| `secretequal` | custom | A secret compared with `==`, `!=`, `bytes.Equal` or `strings.EqualFold`, which stop at the first differing byte and leak timing (use `subtle.ConstantTimeCompare` or `hmac.Equal`). A secret is text or bytes in a name with a whole word `secret`, `token`, `password`, `passwd`, `signature`, `hmac` or `apikey` (words split at `_` and case changes: `apiToken`, `auth_token`, `APIKey`). Plurals (`formatTokens`, `maxTokens`), page cursors (`nextPageToken`, `NextToken`), labels (`secretName`, `tokenType`, `APIKeyID`), constants and test files are skipped. |
| `shutdown` | custom | `signal.Notify`/`NotifyContext` catching `SIGINT`/`os.Interrupt` when no call in the package's non-test files catches `SIGTERM`, `http.Server.Shutdown(context.Background()/TODO())`, and `http.Server.Close()` without `Shutdown`. |
| `slogsafe` | custom | Logging raw URL strings/queries (`r.URL.String()`, `r.URL.RawQuery`, `r.URL.Query()`, `r.RequestURI`), `net/http.Header`, or structs without `slog.LogValuer`/`error`/`fmt.Stringer`. |
| `testclock` | custom | Wall-clock sleep/ticker disguises in unit `*_test.go` (`<-time.After`, `time.Tick`, `time.NewTicker`) outside `testing/synctest` bubbles and integration/e2e tests (an `integration` or `e2e` build tag, file suffix, or folder in the import path). |
| `timeequal` | custom | `time.Time` compared with `!=` (closes `staticcheck QF1009`'s `==`-only blind spot). |
| `txscope` | custom | Calling an outer DB/pool/queries handle inside a transaction callback closure instead of the callback's transaction parameter. |

Every custom analyzer skips generated files (`ast.IsGenerated`).
