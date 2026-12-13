# Practitioner sources

Posts, talks, docs and tutorials by practitioners and tool maintainers, outside the company sections in [companies.md](companies.md). Sources were read on 2026-12-13. Quotes are verbatim. Discussion threads are from Hacker News only, cited by item id; Reddit, Lobsters, X and Bluesky are not covered. Talks are covered only where a written page or transcript exists.

## Strictness flags and compiler defaults

- **TypeScript team, Daniel Rosenwasser, "Announcing TypeScript 6.0"**, 2026-03-23, https://devblogs.microsoft.com/typescript/announcing-typescript-6-0/: "**`strict` is now `true` by default**". Also new defaults for `noUncheckedSideEffectImports` (`true`) and `types` (`[]`). "If you were relying on the previous default of `false`, you’ll need to explicitly set `"strict": false` in your `tsconfig.json`."
- **TypeScript team, "Announcing TypeScript 7.0"**, 2026-07-08, https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/: 7.0 keeps 6.0's defaults and turns 6.0 deprecations into hard errors. Code that compiles on 6.0 "with the `stableTypeOrdering` flag on, and without any `ignoreDeprecations` flag set" is expected to compile identically.
- **Matt Pocock (Total TypeScript), "The TSConfig Cheat Sheet"**, https://www.totaltypescript.com/tsconfig-cheat-sheet (undated page, read 2026-12-13)
  - "Here are the strictness options I recommend for all projects": `strict`, `noUncheckedIndexedAccess`, `noImplicitOverride`.
  - On `noUncheckedIndexedAccess`: "This is a great way to prevent runtime errors, and should *really* be included in `strict`."
  - The `tsconfig/bases` strictest set includes "lots of rules which I consider too 'noisy', like `noImplicitReturns`, `noUnusedLocals`".
  - Base options shown: `isolatedModules: true`, `verbatimModuleSyntax: true` ("forces you to use `import type` and `export type`").
- **Dan Vanderkam (Effective TypeScript), "The Seven Sources of Unsoundness in TypeScript"**, 2021-05-06, https://effectivetypescript.com/2021/05/06/unsoundness/
  - The seven: `any`, type assertions, object and array lookups, inaccurate type definitions, variance and arrays, function calls that don't invalidate refinements, and "There Are Five Turtles".
  - On `any`: "It depends how disciplined you are about not using `any`! But built-ins like `JSON.parse` that return `any` make it hard to avoid entirely."
  - On lookups: "If you'd like TypeScript to try, there's a `noUncheckedIndexedAccess` option. If you turn it on, it finds the error in the first example but also flags perfectly valid code".
- **Kent C. Dodds, Fire-side chat, React Summit Remote Edition 2021** (transcript), https://gitnation.com/contents/fire-side-chat-with-kent-c-dodds: "I recommend starting with loose TypeScript and gradually adding stricter rules over time." "So I would not turn on strict mode. It's actually similar to adding ESLint to a project that's never had linting."
- **Kent C. Dodds, "Get a catch block error message with TypeScript"**, 2021-10-28, https://kentcdodds.com/blog/get-a-catch-block-error-message-with-typescript: "don't dismiss a compilation error or warning from TypeScript just because you think it's impossible or whatever."

## `any`, casts and suppressions

- **Josh Goldberg (typescript-eslint), "Avoiding `any`s with Linting and TypeScript"**, 2025-01-21, https://typescript-eslint.io/blog/avoiding-anys
  - "`@typescript-eslint/no-explicit-any` reports on any instance of the `any` type written in your source code."
  - "`@typescript-eslint/no-explicit-any`'s rule reports include a suggestion fixer that switches the explicit `any` to `unknown`."
  - The post also covers `no-unsafe-function-type` and the `no-unsafe-*` family, which track `any` values that come from other code.
- **Matt Pocock, ts-reset**, https://www.totaltypescript.com/ts-reset: "without ts-reset", "`.json` (in fetch) and `JSON.parse` both return `any`"; "with ts-reset", they "return `unknown`".
- **Anthony Fu, "Why I don't use Prettier"**, 2022-10-01, https://antfu.me/posts/why-not-prettier: "If you have ever come across my open source projects, you might find that I rarely use Prettier to format the source code." The post points to his `@antfu/eslint-config` as the alternative setup.

## Branded types, exhaustiveness and errors as values

- **Matt Pocock, "Four Essential TypeScript Patterns You Can't Work Without"**, https://www.totaltypescript.com/four-essential-typescript-patterns (undated, read 2026-12-13): the first pattern is branded types, `type Password = Brand<string, ‘Password’>;`. "Branded types let you assign different ‘labels’ to values."
- **Gabriel Vergnaud, ts-pattern** (README, read 2026-12-13): "The exhaustive Pattern Matching library for TypeScript". "Exhaustiveness checking ensures you haven’t forgotten **any possible case**" via `.exhaustive()`.
- **neverthrow** (`supermacro/neverthrow` README, read 2026-12-13): "Encode failure into your program." "This package contains a `Result` type that represents either success (`Ok`) or failure (`Err`)."
- **Effect, "Why Effect?"**, https://effect.website/docs/getting-started/why-effect/ (read 2026-12-13): "Effect’s major unique insight is that we can use the type system to track **errors** and **context**, not only **success** values". "With this approach, the function no longer throws exceptions. Instead, errors are handled as values".

