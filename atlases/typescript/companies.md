# Company practices

What companies publish about their TypeScript quality practice: posts, style guides, migration write-ups and open-source configurations. Sources were read on 2026-12-13. Quotes are verbatim from the cited pages. Configuration facts come from each repository's default branch on 2026-12-13; "root config" means the root `tsconfig.json`, `tsconfig.base.json`, root lint config or root `package.json`, and relative `extends` targets were followed. "Not published" means the public sources say nothing on that point.

## Summary

1. Migration write-ups describe the same move: convert first, suppress the remaining errors, then pay the suppressions down. Stripe (37,000 `@ts-expect-error` after converting 3.7 million lines), Airbnb (`$TSFixMe` alias for `any`), Yelp (about 6,000 `@ts-expect-error` across 1.4 million lines) and Airtable (`@ts-ignore` upgraded to `@ts-expect-error`) state their counts or methods. Yelp's stated rule was to avoid "bulk-inserting “typecheck ignore” comments".
2. Flow-to-TypeScript moves are published by Stripe, Airtable, Yelp, Atlassian (react-beautiful-dnd) and Khan Academy (the `flow-to-ts` codemod). Meta keeps Flow for its own code and made React Native's new-app template TypeScript in 0.71 (2023-01-03). Figma moved its Skew code to TypeScript with a transpiler (2024-05-01).
3. Strict mode as a fixed platform default is stated by Bloomberg (generated `tsconfig`, strict on, `isolatedModules` enforced) and, since TypeScript 6.0 (2026-03-23), by the compiler itself: `strict` is `true` by default.
4. The Go-native TypeScript 7.0 shipped on 2026-07-08 without a programmatic API. Tools that need the API (typescript-eslint, Volar-based tooling) stay on 6.0; Microsoft publishes `@typescript/typescript6` for side-by-side use. In the surveyed repositories, 11 alias `typescript` to that package and 15 pin a 7.x compiler (see [agents.md](agents.md) for the survey).
5. Lint is moving to Rust- and Go-based engines in company repos: VoidZero names Shopify, Airbnb and Mercedes-Benz as Oxlint users (2025-06-10); Cloudflare's workers-sdk, Shopify's cli and hydrogen, Vercel's AI SDK and Sentry's JavaScript SDK lint with Oxlint; VS Code converts its ESLint config for Oxlint. Cloudflare and VoidZero took over `tsrs`, a Rust port of the TypeScript checker, in October 2026.
6. Companies that ban patterns in public configs or agent files ban `as any` (Vercel Next.js `@next/internal/no-as-any`, VS Code `local/code-no-any-casts`), bare `as` (Prisma `blindCast`), non-null assertions (Shopify hydrogen, Cloudflare workers-sdk), `@ts-ignore` and its variants (Google style guide) and default exports (Google style guide, Supabase).
7. Release-age delays for npm dependencies appear in company repositories as pnpm `minimumReleaseAge` (OpenAI 8 days, Microsoft VS Code and Meta Docusaurus 7 days, Vercel Next.js 2 days, Cloudflare and Anthropic 1 day), Yarn `npmMinimalAgeGate` (Microsoft Fluent UI 7 days) and a custom check (Microsoft Playwright, 7 days).
8. Two companies tie TypeScript to coding agents in published data: GitHub's Octoverse 2025 links TypeScript becoming the most used language on GitHub (August 2025) to "agent-assisted coding", and Yelp reports "LLMs are better at handling TypeScript code than Flow". Vercel measured agent pass rates on Next.js tasks with an `AGENTS.md` docs index (100%) against skills (up to 79%).

## Microsoft (TypeScript team, VS Code, Playwright, Fluent UI)

- **"A 10x Faster TypeScript"**, Anders Hejlsberg, 2025-03-11, https://devblogs.microsoft.com/typescript/typescript-native-port/
  - "The native implementation will **drastically improve editor startup, reduce most build times by 10x, and substantially reduce memory usage**."
  - Names: "TypeScript 6 (JS) and TypeScript 7 (native)"; codenames "Strada" and "Corsa".
