# Skills Catalog and Validator

`agentic-kit` puts every checkable rule into deterministic tooling (`golangci-lint`, [`kit-vet`](../kits/go/analyzers/README.md), [`agent-guard`](../guard/README.md), and `kit check`) rather than maintaining duplicate prose skills in this repository.

- **[CATALOG.md](CATALOG.md)**: curated links to public Go and cross-language skill/agent repositories, with licenses, scope, and an adoption/security vetting checklist.
- **Validation in `kit check`**: for projects that author their own [AAIF `agentskills.io`](https://agentskills.io) `SKILL.md` files under `skills/`, `.claude/skills/`, or `.agents/skills/`, `kit check -fast` automatically validates YAML frontmatter, allowed keys, kebab-case `name` matching the parent directory (≤ 64 chars), concise `description` (≤ 250 chars), uniqueness, and non-empty body.