## Floating promises and type-aware linting

- **Josh Goldberg, "Typed Linting: The Most Powerful TypeScript Linting Ever"**, 2024-09-30, https://typescript-eslint.io/blog/typed-linting
  - Uses `no-floating-promises` as the example of a rule that needs types.
  - "Linting with type information comes with two drawbacks: configuration complexity and a performance penalty."
  - "it is inevitable that typed linting will slow your linting down to roughly the speed of type checking your project."
- **Josh Goldberg, "Announcing typescript-eslint v8"**, 2024-07-31, https://typescript-eslint.io/blog/announcing-typescript-eslint-v8: "The biggest new feature added in this version is the stability of our new "project service"."
- **typescript-eslint and TypeScript 7**: issue #12518 (opened 2026-07-08), maintainer kirkwaiblinger: "typescript-eslint isn't compatible with TS 7 at this time, because there is no TS 7 API at this time. There is nothing we can do about this until TS 7 provides an API." Tracking issue #10940, "Enhancement: Use TS 7 (tsgo / typescript-go) for type information". On npm (2026-12-13), `typescript-eslint` 8.75.0 (published 2026-12-07) declares the peer range `typescript >=4.8.4 <6.1.0`.
- **Emanuele Stoppa (Biome), "Biome v2—codename: Biotype"**, 2025-06-17, https://biomejs.dev/blog/biome-v2/: "the *first* JavaScript and TypeScript linter that provides **type-aware linting rules that doesn’t rely on the TypeScript compiler**". "our `noFloatingPromises` rule ... can detect floating promises in about 75% of the cases that would be detected by using `typescript-eslint`, at a fraction of the performance impact."
- **Oxc team (Boshen, auvred, Cameron Clark)**, type-aware linting preview, 2025-08-17, https://oxc.rs/blog/2025-08-17-oxlint-type-aware: "The long-awaited `no-floating-promises` and related rules are here." Built on `tsgolint`: "The `tsgolint` project was initially prototyped as typescript-eslint/tsgolint." auvred "generously offered to continue its development under the Oxc organization." Alpha, 2025-12-08: "With 43 type-aware rules now available". Stable, 2026-07-22: tsgolint covers "59 of typescript-eslint's 61 type-aware rules"; `--type-check` reports compiler errors alongside lint diagnostics.

## Lint and type-check speed: Go and Rust tools

