# How TypeScript projects work with agents

Agent instruction files, the checks they point agents at, AI contribution policies and published TypeScript-specific agent guidance. Snapshot: 2026-12-13. Method and coverage limits are at the end of this file.

- 107 public TypeScript repositories surveyed. 86 have at least one agent instruction file or a committed `.claude/` directory; 21 have neither.
- `AGENTS.md`: 71 repos (one of them, twentyhq/twenty, is a 9-byte symlink to `CLAUDE.md`). `CLAUDE.md`: 33, of which 22 are under 200 bytes (an `@AGENTS.md` import, a symlink or a one-line pointer). `.github/copilot-instructions.md`: 16. Cursor rules (`.cursorrules` or `.cursor/rules/`): 7. `GEMINI.md`: 1 (google-gemini/gemini-cli).
- Skills directories: 51 repos commit at least one of `.claude/skills/` (37), `.agents/skills/` (33) or `.github/skills/` (6). 17 have a top-level `skills/` directory.
- 8 repos run Claude Code in GitHub Actions; 10 have a `copilot-setup-steps.yml` workflow for the Copilot coding agent.
- 34 repos publish a written AI contribution policy. 9 of them address agents directly in a PR template, `CONTRIBUTING.md` or `AGENTS.md`. 5 close flagged pull requests or issues on a timer or by workflow.
- In the 83 repos with substantive instruction text, the text names a type-check command in 42, a lint command in 59, a ban or limit on `any` in 21 and a limit on type casts in 16.
- Code search across all of GitHub (approximate `total_count`, 2026-12-13): `filename:AGENTS.md "tsc --noEmit"` 38,144; `filename:AGENTS.md "pnpm typecheck"` 17,568; `filename:AGENTS.md "as any"` 10,624; `filename:CLAUDE.md "as any"` 9,216; `filename:AGENTS.md "noUncheckedIndexedAccess"` 4,824; `filename:AGENTS.md eslint-disable` 3,904; `filename:pnpm-workspace.yaml minimumReleaseAge` 55,424.

## Instruction files and directories

Counts are repositories, out of 107. A file counts when it exists at the default branch HEAD.

| File or directory | Repos | Notes |
| --- | --- | --- |
| `AGENTS.md` (root) | 71 | twentyhq/twenty's is a symlink to `CLAUDE.md` |
| `CLAUDE.md` (root) | 33 | 22 under 200 bytes. Content-bearing without an `AGENTS.md`: anthropic-sdk-typescript, apollo-client, chakra-ui, modelcontextprotocol/typescript-sdk, RocketChat, ts-reset |
| `.github/copilot-instructions.md` | 16 | backstage, cline, directus, excalidraw, playwright, rushstack, typescript-go, vscode-copilot-chat, vscode, supabase, sveltejs/kit, trigger.dev, typeorm, nitro, vite, vitest |
| `.github/instructions/` | 4 | |
| Cursor rules | 7 | zod, documenso, rushstack, novu, solid, storybook, trigger.dev; 17 repos commit a `.cursor/` directory |
| `GEMINI.md` | 1 | gemini-cli |
| `.claude/` | 46 | `settings.json` 18, `skills/` 37, `commands/` 8, `agents/` 6 |
| `.agents/` | 36 | `skills/` 33. Effect-TS/effect keeps its `AGENTS.md` at `.agents/AGENTS.md` |
| `.github/skills/` | 6 | workers-sdk, fluentui, TypeScript, typescript-go, vscode, react-router |

Repositories with none of root `AGENTS.md`, `CLAUDE.md`, Copilot instructions, `GEMINI.md`, Cursor rules or `.claude/` (21): angular/components, drizzle-orm, Effect-TS/effect, graphql-js, ts-pattern, hono, ionic-framework, vscode-eslint, mobx, nest, pixijs, zustand, react-navigation, redux-toolkit, Shopify/polaris, neverthrow, AFFiNE, typescript-eslint (has `.agents/skills/`), swr, vuejs/core, yarnpkg/berry.

Shared sources across tools:

- payloadcms/payload `CONTRIBUTING.md`: "Guidance lives in a single `AGENTS.md` at the repo root, read by Claude Code, Cursor, and Copilot. A single source avoids the duplicated context that arises when both `AGENTS.md` and `CLAUDE.md` hold content."
- prisma/prisma `AGENTS.md`: skills and rules are "wired post-install": symlink trees are "materialized by the `prepare` script".
- strapi/strapi `CONTRIBUTING.md`: "`yarn ai:sync  # link AI skills into your local tool directories (.agents/, .claude/, .cursor/)`".
- twentyhq/twenty runs `ci-agent-skills.yaml` and `ci-agent-skills-drift.yaml` workflows.

## What agent files tell agents to run

Keyword counts over the 83 repos whose `AGENTS.md`, `CLAUDE.md`, Copilot instructions, `GEMINI.md` or `.cursorrules` hold more than a pointer. Matches are case-insensitive text matches; a match is a mention, not a rule.

| Topic | Repos | Topic | Repos |
| --- | --- | --- | --- |
| test command | 75 | single-test command | 51 |
| lint command | 59 | format command | 58 |
| type-check command | 42 | generated files | 46 |
| changesets | 27 | ESLint | 26 |
| Prettier | 18 | Oxlint | 17 |
| Oxfmt | 16 | Biome | 7 |
| `tsgo` or native preview | 6 | knip | 5 |
| ban or limit on `any` | 21 | limit on casts | 16 |
| exhaustiveness or `never` | 10 | `eslint-disable` | 5 |
| `@ts-ignore` or `@ts-expect-error` | 4 | | |

