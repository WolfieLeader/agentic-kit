# paved

Modular, opinionated engineering kits, static analyzers, execution guards, copyable templates, and curated skills that give coding agents paved paths and give people a reason to trust what ships.

## Philosophy

Put every rule on the strongest layer that can hold it:

1. **Codebase & types** — strict compiler options, narrow APIs, deep modules.
2. **Static analysis & linters** — every rule decided with a reason, fixture-proved, failing on upstream rule drift.
3. **Runtime & formal verification** — diff-aware verify scripts, browser/CLI self-verification, property tests, selective TLA+ models.
4. **Prose & skills** — lean instruction maps and ablated, security-scanned skills for judgment calls only.
5. **Human review** — never leave a recurring correction here; turn it into a check.

## Distribution

Each ecosystem uses its native mechanism instead of a monolithic wrapper binary:

- **TypeScript, HTML, and CSS ([packages/paved/](packages/paved/README.md), npm package `paved`):** composable `oxlint.config.ts` layers, `oxfmt`, `tsconfig` bases, `stylelint` (with Baseline, Tailwind 4, logical RTL, and motion checks), `html-validate`, `knip`, and an 18-rule custom Oxlint plugin. Extend in 5 lines or vendor individual rules directly into your repo.
- **Go ([kits/go/](kits/go/README.md)):** `golangci-lint` profiles, [`kit-vet`](kits/go/analyzers/README.md) (20 `go/analysis` passes), parallel `Makefile`, and tested Go templates.
- **Execution guard ([guard/](guard/README.md)):** standalone `agent-guard` Go binary (one dependency: `mvdan.cc/sh/v3`) for Claude Code and Codex shell hooks.
- **Infrastructure & SQL kits:** decided configs, completeness/fixture tests, and copyable guard scripts and templates for [SQL](kits/sql/README.md), [GitHub Actions](kits/github-actions/README.md), [Docker](kits/docker/README.md), [Kubernetes](kits/kubernetes/README.md), and [Terraform](kits/terraform/README.md).
- **Tools ([tools/](tools/README.md)):** checksum-verified CLI pins for macOS and Ubuntu.
- **Templates, skills & reviewers:** copy-and-adapt [templates/](templates/README.md) (`AGENTS.md`, diff-aware `scripts/verify.ts`, `.githooks/`, feature-map verification, TLA+/property-test starters, tested TS runtime helpers, hardened CI & OIDC npm Trusted Publishing workflows), curated `agentskills.io` [skills/](skills/README.md), and fresh-context reviewer [agents/](agents/README.md).
- **Atlases ([atlases/](atlases/README.md)):** dated, facts-only research catalogs backing every decision.

See [ROADMAP.md](ROADMAP.md) for the locked v1 scope and migration status, and [SKILLS.md](SKILLS.md) for the vetted external skills catalog.