- **Anders Hejlsberg, "A 10x Faster TypeScript"**, 2025-03-11, https://devblogs.microsoft.com/typescript/typescript-native-port/ (HN 43332830, 1,827 points, 907 comments). HN dimitropoulos: "Rust would be great for a rewrite, but Go makes way more sense for a port."
- **Boshen Chen and Cameron Clark, "Announcing Oxlint 1.0"**, 2025-06-10, https://voidzero.dev/posts/announcing-oxlint-1-stable: "a 50\~100x performance improvement over ESLint". For migration, `oxlint-migrate` converts an ESLint flat config.
- **Oxc team, "Faster type-aware linting with tsrs"**, 2026-11-17, https://oxc.rs/blog/2026-11-17-faster-type-aware-linting-with-tsrs: "Our goal is to make Oxlint the best possible linter for developers and agents."
- **Theo Browne, `pingdotgg/ts-rust`** (README, read 2026-12-13; released mid-October 2026 per the Owner.com post): "I wanted to see if LLMs could port the TypeScript compiler, checker and lsp to Rust. Turns out they can." "It cost over $420,000 in tokens to do it".
- **HN on tsrs** (50165953, 2026-10-20, 213 comments): TheMrZZ: "faster feedback loop is crucial for AIs, so I guess this makes sense." egonschiele: "agents often write code in ways I don't expect, and I don't think any human would write, which makes me think that code may also break in a way that no human expects or would have written a test for." anamexis: "Oxlint already has type-aware linting, integrated with TS7/typescript-go."
- **Max Schwenk (Owner.com)**, see [companies.md](companies.md#ownercom): an agent-written Rust port "cut our typecheck from 80 seconds to 7".

## Incremental adoption and baselines

- **Iacovos Constantinou (ESLint), "Introducing bulk suppressions"**, 2025-04-04, https://eslint.org/blog/2025/04/introducing-bulk-suppressions/: `eslint --suppress-all` writes `eslint-suppressions.json`, which "contains the number of violations for each rule and file". "This approach prioritizes preventing new violations while providing a clear path to incrementally improve existing code." `--prune-suppressions` drops entries that no longer occur.
- **Kent C. Dodds** (fire-side chat above): "disable most of the rules, and then over time, you add them as warnings, and then you fix things here and there, and then you turn them on as errors".

## Unused code and dependency boundaries

- **Lars Kappert, knip** (`webpro-nl/knip` README, read 2026-12-13): "Knip finds and fixes **unused dependencies, exports and files** in your JavaScript and TypeScript projects."
- **Sander Verweij, dependency-cruiser** (README, read 2026-12-13): "Validate and visualise dependencies. With your rules." It "**validates** them against (your own) rules" and "**reports** violated rules".
- **Armin Ronacher, "Agentic Coding Recommendations"**, 2025-06-12, https://lucumr.pocoo.org/2025/6/12/agentic-coding/: on TanStack's file-based router, "it likes to have dollar signs in the file names and those really like to confuse the agent."

## Dependency release-age delays

- **William Woodruff, "We should all be using dependency cooldowns"**, 2025-11-21, https://blog.yossarian.net/2025/11/21/We-should-all-be-using-dependency-cooldowns (HN 46005111, 489 points, 272 comments): "Dependency cooldowns are a free, easy, and **incredibly effective** way to mitigate the *large majority* of open source supply chain attacks." The gap between publication and removal of a malicious release "is **typically very small**: hours or days".
- **Cal Paterson, "Dependency cooldowns turn you into a free-rider"**, April 2026, https://calpaterson.com/deps.html (HN 47773812, 122 comments): proposes registry-side upload queues instead: "Upload queues resolve the free-rider problem". HN skeeter2020 (47778428, 2026-04-15): "if you're using (a newish release of) npm you should have something like this as a default, unless you've got good reasons not to: min-release-age=7 # days ignore-scripts=true".
- **Package-manager docs** (read 2026-12-13):
  - pnpm `minimumReleaseAge`: "Default: **1440**", in minutes. "In most cases, malicious releases are discovered and removed from the registry within an hour." Related settings: `trustPolicy` ("Default: **off**"; `no-downgrade` fails "if a package's trust level has decreased compared to previous releases") and `blockExoticSubdeps` ("Default: **true**"). https://pnpm.io/settings
  - npm `min-release-age`: "Default: null". "npm will build the npm tree such that only versions that were available more than the given number of days ago will be installed." https://docs.npmjs.com/cli/v11/using-npm/config#min-release-age
  - Yarn `npmMinimalAgeGate`: "Minimum age of a package version according to the publish date on the npm registry to be considered for installation." https://yarnpkg.com/configuration/yarnrc#npmMinimalAgeGate
  - Bun `minimumReleaseAge` in `bunfig.toml`, in seconds; the docs example is `259200` (3 days). https://bun.com/docs/pm/cli/install

## TypeScript with coding agents

- **Matt Pocock, `mattpocock/skills`** (README, read 2026-12-13; 346k stars): "Without feedback on how the code it produces actually runs, the agent will be flying blind." "**The Fix**: You need the usual tranche of feedback loops: static types, browser access, and automated tests." Ships a `/tdd` skill.
- **Effect, "This Week in Effect – 109"**, 2026-03-13, https://effect.website/blog/this-week-in-effect/2026/03/13: "Effect beats plain TS for agentic coding on multiple fronts, including better token efficiency". The project's tagline in the same issue is "Effect | TypeScript for the AI Era".
- **Michael Arnaldi, "Vibe Engineering Effect Apps"** (AI Engineer workshop page), https://ai.engineer/talks/Wmp2Tku2PrI-vibe-engineering-effect-apps: the workshop builds an app "by giving a coding agent dependency source, durable pattern files, and checks that make shortcuts harder to accept". Arnaldi's advice there is to give the agent a clone of the upstream library repository.
- **Jude Gao (Vercel)**, see [companies.md](companies.md#vercel): an `AGENTS.md` docs index scored 100% on Next.js agent evals.
- **Kenton Varda and Sunil Pai (Cloudflare)**, see [companies.md](companies.md#cloudflare): "LLMs are better at writing code to call MCP, than at calling MCP directly."
- **typescript-eslint maintainers, AI Contribution Policy**, https://typescript-eslint.io/contributing/ai-policy/ (read 2026-12-13): "While we cannot and will not attempt to ban contributions which make use of AI, we ask that you use AI responsibly". "Always review AI-generated code closely before submitting a PR." "We just cannot afford to spend our time supporting contributors who primarily defer to AI coding assistants; at that point it'd be a better use of our time to prompt the LLM ourselves."
- **Microsoft TypeScript team, `typescript-strict` skill**, see [agents.md](agents.md#published-typescript-specific-agent-guidance): "Fixing the diagnostics matters; silencing them does not."

## Coverage limits

- No primary written source was found for Theo Browne's statements on TypeScript strictness; only his `ts-rust` README is cited. Jake Archibald has no verified TypeScript-quality claim in this file.
- Total TypeScript pages are undated; they are cited as read on 2026-12-13.
- Hacker News quotes are individual comments, not consensus.
