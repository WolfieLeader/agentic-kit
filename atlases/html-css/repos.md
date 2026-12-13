# Repositories

A survey of 193 public GitHub repositories: which HTML, template, CSS and accessibility checks they declare and run, which browser target they set, and which formatter they use. Snapshot: default branches on 2026-12-13. Every repository link below points to the commit that was read.

## Contents

- [Sample](#sample)
- [Detection](#detection)
- [Rates](#rates)
- [Who runs what](#who-runs-what)
- [Configuration highlights](#configuration-highlights)
- [Browser targets](#browser-targets)
- [All repositories](#all-repositories)

## Sample

- **Seed: 168 repositories**, chosen by hand before detection ran.
  - Categories: design systems 48, CSS frameworks 8, documentation sites 31, web applications 22, htmx projects 30, Tailwind projects 29.
  - Three seed names returned no repository and were dropped: `department-of-veterans-affairs/component-library`, `atlassian/atlaskit-mk-2`, `htmlstreamoffice/preline`.
- **Code search: 25 repositories** added from GitHub code search.
  - 14 queries were run. 11 returned results (100 hits each, the cap); 1 returned 0; 2 failed with HTTP 403 (rate limit) and were not retried.
  - The 11 queries returned 1,100 hits in 1,018 distinct repositories.
  - Kept: repositories with at least 300 stars, not archived, not forks, and not already in the seed.

  | Query | Hits | Distinct repos |
  | --- | ---: | ---: |
  | `filename:.htmlvalidate.json` | 100 | 93 |
  | `filename:.markuplintrc` | 100 | 96 |
  | `stylelint-plugin-use-baseline --filename package.json` | 100 | 97 |
  | `filename:.pa11yci` | 100 | 92 |
  | `@axe-core/playwright --filename package.json` | 100 | 98 |
  | `html-validate path:.github/workflows` | 100 | 95 |
  | `vnu-jar --filename package.json` | 100 | 98 |
  | `djlint --filename .pre-commit-config.yaml` | 100 | 100 |
  | `accessibility --filename lighthouserc.json` | 100 | 100 |
  | `htmlhint --filename package.json` | 100 | 99 |
  | `html-validate --filename package.json` | 100 | 98 |
  | `filename:lighthouserc.json categories:accessibility` | 0 | 0 |
  | `htmx.org path:package.json stylelint` | failed (403) | |
  | `"lighthouse:recommended" --filename lighthouserc.js` | failed (403) | |

- Code-search additions lean toward repositories that already use a checker. Rates are therefore given for all 193 and for the 168 seed repositories alone.
- Archived at snapshot: `adobe/spectrum-css`, `Shopify/polaris` (now `Shopify/polaris-react-archive`), `salesforce-ux/design-system`, `eBay/skin`, `picocss/pico`, `GoogleChrome/developer.chrome.com`. They stay in the counts.
- Renamed, with GitHub redirecting the old name: `SAP/ui5-webcomponents` to `UI5/webcomponents`, `foundation/foundation-sites` to `foundation/yeti`, `11ty/11ty-website` to `11ty/docs`, `facebook/docusaurus` to `meta/docusaurus`. The tables use the name the survey requested.

## Detection

- Read through the GitHub GraphQL API (metadata, 40 repositories per call), the REST git-trees API (one recursive tree per repository) and raw files at the default-branch commit.
- The `gitlabhq/gitlabhq` tree came back truncated, so files deep in that tree may be missed.
- **Present**: the tool appears in one of these places.
  - A `dependencies`, `devDependencies`, `peerDependencies` or `optionalDependencies` entry in any `package.json`.
  - A Python, Ruby, PHP, Elixir or Go manifest. This applies to djLint, curlylint, j2lint, erb_lint, axe, vnu, Pa11y, htmx, Playwright and Lighthouse CI.
  - Its config file, for example `.stylelintrc*`, `stylelint.config.*`, `.htmlvalidate*`, `.markuplintrc*`, `.htmlhintrc`, `lighthouserc*`, `.pa11yci*`, `biome.json(c)` or `.erb-lint.yml`.
  - Its name in a GitHub workflow.
- **CI**: the tool's name or command appears in text that CI runs. That text is:
  - `.github/workflows/*`;
  - npm scripts reached from a workflow, followed up to 3 levels;
  - a `Makefile` when a workflow calls `make`;
  - `.pre-commit-config.yaml`, `justfile`, `Taskfile.yml`, `lefthook.yml`, `.gitlab-ci.yml`, `tox.ini` and `Rakefile`.

  This is a text match, so it is a lower bound. CI on other systems and scripts reached in other ways are missed.
- Tools that run inside another tool have no CI flag: jsx-a11y, axe, Storybook a11y, the Tailwind plugins, htmx.
- **HTML/template linter**: html-validate, vnu (`vnu-jar`, `html5validator`, the hosted checker), HTMLHint, markuplint, `@html-eslint`, linthtml, djLint, curlylint, j2lint, erb_lint, ember-template-lint, `@angular-eslint/eslint-plugin-template`.
- **Any CSS linter**: stylelint, Biome, `@eslint/css`.
- **A11y lint plugin**: `eslint-plugin-jsx-a11y`, `eslint-plugin-vuejs-accessibility`, `eslint-plugin-lit-a11y`.
- **A11y test tool**:
  - axe in any wrapper: `axe-core`, `@axe-core/*`, `jest-axe`, `vitest-axe`, `cypress-axe`, `axe-playwright`, and the Python and Ruby axe packages;
  - `@storybook/addon-a11y`, Pa11y, Lighthouse CI, IBM `accessibility-checker`.
- **Browserslist target**: a `browserslist` key in a `package.json` or a `.browserslistrc` / `browserslist` file.
- **Baseline query**: a browserslist query, not a comment, that contains `baseline`.
- **Compat plugin**: `eslint-plugin-compat`, doiuse, `stylelint-no-unsupported-browser-features`, `stylelint-plugin-use-baseline`, `eslint-plugin-baseline-js`, `browserslist-config-baseline`.

## Rates

Counts of repositories, with the share of the group in brackets.

| Measure | all (n=193) | seed (n=168) | design-system (n=48) | css-framework (n=8) | docs-site (n=31) | web-app (n=22) | htmx (n=30) | tailwind (n=29) | code-search (n=25) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| HTML/template linter | 44 (23%) | 27 (16%) | 7 (15%) | 1 (12%) | 7 (23%) | 10 (45%) | 1 (3%) | 1 (3%) | 17 (68%) |
| HTML/template linter in CI | 31 (16%) | 18 (11%) | 3 (6%) | 1 (12%) | 6 (19%) | 7 (32%) | 0 (0%) | 1 (3%) | 13 (52%) |
| stylelint | 68 (35%) | 63 (38%) | 33 (69%) | 2 (25%) | 14 (45%) | 12 (55%) | 0 (0%) | 2 (7%) | 5 (20%) |
| stylelint in CI | 44 (23%) | 42 (25%) | 20 (42%) | 0 (0%) | 10 (32%) | 10 (45%) | 0 (0%) | 2 (7%) | 2 (8%) |
| any CSS linter | 81 (42%) | 75 (45%) | 37 (77%) | 2 (25%) | 14 (45%) | 14 (64%) | 0 (0%) | 8 (28%) | 6 (24%) |
| a11y lint plugin | 31 (16%) | 30 (18%) | 18 (38%) | 0 (0%) | 3 (10%) | 7 (32%) | 0 (0%) | 2 (7%) | 1 (4%) |
| a11y test tool | 76 (39%) | 69 (41%) | 39 (81%) | 1 (12%) | 11 (35%) | 12 (55%) | 0 (0%) | 6 (21%) | 7 (28%) |
| axe (any wrapper) | 56 (29%) | 50 (30%) | 29 (60%) | 1 (12%) | 6 (19%) | 9 (41%) | 0 (0%) | 5 (17%) | 6 (24%) |
| Lighthouse CI | 10 (5%) | 7 (4%) | 2 (4%) | 0 (0%) | 4 (13%) | 1 (5%) | 0 (0%) | 0 (0%) | 3 (12%) |
| Pa11y | 8 (4%) | 7 (4%) | 2 (4%) | 0 (0%) | 3 (10%) | 2 (9%) | 0 (0%) | 0 (0%) | 1 (4%) |
| browserslist target | 69 (36%) | 62 (37%) | 34 (71%) | 3 (38%) | 6 (19%) | 13 (59%) | 3 (10%) | 3 (10%) | 7 (28%) |
| Baseline query | 7 (4%) | 5 (3%) | 1 (2%) | 0 (0%) | 1 (3%) | 2 (9%) | 0 (0%) | 1 (3%) | 2 (8%) |
| compat plugin | 10 (5%) | 7 (4%) | 6 (12%) | 0 (0%) | 0 (0%) | 0 (0%) | 0 (0%) | 1 (3%) | 3 (12%) |
| Prettier | 110 (57%) | 98 (58%) | 41 (85%) | 4 (50%) | 21 (68%) | 13 (59%) | 2 (7%) | 17 (59%) | 12 (48%) |
| Biome | 14 (7%) | 13 (8%) | 5 (10%) | 0 (0%) | 0 (0%) | 2 (9%) | 0 (0%) | 6 (21%) | 1 (4%) |
| oxfmt | 15 (8%) | 14 (8%) | 4 (8%) | 0 (0%) | 1 (3%) | 4 (18%) | 0 (0%) | 5 (17%) | 1 (4%) |
| `tailwindcss` dependency | 54 (28%) | 49 (29%) | 7 (15%) | 0 (0%) | 6 (19%) | 4 (18%) | 4 (13%) | 28 (97%) | 5 (20%) |
| Playwright | 88 (46%) | 79 (47%) | 29 (60%) | 3 (38%) | 9 (29%) | 15 (68%) | 6 (20%) | 17 (59%) | 9 (36%) |

Per tool, all 193 repositories:

| Tool | Present | In CI |
| --- | ---: | ---: |
| html-validate | 14 | 7 |
| vnu | 5 | 3 |
| HTMLHint | 2 | 1 |
| markuplint | 1 | 1 |
| `@html-eslint` | 2 | 0 |
| djLint | 17 | 16 |
| curlylint | 1 | 1 |
| erb_lint | 4 | 4 |
| stylelint | 68 | 44 |
| Biome | 14 | 10 |
| `@eslint/css` | 0 | 0 |
| Lightning CSS | 15 | 1 |
| Prettier | 110 | 57 |
| oxfmt | 15 | 11 |
| oxlint | 15 | 12 |
| Pa11y | 8 | 7 |
| Lighthouse CI | 10 | 9 |
| Playwright | 88 | 78 |
| Cypress | 9 | 8 |
| `prettier-plugin-tailwindcss` | 21 | n/a |
| `eslint-plugin-tailwindcss` | 4 | n/a |
| `eslint-plugin-better-tailwindcss` | 1 | n/a |
| `eslint-plugin-jsx-a11y` | 28 | n/a |
| `eslint-plugin-vuejs-accessibility` | 1 | n/a |
| `eslint-plugin-lit-a11y` | 2 | n/a |
| axe (any wrapper) | 56 | n/a |
| `@storybook/addon-a11y` | 33 | n/a |
| IBM `accessibility-checker` | 1 | n/a |
| `eslint-plugin-compat` | 4 | n/a |
| doiuse or `stylelint-no-unsupported-browser-features` | 3 | n/a |
| Baseline packages | 4 | n/a |
| CSS-modules type tools | 2 | n/a |
| htmx | 24 | n/a |

- Of 30 htmx repositories, one declares an HTML or template linter and none matches one in CI. None declares stylelint or an a11y test tool.
- No repository declares `@eslint/css`.

## Who runs what

An asterisk marks a CI match.

- **html-validate (14)**: 18F/18f.gsa.gov\*, alphagov/govuk-design-system\*, alphagov/govuk-frontend, billchurch/webssh2\*, carrot2/carrot2, keepandroidopen/keepandroidopen.github.io\*, mfranzke/loading-attribute-polyfill, nhsuk/nhsuk-frontend, nl-design-system/utrecht, plfa/plfa.github.io\*, speced/respec\*, thegeeklab/hugo-geekdoc, twbs/bootstrap\*, yomidevs/yomitan.
- **vnu (5)**: Orange-OpenSource/Orange-Boosted-Bootstrap\*, salesforce-ux/design-system, speced/respec\*, w3c/aria-practices\*, zulip/zulip.
- **HTMLHint (2)**: WordPress/wordpress-develop, w3c/aria-practices\*.
- **markuplint (1)**: digital-go-jp/design-system-example-components-react\*.
- **`@html-eslint` (2)**: freeCodeCamp/freeCodeCamp, home-assistant/frontend.
- **djLint (17)**: OWASP/Nest\*, WeblateOrg/weblate\*, canonical/ubuntu.com\*, cookiecutter/cookiecutter-django\*, cot-rs/cot\*, dsmrreader/dsmr-reader\*, falcopackages/falco-cli, flaskbb/flaskbb\*, internetarchive/openlibrary\*, inventree/InvenTree\*, jowilf/starlette-admin\*, okfde/froide\*, pydata/pydata-sphinx-theme\*, pytest-dev/pytest-html\*, simple-login/app\*, soynatan/django-easy-audit\*, wizarrrr/wizarr\*.
- **curlylint (1)**: wagtail/wagtail\*.
- **erb_lint (4)**: docusealco/docuseal\*, forem/forem\*, openstreetmap/openstreetmap-website\*, primer/view_components\*.
- **Lighthouse CI (10)**: GoogleChrome/developer.chrome.com\*, ONSdigital/design-system\*, OWASP/Nest\*, YosemiteCrew/Yosemite-Crew\*, cfpb/design-system\*, facebook/docusaurus\*, nodejs/nodejs.org\*, pydata/pydata-sphinx-theme\*, raspibolt/raspibolt\*, thegeeklab/hugo-geekdoc.
- **Pa11y (8)**: 18F/18f.gsa.gov\*, 18F/analytics.usa.gov\*, HHS/simpler-grants-gov\*, Orange-OpenSource/Orange-Boosted-Bootstrap\*, canonical/ubuntu.com\*, italia/bootstrap-italia\*, raspibolt/raspibolt\*, uswds/uswds-site.
- **IBM accessibility-checker (1)**: carbon-design-system/carbon\*.
- **Biome (14)**: WeblateOrg/weblate\*, ant-design/ant-design, baptisteArno/typebot.io, calcom/cal.diy\*, digital-go-jp/design-system-example-components-react\*, fastapi/full-stack-fastapi-template\*, flaskbb/flaskbb\*, fuma-nama/fumadocs, inventree/InvenTree\*, jpmorganchase/salt-ds\*, porsche-design-system/porsche-design-system\*, twilio-labs/paste\*, umami-software/umami\*, vercel/next-forge.
- **`eslint-plugin-compat` (4)**: StarCitizenTools/mediawiki-skins-Citizen, Workday/canvas-kit, ant-design/ant-design, microsoft/fluentui.
- **doiuse family (3)**: carbon-design-system/carbon, eBay/skin, wikimedia/design-codex.
- **Baseline packages (4)**: Ajaxy/telegram-tt, StarCitizenTools/mediawiki-skins-Citizen, fuma-nama/fumadocs, igordanchenko/yet-another-react-lightbox.
- **CSS-modules type tools (2)**: pinterest/gestalt, primer/react.
- **Tailwind ESLint plugins**:
  - `eslint-plugin-tailwindcss` (4): billchurch/webssh2, kiwicom/orbit, shadcn-ui/ui, themesberg/flowbite.
  - `eslint-plugin-better-tailwindcss` (1): nuxt/ui.
- **Vue and Lit a11y plugins**:
  - `eslint-plugin-vuejs-accessibility`: Orange-OpenSource/Orange-Boosted-Bootstrap.
  - `eslint-plugin-lit-a11y`: adobe/spectrum-web-components\*, home-assistant/frontend.

## Configuration highlights

### Disabled rules and the reasons given

Read from 118 config files in 86 repositories:

| Config type | Files |
| --- | ---: |
| stylelint | 86 |
| Biome | 14 |
| html-validate | 12 |
| erb_lint | 4 |
| markuplint | 1 |
| HTMLHint | 1 |

They hold 486 rule-off entries. 76 of them carry a comment on the same or the preceding line, quoted here verbatim. Stylelint config set in a `package.json` `stylelint` key was not parsed.

**html-validate**

- alphagov/govuk-design-system [`.htmlvalidate.js`](https://github.com/alphagov/govuk-design-system/blob/658d4a32cfd1d53e18435d81f87616d95f390976/.htmlvalidate.js):
  - `long-title` (L19): "Flags most of our page titles because we append "- GOV.UK Design System" to all of them."
  - `wcag/h30` (L58): "Flags our back to top anchor (views/layouts/_generic.njk#L27) for not having descriptive text. Automated accessibility testing doesn't flag, so turning this off until we review our navigation."
  - `presentation-role-style` (L69): "HTML Validate prefers `role="none"` whereas we make heavy use of `role="presentation"`. Turn this off TEMPORARILY to so that we can keep HTML Validate up to date and investigate this in our own time."
- alphagov/govuk-frontend [`packages/govuk-frontend/.htmlvalidate.js`](https://github.com/alphagov/govuk-frontend/blob/007e7a0fad55f388fd531978bf6f417c2595b456/packages/govuk-frontend/.htmlvalidate.js):
  - `input-attributes` (L16): "Allow pattern attribute on input type="number""
  - `prefer-button` (L33): "We still support creating `input type=button` with the button component, but you have to explicitly choose to use them over buttons"
- nhsuk/nhsuk-frontend [`packages/nhsuk-frontend-review/.htmlvalidate.mjs`](https://github.com/nhsuk/nhsuk-frontend/blob/0444dcaf3f4ab40f60558a5c9f9e37e964ca4421/packages/nhsuk-frontend-review/.htmlvalidate.mjs):
  - `heading-level` (L18): "Allow headings to begin from <h2> etc rather than <h1>"
  - `require-sri` (L43): "Allow optional subresource integrity (SRI)"
  - `unique-landmark` (L46): "Allow for duplicate landmarks in component example listings"
- Most often turned off across the 12 html-validate configs:

  | Rule | Repos |
  | --- | ---: |
  | `no-inline-style` | 5 |
  | `no-trailing-whitespace` | 4 |
  | `wcag/h32` | 3 |
  | `wcag/h30`, `void-style`, `presentation-role-style`, `prefer-native-element`, `no-implicit-button-type`, `long-title`, `input-attributes` | 2 each |

**stylelint**

- wagtail/wagtail [`stylelint.config.mjs`](https://github.com/wagtail/wagtail/blob/87cb0baa5a3305c18046a4c92c75f18f91b3f139/stylelint.config.mjs):
  - `no-descending-specificity` (L28): "Would be valuable for strict BEM components but is too hard to enforce with legacy code."
  - `selector-class-pattern` (L86): "Ignore rule until all existing classes can be updated to use BEM."
- zulip/zulip:
  - [`stylelint.config.js`](https://github.com/zulip/zulip/blob/15c6f9ae3e2fc900b9dafaa03ff5e1010b4952f7/stylelint.config.js) L16: "Disable recommended rules we don't comply with yet"; L20: "Disable standard rules we don't comply with yet".
  - [`templates/zerver/emails/stylelint.config.js`](https://github.com/zulip/zulip/blob/15c6f9ae3e2fc900b9dafaa03ff5e1010b4952f7/templates/zerver/emails/stylelint.config.js) L11, `at-rule-no-vendor-prefix`: "We don't run autoprefixer on email CSS".
- elastic/eui [`packages/eui/.stylelintrc.js`](https://github.com/elastic/eui/blob/9524f197fb1cf1def1bbe6ddb4bfa66d136a8f18/packages/eui/.stylelintrc.js):
  - `no-empty-source` (L141): "Empty style keys should be allowed, as Emotion still uses them for generating classNames".
  - `no-descending-specificity` (L65): "Disable various opinionated extended stylelint rules that EUI has not previously enforced".
- facebook/docusaurus [`.stylelintrc.js`](https://github.com/facebook/docusaurus/blob/b8aafafdb7e5fc621926b8f409c928a2931af89b/.stylelintrc.js) L41, `comment-whitespace-inside`: "Breaks the /*rtl:raw: directive".
- nl-design-system/utrecht [`proprietary/design-tokens/stylelint.config.mjs`](https://github.com/nl-design-system/utrecht/blob/25ef1ae01769c14310d90c566df7e4d38bce76a2/proprietary/design-tokens/stylelint.config.mjs) L13, `value-keyword-case`: "CSS keyword values (e.g. `none`) are ASCII case-insensitive in every browser. Figma/Tokens Studio exports occasionally use "None" instead of "none"; not worth enforcing casing here since it has no effect on rendering."
- pydata/pydata-sphinx-theme [`.stylelintrc.yaml`](https://github.com/pydata/pydata-sphinx-theme/blob/f0220a69278354b33382a7d9e2b1bff07951619c/.stylelintrc.yaml) L12, `property-no-vendor-prefix`: "these fixers assume use of `autoprefixer`".
- Shopify/polaris [`.stylelintrc.js`](https://github.com/Shopify/polaris/blob/3f7954ae42fabf26d63cee68c23ceebfd7ef0972/.stylelintrc.js) L36, `polaris/coverage`: "Yells at us about at rules. Since it's not configurable (see https://github.com/Shopify/polaris/pull/11709), we have to disable the entire rule."
- igordanchenko/yet-another-react-lightbox [`stylelint.config.js`](https://github.com/igordanchenko/yet-another-react-lightbox/blob/d13b8a34a08206501f27b30d0d4755c870aeb671/stylelint.config.js) L7, `scss/operator-no-newline-after`: "Conflicts with Prettier's line breaks in long calc() expressions".
- primer/react [`stylelint.config.mjs`](https://github.com/primer/react/blob/345948f1e56c2292e15a545b778a1e7cc8337083/stylelint.config.mjs) L34, `no-empty-source`: "Examples may intentionally leave css files blank as placeholders".
- nodejs/nodejs.org [`packages/ui-components/.stylelintrc.mjs`](https://github.com/nodejs/nodejs.org/blob/da8cd5e22e45af3bba996282969f100b8ba52ebd/packages/ui-components/.stylelintrc.mjs) L58, `selector-not-notation`: "We need complex `:not()` for headings with anchor".
- WordPress/gutenberg [`packages/ui/.stylelintrc.mjs`](https://github.com/WordPress/gutenberg/blob/39a4e5887adb880d8fe8b64efb3580cbf87aac01/packages/ui/.stylelintrc.mjs) L6, `custom-property-pattern`: "`@wordpress/stylelint-config` forbids `--_gcd-*` and `--_wp-*` via `custom-property-pattern`. Disable that rule here so this package can keep using those private tokens."
- Most often turned off, across the 64 repositories with a stylelint config file:

  | Rule | Repos |
  | --- | ---: |
  | `no-descending-specificity` | 26 |
  | `selector-class-pattern` | 20 |
  | `declaration-block-no-redundant-longhand-properties` | 13 |
  | `property-no-vendor-prefix` | 11 |
  | `no-duplicate-selectors` | 11 |
  | `comment-empty-line-before` | 9 |
  | `selector-id-pattern` | 8 |
  | `value-no-vendor-prefix` | 8 |
  | `at-rule-no-unknown`, `scss/at-extend-no-missing-placeholder`, `selector-max-id`, `declaration-empty-line-before` | 7 each |

- Most often extended:

  | Config or plugin | Repos |
  | --- | ---: |
  | `stylelint-order` | 16 |
  | `stylelint-config-standard` | 14 |
  | `stylelint-config-standard-scss` | 8 |
  | `stylelint-config-recommended-scss` | 6 |
  | `@stylistic/stylelint-plugin`, `stylelint-config-gds/scss` | 5 each |
  | `stylelint-high-performance-animation`, `stylelint-plugin-use-baseline`, `stylelint-scss`, `stylelint-config-recess-order`, `stylelint-declaration-strict-value`, `stylelint-config-recommended`, `@primer/stylelint-config` | 3 each |

- Rules set in stylelint config files, by repository (text match on the config files):
  - `declaration-no-important`: on in 8, off in 4 (Orange-OpenSource/Orange-Boosted-Bootstrap, StarCitizenTools/mediawiki-skins-Citizen, alphagov/govuk-design-system, twbs/bootstrap).
  - `selector-max-id` set to 0: 4 (canonical/vanilla-framework, nl-design-system/utrecht, pinterest/gestalt, squidfunk/mkdocs-material).
  - `order/properties-order`: 10. `max-nesting-depth` with a number: 7.
  - Logical-property plugins (`stylelint-use-logical` or `stylelint-use-logical-spec`): 3 (adobe/spectrum-css, Esri/calcite-design-system, nl-design-system/utrecht).
  - `plugin/use-baseline`: 3 (Ajaxy/telegram-tt, StarCitizenTools/mediawiki-skins-Citizen, igordanchenko/yet-another-react-lightbox).

**Biome**

- ant-design/ant-design [`biome.json`](https://github.com/ant-design/ant-design/blob/d402bf834a51db6dfe98731d650a35f0c18bf143/biome.json) L54: `"noImportantStyles": "off"`. WeblateOrg/weblate and umami-software/umami also set it off.
- porsche-design-system/porsche-design-system [`biome.json`](https://github.com/porsche-design-system/porsche-design-system/blob/3de94cd17aaa2418543e2f2efb19e4a96c2d1142/biome.json) configures both `css` (L111) and `html` (L116).
- calcom/cal.diy [`biome.json`](https://github.com/calcom/cal.diy/blob/ae027bb70e694e2d2c44569f398d6cbcee0389b1/biome.json) sets `tailwindDirectives` (L26) and enables `useSortedClasses` (L121).

**markuplint**

- digital-go-jp/design-system-example-components-react [`.markuplintrc`](https://github.com/digital-go-jp/design-system-example-components-react/blob/ce4f8ad575e48e58834ae292e9ad93ab2751a895/.markuplintrc) L3 extends `markuplint:recommended-react`.

**html-validate presets extended**

| Preset | Configs |
| --- | --- |
| `html-validate:recommended` | alphagov/govuk-design-system, alphagov/govuk-frontend, nhsuk/nhsuk-frontend (with `document`), nl-design-system/utrecht, yomidevs/yomitan, plfa/plfa.github.io (with `document`) |
| `html-validate:standard` | 18F/18f.gsa.gov, keepandroidopen/keepandroidopen.github.io, thegeeklab/hugo-geekdoc |
| `recommended` plus `a11y` | billchurch/webssh2 ([`client/.htmlvalidate.json` L3](https://github.com/billchurch/webssh2/blob/65d18dc2cb073223b1089dcca46f9ef38ff9f320/client/.htmlvalidate.json#L3)) |

### Lighthouse CI assertions on accessibility

| Repository | File | Assertion |
| --- | --- | --- |
| ONSdigital/design-system | [`lighthouse/lighthouserc.js` L13](https://github.com/ONSdigital/design-system/blob/6f96af2a4d827f04ef04c52e31df9de15e211cb0/lighthouse/lighthouserc.js#L13) | `categories:accessibility` error, minScore 1 |
| cfpb/design-system | [`lighthouserc.cjs` L64](https://github.com/cfpb/design-system/blob/dff73d10c31ce0d0ed8c385a60c62b9843e45ce0/lighthouserc.cjs#L64) | error, minScore 1 |
| nodejs/nodejs.org | [`.lighthouserc.json` L13](https://github.com/nodejs/nodejs.org/blob/da8cd5e22e45af3bba996282969f100b8ba52ebd/.lighthouserc.json#L13) | warn, minScore 0.9 |
| pydata/pydata-sphinx-theme | [`.github/workflows/lighthouserc.json` L23](https://github.com/pydata/pydata-sphinx-theme/blob/f0220a69278354b33382a7d9e2b1bff07951619c/.github/workflows/lighthouserc.json#L23) | error, minScore 0.8 |
| OWASP/Nest | [`frontend/lighthouserc.js` L20](https://github.com/OWASP/Nest/blob/71fe40873e879c8629141a3a5692adda6ccbb492/frontend/lighthouserc.js#L20) | warn, minScore 0.9 |
| GoogleChrome/developer.chrome.com | [`lighthouserc.js` L18](https://github.com/GoogleChrome/developer.chrome.com/blob/51dd7dd5d510ed85d86f5a91cb8fde50b62351c7/lighthouserc.js#L18) | preset `lighthouse:no-pwa` |
| thegeeklab/hugo-geekdoc | [`.lighthouserc.yaml` L37, L68-69](https://github.com/thegeeklab/hugo-geekdoc/blob/76272bd069fffa4f9f7f284186b73bd2cff1f1d0/.lighthouserc.yaml#L37) | preset `lighthouse:no-pwa`; accessibility at error |

### Pa11y configurations

| Repository | File | Standard and runner |
| --- | --- | --- |
| 18F/18f.gsa.gov | [`.pa11yci.js` L4-5](https://github.com/18F/18f.gsa.gov/blob/292605ab095af8e70e2087aca63c2319ce892a4c/.pa11yci.js#L4-L5) | WCAG2AA, `htmlcs` |
| uswds/uswds-site | [`.pa11yci` L6, L10](https://github.com/uswds/uswds-site/blob/af13d80f071c3d897bee422f51954d9d7d156474/.pa11yci#L6) | WCAG2AA, `axe` |
| raspibolt/raspibolt | [`.pa11yci.json` L3, L6](https://github.com/raspibolt/raspibolt/blob/456e7908647db16e7f2feb4796608f49c2b779c3/.pa11yci.json#L3) | `axe` |

## Browser targets

69 repositories set a browserslist target. What their queries contain (one repository can match several rows):

| Query pattern | Repos |
| --- | ---: |
| `last N versions` | 43 |
| `not dead` | 24 |
| usage share (`> x%`) | 23 |
| mentions IE | 14 |
| explicit minimum versions | 13 |
| `defaults` | 10 |
| `extends` a shared config | 10 |
| `baseline` | 7 |

- Shared configs extended: `@wordpress/browserslist-config`, `@ebay/browserslist-config`, `@guardian/browserslist-config`, `@kiwicom/browserslist-config`, `@nextcloud/browserslist-config`, `@github/browserslist-config` (primer/react, primer/view_components), `browserslist-config-wikimedia/modern`.
- Baseline queries (7 repositories):

  | Repository | Query |
  | --- | --- |
  | Ajaxy/telegram-tt | `baseline widely available` (package.json) |
  | adobe/react-spectrum | `baseline widely available` ([`.browserslistrc` L1](https://github.com/adobe/react-spectrum/blob/0a1095a6a976069c521c96e0fab5d1ee3ec27e35/.browserslistrc#L1)) |
  | facebook/docusaurus | `baseline widely available` ([`website/package.json` L81](https://github.com/facebook/docusaurus/blob/b8aafafdb7e5fc621926b8f409c928a2931af89b/website/package.json#L81)) |
  | fuma-nama/fumadocs | `extends browserslist-config-baseline/2024` (`apps/docs/package.json`) |
  | gitlabhq/gitlabhq | `baseline widely available on 2026-10-01` ([`.browserslistrc` L18](https://github.com/gitlabhq/gitlabhq/blob/d7b9a6176ab4e279465ba3ee09922cde2b74de47/.browserslistrc#L18)) |
  | igordanchenko/yet-another-react-lightbox | `baseline 2022 with downstream` |
  | zulip/zulip | `baseline widely available with downstream, unreleased versions` (`web/.browserslistrc`) |

- StarCitizenTools/mediawiki-skins-Citizen sets no Baseline query but runs `stylelint-plugin-use-baseline`. That makes 8 repositories with a Baseline target, 5 of them in the seed.
- mui/material-ui mentions `baseline widely available` only in a comment ([`.browserslistrc` L2](https://github.com/mui/material-ui/blob/80a244c2b8961d996240b64d9c846ac48b2a3839/.browserslistrc#L2)).
- GitLab's `.browserslistrc` pins the date ([L10-12](https://github.com/gitlabhq/gitlabhq/blob/d7b9a6176ab4e279465ba3ee09922cde2b74de47/.browserslistrc#L10-L12)): "Without a date, the set is computed from the day of the build, so the same commit compiles to different assets on different days." It continues: "Keeps::UpdateBrowserslistBaselineDate moves the date forward every month."

## All repositories

Sorted by category, then stars.

- "(CI)" marks a CI match.
- Square brackets after stylelint list up to two extended configs.
- The browser-target column shows up to 60 characters of the resolved query list.

| Repository | Category | Stars | Last push | HTML/template lint | CSS lint | A11y lint | A11y tests | Browser target | Formatter |
| --- | --- | ---: | --- | --- | --- | --- | --- | --- | --- |
| [ant-design/ant-design](https://github.com/ant-design/ant-design/tree/d402bf834a51db6dfe98731d650a35f0c18bf143) | design-system | 100,573 | 2026-12-13 | — | Biome (css) | jsx-a11y | axe | defaults | Prettier, Biome |
| [mui/material-ui](https://github.com/mui/material-ui/tree/80a244c2b8961d996240b64d9c846ac48b2a3839) | design-system | 99,482 | 2026-12-13 | — | stylelint | — | axe | and_chr 146, and_chr 145, and_chr 144, and_chr 143, and_chr… | Prettier |
| [ionic-team/ionic-framework](https://github.com/ionic-team/ionic-framework/tree/089e387711664a3a0591e1ea6374e884e407e9af) | design-system | 52,807 | 2026-12-12 | — | stylelint (CI) | — | axe | chrome >= 120, firefox >= 115, safari >= 17, edge >= 120… | Prettier |
| [chakra-ui/chakra-ui](https://github.com/chakra-ui/chakra-ui/tree/293136e2a890547e88bb65cf7b3edac71842dd07) | design-system | 40,794 | 2026-12-13 | — | — | jsx-a11y | axe, Storybook a11y | — | Prettier |
| [palantir/blueprint](https://github.com/palantir/blueprint/tree/8a8ac2000efda2c7687d946dfb7411e3ac82ed10) | design-system | 22,284 | 2026-12-12 | — | stylelint [`stylelint-config-palantir`, `stylelint-config-palantir/sass.js`] | jsx-a11y | Storybook a11y | last 2 versions, not dead, > 0.2% | Prettier |
| [microsoft/fluentui](https://github.com/microsoft/fluentui/tree/7f3f5ea258edc85bc2181dd27f47c24def198c8a) | design-system | 20,472 | 2026-12-13 | — | — | jsx-a11y | axe, Storybook a11y | — | Prettier |
| [radix-ui/primitives](https://github.com/radix-ui/primitives/tree/aec970155d0bdf0fe7da1530b8041109239af5b3) | design-system | 19,784 | 2026-12-13 | — | — | — | axe | — | oxfmt |
| [adobe/react-spectrum](https://github.com/adobe/react-spectrum/tree/0a1095a6a976069c521c96e0fab5d1ee3ec27e35) | design-system | 16,137 | 2026-12-12 | — | — | — | axe, Storybook a11y | last 2 Chrome versions, last 2 Safari versions, last 2… | oxfmt |
| [primer/css](https://github.com/primer/css/tree/267137cfb1b574abeab0b3d151ca70588640c0b5) | design-system | 13,068 | 2026-12-13 | — | stylelint (CI) [`@primer/stylelint-config`] | — | — | last 10 Chrome versions, last 4 Firefox versions, last 3… | Prettier |
| [material-components/material-web](https://github.com/material-components/material-web/tree/cb209f390b93fbcdcf00935d061255b6796ad1a7) | design-system | 11,537 | 2026-12-12 | — | — | — | — | — | — |
| [carbon-design-system/carbon](https://github.com/carbon-design-system/carbon/tree/12aca42f07552e103fb8923144773aeadcf937bd) | design-system | 9,693 | 2026-12-13 | — | stylelint (CI); doiuse | — | axe, Storybook a11y, IBM checker (CI) | — | Prettier |
| [radix-ui/themes](https://github.com/radix-ui/themes/tree/1faff10ac26ae17f09944d418c6949b93fc6b566) | design-system | 8,926 | 2026-04-11 | — | stylelint | jsx-a11y | — | last 2 years, last 2 versions | Prettier |
| [grommet/grommet](https://github.com/grommet/grommet/tree/7d3e2c990fdb24eaaa0b6400e55bde8591a2d343) | design-system | 8,350 | 2026-12-11 | — | — | jsx-a11y | axe, Storybook a11y | — | Prettier |
| [uswds/uswds](https://github.com/uswds/uswds/tree/5775d507a62a81bfa28015746bcdce17bd083f8a) | design-system | 7,262 | 2026-12-11 | — | stylelint | — | axe, Storybook a11y | > 2%, last 2 versions, not dead | Prettier |
| [elastic/eui](https://github.com/elastic/eui/tree/9524f197fb1cf1def1bbe6ddb4bfa66d136a8f18) | design-system | 6,389 | 2026-12-13 | — | stylelint [`stylelint-config-prettier-scss`, `stylelint-config-standard`] | jsx-a11y | axe | >0.5%, not dead, not op_mini all | Prettier, oxfmt |
| [Shopify/polaris (archived)](https://github.com/Shopify/polaris/tree/3f7954ae42fabf26d63cee68c23ceebfd7ef0972) | design-system | 6,144 | 2026-09-11 | — | stylelint (CI) | — | axe, Storybook a11y | last 3 chrome versions, last 3 firefox versions, last 3… | Prettier |
| [pinterest/gestalt](https://github.com/pinterest/gestalt/tree/7c1f32cb621ac75edfad1d549c0306348bcc64ec) | design-system | 4,388 | 2026-10-05 | — | stylelint (CI) [`stylelint-config-prettier`, `stylelint-config-standard`]; css-modules-types | jsx-a11y | axe | last 2 versions, not IE < 11, not <1% | Prettier |
| [primer/react](https://github.com/primer/react/tree/345948f1e56c2292e15a545b778a1e7cc8337083) | design-system | 3,955 | 2026-12-12 | — | stylelint (CI) [`@primer/stylelint-config`]; css-modules-types | jsx-a11y | axe, Storybook a11y | extends @github/browserslist-config | Prettier |
| [salesforce-ux/design-system (archived)](https://github.com/salesforce-ux/design-system/tree/9bc6a4046d10d95b4f3fb9cee7c7dc036bf43ad2) | design-system | 3,699 | 2026-06-02 | vnu | stylelint [`stylelint-config-slds`] | — | axe, Storybook a11y | Last 2 versions | Prettier |
| [SAP/ui5-webcomponents](https://github.com/SAP/ui5-webcomponents/tree/62a5c5afc525c79684ac4f79adc1b033fa26df4e) | design-system | 1,804 | 2026-12-13 | — | — | — | — | >0.5%, not dead, not op_mini all | Prettier |
| [adobe/spectrum-web-components](https://github.com/adobe/spectrum-web-components/tree/8f4cd37830585064984916f47b83caba49963663) | design-system | 1,587 | 2026-12-11 | — | stylelint (CI) [`stylelint-config-standard`] | lit-a11y (CI) | axe, Storybook a11y | defaults, last 2 Edge versions, last 2 Chrome versions… | Prettier |
| [alphagov/govuk-frontend](https://github.com/alphagov/govuk-frontend/tree/007e7a0fad55f388fd531978bf6f417c2595b456) | design-system | 1,491 | 2026-12-11 | html-validate | stylelint (CI) [`stylelint-config-gds/scss`] | — | axe | node 24 | Prettier |
| [kiwicom/orbit](https://github.com/kiwicom/orbit/tree/126c4060f5897f88dec3c7c96f54675f6bf1af4d) | design-system | 1,436 | 2026-07-06 | — | stylelint [`stylelint-config-recommended`, `stylelint-config-styled-components`]; eslint-plugin-tailwindcss | jsx-a11y | Storybook a11y | extends @kiwicom/browserslist-config | Prettier |
| [shoelace-style/webawesome](https://github.com/shoelace-style/webawesome/tree/d04f4aaf7d515dda73abaa62a6f480a5e04ea742) | design-system | 1,430 | 2026-12-11 | — | — | — | — | — | Prettier |
| [adobe/spectrum-css (archived)](https://github.com/adobe/spectrum-css/tree/70d3660a992a98837d8177d8c25dc5a282e8f361) | design-system | 1,293 | 2026-10-13 | — | stylelint (CI) [`stylelint-config-standard`] | — | Storybook a11y | last 2 Edge versions, last 2 Chrome versions, last 2… | Prettier |
| [zendeskgarden/react-components](https://github.com/zendeskgarden/react-components/tree/44a67bb807041a6739ed44d699c2137dd9c191af) | design-system | 1,112 | 2026-12-13 | — | stylelint (CI) [`@zendeskgarden/stylelint-config`] | — | Storybook a11y | — | oxfmt |
| [canonical/vanilla-framework](https://github.com/canonical/vanilla-framework/tree/872002b2673b03106d33cc77344e77e7c8784e4a) | design-system | 997 | 2026-12-12 | — | stylelint (CI) [`stylelint-config-recommended-scss`] | — | — | — | Prettier |
| [porsche-design-system/porsche-design-system](https://github.com/porsche-design-system/porsche-design-system/tree/3de94cd17aaa2418543e2f2efb19e4a96c2d1142) | design-system | 749 | 2026-12-11 | — | Biome (CI) (css) | — | axe | last 2 version, >1%, not dead, not op_mini all | Prettier, Biome |
| [digital-go-jp/design-system-example-components-react](https://github.com/digital-go-jp/design-system-example-components-react/tree/ce4f8ad575e48e58834ae292e9ad93ab2751a895) | design-system | 701 | 2026-12-09 | markuplint (CI) | Biome (CI) | — | Storybook a11y | — | Biome |
| [nhsuk/nhsuk-frontend](https://github.com/nhsuk/nhsuk-frontend/tree/0444dcaf3f4ab40f60558a5c9f9e37e964ca4421) | design-system | 690 | 2026-12-10 | html-validate | stylelint (CI) [`stylelint-config-gds/scss`] | — | axe | node 26 | Prettier |
| [primer/view_components](https://github.com/primer/view_components/tree/7f8076bca7c964d80bd0218c592fce4afe78daef) | design-system | 586 | 2026-12-11 | erb_lint (CI) | stylelint (CI) [`@primer/stylelint-config`] | — | axe | extends @github/browserslist-config | Prettier |
| [twilio-labs/paste](https://github.com/twilio-labs/paste/tree/080ab853ecbe94008f8337c68d917d4e1f637d85) | design-system | 486 | 2026-12-02 | — | Biome (CI) | jsx-a11y | axe, Storybook a11y | last 2 versions, not dead, not IE 11, >0.2%, not op_mini all | Prettier, Biome |
| [primer/primitives](https://github.com/primer/primitives/tree/e484b61007d251589f298829ab5a817707023072) | design-system | 425 | 2026-12-10 | — | stylelint (CI) | jsx-a11y | Storybook a11y | — | Prettier |
| [Esri/calcite-design-system](https://github.com/Esri/calcite-design-system/tree/8ac076042f1b40303d81fc74d5f7d6c8bb1c6fee) | design-system | 392 | 2026-12-12 | — | stylelint [`stylelint-config-recommended-scss`] | — | axe, Storybook a11y | last 2 chrome versions, last 2 edge versions, last 2 ff… | Prettier |
| [Workday/canvas-kit](https://github.com/Workday/canvas-kit/tree/cf66ea2b3aa6d94eaaab21f4d1df4acd19effbb7) | design-system | 372 | 2026-12-10 | — | — | — | axe | > 5%, last 2 firefox versions, last 2 chrome versions, last… | Prettier |
| [italia/bootstrap-italia](https://github.com/italia/bootstrap-italia/tree/2e13b1262be2540a3bed4c3a7196cee75f43c277) | design-system | 361 | 2026-12-12 | — | stylelint (CI) [`stylelint-config-recommended-scss`] | — | Pa11y (CI) | — | Prettier |
| [SAP/fundamental-styles](https://github.com/SAP/fundamental-styles/tree/f3e7acd256332e88de2ade398cec6c248c8b03d8) | design-system | 286 | 2026-12-10 | — | stylelint (CI) [`stylelint-config-standard-scss`] | jsx-a11y | axe, Storybook a11y | last 2 versions | Prettier |
| [Orange-OpenSource/Orange-Boosted-Bootstrap](https://github.com/Orange-OpenSource/Orange-Boosted-Bootstrap/tree/7ad46cb8357c22c1ce75397b1bc394a103d9e587) | design-system | 228 | 2026-12-11 | vnu (CI), angular-eslint template | stylelint (CI) [`stylelint-config-twbs-bootstrap`] | vuejs-accessibility | Storybook a11y, Pa11y (CI) | >= 0.5%, last 2 major versions, not dead, Chrome >= 120… | Prettier |
| [jpmorganchase/salt-ds](https://github.com/jpmorganchase/salt-ds/tree/27433a765b36a30def27b24909abfaec8c896841) | design-system | 220 | 2026-12-12 | — | stylelint (CI); Biome (CI) (css) | — | axe, Storybook a11y | chrome >= 86, firefox >= 86, edge >= 85, iOS >= 15.4… | Prettier, Biome |
| [eBay/skin (archived)](https://github.com/eBay/skin/tree/a8b690441abc733dda1fa1064212b4b03ad5e8e6) | design-system | 188 | 2025-04-28 | — | stylelint (CI) [`stylelint-config-prettier-scss`, `stylelint-config-standard`]; doiuse | — | — | extends @ebay/browserslist-config | Prettier |
| [wikimedia/design-codex](https://github.com/wikimedia/design-codex/tree/4f031a5a5174a9e412a07a8ae47dc2d1133acf86) | design-system | 116 | 2026-12-13 | — | stylelint [`stylelint-config-wikimedia/support-modern`]; doiuse | — | — | extends browserslist-config-wikimedia/modern | — |
| [cds-snc/gcds-components](https://github.com/cds-snc/gcds-components/tree/4778857edcc0a4d0dd01238301c779442e2128f3) | design-system | 96 | 2026-12-12 | — | — | jsx-a11y | axe, Storybook a11y | — | Prettier |
| [cfpb/design-system](https://github.com/cfpb/design-system/tree/dff73d10c31ce0d0ed8c385a60c62b9843e45ce0) | design-system | 62 | 2026-12-11 | — | stylelint [`stylelint-config-standard-scss`] | jsx-a11y | Storybook a11y, LHCI (CI) | > 0.2% in @cfpb/browserslist-config stats | Prettier |
| [ministryofjustice/moj-frontend](https://github.com/ministryofjustice/moj-frontend/tree/b4b6e1c1dfcba40e9f58601562e66add1b669f04) | design-system | 58 | 2026-12-11 | — | stylelint (CI) [`stylelint-config-gds/scss`] | — | axe | supports es6-module, > 0.1% in GB and not dead, last 6… | Prettier |
| [guardian/csnx](https://github.com/guardian/csnx/tree/880e9a99e82f7149eaeda0470b9c82816a4d7806) | design-system | 47 | 2026-12-10 | — | — | jsx-a11y | Storybook a11y | extends @guardian/browserslist-config | Prettier |
| [ONSdigital/design-system](https://github.com/ONSdigital/design-system/tree/6f96af2a4d827f04ef04c52e31df9de15e211cb0) | design-system | 44 | 2026-12-09 | — | stylelint | — | axe, LHCI (CI) | last 2 versions, not dead | Prettier |
| [nl-design-system/utrecht](https://github.com/nl-design-system/utrecht/tree/25ef1ae01769c14310d90c566df7e4d38bce76a2) | design-system | 33 | 2026-12-11 | html-validate | stylelint [`stylelint-config-standard-scss`] | — | — | — | Prettier |
| [hmrc/hmrc-frontend](https://github.com/hmrc/hmrc-frontend/tree/2ca7e8c617e2db87fd8c585086ba5a028126e736) | design-system | 14 | 2026-12-11 | — | stylelint [`stylelint-config-gds/scss`] | — | axe | last 2 versions, ie 8, ie 9, iOS 9 | — |
| [twbs/bootstrap](https://github.com/twbs/bootstrap/tree/f58a7c1f093535118a1217dfe11d20b737e80b16) | css-framework | 175,189 | 2026-12-12 | html-validate (CI) | stylelint [`stylelint-config-twbs-bootstrap`] | — | — | last 2 major versions, not dead, Chrome >= 138, Edge >= 138… | Prettier |
| [h5bp/html5-boilerplate](https://github.com/h5bp/html5-boilerplate/tree/257742f715f4b495ae6547fc0be1c82233e0c64b) | css-framework | 57,722 | 2026-12-02 | — | — | — | — | — | Prettier |
| [necolas/normalize.css](https://github.com/necolas/normalize.css/tree/fc091cce1534909334c1911709a39c22d406977b) | css-framework | 53,474 | 2024-06-12 | — | — | — | — | — | — |
| [jgthms/bulma](https://github.com/jgthms/bulma/tree/7e6e20c230b07d75ee794ad2b7ecc84bbe4292f6) | css-framework | 50,020 | 2026-11-24 | — | — | — | — | — | Prettier |
| [foundation/foundation-sites](https://github.com/foundation/foundation-sites/tree/54818e8e2315f3ccafd4ec3418373f0a25cf3e9e) | css-framework | 29,827 | 2026-12-01 | — | — | — | axe | — | — |
| [picocss/pico (archived)](https://github.com/picocss/pico/tree/a07563ddc856e6ed31a740e33b0397814227d469) | css-framework | 16,788 | 2026-10-04 | — | — | — | — | defaults | Prettier |
| [sindresorhus/modern-normalize](https://github.com/sindresorhus/modern-normalize/tree/076c61bd806ba4770a8d766d8e63903e4fb0dfa6) | css-framework | 7,451 | 2026-09-18 | — | stylelint | — | — | — | — |
| [argyleink/open-props](https://github.com/argyleink/open-props/tree/f39ab7c377a0e047f930982e3611bbc95254a260) | css-framework | 5,605 | 2026-10-11 | — | — | — | — | defaults | — |
| [freeCodeCamp/freeCodeCamp](https://github.com/freeCodeCamp/freeCodeCamp/tree/1c80923ff5006e7a3612fce0345b376750db2460) | docs-site | 460,220 | 2026-12-13 | @html-eslint | stylelint (CI) | — | — | — | Prettier |
| [facebook/docusaurus](https://github.com/facebook/docusaurus/tree/b8aafafdb7e5fc621926b8f409c928a2931af89b) | docs-site | 66,905 | 2026-12-12 | — | stylelint (CI) [`stylelint-config-standard`] | jsx-a11y | LHCI (CI) | baseline widely available | oxfmt |
| [squidfunk/mkdocs-material](https://github.com/squidfunk/mkdocs-material/tree/72dc8e97f18e85171f42704becd43cd9454d58de) | docs-site | 27,678 | 2026-12-08 | — | stylelint (CI) [`@stylistic/stylelint-config`, `stylelint-config-recess-order`] | — | — | last 4 years | — |
| [github/docs](https://github.com/github/docs/tree/9fb65586695730468eb620cc391d312f00094793) | docs-site | 21,676 | 2026-12-11 | — | — | jsx-a11y | axe | — | Prettier |
| [reactjs/react.dev](https://github.com/reactjs/react.dev/tree/3d9862bce9612a3aefb110d6e1f623e907e8bce2) | docs-site | 11,873 | 2026-12-07 | — | — | jsx-a11y | — | — | Prettier |
| [mdn/content](https://github.com/mdn/content/tree/4c2dd661f375a02207fb78c49b876193224b400b) | docs-site | 11,207 | 2026-12-12 | — | — | — | — | — | Prettier |
| [withastro/starlight](https://github.com/withastro/starlight/tree/36d2f081b89747570f5c5078c424df5a1cca3474) | docs-site | 9,741 | 2026-12-11 | — | — | — | axe | — | Prettier |
| [whatwg/html](https://github.com/whatwg/html/tree/c83bae6561ee39f0b79b00e23a32addda87de4c3) | docs-site | 9,479 | 2026-12-13 | — | — | — | — | — | — |
| [nodejs/nodejs.org](https://github.com/nodejs/nodejs.org/tree/da8cd5e22e45af3bba996282969f100b8ba52ebd) | docs-site | 6,885 | 2026-12-12 | — | stylelint (CI) [`stylelint-config-standard`] | — | Storybook a11y, LHCI (CI) | — | Prettier |
| [kubernetes/website](https://github.com/kubernetes/website/tree/9ae9a382993e4ff3809b32d7882189455fd7ec24) | docs-site | 5,458 | 2026-12-13 | — | — | — | — | — | — |
| [vuejs/docs](https://github.com/vuejs/docs/tree/f66b5825d64a722ea6abc6eaae9974aa09c0c109) | docs-site | 3,245 | 2026-12-08 | — | — | — | — | — | — |
| [withastro/docs](https://github.com/withastro/docs/tree/8e54a23f42482d9196dd178047cf1ef15c18e277) | docs-site | 1,713 | 2026-12-13 | — | — | — | — | — | Prettier |
| [GoogleChrome/developer.chrome.com (archived)](https://github.com/GoogleChrome/developer.chrome.com/tree/51dd7dd5d510ed85d86f5a91cb8fde50b62351c7) | docs-site | 1,689 | 2024-03-14 | — | stylelint (CI) [`stylelint-config-sass-guidelines`] | — | LHCI (CI) | — | — |
| [python/pythondotorg](https://github.com/python/pythondotorg/tree/37af3d4aa1ee30bf6ef5a86d6719d99a67147325) | docs-site | 1,676 | 2026-12-13 | — | — | — | — | — | — |
| [w3c/wcag](https://github.com/w3c/wcag/tree/1c963c2e30c429e04071ce0d4d564f2382642d29) | docs-site | 1,545 | 2026-12-13 | — | — | — | — | — | Prettier |
| [w3c/aria-practices](https://github.com/w3c/aria-practices/tree/58ad8278dcda846ba4c47781a0886cab6392ddad) | docs-site | 1,372 | 2026-12-10 | vnu (CI), htmlhint (CI) | stylelint (CI) [`stylelint-config-standard`] | — | — | — | Prettier |
| [mozilla/bedrock](https://github.com/mozilla/bedrock/tree/219857ab6ee68cf39e0317bfa5e5413b21ff50ca) | docs-site | 1,341 | 2026-12-12 | — | stylelint (CI) [`stylelint-config-standard-scss`] | — | axe | defaults, IE 8 | Prettier |
| [gohugoio/hugoDocs](https://github.com/gohugoio/hugoDocs/tree/51b2600a7805a91e84a700416fc29d04003c1b5e) | docs-site | 1,164 | 2026-12-13 | — | — | — | — | — | Prettier |
| [speced/respec](https://github.com/speced/respec/tree/2881a312dbc9bce5428455fa104c9516ca7514aa) | docs-site | 810 | 2026-12-13 | html-validate (CI), vnu (CI) | — | — | — | — | Prettier |
| [pydata/pydata-sphinx-theme](https://github.com/pydata/pydata-sphinx-theme/tree/f0220a69278354b33382a7d9e2b1bff07951619c) | docs-site | 787 | 2026-12-08 | djlint (CI) | stylelint (CI) | — | axe, LHCI (CI) | — | Prettier |
| [alphagov/govuk-design-system](https://github.com/alphagov/govuk-design-system/tree/658d4a32cfd1d53e18435d81f87616d95f390976) | docs-site | 699 | 2026-12-11 | html-validate (CI) | stylelint (CI) [`stylelint-config-gds/scss`] | — | axe | supports es6-module, > 0.1% in GB and not dead, last 6… | Prettier |
| [11ty/11ty-website](https://github.com/11ty/11ty-website/tree/1aa9a23133a2ede08112e2077e97ae8513edd84e) | docs-site | 547 | 2026-12-11 | — | — | — | — | — | Prettier |
| [h5bp/html5boilerplate.com](https://github.com/h5bp/html5boilerplate.com/tree/8b6da35f12aebcc554a8c262843f09647bc3cffd) | docs-site | 482 | 2026-12-01 | — | stylelint [`stylelint-config-standard`] | — | — | — | — |
| [rust-lang/www.rust-lang.org](https://github.com/rust-lang/www.rust-lang.org/tree/f285e2deb55d3d8328bce0adfcd77d1e8beba986) | docs-site | 398 | 2026-12-06 | — | stylelint [`stylelint-config-standard`] | — | — | — | — |
| [18F/18f.gsa.gov](https://github.com/18F/18f.gsa.gov/tree/292605ab095af8e70e2087aca63c2319ce892a4c) | docs-site | 338 | 2026-07-04 | html-validate (CI) | — | — | Pa11y (CI) | — | Prettier |
| [sveltejs/svelte.dev](https://github.com/sveltejs/svelte.dev/tree/072dee848c519643a065cd9dc4ce2baf9fd72347) | docs-site | 336 | 2026-12-13 | — | — | — | — | — | Prettier |
| [canonical/ubuntu.com](https://github.com/canonical/ubuntu.com/tree/d46c344e2ced284c56b334d0a9fb693f2da0a55e) | docs-site | 330 | 2026-12-13 | djlint (CI) | stylelint [`stylelint-config-recommended-scss`] | — | axe, Pa11y (CI) | — | Prettier |
| [uswds/uswds-site](https://github.com/uswds/uswds-site/tree/af13d80f071c3d897bee422f51954d9d7d156474) | docs-site | 254 | 2026-11-13 | — | stylelint | — | Pa11y | > 2%, last 2 versions, not dead | Prettier |
| [mdn/fred](https://github.com/mdn/fred/tree/5c610f05fb77bde03baf021f6db10feaf408a394) | docs-site | 241 | 2026-12-11 | — | stylelint (CI) [`stylelint-config-recess-order`, `stylelint-config-recess-order/groups`] | — | — | Chrome > 0 and last 2.5 years, ChromeAndroid > 0 and last… | Prettier |
| [tailwindlabs/tailwindcss.com](https://github.com/tailwindlabs/tailwindcss.com/tree/7f92c2213315c195dae583d68752da4042da3ade) | docs-site | 162 | 2026-09-09 | — | — | — | — | — | Prettier |
| [w3c/wai-website](https://github.com/w3c/wai-website/tree/96339049b93cef75925c7ef117ebaae1c6c192bc) | docs-site | 156 | 2026-12-09 | — | — | — | — | — | — |
| [grafana/grafana](https://github.com/grafana/grafana/tree/bf03b55810bff19ddecbf38e6c0d7f663395cc60) | web-app | 78,528 | 2026-12-13 | — | stylelint [`stylelint-config-sass-guidelines`] | jsx-a11y | axe, Storybook a11y | defaults, not IE 11 | Prettier, oxfmt |
| [mastodon/mastodon](https://github.com/mastodon/mastodon/tree/a86e3ea2f8f4cdaf5c6bb648703fb8b4c7fc8c9d) | web-app | 50,658 | 2026-12-13 | — | stylelint (CI) [`stylelint-config-standard-scss`] | jsx-a11y | Storybook a11y | defaults, > 0.2% and not ios < 15.6, firefox >= 91, ios >=… | oxfmt |
| [discourse/discourse](https://github.com/discourse/discourse/tree/c2c903c12029f391192821f34f46abd0f69d039a) | web-app | 48,191 | 2026-12-13 | — | stylelint (CI) | — | — | — | Prettier |
| [getsentry/sentry](https://github.com/getsentry/sentry/tree/3c207db633af9ae14ad137251f8b79f9b8d902ec) | web-app | 45,990 | 2026-12-13 | — | stylelint (CI) | — | — | last 10 Chrome versions, last 10 Firefox versions, last 4… | oxfmt |
| [chatwoot/chatwoot](https://github.com/chatwoot/chatwoot/tree/f2f360b04947dfc5005644cadec5d7f674633f52) | web-app | 41,394 | 2026-12-13 | — | — | — | — | defaults | Prettier |
| [nextcloud/server](https://github.com/nextcloud/server/tree/905defa66c7f099d2c58a2fbacdaf65b949d9f1b) | web-app | 37,832 | 2026-12-13 | — | stylelint (CI) [`@nextcloud/stylelint-config`] | — | axe | extends @nextcloud/browserslist-config | — |
| [zulip/zulip](https://github.com/zulip/zulip/tree/15c6f9ae3e2fc900b9dafaa03ff5e1010b4952f7) | web-app | 26,443 | 2026-12-13 | vnu | stylelint [`stylelint-config-standard`] | — | — | baseline widely available with downstream, unreleased… | Prettier |
| [gitlabhq/gitlabhq](https://github.com/gitlabhq/gitlabhq/tree/d7b9a6176ab4e279465ba3ee09922cde2b74de47) | web-app | 24,544 | 2026-10-23 | — | stylelint (CI) [`@gitlab/stylelint-config`] | — | axe | baseline widely available on 2026-10-01 | Prettier |
| [forem/forem](https://github.com/forem/forem/tree/678ce8a2907559e85ce6bfe528a87b9bcd72a087) | web-app | 22,846 | 2026-12-13 | erb_lint (CI) | — | jsx-a11y | axe, Storybook a11y | — | Prettier |
| [wagtail/wagtail](https://github.com/wagtail/wagtail/tree/87cb0baa5a3305c18046a4c92c75f18f91b3f139) | web-app | 20,735 | 2026-12-11 | curlylint (CI) | stylelint (CI) [`@wagtail/stylelint-config-wagtail`] | — | axe | Firefox ESR, last 2 Chrome versions, last 2 ChromeAndroid… | Prettier |
| [WordPress/gutenberg](https://github.com/WordPress/gutenberg/tree/39a4e5887adb880d8fe8b64efb3580cbf87aac01) | web-app | 11,804 | 2026-12-13 | — | stylelint (CI) [`@wordpress/stylelint-config/scss-stylistic`] | jsx-a11y | Storybook a11y | extends @wordpress/browserslist-config | Prettier |
| [inventree/InvenTree](https://github.com/inventree/InvenTree/tree/645b35fa2831d2e590b50b906caa77be4ce67971) | web-app | 8,184 | 2026-12-13 | djlint (CI) | Biome (CI) | — | — | — | Biome |
| [internetarchive/openlibrary](https://github.com/internetarchive/openlibrary/tree/6cd5c60eba2ec63bed9020fb69c5493d96aa3b3d) | web-app | 7,023 | 2026-12-13 | djlint (CI) | stylelint (CI) | — | axe | Chrome > 0 and last 3 years, Edge > 0 and last 3 years… | oxfmt |
| [WeblateOrg/weblate](https://github.com/WeblateOrg/weblate/tree/40c0f0f9f134cfa7971272f799662e9040085c8d) | web-app | 6,208 | 2026-12-13 | djlint (CI) | Biome (CI) (css) | — | — | — | Biome |
| [home-assistant/frontend](https://github.com/home-assistant/frontend/tree/0302df6d222575e917fff55844d7f6e7de6a536a) | web-app | 5,864 | 2026-12-13 | @html-eslint | — | lit-a11y | Storybook a11y | unreleased versions, last 2 years, not dead, not QQAndroid… | Prettier |
| [WordPress/wordpress-develop](https://github.com/WordPress/wordpress-develop/tree/c0949da9d24c3c5595033a2fa3b81fae543b7319) | web-app | 3,529 | 2026-12-13 | htmlhint | stylelint (CI) [`@wordpress/stylelint-config`, `@wordpress/stylelint-config/scss`] | — | — | > 1%, last 1 Android versions, last 1 ChromeAndroid… | Prettier |
| [Shopify/dawn](https://github.com/Shopify/dawn/tree/ff017e5e8e628baecea4dd43fc94b6c1116fee3e) | web-app | 3,119 | 2026-12-11 | — | — | — | — | — | — |
| [openstreetmap/openstreetmap-website](https://github.com/openstreetmap/openstreetmap-website/tree/92ae8d656fd7139d029500095b7b78967b7e984b) | web-app | 2,918 | 2026-12-13 | erb_lint (CI) | — | — | — | defaults, not kaios <= 2.5 #… | — |
| [django/djangoproject.com](https://github.com/django/djangoproject.com/tree/cd8cfd393e9307f66def21274e44d588ad199b8c) | web-app | 2,023 | 2026-12-11 | — | — | — | — | — | — |
| [18F/analytics.usa.gov](https://github.com/18F/analytics.usa.gov/tree/edda4d1c271dead60ba1fa1c6a4d988335a9183f) | web-app | 787 | 2026-12-06 | — | stylelint (CI) [`stylelint-config-standard`, `stylelint-config-two-dash-bem`] | jsx-a11y | axe, Pa11y (CI) | — | Prettier |
| [OWASP/Nest](https://github.com/OWASP/Nest/tree/71fe40873e879c8629141a3a5692adda6ccbb492) | web-app | 505 | 2026-12-13 | djlint (CI) | — | jsx-a11y | axe, LHCI (CI) | — | Prettier |
| [HHS/simpler-grants-gov](https://github.com/HHS/simpler-grants-gov/tree/3b5b28f008bcd6e37451b24c997d073edd821d11) | web-app | 224 | 2026-12-13 | — | — | — | axe, Pa11y (CI) | — | Prettier |
| [bigskysoftware/htmx](https://github.com/bigskysoftware/htmx/tree/51c3e67bcedc5568b2a968b079888f13aedf4eb7) | htmx | 49,689 | 2026-12-05 | — | — | — | — | — | — |
| [a-h/templ](https://github.com/a-h/templ/tree/9a0eb3c1ff5183003340005fd4d78fb34d465bfe) | htmx | 10,625 | 2026-12-11 | — | — | — | — | >0.5%, not dead, not op_mini all | — |
| [unfoldadmin/django-unfold](https://github.com/unfoldadmin/django-unfold/tree/af12ce8996a71850b8ba7acc24af794f95480605) | htmx | 3,787 | 2026-12-12 | — | — | — | — | — | — |
| [bigskysoftware/_hyperscript](https://github.com/bigskysoftware/_hyperscript/tree/3e98d5e7cb6e2bc92db03f0f3d6a767850d3095c) | htmx | 3,784 | 2026-12-08 | — | — | — | — | — | — |
| [mikestefanello/pagoda](https://github.com/mikestefanello/pagoda/tree/b409a09614ff08b63caa6abb65a3f0d40dd5ea78) | htmx | 2,966 | 2026-10-30 | — | — | — | — | — | — |
| [rafalp/Misago](https://github.com/rafalp/Misago/tree/48e1a50044fadadfe64bafbb86492922cb7b968f) | htmx | 2,780 | 2026-12-12 | — | — | — | — | — | Prettier |
| [brightbeanxyz/brightbean-studio](https://github.com/brightbeanxyz/brightbean-studio/tree/14b92fc18549de47d42e62054215b38b4d994449) | htmx | 2,722 | 2026-11-17 | — | — | — | — | — | — |
| [adamchainz/django-htmx](https://github.com/adamchainz/django-htmx/tree/393546a27b4c017769439484c362ac1498adbb95) | htmx | 2,018 | 2026-12-09 | — | — | — | — | — | — |
| [SonicJs-Org/sonicjs](https://github.com/SonicJs-Org/sonicjs/tree/5832fd8bf074ad1bdc4aafdd60620e3f2fad7bfd) | htmx | 1,830 | 2026-12-13 | — | — | — | — | defaults, not ie <= 11 | Prettier |
| [horilla/horilla-hr](https://github.com/horilla/horilla-hr/tree/df40aa19035f2ced2b136be5d32ce0526496f0d7) | htmx | 1,555 | 2026-12-11 | — | — | — | — | — | — |
| [gowebly/gowebly](https://github.com/gowebly/gowebly/tree/08d7f8dc1c260eb8f0679b8e90e9fc9512f72380) | htmx | 1,232 | 2026-04-18 | — | — | — | — | — | — |
| [Zen-Labs-Corp/hatamoto](https://github.com/Zen-Labs-Corp/hatamoto/tree/a3a96a7eedef52781a950ac9425ce3d5e8bc7cd0) | htmx | 1,140 | 2026-12-13 | — | — | — | — | — | — |
| [brettkromkamp/contextualise](https://github.com/brettkromkamp/contextualise/tree/79128cc0a9e58739f3985747fb812c5cf918f682) | htmx | 1,114 | 2026-10-17 | — | — | — | — | — | — |
| [spookylukey/django-htmx-patterns](https://github.com/spookylukey/django-htmx-patterns/tree/63cb7c594f5f9a3cf16788c3005ab939cce34076) | htmx | 1,071 | 2026-01-11 | — | — | — | — | — | — |
| [openrundev/openrun](https://github.com/openrundev/openrun/tree/cac15e718f9fbcd9ef6d59a86ed39c6c4408e453) | htmx | 1,014 | 2026-12-10 | — | — | — | — | — | — |
| [getludic/ludic](https://github.com/getludic/ludic/tree/0b86df060b6f39546133e190069f377527b769b3) | htmx | 898 | 2026-11-26 | — | — | — | — | — | — |
| [usetrmnl/terminus](https://github.com/usetrmnl/terminus/tree/20acc3cf024c941e782d9fbbafb920fa7f927de9) | htmx | 813 | 2026-12-12 | — | — | — | — | — | — |
| [volfpeter/fasthx](https://github.com/volfpeter/fasthx/tree/c63b891f6e7b8b164c4f452e3788eb0ce381656f) | htmx | 734 | 2026-10-22 | — | — | — | — | — | — |
| [wimdeblauwe/htmx-spring-boot](https://github.com/wimdeblauwe/htmx-spring-boot/tree/c725bb708aeb37345f7c43cfde72aa0e0fbe797a) | htmx | 689 | 2026-12-13 | — | — | — | — | — | — |
| [TomDoesTech/GOTTH](https://github.com/TomDoesTech/GOTTH/tree/82f87cd086b12235b5293fb2fef3dcba173f4270) | htmx | 681 | 2026-05-28 | — | — | — | — | — | — |
| [donseba/go-htmx](https://github.com/donseba/go-htmx/tree/296c5bb0ab4799098b8cf63283bc7de6ceb724e2) | htmx | 601 | 2026-12-11 | — | — | — | — | — | — |
| [bscott/subtrackr](https://github.com/bscott/subtrackr/tree/a0a0a89c3072bc59f3bcaeb6a0a5c3f6de06508a) | htmx | 497 | 2026-12-12 | — | — | — | — | — | — |
| [falcopackages/falco-cli](https://github.com/falcopackages/falco-cli/tree/69543f0840ccbc48334710ddece6858c775ac71e) | htmx | 391 | 2026-06-15 | djlint | — | — | — | — | — |
| [CuriousLearner/django-keel](https://github.com/CuriousLearner/django-keel/tree/d36fd046b8f072fd7959541deec294db1a4bf2e3) | htmx | 382 | 2026-12-07 | — | — | — | — | — | — |
| [chasefleming/elem-go](https://github.com/chasefleming/elem-go/tree/2288d1a3da93ca19b83e8c560c206e862841adb7) | htmx | 366 | 2026-10-30 | — | — | — | — | — | — |
| [av1155/houndarr](https://github.com/av1155/houndarr/tree/b537af212efb30d9b2757b4117dd2012fb4f1aa4) | htmx | 319 | 2026-12-13 | — | — | — | — | >0.5%, not dead, not op_mini all | — |
| [haatos/goshipit](https://github.com/haatos/goshipit/tree/01ddd4bf4986f2f54cf3d741c0583746a92826a3) | htmx | 279 | 2026-11-16 | — | — | — | — | — | — |
| [robertwayne/axum-htmx](https://github.com/robertwayne/axum-htmx/tree/70a63fd43ae520a1329fc83f0dec31a8ba382396) | htmx | 271 | 2026-01-20 | — | — | — | — | — | — |
| [cristianadrielbraun/gofer](https://github.com/cristianadrielbraun/gofer/tree/acfc1b6adae16b3f91161d3aeb1e6067f1dc9e45) | htmx | 247 | 2026-12-13 | — | — | — | — | — | — |
| [tschuehly/spring-view-component](https://github.com/tschuehly/spring-view-component/tree/0111745cb47e5c78f19f6ff45f128ca0b3c3f89a) | htmx | 233 | 2026-10-20 | — | — | — | — | — | — |
| [shadcn-ui/ui](https://github.com/shadcn-ui/ui/tree/c666d3cf934de461faf5ebfb24717cf06ab3bbd5) | tailwind | 130,538 | 2026-12-10 | — | eslint-plugin-tailwindcss | — | — | — | Prettier |
| [supabase/supabase](https://github.com/supabase/supabase/tree/342e6e2af614f4b43a7347bd36d7195706cb86ef) | tailwind | 115,936 | 2026-12-13 | — | — | jsx-a11y | axe | — | oxfmt |
| [tailwindlabs/tailwindcss](https://github.com/tailwindlabs/tailwindcss/tree/4a74dde2ee972de7f58548ac6f8b626ffc19f002) | tailwind | 99,155 | 2026-12-09 | — | — | — | — | — | Prettier |
| [coollabsio/coolify](https://github.com/coollabsio/coolify/tree/3d00c4a8e9f1c7c64412f47bf504544a97a142d8) | tailwind | 68,271 | 2026-12-12 | — | — | — | — | — | — |
| [calcom/cal.diy](https://github.com/calcom/cal.diy/tree/ae027bb70e694e2d2c44569f398d6cbcee0389b1) | tailwind | 50,801 | 2026-11-13 | — | Biome (CI) (css) | — | — | — | Biome |
| [fastapi/full-stack-fastapi-template](https://github.com/fastapi/full-stack-fastapi-template/tree/a79cf1cd4c4b3884b24a9361844726736ae423fb) | tailwind | 46,467 | 2026-12-09 | — | Biome (CI) (css) | — | — | — | Biome |
| [saadeghi/daisyui](https://github.com/saadeghi/daisyui/tree/6b542047b900ec4c5a864c8397afc7486883b8be) | tailwind | 43,195 | 2026-12-10 | — | — | — | — | — | Prettier |
| [umami-software/umami](https://github.com/umami-software/umami/tree/71b7be542490e6b7b342e4cf6873af592fbc1833) | tailwind | 40,779 | 2026-12-13 | — | Biome (CI) (css) | — | — | — | Biome |
| [filamentphp/filament](https://github.com/filamentphp/filament/tree/3788dfea80902ae42901784cd374e0a800ecd462) | tailwind | 32,711 | 2026-12-13 | — | stylelint (CI) | — | axe | — | Prettier |
| [plausible/analytics](https://github.com/plausible/analytics/tree/9e2c4467f8ca404a6fb510db16949a4aa6e73c3b) | tailwind | 30,096 | 2026-12-11 | — | stylelint (CI) [`stylelint-config-standard`] | jsx-a11y | — | — | Prettier |
| [tailwindlabs/headlessui](https://github.com/tailwindlabs/headlessui/tree/eea57cf46fd6767ed1059012f7073b88eb159fba) | tailwind | 28,863 | 2026-04-13 | — | — | — | — | — | Prettier |
| [dubinc/dub.link](https://github.com/dubinc/dub.link/tree/d491d094ff6d0285916338ce9df27a21690df4e8) | tailwind | 25,300 | 2026-12-12 | — | — | — | — | — | Prettier |
| [magicuidesign/magicui](https://github.com/magicuidesign/magicui/tree/56da040f33c58a697d7c39bff9ea1d5eb50646d3) | tailwind | 24,194 | 2026-12-11 | — | — | — | — | — | Prettier |
| [docusealco/docuseal](https://github.com/docusealco/docuseal/tree/dbed3757ea32785f2e3f7e7dc8d2e49294dfe7b2) | tailwind | 19,332 | 2026-12-07 | erb_lint (CI) | — | — | — | last 5 years | — |
| [fuma-nama/fumadocs](https://github.com/fuma-nama/fumadocs/tree/f9220b8f45c7d8e19a96cdb1a319d65a901b9bb7) | tailwind | 13,828 | 2026-12-13 | — | use-baseline; Biome | — | — | extends browserslist-config-baseline/2024 | Biome, oxfmt |
| [formbricks/formbricks](https://github.com/formbricks/formbricks/tree/e262c28588031150982bfd8cc7c1ae586d5d83a7) | tailwind | 13,377 | 2026-12-13 | — | — | — | axe, Storybook a11y | — | Prettier |
| [roots/sage](https://github.com/roots/sage/tree/225c7991b13038803e447f42497cb4978cc8396d) | tailwind | 13,275 | 2026-12-10 | — | — | — | — | — | — |
| [ixartz/Next-js-Boilerplate](https://github.com/ixartz/Next-js-Boilerplate/tree/67daa8bf7abe0712c246a8425d30e5edc158a066) | tailwind | 13,104 | 2026-12-11 | — | — | — | Storybook a11y | — | oxfmt |
| [markmead/hyperui](https://github.com/markmead/hyperui/tree/01d8d6d95a86c2a854d1cec2818bdfd5890b2380) | tailwind | 12,291 | 2026-12-06 | — | — | — | axe | — | Prettier |
| [huggingface/chat-ui](https://github.com/huggingface/chat-ui/tree/f649f9687663c120baa8563f906a7b8aeb354351) | tailwind | 11,079 | 2026-12-12 | — | — | — | — | — | Prettier |
| [baptisteArno/typebot.io](https://github.com/baptisteArno/typebot.io/tree/545b2dfbd43087a4cf98228150a84a9ef21d2766) | tailwind | 10,733 | 2026-12-10 | — | Biome (css) | — | — | — | Prettier, Biome |
| [pterodactyl/panel](https://github.com/pterodactyl/panel/tree/21303c33a5202a54a65ca01fdd13bbae56174805) | tailwind | 9,638 | 2026-12-09 | — | — | — | — | > 0.5%, last 2 versions, firefox esr, not dead | oxfmt |
| [papermark/papermark](https://github.com/papermark/papermark/tree/ed19717ec02a1ac79aecf5569159aa9d2d869312) | tailwind | 9,533 | 2026-08-28 | — | — | — | — | — | Prettier |
| [themesberg/flowbite](https://github.com/themesberg/flowbite/tree/86ac513fc4a7d11926692f13cad82dc68d4b90b9) | tailwind | 9,415 | 2026-12-05 | — | eslint-plugin-tailwindcss | — | — | — | Prettier |
| [huntabyte/shadcn-svelte](https://github.com/huntabyte/shadcn-svelte/tree/7da90a37d6d55912dac175b6eac988e6830f0136) | tailwind | 9,286 | 2026-11-30 | — | — | — | — | — | oxfmt |
| [vercel/next-forge](https://github.com/vercel/next-forge/tree/f189de79ceef7c1ef69f61f12e272f99b4cdb699) | tailwind | 7,817 | 2026-12-08 | — | Biome | — | — | — | Biome |
| [Blazity/next-enterprise](https://github.com/Blazity/next-enterprise/tree/7ac53a55bd38c089c5ac420707cfa1f263aee5ec) | tailwind | 7,472 | 2026-12-09 | — | — | — | — | — | Prettier |
| [evidence-dev/evidence](https://github.com/evidence-dev/evidence/tree/4c1b2496f3847f4c5ec0b3f424904b6c96cd4b4e) | tailwind | 7,191 | 2026-12-13 | — | — | — | — | — | Prettier |
| [nuxt/ui](https://github.com/nuxt/ui/tree/e60f9a066a297b16790b2682d44feb94decb4dcf) | tailwind | 7,141 | 2026-12-11 | — | eslint-plugin-better-tailwindcss | — | axe | — | Prettier |
| [cookiecutter/cookiecutter-django](https://github.com/cookiecutter/cookiecutter-django/tree/5aeda3c3414c515336c9688b3bde9d374554e42a) | code-search | 13,644 | 2026-12-11 | djlint (CI) | — | — | — | last 2 versions | Prettier |
| [simple-login/app](https://github.com/simple-login/app/tree/b946e9ff7d3c55137b090d3262eb03a344654ac5) | code-search | 7,197 | 2026-12-03 | djlint (CI) | — | — | — | — | — |
| [stisla/stisla](https://github.com/stisla/stisla/tree/1b2d21233eb04fd4da745abefd510ab012f49f5f) | code-search | 3,762 | 2026-10-21 | — | — | — | axe | — | Prettier |
| [Ajaxy/telegram-tt](https://github.com/Ajaxy/telegram-tt/tree/37a8b9bbb9e62ca712076eb5a40799ebfd5405e9) | code-search | 3,673 | 2026-12-11 | — | stylelint [`@stylistic/stylelint-config`, `stylelint-config-clean-order/error`]; use-baseline | — | — | baseline widely available | — |
| [wizarrrr/wizarr](https://github.com/wizarrrr/wizarr/tree/e8138b2cb2a35a5297dc36049bd4aa0c720e68f7) | code-search | 3,303 | 2026-12-13 | djlint (CI) | — | — | — | — | — |
| [yomidevs/yomitan](https://github.com/yomidevs/yomitan/tree/a169a10e0f92094f4845a4730068561b184d3273) | code-search | 2,996 | 2026-12-09 | html-validate | stylelint [`stylelint-config-recommended`] | — | — | — | Prettier |
| [billchurch/webssh2](https://github.com/billchurch/webssh2/tree/65d18dc2cb073223b1089dcca46f9ef38ff9f320) | code-search | 2,786 | 2026-12-10 | html-validate (CI) | eslint-plugin-tailwindcss | — | axe | — | Prettier |
| [flaskbb/flaskbb](https://github.com/flaskbb/flaskbb/tree/e7b220e0a17e66a31a5bc2b88029483c9dabc882) | code-search | 2,663 | 2026-12-11 | djlint (CI) | Biome (CI) | — | — | > 0.25%, not dead | Biome |
| [YosemiteCrew/Yosemite-Crew](https://github.com/YosemiteCrew/Yosemite-Crew/tree/25dc1e06e7df98f74a20102c59ab46b73a45c2f0) | code-search | 2,018 | 2026-12-12 | — | — | — | axe, Storybook a11y, LHCI (CI) | — | Prettier |
| [plfa/plfa.github.io](https://github.com/plfa/plfa.github.io/tree/e5cf3cfc81b95c09e3a648aee5012722ad80f116) | code-search | 1,534 | 2026-11-24 | html-validate (CI) | — | — | — | — | — |
| [igordanchenko/yet-another-react-lightbox](https://github.com/igordanchenko/yet-another-react-lightbox/tree/d13b8a34a08206501f27b30d0d4755c870aeb671) | code-search | 1,342 | 2026-12-13 | — | stylelint (CI) [`stylelint-config-recommended-scss`]; use-baseline | jsx-a11y | — | baseline 2022 with downstream | Prettier |
| [raspibolt/raspibolt](https://github.com/raspibolt/raspibolt/tree/456e7908647db16e7f2feb4796608f49c2b779c3) | code-search | 1,259 | 2026-12-06 | — | — | — | axe, Pa11y (CI), LHCI (CI) | — | Prettier |
| [cot-rs/cot](https://github.com/cot-rs/cot/tree/86c54387da701c7bcc730d7e111cc6eadefc8992) | code-search | 1,133 | 2026-12-07 | djlint (CI) | — | — | — | — | — |
| [jowilf/starlette-admin](https://github.com/jowilf/starlette-admin/tree/6b309b0a5d9a88f21c280e30d6b179125c3fc594) | code-search | 1,072 | 2026-12-07 | djlint (CI) | — | — | — | — | — |
| [carrot2/carrot2](https://github.com/carrot2/carrot2/tree/b3d45f7fbf8f7a4189153fa814f01a3aecfe5b75) | code-search | 864 | 2026-12-03 | html-validate | — | — | — | — | Prettier |
| [soynatan/django-easy-audit](https://github.com/soynatan/django-easy-audit/tree/01fd65ee75493e8fa80dafb36f117cb7e034610f) | code-search | 847 | 2026-11-20 | djlint (CI) | — | — | — | — | — |
| [pytest-dev/pytest-html](https://github.com/pytest-dev/pytest-html/tree/dd163c5408bc76933379aa4b96949a82fdda79c8) | code-search | 779 | 2026-10-26 | djlint (CI) | — | — | — | — | — |
| [mfranzke/loading-attribute-polyfill](https://github.com/mfranzke/loading-attribute-polyfill/tree/4cd2b3daa08fd7144c8a31741fe17f53b11a2a65) | code-search | 623 | 2026-12-05 | html-validate | — | — | — | > 0.1%, IE >= 9 | Prettier |
| [rstudio/bslib](https://github.com/rstudio/bslib/tree/20b165f78ca479ffdcf5314a959dcf6f5e64ab10) | code-search | 568 | 2026-10-20 | — | stylelint | — | — | — | Prettier |
| [thegeeklab/hugo-geekdoc](https://github.com/thegeeklab/hugo-geekdoc/tree/76272bd069fffa4f9f7f284186b73bd2cff1f1d0) | code-search | 545 | 2026-12-07 | html-validate | — | — | LHCI | last 2 version, > 5%, not dead, Firefox ESR | Prettier |
| [keepandroidopen/keepandroidopen.github.io](https://github.com/keepandroidopen/keepandroidopen.github.io/tree/63b102329c8eb8457b2a436b3fb286201c9968c0) | code-search | 504 | 2026-11-24 | html-validate (CI) | — | — | — | — | — |
| [dsmrreader/dsmr-reader](https://github.com/dsmrreader/dsmr-reader/tree/fae4470cdb48f294c39b3acc9098188f8d937de8) | code-search | 501 | 2026-12-13 | djlint (CI) | — | — | — | — | — |
| [stjude/learngenomics.dev](https://github.com/stjude/learngenomics.dev/tree/c2b5be64e942c354b9415f5420073d71fb27767f) | code-search | 496 | 2026-11-12 | — | — | — | axe | >0.5%, not dead, not op_mini all | — |
| [okfde/froide](https://github.com/okfde/froide/tree/76f81b7c304efca89f56c4f7a56a6c2dc727f4e3) | code-search | 413 | 2026-12-13 | djlint (CI) | — | — | axe | — | Prettier |
| [StarCitizenTools/mediawiki-skins-Citizen](https://github.com/StarCitizenTools/mediawiki-skins-Citizen/tree/0156cbc1970900b775e54455c7cb07a3b513be3f) | code-search | 355 | 2026-12-11 | — | stylelint (CI) [`stylelint-config-recess-order`, `stylelint-config-wikimedia/mediawiki`]; use-baseline | — | — | — | oxfmt |
