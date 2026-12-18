---
name: add-check
description: Converts a bug fix, production incident, or recurring review finding into the strongest mechanical check on the inverted pyramid (type, linter, custom AST rule, test, or prose) and proves it catches the bug. Use after fixing a repeatable defect or seeing the same review comment twice.
license: MIT
---

# Add a Mechanical Check

Never leave a repeatable bug or review comment in human memory alone. Push the constraint as high up the inverted pyramid as the problem allows, and prove the check fails on the buggy code before shipping.

## 1. Choose the strongest layer that holds the rule

Evaluate layers strictly from top to bottom and stop at the first one that enforces the invariant cleanly without false positives:

| Priority | Layer | Use when | Example |
| --- | --- | --- | --- |
| 1 | **Type / API shape** | Invalid states can be made unrepresentable at compile time | Branded IDs, discriminated unions, required deadline parameter, unexported constructors |
| 2 | **Built-in linter / analyzer** | An existing tool (`oxlint`, `golangci-lint`, `stylelint`, `squawk`, `zizmor`) already has a check | Enabling a rule, tightening `depguard` or `no-restricted-imports`, adding a `squawk` rule |
| 3 | **Custom AST rule / analyzer** | A syntax or type pattern recurs across files and built-in rules miss it | Custom Oxlint rule in `packages/coding-kit/src/plugin/rules/` or `go/analysis` pass in `kits/go/analyzers/` |
| 4 | **Automated test** | The invariant needs runtime behavior, cross-file graphs, schemas, or property generation | Architecture import test, HTTP route snapshot, DB constraint test, property/regression test |
| 5 | **Prose (`AGENTS.md` / skill)** | Only when genuine judgment is required and no deterministic check can decide it | Design heuristics, trade-off interviews, naming guidance |

If an existing check already covers the defect partially, extend or configure that check rather than creating a second owner for the same diagnostic.

## 2. Design the diagnostic for fast remediation

A mechanical check is read by both humans and coding agents. Every failure message must state:

1. **What is wrong** (the concrete hazard, not just a rule name).
2. **What to do instead** (the exact safe API, helper, or pattern in this repository).
3. **Where exceptions live** (if rare exceptions are legitimate, point to the single reviewed escape hatch rather than encouraging blanket suppressions).

Avoid vague messages like `"Forbidden pattern"`. Write `"Pass an explicit AbortSignal.timeout(ms) to fetch() so outbound requests cannot hang indefinitely."`

## 3. Prove the check (red -> green -> false-positive audit)

1. **Reproduce the failure (red):** Add a minimal fixture or test case reproducing the exact bug or bad pattern. Run the check and confirm it fails at the expected line with the remediation message.
2. **Verify the fix and near-misses (green):** Add passing fixtures covering both the fixed code and legitimate lookalikes (for example, test helpers, constants, or intentionally allowed overloads). Confirm zero diagnostics on clean fixtures.
3. **Check single ownership:** Confirm no other enabled linter or analyzer reports the same line unless partial overlap is explicitly documented.
4. **Audit against the real codebase:** Run the new check across the full repository.
   - Real hits: fix them in the same PR (or isolate with a scoped baseline and issue if large).
   - False positives: tighten the check's precision before merging. If the false-positive rate stays high because intent cannot be inferred statically, drop one layer down the pyramid (for example, from AST rule to a targeted test) instead of shipping a noisy rule.

## 4. Keep the check wired into fast verification

- Wire the check into the repository's default diff-aware verification (`scripts/verify.ts` or `make verify`) and CI so neither humans nor agents can skip it.
- If the check replaces an older prose warning in `AGENTS.md` or a skill, delete the redundant prose so instructions stay lean.
