---
name: grilling
description: Runs a focused pre-implementation design interview to resolve ambiguity, invariants, failure modes, data lifecycles, and verification criteria before writing code. Use before large, multi-file, security-sensitive, or ambiguous changes.
license: MIT
---

# Design Interview (`grilling`)

Resolve expensive ambiguities before editing files. Skip this workflow for obvious single-file bug fixes or changes where the specification is already locked.

## 1. Read the codebase first

Inspect the relevant modules, schemas, tests, and recent git history before asking a single question. Never ask the requester for facts already answered by the code (existing types, routes, migrations, config flags, or conventions).

## 2. Interview in short, concrete rounds

Ask **3 to 5 high-leverage questions per round**, numbered, each with:

- The exact ambiguity and why it changes the implementation.
- A concrete **recommended default** so the requester can approve quickly or override cleanly.

Stop as soon as all irreversible or user-visible decisions are settled. Do not interrogate over local naming or easily reversible implementation details.

## 3. Cover only unresolved risk axes

Check these six axes mentally and ask only about the ones still ambiguous:

1. **Scope and non-goals:** What must ship now, and what is explicitly deferred out of this change?
2. **Invariants and data lifecycle:** What must always remain true (uniqueness, idempotency, monotonic state, ownership, retention/erasure)? What happens to existing stored data?
3. **Failure modes and trust boundaries:** How should timeouts, partial failures, retries, duplicate events, untrusted input, or unauthorized callers behave? Fail closed or degrade?
4. **Concurrency and state transitions:** Which transitions are legal, which must be rejected, and what happens if two requests hit the same resource simultaneously?
5. **Compatibility and rollout:** Are wire formats, DB schemas, CLI flags, or config files backward compatible during deploy? Does rollback require a reversible migration or feature gate?
6. **Proof of done:** What exact test, repro command, benchmark, or UI check proves the behavior works end to end?

## 4. Lock the spec before coding

End the interview by posting a crisp decision summary (under 25 lines):

- **Goal & non-goals**
- **Locked decisions** (bullet list of settled answers and defaults accepted)
- **Invariants & edge cases**
- **Verification plan** (exact commands and proof artifacts)

Wait for sign-off when working interactively before writing implementation code.
