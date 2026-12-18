---
name: formal-verify
description: Guides selective formal verification using property-based tests and TLA+ model checking for state machines, concurrency, idempotency, and parsers while skipping plain CRUD or UI code. Use when subtle interleavings or edge-case inputs could break core invariants.
license: MIT
---

# Selective Formal Verification

Formal methods pay huge dividends on small, high-risk protocols and waste time on routine code. Apply them selectively and tie every model back to executable code.

## 1. Decide whether formal verification fits

**Use it for:**

- Multi-step state machines with retries, timeouts, cancellation, or expiration (billing, leases, job queues, workflows).
- Concurrency, locks, consensus, deduplication, or idempotent webhooks where interleavings, crash-recovery, or duplicate messages can corrupt state.
- Parsers, serializers, query builders, permission evaluators, and financial/quota arithmetic where edge-case inputs break invariants.

**Explicitly skip for:**

- Plain CRUD handlers, form validation, static config wiring, straightforward UI layout, and thin glue code. Standard unit and integration tests give better signal faster there.

## 2. Climb the verification ladder

Start with the lightest technique that can find the class of bugs you fear:

### Level 1: Property-based tests (default first choice)

Use `fast-check` (TypeScript) or `testing/rapid` (Go) when the risk is input diversity or state-sequence combinations:

- **Round-trip:** `decode(encode(x)) == x`
- **Idempotency:** `apply(apply(s, ev), ev) == apply(s, ev)`
- **Conservation / monotonicity:** total balances never drift; sequence numbers never decrease; quotas never go negative.
- **Model / oracle equivalence:** compare an optimized or concurrent implementation against a dead-simple reference model across random operation sequences.

Discipline:

- Pin or log the seed on failure so CI reproductions are deterministic.
- Whenever shrinking finds a counterexample, commit it as a permanent unit regression test alongside the property test.

### Level 2: TLA+ / TLC model checking

Reach for TLA+ when failures come from **interleavings, reordering, partial crashes, or retry storms** across multiple actors or storage layers:

1. **Minimize the state space:** Model the smallest core that captures the hazard (for example, 2 workers, 2 keys, bounded retry count of 2). Keep data payloads abstract.
2. **State invariants first:** Write concrete safety invariants (`NoDoubleSpend`, `SingleLeaseOwner`, `NoLostAck`) and optional liveness properties (`EventuallyCompleted` under weak fairness) before fleshing out actions.
3. **Prove the model can fail:** Deliberately remove one guard (such as a version check or idempotency key), run TLC, and confirm it emits a short counterexample trace. Restore the guard and verify TLC explores the full state graph with zero violations.
4. **Anchor the spec to code:** Document in comments which implementation function (`file:line`) enforces each TLA+ precondition and atomic step. When TLC uncovers a subtle interleaving, translate that exact trace into a deterministic integration or concurrency test in the codebase.

## 3. Avoid specification drift

A spec that diverges from production code gives false confidence:

- Keep the TLA+ file or property test right next to the module it verifies (e.g., `spec/` beside the subsystem).
- Update the spec in the same PR whenever state transitions, locks, or retry semantics change.
- Run fast property tests in the default verify suite and run heavier TLC sweeps in CI or whenever the modeled directory changes.
