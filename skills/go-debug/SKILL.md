---
name: go-debug
description: Root-cause Go bugs using Delve (dlv), go-delve/mcp-dap-server, or GoLand debugger tools. Use when debugging panics, wrong runtime state, flaky behavior, or deadlocks instead of print statements.
---

# Go Breakpoint Debugging

Diagnose Go runtime defects with a debugger rather than temporary `fmt.Println` / `log.Printf` statements.

## Backends (use whichever is available)

1. **Official Delve MCP bridge (`go-delve/mcp-dap-server`)**: 13-tool MCP server over Delve DAP supporting `source`, `binary`, `core`, and `attach` modes over a loopback-only socket (`debug`, `breakpoint`, `continue`, `step`, `context`, `evaluate`, `info`, `set-variable`, `stop`).
2. **GoLand debugger skill / MCP tools**: `xdebug_start_debugger_session`, `set_breakpoint`, `get_stack`, `get_frame_values`, `get_value_by_path`, `evaluate_expression`, `get_threads`.
3. **Delve CLI (`dlv v1.27.2`)**: `dlv test ./pkg -- -test.run '^TestName$'`, `dlv debug ./cmd/app`, `dlv exec ./bin`, `dlv attach <pid>`, `dlv core ./bin core.dump`, or `dlv dap --listen=127.0.0.1:0`.

## Protocol

1. **State a concrete hypothesis first.** Identify the failing test or minimal reproduction, the suspected function/file, and what state you expect vs. suspect.
2. **Set breakpoints before running.** Place breakpoints at entry to the suspected function, just before the suspect branch, or on the error return path. Do not run first and guess later.
3. **Require a breakpoint hit as proof.** Never claim a code path executed unless the debugger actually stopped there. If a breakpoint is not hit, step back to the caller and find which branch ran instead.
4. **Isolate the first wrong state change before editing.** Inspect locals, arguments, struct fields, and the call stack (`locals`, `args`, `bt` / `context`, `evaluate`). Walk frames (`frame <n>`) until you locate the earliest assignment or return where reality diverges from expectation.
5. **Inspect goroutines for hangs or races.** List goroutines (`goroutines -t` / `info(kind="threads")`) and inspect blocked stacks for lock ordering inversions, unbuffered channel deadlocks, or leaked workers.
6. **Confirm the fix hypothesis before changing code.** Where supported (`set-variable` / `set`), test the expected value or verify the branch condition interactively, then write a minimal regression test proving the failure before applying the fix.
7. **Clean up.** Remove temporary breakpoints and terminate the debug session (`stop()` / `exit`) before running `kit check`.

## Hard Rules

- Never fall back to print-statement debugging when a debugger is available.
- Keep DAP sockets strictly loopback-only (`127.0.0.1`); never attach to multi-tenant production processes or log debugger dumps containing secrets.
- Report findings concretely: exact `file:line`, observed vs. expected variable values, root cause, and regression test added.