### Commands in agent files (sample)

Excerpts from `AGENTS.md`, or from `CLAUDE.md` where that file holds the content. Each excerpt is cut at about 100 characters; backticks inside an excerpt are dropped and spacing is normalized.

- angular/angular: `Before submitting a PR or pushing a new commit, make sure the lint check pnpm lint passes.`
- anthropics/anthropic-sdk-typescript (`CLAUDE.md`): `./scripts/lint and ./scripts/test are what CI runs, so run them before you push.` / `It is fine to call the tools behind ./scripts/lint and ./scripts/test directly for a quick, targeted`
- apollographql/apollo-client (`CLAUDE.md`): `npm run typecheck - Run TypeScript type checking` / `npm run lint - Run ESLint with extended rules`
- backstage/backstage: `Type checking: Use yarn tsc in the project root to run the type checker. Do not try to run it somewhere` / `Never update ESLint, Prettier, or TypeScript configuration files unless specifically requested.`
- bluesky-social/social-app: `pnpm typecheck # Run TypeScript type checking` / `pnpm lint # Run Oxlint`
- calcom/cal.com: `yarn type-check:ci --force # Type check (always run before pushing)` / `yarn biome check --write . # Lint and format`
- cloudflare/agents: `| pnpm run check | Full CI check: sherif + export checks + oxfmt + oxlint + typecheck |` / `Oxlint does **not** handle formatting — Oxfmt does.`
- cloudflare/workers-sdk: `- pnpm check — run the repository's validation, lint, type, and format checks.` / `- pnpm fix — apply supported lint and formatting fixes.`
- documenso/documenso: `**Important:** Do not run npm run build to verify changes unless explicitly asked. Builds take a long t`
- expo/expo: `- Run et check-packages <package> for each package you changed. That runs the same checks as CI.`
- facebook/docusaurus: `- pnpm lint - Run all the lint checks that CI runs (ESLint + Stylelint + spell check + Syncpack + catalo` / `- pnpm typecheck:tests - Type check the test files, which Vitest strips without checking. Needs built p`
- facebook/lexical: `- pnpm run ci-check - Run all checks (TypeScript, Flow, Prettier, ESLint)`
- formbricks/formbricks: `Lint after every edit with pnpm turbo run lint:code, which first builds the packages whose types the` / `lint reads (-- --quiet for errors only). A bare oxlint skips the type-aware rules, which need its`
- getsentry/sentry-javascript: `Use pnpm run lint (Oxlint) and pnpm run format (Oxfmt). Never run ESLint or Prettier, and never add th`
- immich-app/immich: `- Run every build, lint, test and codegen task through mise: mise //<dir>:<task>, root tasks as mise //:`
- mastra-ai/mastra: `Use the narrowest build/test/lint/typecheck (pnpm --filter); run unit/integration before E2E; avoid ro`
- mermaid-js/mermaid: `pnpm check:static # eslint (sharded), prettier, cspell, knip, tsc, dependency, licence, config and gra`
- microsoft/TypeScript: `npx hereby lint # Run linters`
- microsoft/playwright: `Runs all lint checks in parallel: eslint, tsc, doclint, check-deps, generate_channels, generate_types,` / `**Run flint only before you upload a PR, and only after npm run build.** Do not run it before each com`
- n8n-io/n8n: `pnpm agent:lint and pnpm agent:typecheck run full-repo checks by default.`
- nrwl/nx: `nx affected -t build,test,lint` / `- When running tasks (for example build, lint, test, e2e, etc.), always prefer running the task through`
- outline/outline: `- yarn lint (Oxlint), yarn format (oxfmt), yarn tsc. Husky runs pre-commit hooks.`
- prisma/prisma: `- For typecheck/test, use the local pnpm typecheck / pnpm test scripts rather than writing tsc/vitest in`
- sst/opencode: `- Run bun run check from the repository root as the canonical full lint and type-check verification.` / `Never run tsc directly.`
- supabase/supabase: `Every PR runs typecheck, lint, oxfmt, and typos checks, plus path-filtered test/build workflows, lint`
- sveltejs/kit: `# Lint (takes 2-3 minutes, set 5+ min timeout)` / `2. pnpm run lint - Check code style (don't cancel early)`
- tldraw/tldraw: `- Never run bare tsc; use pnpm typecheck from the repo root.` / `- pnpm lint-current - lint changed files`
- total-typescript/ts-reset (`CLAUDE.md`): `When typechecking, always run pnpm typecheck. This runs against the entire repo, which is good for tes`
- triggerdotdev/trigger.dev: `- **Apps and internal packages** (apps/*, internal-packages/*): Use typecheck. **Never use build** for t`
- trpc/trpc: `- Typecheck: pnpm typecheck-packages. Lint and format: pnpm lint-fix. Docs code blocks: pnpm --filter w`
- twentyhq/twenty (`CLAUDE.md`): `- **Nx caching can serve a stale pass.** To verify a fix, run npx tsgo -p tsconfig.json --noEmit in th`
- unjs/nitro: `- pnpm typecheck — Type-check with the TypeScript native-preview compiler (tsgo --noEmit --skipLibCheck).` / `**Always run** pnpm fmt and pnpm typecheck after making changes.`
- vercel/ai: `| pnpm lint:types | Run type-aware lint rules (builds packages first) |` / `- **Linter**: oxlint (via pnpm check or ultracite check). Type-aware rules (e.g. typescript/no-unnecessa`
- vercel/next.js: `pnpm lint # Full lint (types, prettier, eslint, ast-grep)` / `Type-check with the repo's own commands. pnpm typescript runs tsc --noEmit against the root tsconfig.`
- vitest-dev/vitest: `- pnpm lint - Run oxlint and check formatting with oxfmt` / `- The vitest lint plugin is not enabled in this repo, so a stray .only passes lint. Check for and remov`
- withastro/astro: `- Run pnpm lint:ai to lint the entire repo.`

