# Repositories

The 355 TypeScript repositories of the survey: how each one lints, formats and type-checks, what its configuration turns off, what CI runs, how it installs packages and which agent files it carries. Read on 2026-12-13 at each default branch. Snapshot basis and method: [README.md](README.md).

## Selection

426 candidates came from two sources.

- **top-300**: the first 300 results of the GitHub repository search `language:TypeScript stars:>8000`, sorted by stars (three pages of 100, run 2026-12-13).
- **Named**: 126 repositories added by name to cover groups the star ranking under-samples: frameworks, libraries, lint and build tooling, CLIs, Cloudflare Workers projects, Effect projects and a few oxlint adopters. Workers candidates came from the searches `topic:cloudflare-workers language:TypeScript stars:>300` and `org:cloudflare language:TypeScript stars:>300`. Effect candidates came from `topic:effect-ts stars:>100` and `org:Effect-TS stars:>100`. oxlint candidates came from the code search `filename:.oxlintrc.json path:/` (25,536 results; the first 100 were read). None of the 126 was also in the top-300 list.

71 candidates were dropped:

| Dropped | Reason |
| ---: | --- |
| 25 | No `package.json` at the repository root (for example mattermost/mattermost, microsoft/rushstack, denoland/std, denoland/fresh). |
| 16 | Named candidates whose GitHub primary language is not TypeScript (for example vercel/next.js, sveltejs/svelte, prettier/prettier, pnpm/pnpm, anomalyco/opencode). microsoft/TypeScript was kept although its primary language is now Go. |
| 13 | top-300 repositories that hold course material, lists, templates or specifications: iptv-org/iptv, yangshun/tech-interview-handbook, type-challenges/type-challenges, typescript-cheatsheets/react, realworld-apps/realworld, walkinglabs/learn-harness-engineering, humanlayer/12-factor-agents, justjavac/wechat-miniapp-radar, OI-wiki/OI-wiki, agentsmd/agents.md, fastapi/full-stack-fastapi-template, JCodesMore/ai-website-cloner-template, alan2207/bulletproof-react. |
| 9 | top-300 repositories with no push since 2026-06-01. |
| 7 | Archived. |
| 1 | Not readable through the API: unkeyed/unkey. |

The 355 kept: 250 top-300, 32 library, 26 workers, 14 cli, 12 effect, 9 app, 7 framework, 5 tooling. Two flags cut across the sources:

- **Workers**: 72 repositories have a `wrangler.toml`, `wrangler.json` or `wrangler.jsonc` outside test and example folders.
- **Effect**: 26 repositories depend on `effect` or `@effect/language-service` in a `package.json` that was read; 6 use `@effect/language-service`.

## Method

