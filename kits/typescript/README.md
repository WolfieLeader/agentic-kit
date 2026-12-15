# TypeScript kit

Targets Node 26.15.0, pnpm 12.29.0, oxlint 1.98.0, oxfmt 0.83.0, tsrs 7.1.0-rc.4 (TypeScript 7.1), Vitest 5.1.2 and Effect 4.2.1, and nothing older.

**The one rule:** a project differs from the kit in `agentic-kit.yaml` and nowhere else. `kit sync` renders the tool configurations from it, and `kit check` fails when they drift, when a comment turns a rule off, or when a refused tool, package or loosened compiler option shows up.

| File | What it is |
| --- | --- |
| `toolchain.yaml` | Every npm tool the kit runs, pinned exactly; every tool it refuses; pnpm's settings. |
| `picks.yaml` | One pick per job (schema, SQL, HTTP server, HTTP client, test runner), and what each refuses. |
| `rules/` | Every rule of every oxlint plugin outside the UI (697 rules, 215 on), every rule of the UI plugins react, react-perf and jsx-a11y (125 rules, 62 on), every Effect language service diagnostic (158, 46 on), and the kit's own 3. Each is on with its layers or off with its reason. Rendered from `decisions/`, except `kit.yaml`. |
| `decisions/` | One line per rule, on with its layers or off with its reason, and the reasons several rules share. `cmd/refresh` renders each into `rules/`. |
| `layers/` | Compiler options, formatter settings, lint options and bans, one file per layer. |
| `local-time.d.ts` | The types that refuse local time (below). |
| `oxlint-plugin.mjs` | The kit's own oxlint rules (`rules/kit.yaml`), for what no built-in rule and no type can see. |
| `cmd/refresh` | Rewrites the rule lists from the pinned tools and `rules/` from `decisions/` (below). |
| `testdata/` | oxlint's rule list and `@effect/tsgo`'s diagnostic list for the completeness tests, the survey behind the counts in the reasons, `samples/`: code each custom check must flag and must pass, linted with the rendered configuration, and `tools/`: the pinned tools, installed for the tests. |

## Layers

A project picks one layer per axis; `base` comes first and later layers tighten it.

| Axis | Layers |
| --- | --- |
| runtime | `node`, `workers` (Cloudflare Workers) |
| ui | `react` (React 19 with React Compiler 1.0) |
| framework | `tanstack-start` (needs `react` and a runtime) |
| style (required) | `effect` (recommended), `plain` |
| role (required) | `service`, `library`, `cli` (each needs a runtime), `web-app` (needs a ui) |

The Next.js and Vue plugins are `pending` in `toolchain.yaml` until their layers exist, and no layer may turn their rules on. `testdata/fixtures/` holds a flagged file for every UI rule that is on and clean files the UI layers must pass; `TestUIFixtures` runs the pinned oxlint over them.

## What `kit check` runs

| Step | What it checks |
| --- | --- |
| `kit sync` | `.oxlintrc.json`, `.oxfmtrc.json`, `tsconfig.kit.json`, `local-time.kit.d.ts` and `oxlint-plugin.kit.mjs` are what the kit renders. |
| `typescript toolchain` | No refused tool's file or package, and no package a pick refuses, in any `package.json`. The kit's packages pinned exactly; `packageManager` is `pnpm@12.29.0`; `pnpm-workspace.yaml` holds the kit's settings; every `tsconfig*.json` extends `tsconfig.kit.json` and keeps its options (a list may gain values); `node` is the pinned release; no `oxlint-disable` or `eslint-disable` comment. |
| `oxfmt` | `oxfmt --check`. Markdown is left to rumdl. |
| `oxlint` | Every rule the layers turn on, type-aware through `tsrs-lint`. |
| `type check` | `tsrs --noEmit -p` for each `tsconfig.json`; the Effect style uses `effect-tsgo tsrs`, which adds the Effect diagnostics. |
| `vitest` | `vitest run`, in a time zone 12:45 ahead of UTC, with `CI` set. It fails when no test ran, when any test or suite was skipped or left to do, and when a `.test` or `.spec` file of the project did not run. |

`kit fix` runs `oxlint --fix`, then `oxfmt`. Every step runs offline; `kit audit` scans `pnpm-lock.yaml` with osv-scanner.

## Checks that are not one rule

- **Local time is refused.** `local-time.kit.d.ts` repeats each local-time overload of `Date`, `Intl.DateTimeFormat` and `Temporal.Now` and marks it `@deprecated`, and `typescript/no-deprecated` reports the call, through aliases too. A call that names a time zone, or reads UTC, is fine. `kit/no-local-date-string` covers what types cannot see: a date and time with no offset, such as `"2026-01-01T10:00"`.
- **One way to do each thing.** `kit/no-second-way` refuses `@deprecated` in the project's code and exports named `…Legacy`, `…Old`, `…Deprecated` or `…V2`, type exports too: the old path goes in the change that replaces it.
- **Tests that cannot fail are refused.** `kit/no-unfailable-test` refuses an assertion on a constant, and one that restates an imported constant (`expect(config.port).toBe(8080)`). `vitest/expect-expect`, `no-disabled-tests`, `no-focused-tests` and `no-conditional-expect` are on, and the `vitest` step fails a skipped, empty or partial run.
- **No coverage floor.** V8 coverage reads 0% for code run under workerd (the Workers runtime), so a floor there measures nothing.

## Use the kit in a project

1. Write `agentic-kit.yaml` next to the root `package.json`:

   ```yaml
   typescript:
     runtime: node # node or workers
     style: effect # effect or plain
     role: service # service, library or cli
     generated: [src/gen/**] # files a generator writes: oxlint and oxfmt skip them
     exceptions: # each lifts one rule or one import ban in named files, with its reason
       - rule: node/no-process-env
         files: [src/config.ts]
         why: The one module that reads the environment.
   ```

2. Pin the kit's packages in `devDependencies` (`kit check` names each missing one), set `"packageManager": "pnpm@12.29.0"`, and put the kit's settings in `pnpm-workspace.yaml` (`kit check` prints them).
3. Run `kit sync`, and make `tsconfig.json` extend `./tsconfig.kit.json`.
4. Run `kit check`.

## Bump a tool

1. Change the pin in `toolchain.yaml` and `testdata/tools/package.json`, then run `pnpm install --dir testdata/tools`.
2. Run `go run ./cmd/refresh` from `kits/typescript`: it rewrites both rule lists in `testdata/` from the installed tools, and refuses tools that are not at their pins.
3. Run `go test .`: the completeness tests name each rule the new version added or dropped. Decide each in `decisions/<plugin>.txt`, then run refresh again.

`TestListsCurrent` fails when the installed oxlint or `@effect/tsgo` lists a rule `testdata/` does not, and `TestRulesRendered` fails when a file in `rules/` is edited without its decisions.

## tsrs and TypeScript 7

tsrs is the type checker, oxlint's type-aware backend (`tsrs-lint`) and a language server. TypeScript 7 (`typescript@7`, `tsc`) is refused as a dependency: one checker per project. TypeScript 7 stays the reference: tsrs 7.1.0-rc.4 ports `typescript@7.1.1-rc` (commit `7528064`) and ships its 116 `lib` files. What only TypeScript 7 does is outside `kit check`: `tsc --init`, `--generateTrace`, and translated messages (`--locale`) ([differences at v7.1.0-rc.4](https://github.com/oxc-project/tsrs/blob/v7.1.0-rc.4/docs/DEFAULTS.md)). The Effect diagnostics run in `@effect/tsgo` 0.78.0, which carries its own patched tsrs (7.1.0-rc.3).