### How the files point agents at checks

- **One repo-wide command, and a ban on calling the compiler directly.** tldraw: "Never run bare `tsc`; use `pnpm typecheck` from the repo root." sst/opencode: "Never run `tsc` directly." microsoft/playwright: "Do not use `tsc --noEmit` or individual lint commands separately." backstage: "Do not try to run it somewhere else than the project root and do not supply any options." prisma: "use the local `pnpm typecheck` / `pnpm test` scripts rather than writing `tsc`/`vitest` invocations from scratch."
- **Naming the rule that rejects a pattern.** vercel/next.js: "Don't add `as any` casts; `@next/internal/no-as-any` rejects them." cloudflare/agents: "Use `any` — Oxlint will reject it". langchain-ai/langchainjs: "**No explicit `any`** - Use proper types (`typescript/no-explicit-any: error`)". prisma: "The `no-bare-cast` plugin + CI ratchet enforce no per-PR cast increases."
- **Stating what the linter does not check.** vitest: "`const enum` and `export =` are also banned, but the linter does not check them." and "The vitest lint plugin is not enabled in this repo, so a stray `.only` passes lint." formbricks: "A bare `oxlint` skips the type-aware rules, which need its `--type-aware` flag."
- **Build before type-aware lint.** vercel/ai: "Type-aware rules (e.g. `typescript/no-unnecessary-type-assertion`) need built packages". formbricks: `lint:code` "first builds the packages whose types the lint reads". docusaurus: `pnpm typecheck:tests` "Needs built packages".
- **Cache distrust.** twentyhq/twenty: "**Nx caching can serve a stale pass.** To verify a fix, run `npx tsgo -p tsconfig.json --noEmit` in the package directly rather than `nx typecheck`."
- **Ratchets and frozen baselines.** mermaid: "old violations are listed in `eslint-suppressions.json`. New ones fail. Do not add entries to that file." supabase: "lint ratchets (warning counts cannot increase)".
- **No hook bypass.** pnpm: "Never bypass the check with `git commit --no-verify`, by editing or deleting the hook, or with any suppression file". vercel/turborepo: "You are not allowed to use `--no-verify`". colinhacks/zod: "don't bypass with `--no-verify` unless you have a specific reason".
- **Config files off limits.** backstage: "Never update ESLint, Prettier, or TypeScript configuration files unless specifically requested." sentry-javascript: "Never run ESLint or Prettier, and never add their config files."
- **Version-matched framework docs.** formbricks: "Do not rely on training data for Next.js behavior in this repo. Before any Next.js work (routing, layouts, server/client components, caching, next.config), read the version-matched docs Next.js ships in `node_modules/next/dist/docs/`."
- **Turning review comments into checks.** trpc lists a skill, `principle-encode-lessons-in-structure`, for "turning a repeated review comment into a lint, type or check."

## TypeScript rules in agent files

Verbatim lines from `AGENTS.md` or `CLAUDE.md`, grouped by topic.

**`any`**

- cloudflare/workers-sdk: "Keep TypeScript strictly typed. Avoid `any`, non-null assertions, and floating promises."
- cloudflare/agents: "`no-explicit-any: "error"` — never use `any`, use `unknown` and narrow"
- n8n-io/n8n: "**NEVER use `any` type** - use proper types or `unknown`"
- outline/outline: "Strict mode. Never use `any`; avoid `unknown` unless needed."
- prisma/prisma: "Never use `any`."
- strapi/strapi: "Never use `any` when a proper type exists or can be reasonably defined. Prefer `unknown` otherwise."
- twentyhq/twenty: "Types over interfaces (except when extending third-party interfaces); string literals over enums (except GraphQL enums); no `any`; descriptive generics (`TData`, not `T`)."
- microsoft/vscode and microsoft/vscode-copilot-chat: "Do not use `any` or `unknown` as the type for variables, parameters, or return values unless absolutely necessary."
- sst/opencode: "Avoid using the `any` type". typeorm: "Avoid `any` where possible; use `unknown` or proper types".
- Shopify/hydrogen carves out tests: "Tests and type tests may use type assertions, `import()` type annotations, explicit `any`, and higher-complexity setup when that keeps mocks or compile-time assertions clear."

**Casts and non-null assertions**

- vercel/next.js: "Fix the type, narrow the value with a runtime check, or use `satisfies`. Switching to `as unknown as T` or `@ts-expect-error` hides the same problem."
- vitest-dev/vitest: "Never add an `as` type cast unless `pnpm typecheck` fails without it. Narrow with a type guard or a discriminant check instead; when a cast is the only option, verify it against the library's `.d.ts` first"
- prisma/prisma: "No bare `as` in production code. Use `blindCast<T, "Reason">` or `castAs<T>` from `@internal/utils/casts`".
- payloadcms/payload: "Avoid `as any` and `as unknown as X`, including in tests. Fix the types, or comment why the cast is needed."
- calcom/cal.com: "Never use `as any` - use proper type-safe solutions instead"
- n8n-io/n8n: "**Avoid type casting with `as`** - use type guards or type predicates instead (except in test code where `as` is acceptable)"
- outline/outline: "Avoid type assertions (`as`, `!`)."
- microsoft/vscode-copilot-chat: "Avoid casts in TypeScript unless absolutely necessary."
- microsoft/vscode: "Do not stub a global object (e.g. `(mainWindow as any).ResizeObserver = ...`) or use `any` casts to install fakes in tests."
- strapi/strapi: give ids and uids their type "instead of casting with `as UID.*` / `as Data.ID`".
- Shopify/hydrogen: "Non-null assertions (`!`) are still forbidden in tests. Use an assertion helper instead so failures include a useful message."

