---
name: first-principles
description: Strips inherited assumptions down to hard constraints, measured bottlenecks, and the simplest valid design (KISS and YAGNI). Use when a proposal feels over-engineered, adds new infrastructure or abstractions, or repeats legacy workarounds.
license: MIT
---

# First-Principles Simplification

Complexity compounds faster than code gets deleted. When a design accumulates queues, caches, registries, adapters, or extra services before proving they are needed, strip the problem back to fundamentals.

## 1. Separate hard constraints from inherited assumptions

Write two short lists:

- **Hard constraints** (cannot be negotiated): correctness/safety invariants, contractual API or wire compatibility, real SLA/latency targets, regulatory/privacy rules, actual data scale.
- **Assumptions** (inherited habits): "we always put a queue in front", "we might swap databases later", "every domain needs a repository interface + DTO mapper".

Challenge every item in the second list before carrying it into the design.

## 2. Quantify before scaling

Replace adjectives ("high traffic", "large payload", "slow") with real numbers measured or bounded from production or fixtures:

- Requests per second (average and peak)
- Row count, payload size, and growth rate per year
- Current p50/p99 latency and where time is actually spent
- Concurrency level and failure frequency

Do not add caching, sharding, background workers, or event buses unless a measured number proves the simpler synchronous/database path cannot meet the hard constraint.

## 3. Run the deletion test

For every proposed component, abstraction, dependency, or configuration knob, ask:

> "What concrete requirement or production invariant breaks today if we delete this?"

- If the answer is "nothing today, only a hypothetical future need" -> **cut it (YAGNI)**.
- If the answer is "an existing abstraction expects it" -> check whether simplifying the caller removes both.
- If a tiny in-repo helper (20–50 lines, zero dependencies, fully inspectable) solves the job cleanly, prefer it over pulling in a general-purpose library with transitive risk.

## 4. Rebuild the simplest complete core

Design the smallest solution that satisfies every hard constraint using tools already in the repository:

1. Trace the happy path in as few hops as possible.
2. Verify failure handling (timeouts, idempotency, rollback) directly on that simple path—fewer moving parts usually eliminates entire classes of partial-failure bugs.
3. Prefer boring, linear control flow over indirection, dynamic dispatch, or code generation unless repetition is already painful in 3+ real call sites.

## 5. Record the explicit exit ramp

If someone worries about future scale or extensibility, write down the **measurable trigger** that would justify adding the omitted mechanism later (for example: `"Revisit dedicated worker queue when webhook p95 exceeds 400 ms or volume passes 500 req/s"`). Ship the simple core now and keep the codebase easy to change when that trigger actually arrives.
