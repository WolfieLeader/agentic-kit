# Specification and distribution tooling

Format specification, directory conventions, and distribution/pinning mechanisms for Agent Skills. Specification read at https://agentskills.io/specification on 2026-12-18.

## Agent Skills specification (`agentskills.io`)

- **Repository:** [agentskills/agentskills](https://github.com/agentskills/agentskills) (Apache-2.0, 28,240 stars, last push 2026-11-04 as of 2026-12-18).
- **Minimum unit:** A directory containing a `SKILL.md` file with YAML frontmatter followed by Markdown instructions.
- **Optional subdirectories:**
  - `scripts/` — executable code (commonly Python, Bash, or JavaScript).
  - `references/` — focused on-demand documentation (such as `REFERENCE.md`, `FORMS.md`, or domain files) loaded only when needed to limit context usage.
  - `assets/` — static templates, images, lookup tables, or schemas.
- **Loading model:** "Note that the agent will load this entire file once it's decided to activate a skill. Consider splitting longer `SKILL.md` content into referenced files."

### Frontmatter schema

| Field | Required | Constraints in specification |
| --- | --- | --- |
| `name` | Yes | 1–64 characters; unicode lowercase alphanumeric (`a-z`, `0-9`) and hyphens (`-`); must not start or end with `-`; must not contain `--`; must match the parent directory name. |
| `description` | Yes | 1–1024 characters; non-empty; describes both what the skill does and when to use it. |
| `license` | No | License name or reference to a bundled license file. |
| `compatibility` | No | 1–500 characters; intended product, required system packages, or network access. |
| `metadata` | No | Arbitrary string-to-string key-value mapping for client-specific properties. |
| `allowed-tools` | No | Space-separated string of pre-approved tools (for example `Bash(git:*) Bash(jq:*) Read`); marked **Experimental** in the specification. |

## Distribution, pinning, and discovery mechanisms

- **`npx skills` (`vercel-labs/skills`):** https://github.com/vercel-labs/skills (MIT, 44,134 stars, pushed 2026-12-17). Installs skills and writes a `skills-lock.json` recording the commit and content hash; supports `DISABLE_TELEMETRY=1` (documented in [SKILLS.md](../../SKILLS.md#adoption-checklist), read 2026-12-13).
- **`gh skill install`:** GitHub CLI skill installation command supporting `--pin <sha>` to record the commit pin inside each `SKILL.md` (documented in [SKILLS.md](../../SKILLS.md#adoption-checklist), read 2026-12-13).
- **Package-bundled agent docs:** Several upstream libraries ship version-matched `AGENTS.md`, `ai-docs/`, or `skills/` directly inside the installed npm package (for example `effect` and Next.js 16.2+ `next/dist/docs`; documented in [SKILLS.md](../../SKILLS.md#typescript-effect-and-web-frameworks), read 2026-12-13).
- **`.well-known/skills.json`:** Static site manifest format publishing per-file SHA-256 digests for site-hosted skills (observed at https://skills.kitlangton.com/ on 2026-12-13).
- **`tank.json` permission manifests:** Used by [tankpkg/packages](https://github.com/tankpkg/packages) (MIT; 131 skills read at `cde3054` on 2026-12-13) to declare per-skill permissions alongside the skill directory.
- **Cross-harness skill directories:** Coding agents read project-local skills from `.agents/skills/` and harness-specific paths (such as `.claude/skills/`).