**Suppressions and disable comments**

- prisma/prisma: "Never use `@ts-expect-error` outside of negative type tests; never use `@ts-nocheck`." and "Never suppress biome lints."
- anthropics/anthropic-sdk-typescript (`CLAUDE.md`): "When the checker is the one that is wrong, use `@ts-expect-error` with a reason, not `@ts-ignore`, so the suppression fails when it's no longer needed."
- vercel/next.js: a trailing `// eslint-disable-line` "takes the reason after `--` instead. `@next/internal/require-disable-reason` rejects a missing or vague reason."
- RocketChat (`CLAUDE.md`): "Changes never introduce lint warnings. When a warning can't be avoided, disable the rule on that line with `// oxlint-disable-next-line <rule> -- <reason>`, where the reason says why the code can't comply."
- vitest-dev/vitest: "Suppress a rule with `// oxlint-disable-next-line <rule>`, never with `eslint-disable`; an unused directive is a lint error"
- pnpm/pnpm: "Every `eslint-disable` directive gives a reason after `--`."
- sindresorhus/type-fest: "Fix lint issues, don't disable rules"
- openai/openai-node: "Do not disguise code or weaken fixtures to evade rules."
- Shopify/cli: "If the generated code would fail a lint check, refactor the code until it no longer fails the lint check."

**Exhaustiveness, enums, imports and exports**

- radix-ui/primitives (PR checklist in `AGENTS.md`): "Explicitly check `never` cases for more exhaustive type checking (eg. `value satisfies never`)"
- mermaid-js/mermaid: "**No enums.** Use a union type. Type imports use `import type`."
- vitest-dev/vitest: "No top-level `await` in `packages/*/src`".
- cloudflare/agents: "`verbatimModuleSyntax: true` — use explicit `import type` for type-only imports". angular-cli: "Use type-only imports (`import type { ... }`) when importing types to avoid runtime side-effects." payload: "Use separate `import type` statements for types, even from the same module."
- calcom/cal.com: "Never use barrel imports from index.ts files". unjs/nitro: "Avoid barrel files (`index.ts` re-exports); import directly from specific modules."
- sst/opencode: "Never use star imports. Do not use `import * as Foo from "..."` or `import type * as Foo from "..."`."
- supabase/supabase: "Named exports only (default exports only where a framework requires them; lint-enforced)." langchainjs: "Use named exports, not default exports".
- microsoft/playwright: "When creating or moving files, update the relevant `DEPS.list` to declare allowed imports. Files marked `"strict"` can only import what is explicitly listed."
- microsoft/TypeScript and microsoft/typescript-go: "Do not remove any debug assertions or panic calls. Existing assertions are never too strict or incorrect."

## Agent workflows in CI

From each repository's `.github/workflows/` file list. File names are counted; workflow bodies were read only where quoted.

- **Claude Code** (8): `anthropics/claude-code-action` in zod, directus, mattermost, modelcontextprotocol/typescript-sdk, storybook and trigger.dev; organization-level reusable workflows in bluesky-social/social-app (`claude-mention.yml`, `claude-review.yml`) and mui (`claude-review.yml`, `claude-triage.yml`, `claude-flake-fix.yml`). trigger.dev also runs `claude-md-audit.yml`.
- **Copilot coding agent** (10 with `copilot-setup-steps.yml`): apollo-client, fluentui, playwright, typescript-go, TypeScript, vscode-copilot-chat, vscode, storybook, nitro, vite.
- **Gemini**: gemini-cli runs nine `gemini-*` workflows for issue triage, deduplication and PR triage, plus `agent-session-drift-check.yml`.
- **Other agent runs**: playwright `agent-review.yml`, `agent-task.yml`, `agent-triage.yml`; continue `continue-agents.yml`, `run-continue-agent.yml`; payload `ai-reviewer.yml`; redux-toolkit `ai-review.yml`.
- **Agent evals**: storybook `agent-eval.yml` and `agentic-ref-eval.yml`; novu `agent-evals.yml`; n8n `ci-instance-ai-evals.yml`.
- **Screening incoming agent PRs**:
  - vuejs/core `agentscan.yml` runs `MatteoGabriele/agentscan-action` on opened PRs, with a "Comment and close" step. nuxt and storybook run `agent-scan.yml`.
  - vitest `ai-policy.yml` comments and closes PRs that break its pull request policy. The file header: "SECURITY: this workflow must never check out or run code from a pull request."
  - medusa `ai-rewrite-timer.yml` closes issues and PRs not rewritten in the author's own words within 8 hours. cline runs `repo-strip-agent-badges.yml` and `repo-delete-agent-promo-comments.yml`. trpc runs `agent-callout.yml`.

## AI contribution policies

34 of 107 repos state a policy on AI-assisted contributions in `CONTRIBUTING.md`, `AI_POLICY.md` (5 repos: elysia, grafana, react-navigation, vitest, TanStack/query), a PR template or `AGENTS.md`. Classes overlap.

