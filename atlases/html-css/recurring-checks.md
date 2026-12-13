# Recurring checks

Checks and practices that recur across the sources and the surveyed repositories, with who states or runs each one.

- Sources are in [practitioners.md](practitioners.md) and [tools.md](tools.md).
- Repository counts come from [repos.md](repos.md); n=193 unless a smaller group is named.

## Markup

1. **Valid HTML.** The WHATWG spec encourages "conformance checkers (also known as *validators*)". Google's style guide says "Use valid HTML where possible." WCAG 2.2 removed 4.1.1 Parsing, so validity is no longer a WCAG success criterion. Validators differ:
   - vnu reports with no rule IDs; its filters match message text.
   - html-validate, HTMLHint and markuplint have per-rule IDs and config.
   - Who: WHATWG, W3C Markup Validation Service, Google HTML/CSS Style Guide.
   - Who runs it: html-validate 14 repos (7 in CI; GOV.UK Design System, GOV.UK Frontend, NHS.UK frontend, Bootstrap, ReSpec, 18F); vnu 5 (W3C ARIA Practices, ReSpec, Orange Boosted, Salesforce, Zulip); HTMLHint 2; markuplint 1 (Japan Digital Agency example components).
2. **Image alt text.** Present on every rule list that targets markup. A missing `alt` is the second most common failure in the WebAIM Million (53.1% of home pages).
   - A rule checks that `alt` exists; it does not judge the text. The GitHub blog post title says so: "Your alt text passes automated checks. That doesn’t mean it’s any good."
   - Who: The A11Y Project checklist, WebAIM, GitHub (Accessibility Scanner plugin).
   - Rules: axe `image-alt`, html-validate `wcag/h37`, HTMLHint `alt-require`, Biome `useAltText`, jsx-a11y and oxlint `alt-text`, `@html-eslint` `require-img-alt`, djLint `H013`.
3. **Heading order.** No skipped levels, headings not empty, one `h1`. The Web Almanac 2025 reports heading-hierarchy scores "improved by almost 2% in 2025".
   - In html-validate, `heading-level` is in the `document` preset, not in `recommended`.
   - NHS.UK frontend turns it off for its review app: "Allow headings to begin from <h2> etc rather than <h1>".
   - Who: Web Almanac (Lighthouse `heading-order`), NHS.UK frontend.
   - Rules: axe `heading-order`, `empty-heading`, `page-has-heading-one`; html-validate `heading-level`, `empty-heading`; `@html-eslint` `no-skip-heading-levels`; HTMLHint `h1-require`.