- **"Announcing TypeScript 6.0"**, Daniel Rosenwasser, 2026-03-23, https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/
  - "**`strict` is now `true` by default**: The appetite for stricter typing continues to grow, and we’ve found that most new projects want `strict` mode enabled."
  - Other new defaults: `module` `esnext`, a floating `target` (`es2025` at release), `noUncheckedSideEffectImports` `true`, `libReplacement` `false`, `types` `[]`. On `types`: "Many projects we’ve looked at have improved their build time anywhere from 20-50% just by setting `types` appropriately."
- **"Announcing TypeScript 7.0"**, Daniel Rosenwasser, 2026-07-08, https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/
  - "TypeScript 7 brings native code speed, shared memory multithreading, and a number of new optimizations that typically yield speedups between 8x and 12x on full builds."
  - "TypeScript 7.0 adopts 6.0’s new defaults, and provides hard errors in the face of any flags and constructs deprecated in TypeScript 6.0." `stableTypeOrdering` "is `true` by default, and cannot be turned off".
  - "While TypeScript 7.0 is here, it does not ship with an API." The compatibility package `@typescript/typescript6` provides `tsc6` and re-exports the 6.0 API; the post shows `"typescript": "npm:@typescript/typescript6@^6.0.2"` for tools "like typescript-eslint".
  - Named testers: "Bloomberg, Canva, Figma, Google, Lattice, Linear, Miro, Notion, Sentry, Slack, Vanta, Vercel, VoidZero, and more".
  - Vue, MDX, Astro and Svelte workflows "will need to continue using TypeScript 6.0 for now".
- **"Announcing TypeScript 7.1 RC"**, Daniel Rosenwasser, 2026-12-04, https://devblogs.microsoft.com/typescript/announcing-typescript-7-1-rc/: "TypeScript 7.1 ships a new API", split into entry points such as `typescript/sync`. npm `latest` was still 7.0.2 on 2026-12-13.
- **Repository moves** (GitHub API, 2026-12-13): `microsoft/TypeScript` reports Go as its primary language, and its `AGENTS.md` says "Most development on the codebase is in Go." `microsoft/typescript-go` is archived (last push 2026-08-31).
- **"Iterating faster with TypeScript 7"**, VS Code Team, 2026-06-26, https://code.visualstudio.com/blogs/2026/06/26/iterating-faster-with-ts-7
  - Type-checking the main source: `tsc --noEmit -p src/tsconfig.json` 36 seconds on TS 6.0, `tsgo --noEmit -p src/tsconfig.json` 5 seconds on TS 7.
  - "Adopting TypeScript 7 as the default (February 2026)". Bundling moved from webpack to esbuild during the migration.
  - `npm run watch`: "around 80 seconds" on TS 6, "just over 20 seconds" on TS 7, "a whole minute saved in normal development and agent-assisted iteration".
- **OSS configs** (read 2026-12-13):
  - `microsoft/vscode` `eslint.config.js` registers 61 `local/` rules, among them `local/code-no-any-casts`, `local/code-no-dangerous-type-assertions`, `local/code-layering` and `local/code-import-patterns`. `oxlint.config.ts`: "oxlint runs the rules of eslint.config.js, converted when oxlint loads this file." `pnpm-workspace.yaml`: `minimumReleaseAge: 10080`, `strictDepBuilds: true`. `package.json` aliases `typescript` to `npm:@typescript/typescript6@^6.0.2`.
  - `microsoft/playwright` `AGENTS.md`: its `flint` command runs "check-dependency-age (every version in `package-lock.json` must be at least 7 days old, unless only a newer version fixes an advisory of" (cut at about 300 characters). Imports are declared per directory in `DEPS.list`; "Files marked `"strict"` can only import what is explicitly listed."
  - `microsoft/fluentui` `.yarnrc.yml`: `npmMinimalAgeGate: 7d`, `enableScripts: false`.