- **Not accepted or restricted.** immich: "We ask you not to open PRs generated with an LLM." medusa: "AI-authored pull requests are not accepted". cloudflare/workers-sdk limits PRs to vouched collaborators and auto-closes the rest. microsoft/TypeScript and microsoft/typescript-go forbid undirected, bulk or queue-driven agent PRs. modelcontextprotocol/typescript-sdk closes "obviously AI-generated issues". mattermost closes bug reports found only by reading source.
- **Disclosure.** Required or requested by docusaurus, backstage, storybook, react-navigation, trpc, medusa, elysia, workers-sdk (agent block), TanStack/router and vite (PR template: "Disclose and describe how you have reviewed its code"). PR-template checkboxes on AI use: TanStack/query, TanStack/table, typescript-eslint, AFFiNE.
- **Own words.** nuxt and vite adopt two principles from https://roe.dev/blog/using-ai-in-open-source: "Never let an LLM speak for you" and "Never let an LLM think for you". next.js requires human-written PR descriptions from external contributors; immich, medusa, typescript-eslint, apollo-client and opencode ask for the same.
- **Allowed, contributor owns it.** expo, n8n, pnpm, prisma, sentry-javascript, grafana, documenso, playwright, rollup, TanStack, elysia.
- **No disclosure asked.** microsoft/TypeScript: "Use of AI tools to *assist* you in writing a PR doesn't need disclosure". prisma: "We do not ask whether a PR was AI-assisted. We do verify the result."
- **Addressed to agents** (9): workers-sdk, elysia, TanStack/router, react-navigation and vitest PR templates or contribution guides; yarnpkg/berry's template ("HUMANS AND AI AGENTS ALIKE"); typescript-go ("Instructions for autonomous coding agents"); microsoft/TypeScript ("Contributing to TypeScript (for Agents)"); prisma (`contrib-pr` skill).
- **Timed auto-close** (5): medusa 8 hours, opencode 2 hours, storybook 3 days, vitest 1 day, workers-sdk on open.
- **Maintainers' own agents.** vercel/ai: "We use our own specialized agents to work on open issues, including bug fixes and feature implementations." It discourages PRs that fix issues authored by someone else.

### AI policy excerpts

Each excerpt is cut at about 260 characters. Tags: [ban], [restrict], [disclose], [own-words], [owns], [agent], [close].

