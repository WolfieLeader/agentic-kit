# paved

Opinionated, composable lint, format, typecheck, and custom Oxlint plugin configurations for TypeScript, HTML, and CSS — designed so coding agents stay on paved paths and humans trust what ships.

## Install

```sh
pnpm add -D paved oxlint oxfmt tsrs
```

Add optional peers only for the layers you use:

- **HTML/CSS:** `stylelint`, `stylelint-plugin-use-baseline`, `html-validate`
- **ReDoS-safe regexes:** `eslint-plugin-regexp`
- **Dead code:** `knip`
- **Effect:** `effect`, `@effect/tsgo`

## Quick start

### `oxlint.config.ts`

```ts
import { defineConfig } from "oxlint";
import { base, effect, override, service, workers } from "paved/oxlint";

export default defineConfig({
  extends: [base, workers, effect, service],
  overrides: [
    override({
      files: ["src/config.ts"],
      rules: { "paved/env-only-in-config": "off" },
      reason: "The single configuration module reads environment variables at startup.",
    }),
  ],
});
```

Every `override()` requires a non-empty `reason` (at least 10 characters) and throws at config load if omitted.

### Monorepos

Compose per workspace package without fighting a flat global config:

- `apps/api/oxlint.config.ts`: `extends: [base, workers, effect, service]`
- `apps/web/oxlint.config.ts`: `extends: [base, browser, react, tanstackStart, webApp]`
- `packages/lib/oxlint.config.ts`: `extends: [base, node, plain, library]`

### `oxfmt.config.ts`

```ts
import { oxfmtConfig } from "paved/oxfmt";

export default oxfmtConfig({
  tailwindStylesheet: "src/app.css",
});
```

### `tsconfig.json`

```json
{
  "extends": ["paved/tsconfig/base.json", "paved/tsconfig/node.json"]
}
```

Available bases: `base.json`, `node.json`, `workers.json`, `browser.json`, `react.json`, `tanstack-start.json`, `library.json`, plus `paved/tsconfig/local-time.d.ts`.

### Stylelint, html-validate, and Knip

```ts
// stylelint.config.mjs
import { stylelintConfig } from "paved/stylelint";

export default stylelintConfig({
  baseline: "widely",
  tailwind: true,
  logical: true,
  motion: true,
});
```

```ts
// .htmlvalidate.mjs
import { htmlValidateConfig } from "paved/html-validate";

export default htmlValidateConfig();
```

```ts
// knip.config.ts
import { knipConfig } from "paved/knip";

export default knipConfig();
```

## Custom Oxlint Plugin (`paved/plugin`)

18 dependency-free AST rules targeting common bug, security, and agent failure modes:

| Rule | What it enforces |
| --- | --- |
| `paved/no-local-date-string` | Refuse timezone-less date-time literals and ambiguous `Date` parsing |
| `paved/no-unfailable-test` | Refuse assertions on constants or restated imported constants |
| `paved/require-fetch-deadline` | Require an explicit `signal` (e.g. `AbortSignal.timeout`) on `fetch()` |
| `paved/no-plain-secret-compare` | Require `crypto.timingSafeEqual` for secret/token/signature comparisons |
| `paved/no-dynamic-regexp` | Refuse runtime-constructed `new RegExp(dynamic)` (ReDoS / injection) |
| `paved/safe-redirect` | Refuse unvalidated dynamic redirect targets |
| `paved/no-real-time-wait-in-tests` | Refuse `setTimeout` / `waitForTimeout` in tests; use fake timers or `TestClock` |
| `paved/no-module-state` | Refuse mutable module-scope state (`let`, `Map`, `Set`, mutable arrays/objects) |
| `paved/env-only-in-config` | Restrict `process.env` / `import.meta.env` reads to the config module |
| `paved/drizzle-write-needs-where` | Require `.where(...)` on Drizzle `update` and `delete` chains |
| `paved/no-raw-sql-sinks` | Refuse dynamic `sql.raw(...)` sinks |
| `paved/effect-pipe` | Enforce `.pipe(...)` / `Effect.gen` over nested Effect combinators |
| `paved/effect-error-channel` | Require explicit error mappers on `Effect.try*` and disallow silent `catchAll` swallowing |
| `paved/structured-logs` | Require structured fields + static message strings instead of `console.*` or interpolated log strings |
| `paved/require-catch-binding` | Refuse empty or silently swallowed `catch` blocks |
| `paved/no-junk-drawer-folders` | Refuse imports from vague `/utils`, `/helpers`, `/common`, `/misc` folders |
| `paved/react-effect-discipline` | Require dependency arrays on `useEffect` and refuse synchronous derived-state syncing |
| `paved/no-zoom-lock` | Refuse viewport meta tags that disable pinch-to-zoom |

Want to own and tweak a rule locally? Every rule in `src/plugin/rules/` is self-contained and vendorable directly into your repository.

## License

MIT
