# HTML and CSS kit

Targets stylelint 18.2.0, stylelint-plugin-use-baseline 1.5.0, html-validate 11.29.0, oxfmt 0.83.0 and Tailwind CSS 4.3.5, on Node 26.15.0 and pnpm 12.29.0, and nothing older.

**The one rule:** a project differs from the kit in the `html-css` section of `agentic-kit.yaml` and nowhere else. It names its browser target there (`baseline`), and `kit check` fails on CSS beyond it, on a comment that turns a rule off, and on a refused tool, package or file. A project with HTML or CSS and no `html-css` section fails every step.

| File | What it is |
| --- | --- |
| `toolchain.yaml` | Every npm tool the kit runs, pinned exactly; every tool, package and file it refuses, with what to use instead. |
| `rules/` | Every rule of stylelint (153, 49 on), stylelint-plugin-use-baseline (1, on) and html-validate (101, 63 on). Each is on with its layers or off with its reason. |
| `layers/` | What each layer adds to the rules' options, and the CSS modules override. |
| `testdata/` | The rule lists for the completeness test (`refresh.sh` writes them), the fixtures, and `tools/`: the pinned tools, installed for the tests. |

## Why a kit of its own

HTML and CSS live in projects without TypeScript: a Go service with server-rendered templates and htmx, or a static site. The TypeScript kit asks for a runtime, a style and a role, which mean nothing there. So `html-css` is its own section, and it works with or without a `typescript` section.

With both sections, the TypeScript kit owns what the two share: its `oxfmt` step formats the HTML and CSS too, with one `.oxfmtrc.json` that carries the Tailwind class sorting and the generated files of both sections, and it checks pnpm and Node.js. Accessibility in JSX stays with the TypeScript kit's UI layers.

## Layers

| Layer | Turned on by | What it adds |
| --- | --- | --- |
| `base` | always | The 46 stylelint rules that report a bug, an invalid or unknown name or value, or a deprecated feature; `plugin/use-baseline` at the project's target; the 63 html-validate rules for valid, accessible and safe HTML. `*.module.css` may use `:global`, `:local` and `composes`. |
| `tailwind` | `tailwind: <stylesheet>` | Tailwind 4's directives (`@theme`, `@source`, `@utility`, `@variant`, `@custom-variant`, `@reference`, `@plugin`, `@apply`) and its `--alpha()` and `--spacing()` functions. `tailwindcss` is pinned; `tailwind.config.*`, `autoprefixer`, `postcss-import` and the Prettier and ESLint Tailwind plugins are refused. oxfmt sorts the classes against the stylesheet. `@tailwind`, `@config` and `theme()` stay reported. |
| `logical` | `logical: true` | stylelint's `property-layout-mappings`, `unit-layout-mappings` and `value-keyword-layout-mappings` at `flow-relative`: `margin-inline-start`, not `margin-left`. For a project that ships right-to-left or vertical text. |

The logical rules are not in `base`: a project in one left-to-right language gains nothing from them, and their fix is wrong next to a physical `transform` or `translate`, which do not flip in right-to-left text.

## Modern CSS

The project declares its target as `baseline: widely` (in every major browser for 30 months), `newly` (in every major browser), or a year, such as `2024` (the features that reached Baseline by then). `plugin/use-baseline` reports any property, value, at-rule, selector, media condition or function beyond it, from the web-features data the plugin ships, so the check runs offline and gives the same answer each time. A feature behind a matching `@supports` passes.

At `widely`, cascade layers (`@layer`), container queries, nesting, `:has()`, `oklch()`, `color-mix()`, `dvh` and `text-wrap: balance` pass; `@property`, `@scope`, `field-sizing`, `content-visibility` and anchor positioning are reported. The fixtures in `testdata/fixtures/base/clean` hold the passing set.

## What `kit check` runs

| Step | What it checks |
| --- | --- |
| `kit sync` | `.stylelintrc.yaml` is what the kit renders, and `.oxfmtrc.json` when the project has no `typescript` section. |
| `html-css toolchain` | No refused tool's file (a stylelint or html-validate config of the project's own, `*.scss`, `*.less` and the like) or package. The kit's packages pinned exactly in the root `package.json`. No `stylelint-disable` or `stylelint-enable` comment, and no `html-validate-` directive. The Tailwind stylesheet exists. Without a `typescript` section: `packageManager` is `pnpm@12.29.0`, `pnpm-workspace.yaml` holds the kit's settings, and `node` is the pinned release. |
| `html-css format` | `oxfmt --check` over the HTML and CSS. Skipped when the TypeScript kit's `oxfmt` step formats them. |
| `stylelint` | Every rule the layers turn on, over every `.css` file, with `--ignore-disables` and no warning allowed. |
| `html-validate` | Every rule the layers turn on, over every static `.html` and `.htm` file. Its configuration is rendered for each run: `root: true` with no preset, so only the kit's rules run. |

`kit fix` runs `oxfmt --write` over the HTML and CSS. Every step runs offline. Generated files are skipped by every tool, and `templates` by html-validate.

## Use the kit in a project

1. Write `agentic-kit.yaml` next to the root `package.json`:

   ```yaml
   html-css:
     baseline: widely # widely, newly, or a year such as 2024
     tailwind: src/app.css # optional: the stylesheet that imports tailwindcss
     logical: true # optional: right-to-left or vertical text
     templates: [templates/**] # HTML a template engine renders: html-validate skips it
     generated: [dist/**] # files a tool writes: every tool skips them
     exceptions: # each lifts one rule in named files, with its reason
       - rule: require-sri
         files: [public/analytics.html]
         why: The analytics vendor changes the script on every release and publishes no hash.
   ```

2. Pin the kit's packages in `devDependencies` (`kit check` names each missing one). Without a `typescript` section, also set `"packageManager": "pnpm@12.29.0"` and put the kit's settings in `pnpm-workspace.yaml` (`kit check` prints them).
3. Run `kit sync`, then `kit check`.

An exception names a stylelint or html-validate rule that is on, and the files it holds in; `**` is refused. A stylelint exception becomes an override in `.stylelintrc.yaml`; an html-validate one turns the rule off in the run over those files.

## Not checked

- **HTML Baseline.** use-baseline reads CSS only. An HTML element or attribute beyond the target, such as `popover`, is not reported.
- **`<style>` blocks and `style` attributes.** stylelint reads `.css` files only. Styles inside HTML, templates, JSX or Vue files are not linted.
- **Templates.** html-validate reads static HTML. A template engine's syntax (Go `html/template`, Jinja, Handlebars) is not HTML, so `templates` files are skipped.
- **Accessibility at runtime.** html-validate checks the markup it reads. Contrast, focus order and what scripts change need a browser, such as axe in an end-to-end test.
- **JavaScript compatibility.** The TypeScript kit owns scripts.