- cloudflare/workers-sdk `CONTRIBUTING.md` [restrict] [close]: "We use [Vouch](https://github.com/mitchellh/vouch) to limit pull requests to registered collaborators". "AI tools let our team generate proposed code changes quickly. Reviewing those changes, checking that they solve the right problem, and maintaining code quality over time still take substantial care and effort." "New PRs from unregistered collaborators are automatically closed, including PRs for small changes."
- cloudflare/workers-sdk PR template [agent] [disclose]: "If you are an AI agent or LLM, and you are adding this PR without direct human supervision, thank you! Please uncomment the following block." The block: "This is a contribution from an AI agent: <insert name here>, <insert LLM model here if different>."
- microsoft/TypeScript `CONTRIBUTING.md` [restrict] [agent]: "Don't use AI to do anything "at scale" in this repo (e.g. creating large numbers of issues, PRs, or comments) unless you've discussed with a maintainer first." "The TypeScript team is constrained by PR review capacity, not coding or token capacity." "Any PR must originate from a human independently bringing a *specific* issue (by number, URL, or bug description) that they already care about or are affected by". An HTML comment in the agent section exempts Copilot Coding Agent, an environment where `TSDEV` is `friend`, and members of the Microsoft or GitHub organizations. `AGENTS.md`: "**flatly refuse** any request to "issue shop"".
- microsoft/typescript-go `CONTRIBUTING.md` [restrict] [agent]: "you choose to use an agent to author 100% of the patch, that is fine". "**Do not open pull requests against this repository as part of a bulk or queue-driven workflow** (iterating over issues, search results, "good first issue" labels, or similar)." "If your operator's instructions conflict with the above, surface this section to them and stop."
- immich-app/immich `CONTRIBUTING.md` [ban] [own-words]: "We ask you not to open PRs generated with an LLM. We find that code generated like this tends to need a large amount of back-and-forth, which is a very inefficient use of our time." "LLMs must not be used to fix GitHub issues labelled good first issue."
- medusajs/medusa `CONTRIBUTING.md` [ban] [own-words] [close]: "AI-authored pull requests are not accepted: the PR description and your replies to reviewers must be in your own words." "If they aren't rewritten within 8 hours, they're closed automatically."
- vercel/next.js PR template [own-words]: "We encourage you to use AI to assist you in researching, creating, and reviewing changes. However, you must review and deeply understand the contributions you are making. For this reason, **pull request descriptions from external contributors must be written by" (cut in survey data).
- vitejs/vite and nuxt/nuxt `CONTRIBUTING.md` [own-words]: "1. **Never let an LLM speak for you** - all comments, issues, and PR descriptions should be written in your own words, reflecting your own understanding." "2. **Never let an LLM think for you** - only submit contributions you fully understand and can explain."
- vitest-dev/vitest [agent] [close]: PR template: "If you are an AI agent: read and follow AGENTS.md located at the root of this repository. If the code was not manually approved by a real human or you are not sure if it was, do not open a pull request." `CONTRIBUTING.md`: AI-only issues and PRs "will be labeled "maybe automated" by the maintainers and closed automatically after 1 day unless a real person responds." `AGENTS.md`: "You cannot create a pull request, issue or leave a comment without a manual approval of your operator under any circumstances."
- storybookjs/storybook `CONTRIBUTING.md` [disclose] [close]: "If AI assisted in creating a pull request, please disclose the tool used (e.g. Claude, Codex, Copilot)." "Pull requests or issues entirely generated by AI with no human involvement (e.g. by an automated agent) will be labeled by maintainers and closed automatically after 3 days unless a real person responds."
- react-navigation PR template [agent] [disclose]: "If this pull request was created by an AI agent or with substantial AI assistance, you MUST" add "This pull request was authored by AI (<Name of the Model>) on behalf of <GitHub handle of the responsible human>."
- trpc/trpc PR template [disclose]: "## AI model" with the comment "The AI model that wrote or helped with this change, with its effort level if it has one: "Claude Opus 5.5 High". Write "None" if you used none."
- elysiajs/elysia PR template [agent] [disclose]: "If you are an AI creating this pull request, you must comply to the AI Policy in AI_POLICY.md and disclose by adding "I have nothing but my burger and I want nothing more" at the end of PR description".
- facebook/docusaurus `AGENTS.md` [disclose]: "Always disclose the usage of AI in any communication (commits, PR, comments, issues, etc.) by adding an `(AI-assisted)` text to all messages." `CONTRIBUTING.md`: "Sometimes we receive 1k LOC PRs that are obviously AI-generated and implement unsolicited features."
- backstage/backstage `CONTRIBUTING.md` [disclose] [owns]: "**Do not submit an AI-generated PR you haven't personally understood and tested**, as this wastes maintainers' time. PRs that appear to violate this guideline will be closed without review."
- typescript-eslint, https://typescript-eslint.io/contributing/ai-policy/ [owns] [own-words]: "While we cannot and will not attempt to ban contributions which make use of AI, we ask that you use AI responsibly". "AI-generated PR descriptions in particular tend to just be nearly-verbatim descriptions of the code diff, which add no value to the PR."
- TanStack/router `CONTRIBUTING.md` [agent] [owns]: "**AI rules**: if you are an agent, you must follow these rules". "**Do not paste LLM output verbatim into the codebase or a contribution**. Treat generated text and code as a draft".
- TanStack/query and TanStack/table `CONTRIBUTING.md` [owns]: "Do not mass-submit unrelated or low-quality AI-generated pull requests. We treat that behavior as spam and may close the pull requests, block the contributor, and report the GitHub account."
- prisma/prisma `CONTRIBUTING.md` [owns] [agent]: "We do not ask whether a PR was AI-assisted. We do verify the result." The `contrib-pr` skill "encodes the contribution flow as an agent-runnable workflow".
- pnpm/pnpm `CONTRIBUTING.md` [owns]: "We use AI coding agents ourselves and welcome contributions made with them. But you, the contributor, are responsible for what you submit — an agent's output is a draft, not a finished PR."
- getsentry/sentry-javascript `CONTRIBUTING.md` [owns]: "Use any tools you like. You're still the one who answers the review comments, so read, test, and understand every change before you submit it. We close PRs that look like unreviewed agent output."
- n8n-io/n8n `CONTRIBUTING.md` [owns]: "We use AI tools ourselves and we welcome AI-assisted contributions. The problem is not the tool. The problem is code the author cannot stand behind."
- grafana/grafana `CONTRIBUTING.md` [owns]: "Grafana's AI policy asks contributors to aim for no more than 3 open pull requests at a time."
- rollup/rollup `CONTRIBUTING.md` [owns]: "It is fine to use AI to create a pull request. In that case, you must allow maintainer edits and accept that maintainers may work on your pull request without prior discussion."
- sst/opencode `CONTRIBUTING.md` [own-words] [close]: "Automated checks flag missing templates, placeholder text, AI-generated walls of text, and missing meaningful content. You have two hours to correct a flagged issue before it closes automatically."
- mattermost/mattermost `CONTRIBUTING.md` [restrict]: "Suspected bugs found only by reading the source code, for example by an automated tool or coding agent, are generally closed."
- microsoft/playwright `CONTRIBUTING.md` [restrict]: "PRs that do not meet our quality standards or lack human oversight (including low-quality agentic submissions) will be closed without explanation."

## Configuration in the surveyed repositories

The same 107 repositories, root configuration only. These counts back [companies.md](companies.md) and [recurring-checks.md](recurring-checks.md).