4. **Landmark regions.** Content inside landmarks, one `main`, unique landmark labels.
   - NHS.UK frontend turns `unique-landmark` off: "Allow for duplicate landmarks in component example listings".
   - GOV.UK Design System turns off html-validate `no-redundant-role` to keep explicit roles on landmark regions, citing older versions of IE ([`.htmlvalidate.js` L34](https://github.com/alphagov/govuk-design-system/blob/658d4a32cfd1d53e18435d81f87616d95f390976/.htmlvalidate.js#L34)).
   - Rules: axe `region`, `landmark-one-main`; html-validate `unique-landmark`, `no-multiple-main`; HTMLHint `main-require`.
5. **Form labels.** Missing form input labels are on 51% of home pages in the WebAIM Million.
   - html-validate's `input-missing-label` is only in the `document` preset.
   - djLint `H042` checks that a label's `for` matches an element `id` in the same file.
   - Who: WebAIM.
   - Rules: axe `label`, Biome `noLabelWithoutControl` and nursery `useControlLabel`, jsx-a11y `label-has-associated-control`, `@html-eslint` `require-input-label`, HTMLHint `input-requires-label`.
6. **Duplicate IDs.** `id-unique` is one of HTMLHint's 10 default rules. axe 4.14.1 marks `duplicate-id` and `duplicate-id-active` deprecated, which follows the WCAG 2.2 removal of 4.1.1; `duplicate-id-aria` stays.
   - Rules: html-validate `no-dup-id`, `@html-eslint` `no-duplicate-id`, djLint `H053`.
7. **Document language.** Missing on 13.5% of home pages (WebAIM). About 86% of sites include a valid `lang` (Web Almanac 2025).
   - Who: The A11Y Project ("Use a `lang` attribute on the `html` element.").
   - Rules: axe `html-has-lang`, `html-lang-valid`; HTMLHint `html-lang-require`; Biome `useHtmlLang`; djLint `H005`, `H055`.
8. **Document title.** About 98% of sites include `<title>` (Web Almanac 2025). `title-require` is one of HTMLHint's 10 default rules.
   - GOV.UK Design System turns html-validate `long-title` off because they "append "- GOV.UK Design System" to all" titles. NHS.UK frontend does the same for "- NHS.UK frontend".
   - Rules: axe `document-title`, djLint `H016`, `@html-eslint` `require-title`.
9. **Color contrast.** The most common failure in the WebAIM Million (83.9% of home pages). The Web Almanac 2025 found "only 31% of mobile sites currently meet minimum color contrast requirements."
   - Checking contrast needs rendered styles. axe `color-contrast` (`wcag2aa`) needs a real browser; jest-axe states "Color contrast checks do not work in JSDOM so are turned off in jest-axe."
   - No markup or CSS linter in [tools.md](tools.md) has a contrast rule.
   - Who: WebAIM, Web Almanac, axe, jest-axe.
10. **Zoom not blocked.** The Web Almanac 2025: "only 19% of mobile sites and 21% of desktop sites restrict scaling".
    - Rules: axe `meta-viewport`, Biome nursery `noNonScalableViewport`, `@html-eslint` `no-non-scalable-viewport`, djLint `H049`.
11. **Valid ARIA, and native elements over ARIA.** The APG's first principle is headed "No ARIA is better than Bad ARIA".
    - GOV.UK Design System and GOV.UK Frontend turn off html-validate `prefer-native-element`. Their stated use: links styled as buttons and `role="region"`.
    - Rules: axe `aria-*` (wcag2a); html-validate `aria-allowed-attr`, `no-abstract-role`, `prefer-native-element`, `no-redundant-role`; Biome `useValidAriaRole`, `useValidAriaProps`, `useSemanticElements`; jsx-a11y and oxlint `aria-role`, `aria-props`, `prefer-tag-over-role`; djLint `H048`, `H051`.
12. **No positive `tabindex`.** The Web Almanac 2025 reports positive `tabindex` use as "stable, generally low".
    - Rules: axe `tabindex`, Biome `noPositiveTabindex`, jsx-a11y `tabindex-no-positive`, `@html-eslint` `no-positive-tabindex`, djLint `H046`.
13. **No inline `style` attributes.** html-validate `no-inline-style` is the html-validate rule most often turned off in the survey (5 repositories). GOV.UK Frontend and GOV.UK Design System give the reason "Allow inline styles for testing purposes".
    - Rules: HTMLHint `inline-style-disabled`, Biome `noInlineStyles` (not in Biome's `recommended` set), `@html-eslint` `no-inline-styles`, djLint `H021` (on by default).

## Accessibility testing practice

14. **Automated testing plus manual testing.** Every source that measures automated coverage reports a gap.
    - Deque: 57% of issues by volume.
    - GDS 2017: 29% of planted barriers found by none of 10 tools.
    - Adrian Roselli 2023: manual review found 7½× more issues.
    - Lighthouse: its category text says automatic detection "does not guarantee the accessibility of your web app".
    - Who states it: W3C WAI ("Human judgement is required"), GOV.UK Service Manual ("you’ll miss some issues if you only do automated testing"), USWDS ("We test our work. You need to test yours."), Manuel Matuzović, Adrian Roselli, Deque, GDS.
15. **axe inside end-to-end or component tests.** 56 of 193 repositories declare axe in some wrapper; in design systems it is 29 of 48. `@axe-core/playwright` has 30,749,202 weekly downloads.
    - Slack runs it through Playwright after ruling out Jest and React Testing Library.
    - GitLab runs it in feature tests, and in Storybook test-runner with `axe-playwright`.
    - Who: Slack, GitLab, and 56 surveyed repositories, including adobe/react-spectrum, mui/material-ui and chakra-ui/chakra-ui.
16. **Per-story accessibility checks in Storybook.** `@storybook/addon-a11y` is declared in 33 repositories. Its `parameters.a11y.test: 'error'` setting fails the test in CI.
17. **A Lighthouse accessibility score gate.** 10 repositories declare Lighthouse CI; 9 match in CI.
    - Thresholds on `categories:accessibility`: ONS design system and CFPB design system assert error at minScore 1; Node.js website warn at 0.9; PyData Sphinx Theme error at 0.8; OWASP Nest warn at 0.9.
    - The Web Almanac 2025 cautions with Goodhart's Law: "A perfect score doesn’t guarantee full accessibility."
18. **Pa11y over a URL list or sitemap.** 8 repositories, 7 in CI.
    - 18F (`htmlcs` runner, WCAG2AA), the USWDS site (`axe` runner, WCAG2AA), RaspiBolt (`axe`).
    - Pa11y's default runner is HTML_CodeSniffer, whose last push was 2024-01-07.
19. **Accessibility lint rules on component code.** `eslint-plugin-jsx-a11y` is declared in 28 repositories, 16 of them design systems. Native ports: oxlint `jsx_a11y` (36 rules) and Biome's HTML a11y group (37 rules).
    - `eslint-plugin-jsx-a11y` 6.10.2 dates from 2024-10-26; an `eslint-community` fork is at 0.2.1.

## CSS

20. **No `!important`.** Google style guide: "Avoid using `!important` declarations." `@eslint/css` has `no-important` in its `recommended` config; stylelint's shared configs do not enable `declaration-no-important`.
    - In the survey, 8 repositories turn `declaration-no-important` on and 4 turn it off. GOV.UK Design System turns it off for Markdown examples.
    - ant-design, Weblate and umami turn Biome `noImportantStyles` off.
21. **No ID selectors.** Google ("Avoid ID selectors.") and Airbnb ("Do not use ID selectors.").
    - `stylelint-config-standard` enforces kebab-case IDs through `selector-id-pattern` but does not ban them.
    - `selector-max-id: 0` is set in 4 repositories: canonical/vanilla-framework, nl-design-system/utrecht, pinterest/gestalt, squidfunk/mkdocs-material.
    - `selector-id-pattern` is off in 8 and `selector-max-id` in 7.
22. **Class naming pattern.** `stylelint-config-standard` requires kebab-case class names.
    - It is the second most often disabled stylelint rule in the survey (20 repositories).
    - Wagtail: "Ignore rule until all existing classes can be updated to use BEM." PyData Sphinx Theme: "disable enforce kebab case".
23. **Specificity order.** `no-descending-specificity` is in `stylelint-config-recommended`, and it is the most often disabled stylelint rule in the survey (26 repositories).
    - Wagtail: "Would be valuable for strict BEM components but is too hard to enforce with legacy code."
    - Elastic EUI: "Disable various opinionated extended stylelint rules that EUI has not previously enforced".
24. **Declaration order.** `stylelint-order` is the most often extended stylelint package (16 repositories). `order/properties-order` is set in 10; `stylelint-config-recess-order` in 3.
25. **Vendor prefixes left to a build step.** `stylelint-config-standard` forbids vendor prefixes in properties, values, selectors, at-rules and media features. `property-no-vendor-prefix` is off in 11 repositories.
    - PyData: "these fixers assume use of `autoprefixer`". Zulip, for email CSS: "We don't run autoprefixer on email CSS".
26. **Logical properties.** Rules for logical properties:
    - stylelint 18 core rules `property-layout-mappings`, `unit-layout-mappings` and `value-keyword-layout-mappings` (in neither shared config);
    - Biome nursery `useLogicalProperties`;
    - `@eslint/css` `prefer-logical-properties` (not in `recommended`);
    - `eslint-plugin-better-tailwindcss` `enforce-logical-properties`.

    Three surveyed repositories enforce them through a stylelint plugin: adobe/spectrum-css, Esri/calcite-design-system, nl-design-system/utrecht.
27. **`prefers-reduced-motion`.** MDN describes the trigger: "Animations such as scaling or panning large objects can be vestibular motion triggers." The Web Almanac 2025 reports little change in adoption of the query.
    - None of the rule lists in [tools.md](tools.md) has a rule that requires the query.
    - `stylelint-high-performance-animation` (3 repositories) checks which properties are animated, not motion preference.

## Browser compatibility

28. **A declared browser target.** 69 of 193 repositories set a browserslist target; among design systems, 34 of 48.
    - Common patterns: `last N versions` 43, `not dead` 24, usage share 23, `defaults` 10.
    - 10 extend a shared company config: WordPress, eBay, Guardian, Kiwi.com, Nextcloud, GitHub, Wikimedia.
29. **A Baseline target.** 8 repositories: 7 through a browserslist `baseline` query (adobe/react-spectrum, facebook/docusaurus, fuma-nama/fumadocs, gitlabhq/gitlabhq, zulip/zulip, Ajaxy/telegram-tt, igordanchenko/yet-another-react-lightbox), 1 through `stylelint-plugin-use-baseline` (StarCitizenTools/mediawiki-skins-Citizen).
    - GitLab pins the date and moves it monthly, because "Without a date, the set is computed from the day of the build".
    - Lint rules on the same data: Biome `useBaseline`, `@eslint/css` `use-baseline` (in `recommended`), `@html-eslint` `use-baseline`, `stylelint-plugin-use-baseline`.
    - Who states the definition: web.dev ("30 months"), MDN ("at least 2.5 years").
30. **Feature-support lint against the target.** `eslint-plugin-compat` in 4 repositories (ant-design, Fluent UI, Workday Canvas Kit, MediaWiki Citizen); doiuse or `stylelint-no-unsupported-browser-features` in 3 (Carbon, eBay Skin, Wikimedia Codex).

## Performance-related markup and CSS

31. **Image `width` and `height` for layout stability.** web.dev: "Always include `width` and `height` size attributes on your images and video elements."
    - Rules: `@html-eslint` `require-explicit-size`; djLint `H006` ("Img tag should have height and width attributes."), off by default.
32. **`font-display`.** web.dev's font guide uses `font-display: swap` and notes that swapping can cause layout shift. Lighthouse 13 folded its `font-display` audit into the Font display insight. No CSS linter rule for it was found in the rule lists in [tools.md](tools.md).

## Formatting

33. **A formatter for HTML and CSS.** Prettier in 110 of 193 repositories (57%), 41 of 48 design systems.
    - oxfmt in 15 and Biome in 14. Both format CSS natively; Biome's HTML formatter is experimental and off by default.
    - Prettier ignore comments exist for HTML elements, attributes and CSS rules.
34. **Tailwind class order.** Tailwind Labs ships the official Prettier plugin (January 24, 2022). `prettier-plugin-tailwindcss` is declared in 21 repositories, including tailwindlabs/headlessui, tailwindlabs/tailwindcss.com, shadcn-ui/ui and saadeghi/daisyui. Alternatives:
    - Biome `useSortedClasses` (enabled by calcom/cal.diy) and nursery `useTailwindSortedClasses`;
    - oxfmt `sortTailwindcss`;
    - `eslint-plugin-better-tailwindcss`.

## Server-rendered templates

35. **Template linting.**
    - djLint: 17 repositories, 16 in CI. 15 have Python as their main language (for example Weblate, Open Library, InvenTree, cookiecutter-django); the others are canonical/ubuntu.com and cot-rs/cot (Rust).
    - erb_lint: 4 Rails projects (Forem, OpenStreetMap, DocuSeal, Primer ViewComponents).
    - curlylint: 1 (Wagtail).
    - Of 30 htmx projects, 1 declares an HTML or template linter and none matches one in CI. None declares stylelint or an accessibility test tool.
    - markuplint is the only tool found with an htmx attribute spec.