- **Agent guidance**: `microsoft/typescript-skills` (created 2026-10-21) holds six skills, including `typescript-strict` and `typescript-report-issue`. See [agents.md](agents.md#published-typescript-specific-agent-guidance).

## Google

- **Google TypeScript Style Guide**, https://google.github.io/styleguide/tsguide.html (undated page, read 2026-12-13)
  - `any`: "**Consider *not* to use `any`.**" It calls `any` "dangerous - it can mask severe programming errors".
  - Assertions: "Type assertions (`x as SomeType`) and non-nullability assertions (`y!`) are unsafe." and "you *should not* use type and non-nullability assertions without an obvious or explicit reason for doing so." Double assertions go through `unknown`.
  - Suppressions: "Do not use `@ts-ignore` nor the variants `@ts-expect-error` or `@ts-nocheck`."
  - Exports and modules: "Do not use default exports." "Your code *must not* use the `namespace Foo { ... }` construct." "Code *must not* use `const enum`".
  - Switches: "All `switch` statements *must* contain a `default` statement group, even if it contains no code." Fallthrough of non-empty cases is "enforced by the compiler".
- **gts** (`google/gts`, 5.3k stars, last push 2026-01-21, not archived): "TypeScript style guide, formatter, and linter." README: "Under the covers, we use eslint to enforce the style guide and provide automated fixes, and prettier to re-format code." It also "Adds an opinionated `tsconfig.json`".
- **OSS config** (read 2026-12-13): `google-gemini/gemini-cli` lints with `eslint . --cache --max-warnings 0`. Its root `tsconfig.json` sets `noPropertyAccessFromIndexSignature`, `noImplicitOverride`, `verbatimModuleSyntax` and `strictNullChecks`; its ESLint config names `no-floating-promises`, `no-unsafe-*`, `no-explicit-any` and `no-default-export`.
- Google is among the named TypeScript 7 testers (TypeScript 7.0 post above).

## Meta

- **React Native**, "First-class Support for TypeScript", Luna Wei and Nick Gerleman, 2023-01-03, https://reactnative.dev/blog/2023/01/03/typescript-first: "Starting with 0.71, when you create a new React Native app via the React Native CLI you'll get a TypeScript app by default!"
- **Flow** remains Meta's own type checker (Stripe's post below calls it "an optional type system for JavaScript developed at Meta"). `facebook/lexical`'s `AGENTS.md` lists `pnpm run ci-check` as "Run all checks (TypeScript, Flow, Prettier, ESLint)".
- **OSS configs** (read 2026-12-13): `facebook/docusaurus` `pnpm-workspace.yaml` sets `minimumReleaseAge: 10080 # 7 days in minutes`, `minimumReleaseAgeStrict: true`, `trustPolicy: no-downgrade`, `blockExoticSubdeps: true` and `strictDepBuilds: true`; its root tsconfig sets `noUncheckedIndexedAccess` and `erasableSyntaxOnly`. Its `AGENTS.md`: "Always disclose the usage of AI in any communication (commits, PR, comments, issues, etc.) by adding an `(AI-assisted)` text to all messages." `facebook/lexical` sets `minimumReleaseAge: 10080`.

## Vercel

- **"AGENTS.md outperforms skills in our agent evals"**, Jude Gao, 2026-01-27, https://vercel.com/blog/agents-md-outperforms-skills-in-our-agent-evals
  - "A compressed 8KB docs index embedded directly in `AGENTS.md` achieved a 100% pass rate, while skills maxed out at 79% even with explicit instructions telling the agent to use them."
  - "In 56% of eval cases, the skill was never invoked." Baseline without docs: 53%.
  - The index line reads "IMPORTANT: Prefer retrieval-led reasoning over pre-training-led reasoning".
- **Next.js** (`vercel/next.js`, read 2026-12-13):
  - `AGENTS.md`: "Don't add `as any` casts; `@next/internal/no-as-any` rejects them. Fix the type, narrow the value with a runtime check, or use `satisfies`. Switching to `as unknown as T` or `@ts-expect-error` hides the same problem."
  - `@next/internal/require-disable-reason` "rejects a missing or vague reason" on a disable comment. Existing casts carry `// TODO(as-any): pre-existing cast, not yet reviewed`.
  - Other in-repo rules: `@next/internal/no-ambiguous-jsx`, `@next/internal/typechecked-require`. `pnpm-workspace.yaml`: `minimumReleaseAge: 2880 # 48 hrs`, `blockExoticSubdeps: true`. Root tsconfig sets `"strict": false`.
- **AI SDK** (`vercel/ai`): lints with Oxlint and `ultracite`; `AGENTS.md`: "Type-aware rules (e.g. `typescript/no-unnecessary-type-assertion`) need built packages". `minimumReleaseAge: 4320 # 3 days`.
- **SWR** pins `typescript` 7.0.2; **Turborepo** aliases `typescript6` and names `import/no-cycle` and a no-barrel rule.
- **Turborepo boundaries**, https://turborepo.com/docs/reference/boundaries (lastUpdated 2026-12-11): "Experimental". It reports "Importing a file outside of the package's directory" and "Importing a package that is not specified as a dependency in the package's `package.json`", and supports tag rules.
- **`@vercel/style-guide`**: not checked; no current status recorded.