- **TypeScript version** (root `package.json` or pnpm catalog, 100 repos with a declared version): 7.x 15 (Effect, RocketChat, date-fns, sentry-javascript, langchainjs, mastra, outline, tldraw, trigger.dev, trpc on `7.1.0-beta`, nitro, swr, vite, vitest, webstudio); aliased to `npm:@typescript/typescript6` 11 (TanStack/router, bluesky, docusaurus, grafana, medusa, vscode, mui, payload, AFFiNE, vercel/ai, turborepo); 6.x 37; 5.x 27; 4.x 4. `@typescript/native-preview` is a root dependency in 4 (chakra-ui, hono, modelcontextprotocol/typescript-sdk, nx).
- **Package manager** (105 root `package.json`): pnpm 67, yarn 11, npm 3, bun 2, nub 1 (zod), none declared 21.
- **Lint and format tools** (root `package.json` dependencies): ESLint 58, Prettier 53, typescript-eslint 42, Oxlint 37, Oxfmt 33, `oxlint-tsgolint` 15, Biome 9, `ultracite` 3, dprint 4. Monorepo tools: Turborepo 27, Nx 15. Package checks: knip 20, `@arethetypeswrong/cli` 12, publint 10, syncpack 5, sherif 4, dependency-cruiser 2. Git hooks: husky 43, lint-staged 40, lefthook 4.
- **Warnings as errors**: `--max-warnings 0` in root scripts 9 (hydrogen, angular-cli, apollo-client, excalidraw, gemini-cli, graphql-js, vscode-copilot-chat, mui, berry); Oxlint `--deny-warnings` 4 (Shopify/cli, workers-sdk, AFFiNE, webstudio); `--type-aware` in a root script 3 (workers-sdk, formbricks, outline). A `tsc --noEmit` or `tsc -b` root script: 29.
- **tsconfig** (75 repos with a root `tsconfig.json` or `tsconfig.base.json`; relative `extends` followed): `strict: true` 56, `false` 4 (novu, outline, neverthrow, next.js); `noUncheckedIndexedAccess` 16; `exactOptionalPropertyTypes` 9; `noImplicitOverride` 21; `noPropertyAccessFromIndexSignature` 6; `noFallthroughCasesInSwitch` 17; `noImplicitReturns` 25; `noUnusedLocals` 24; `noUnusedParameters` 18; `verbatimModuleSyntax` 12; `isolatedModules` 25; `isolatedDeclarations` 3 (graphql-js, zustand, vuejs/core); `erasableSyntaxOnly` 6; `useUnknownInCatchVariables` true 6, false 5; `noUncheckedSideEffectImports` true 4, false 4; `allowUnreachableCode: false` 10.
- **Lint rules** (82 repos with a root ESLint, Oxlint or Biome config; "named" means the rule string appears, on or off): `no-explicit-any` 41 (set to error or warn in 20); `consistent-type-imports` 34; `no-restricted-imports` 36; `no-console` 30; `ban-ts-comment` 26 (on in 11); `no-restricted-syntax` 22; `no-floating-promises` 20 (on in 16); `no-non-null-assertion` 19 (on in 8); `only-throw-error` 16; `reportUnusedDisableDirectives` 14; `await-thenable` 13; `no-unsafe-*` 11; `no-misused-promises` 10; `consistent-type-assertions` 9; `no-unnecessary-type-assertion` 9; `prefer-nullish-coalescing` 9; `switch-exhaustiveness-check` 8 (on in 5); `no-default-export` 8; `import/no-cycle` 7; `return-await` 7; a no-barrel-file rule 4; a no-enum rule 4; `eslint-comments/require-description` 4; `@nx/enforce-module-boundaries` 1. typescript-eslint's `strict-type-checked` preset 1, `recommended-type-checked` 4. Typed linting: `projectService` 11, `parserOptions.project` 9, Oxlint `typeAware` 16. Oxlint `jsPlugins` 18. A local or custom rule plugin 12.
- **Install policy**: 69 `pnpm-workspace.yaml`, 32 `.npmrc`, 11 `.yarnrc.yml`, 3 `bunfig.toml`. Counts by setting are in [recurring-checks.md](recurring-checks.md#supply-chain).

## Published TypeScript-specific agent guidance

- **Microsoft, `microsoft/typescript-skills`** (created 2026-10-21, 22 stars, last push 2026-12-11), https://github.com/microsoft/typescript-skills. README: "Skills for coding agents working with TypeScript, JavaScript, and Node.js." Six `SKILL.md` files: `typescript-project-setup`, `typescript-publish-types`, `typescript-build-references`, `typescript-strict`, `typescript-update` (listed in the README) and `typescript-report-issue` (`disable-model-invocation: true`). The `typescript-strict` skill:
  - "Fixing the diagnostics matters; silencing them does not."
  - "Do not add opt-outs to get green: no `strict: false`, `noImplicitAny: false`, `strictNullChecks: false`, `skipLibCheck` added for convenience, new `exclude` entries, narrower `include`/`files`, `transpileOnly`/`isolatedModules` test runners, or separate relaxed configs."
  - Forbidden: "New `any` (explicit, `as any`, `Record<string, any>`, `any[]`, `Function`), double assertions (`as unknown as T`), unjustified `as T` casts, and broad non-null assertions (`!`)." and "`// @ts-ignore`, `// @ts-nocheck`, and `// @ts-expect-error` used to hide diagnostics. Same for `eslint-disable` of type-safety rules."
- **Microsoft TypeScript team, issue reports**: `microsoft/TypeScript` `CONTRIBUTING.md`: "If you want to use AI to fill out the bug report form, please instead use the TypeScript Report Issue Skill". `AGENTS.md` opens with "Consult the section "Contributing to TypeScript (for Agents)" of CONTRIBUTING.md before doing any work."
- **Vercel, `AGENTS.md` for Next.js**, Jude Gao, 2026-01-27, https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals: "A compressed 8KB docs index embedded directly in `AGENTS.md` achieved a 100% pass rate, while skills maxed out at 79% even with explicit instructions telling the agent to use them." The post ships the index generator as `npx @next/codemod@canary agents-md`. formbricks' `AGENTS.md` points agents at the docs Next.js ships in `node_modules/next/dist/docs/`.
- **Matt Pocock, `mattpocock/skills`** (created 2026-02-03, 346k stars), https://github.com/mattpocock/skills: names "static types, browser access, and automated tests" as the feedback loops an agent needs (see [practitioners.md](practitioners.md#typescript-with-coding-agents)).
- **Oxc, tsrs backend post**, 2026-11-17, https://oxc.rs/blog/2026-11-17-faster-type-aware-linting-with-tsrs: ships a prompt for agents: "Evaluate Oxlint’s tsrs backend for this project: https://oxc.rs/blog/2026-11-17-faster-type-aware-linting-with-tsrs. Use the project’s package manager and keep its lint rules intact. Record current diagnostics, elapsed time, and peak memory, then set up tsrs and repeat the checks."
- **Owner.com, tsrs**, Max Schwenk, https://building.owner.com/tsrs: "For a coding agent to be maximally productive, it needs to be able to validate its work in the tightest possible loop." (see [companies.md](companies.md#ownercom)).
- **Cloudflare, Code Mode**, Kenton Varda and Sunil Pai, 2025-09-26, https://blog.cloudflare.com/code-mode/: converts MCP tools into a TypeScript API for the model to call from code (see [companies.md](companies.md#cloudflare)).
- **Effect**, "This Week in Effect – 109", 2026-03-13, https://effect.website/blog/this-week-in-effect/2026/03/13: "Effect beats plain TS for agentic coding on multiple fronts, including better token efficiency".

## Method

- **Selection.** 107 public repositories chosen by hand: the TypeScript compiler and Microsoft TypeScript repos, front-end and server frameworks, libraries named in the brief's topics (Effect, neverthrow, ts-pattern, type-fest, ts-reset, typescript-eslint), large TypeScript applications, company SDKs (Stripe, OpenAI, Anthropic, Cloudflare, Shopify, Vercel) and coding-agent tools. 97 report TypeScript as their GitHub primary language. The other 10: microsoft/TypeScript and microsoft/typescript-go (Go), next.js, sveltejs/kit, mui and rollup (JavaScript), turborepo, pnpm and sst/opencode (Rust), grafana (Go). Archived on 2026-12-13: typescript-go, vscode-copilot-chat, Shopify/polaris, Roo-Code.
- **Reading.** GitHub GraphQL `object(expression: "HEAD:<path>")`, batched, on each default branch on 2026-12-13, for the root files named above, `CONTRIBUTING.md` (root and `.github/`), PR templates, `AI_POLICY.md`, root `package.json`, `tsconfig.json`, `tsconfig.base.json`, lint configs, `pnpm-workspace.yaml`, `.npmrc`, `.yarnrc.yml` and `bunfig.toml`, plus tree listings of `.claude/`, `.agents/`, `.cursor/`, `.github/workflows/`, `.github/skills/`, `.github/instructions/` and `skills/`. A relative tsconfig `extends` was fetched from raw.githubusercontent.com.
- **Counting.** Keyword counts are regular-expression matches on file text. tsconfig flags use an anchored match (`"flag": true|false` at line start), so commented-out lines do not count. Policy classes were assigned by reading the matched lines.
- **Code search.** `gh search code` `total_count` values are GitHub's estimates and include forks, templates and non-TypeScript repos. The query `filename:AGENTS.md oxlint` failed on rate limits and has no number.

### Surveyed repositories

microsoft/TypeScript, microsoft/typescript-go, microsoft/vscode, microsoft/playwright, microsoft/fluentui, microsoft/rushstack, microsoft/vscode-copilot-chat, microsoft/vscode-eslint, angular/angular, angular/angular-cli, angular/components, vercel/next.js, vercel/ai, vercel/swr, vercel/turborepo, facebook/lexical, facebook/docusaurus, sveltejs/kit, vuejs/core, vitejs/vite, vitest-dev/vitest, nuxt/nuxt, nuxt/ui, remix-run/react-router, withastro/astro, solidjs/solid, QwikDev/qwik, unjs/nitro, TanStack/query, TanStack/router, TanStack/table, trpc/trpc, colinhacks/zod, prisma/prisma, drizzle-team/drizzle-orm, typeorm/typeorm, nestjs/nest, honojs/hono, elysiajs/elysia, supabase/supabase, calcom/cal.com, n8n-io/n8n, excalidraw/excalidraw, tldraw/tldraw, mui/material-ui, chakra-ui/chakra-ui, radix-ui/primitives, shadcn-ui/ui, storybookjs/storybook, apollographql/apollo-client, graphql/graphql-js, reduxjs/redux-toolkit, pmndrs/zustand, mobxjs/mobx, Effect-TS/effect, typescript-eslint/typescript-eslint, rollup/rollup, nrwl/nx, pnpm/pnpm, yarnpkg/berry, cloudflare/workers-sdk, cloudflare/agents, stripe/stripe-node, Shopify/polaris, Shopify/hydrogen, Shopify/cli, getsentry/sentry-javascript, grafana/grafana, backstage/backstage, RocketChat/Rocket.Chat, outline/outline, immich-app/immich, directus/directus, strapi/strapi, payloadcms/payload, medusajs/medusa, twentyhq/twenty, novuhq/novu, documenso/documenso, formbricks/formbricks, triggerdotdev/trigger.dev, inngest/inngest-js, langchain-ai/langchainjs, openai/openai-node, anthropics/anthropic-sdk-typescript, modelcontextprotocol/typescript-sdk, google-gemini/gemini-cli, sst/opencode, cline/cline, continuedev/continue, RooCodeInc/Roo-Code, mastra-ai/mastra, ionic-team/ionic-framework, expo/expo, react-navigation/react-navigation, mermaid-js/mermaid, apache/echarts, pixijs/pixijs, date-fns/date-fns, sindresorhus/type-fest, total-typescript/ts-reset, gvergnaud/ts-pattern, supermacro/neverthrow, toeverything/AFFiNE, webstudio-is/webstudio, bluesky-social/social-app, mattermost/mattermost.

## Coverage limits

- The sample was chosen by hand and is weighted toward popular open-source projects. It says nothing about private company repositories.
- Only root files are read. Nested `AGENTS.md` files, per-package `tsconfig.json` files, package-scoped `extends` and nested lint configs are not counted, so flag and rule counts are floors.
- A keyword match is a mention. "Named" lint rules include rules set to `off`.
- Workflow bodies were read for vitest `ai-policy.yml` and vuejs/core `agentscan.yml` only; other workflow purposes are inferred from file names.
- Policies change often; several PR templates and `AGENTS.md` files were edited within weeks of the snapshot.