- Each repository was read at its default-branch commit through the GitHub git trees API (one recursive tree per repository) and `raw.githubusercontent.com`. Five trees were truncated by the API (aws/aws-sdk-js-v3, elastic/kibana, microsoft/TypeScript, openclaw/openclaw, twentyhq/twenty); for those the root, `.github`, `.github/workflows`, `.config` and `.husky` folders were listed separately.
- Files read: the root `package.json`, up to 35 more `package.json` files (shallow ones and ones in lint or config packages), lint, format, knip and dependency-cruiser configurations at any depth outside test, fixture, example and template folders (up to 12 nested ones), shared lint-config files in packages whose path names a linter, `tsconfig*.json` files, `pnpm-workspace.yaml`, `.npmrc`, `.yarnrc.yml`, `bunfig.toml`, Renovate and Dependabot files, hook configurations, and up to 30 workflow files.
- **Linter** and **formatter**: a tool counts when the repository has its configuration file, or when it is a dependency and a `package.json` script, workflow or hook runs it. Biome counts as a linter unless `linter.enabled` is `false`, and as a formatter unless `formatter.enabled` is `false`. `vp lint` and `vp check` from Vite+ count as oxlint and `vp fmt` as oxfmt: `vite-plus` 1.10.0 depends on `oxlint` `=1.97.0` and `oxfmt` `=0.82.0` ([npm registry](https://registry.npmjs.org/vite-plus)).
- **Off rules**: rule entries set to `"off"`, `0` or `"allow"` in those configuration files, plus the `lint` block of `vite.config.*` for Vite+ users. A rule turned off only for tests or one folder counts. Names are normalised: `@typescript-eslint/x` and oxlint's `typescript/x` become `typescript/x`; bare ESLint core and oxlint names become `eslint/x`; `import-x/x` becomes `import/x`; Biome rules keep their own names under `biome/`. Each rule counts once per repository. Text match on configuration source, so rules built in loops or spread from imported objects are missed.
- **Reasons**: the comment on the same line as the entry, or the comment lines directly above it. Quoted verbatim; a quote longer than 240 characters is cut there and ends with an ellipsis.
- **tsconfig**: the effective `compilerOptions` of the root `tsconfig.json` after following `extends` through files in the repository, workspace packages and npm packages (read from `unpkg.com` at their latest version). When the root file sets none of `strict`, `target`, `module`, `moduleResolution`, `noEmit` or `skipLibCheck` (a solution-style root), `tsconfig.base.json` and similar root files were tried, then the shared configuration most often extended by the other `tsconfig` files read. A value counts only when a file in that chain sets it; defaults are not filled in. 17 repositories had no readable root configuration.
- **TypeScript version**: the `typescript` entry in the root `package.json` (or the pnpm, Yarn or Bun catalog it points to), else the first one found in another `package.json`.
- **CI**: text match on workflow files. A check counts when a workflow line names it or names a script whose name says it (`typecheck`, `lint`, `format:check`). Checks run by a script that a workflow calls under another name are missed, so the counts are lower bounds.
- **Package manager**: the `packageManager` field of the root `package.json`, else the lockfile.
- **Supply chain**: keys in `pnpm-workspace.yaml`, `.npmrc`, `.yarnrc.yml`, `bunfig.toml` and the root `package.json`; `minimumReleaseAge` or `stabilityDays` in Renovate configuration; `cooldown` in `.github/dependabot.yml`.
- **Agent files**: from the file tree.

## Numbers

| Count | What was counted |
| ---: | --- |
| 355 | Repositories surveyed. |
| 195 | Run ESLint (55%). |
| 120 | Run oxlint (34%); 9 of them through Vite+. |
| 40 | Run Biome as a linter (11%). |
| 38 | Run none of ESLint, oxlint, Biome, TSLint or XO that the method could see. |
| 41 | Run two of ESLint, oxlint and Biome. |
| 52 | oxlint users that turn on type-aware linting (`typeAware` or `--type-aware`). |
| 80 | ESLint users with a typed typescript-eslint setup (`*TypeChecked` configs, `projectService` or `parserOptions.project`). |
| 166 | Format with Prettier; 97 with oxfmt; 40 with Biome; 10 with dprint. |
| 272 | Repositories whose configuration turns at least one rule off. |
| 115 | Repositories with a nested ESLint, oxlint or Biome configuration below the root. |
| 61 | Use knip; 5 use dependency-cruiser. |
| 242 | Carry at least one agent file: 201 `AGENTS.md`, 121 `CLAUDE.md`. |

## Linter and formatter share

### Linters

| Linters | Repositories | Share |
| --- | ---: | ---: |
| eslint | 154 | 43% |
| oxlint | 90 | 25% |
| none found | 38 | 11% |
| oxlint + eslint | 28 | 8% |
| biome | 27 | 8% |
| biome + eslint | 11 | 3% |
| eslint + tslint | 2 | 1% |
| xo | 2 | 1% |
| oxlint + biome | 2 | 1% |
| tslint | 1 | 0% |

By source:

| Source | Repositories | ESLint | oxlint | Biome | None found |
| --- | ---: | ---: | ---: | ---: | ---: |
| top-300 | 250 | 147 | 74 | 35 | 26 |
| library | 32 | 17 | 14 | 1 | 4 |
| workers | 26 | 10 | 12 | 0 | 5 |
| cli | 14 | 7 | 4 | 2 | 2 |
| effect | 12 | 4 | 8 | 0 | 0 |
| app | 9 | 3 | 4 | 2 | 0 |
| framework | 7 | 3 | 3 | 0 | 1 |
| tooling | 5 | 4 | 1 | 0 | 0 |
| Workers flag | 72 | 29 | 39 | 11 | 6 |
| Effect flag | 26 | 8 | 20 | 1 | 0 |

### Formatters

| Formatters | Repositories | Share |
| --- | ---: | ---: |
| prettier | 142 | 40% |
| oxfmt | 81 | 23% |
| none found | 68 | 19% |
| biome | 30 | 8% |
| prettier + oxfmt | 14 | 4% |
| prettier + biome | 9 | 3% |
| dprint | 9 | 3% |
| oxfmt + dprint | 1 | 0% |
| prettier + oxfmt + biome | 1 | 0% |

### Suppression controls

| Repositories | Setting found in lint configuration, `package.json` scripts, workflows or hooks |
| ---: | --- |
| 46 | `reportUnusedDisableDirectives` set to warn or error, or `--report-unused-disable-directives` (ESLint, oxlint). |
| 50 | Warnings fail the run: `--max-warnings 0` (ESLint), `--deny-warnings` (oxlint) or `--error-on-warnings` (Biome). |
| 8 | ESLint comment rules from `eslint-plugin-eslint-comments` (`no-unlimited-disable`, `require-description`, `no-use` or `no-unused-disable`). |
| 2 | `linterOptions.reportUnusedInlineConfigs` (ESLint). |
| 1 | `noInlineConfig: true` or `--no-inline-config` (ESLint). |
| 51 | `ban-ts-comment` (typescript-eslint or oxlint) set to warn or error in at least one configuration. 54 repositories turn it off somewhere (see [Most-disabled rules](#most-disabled-rules)). Most repositories get it from a preset without naming it. |

The one `--no-inline-config` use is in supabase/supabase, in the `apps/studio/package.json` script `lint:type-checks`: "eslint --no-inline-config --config eslint.type-checks.config.cjs ."

## Most-disabled rules

Rules turned off in the most repositories, across ESLint, oxlint and Biome configurations (6235 rule entries in 272 repositories; 1696 distinct names). **With reason** counts the repositories where a comment states one.

| Rule | Off in | With reason |
| --- | ---: | ---: |
| `typescript/no-explicit-any` | 98 | 12 |
| `eslint/no-console` | 74 | 9 |
| `eslint/no-unused-vars` | 64 | 5 |
| `typescript/ban-ts-comment` | 54 | 8 |
| `typescript/no-unused-vars` | 48 | 10 |
| `typescript/no-non-null-assertion` | 45 | 4 |
| `typescript/no-empty-object-type` | 44 | 3 |
| `eslint/no-redeclare` | 43 | 4 |
| `eslint/no-unused-expressions` | 43 | 6 |
| `typescript/no-require-imports` | 43 | 2 |
| `eslint/no-undef` | 40 | 7 |
| `eslint/no-restricted-imports` | 34 | 2 |
| `typescript/unbound-method` | 32 | 3 |
| `typescript/no-unsafe-function-type` | 32 | 2 |
| `eslint/no-shadow` | 31 | 3 |
| `typescript/no-floating-promises` | 30 | 3 |
| `react/react-in-jsx-scope` | 30 | 4 |
| `typescript/no-namespace` | 29 | 2 |
| `typescript/explicit-module-boundary-types` | 28 | 1 |
| `typescript/no-unsafe-assignment` | 27 | 2 |
| `typescript/restrict-template-expressions` | 26 | 2 |
| `typescript/no-unsafe-member-access` | 26 | 2 |
| `typescript/no-unsafe-return` | 25 | 2 |
| `typescript/explicit-function-return-type` | 25 | 3 |
| `typescript/no-empty-function` | 25 | 4 |
| `eslint/no-useless-escape` | 24 | 3 |
| `typescript/no-unused-expressions` | 24 | 2 |
| `typescript/consistent-type-imports` | 23 | 3 |
| `biome/noExplicitAny` | 23 | 2 |
| `typescript/no-empty-interface` | 23 | 1 |
| `typescript/no-unsafe-argument` | 23 | 1 |
| `import/no-unresolved` | 22 | 7 |
| `typescript/no-unsafe-call` | 22 | 1 |
| `typescript/require-await` | 21 | 2 |
| `typescript/no-base-to-string` | 21 | 3 |
| `typescript/no-redundant-type-constituents` | 21 | 5 |
| `eslint/no-restricted-globals` | 21 | 0 |
| `eslint/no-control-regex` | 21 | 3 |
| `eslint/no-dupe-class-members` | 21 | 3 |
| `react/prop-types` | 21 | 3 |

### Stated reasons

Up to eight repositories per rule, for the 25 most-disabled rules that have stated reasons. Comments that only name a section ("TypeScript rules") or give a bare violation count were left out. A comment can sit above several entries; it is quoted for each.

#### `typescript/no-explicit-any`

Off in 98 repositories.

- bitwarden/clients: "TODO: This should be re-enabled"
- continuedev/continue: "Turn off rules that might be too strict for CLI"
- CopilotKit/CopilotKit: "Test doubles intentionally cross broad framework boundaries."
- directus/directus: "Allow usage of the any type (consider enabling this rule later on)"
- Fission-AI/OpenSpec: "Disable rules that need broader cleanup - focus on critical issues only"
- jestjs/jest: "TODO: enable at some point"
- Kong/insomnia: "TODO: delete me"
- puppeteer/puppeteer: "We have to use any on some types so the warning isn't valuable."

#### `eslint/no-console`

Off in 74 repositories.

- cloudflare/templates: "Workers need console for logging"
- cloudflare/workers-sdk: "Only published packages forbid `console`, see the override below."
- continuedev/continue: "Allow console for CLI tool"
- cypress-io/cypress: "build, release and CI scripts report progress straight to the terminal"
- QwenLM/qwen-code: "Allow console in tests"
- recharts/recharts: "omnidoc can use console logs"
- remotion-dev/remotion: "Turning off rules that are too strict or don't apply to Remotion"
- typescript-eslint/typescript-eslint: "allow console logs in tools and tests"

#### `eslint/no-unused-vars`

Off in 64 repositories.

- abhigyanpatwari/GitNexus: "handled by unused-imports plugin"
- continuedev/continue: "Unused code detection"
- marktext/marktext: "Disable JS-only rules that double-trigger or fight TS:"
- mobxjs/mobx: "got typescript for that,"
- the1812/Bilibili-Evolved: "使用 @typescript-eslint/no-unused-vars, 否则 interface 都是 unused"

#### `typescript/ban-ts-comment`

Off in 54 repositories.

- ant-design/ant-design: "TODO: remove this"
- cypress-io/cypress: "these flag the way users write their apps rather than bugs"
- directus/directus: "Allow ts-directive comments (used to suppress TypeScript compiler errors)"
- formbricks/formbricks: "Two bare `@ts-expect-error`s over an untyped `$queryRaw`, and the error-typed row accesses that follow from it."
- medusajs/medusa: "--- Rules to be fixed"
- n8n-io/n8n: "TODO: Remove this"
- nocodb/nocodb: "todo: enable"
- react-hook-form/react-hook-form: "Allow testing runtime errors to suppress TS errors"

#### `typescript/no-unused-vars`

Off in 48 repositories.

- abhigyanpatwari/GitNexus: "handled by unused-imports plugin"
- clash-verge-rev/clash-verge-rev: "unused-imports 代替 no-unused-vars"
- coder/code-server: "TODO: Fix these."
- cypress-io/cypress: "A merged declaration must repeat the original's type parameters, used or not"
- Kong/insomnia: "TODO: delete me"
- novuhq/novu: "Handled by typescript compiler"
- QwenLM/qwen-code: "Allow relaxed rules for documentation site"
- sequelize/sequelize: "This code is never executed, it's typing only, so these rules make no sense:"

#### `typescript/no-non-null-assertion`

Off in 45 repositories.

- deepseek-ai/deepseek-harness: "Assertions commonly follow an expect() that proves presence."
- puppeteer/puppeteer: "We allow non-null assertions if the value was asserted using `assert` API."
- TryGhost/Ghost: "TODO: 97 violations across 8 workspaces. Cleanup PR will flip to 'error'."
- TypeStrong/typedoc: "Feel free to turn one of these back on and submit a PR!"

#### `typescript/no-empty-object-type`

Off in 44 repositories.

- deepseek-ai/deepseek-harness: "Merge-extensible maps intentionally use empty object types."
- Kong/insomnia: "TODO: delete me"
- xyflow/xyflow: "the codebase intentionally uses `Function`, empty interfaces (extension points like `NodeProps`), etc."

#### `eslint/no-redeclare`

Off in 43 repositories.

- mobxjs/mobx: "No idea what it does, but it dies"
- openclaw/openclaw: "tsgo owns TypeScript type/value namespace validity; no-var still rejects var declarations."
- recharts/recharts: "Typescript already handles no-redeclare, so we don't need to enforce it with ESLint. Also, Typescript handles it better because TS can handle function overloads which ESLint doesn't. See: https://typescript-eslint.io/rules/no-redeclare"
- vuetifyjs/vuetify: "Handled by tsc"

#### `eslint/no-unused-expressions`

Off in 43 repositories.

- firebase/firebase-js-sdk: "TODO: Use https://www.npmjs.com/package/eslint-plugin-chai-friendly instead"
- getsentry/sentry-javascript: "Make sure all expressions are used. Turned off in tests Must disable base rule to prevent false positives"
- google-gemini/gemini-cli: "Disable base rule"
- Kilo-Org/kilocode: "SolidJS tracks reactive deps by reading properties inside createEffect"
- QwenLM/qwen-code: "Disable base rule"
- sequelize/sequelize: "Chai assertions such as `expect(x).to.be.true` are expressions, which chai-friendly allows. chai-expect reports assertions that check nothing, such as an `expect(x)` that never reaches a matcher."

#### `typescript/no-require-imports`

Off in 43 repositories.

- TryGhost/Ghost: "LEGACY: tseslint v8 default. Switching means cleaning up CommonJS `require()` calls across hundreds of .ts files."
- Yeachan-Heo/oh-my-claudecode: "Allow require imports for dynamic loading"

#### `eslint/no-undef`

Off in 40 repositories.

- DIYgod/RSSHub: "typescript/eslint-recommended, ts(2552)"
- NervJS/taro: "'tsc' already handles this (https://github.com/typescript-eslint/typescript-eslint/issues/477)"
- ruvnet/ruflo: "TypeScript handles undefined identifiers; the base rule misfires on globals."
- tabler/tabler: "TypeScript already checks names in the frontmatter and the template"
- TryGhost/Ghost: "TS handles these at compile time; turning them off in ESLint avoids duplicate/contradictory reports."
- typescript-eslint/typescript-eslint: "ts(2304) & ts(2552)"
- xyflow/xyflow: "typescript-eslint strongly recommend that you do not use the no-undef lint rule on TypeScript projects. see: https://typescript-eslint.io/troubleshooting/faqs/eslint/#i-get-errors-from-the-no-undef-rule-about-global-variables-not-being-defi …"

#### `eslint/no-restricted-imports`

Off in 34 repositories.

- BabylonJS/Babylon.js: "Import restrictions for TypeScript"
- meta/astryx: "Tests build fixtures directly against zod and Commander."

#### `typescript/unbound-method`

Off in 32 repositories.

- graphql/graphql-js: "TODO: consider"
- openclaw/openclaw: "Saved native methods always receive the original caller's receiver. JS semantic discovery varies by lint target set; an inline disable can appear unused."
- withastro/starlight: "Disable unbound method checks which requires another plugin to properly work with `expect` calls."

#### `typescript/no-unsafe-function-type`

Off in 32 repositories.

- jitsi/jitsi-meet: "TODO: Remove these and fix the warnings"
- TryGhost/Ghost: "LEGACY: tseslint v8 default. `Function` used as a type for callbacks."

#### `eslint/no-shadow`

Off in 31 repositories.

- aws/aws-cdk: "Cannot shadow names"
- Kilo-Org/kilocode: "Suspicious category: suppress noisy rules Effect's nested function* closures inherently shadow outer scope"
- NervJS/taro: "https://github.com/typescript-eslint/typescript-eslint/issues/2471"

#### `typescript/no-floating-promises`

Off in 30 repositories.

- medusajs/medusa: "Disabled to avoid OOM: these require the TS type-checker, and pointing `parserOptions.project` at the whole monorepo to feed them exhausted the heap. Re-enabling needs a scoped/chunked `project` setup."
- puppeteer/puppeteer: "With the Node.js test runner, `describe` and `it` are technically promises, but we don't need to await them."
- withastro/astro: "Disable "no-floating-promises" rule for all source files until we have the bandwidth to address all the errors."

#### `react/react-in-jsx-scope`

Off in 30 repositories.

- formbricks/formbricks: "Clash with the repo's conventions. The automatic JSX runtime needs no `React` in scope (666)."
- pascalorg/editor: "React scope no longer necessary with new JSX transform."
- recharts/recharts: "There is something in React 17+ that no longer requires React to be in scope? I think."
- TryGhost/Ghost: "not needed with the new JSX transform"

#### `typescript/no-namespace`

Off in 29 repositories.

- deepseek-ai/deepseek-harness: "Cordis Config namespaces are the repository idiom."
- TypeStrong/typedoc: "Declaration merging with a namespace is a necessary tool when working with enums."

#### `typescript/explicit-module-boundary-types`

Off in 28 repositories.

- graphql/graphql-js: "TODO: consider"

#### `typescript/no-unsafe-assignment`

Off in 27 repositories.

- formbricks/formbricks: "1,807: mostly test mocks typed through vi.fn() without a signature."
- graphql/graphql-js: "TODO: consider"

#### `typescript/restrict-template-expressions`

Off in 26 repositories.

- graphql/graphql-js: "TODO: temporarily disabled"
- vitejs/vite: "does not matter for us"

#### `typescript/no-unsafe-member-access`

Off in 26 repositories.

- formbricks/formbricks: "1,446, nearly all in tests."
- graphql/graphql-js: "TODO: consider"

#### `typescript/no-unsafe-return`

Off in 25 repositories.

- formbricks/formbricks: "394 when counted, nearly all in tests; source files enforce it in the override below (ENG-7873), tests are ENG-7874 and ENG-7875."
- graphql/graphql-js: "TODO: consider"

#### `typescript/explicit-function-return-type`

Off in 25 repositories.

- graphql/graphql-js: "TODO: consider"
- puppeteer/puppeteer: "We don't require explicit return types on basic functions or dummy functions in tests, for example"
- typescript-eslint/typescript-eslint: "turn off rules that don't apply to JS code"

#### `typescript/no-empty-function`

Off in 25 repositories.

- DIYgod/RSSHub: "stylistic && tests"
- getsentry/sentry-javascript: "We do not care about empty functions"
- TryGhost/Ghost: "TODO: 121 violations across all 9 TS React workspaces. Cleanup PR will flip to 'error'."
- TypeStrong/typedoc: "Really annoying, doesn't provide any value."

## tsconfig flags

Repositories whose effective root `compilerOptions` set each flag. Meanings and TypeScript 7.0 defaults are in [tsconfig.md](tsconfig.md). Since TypeScript 6.0, `strict` defaults to `true`, so an unset `strict` is strict on those versions.

| Flag | Set `true` | Set `false` | Share `true` |
| --- | ---: | ---: | ---: |
| `strict` | 288 | 11 | 81% |
| `noUncheckedIndexedAccess` | 75 | 13 | 21% |
| `exactOptionalPropertyTypes` | 44 | 9 | 12% |
| `noImplicitOverride` | 81 | 3 | 23% |
| `noImplicitReturns` | 88 | 11 | 25% |
| `noFallthroughCasesInSwitch` | 112 | 1 | 32% |
| `noPropertyAccessFromIndexSignature` | 21 | 12 | 6% |
| `noUnusedLocals` | 102 | 29 | 29% |
| `noUnusedParameters` | 80 | 28 | 23% |
| `useUnknownInCatchVariables` | 7 | 12 | 2% |
| `noImplicitAny` | 50 | 19 | 14% |
| `strictNullChecks` | 48 | 5 | 14% |
| `noImplicitThis` | 35 | 2 | 10% |
| `strictPropertyInitialization` | 15 | 9 | 4% |
| `alwaysStrict` | 20 | 1 | 6% |
| `allowUnreachableCode` | 0 | 23 | 0% |
| `allowUnusedLabels` | 0 | 19 | 0% |
| `verbatimModuleSyntax` | 81 | 7 | 23% |
| `isolatedModules` | 147 | 3 | 41% |
| `erasableSyntaxOnly` | 29 | 1 | 8% |
| `isolatedDeclarations` | 10 | 1 | 3% |
| `rewriteRelativeImportExtensions` | 22 | 1 | 6% |
| `allowImportingTsExtensions` | 88 | 1 | 25% |
| `noUncheckedSideEffectImports` | 14 | 9 | 4% |
| `libReplacement` | 0 | 5 | 0% |
| `forceConsistentCasingInFileNames` | 164 | 5 | 46% |
| `skipLibCheck` | 294 | 3 | 83% |
| `esModuleInterop` | 237 | 4 | 67% |
| `allowSyntheticDefaultImports` | 86 | 0 | 24% |
| `allowJs` | 89 | 22 | 25% |
| `checkJs` | 14 | 18 | 4% |
| `noEmit` | 153 | 10 | 43% |
| `noEmitOnError` | 20 | 5 | 6% |
| `experimentalDecorators` | 52 | 4 | 15% |
| `downlevelIteration` | 7 | 0 | 2% |

`baseUrl`, which TypeScript 7.0 rejects, is set in 26 repositories.

- `module`: `esnext` 162, `nodenext` 73, not set 40, `commonjs` 27, `preserve` 23, `es2022` 9, `node16` 8, `es2020` 5, `node20` 4, `es2015` 3, `es6` 1.
- `moduleResolution`: `bundler` 183, `nodenext` 64, not set 58, `node` 33, `node16` 16, `node10` 1.
- `target`: `es2022` 103, `esnext` 87, not set 39, `es2020` 32, `es2023` 17, `es2024` 16, `es2021` 12, `es2017` 11, `es2018` 8, `es6` 7, `es2015` 6, `es2019` 6, `es2016` 5, `es2025` 3, `es5` 2, `es3` 1.

TypeScript major version declared: 6: 136, 5: 135, 7: 69, 4: 10, not found: 5. 23 of the version-6 entries alias `typescript` to `npm:@typescript/typescript6`, the compatibility package TypeScript published for 7.0 (see [tools.md](tools.md)). 26 repositories also use `@typescript/native-preview` or run `tsgo`.

## CI checks

Text match on workflow files; lower bounds. 6 repositories have no GitHub Actions workflow.

| Check | Repositories | Share |
| --- | ---: | ---: |
| Tests | 329 | 93% |
| Lint | 270 | 76% |
| Type check (`tsc`, `tsgo`, `vue-tsc`, `svelte-check` or a `typecheck` script) | 215 | 61% |
| Format check | 128 | 36% |
| CodeQL (`github/codeql-action`) | 86 | 24% |
| zizmor (workflow audit) | 54 | 15% |
| actionlint | 32 | 9% |
| knip | 29 | 8% |
| Semgrep or Opengrep | 23 | 6% |
| `npm`/`pnpm`/`yarn`/`bun` audit | 21 | 6% |
| `actions/dependency-review-action` | 18 | 5% |
| publint or Are the Types Wrong | 17 | 5% |
| OpenSSF Scorecard | 12 | 3% |
| gitleaks or trufflehog | 6 | 2% |
| osv-scanner | 5 | 1% |
| dependency-cruiser | 1 | 0% |

## Package managers and supply chain

| Package manager | Repositories |
| --- | ---: |
| pnpm | 203 |
| npm | 77 |
| yarn | 43 |
| bun | 24 |
| not found | 6 |
| nub | 1 |
| deno | 1 |

pnpm major version in `packageManager`: 12: 72, 10: 52, 11: 44, not pinned: 23, 9: 11, 8: 1.

| Setting | Repositories | Where |
| --- | ---: | --- |
| `allowBuilds` | 142 | `pnpm-workspace.yaml` |
| `minimumReleaseAgeExclude` | 110 | `pnpm-workspace.yaml` |
| `minimumReleaseAge` | 84 | `pnpm-workspace.yaml` |
| `catalog` | 72 | `pnpm-workspace.yaml` (`catalog` or `catalogs`) |
| `dependabot cooldown` | 49 | `.github/dependabot.yml` |
| `onlyBuiltDependencies` | 41 | `pnpm-workspace.yaml`, `package.json#pnpm` or `.npmrc` |
| `trustPolicy` | 30 | `pnpm-workspace.yaml` |
| `renovate minimumReleaseAge` | 29 | Renovate configuration |
| `blockExoticSubdeps` | 24 | `pnpm-workspace.yaml` |
| `npmMinimalAgeGate` | 17 | `.yarnrc.yml` |
| `strictDepBuilds` | 13 | `pnpm-workspace.yaml` |
| `ignored/neverBuilt` | 13 | `ignoredBuiltDependencies` or `neverBuiltDependencies` |
| `bun trustedDependencies` | 11 | `package.json#trustedDependencies` (Bun) |
| `yarn enableScripts:false` | 9 | `.yarnrc.yml` (`enableScripts: false`) |
| `bun minimumReleaseAge` | 4 | `bunfig.toml` |
| `ignore-scripts` | 3 | `.npmrc` (`ignore-scripts=true`) |
| `trustLockfile` | 3 | `pnpm-workspace.yaml` |
| `renovate preset minimumReleaseAge` | 2 | Renovate preset `security:minimumReleaseAgeNpm` |
| `dangerouslyAllowAllBuilds` | 2 | `pnpm-workspace.yaml` |
| `renovate stabilityDays` | 2 | Renovate configuration |
| `minimum-release-age` | 2 | `.npmrc` (`minimum-release-age`) |

pnpm `minimumReleaseAge` values (minutes): 1440: 28, 10080: 21, 4320: 17, 0: 8, 2880: 5, 11520: 2, 7200: 1, 360: 1, 14400: 1.

Dependabot `cooldown` `default-days`: 7d: 33, 3d: 3, 1d: 3, 30d: 2, 5d: 2, no default-days: 2, 8d: 2, 10d: 1, 2d: 1.

Renovate `minimumReleaseAge`: "7 days": 9, "3 days": 8, "1 day": 7, "1 days": 1, "1440 minutes": 1, "24 hours": 1, "10 days": 1, "0 days": 1. 68 repositories have a Renovate configuration and 124 a Dependabot one.

## Agent files

| File | Repositories | Share |
| --- | ---: | ---: |
| `AGENTS.md` | 201 | 57% |
| `CLAUDE.md` | 121 | 34% |
| `.claude/` | 120 | 34% |
| Copilot instructions | 39 | 11% |
| Cursor rules | 23 | 6% |
| `GEMINI.md` | 6 | 2% |
| Windsurf rules | 1 | 0% |
| Any of these | 242 | 68% |

114 repositories also have `AGENTS.md` or `CLAUDE.md` files below the root.

## All repositories

- **Source**: top-300 or the named group. **W** marks the Workers flag and **Fx** the Effect flag.
- **Stars**: as of 2026-12-13. The repository link is pinned to the commit that was read.
- **Lint** and **Format**: as detected. `+ta` marks oxlint with type-aware linting on, or ESLint with a typed typescript-eslint setup. `+n` gives the number of nested lint configurations.
- **Off**: rules turned off. **Supp.**: suppression controls: `RUD` reportUnusedDisableDirectives, `W0` zero warnings, `EC` eslint-comments rules, `RUIC` reportUnusedInlineConfigs, `NIC` noInlineConfig.
- **TS**: declared TypeScript major version. **Flags**: tsconfig flags set to `true`: `S` strict, `U` noUncheckedIndexedAccess, `E` exactOptionalPropertyTypes, `O` noImplicitOverride, `R` noImplicitReturns, `F` noFallthroughCasesInSwitch, `P` noPropertyAccessFromIndexSignature, `L` noUnusedLocals, `A` noUnusedParameters, `V` verbatimModuleSyntax, `I` isolatedModules, `X` erasableSyntaxOnly, `D` isolatedDeclarations, `W` rewriteRelativeImportExtensions. `s-` means `strict: false`.
- **Dead code**: `knip`, `dc` (dependency-cruiser).
- **CI**: `tc` type check, `lint`, `fmt` format check, `test`, `knip`, `audit`, `codeql`, `zizmor`, `sem` Semgrep/Opengrep, `dr` dependency review, `osv` osv-scanner.
- **Install policy**: `age N` pnpm minimumReleaseAge (minutes), `excl` minimumReleaseAgeExclude, `ab` allowBuilds, `obd` onlyBuiltDependencies, `trust` trustPolicy, `exotic` blockExoticSubdeps, `sdb` strictDepBuilds, `yarn-age` npmMinimalAgeGate, `bun-age`, `noscripts` (`ignore-scripts` or `enableScripts: false`), `ren N` Renovate minimumReleaseAge, `dbot N` Dependabot cooldown.
- **Agents**: `A` AGENTS.md, `C` CLAUDE.md, `.c` `.claude/`, `Cu` Cursor rules, `Co` Copilot instructions, `G` GEMINI.md.

| Repository | Source | Stars | Lint | Format | Off | Supp. | TS | Flags | Dead code | CI | PM | Install policy | Agents |
| --- | --- | ---: | --- | --- | ---: | --- | --- | --- | --- | --- | --- | --- | --- |
| [abhigyanpatwari/GitNexus](https://github.com/abhigyanpatwari/GitNexus/tree/fa417ba6a8e4bf71f79a13b3b0f704014f1efab1) | top-300 | 49,161 | eslint | prettier | 2 | — | 5 | s- | — | tc lint fmt test codeql zizmor dr | npm | dbot 7d | A C .c Cu Ws |
| [activepieces/activepieces](https://github.com/activepieces/activepieces/tree/dc9d3ac92621d5f13d6388a5e2ede7d976af1366) | top-300 | 26,068 | eslint+ta +794 | prettier | 9 | — | 5 | — | knip | tc lint fmt test codeql | bun 1 | bun-age 259200 | A C .c Cu |
| [actualbudget/actual](https://github.com/actualbudget/actual/tree/efbf7fdde6ab89994a6acaf0d60352aaf26d6b6c) | top-300 | 30,840 | oxlint+ta +1 | oxfmt | 21 | — | 6 | F | knip | tc lint test knip codeql zizmor dr | yarn 4 | yarn-age '3d', noscripts | A C .c Cu |
| [agalwood/Motrix](https://github.com/agalwood/Motrix/tree/75b86a70dd6faa1dcd97510068b7f4d31dfc455f) | top-300 | 59,601 | biome | biome | 6 | — | 7 | SV | — | tc lint test | pnpm 12 | excl, ab | A C .c |
| [alchemy-run/alchemy](https://github.com/alchemy-run/alchemy/tree/4236548d3ec9315ed1157bb74eff3e3f63be1e47) | workers W Fx | 2,404 | oxlint+ta | oxfmt | 16 | RUD | 7 | SFVW | — | tc lint fmt test | pnpm 12 | excl, ab | A C .c |
| [alchemy-run/distilled](https://github.com/alchemy-run/distilled/tree/c264a0d5d7eaa9da31ff560315e410c3b9c65538) | effect Fx | 566 | oxlint | oxfmt | 13 | — | 7 | SFVXW | — | tc lint fmt test | pnpm 12 | excl, ab, exotic | A C .c |
| [alibaba/page-agent](https://github.com/alibaba/page-agent/tree/d8dd334487cb2de14206aa8ca939a1613cd612dc) | top-300 | 29,809 | eslint+ta | prettier | 28 | — | 6 | SFX | — | test | npm | — | A C |
| [angular/angular](https://github.com/angular/angular/tree/5dd2c450a1caaaadb11ccdb9b323b3f152883375) | top-300 | 101,554 | tslint | prettier | 0 | — | 6 | ORFP | — | lint test zizmor | pnpm 12 | age 1440, excl, ab | A |
| [angular/angular-cli](https://github.com/angular/angular-cli/tree/8d2eee895e241c5d0230f5682dc353b1554371a1) | top-300 | 27,024 | eslint+ta | prettier | 24 | W0 | 6 | SOFI | — | lint fmt test zizmor | pnpm 12 | age 1440, excl, ab | A |
| [anomalyco/sst](https://github.com/anomalyco/sst/tree/6bb81a17bc1525978f6328a674abb3751836b8df) | top-300 | 26,492 | — | — | 0 | — | 5 | — | — | tc test | bun | — | A C |
| [ant-design/ant-design](https://github.com/ant-design/ant-design/tree/d402bf834a51db6dfe98731d650a35f0c18bf143) | top-300 | 100,573 | biome, eslint | prettier, biome | 111 | — | 6 | SLAW | — | lint test | — | dbot 7d | A C .c Co |
| [ant-design/ant-design-pro](https://github.com/ant-design/ant-design-pro/tree/e798bb69c027ceb07e40706f7e1a64625fde33a8) | top-300 W | 39,032 | biome | biome | 7 | — | 7 | SR | — | tc lint test | npm | — | A C .c |
| [anthropics/anthropic-sdk-typescript](https://github.com/anthropics/anthropic-sdk-typescript/tree/9d82dcc9543ea0772980ba8aa00ded6f878b02f6) | library W | 2,216 | eslint | prettier | 2 | — | 6 | SUEORP | — | lint test | pnpm 10 | age 1440, excl | C |
| [anywhere-labs/dsh-desktop](https://github.com/anywhere-labs/dsh-desktop/tree/1f19cbee614773bed0b556d69225463891d8c516) | top-300 | 37,662 | — | — | 0 | — | 6 | SUEOFLAV | — | tc test | yarn 4 | yarn-age 0, noscripts | A C |
| [apache/echarts](https://github.com/apache/echarts/tree/0be78660a549db06a1539282430509ba92ab8dfe) | top-300 | 67,937 | eslint+ta +4 | — | 0 | — | 4 | — | — | lint test | npm | — | A |
| [apify/crawlee](https://github.com/apify/crawlee/tree/bc0ec47196f368752a21d5a0371a2bd27fc77519) | top-300 | 26,758 | oxlint+ta, eslint+ta +1 | prettier, oxfmt | 51 | — | 7 | SORFLA | — | tc lint fmt test | pnpm 12 | age 1440, excl, ab, sdb, ren 0 days | .c |
| [apollographql/apollo-client](https://github.com/apollographql/apollo-client/tree/21609f562bf6201b9170771263462c659d2bf077) | library | 19,753 | eslint+ta | prettier | 3 | RUD W0 | 5 | SL | knip | lint test knip zizmor | npm | ren 7 days, dbot 7d | C .c Co |
| [appwrite/appwrite](https://github.com/appwrite/appwrite/tree/a0fcbe58dbe912951a28616a6bcae9afec2f9df8) | top-300 | 58,891 | eslint +1 | prettier | 0 | — | 5 | — | — | tc lint fmt test codeql zizmor sem osv | npm | — | A C |
| [arktypeio/arktype](https://github.com/arktypeio/arktype/tree/dc9f9902c1a958e3213164f59511adcba58018d7) | library | 7,932 | oxlint | prettier, oxfmt | 7 | — | 7 | SEVW | knip | tc lint test | pnpm 10 | age 1440, excl, obd | A |
| [aws/aws-cdk](https://github.com/aws/aws-cdk/tree/2b5c370074944b5f199df53ae27f5ee52dc34628) | cli | 13,002 | eslint+ta +56 | — | 12 | — | 6 | — | — | tc test codeql | yarn 1 | — | A C |
| [aws/aws-sdk-js-v3](https://github.com/aws/aws-sdk-js-v3/tree/f59c97d168277cb39be5714b3e5225e2b5627725) | library | 3,689 | oxlint | oxfmt | 16 | — | 7 | SF | — | lint fmt test | yarn 4 | yarn-age 1440 | — |
| [AykutSarac/jsoncrack.com](https://github.com/AykutSarac/jsoncrack.com/tree/bf642ceb1a49fdf87a800c1c86c181b61f1d6499) | top-300 | 44,720 | eslint +3 | prettier | 2 | — | 5 | S | — | lint | pnpm 10 | obd | — |
| [babel/babel](https://github.com/babel/babel/tree/017fbdf955113a449136c7be8cc99011675f45e4) | top-300 | 44,092 | eslint+ta | prettier | 26 | RUD RUIC | 6 | SI | knip | lint test zizmor | yarn 4 | yarn-age 0, noscripts | A |
| [BabylonJS/Babylon.js](https://github.com/BabylonJS/Babylon.js/tree/2c3be5fdd7b47864b5ac148acca262d921c07065) | top-300 | 26,657 | eslint+ta | prettier | 31 | — | 6 | SORL | — | lint fmt test codeql dr | npm | — | Co |
| [backstage/backstage](https://github.com/backstage/backstage/tree/7978bf3b35f05108cdba82f5bbf6a27d25253197) | top-300 | 35,044 | eslint +244 | prettier | 12 | RUD | 5 | SRFLAI | dc | tc lint fmt test codeql | yarn 4 | yarn-age 0 | A .c Co |
| [balena-io/etcher](https://github.com/balena-io/etcher/tree/3a3102c06f94fec04475baa7c0501fbc7527fc51) | top-300 | 34,882 | eslint | prettier | 3 | — | 5 | SRFLA | — | — | npm | — | — |
| [benvinegar/counterscale](https://github.com/benvinegar/counterscale/tree/de70cac29ad2207c130df45ebecdabb3f65985c7) | workers W | 2,224 | eslint +3 | prettier | 1 | — | 5 | — | — | tc lint test | pnpm 9 | — | — |
| [better-auth/better-auth](https://github.com/better-auth/better-auth/tree/14b6a8cd6b947e9067de5289dc18cfc19ab01a10) | top-300 | 31,089 | biome | biome | 2 | W0 | 6 | SUV | knip | tc lint fmt test zizmor | pnpm 12 | age 1440, excl, ab, trust, dbot 7d | A C |
| [bitwarden/clients](https://github.com/bitwarden/clients/tree/707d337e0ae7b25fe09659743cca01e063790e84) | app | 14,439 | eslint+ta +26 | prettier | 12 | RUD | 5 | s- | — | tc lint test | npm | — | .c |
| [browserbase/stagehand](https://github.com/browserbase/stagehand/tree/51350c7584017628b3d17f92b9698c73066c8b5e) | top-300 | 26,315 | oxlint+ta | oxfmt | 19 | — | 5 | — | — | fmt test | pnpm | excl, ab | A |
| [Budibase/budibase](https://github.com/Budibase/budibase/tree/b65515e50e22549c6ee06507d424497df9c8fee5) | top-300 | 28,471 | eslint | prettier | 23 | — | 6 | SI | knip | tc lint test | yarn | — | A C |
| [bvaughn/react-virtualized](https://github.com/bvaughn/react-virtualized/tree/1462f85f1ac48c03f9207580931accf26c717332) | top-300 | 27,072 | eslint | prettier | 0 | — | 5 | SFLAVX | — | tc lint test | pnpm | — | — |
| [calcom/cal.diy](https://github.com/calcom/cal.diy/tree/ae027bb70e694e2d2c44569f398d6cbcee0389b1) | top-300 | 50,801 | biome | biome | 8 | — | 5 | SI | — | tc lint test audit | yarn 4 | — | A C .c Cu |
| [can1357/oh-my-pi](https://github.com/can1357/oh-my-pi/tree/97306c658aaf76f904db061ff43aaa779df6bb35) | top-300 W | 41,088 | oxlint +1 | oxfmt | 9 | — | 7 | SOFV | — | lint test | bun >=1 | bun-age 259200 | A |
| [chakra-ui/chakra-ui](https://github.com/chakra-ui/chakra-ui/tree/293136e2a890547e88bb65cf7b3edac71842dd07) | top-300 | 40,794 | eslint+ta +7 | prettier | 48 | — | 5 | SFLAV | — | tc lint fmt test | pnpm 12 | excl, ab, obd, ren 1 day | C .c |
| [changesets/changesets](https://github.com/changesets/changesets/tree/093c67c0dba56239feb8285e40387cf01f8d055a) | cli | 12,617 | oxlint+ta | oxfmt | 9 | RUD | not found | SVX | — | lint test zizmor | pnpm 11 | age 10080, excl, ab, trust, exotic, dbot 7d | — |
| [chatboxai/chatbox](https://github.com/chatboxai/chatbox/tree/1120dbe63fce3928f7ec0dd59430cd4269f1b2b9) | top-300 | 42,739 | biome, eslint+ta +2 | prettier, biome | 12 | — | 5 | S | — | — | pnpm 10 | age 10080, excl, ab, sdb | .c |
| [ChatGPTNextWeb/NextChat](https://github.com/ChatGPTNextWeb/NextChat/tree/1d3dc331512929a4b1d3e82354e72acce33b5c7a) | top-300 | 88,975 | eslint | prettier | 0 | — | 5 | SI | — | test | yarn 1 | — | — |
| [cheaper-inference/OmniRoute](https://github.com/cheaper-inference/OmniRoute/tree/a81becaaddde374d56e5a65bbd4383c30a57a8d3) | top-300 | 93,903 | biome, eslint +1 | prettier, biome | 4 | W0 | 6 | s-I | knip | tc lint test knip codeql zizmor osv | npm | ab, obd, noscripts, dbot 7d | A C G Co |
| [cheeriojs/cheerio](https://github.com/cheeriojs/cheerio/tree/05acefb31cad2dba1d02690e93cd881f0cab8f6b) | top-300 | 30,572 | biome, eslint+ta | biome | 42 | RUD | 6 | SORFPLAID | — | tc lint test codeql zizmor | npm | dbot 7d | — |
| [chenglou/pretext](https://github.com/chenglou/pretext/tree/6ed1edd294698374ab2fb0d3eb36276527084879) | top-300 | 51,193 | oxlint+ta | — | 0 | W0 | 7 | SUEORFPLAV | knip | — | bun | — | A Cu |
| [CherryHQ/cherry-studio](https://github.com/CherryHQ/cherry-studio/tree/1fa4611dbb5ad63a71de45b3086f9963d8ec29a0) | top-300 | 54,396 | oxlint+ta | oxfmt | 46 | W0 | 5 | S | — | tc lint fmt test | pnpm 12 | excl, ab | A C .c |
| [ChromeDevTools/chrome-devtools-mcp](https://github.com/ChromeDevTools/chrome-devtools-mcp/tree/09ccf1c00bcbe3fa8d4d89fd1313c6cca69bc0e9) | top-300 | 63,563 | — | prettier | 0 | — | 6 | ORFD | — | test | npm | — | A |
| [clash-verge-rev/clash-verge-rev](https://github.com/clash-verge-rev/clash-verge-rev/tree/56cae8e98621e87ea6c37953521162d9b1414790) | top-300 | 164,192 | biome, eslint+ta | biome | 5 | W0 | 6 | SI | knip | tc lint fmt test knip zizmor | pnpm 12 | excl, ab, ren 1 days | A C G Co |
| [cline/cline](https://github.com/cline/cline/tree/df56020eed56a6f375e39f04746968d41d0b4df6) | top-300 | 72,223 | biome, eslint +4 | biome | 29 | — | 5 | — | knip | tc lint test | bun 1 | — | A .c Co |
| [cloudflare/actors](https://github.com/cloudflare/actors/tree/6bbf82b239016ecb205d3b40ff1aa9b8c88b2fa7) | workers | 465 | — | — | 0 | — | 5 | S | — | test | npm | — | — |
| [cloudflare/agents](https://github.com/cloudflare/agents/tree/85b53f1340d2e8a0daf3dfc412cc72f5e8cf4c45) | workers W Fx | 6,262 | oxlint | oxfmt | 4 | — | 6 | — | — | tc lint fmt test sem | pnpm 11 | age 1440, excl, ab | A |
| [cloudflare/agents-starter](https://github.com/cloudflare/agents-starter/tree/389de4b3d7988f1b9da00c9a5ee0fa41ba8fc749) | workers W | 1,365 | oxlint | oxfmt | 1 | — | 6 | SVI | — | sem | npm | — | — |
| [cloudflare/capnweb](https://github.com/cloudflare/capnweb/tree/cf9c192b36bb9a09ce7bb7adb8919c74582c798c) | workers W | 4,054 | — | — | 0 | — | 5 | SI | — | tc lint test sem | pnpm 10 | obd | — |
| [cloudflare/chanfana](https://github.com/cloudflare/chanfana/tree/0a12be04d82c5aaef42eedf860401bab0ba1ae2e) | workers | 778 | oxlint+ta | oxfmt | 1 | RUD W0 | 6 | SUEORFPV | — | tc lint test sem | npm | — | A |
| [cloudflare/cloudflare-typescript](https://github.com/cloudflare/cloudflare-typescript/tree/a676afa514671711518f0d45421f65f9091d26a2) | workers | 834 | eslint | prettier | 2 | — | 5 | SUEORP | — | lint test sem | yarn 1 | — | — |
| [cloudflare/kumo](https://github.com/cloudflare/kumo/tree/046fab7f9affbffc67eb4ad5725c97bb183cfb92) | workers W | 4,378 | oxlint+ta (Vite+) | oxfmt | 0 | — | 5 | — | — | tc lint fmt test sem | pnpm | age 4320, excl, ab | A |
| [cloudflare/mcp](https://github.com/cloudflare/mcp/tree/deaf4b9f12545a0462583f41b4a99b9d8987a838) | workers W | 1,261 | oxlint | oxfmt | 4 | — | 5 | SI | — | tc lint fmt test sem | npm | — | A C |
| [cloudflare/mcp-server-cloudflare](https://github.com/cloudflare/mcp-server-cloudflare/tree/a21972e219289337731a066befb5c66886b9ce7b) | workers W | 4,532 | eslint+ta +20 | prettier | 4 | — | 5 | SI | — | lint fmt test sem | pnpm 10 | obd | — |
| [cloudflare/partykit](https://github.com/cloudflare/partykit/tree/f0a2e97d233f24545b2648aec2ed6a191e11074e) | workers | 1,332 | oxlint | oxfmt | 6 | — | 6 | SVI | — | test | npm 11 | — | A |
| [cloudflare/sandbox-sdk](https://github.com/cloudflare/sandbox-sdk/tree/61cac81b53334b314e4a4daf04486b9cee9b65c2) | workers | 1,181 | oxlint+ta (Vite+) | oxfmt | 0 | — | 6 | S | knip | tc test | npm 11 | — | — |
| [cloudflare/serverless-registry](https://github.com/cloudflare/serverless-registry/tree/a73605d6d5587286eb9cfcb910148f7d1423f218) | workers | 1,622 | eslint | prettier | 0 | — | 6 | SORFLAI | — | tc lint fmt test sem | pnpm 11 | age 1440, excl, ab | — |
| [cloudflare/templates](https://github.com/cloudflare/templates/tree/9674298a122ac464f8d4d8d2b38c3491d6b35d18) | workers W | 2,191 | eslint +7 | prettier | 4 | — | 5 | SFLAI | — | test sem | pnpm 10 | obd | A C |
| [cloudflare/vibesdk](https://github.com/cloudflare/vibesdk/tree/32c9e429cd2712ea5959a89f65ae434162b89229) | workers W Fx | 5,503 | oxlint (Vite+), eslint | prettier, oxfmt | 3 | — | 5 | S | knip | tc lint fmt test sem | bun | — | A C |
| [cloudflare/vinext](https://github.com/cloudflare/vinext/tree/68469e51dc51c88286220abcea6a325c3cf21eea) | workers W | 9,467 | oxlint+ta (Vite+) | oxfmt | 3 | — | 7 | S | knip | lint test knip zizmor | pnpm 11 | age 1440, ab, exotic, dbot 1d | A C .c |
| [cloudflare/workers-oauth-provider](https://github.com/cloudflare/workers-oauth-provider/tree/f6ce02ec9e40a1789397339e18e90a6eb163539e) | workers W | 1,909 | — | prettier | 0 | — | 5 | SI | — | tc fmt test sem | npm | — | A |
| [cloudflare/workers-sdk](https://github.com/cloudflare/workers-sdk/tree/4bdaacb4b8dd9ed85df1b3b2ff3653758be82178) | workers W | 4,812 | oxlint+ta | oxfmt | 107 | W0 | 6 | SI | — | tc lint fmt test zizmor sem | pnpm 12 | age 1440, excl, ab, exotic, dbot 1d | A C |
| [code-yeongyu/oh-my-openagent](https://github.com/code-yeongyu/oh-my-openagent/tree/e8c557d8643900946004c7e703a3d93dd771c632) | top-300 W | 71,508 | oxlint+ta, eslint +14 | prettier, oxfmt, biome | 85 | — | 7 | S | knip | tc lint fmt test knip | bun | — | A C .c |
| [coder/code-server](https://github.com/coder/code-server/tree/89f2357a1bf611f3c3612b842b7b6495a36c1dfb) | top-300 | 80,079 | eslint | prettier | 12 | W0 | 5 | SRL | — | lint fmt test audit codeql | pnpm 12 | ab, sdb, dbot 7d | — |
| [codex-team/editor.js](https://github.com/codex-team/editor.js/tree/4ae4dfe1d01655dc40694a265d0d3c5d3f044730) | top-300 | 32,019 | eslint, tslint | — | 1 | — | 5 | S | — | lint test | yarn | — | — |
| [colbymchenry/codegraph](https://github.com/colbymchenry/codegraph/tree/6b9839fe13e62d8ea2836f49dbd043b0ef05b398) | top-300 W | 80,152 | — | — | 0 | — | 5 | SURFLA | — | test | npm | — | A C .c Cu |
| [colinhacks/zod](https://github.com/colinhacks/zod/tree/4690a905c2364ec0be6293ff663bc61a903b6184) | top-300 Fx | 44,607 | biome +1 | biome | 17 | — | 5 | SEORFLAI | — | lint fmt test zizmor | nub 0 | — | A C .c Cu |
| [ComposioHQ/composio](https://github.com/ComposioHQ/composio/tree/64b91cb579e964b3ecedefc7b3d30a6a44662ab1) | top-300 W Fx | 31,587 | oxlint+ta +1 | prettier | 32 | — | 7 | S | knip | tc lint fmt test knip audit zizmor | pnpm 11 | age 4320, excl, ab | A C .c |
| [continuedev/continue](https://github.com/continuedev/continue/tree/5522c6f44ca0ac3528b37244818fbfa39b5af470) | top-300 | 36,668 | eslint+ta +4 | prettier | 21 | — | 5 | — | — | tc lint fmt test | npm | — | .c |
| [CopilotKit/CopilotKit](https://github.com/CopilotKit/CopilotKit/tree/3bddf3c9cc8e14227768e79598415335d41bb8b4) | top-300 W | 39,263 | oxlint, eslint +2 | oxfmt | 10 | — | 5 | SUI | — | tc lint fmt test zizmor | pnpm 10 | obd | A C .c Cu |
| [Crosstalk-Solutions/project-nomad](https://github.com/Crosstalk-Solutions/project-nomad/tree/f0786a0fa5daf3f3fd6a8e9ee6d49f2bed0a836f) | top-300 | 45,484 | eslint +1 | prettier | 0 | — | 5 | LAIW | — | — | npm | — | — |
| [cypress-io/cypress](https://github.com/cypress-io/cypress/tree/6445d78857787cf52d9b17461f062fe0ae065c04) | top-300 | 51,058 | eslint+ta, tslint +49 | — | 50 | RUD | 5 | U | knip | lint test | yarn 1 | ren 7 days | A C .c |
| [date-fns/date-fns](https://github.com/date-fns/date-fns/tree/a9739fb3e5384a810e90d7376446f6d84ecc5029) | top-300 | 36,657 | oxlint+ta | oxfmt | 22 | — | 7 | SOVI | — | lint test | pnpm | excl, ab | A |
| [DayuanJiang/next-ai-draw-io](https://github.com/DayuanJiang/next-ai-draw-io/tree/de622acf32337e7310ad6c5503300d78efd125f1) | top-300 W | 37,536 | biome | biome | 15 | — | 5 | SI | — | tc lint fmt test | npm | — | — |
| [deepseek-ai/deepseek-harness](https://github.com/deepseek-ai/deepseek-harness/tree/bb6cdc38265d7e445b9ae6e18ff025cc918a9b87) | top-300 | 294,451 | oxlint+ta | — | 12 | RUD | 6 | SUEOFLAW | — | tc lint test | pnpm 11 | excl, ab, dbot 30d | A C .c |
| [deepseek-ai/dsh-superagent-prototype](https://github.com/deepseek-ai/dsh-superagent-prototype/tree/8c32a9dc5d72c033816c6a8110b37f40cf94fba4) | top-300 | 25,464 | — | — | 0 | — | 6 | SUVW | — | — | pnpm 11 | — | — |
| [DefinitelyTyped/DefinitelyTyped](https://github.com/DefinitelyTyped/DefinitelyTyped/tree/65bb40622fd79b7b21fc2eae56d1d431ba109e14) | top-300 | 51,529 | eslint +1832 | dprint | 12 | — | 7 | — | — | tc lint fmt test | pnpm 10 | age 0 | C |
| [directus/directus](https://github.com/directus/directus/tree/d104ddba0400fdc4302f28071a8870dbb25a1ce6) | top-300 | 39,006 | eslint | prettier | 6 | — | 6 | VD | — | lint fmt test codeql | pnpm 12 | ab | A .c Co |
| [discordjs/discord.js](https://github.com/discordjs/discord.js/tree/a48c46c3d7f7b3b8671e6992063b0ec7422f5bdd) | top-300 W | 26,854 | oxlint | oxfmt | 28 | RUD | 7 | SUEORFLAI | — | lint test | pnpm 12 | excl, ab | — |
| [DIYgod/RSSHub](https://github.com/DIYgod/RSSHub/tree/86e92edcb5bb278e67170d4914a809eb188a0be8) | top-300 W | 47,670 | oxlint+ta, eslint | oxfmt | 56 | — | 6 | SI | knip | tc lint test knip codeql sem | pnpm 12 | age 0, ab, exotic | A |
| [documenso/documenso](https://github.com/documenso/documenso/tree/d95266f575cc37c1b1e154273ff474c680b41ed4) | app | 16,093 | biome | biome | 5 | — | 5 | SI | — | lint test codeql | npm 11 | — | A Cu |
| [Dokploy/dokploy](https://github.com/Dokploy/dokploy/tree/740b8c165a3168fcc26c94c1b1c169f88e54e1b7) | top-300 | 39,053 | biome | biome | 18 | — | 7 | S | — | tc lint test | pnpm 10 | obd | C .c |
| [dream-num/univer](https://github.com/dream-num/univer/tree/fca281540fc243c354f3aacbb550c9b1aef823d1) | top-300 | 32,636 | eslint | — | 38 | EC | 6 | SOFI | — | tc lint test codeql sem | pnpm 12 | excl, ab | — |
| [drizzle-team/drizzle-orm](https://github.com/drizzle-team/drizzle-orm/tree/3bcb6a27ec1f4f1602aeeb0af2f5aec61010d72d) | top-300 | 36,602 | eslint+ta | dprint | 29 | — | 5 | SUORFPI | — | lint test codeql | pnpm 10 | obd | — |
| [dsherret/ts-morph](https://github.com/dsherret/ts-morph/tree/5ba85f987c10603632a2d418af450c5011d33ce0) | library | 6,238 | — | dprint | 0 | — | 6 | SRF | — | test | deno | — | — |
| [dubinc/dub.link](https://github.com/dubinc/dub.link/tree/d491d094ff6d0285916338ce9df27a21690df4e8) | top-300 | 25,300 | eslint | prettier | 0 | — | 5 | SI | — | test | pnpm 9 | — | — |
| [dubinc/dub.link](https://github.com/dubinc/dub.link/tree/d491d094ff6d0285916338ce9df27a21690df4e8) | app | 25,300 | eslint | prettier | 0 | — | 5 | SI | — | test | pnpm 9 | — | — |
| [earendil-works/pi](https://github.com/earendil-works/pi/tree/9f5b798945f37ec9419664024fa4bc6a540ad0f0) | top-300 W | 126,991 | biome +3 | biome | 5 | — | 7 | SVXW | — | tc lint fmt test audit zizmor | npm | — | A |
| [Effect-TS/discord-bot](https://github.com/Effect-TS/discord-bot/tree/98c199edeb3111634c54a33b4b4015212501f629) | effect Fx | 103 | oxlint | prettier | 1 | — | 7 | SEFLIW | — | — | pnpm 10 | obd | A |
| [Effect-TS/effect](https://github.com/Effect-TS/effect/tree/bbe54717a270391f7a84cb82866cfa1275e11820) | effect Fx | 17,942 | oxlint +1 | dprint | 31 | — | 7 | SEOFLAVXW | — | tc lint fmt test | pnpm 11 | ab | — |
| [Effect-TS/effect-smol](https://github.com/Effect-TS/effect-smol/tree/3a1128c7684e04d34d9f541f77adaac38a513056) | effect Fx | 779 | oxlint +1 | dprint | 29 | — | 7 | SEOFLAVW | — | lint test | pnpm 10 | obd | A |
| [Effect-TS/language-service](https://github.com/Effect-TS/language-service/tree/cb91d700a10e86de46d57b94261d4dcc9c92fc20) | effect Fx | 439 | eslint | — | 27 | — | 5 | SEFLI | — | lint test | pnpm 8 | — | C |
| [egoist/tsup](https://github.com/egoist/tsup/tree/198479b814f5981032dc0b7cd52c4b9e4b699ac3) | cli | 11,466 | — | prettier | 0 | — | 4 | SLVI | — | test | pnpm | ab | — |
| [Egonex-AI/Understand-Anything](https://github.com/Egonex-AI/Understand-Anything/tree/0d4ee57b5a517e674684ed7a14e027924878b1c2) | top-300 | 96,332 | eslint | — | 1 | — | 5 | S | — | lint test | pnpm 10 | ab, obd | C |
| [elastic/kibana](https://github.com/elastic/kibana/tree/8195795a7964e0e0b9aa58f6e017b6eb862529ab) | app | 21,422 | oxlint | oxfmt | 1 | — | 6 | SLI | knip | lint test codeql zizmor | pnpm 12 | excl, ab, sdb, ren 7 days | A .c |
| [element-plus/element-plus](https://github.com/element-plus/element-plus/tree/d9eb29fc7efc91dcbb1be22923c18fe41c19797a) | top-300 | 27,905 | eslint | prettier | 29 | W0 | 6 | SL | — | tc lint test zizmor | pnpm 12 | age 1440, excl, ab, ren 1 day | A |
| [elysiajs/elysia](https://github.com/elysiajs/elysia/tree/e212071ad4197cadcb9d95027ba8b9d1dea9dd20) | framework | 19,550 | eslint | prettier | 11 | — | 5 | S | knip | test | bun | — | A C |
| [Eugeny/tabby](https://github.com/Eugeny/tabby/tree/4f0654da4b95ed5b68a34abd09e15d268535c82d) | top-300 | 75,836 | eslint+ta | — | 0 | — | 4 | RFL | — | lint test codeql | yarn | — | — |
| [every-app/open-seo](https://github.com/every-app/open-seo/tree/e00d5d6a1d06842a056f7cb75c858d6cc7c7c6e9) | top-300 W Fx | 30,539 | oxlint+ta | prettier | 3 | — | 7 | SI | knip | tc test | pnpm 10 | age 11520, excl, ab, dbot 8d | A .c |
| [EveryInc/compound-engineering-plugin](https://github.com/EveryInc/compound-engineering-plugin/tree/b1c12a3758e9b5c183b6b2f51ce3cdbef73dcbe0) | top-300 | 26,452 | — | — | 0 | — | 5 | S | — | tc test | bun | — | A C .c |
| [evoluhq/evolu](https://github.com/evoluhq/evolu/tree/4eedb2272841bdeb2d7c3387784ba157d2f33f1c) | effect W | 1,929 | oxlint | prettier | 5 | RUD | 6 | SEORFLAVIXW | — | tc lint fmt test | pnpm 12 | age 1440, ab, trust, dbot 7d | A |
| [excalidraw/excalidraw](https://github.com/excalidraw/excalidraw/tree/3eeb6026bc7f25884491fbadc1941aaffe0ed104) | top-300 | 137,363 | eslint +3 | prettier | 3 | W0 | 5 | SFI | — | tc lint test | pnpm 11 | age 10080, excl, ab | A C Co |
| [expo/expo](https://github.com/expo/expo/tree/2745b4326105bd1c35b479c7de2afe7b97a4e9cc) | top-300 W | 54,078 | oxlint, eslint+ta +146 | prettier, oxfmt | 29 | W0 | 6 | — | — | tc lint fmt test | pnpm | age 1440, excl, ab, exotic, sdb | A .c |
| [fabricjs/fabric.js](https://github.com/fabricjs/fabric.js/tree/66f4534eb13c2bbd5e149bf15620f72d3fdeb3dd) | top-300 | 31,583 | oxlint+ta | oxfmt | 24 | — | 6 | S | — | tc lint test codeql | pnpm 11 | ab | A |
| [fingerprintjs/fingerprintjs](https://github.com/fingerprintjs/fingerprintjs/tree/7a738d0e9920c7431b34aff24b345a21f9054855) | top-300 | 28,969 | eslint+ta | prettier | 1 | W0 | 5 | SRLA | — | lint test codeql | yarn | — | — |
| [firebase/firebase-js-sdk](https://github.com/firebase/firebase-js-sdk/tree/69fec75253678ed643c5f06550a51467973553bf) | library | 5,166 | eslint+ta +36 | prettier | 2 | — | 5 | S | — | tc lint fmt test | yarn 1 | — | A |
| [firecrawl/open-lovable](https://github.com/firecrawl/open-lovable/tree/806b8072f28afea11fa2b028cac1449eff74c511) | top-300 | 29,071 | eslint | — | 4 | — | 5 | SI | — | — | pnpm | — | — |
| [Fission-AI/OpenSpec](https://github.com/Fission-AI/OpenSpec/tree/288182470c89874d098609396b98ce129ff4d4ab) | top-300 W | 77,013 | eslint | — | 5 | — | 6 | S | — | tc lint test audit dr | pnpm 10 | ab, dbot 7d | A |
| [floating-ui/floating-ui](https://github.com/floating-ui/floating-ui/tree/c3042f1f37d96dfadff1d8894daa31e120d89ed4) | top-300 | 32,950 | eslint | prettier | 10 | — | 5 | S | — | test | pnpm 9 | — | — |
| [floydspace/effect-aws](https://github.com/floydspace/effect-aws/tree/5213a5d0518b946bd918178386cc4412e8e646f7) | effect Fx | 221 | eslint | — | 26 | — | 5 | SRFLAI | — | — | pnpm 10 | — | A Co |
| [formatjs/formatjs](https://github.com/formatjs/formatjs/tree/6a95f7d82fefc8c37403d3902c3c11bee8a6d5c1) | library | 14,768 | oxlint, eslint +2 | oxfmt | 3 | — | 7 | SFLAVDW | — | test | pnpm 12 | excl, ab, ren 7 days | A C |
| [formbricks/formbricks](https://github.com/formbricks/formbricks/tree/e262c28588031150982bfd8cc7c1ae586d5d83a7) | app | 13,376 | oxlint+ta +26 | prettier | 41 | RUD | 5 | SLAI | — | tc lint fmt test codeql zizmor | pnpm 11 | age 2880, excl, ab, dbot 2d | A C .c |
| [freeCodeCamp/freeCodeCamp](https://github.com/freeCodeCamp/freeCodeCamp/tree/1c80923ff5006e7a3612fce0345b376750db2460) | top-300 | 460,220 | oxlint +14 | prettier | 0 | W0 | 7 | SU | knip | lint fmt test | pnpm 12 | age 10080, excl, ab | Co |
| [FuelLabs/fuels-ts](https://github.com/FuelLabs/fuels-ts/tree/637103d5f3210d3edbf0fb10d246d14a998bb414) | top-300 | 42,856 | eslint+ta +4 | prettier | 16 | EC RUD W0 | 5 | SO | knip | lint test audit codeql | pnpm 9 | — | — |
| [garrytan/gbrain](https://github.com/garrytan/gbrain/tree/5a8279cca53c7f74b27fff70020f59e4f58a3491) | top-300 | 34,295 | — | — | 0 | — | 5 | S | — | tc lint fmt test audit sem osv | bun | — | A C |
| [garrytan/gstack](https://github.com/garrytan/gstack/tree/a3f7389b675ded2cd8de088c7cf67f5f03cdb193) | top-300 | 143,879 | — | — | 1 | — | 7 | S | — | tc lint test codeql dr osv | bun | — | A C |
| [getpaseo/paseo](https://github.com/getpaseo/paseo/tree/f65f2670bf0a906601958828715d15746fc71492) | top-300 W | 27,981 | oxlint, eslint +2 | oxfmt | 10 | — | 5 | SI | knip | tc lint fmt test | npm | dbot 7d | A C .c |
| [getredash/redash](https://github.com/getredash/redash/tree/4b6a2fad4c304960cc3a3c97d38184a86f6335fc) | top-300 W | 28,924 | biome | biome | 11 | W0 | 6 | VI | — | lint test | pnpm 10 | obd | — |
| [getsentry/sentry-javascript](https://github.com/getsentry/sentry-javascript/tree/cdd91dbc3f5b033b1f7b0e3872241375852bd7ed) | library W | 8,805 | oxlint+ta, eslint+ta +62 | oxfmt | 22 | RUD | 7 | SURFI | — | tc lint fmt test codeql | pnpm 12 | excl, ab | A .c |
| [GitbookIO/gitbook](https://github.com/GitbookIO/gitbook/tree/5e9a802e539b6412b71def18cba5cbb2c3eda7d6) | top-300 W | 29,122 | oxlint | oxfmt | 0 | — | 5 | SUEORFPLAI | — | tc lint fmt test | bun 1 | — | A C .c |
| [gitroomhq/postiz-app](https://github.com/gitroomhq/postiz-app/tree/3319799348ea81808d7f9bcc83519ddf5095914c) | top-300 | 43,712 | eslint +3 | prettier | 8 | — | 5 | SF | — | codeql | pnpm 10 | obd | C .c Co |
| [google-gemini/gemini-cli](https://github.com/google-gemini/gemini-cli/tree/1ae374fd57f77d95d0860c506b7e0c235cc0e085) | top-300 | 109,944 | eslint+ta | prettier | 11 | W0 | 5 | SORPLV | — | tc lint fmt test codeql | npm | dbot on | G |
| [google-labs-code/design.md](https://github.com/google-labs-code/design.md/tree/326ec860e51fce0241ce4d750df0fe880a374759) | top-300 | 29,970 | — | — | 0 | — | not found | SUE | — | lint test | bun 1 | — | — |
| [GoogleChromeLabs/squoosh](https://github.com/GoogleChromeLabs/squoosh/tree/e8d35e0fb66eb16eff6fe8fc773eabcbb7128de3) | top-300 | 26,295 | — | prettier | 0 | — | 4 | S | — | — | npm | — | — |
| [GrapesJS/grapesjs](https://github.com/GrapesJS/grapesjs/tree/b2c8cadfd87d22e06a51f62493dc7e68a0707db6) | top-300 | 26,517 | eslint | prettier | 32 | — | 5 | SFI | — | lint fmt test | pnpm 9 | — | — |
| [graphql/graphql-js](https://github.com/graphql/graphql-js/tree/a4bf9ebf52062ddae62000b7497c71ae5fc004ff) | library | 20,356 | eslint+ta | prettier | 183 | RUD W0 | 6 | SEOLAVIXD | — | tc lint test codeql dr | npm | noscripts | — |
| [h3js/h3](https://github.com/h3js/h3/tree/13f2211349a16ba0cf04531691acf70ed177489b) | framework | 5,684 | oxlint | oxfmt | 8 | — | 7 | SOVIXD | — | tc lint test | pnpm | excl, ab | A C |
| [heroui-inc/heroui](https://github.com/heroui-inc/heroui/tree/6c75c9c64d93325548f2c2affa98aa404bceba37) | top-300 | 31,425 | eslint +4 | prettier | 18 | W0 | 5 | SUOFPLAVI | — | tc lint test | pnpm 12 | age 0, ab | A C .c |
| [hexojs/hexo](https://github.com/hexojs/hexo/tree/ea089252895bf579a0464c8832fb229a281e15ec) | top-300 | 41,793 | eslint | — | 6 | — | 5 | — | — | lint test dr | npm | — | — |
| [heygen-com/hyperframes](https://github.com/heygen-com/hyperframes/tree/59332085c42a38a470e3332374c24460d22aa6c5) | top-300 | 101,884 | oxlint | oxfmt | 0 | — | 5 | SU | knip | tc lint fmt test codeql | bun | — | A C .c |
| [HeyPuter/puter](https://github.com/HeyPuter/puter/tree/f9ade1e888ff891752bf72cdce8048c4dda9b597) | top-300 W | 44,374 | eslint+ta | prettier | 0 | — | 5 | S | — | tc test | npm | — | A C |
| [homebridge/homebridge](https://github.com/homebridge/homebridge/tree/40cbf08eed3785fa272be7d147704b0368d7c059) | top-300 | 25,592 | eslint | — | 12 | — | 6 | S | — | lint test | npm | — | C Co |
| [honojs/hono](https://github.com/honojs/hono/tree/f6e5ce1473781ffa1fa245c78c4767a78988515c) | top-300 | 33,461 | oxlint (Vite+) | oxfmt | 19 | — | 6 | S | — | lint test | pnpm 12 | ab | — |
| [honojs/middleware](https://github.com/honojs/middleware/tree/7122bf5fc5a0792efecc52ec6e7911364c311210) | workers Fx | 1,014 | eslint+ta | prettier | 31 | RUD RUIC | 6 | SUEORFPLAI | — | tc lint test | pnpm 11 | ab, dbot 7d | — |
| [hoppscotch/hoppscotch](https://github.com/hoppscotch/hoppscotch/tree/f690151d3f262c97305f87ddf141c6c39699b21e) | top-300 | 81,102 | eslint+ta +7 | prettier | 15 | — | 5 | s-F | — | test | pnpm 10 | age 4320, excl, obd | — |
| [huntabyte/bits-ui](https://github.com/huntabyte/bits-ui/tree/10edd575c218ac2e79b93455121295030cc0ce05) | library W | 3,710 | oxlint | oxfmt | 22 | — | 6 | — | — | tc lint test | pnpm 10 | obd | — |
| [hypit-ai/hypit](https://github.com/hypit-ai/hypit/tree/11ddf34c5a5f20cc17e82e9277fc879d2c371fd3) | top-300 | 33,218 | — | — | 0 | — | 5 | SUEV | — | test | pnpm 10 | — | .c |
| [ianstormtaylor/slate](https://github.com/ianstormtaylor/slate/tree/ff46ae0002525ed768c104df4918243f6acc4ec5) | top-300 | 31,758 | eslint | prettier | 4 | — | 6 | S | — | tc lint test codeql | yarn 4 | — | — |
| [immich-app/immich](https://github.com/immich-app/immich/tree/a24ee80125fa0450527b52065fc80d4c57e82e19) | top-300 | 121,360 | eslint+ta +3 | prettier | 59 | W0 | 6 | — | — | tc lint fmt test codeql zizmor | pnpm 12 | excl, ab | A |
| [immutable-js/immutable-js](https://github.com/immutable-js/immutable-js/tree/46324736b59370ef77c235a89afa5daecf703c55) | top-300 | 33,017 | eslint+ta | prettier | 25 | — | 5 | SUOVI | — | tc lint test | npm | — | — |
| [Infisical/infisical](https://github.com/Infisical/infisical/tree/ea7b2461f40b32835afaf284dde10e9a9132e9f5) | top-300 | 34,004 | oxlint+ta +2 | oxfmt | 100 | RUD W0 | 7 | — | — | tc lint test | npm | — | A C |
| [inngest/inngest-js](https://github.com/inngest/inngest-js/tree/ef8a82a9b52d108058e1036600226558572541eb) | library | 1,029 | biome, eslint +3 | biome | 26 | — | 5 | SUORFVIW | — | tc lint fmt test audit | pnpm 10 | obd | A C |
| [iOfficeAI/AionUi](https://github.com/iOfficeAI/AionUi/tree/e108b6b56b1a6eb99a00904878d0582f657b2908) | top-300 | 34,838 | oxlint | prettier, oxfmt | 2 | — | 5 | — | — | tc lint fmt test | bun | — | A C .c |
| [ionic-team/capacitor](https://github.com/ionic-team/capacitor/tree/3b5896e0b3ebeaa470aefd26cd1e92ae76049479) | cli | 17,277 | eslint | prettier | 0 | — | 5 | — | — | lint test | — | — | A C |
| [ionic-team/ionic-framework](https://github.com/ionic-team/ionic-framework/tree/089e387711664a3a0591e1ea6374e884e407e9af) | top-300 | 52,807 | eslint+ta +7 | prettier | 14 | — | 6 | SRLA | — | lint test codeql | npm | ren 3 days | — |
| [ItzCrazyKns/Vane](https://github.com/ItzCrazyKns/Vane/tree/81b04e803e4b286f5be6b4a937d4d5904542b298) | top-300 | 38,509 | eslint | prettier | 0 | — | 5 | SI | — | — | yarn | — | — |
| [JedWatson/react-select](https://github.com/JedWatson/react-select/tree/4b6948078684bee394e09dd8e7cdc2d7f89e0fad) | top-300 | 28,001 | eslint | prettier | 2 | — | 4 | S | — | — | yarn | — | — |
| [jestjs/jest](https://github.com/jestjs/jest/tree/a47fa649a8f20e79f7740d59941e2388cfe89a51) | top-300 | 45,457 | eslint | prettier | 165 | EC | 5 | SORFLAI | — | tc lint test | yarn 4 | yarn-age 3d, ren 3 days | C .c Co |
| [JimLiu/baoyu-skills](https://github.com/JimLiu/baoyu-skills/tree/bf1ff076e25f8da4a339eb1c8cf03361fea5ea4c) | top-300 | 28,402 | — | — | 0 | — | 5 | — | — | test | npm | — | C .c |
| [jitsi/jitsi-meet](https://github.com/jitsi/jitsi-meet/tree/c2261165120c38d5a82335cda3631bf7fbbde8ee) | top-300 | 30,413 | eslint+ta +3 | — | 3 | W0 | 5 | — | — | tc lint test | npm | — | C |
| [karakeep-app/karakeep](https://github.com/karakeep-app/karakeep/tree/da44c58cfe5d10e1941540492a242c635df999f1) | top-300 | 31,229 | oxlint +19 | oxfmt | 14 | — | 7 | SI | — | tc lint test | pnpm 11 | excl, ab, trust, exotic | A C .c G |
| [KeygraphHQ/shannon](https://github.com/KeygraphHQ/shannon/tree/ccd96a286f635c6d1d7ccab1e353f7146ed81fc0) | top-300 | 53,328 | biome | biome | 2 | — | 5 | SUEORFLA | — | — | pnpm 10 | obd, noscripts | C .c |
| [Kilo-Org/kilocode](https://github.com/Kilo-Org/kilocode/tree/a360e0ee2a86c9bfab2aa46565dfe7e2571c75a1) | top-300 Fx | 28,305 | oxlint+ta, eslint +1 | prettier | 13 | — | 5 | SUOFV | knip | tc lint fmt test knip codeql | bun 1 | bun-age 410520, dbot 7d | A |
| [koala73/worldmonitor](https://github.com/koala73/worldmonitor/tree/553dcd0051f63dba9ce1594ba661bb6fc2b1e9e2) | top-300 W | 94,082 | biome | — | 30 | — | 6 | SUFLAI | — | tc lint test codeql | npm | — | A |
| [Kong/insomnia](https://github.com/Kong/insomnia/tree/b0f760f2da39e7b3200d79ea136ab7ce3cb98c2c) | top-300 | 40,223 | eslint | prettier | 45 | — | 5 | — | — | tc lint test sem | npm | — | A C .c |
| [kwhitley/itty-router](https://github.com/kwhitley/itty-router/tree/ec4264f429c04e5f2a40a5b5466b9414254601d1) | workers | 2,056 | eslint | — | 0 | — | not found | SF | — | lint test | bun | — | — |
| [kysely-org/kysely](https://github.com/kysely-org/kysely/tree/5f4c40d288e083e2db6fd011ea859f0969671eaf) | library | 14,414 | — | prettier | 0 | — | 7 | SV | — | tc lint test audit codeql zizmor | pnpm 12 | excl, ab, trust, dbot 1d | A C |
| [labring/FastGPT](https://github.com/labring/FastGPT/tree/28836d0f5b6c3db36b240fd2c599e09a0e8160ba) | top-300 | 30,196 | eslint | prettier | 4 | RUD | 6 | SI | — | tc lint test | pnpm 10 | obd | A C |
| [langchain-ai/langchainjs](https://github.com/langchain-ai/langchainjs/tree/3c800266a21f9ca9f3fd2bf90c16116faaec1ed0) | library W | 18,395 | oxlint, eslint +7 | oxfmt | 56 | — | 7 | S | — | tc lint fmt test | pnpm 10 | — | A |
| [langfuse/langfuse](https://github.com/langfuse/langfuse/tree/370bd76bf28d92c9b7140832dc3c3f97a812aa39) | top-300 | 38,550 | oxlint+ta +4 | oxfmt | 39 | RUD W0 | 6 | SI | knip dc | tc lint fmt test knip codeql zizmor | pnpm | age 7200, excl, ab, trust, dbot 7d | A |
| [laurent22/joplin](https://github.com/laurent22/joplin/tree/24c86e8e61fa6523e7a0c9872e7e97b9bb99794e) | top-300 | 57,596 | eslint+ta +1 | prettier | 9 | — | 6 | s-RFLA | — | test | yarn 4 | yarn-age 1w | C |
| [lerna/lerna](https://github.com/lerna/lerna/tree/28d09c00e46d4a4f02f527e1ecaf241113c03886) | top-300 | 36,029 | oxlint | oxfmt | 10 | — | 6 | — | — | lint fmt test | npm 12 | ren 7 days | A C |
| [LibreChat-AI/LibreChat](https://github.com/LibreChat-AI/LibreChat/tree/bb784041205eae78eeb96060e8bd9ef45b3cb63a) | top-300 | 48,169 | eslint+ta | prettier | 34 | W0 | 5 | SI | — | tc lint fmt test | npm 11 | — | A .c |
| [LibreSpark/LibreTV](https://github.com/LibreSpark/LibreTV/tree/f1e98e9d0977bd135ac125c7cabe86ebdca89935) | top-300 | 27,667 | eslint | — | 0 | — | 5 | SI | — | tc lint test | npm | — | — |
| [linshenkx/prompt-optimizer](https://github.com/linshenkx/prompt-optimizer/tree/878f6fda44dc09fa094f89329fa2d55e5c818248) | top-300 W | 43,619 | eslint +2 | — | 7 | — | 5 | SV | — | test | pnpm 10 | obd | — |
| [lissy93/web-check](https://github.com/lissy93/web-check/tree/e2421fa49ac55b9f6f5fa5695948f66a12f6c85b) | top-300 | 35,798 | eslint +1 | prettier | 0 | — | 6 | SFI | — | tc lint fmt test codeql zizmor dr | yarn 1 | dbot 7d | — |
| [livestorejs/livestore](https://github.com/livestorejs/livestore/tree/b7e3d4a777128e8720f1a128b5ee5c41d1c16285) | effect W Fx | 3,775 | oxlint +1 | oxfmt | 68 | — | 7 | UEORFVIXW | — | tc lint test | pnpm 12 | excl, ab | A .c Cu |
| [lobehub/lobehub](https://github.com/lobehub/lobehub/tree/580e41e166688af7ca584b8758097d0f31aa5ef2) | top-300 W | 86,647 | oxlint, eslint | prettier | 15 | — | 6 | SI | knip | tc lint test codeql | pnpm 12 | excl, ab | A .c G |
| [logto-io/logto](https://github.com/logto-io/logto/tree/dab09dc636a2eb5310330752eb769caf805a70f2) | app | 15,059 | eslint+ta +2 | — | 5 | — | 5 | SUFI | — | lint test codeql | pnpm | excl, ab | A |
| [lucide-icons/lucide](https://github.com/lucide-icons/lucide/tree/bc3f40176b3c9a1a1a926652a1c4de414d8d6356) | top-300 | 26,468 | eslint+ta +1 | prettier | 4 | — | 6 | SFI | — | tc lint fmt test | pnpm 12 | ab | Co |
| [lyswhut/lx-music-desktop](https://github.com/lyswhut/lx-music-desktop/tree/84b463818107c13933505d937519f3554225f537) | top-300 | 56,330 | eslint+ta +5 | — | 0 | — | 5 | S | — | lint test | npm | — | — |
| [made-in-common/ni](https://github.com/made-in-common/ni/tree/d27dccd94e04acd1bef06e679f50cdca78c6a6eb) | cli | 8,324 | eslint | — | 0 | — | 6 | S | — | tc lint test | pnpm 11 | ab, obd, trust | — |
| [makeplane/plane](https://github.com/makeplane/plane/tree/9ce8ad23bab6f349b908e50f4334dbc6c87df9fd) | top-300 Fx | 64,194 | oxlint | oxfmt | 5 | W0 | 5 | SEORFLAVI | — | tc lint fmt test codeql | pnpm 11 | excl, ab | A .c Co |
| [mantinedev/mantine](https://github.com/mantinedev/mantine/tree/3639dd5d42c884b403c141c34ac2e1418b7da37f) | top-300 | 32,110 | oxlint | oxfmt | 0 | — | 6 | S | — | tc test | yarn 4 | yarn-age 0 | A C .c |
| [maotoumao/MusicFree](https://github.com/maotoumao/MusicFree/tree/831d6eda5ae2d03b801589717373ebf2211e7218) | top-300 | 29,737 | eslint | prettier | 0 | — | 5 | SUORFI | dc | tc lint test | npm | — | A C Co |
| [marktext/marktext](https://github.com/marktext/marktext/tree/95961973c99ecb8ce2a41b6b7b295d7201c6f9b2) | top-300 W | 64,915 | eslint+ta +2 | prettier | 15 | W0 | 6 | SOFI | — | tc lint test | pnpm 10 | ab | A |
| [marmelab/react-admin](https://github.com/marmelab/react-admin/tree/b1480221165a52e90e9ac16c68d9eada9f880c7e) | top-300 | 27,024 | eslint | prettier | 28 | W0 | 5 | FX | — | tc lint fmt test codeql | yarn 4 | — | C |
| [mastra-ai/mastra](https://github.com/mastra-ai/mastra/tree/3f39b9e0294f369a446446ddb49d10300e40b902) | top-300 | 30,167 | oxlint+ta +37 | prettier, oxfmt | 60 | — | 7 | SURLAI | — | tc lint fmt test codeql | pnpm 11 | age 1440, excl, ab, trust, exotic, ren 3 days | A C .c |
| [mcrovero/effect-nextjs](https://github.com/mcrovero/effect-nextjs/tree/e47523bb0a84787c56a504b452e75a04b461ff94) | effect Fx | 152 | eslint | prettier | 24 | — | 5 | SEFLI | — | lint test | pnpm 9 | — | A |
| [medusajs/medusa](https://github.com/medusajs/medusa/tree/8324aabec6ed9befe10203d327111e259c263533) | top-300 W | 37,707 | eslint+ta +9 | prettier | 26 | — | 6 | s-RL | — | tc lint fmt test | yarn 4 | — | A C .c |
| [mermaid-js/mermaid](https://github.com/mermaid-js/mermaid/tree/31f4843c02875b0f31a3d2a9d0ed3e389a965680) | top-300 | 91,440 | eslint+ta | prettier | 11 | EC RUD | 6 | SUOFVIW | knip | tc lint test knip codeql dr | pnpm 12 | age 4320, ab, ren 3 days | A C .c |
| [meta/astryx](https://github.com/meta/astryx/tree/de0e7250050d442218f4acbb91a2fab2889da600) | top-300 | 36,180 | eslint+ta | prettier | 11 | — | 6 | SI | — | tc lint fmt test | pnpm 11 | age 10080, excl, ab, dbot 7d | A C .c Co |
| [meta/docusaurus](https://github.com/meta/docusaurus/tree/b8aafafdb7e5fc621926b8f409c928a2931af89b) | top-300 | 66,905 | eslint+ta | oxfmt | 0 | RUD | 6 | SUORFIX | knip | tc lint fmt test knip codeql zizmor dr | pnpm 12 | age 10080, excl, ab, trust, exotic, sdb, dbot 7d | A .c |
| [meta/lexical](https://github.com/meta/lexical/tree/7f9e67367896a0df4b2674a3cb5106452ec78287) | library | 24,094 | eslint | prettier | 0 | RUD | 6 | S | — | lint test | pnpm 11 | age 10080, excl, ab, dbot 7d | A C .c |
| [microfeed/microfeed](https://github.com/microfeed/microfeed/tree/72e4053bbb1334282c4af32c8a1d0644e3e43e93) | workers W | 4,154 | — | — | 0 | — | 6 | SURFLAVI | — | tc test | yarn 4 | — | A C |
| [microsoft/fluentui](https://github.com/microsoft/fluentui/tree/7f3f5ea258edc85bc2181dd27f47c24def198c8a) | library | 20,472 | eslint+ta +260 | prettier | 88 | — | 5 | S | — | tc lint fmt test | yarn 4 | yarn-age 7d, noscripts | A C .c Co |
| [microsoft/playwright](https://github.com/microsoft/playwright/tree/dcbcc870499b8c4f05da35d9a52cc9c930cc5b7a) | top-300 | 102,441 | eslint+ta | — | 5 | — | 6 | SOI | — | lint test | npm | dbot 7d | A .c Co |
| [microsoft/playwright-mcp](https://github.com/microsoft/playwright-mcp/tree/0b105c561e9838fb4532d98804ac7da85c4bf345) | top-300 | 40,990 | — | — | 0 | — | not found | — | — | lint test | npm | dbot 7d | A .c |
| [microsoft/TypeScript](https://github.com/microsoft/TypeScript/tree/9cb19ed126c7a88004cb64ef52b2ecbf26f56b42) | tooling | 112,044 | eslint+ta | dprint | 21 | — | 6 | SEVW | — | tc lint fmt test codeql | npm 11 | — | A |
| [microsoft/vscode](https://github.com/microsoft/vscode/tree/21c0903dad8b20a8617300fe95acf7177f085658) | top-300 | 195,563 | oxlint+ta, eslint | prettier | 12 | — | 6 | SORLA | — | tc lint fmt test codeql zizmor | pnpm 12 | age 10080, excl, ab, sdb, dbot 7d | A Co |
| [midday-ai/midday](https://github.com/midday-ai/midday/tree/51587319f26a0ffaa9dfccab1920373cb65689b7) | app | 15,161 | biome | biome | 13 | — | 6 | SUI | — | tc lint test | bun 1 | — | — |
| [mifi/lossless-cut](https://github.com/mifi/lossless-cut/tree/717376cfb3ba172e87a687ee8a29b2f3bd5cca4c) | top-300 W | 47,041 | oxlint+ta | — | 51 | W0 | 6 | SUEORFPLAVIXW | — | tc lint test | yarn 4 | yarn-age 2880, noscripts | A .c |
| [mihomo-party-org/clash-party](https://github.com/mihomo-party-org/clash-party/tree/6b94497fe5ec932c6644c59b9a2a528587a0cc0b) | top-300 | 27,557 | eslint | prettier | 3 | — | 5 | — | — | tc lint fmt test | pnpm 11 | ab | A C |
| [mikro-orm/mikro-orm](https://github.com/mikro-orm/mikro-orm/tree/b6cc39fbf0d1752ba27fed13ea000dbff2160c30) | library | 9,291 | oxlint+ta | prettier, oxfmt | 53 | — | 7 | SOR | — | lint fmt test codeql | yarn 4 | yarn-age 1d, noscripts, ren 1 day | .c Co |
| [milind-soni/OpenMausBot](https://github.com/milind-soni/OpenMausBot/tree/c02f615769dfce9468d0ef84b2b26bee1ecacd49) | top-300 W | 32,186 | oxlint +1 | — | 0 | W0 | 7 | SFLAI | — | tc lint fmt test audit | pnpm 10 | ab, obd | A .c |
| [mobxjs/mobx](https://github.com/mobxjs/mobx/tree/0872778d60bc6e424fef02fd4f8101a0f0927802) | top-300 | 28,206 | eslint +1 | prettier | 7 | — | 5 | SRL | — | lint test | npm | — | — |
| [modelcontextprotocol/servers](https://github.com/modelcontextprotocol/servers/tree/172e0d52ae4add9ce7bbade3bfa842fce34157ce) | top-300 | 92,837 | eslint+ta | prettier | 0 | W0 | 5 | S | — | tc lint fmt test | npm | — | A .c |
| [modelcontextprotocol/typescript-sdk](https://github.com/modelcontextprotocol/typescript-sdk/tree/afbf9de8303246c7af7a60fa5baa5c85fe6e20db) | library | 13,908 | eslint +11 | prettier | 6 | — | 5 | SUORFI | — | tc test | pnpm 10 | age 10080, excl, obd | C |
| [moeru-ai/airi](https://github.com/moeru-ai/airi/tree/844d85f06b869345851c6061bcbd12d9a1b1af03) | top-300 W | 52,331 | oxlint, eslint | — | 11 | — | 6 | FLAVI | knip | tc lint test | pnpm 11 | age 4320, excl, ab | A C .c Co |
| [Molunerfinn/PicGo](https://github.com/Molunerfinn/PicGo/tree/cf104433b9761ead85da1f3bdd8bb0f4e410f27d) | top-300 | 27,569 | eslint | — | 15 | — | 5 | S | — | lint test | pnpm 10 | ab, obd | A |
| [morluto/rea](https://github.com/morluto/rea/tree/32910c8fafac9be263c5c396a951c413cc73a7cd) | top-300 W | 498,329 | oxlint | oxfmt | 12 | RUD | 7 | SUEORFV | knip | tc lint fmt test knip codeql | npm 11 | dbot 7d | A |
| [motiondivision/motion](https://github.com/motiondivision/motion/tree/e8b778f696cc243e930c4030bce1367a9849ed44) | top-300 | 36,377 | — | prettier | 0 | — | 5 | — | — | — | yarn 3 | — | A C .c Cu |
| [musistudio/claude-code-router](https://github.com/musistudio/claude-code-router/tree/6b6ca0cbc47398fb95d55cf01cc5734d45da1130) | top-300 W | 38,586 | — | — | 0 | — | 5 | SLAI | — | — | pnpm | — | — |
| [n8n-io/n8n](https://github.com/n8n-io/n8n/tree/cdce6304b4de6474d70f0e5e7e6b081c219a33ca) | top-300 | 214,047 | oxlint+ta, eslint +166 | prettier, biome | 44 | — | 6 | SRLA | knip | tc lint fmt test knip zizmor | pnpm 12 | age 2880, excl, ab, sdb | A C .c |
| [nanocoai/nanoclaw](https://github.com/nanocoai/nanoclaw/tree/eab515915d922f7d9ae3d9d70af8bb6cdfa45e18) | top-300 | 31,276 | eslint+ta | prettier | 0 | — | 6 | S | — | tc fmt test | pnpm 10 | age 4320, obd, dbot 7d | A C .c |
| [NativeScript/NativeScript](https://github.com/NativeScript/NativeScript/tree/cfc2b60ea86e3b7732a6a9b7b79216d936c484bb) | top-300 | 25,714 | eslint+ta +2 | prettier | 19 | — | 6 | s- | — | test codeql dr | npm | — | A .c |
| [NervJS/taro](https://github.com/NervJS/taro/tree/398ade4cc2821fdbf2f91f35abca8792b3f66c98) | top-300 | 37,784 | eslint +24 | prettier | 37 | — | 5 | LA | — | lint test | pnpm 10 | — | — |
| [nestjs/nest](https://github.com/nestjs/nest/tree/f4ec6fd9ff3881a2d8cc724b1c99de6be27048d3) | top-300 | 77,188 | oxlint | prettier | 4 | — | 5 | — | — | test codeql zizmor | npm | dbot 7d | — |
| [netlify/cli](https://github.com/netlify/cli/tree/2926c78d07c08a69d17425a1e15d9d01dee748bd) | cli | 1,938 | eslint+ta | oxfmt | 8 | RUD | 6 | S | — | tc lint fmt test codeql | npm 11 | — | C |
| [nextauthjs/next-auth](https://github.com/nextauthjs/next-auth/tree/a1a16a5a7780488c7449feece410033f445d0b31) | top-300 | 28,387 | eslint+ta +1 | prettier | 11 | — | 5 | SI | — | fmt test codeql | pnpm 9 | — | — |
| [nexu-io/open-design](https://github.com/nexu-io/open-design/tree/b7b1fc18b5e15c70f8fc50b183a04c4325bcea8b) | top-300 | 112,141 | — | — | 0 | — | 6 | SI | — | tc test | pnpm 10 | obd | A C .c |
| [nilbuild/developer-roadmap](https://github.com/nilbuild/developer-roadmap/tree/01eb05987c50f474ece336e957578d12d2d958bc) | top-300 | 373,791 | — | prettier | 0 | — | 5 | S | — | — | pnpm | ab | — |
| [nilbuild/driver.js](https://github.com/nilbuild/driver.js/tree/7c442ae7e2722585de297ffe97b6e3e99e951b45) | top-300 | 27,372 | — | prettier | 0 | — | 6 | SVI | — | lint test | pnpm 11 | excl, ab, obd | — |
| [nitrojs/nitro](https://github.com/nitrojs/nitro/tree/d6198558b0b84f50a933f1796c086d209322018d) | framework | 11,592 | oxlint | oxfmt | 8 | — | 7 | SOFVIX | — | tc lint test | pnpm 11 | age 1440, excl, ab, trust, exotic, sdb | A .c Co |
| [nocobase/nocobase](https://github.com/nocobase/nocobase/tree/585f28e7ce5763af1270593a3c3663ab8c766e0e) | top-300 | 25,265 | oxlint+ta, eslint+ta +80 | prettier | 42 | RUD W0 | 7 | SFLAIDW | — | tc lint test | pnpm 11 | excl, ab, sdb | A C .c |
| [nocodb/nocodb](https://github.com/nocodb/nocodb/tree/09c46400ff5e5a1195bc471e117b1f5032cae2a3) | top-300 | 65,733 | biome, eslint+ta +6 | prettier, biome | 15 | EC | 6 | — | — | lint test dr | pnpm | age 10080, excl, obd, exotic | — |
| [nolimits4web/swiper](https://github.com/nolimits4web/swiper/tree/5626b796ebadbefb67d1aaceb3a503e6188fed8e) | top-300 | 41,917 | — | oxfmt | 0 | — | 6 | SUOFVI | — | — | npm | — | — |
| [novuhq/novu](https://github.com/novuhq/novu/tree/a4db475bffb6ef5386be1406381a38ab21e7ed3e) | top-300 W | 40,506 | biome, eslint +4 | biome | 20 | W0 | 6 | s- | — | tc lint fmt test codeql dr | pnpm 11 | age 4320, excl, ab | A .c Cu |
| [nrwl/nx](https://github.com/nrwl/nx/tree/ac0382fd30a6db27af5b158ebf4e9e28c3918620) | top-300 | 29,496 | oxlint, eslint +119 | oxfmt | 59 | — | 6 | S | — | lint fmt test audit codeql | pnpm 12 | age 1440, excl, ab, obd | A C .c |
| [nuxt/nuxt](https://github.com/nuxt/nuxt/tree/b7f2880edce3be8878f3e64bd93845170545773e) | top-300 | 61,136 | eslint+ta | — | 23 | — | 6 | SUOVI | knip | tc lint test knip codeql zizmor | pnpm 12 | age 1440, excl, ab, ren 1 day | A |
| [oclif/oclif](https://github.com/oclif/oclif/tree/e4e5c9f93cae6ffffa3c6d6bc39a58abd05c8e2c) | cli | 9,619 | eslint | prettier | 14 | — | 6 | S | — | test | yarn | — | — |
| [oldj/SwitchHosts](https://github.com/oldj/SwitchHosts/tree/ea0e23600d081aab824ab27a6faefeb509312b19) | top-300 | 27,553 | eslint | prettier | 2 | — | 6 | S | — | test | npm | — | — |
| [onlook-dev/onlook](https://github.com/onlook-dev/onlook/tree/c747f1fd328316871fbf673b58f7ff3989c87869) | top-300 | 28,304 | oxlint | — | 8 | — | 7 | SFLAVI | knip | tc lint test | bun 1 | — | A C |
| [open-circle/valibot](https://github.com/open-circle/valibot/tree/1ea4098db55f211a891dd857f011d5d483f9cc60) | library W | 9,225 | eslint+ta +3 | prettier | 11 | — | 5 | — | — | lint test codeql zizmor | pnpm 12 | age 10080, excl, ab, dbot 7d | A C .c |
| [openai/openai-node](https://github.com/openai/openai-node/tree/c407729b6b24a1752ff38ab63407c4bd5703be7d) | library W | 11,314 | oxlint | prettier, oxfmt | 58 | — | 6 | SUEORPI | — | tc lint fmt test codeql | pnpm 11 | age 11520, excl, ab, trust, exotic, sdb, dbot 8d | A |
| [openclaw/openclaw](https://github.com/openclaw/openclaw/tree/dab13125d64e4506fd79835592bbfbadd04a514e) | top-300 W | 396,114 | oxlint+ta | oxfmt | 20 | — | 7 | SUORVI | knip | tc lint fmt test knip codeql zizmor | pnpm 12 | age 10080, excl, ab, exotic, dbot 7d | A .c Co |
| [OpenHands/OpenHands](https://github.com/OpenHands/OpenHands/tree/6b22a88a31ee6d00936b3e4e00d836b7b459c594) | top-300 | 95,488 | oxlint+ta, eslint | prettier | 39 | RUD | 7 | SFI | — | lint test | npm 11 | dbot 7d | A |
| [opennextjs/opennextjs-cloudflare](https://github.com/opennextjs/opennextjs-cloudflare/tree/9848455ceb5de3033d9770e09b7a00c1b31c7c1a) | workers W | 1,927 | eslint +2 | prettier | 1 | — | 5 | SUEORFPLAI | — | lint test | pnpm 10 | — | A C |
| [openstatusHQ/openstatus](https://github.com/openstatusHQ/openstatus/tree/38afc8aef140664e37bdadacd94700df4a059a85) | app Fx | 9,308 | oxlint+ta | oxfmt | 6 | RUD | 7 | SI | — | lint fmt test | pnpm 12 | age 1440, excl, ab, trust | A C .c |
| [outline/outline](https://github.com/outline/outline/tree/53321285d54eff1fbf968e177ad2e49e258a307a) | top-300 | 41,559 | oxlint+ta +3 | oxfmt | 10 | — | 7 | s-RI | — | tc lint test audit codeql | yarn 4 | yarn-age 4320, noscripts, dbot on | A .c |
| [panva/jose](https://github.com/panva/jose/tree/58bb92ae61193d83eb6cb7dc4a538b435d9eb822) | workers | 7,922 | — | prettier | 0 | — | 6 | SORLAVX | — | tc test codeql zizmor | npm | — | — |
| [paperclipai/paperclip](https://github.com/paperclipai/paperclip/tree/1d83638776f61f9623101764fe0016aba4823567) | top-300 W | 121,554 | — | — | 0 | — | 7 | SI | — | tc test audit dr | pnpm 9 | — | A .c |
| [pascalorg/editor](https://github.com/pascalorg/editor/tree/4a890f430ff20d7f010a8b97a1c9591ce8397906) | top-300 | 26,203 | biome, eslint +1 | biome | 39 | W0 | 6 | SUVI | — | tc lint fmt test | bun 1 | — | A C .c G Co |
| [payloadcms/payload](https://github.com/payloadcms/payload/tree/c1ae07a08e97dbc63b44ecb0ab542cda72a2b924) | top-300 | 46,251 | oxlint+ta, eslint+ta +2 | oxfmt | 30 | RUD | 6 | SUOI | — | tc lint fmt test zizmor | pnpm 11 | excl, ab | A .c |
| [pear-devs/pear-desktop](https://github.com/pear-devs/pear-desktop/tree/5ef196ff050c8f034e9323ba6b5a376114114411) | top-300 | 34,231 | oxlint+ta | oxfmt | 20 | — | 7 | S | — | lint test dr | pnpm | age 360, excl, ab | — |
| [pingdotgg/t3code](https://github.com/pingdotgg/t3code/tree/1dde99c27c87b3438b01b79b7a273f297aa26bdc) | top-300 W Fx | 99,171 | oxlint+ta (Vite+) +3 | oxfmt, dprint | 112 | RUD | not found | SUEOVXW | knip | lint fmt test knip | pnpm 12 | excl, ab | A C .c Cu |
| [pingdotgg/uploadthing](https://github.com/pingdotgg/uploadthing/tree/2656a9a5cc69619e57de76d8b5d2aced40c1fa89) | effect Fx | 5,393 | eslint+ta +10 | prettier | 7 | RUD W0 | 5 | SUEIX | — | tc lint fmt test | pnpm 10 | — | — |
| [pixijs/pixijs](https://github.com/pixijs/pixijs/tree/279e1bbe570ed75f24371425715f4ec175f4f69f) | top-300 | 49,106 | eslint | — | 25 | — | 6 | SRLAW | knip | lint test | npm | — | — |
| [pmndrs/react-spring](https://github.com/pmndrs/react-spring/tree/f04909a395ef580b60bbc5601a356b99f48be23b) | top-300 | 29,384 | oxlint | oxfmt | 3 | — | 7 | SL | — | tc lint fmt test | pnpm 12 | age 1440, ab, ren 1 day | C .c |
| [pmndrs/react-three-fiber](https://github.com/pmndrs/react-three-fiber/tree/d23a8b4b6415ba8df3516a37d379c076c5343e28) | top-300 | 34,340 | eslint+ta | prettier | 10 | — | 4 | S | — | tc lint fmt test | yarn 1 | — | — |
| [pmndrs/zustand](https://github.com/pmndrs/zustand/tree/e76346b36c1e29e4de747996748fda3b22cda6d9) | top-300 | 59,188 | eslint+ta | prettier | 4 | — | 6 | SUEVD | — | tc lint test | pnpm 11 | ab | — |
| [portainer/portainer](https://github.com/portainer/portainer/tree/361b78af81b645a3e06b17d1596996dd4547b332) | top-300 | 38,991 | eslint+ta | prettier | 31 | — | 6 | SRFLI | — | — | pnpm 10 | — | C |
| [postcss/postcss](https://github.com/postcss/postcss/tree/7e0b82df17f8afa65082b3ddad8496cbd93624ce) | top-300 | 28,980 | eslint | prettier, oxfmt | 26 | — | 5 | S | — | test | pnpm | excl, ab | — |
| [PostHog/posthog-js](https://github.com/PostHog/posthog-js/tree/6af676b22a17ab897391b34e497b4417c5e2d524) | library | 727 | oxlint +2 | oxfmt | 106 | RUD | 5 | SI | knip | tc lint test codeql | pnpm 11 | age 10080, excl, ab, obd, trust, exotic, dbot 7d | A .c |
| [prisma/orm](https://github.com/prisma/orm/tree/b157b8791eaa4e47522a6b47451fbdd5284cfe61) | top-300 | 47,821 | biome +55 | biome | 2 | W0 | 5 | SUEORFPLA | dc | tc lint test codeql sem | pnpm 10 | age 1440, excl, ab, trust, exotic, dbot 10d | A C .c Cu |
| [privatenumber/tsx](https://github.com/privatenumber/tsx/tree/1cf040bd70669f726953ca2029d376b1756e8906) | cli | 12,388 | — | — | 0 | — | 5 | SOV | — | tc lint test zizmor | pnpm 10 | obd | — |
| [promptfoo/promptfoo](https://github.com/promptfoo/promptfoo/tree/580517fc03c2a3bd0c6f315782e07e830eb1f942) | top-300 | 28,334 | biome | prettier, biome | 24 | — | 7 | S | knip | tc lint fmt test knip codeql | npm | age 14400, excl, ab, obd, ren 10 days | A .c |
| [puppeteer/puppeteer](https://github.com/puppeteer/puppeteer/tree/2d611a8c6ee54069ec4436e679a59a6833cf010b) | top-300 | 95,961 | eslint+ta | prettier | 10 | — | 6 | SUORFPLA | — | lint test codeql | npm | dbot 7d | — |
| [QwenLM/qwen-code](https://github.com/QwenLM/qwen-code/tree/2b4c3bed86b65f1c7af82bef6d38ca1a7e94992d) | top-300 | 31,353 | oxlint, eslint +2 | prettier | 14 | W0 | 5 | SORPLV | — | tc lint fmt test audit codeql | pnpm 11 | excl, ab | A C |
| [radix-ui/primitives](https://github.com/radix-ui/primitives/tree/aec970155d0bdf0fe7da1530b8041109239af5b3) | library | 19,784 | oxlint | oxfmt | 5 | W0 | 5 | SUI | — | tc lint test | pnpm 11 | ab | A |
| [raineorshine/npm-check-updates](https://github.com/raineorshine/npm-check-updates/tree/a6038ed5d031db1f9020b82967d8332955b9ffae) | cli | 10,331 | eslint+ta | prettier | 5 | RUD | 6 | SFVIX | — | tc lint fmt test codeql zizmor | npm | dbot 7d | — |
| [react-hook-form/react-hook-form](https://github.com/react-hook-form/react-hook-form/tree/920629e9bdd6122858b03cdae44073ba266d39a3) | top-300 | 44,940 | eslint | prettier | 10 | — | 6 | SRFLA | — | lint test codeql | pnpm | ab | — |
| [reactive-resume/reactive-resume](https://github.com/reactive-resume/reactive-resume/tree/649d04bc5e832822f12f6603e1c0ca8187254ea3) | top-300 W | 46,590 | oxlint (Vite+) | oxfmt | 7 | W0 | 7 | SUEFLAVI | knip | tc lint fmt test knip | pnpm 12 | age 0, excl, ab | A C Co |
| [ReactiveX/rxjs](https://github.com/ReactiveX/rxjs/tree/60d632c3878d7237f2d405d9517091899d553f6d) | top-300 | 31,737 | eslint+ta +5 | prettier | 26 | — | 5 | SORFLA | — | tc lint fmt test audit codeql dr osv | pnpm 10 | ab, sdb | A |
| [readest/readest](https://github.com/readest/readest/tree/29ef99a38f244b461dc8e11a14b14b5e37572e8c) | top-300 W | 27,314 | biome | biome | 58 | — | 5 | S | — | tc lint fmt test codeql | pnpm 11 | ab, obd | — |
| [recharts/recharts](https://github.com/recharts/recharts/tree/2f35d7130cb2dad1ad7199fb13eb88665cde4bba) | top-300 | 27,919 | eslint | prettier | 43 | EC | 6 | SU | — | tc lint test | npm | — | A |
| [Redocly/redoc](https://github.com/Redocly/redoc/tree/69a0ae2da98858a8a668e88b490a7fcdadeea8c8) | top-300 | 26,061 | oxlint +1 | — | 15 | W0 | 6 | s-FLAVI | — | lint test | npm | — | — |
| [reduxjs/redux](https://github.com/reduxjs/redux/tree/ce8d8362218b43219437badba5ec23e3cfaa918e) | top-300 | 61,407 | oxlint | oxfmt | 4 | — | 6 | SEFI | — | tc lint fmt test | pnpm 11 | ab, dbot 5d | — |
| [reduxjs/redux-toolkit](https://github.com/reduxjs/redux-toolkit/tree/53d701b699b402b5baf1bae740f7c5c82a48f171) | library | 11,245 | oxlint, eslint +1 | oxfmt | 14 | — | 6 | SRI | — | tc lint fmt test | pnpm 11 | excl, ab | — |
| [refined-github/refined-github](https://github.com/refined-github/refined-github/tree/b51aabc33c406bb7443541f90717b9e8a59bd94a) | top-300 | 32,632 | eslint | dprint | 36 | — | 6 | ORFLAX | — | lint fmt test | npm 12 | — | C Co |
| [refinedev/refine](https://github.com/refinedev/refine/tree/2352eb5b6539e2f39ad9aef652279ad1dcf2c467) | top-300 | 36,138 | biome | prettier, biome | 33 | — | 5 | SRF | — | lint test | pnpm 9 | — | — |
| [remix-run/react-router](https://github.com/remix-run/react-router/tree/954972db6b9c329b705e49d0f178470383a45cdf) | top-300 W | 56,668 | eslint | prettier | 9 | RUD | 6 | SV | — | tc lint fmt test zizmor | pnpm 11 | ab | A C |
| [remix-run/remix](https://github.com/remix-run/remix/tree/d7c59639574f7194c405878c6f0244fa42a3f981) | top-300 W | 33,493 | oxlint+ta | oxfmt | 19 | W0 | 7 | — | — | tc lint fmt test zizmor | pnpm 10 | ab | A C |
| [remotion-dev/remotion](https://github.com/remotion-dev/remotion/tree/1402acd644f01f0e0fec2df408af22825b178c2b) | top-300 | 79,297 | eslint+ta +109 | prettier, oxfmt | 141 | — | 7 | SLAI | — | lint fmt test | bun 1 | — | A .c |
| [renovatebot/renovate](https://github.com/renovatebot/renovate/tree/b8127885a6f93088a6a848f3e41f89fc3d9d6e5b) | cli | 23,487 | oxlint+ta, biome | prettier | 22 | — | 7 | SOLI | knip | tc lint test knip codeql zizmor dr | pnpm 11 | age 10080, excl, ab, ren 1 day | A C .c |
| [RocketChat/Rocket.Chat](https://github.com/RocketChat/Rocket.Chat/tree/cc7df0ba4bc80855901897dd708c218d8096d037) | top-300 | 46,572 | oxlint+ta +8 | oxfmt | 142 | RUD | 7 | SORFLA | — | tc lint fmt test codeql | yarn 4 | yarn-age 3d, dbot 3d | C .c |
| [rohitg00/agentmemory](https://github.com/rohitg00/agentmemory/tree/5b7715436af7d7e493171396bb8340b7e38ef4a5) | top-300 | 30,910 | — | — | 0 | — | 6 | SLAI | — | tc test | — | — | A |
| [RSSNext/Folo](https://github.com/RSSNext/Folo/tree/f083efa97fad0e4f3843e610011e36dc3f0c3f91) | top-300 W | 39,488 | eslint +2 | prettier | 109 | — | 6 | SUORLAI | — | tc lint fmt test | pnpm 12 | excl, ab | A .c Co |
| [ruvnet/ruflo](https://github.com/ruvnet/ruflo/tree/c509778f9c44eae601d848232682de4aa850a4b1) | top-300 | 84,254 | eslint +4 | prettier | 7 | — | 5 | SRFI | — | tc lint test audit codeql dr | pnpm | — | A C .c |
| [sanity-io/react-rx](https://github.com/sanity-io/react-rx/tree/f49b0f355a104f4f1c2a5aeb262eb4f6cb1297b2) | library | 70 | oxlint+ta | oxfmt | 7 | RUD | 7 | SUORFPLAVIX | knip | lint test knip zizmor | pnpm 12 | excl, ab | A .c |
| [sequelize/sequelize](https://github.com/sequelize/sequelize/tree/6f4cca6a74639b5d057f3823359489b52902191e) | top-300 | 30,359 | eslint | prettier | 66 | RUD | 6 | SE | — | lint test sem | yarn 4 | ren 1 day | Co |
| [shadcn-ui/ui](https://github.com/shadcn-ui/ui/tree/c666d3cf934de461faf5ebfb24717cf06ab3bbd5) | top-300 | 130,538 | eslint +1 | prettier | 6 | — | 5 | SI | — | tc lint fmt test | pnpm 10 | age 2880, excl | .c |
| [shikijs/shiki](https://github.com/shikijs/shiki/tree/7f4ab3cbb3e97bea14967efe1a3472b5ba31459b) | library | 13,971 | eslint | — | 6 | — | 6 | S | — | tc lint test | pnpm 12 | excl, ab, trust | — |
| [Shopify/cli](https://github.com/Shopify/cli/tree/99a4583d485f76d1cafd183f0a56b203b63e9ded) | cli | 789 | oxlint | prettier | 0 | EC RUD W0 | 5 | SU | knip | tc lint test knip codeql | pnpm 10 | obd | A .c |
| [Shopify/hydrogen](https://github.com/Shopify/hydrogen/tree/4147d5c717cbb317ebd62428a946ea508790d0c6) | framework | 2,194 | oxlint | oxfmt | 22 | W0 | 5 | SVI | — | tc lint fmt test | pnpm 10 | ab, obd | A .c |
| [simstudioai/sim](https://github.com/simstudioai/sim/tree/e5d924cfa697a32cdd27ab006b1923877afa5528) | top-300 | 30,313 | biome | biome | 28 | — | 7 | SI | knip | tc lint test audit codeql | bun 1 | bun-age 604800 | A C .c Cu |
| [sinclairzx81/typebox](https://github.com/sinclairzx81/typebox/tree/2446448fd61376019d4e4fab83dc0c69d07b9b9e) | library | 7,049 | — | — | 0 | — | 7 | SV | — | test | npm | — | — |
| [sindresorhus/ky](https://github.com/sindresorhus/ky/tree/1feef4d0774c3704a5bf1e36f3c9f4e10367b72a) | library | 17,330 | xo | — | 0 | — | 5 | UEORFPLAX | — | test | — | — | A |
| [slidevjs/slidev](https://github.com/slidevjs/slidev/tree/78f793969eca9611990bcf3c2daa8893812ea0e8) | top-300 | 49,839 | eslint | — | 1 | — | 6 | SL | — | tc lint test | pnpm 12 | age 0, ab, trust | — |
| [slymnoyann/hey.xyz](https://github.com/slymnoyann/hey.xyz/tree/44dee0c1223b9202699915fd3e92e670fd8e34e6) | top-300 | 29,318 | biome | biome | 12 | — | 5 | SI | — | — | pnpm 10 | — | A Cu |
| [socketio/socket.io](https://github.com/socketio/socket.io/tree/afb901fbb9a0300b0175acc3484ef430f01018c1) | top-300 | 63,291 | eslint +1 | prettier | 0 | — | 6 | — | — | test | npm | — | — |
| [solidjs/solid](https://github.com/solidjs/solid/tree/ef969a3fe62079ec8b40de210d389584fb7be2bb) | top-300 | 37,086 | — | prettier | 0 | — | 6 | S | — | test | pnpm 11 | excl, ab | A Cu |
| [SonicJs-Org/sonicjs](https://github.com/SonicJs-Org/sonicjs/tree/5832fd8bf074ad1bdc4aafdd60620e3f2fad7bfd) | workers W | 1,830 | eslint +2 | prettier | 0 | — | 5 | SURF | — | tc lint test | npm | — | A C .c |
| [stablyai/orca](https://github.com/stablyai/orca/tree/b0878233507c9e85f18a8c765ac80217a61f90cb) | top-300 W | 179,471 | oxlint+ta +2 | oxfmt | 25 | W0 | 7 | SRLAI | knip | tc lint fmt test audit zizmor | pnpm 12 | age 4320, excl, ab, dbot 3d | A .c |
| [statelyai/xstate](https://github.com/statelyai/xstate/tree/fda13f096f6e0f42f77d244d733cfb171cf7d809) | top-300 Fx | 30,643 | oxlint+ta | oxfmt | 68 | RUD | 6 | SI | knip | — | pnpm 11 | excl, ab | A C |
| [storybookjs/storybook](https://github.com/storybookjs/storybook/tree/bc7d455d2121a96594db31a73c950554725c711e) | top-300 | 91,939 | oxlint, eslint +6 | prettier, oxfmt | 22 | RUD | 6 | SI | knip | tc lint fmt test knip codeql zizmor | yarn 4 | yarn-age 10080 | A .c Cu |
| [strapi/strapi](https://github.com/strapi/strapi/tree/de396317f65d847a50a6e7770184b67595b582c4) | top-300 | 73,625 | oxlint, eslint+ta +76 | prettier | 17 | W0 | 5 | SX | — | tc lint test | yarn 4 | dbot 30d | A C |
| [streamich/react-use](https://github.com/streamich/react-use/tree/fbe99c6327e6af94df03bc8bd6ecc5e3ff04fbcc) | top-300 | 43,973 | eslint | — | 0 | — | 4 | SRFLA | — | tc lint test | yarn | — | — |
| [stripe/stripe-node](https://github.com/stripe/stripe-node/tree/0383f754625a499a6500d9086830b7aca619a997) | library W | 4,600 | eslint +5 | prettier | 81 | — | 4 | S | — | test zizmor | yarn | — | .c |
| [styled-components/styled-components](https://github.com/styled-components/styled-components/tree/2adbccb48ed970826ca6b496ab118968d81688c0) | top-300 | 41,002 | biome | biome | 3 | — | 5 | SI | knip | tc lint fmt test codeql | pnpm 12 | age 10080, excl, ab, trust | A |
| [supabase/supabase](https://github.com/supabase/supabase/tree/342e6e2af614f4b43a7347bd36d7195706cb86ef) | top-300 Fx | 115,936 | oxlint, eslint+ta +8 | oxfmt | 5 | NIC | 6 | — | knip | tc lint fmt test | pnpm 12 | age 4320, excl, ab, exotic, dbot 7d | A C .c Co |
| [supabase/supabase-js](https://github.com/supabase/supabase-js/tree/55f0ccbcc6053ef2f53b129ff11d5a50e810ea26) | library | 4,638 | eslint +2 | prettier | 2 | — | 5 | SFI | — | tc lint fmt test audit | pnpm 11 | age 10080, excl, ab, exotic, dbot 7d | A .c |
| [supermemoryai/supermemory](https://github.com/supermemoryai/supermemory/tree/2f6e019ffb79e0d9911d59ab319a4c9ed666c2f8) | top-300 W | 32,194 | biome +1 | biome | 7 | — | 5 | SUOVI | — | tc lint fmt test | bun 1 | — | A C |
| [tabler/tabler](https://github.com/tabler/tabler/tree/beab5215a10f56117ab27c0f1f1063e290495742) | top-300 | 42,253 | eslint+ta | prettier | 9 | — | 6 | SUEORFLAVI | — | tc lint test codeql | pnpm 11 | age 1440, excl, ab | .c Cu |
| [tailwindlabs/tailwindcss](https://github.com/tailwindlabs/tailwindcss/tree/4a74dde2ee972de7f58548ac6f8b626ffc19f002) | top-300 | 99,155 | eslint +2 | prettier | 2 | — | 5 | SFVI | — | lint test | pnpm 11 | ab, obd | — |
| [TanStack/query](https://github.com/TanStack/query/tree/750e7b3168be8a943eac41f1ebe44e19b860567f) | top-300 | 50,810 | oxlint, eslint +31 | oxfmt | 19 | — | 6 | SUORLAI | knip | fmt test zizmor | pnpm 12 | age 1440, excl, ab, trust, exotic | A |
| [TanStack/router](https://github.com/TanStack/router/tree/8286e152dd6c8a04ac3aa3d74e41172da3fbe841) | framework | 15,516 | eslint +41 | prettier | 7 | — | 6 | SURI | knip | fmt test zizmor | pnpm 12 | age 1440, excl, ab, trust, exotic | A |
| [TanStack/table](https://github.com/TanStack/table/tree/9fd5282b5d7d62401a7b60bcef21e7d0675f49c8) | top-300 | 28,791 | eslint+ta +16 | prettier | 13 | RUD | 6 | SURLAI | knip | tc fmt test zizmor | pnpm 12 | age 1440, ab, trust, exotic | A |
| [tashfeenahmed/freellmapi](https://github.com/tashfeenahmed/freellmapi/tree/dc8228cd45f498ffe37f20920af480207cc3745e) | top-300 | 65,246 | eslint +3 | — | 1 | — | 6 | FLAVX | — | tc lint test | npm | — | .c |
| [TauricResearch/TradingAgents](https://github.com/TauricResearch/TradingAgents/tree/1d94c9c3a81567987d56b14b093f98fa995b71cd) | top-300 | 126,254 | biome | biome | 0 | — | 7 | SUEOVI | — | tc lint test | npm | dbot 5d | — |
| [the1812/Bilibili-Evolved](https://github.com/the1812/Bilibili-Evolved/tree/9fdfe1b3983ad14bf91b4799c0023c03a4f10aa1) | top-300 | 31,377 | eslint | prettier | 43 | — | 6 | s- | — | lint | pnpm 10 | obd | A |
| [thedotmack/claude-mem](https://github.com/thedotmack/claude-mem/tree/d9915f83296dc83f2af309ea5dbd9fcb8fea186c) | top-300 W | 122,802 | oxlint, eslint +2 | prettier | 0 | — | 7 | S | — | tc lint test | — | — | A C .c |
| [THU-MAIC/OpenMAIC](https://github.com/THU-MAIC/OpenMAIC/tree/7bb9782af9cfac8481d967d2140d5b81f53b9cbf) | top-300 | 47,149 | eslint +1 | prettier | 3 | — | 5 | SI | — | tc lint test | pnpm 10 | — | A |
| [tldraw/tldraw](https://github.com/tldraw/tldraw/tree/4ef85f2787670b6eaaf5e4f94786dac1bac9bd93) | top-300 W | 51,840 | oxlint+ta | oxfmt | 32 | — | 7 | SORF | — | tc lint test | pnpm 12 | age 10080, ab | A C .c |
| [tobi/qmd](https://github.com/tobi/qmd/tree/335195b753096a232a6a0171ec9c1e11f0d51719) | top-300 | 32,028 | oxlint | — | 7 | — | 5 | SUOFV | — | lint test | pnpm | obd | C |
| [todoist/todoist-sdk-typescript](https://github.com/todoist/todoist-sdk-typescript/tree/15eb01e57edfb6a5812dca5eb6d2bfe645d66ea6) | library | 114 | oxlint | oxfmt | 5 | — | 5 | SRI | — | — | npm | — | A C .c |
| [toeverything/AFFiNE](https://github.com/toeverything/AFFiNE/tree/8a065a996727c83c5b6d7d188328ac5c34014728) | top-300 W | 82,882 | oxlint+ta | oxfmt | 39 | W0 | 6 | SORFLAVI | — | tc lint test codeql | yarn 4 | noscripts | — |
| [toon-format/toon](https://github.com/toon-format/toon/tree/ea4639093ee9a1496f8998fa6e28a21a099dc1a0) | top-300 W | 25,709 | eslint | oxfmt | 12 | — | 6 | UVXD | — | tc lint fmt test | pnpm 12 | excl, ab, trust | — |
| [transloadit/uppy](https://github.com/transloadit/uppy/tree/dad873534a25d70c2d673a939a14ab0baf6f0d55) | top-300 W | 31,110 | biome | biome | 14 | — | 7 | SUEORVIX | — | tc lint test | yarn 4 | yarn-age 1w, dbot 7d | A Cu |
| [triggerdotdev/trigger.dev](https://github.com/triggerdotdev/trigger.dev/tree/d3cf750a43fbe2e8f38a0058b91d4d6cda4a799d) | app Fx | 16,946 | oxlint | oxfmt | 28 | — | 7 | SURFI | knip | tc lint fmt test knip codeql zizmor | pnpm 10 | age 4320, excl, obd, exotic | A .c Cu Co |
| [TriliumNext/Trilium](https://github.com/TriliumNext/Trilium/tree/bef6e2437aa28817b68b6ee85b9c257539a1fb0a) | top-300 | 39,456 | eslint+ta | — | 2 | — | 6 | SFI | — | tc lint test codeql | pnpm 12 | age 0, ab, ren 3 days | C .c |
| [trpc/trpc](https://github.com/trpc/trpc/tree/a226cdbe8c8bdff2618c27453e0593ed54df3597) | top-300 Fx | 41,015 | oxlint+ta | oxfmt | 25 | RUD | 7 | SUORFPA | — | tc lint fmt test codeql | pnpm 12 | age 10080, excl, ab, ren 7 days | A .c |
| [TryGhost/Ghost](https://github.com/TryGhost/Ghost/tree/877e954cfe981244cbb5d24c826e7ec4463df4b6) | top-300 | 56,032 | oxlint, eslint+ta +53 | oxfmt | 29 | RUD W0 | 6 | SURFLAW | knip dc | tc lint fmt test | pnpm 12 | age 4320, excl, ab, exotic, sdb, ren 3 days | A .c |
| [twentyhq/twenty](https://github.com/twentyhq/twenty/tree/38689d2dcfe5e2f512c9634ae36e625371285956) | top-300 | 62,222 | oxlint+ta +30 | prettier, oxfmt | 22 | — | 5 | — | knip | tc lint fmt test knip | yarn 4 | yarn-age 3d, noscripts | A C .c |
| [Twigpine/openclaude](https://github.com/Twigpine/openclaude/tree/84164a2634d5e8c3d637bb1d1b6200701857568d) | top-300 | 34,771 | eslint | — | 0 | — | 6 | S | knip | tc lint test codeql | bun | — | A |
| [TylorS/typed](https://github.com/TylorS/typed/tree/ef50209e82597fda4b87ad49d1e6f30adf190722) | effect Fx | 379 | oxlint | prettier, oxfmt | 0 | — | 7 | S | — | tc test | pnpm 12 | excl, ab | — |
| [typeonce-dev/effect-machine](https://github.com/typeonce-dev/effect-machine/tree/5f941f3303d8a71b4e44654dcd1ff42da2b63d84) | effect Fx | 292 | oxlint+ta | dprint | 20 | — | 6 | SUELV | — | test | pnpm 10 | age 1440, excl | A .c |
| [typeorm/typeorm](https://github.com/typeorm/typeorm/tree/a68efbacdfceca3f2b76ffcbdf7de7c1ab8b09a5) | top-300 | 36,700 | eslint+ta +4 | prettier | 10 | — | 6 | S | — | tc lint test codeql | pnpm 12 | age 4320, ab | Co |
| [typescript-eslint/typescript-eslint](https://github.com/typescript-eslint/typescript-eslint/tree/c4f9c66e1918f90561bb3105b5d2954fac7892c8) | tooling | 16,492 | eslint+ta | prettier | 51 | RUD | 4 | SEORI | knip | tc lint fmt test knip zizmor | pnpm 12 | age 10080, excl, ab, trust, exotic, ren 7 days | — |
| [TypeStrong/typedoc](https://github.com/TypeStrong/typedoc/tree/6d8c856bbb46b089371952981f113c3e318818fd) | tooling | 8,465 | eslint+ta | dprint | 25 | — | 5 | — | — | lint test | pnpm | obd | — |
| [ueberdosis/tiptap](https://github.com/ueberdosis/tiptap/tree/acba5b1603fd72f9d684204b8cc1127be5c0bb4b) | top-300 | 39,292 | oxlint+ta (Vite+) | oxfmt | 0 | — | 5 | S | — | fmt test | pnpm 12 | excl, ab | A C .c Cu Co |
| [umami-software/umami](https://github.com/umami-software/umami/tree/71b7be542490e6b7b342e4cf6873af592fbc1833) | top-300 | 40,779 | biome | biome | 7 | — | 6 | SI | — | lint test | pnpm | excl, ab | — |
| [unocss/unocss](https://github.com/unocss/unocss/tree/fd459825acba456191d51ba4c02204e80208f3f7) | tooling | 18,995 | eslint | — | 16 | EC | 6 | S | — | tc lint test | pnpm 12 | age 0, ab, trust | — |
| [upscayl/upscayl](https://github.com/upscayl/upscayl/tree/a00d55fee90e0f9435d5eaa86e76700df8199af8) | top-300 | 54,296 | — | prettier | 0 | — | 4 | S | — | — | npm | — | — |
| [upstash/context7](https://github.com/upstash/context7/tree/bd79dd99ee929d0dacd0265d69255c8955529b11) | top-300 | 66,357 | eslint+ta +7 | prettier | 1 | RUD | 6 | S | — | tc lint fmt test | pnpm | age 10080, ab | — |
| [vadimdemedes/ink](https://github.com/vadimdemedes/ink/tree/011b1d1eea07ef16cfd0c2c8e1e8ef45ef03f098) | top-300 | 40,385 | xo | prettier | 0 | — | 5 | UEORFPLAIX | — | test | — | — | — |
| [vbenjs/vue-vben-admin](https://github.com/vbenjs/vue-vben-admin/tree/59da3c4b073ce8dbd40a81787a29d9e5c0ad8e22) | top-300 | 33,937 | oxlint+ta, eslint | oxfmt | 6 | — | 6 | SUOFLAVI | — | tc lint test codeql | pnpm 11 | age 0, ab | — |
| [vercel-labs/skills](https://github.com/vercel-labs/skills/tree/d6a9216cb6f70efaec9906aa923dd4a3d4b1f5a3) | top-300 | 43,537 | — | prettier | 0 | — | 6 | SUFV | — | tc fmt test | pnpm 12 | excl | A |
| [vercel/ai](https://github.com/vercel/ai/tree/2c6308e770ace7cbce9d83e953e123571b5119ba) | top-300 | 28,538 | oxlint+ta | oxfmt | 212 | — | 6 | — | — | test | pnpm 12 | age 4320, excl, ab, dbot 3d | A .c |
| [vercel/swr](https://github.com/vercel/swr/tree/8148ef012fd5b317d1e8ec2da4b2ca0673f63c0f) | top-300 | 32,498 | oxlint | oxfmt | 16 | — | 7 | SFLA | — | lint test | pnpm 10 | age 2880, excl, ab | — |
| [vercel/vercel](https://github.com/vercel/vercel/tree/155eacfa16840e68ae54bc50ee72fc8e16733857) | cli | 16,766 | biome | prettier, biome | 33 | — | 5 | SRFLA | — | tc lint fmt test zizmor | pnpm 10 | age 2880, excl | A .c |
| [videojs/video.js](https://github.com/videojs/video.js/tree/b8842474d0e7cc412c4aeab7a2b618eddda13920) | top-300 | 40,313 | oxlint (Vite+) | oxfmt | 13 | — | 6 | SUERFLAVI | — | tc lint test | pnpm 12 | age 1440, excl, ab, trust | A C .c |
| [Vincentwei1021/video-shotcraft](https://github.com/Vincentwei1021/video-shotcraft/tree/a05b9b1bd88404db8608b97ee55fb20e5b506db2) | top-300 | 26,856 | — | — | 0 | — | 5 | — | — | tc test | npm | — | — |
| [virattt/dexter](https://github.com/virattt/dexter/tree/534f6be455523c5926eba72bdaf4f914555be5c9) | top-300 | 28,083 | — | — | 0 | — | 5 | S | — | tc test | npm | — | A |
| [vitejs/vite](https://github.com/vitejs/vite/tree/b021d811b97b565993924d8711a1162926ad4d52) | top-300 | 84,549 | oxlint+ta | oxfmt | 45 | — | 7 | — | — | tc lint fmt test codeql zizmor sem | pnpm 12 | excl, ab, trust, ren 1440 minutes | Co |
| [vitest-dev/vitest](https://github.com/vitest-dev/vitest/tree/6b747fc286a25ffdabb799b0f977783cc29865b9) | tooling W | 17,674 | oxlint | oxfmt | 22 | RUD | 7 | S | knip | tc lint test knip codeql zizmor sem | pnpm 11 | age 10080, excl, ab, trust, exotic, ren 7 days | A .c Co |
| [voideditor/void](https://github.com/voideditor/void/tree/6703a7d1c6af8af358639ce6dbd06a86363a760a) | top-300 | 28,684 | eslint+ta +1 | — | 13 | — | 5 | SORLA | — | — | npm | — | — |
| [vuejs/core](https://github.com/vuejs/core/tree/c38f697f17840716c2ce6cdaba26ed7853b1c1e3) | top-300 | 55,158 | eslint | prettier | 3 | — | 6 | SLID | — | tc lint fmt test | pnpm 12 | age 1440, excl, ab, trust, ren 24 hours | — |
| [vuejs/pinia](https://github.com/vuejs/pinia/tree/8eba58fea52e91cb21cf2b7b4427e397153feae1) | library | 14,783 | — | oxfmt | 0 | — | 6 | SLI | — | tc lint test | pnpm 12 | ab | — |
| [vuejs/router](https://github.com/vuejs/router/tree/9cf88ea468a4b813355f5ea6ec973924a6fcd286) | library | 4,721 | oxlint +1 | oxfmt | 4 | — | 6 | SV | — | tc lint test | pnpm 12 | excl, ab | A |
| [vuejs/vitepress](https://github.com/vuejs/vitepress/tree/9ef5c7c7c58a90a8de7db6a799c9e8b8e06c257f) | framework | 18,578 | — | prettier | 0 | — | 6 | SOFLAVX | — | test | pnpm 12 | age 1440, excl, ab | — |
| [vuetifyjs/vuetify](https://github.com/vuetifyjs/vuetify/tree/0acbcabd43ae8c03c5e22f02258004a3a9546e5a) | top-300 | 41,063 | eslint+ta +2 | — | 58 | — | 6 | SRL | — | lint test | pnpm 10 | age 4320, excl | A C .c |
| [vueuse/vueuse](https://github.com/vueuse/vueuse/tree/51bd2047c6eee7338af3f685ee5e8f99d1bf2434) | library | 22,396 | eslint | — | 27 | — | 6 | SL | — | tc lint test | pnpm 12 | excl, ab, trust | — |
| [webadderallorg/Recordly](https://github.com/webadderallorg/Recordly/tree/ace548b842a5c3c84530fab708ed1a3e4c1a4889) | top-300 W | 38,398 | biome | biome | 22 | — | 5 | SFLAI | — | tc lint fmt test | npm | — | Co |
| [webpro-nl/knip](https://github.com/webpro-nl/knip/tree/70c8ae321fc4f066c40cfdbbc13859d7990c8797) | cli | 12,839 | oxlint | prettier, oxfmt | 18 | — | 7 | SVI | knip | tc lint test knip | pnpm 11 | age 4320, excl, ab, trust | A Co |
| [webstudio-is/webstudio](https://github.com/webstudio-is/webstudio/tree/cb38450313047bae194feba75a60ac87405700b1) | workers | 9,231 | oxlint | oxfmt | 0 | W0 | 7 | SFLAVIX | — | tc lint fmt test | pnpm 9 | — | A |
| [wg-easy/wg-easy](https://github.com/wg-easy/wg-easy/tree/9cdbd8eb9585932b7406c5c69af58beaf23621c6) | top-300 | 27,742 | eslint +1 | prettier | 0 | — | 6 | — | — | tc lint fmt test codeql | pnpm 12 | — | — |
| [withastro/astro](https://github.com/withastro/astro/tree/131575e703d4a4b911e569453babbde7529533a9) | top-300 | 64,653 | biome, eslint+ta | prettier, biome | 46 | — | 6 | SLAVX | knip | tc lint fmt test knip zizmor sem | pnpm 11 | age 4320, excl, ab, trust, ren 3 days | A |
| [withastro/starlight](https://github.com/withastro/starlight/tree/36d2f081b89747570f5c5078c424df5a1cca3474) | framework | 9,740 | eslint+ta | prettier | 6 | W0 | 6 | SUEORFLAVI | — | tc lint test zizmor | pnpm | age 4320, excl, ab, ren 3 days | — |
| [xyflow/xyflow](https://github.com/xyflow/xyflow/tree/a50bf035631cc993177a5d93745363433bba71ab) | top-300 | 39,378 | eslint+ta +4 | prettier | 8 | — | 6 | SFI | — | tc test | pnpm 12 | ab | — |
| [yamadashy/repomix](https://github.com/yamadashy/repomix/tree/f14bb7d669de28bd878c8806be5e8c5984202efd) | top-300 W | 29,880 | oxlint, biome | biome | 3 | — | 7 | SV | — | tc lint test audit codeql zizmor | npm | ren 7 days | A C .c Cu Co |
| [yarnpkg/berry](https://github.com/yarnpkg/berry/tree/7309bb2aefa771b33b408ce18f44e0da8e5e14e6) | cli | 8,155 | eslint | — | 0 | W0 | 5 | SRI | — | tc lint fmt test | yarn 4 | yarn-age 0 | — |
| [Yeachan-Heo/oh-my-claudecode](https://github.com/Yeachan-Heo/oh-my-claudecode/tree/a1ae209c28689111e35f71886a04f4ebf61d3188) | top-300 | 41,344 | eslint+ta | prettier | 5 | — | 5 | S | — | tc lint test audit | pnpm | — | A C |
| [Yeachan-Heo/oh-my-codex](https://github.com/Yeachan-Heo/oh-my-codex/tree/0234a5547568a5245576ad5a0f9e11c16d383bca) | top-300 | 33,929 | biome | biome | 0 | — | 7 | S | — | tc lint fmt test | npm | — | — |
| [ZuodaoTech/everyone-can-use-english](https://github.com/ZuodaoTech/everyone-can-use-english/tree/3d799132046993eade5a364ddd1e557906854eda) | top-300 W | 40,058 | eslint +1 | — | 1 | — | 5 | — | — | test | yarn 4 | — | — |

## Coverage limits

- Detection is by file names and text. A linter run from a parent repository (for example chrome-devtools-mcp, which runs Chromium's lint scripts from `..`), from Bazel, or from a CI system other than GitHub Actions is not seen.
- Rules built in code (loops, spreads from imported presets) are not counted as off. Off counts include rules turned off for tests only.
- tsconfig values come from one chain per repository. A monorepo whose packages set flags in their own `tsconfig` files and not in a shared base shows fewer flags than it uses.
- npm-hosted tsconfig bases were read at their latest version, which can differ from the version the repository locks.
- Star counts and file contents change daily; the commit links pin what was read.