## Cloudflare

- **"Code Mode: the better way to use MCP"**, Kenton Varda and Sunil Pai, 2025-09-26, https://blog.cloudflare.com/code-mode/: "Convert the MCP tools into a TypeScript API, and then ask an LLM to write code that calls that API." "Perhaps this is because LLMs have an enormous amount of real-world TypeScript in their training set, but only a small set of contrived examples of tool calls."
- **"Introducing tsrs: a Port of TypeScript to Rust"**, 2026-10-20, https://blog.cloudflare.com/typescript-rust-port/: "`tsrs` is up to 8x faster and uses \~70% less memory compared to TypeScript 7.0 when using the same number of type check workers". On why now: "frontier AI models can now do large-scale ports almost independently in a matter of days."
- **OSS configs** (read 2026-12-13):
  - `cloudflare/workers-sdk`: `check:lint` is `oxlint --deny-warnings --type-aware`; `pnpm-workspace.yaml` sets `minimumReleaseAge: 1440` and `blockExoticSubdeps: true`. `AGENTS.md`: "Keep TypeScript strictly typed. Avoid `any`, non-null assertions, and floating promises." Pull requests are limited to vouched collaborators (see [agents.md](agents.md#ai-contribution-policies)).
  - `cloudflare/agents` `AGENTS.md`: "`no-explicit-any: "error"` — never use `any`, use `unknown` and narrow" and "`verbatimModuleSyntax: true` — use explicit `import type` for type-only imports". `minimumReleaseAge: 1440`.

## Stripe

- **"Migrating millions of lines of code to TypeScript"**, Andrew Lunny, 2022-05-20, https://stripe.com/blog/migrating-to-typescript
  - "On Sunday March 6, we migrated Stripe’s largest JavaScript codebase (powering the Stripe Dashboard) from Flow to TypeScript. In a single pull request, we converted more than 3.7 million lines of code."
  - Base: Airtable's codemod, extended "to suppress errors in the generated code, using TypeScript’s @ts-expect-error comment".
  - "An initial pass on the Dashboard codebase created over 97,000 error suppressions. With our iterative approach to updating the codemod, we were able to get that number down to 37,000, or about one per thousand lines of code. For comparison, the Flow code had about 5,000 error suppressions."
  - Type coverage: "TypeScript reported higher coverage than Flow even with these suppressions."
- **OSS config**: `stripe/stripe-node` declares `typescript` `^4.9.4` and sets `noImplicitAny` in the root config.

## Shopify

- **Oxlint 1.0 announcement** (VoidZero, below): "**Shopify**, where the front-end platform team uses Oxlint in the Shopify admin console."
- **"Reusing Code with React Native Packages at Shopify"**, 2021-09-29, https://shopify.engineering/react-native-packages-shopify: "We extract TypeScript, Babel, Jest, and ESLint configs to the root level to ensure consistent configuration across the packages." CI runs "build, test, run, type check, and lint" for a package with updates.
- **OSS configs** (read 2026-12-13):
  - `Shopify/cli`: `oxlint --config oxlint.json --deny-warnings --report-unused-disable-directives`, with `oxlint-tsgolint` installed; tsconfig sets `noUncheckedIndexedAccess`. `AGENTS.md`: "If the generated code would fail a lint check, refactor the code until it no longer fails the lint check."
  - `Shopify/hydrogen`: `oxlint --max-warnings=0`; names `switch-exhaustiveness-check`, `consistent-type-assertions`, `no-non-null-assertion` and `import/no-cycle`. `AGENTS.md`: "Non-null assertions (`!`) are still forbidden in tests. Use an assertion helper instead so failures include a useful message."
  - `Shopify/polaris` is archived (last push 2026-09-11).

## Airbnb

- **"ts-migrate: A tool for migrating to TypeScript at scale"**, Sergii Rudenko, 2020-08-18, https://medium.com/airbnb-engineering/ts-migrate-a-tool-for-migrating-to-typescript-at-scale-cd23bfeb5cc
  - "TypeScript is the official language of frontend web development at Airbnb."
  - "\~86% of our 6M-line frontend monorepo has been converted to TypeScript".
  - "We introduced custom aliases for `any` type — `$TSFixMe` and for the function type — `$TSFixMeFunction = (…args: any[]) => any;`. Even though the best practice is to avoid `any` type, using it helped us simplify the migration process and made it clear which types should be revisited."
- **Oxlint 1.0 announcement** (below): "**Airbnb**, where they use multi-file analysis oxc/no-barrel-file and import/no-cycle on their 126,000+ files, which completes in 7s on CI. ESLint's implementation of these rules times out."

## Bloomberg

- **"10 Insights from Adopting TypeScript at Scale"**, Rob Palmer, 2020-11-09, https://www.bloomberg.com/company/stories/10-insights-adopting-typescript-at-scale
  - Scale: "more than 50 million lines of JS code".
  - Platform defaults: "This allows us to encourage and enforce best practices, such as defaulting to TypeScript’s “strict mode,” as well as ensuring global invariants. For example, we guarantee that all published types are modular rather than global."
  - Insight 3: "we made our toolchain responsible for generating `tsconfig` at build time with “ideal” settings." `strict` on, `isolatedModules` enforced. On per-project strictness: "we chose to deprecate the flexibility on strictness modes in favour of having consistent configs for all projects."
  - Insight 2: they type-check the whole corpus against TypeScript betas and RCs before upgrading; "we have been able to keep the entire codebase on the latest version of TypeScript."
- Named TypeScript 7 tester (TypeScript 7.0 post above).

## Figma

- **"The evolution of Figma’s mobile engine: Compiling away our custom programming language"** (first published as "Figma’s journey to TypeScript"), Brandon Lin, 2024-05-01, https://www.figma.com/blog/figmas-journey-to-typescript-compiling-away-our-custom-programming-language/
  - "We recently finished migrating all Skew code at Figma to TypeScript".
  - A Skew-to-TypeScript transpiler let both run during the migration: "we couldn’t afford to interrupt developer velocity to rewrite the entire codebase."
  - In 2020, "benchmarks indicated that loading Figma prototypes would’ve been nearly twice as slow using TypeScript in Safari".

## Slack

- **"TypeScript at Slack"**, Felix Rieseberg, 2017-04-11, https://slack.engineering/typescript-at-slack/: "we were surprised by the number of small bugs we found when converting our code." Before a push, "Git first runs the whole codebase against TypeScript’s compiler".
- Named TypeScript 7 tester.

## Airtable

- **"The continual evolution of Airtable’s codebase: Migrating a million lines of code to TypeScript"**, Caleb Meredith and Andrew Wang, 2021-04-26, https://medium.com/airtable-eng/the-continual-evolution-of-airtables-codebase-migrating-a-million-lines-of-code-to-typescript-612c008baf5c
  - Guiding principle "Don’t reduce type safety": "annotating all these function parameters with `any` was unacceptable", so the codemod runs `flow type-at-pos` for unannotated parameters.
  - Follow-up: "upgraded all our `// @ts-ignore` comments to `// @ts-expect-error` after TypeScript 3.9 was released."
  - Codemod: `Airtable/typescript-migration-codemod`, later the base of Stripe's migration.

## Yelp

- **"Migrating a Large Flow Monorepo to TypeScript"**, Shawn Walton, 2026-08-04, https://engineeringblog.yelp.com/2026/08/migrating-a-large-flow-monorepo-to-typescript.html
  - "Our North Star was maintaining and growing trust in our typechecking. That meant avoiding “temporarily” disabling typechecking and bulk-inserting “typecheck ignore” comments".
  - "we migrated 1.4 million source lines of code (SLoC) to TypeScript over the course of three years and seven months". "The final code only had around 6,000 `@ts-expect-error` directives". "The overall type coverage is 96.44%, significantly higher than the 83.15% we had with Flow."
  - "We also found that LLMs are better at handling TypeScript code than Flow due to a much larger training set available online." Moving off Flow let them adopt `@typescript-eslint`.

## Sentry

- **"Slow and Steady: Converting Sentry’s Entire Frontend to TypeScript"**, Priscila Oliveira and Mark Story, 2021-04-12, https://blog.sentry.io/slow-and-steady-converting-sentrys-entire-frontend-to-typescript/: "Recently, Sentry converted 100% of its frontend React codebase from JavaScript to TypeScript. This year-long effort spanned over a dozen members of the engineering team, 1,100 files, and 95,000 lines of code." "Our most controversial decision was agreeing to not undergo any other major refactors until the code base was converted 100% to TypeScript."
- **OSS config**: `getsentry/sentry-javascript` pins `typescript` `~7.0.2` and runs Oxlint with `oxlint-tsgolint`. `AGENTS.md`: "Use `pnpm run lint` (Oxlint) and `pnpm run format` (Oxfmt). Never run ESLint or Prettier, and never add their config files."

## Etsy

- **"Etsy’s Journey to TypeScript"**, 2021-11-08, https://codeascraft.com/2021/11/08/etsys-journey-to-typescript/. The page returned a bot challenge (HTTP 403) on 2026-12-13; facts here come from the post's author on Hacker News (bichiliad, item 29240789, 2021-11-17):
  - "We still typecheck and build in different steps due to speed; we can build our JS much faster than TS can with Babel + Webpack." (29250684)
  - "We've been a bit apprehensive about using `as` in the codebase in general" (29250944)

## Atlassian

- `atlassian/react-beautiful-dnd` issue #982, Alex Reardon, 2018-12-04: "At Atlassian we consolidating on a single type system: `TypeScript`." No Jira-frontend migration post was found.

## Khan Academy

- `Khan/flow-to-ts` README (read 2026-12-13): "The goal of this project is to provide a tool that can translate 95% of Flow to TypeScript while maintaining a high percentage of the existing type information. We don't want to convert code and end up with everything using `any`."

## Palantir

- **"TSLint in 2019"**, 2019-02-19, https://medium.com/palantir/tslint-in-2019-1a144c2317a9: Palantir, "the creator and primary maintainer of TSLint", is "committed to support the convergence of TSLint and ESLint".

## GitHub

- **"Octoverse: A new developer joins GitHub every second as AI leads TypeScript to #1"**, 2025-10-28 (updated 2026-02-28), https://github.blog/news-insights/octoverse/octoverse-a-new-developer-joins-github-every-second-as-ai-leads-typescript-to-1/: "for the first time, TypeScript overtook both Python and JavaScript in August 2025 to become the most used language on GitHub". "Its rise illustrates how developers are shifting toward typed languages that make agent-assisted coding more reliable in production."

## VoidZero and the Oxc project

- **"Announcing Oxlint 1.0"**, Boshen Chen and Cameron Clark, 2025-06-10, https://voidzero.dev/posts/announcing-oxlint-1-stable: "a 50\~100x performance improvement over ESLint, support for over 500 ESLint rules". Adopters named: Shopify, Airbnb and Mercedes-Benz (quotes in those sections), plus Bun and Preact.
- **Type-aware linting**: technical preview 2025-08-17 (https://oxc.rs/blog/2025-08-17-oxlint-type-aware); alpha with 43 rules 2025-12-08 (https://oxc.rs/blog/2025-12-08-type-aware-alpha); stable 2026-07-22 (https://oxc.rs/blog/2026-07-22-type-aware-linting-stable): "This release tracks TypeScript v7.0.2 and brings tsgolint to 59 of typescript-eslint's 61 type-aware rules." The same post: "tsgolint was 12 to 18 times faster than ESLint with typescript-eslint across four large TypeScript codebases".
- **tsrs backend**, 2026-11-17, https://oxc.rs/blog/2026-11-17-faster-type-aware-linting-with-tsrs: "Teams at Cloudflare, Owner.com and OpenAI are already using it for type-aware linting." "tsrs enables up to 7x faster and a 75% reduction in memory, shortening feedback loops in editors, CI, and agent workflows."

## Mercedes-Benz.io

- **"How can modern tooling save Mercedes-Benz.io engineering time?"**, Bernardo Oliveira, 2025-05-16, https://www.mercedes-benz.io/blog/2025-05-16-how-can-modern-tooling-save-mercedes-benz-io-engineering-time: "On the linting side, moving to Oxlint, we saw a whopping average of 71% reduction and reaching up to 97% reduction."

## Owner.com

- **"tsrs"**, Max Schwenk, October 2026 (addendum dated 2026-11-14), https://building.owner.com/tsrs
  - "A Rust port of TypeScript, written entirely by agents, cut our typecheck from 80 seconds to 7."
  - "For a coding agent to be maximally productive, it needs to be able to validate its work in the tightest possible loop. At Owner that means lint, typecheck and format have to run on a laptop, CI, a cloud sandbox, wherever the agent runs."
  - Their backend is "about 37,000 TypeScript files typechecked as one Program"; on TypeScript 7.0 a single-threaded check "needed **19 GiB of memory** and **80 seconds of wall time**".
  - The `tsrs` repository's `AGENTS.md` sets a bar: "A change lands only if it reduces single-threaded instructions by at least 1%, wall time by 2% or peak memory by 5%, with byte-identical output."

## OpenAI and Anthropic (SDK repositories)

- `openai/openai-node` (read 2026-12-13): root tsconfig sets `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noPropertyAccessFromIndexSignature` and `noImplicitOverride`. `pnpm-workspace.yaml`: `minimumReleaseAge: 11520` (8 days), `minimumReleaseAgeStrict: true`, `trustPolicy: no-downgrade`, `strictDepBuilds: true`, `blockExoticSubdeps: true`. `AGENTS.md`: "Do not disguise code or weaken fixtures to evade rules."
- `anthropics/anthropic-sdk-typescript` (read 2026-12-13): root tsconfig sets `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noPropertyAccessFromIndexSignature` and `noImplicitOverride`; `minimumReleaseAge: 1440`. `CLAUDE.md`: "When the checker is the one that is wrong, use `@ts-expect-error` with a reason, not `@ts-ignore`, so the suppression fails when it's no longer needed."

## Other companies with public TypeScript repositories

- **Prisma** (`prisma/prisma` `AGENTS.md`): "No bare `as` in production code. Use `blindCast<T, "Reason">` or `castAs<T>` from `@internal/utils/casts`". "The `no-bare-cast` plugin + CI ratchet enforce no per-PR cast increases." Also "Never use `any`." and "Never suppress biome lints."
- **Supabase** (`supabase/supabase` `AGENTS.md`): "Every PR runs typecheck, lint, `oxfmt`, and typos checks, plus path-filtered test/build workflows, lint ratchets (warning counts cannot increase)". "Named exports only (default exports only where a framework requires them; lint-enforced)."
- **Grafana Labs** (`grafana/grafana`): aliases `typescript6` and sets `minimumReleaseAge: 4320`. Its `CONTRIBUTING.md`: "Grafana's AI policy asks contributors to aim for no more than 3 open pull requests at a time."
- **Bluesky** (`bluesky-social/social-app`): Oxlint with type-aware rules; `pnpm-workspace.yaml` sets `trustPolicy: 'no-downgrade'` and `trustPolicyIgnoreAfter: 10080`.
- **n8n** (`n8n-io/n8n` `AGENTS.md`): "**NEVER use `any` type** - use proper types or `unknown`" and "**Avoid type casting with `as`** - use type guards or type predicates instead (except in test code where `as` is acceptable)".
- **Nx / Nrwl**: module boundaries by project tags, https://nx.dev/docs/features/enforce-module-boundaries: "You can declaratively define constraints using project tags". In the survey only `nrwl/nx` names `@nx/enforce-module-boundaries` in its root ESLint config.
- **Canva**: "We Put Half a Million files in One git Repository", Anh Le, 2022-06-16, https://www.canva.dev/blog/engineering/we-put-half-a-million-files-in-one-git-repository-heres-what-we-learned/: the monorepo builds with Bazel, and frontend pages modularize less well "due to various reasons like typescript configurations, the way our linting is set up". No written TypeScript lint post was found.

## Not published

No TypeScript lint, strictness or migration post was found for Discord, Linear, Notion, Lattice, Miro or Vanta. Linear, Notion, Lattice, Miro and Vanta appear only as named TypeScript 7 testers, and Vanta's speedup ("up to 9x faster on one of their biggest projects") is cited by the TypeScript team from a Bluesky post. Atlassian has no published Jira migration write-up beyond the 2018 issue above.

## Coverage limits

- Company configurations come from open-source repositories. Internal monorepo settings can differ and are not published.
- Talks are covered only where a written page exists. YouTube talks were not transcribed.
- The Etsy post could not be read directly (bot challenge); its facts come from the author's Hacker News comments.
