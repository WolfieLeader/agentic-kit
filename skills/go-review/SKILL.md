---
name: go-review
description: Read-only cross-file Go code review for authorization (BOLA/IDOR), transaction boundaries, concurrency invariants, and contract compatibility. Use after kit check passes to catch bugs static analysis cannot see.
---

# Cross-File Go Code Review

Linters (`golangci-lint`, `kit-vet`, `squawk`, `sqlc`, `buf`) already verify syntax, local error handling, stack picks, and mechanical safety. Do not repeat linter feedback or comment on style. Focus strictly on cross-file semantic defects.

## Review Axes

1. **Authorization & Tenant Isolation (BOLA / IDOR):** Trace every externally supplied ID from handler/RPC input through service to SQL query. Verify ownership/tenant predicates are enforced in the query (`WHERE id = $1 AND tenant_id = $2`), not only in middleware or client-supplied fields.
2. **Transaction & Consistency Boundaries:** Verify multi-step state mutations run inside a single transaction, that locks/unique constraints guard against TOCTOU races, and that side effects (webhooks, emails, queues) do not execute inside an uncommitted transaction (use transactional outbox or post-commit dispatch).
3. **Concurrency & Lifecycle Invariants:** Verify every spawned goroutine has a clear owner, bounded concurrency, cancellation path via `ctx`, and deterministic shutdown (`errgroup` / `WaitGroup`). Check shared mutable state across packages and map/slice aliasing after returning values.
4. **Error & Retry Semantics:** Distinguish retryable transient errors from permanent client/validation errors. Check HTTP/Connect status mapping, idempotency keys on mutating endpoints, and whether partial failures leave orphaned state.
5. **Backward Compatibility (API & Schema):** Check JSON/Protobuf wire changes (field renames, type changes, enum renumbering) and SQL migrations against running N-1 code during rolling deploys (expand before contract).

## Output Contract

- Read-only: do not edit files during review.
- Report only concrete findings with `file:line`, the violated invariant, a concrete failure/exploit scenario, and the minimal fix.
- If no cross-file defect exists, state clearly that review found no semantic issues.
