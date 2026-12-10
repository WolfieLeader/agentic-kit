---
name: go-profile
description: Measure and diagnose Go CPU, memory, contention, and goroutine-leak issues with benchmarks, benchstat, and pprof. Use before any performance optimization or leak investigation.
---

# Go Profiling and Benchmarking

Never optimize on intuition. Establish a reproducible baseline, profile the bottleneck, change one thing, and verify statistically.

## Benchmarks (`testing.B` + `benchstat`)

1. Write or select a focused benchmark using `b.Loop()` (Go 1.24+) so setup is excluded automatically.
2. Capture a stable baseline (at least 6 samples):

   ```sh
   go test -run '^$' -bench '^BenchmarkTarget$' -benchmem -count=6 ./pkg > before.txt
   ```

3. Apply a single change, re-run into `after.txt`, and compare with `benchstat before.txt after.txt`. Discard changes without statistically significant improvement (`p < 0.05`).

## Profiles (`go tool pprof`)

Capture profiles directly from tests or `/debug/pprof` (bound to loopback/admin port only):

- **CPU**: `go test -run '^$' -bench '^BenchmarkTarget$' -cpuprofile cpu.out ./pkg`
- **Allocations / Heap**: `-memprofile mem.out` (inspect `-alloc_space` and `-alloc_objects` for GC pressure; `-inuse_space` for retained memory)
- **Lock / Channel Contention**: `-mutexprofile mutex.out -blockprofile block.out`
- **Goroutine Leaks (Go 1.27 built-in `goroutineleak` profile)**: capture via `runtime/pprof.Lookup("goroutineleak")` or `/debug/pprof/goroutineleak` to list permanently unreachable blocked goroutines without false positives from live idle workers.

Inspect non-interactively with `-top` and `-peek`:

```sh
go tool pprof -top -nodecount=20 cpu.out
go tool pprof -peek 'FuncName' -alloc_space mem.out
```

## Hard Rules

- Keep every optimization readable and reversible; verify `kit check` and `-race` after every change.
- Remove temporary `.out` / `before.txt` / `after.txt` profile files before committing.
- Never expose `net/http/pprof` on a public listener.
