---
name: add-check
description: Promote a recurring bug or review comment into the strongest deterministic check (type, linter, kit-vet analyzer, test, guard, or skill). Use whenever a defect slips past kit check.
---

# Defect-to-Check Promotion

Whenever a bug, review comment, or agent mistake slips past `kit check`, promote it to the highest feasible rung of the trust ladder instead of adding more prose to `AGENTS.md`.

## Trust Ladder (strongest first)

1. **Type system / API design:** Make the invalid state unrepresentable (distinct value types, non-zero constructors, scoped transaction interfaces).
2. **`golangci-lint` configuration (`kits/go/`):** If an existing linter or check covers the bug, enable it in `decisions.yaml`, `checks.yaml`, `picks.yaml`, or `settings.yaml`, run `go run ./cmd/render`, and add flagged + clean fixtures under `kits/go/fixtures/`.
3. **Custom `go/analysis` pass (`kits/go/analyzers/`):** If the defect needs AST + `go/types` precision (not regexes) and has near-zero false positives, add a package under `kits/go/analyzers/<name>/`, skip `ast.IsGenerated(f)`, register it in `analyzers.go`, and prove pass + fail cases with `analysistest`.
4. **Automated test or contract check:** If the bug is behavioral or temporal, add a deterministic unit test (`testing/synctest`), property test, or `kit check` file guard (like SQL expand/contract or `verify-binary`).
5. **Shell / git hook guard (`guard/` or `kits/go/cmd/kit/hooks.go`):** If the failure is an operational/CLI footgun, block it in `guard/rules.go` or git hooks with table-driven pass/block tests.
6. **On-demand `SKILL.md` (`skills/<name>/SKILL.md`):** Only when no deterministic check can express the workflow or architectural judgment. Keep it concise and free of rules already enforced above.

## Verification Checklist

- Reproduce the bug as a failing fixture or unit test first.
- Run `go run ./cmd/kit check -fast` and `go test -race -count=1 -shuffle=on ./...` across every touched Go module.
- Confirm zero false positives across existing code in `kits/go`, `kits/go/analyzers`, and `guard`.
