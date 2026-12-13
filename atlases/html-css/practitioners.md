# Practitioner sources

What standards bodies, companies, design systems and individual practitioners publish about checking HTML, CSS, accessibility and browser support. Snapshot basis and method: [README.md](README.md).

- Pages were read headless on 2026-12-13, as text.
- Dates are the page's own published or updated date. "Undated" means the text read showed none.
- Quotes are verbatim.

## Contents

- [Standards and specifications](#standards-and-specifications)
- [HTML validity](#html-validity)
- [HTMX and templates](#htmx-and-templates)
- [CSS architecture and linting](#css-architecture-and-linting)
- [Accessibility testing](#accessibility-testing)
- [Accessibility measurements of the web](#accessibility-measurements-of-the-web)
- [Baseline and browser support](#baseline-and-browser-support)
- [Performance-related markup and CSS](#performance-related-markup-and-css)
- [Legal context](#legal-context)

## Standards and specifications

- **W3C, "Web Content Accessibility Guidelines (WCAG) 2.2"**, status "W3C Recommendation", 12 December 2024, https://www.w3.org/TR/WCAG22/.
  - Success criterion 4.1.1 Parsing is removed. The note reads: "This criterion was originally adopted to address problems that assistive technology had directly parsing HTML. Assistive technology no longer has any need to directly parse HTML. Consequently, these problems either no longer exist or are addressed by other criteria. This criterion no longer has utility and is removed."
  - The Understanding page for 4.1.1 is dated "Updated 09 March 2026" (https://www.w3.org/WAI/WCAG22/Understanding/parsing.html).
- **W3C WAI, "What's New in WCAG 2.2"**, https://www.w3.org/WAI/standards-guidelines/wcag/new-in-22/: "WCAG 2.2 was published as a “W3C Recommendation” web standard on 5 October 2023."
- **W3C WAI, ARIA Authoring Practices Guide, "Read Me First"**, undated, https://www.w3.org/WAI/ARIA/apg/practices/read-me-first/.
  - The section heading reads "No ARIA is better than Bad ARIA".
  - The section text: "Incorrect ARIA misrepresents visual experiences, with potentially devastating effects on their corresponding non-visual experiences."
- **W3C WAI, "Selecting Web Accessibility Evaluation Tools"**, https://www.w3.org/WAI/test-evaluate/tools/selecting/: "Tools cannot check all accessibility aspects automatically. Human judgement is required. Sometimes evaluation tools can produce false or misleading results. Web accessibility evaluation tools can not *determine* accessibility, they can only *assist* in doing so."
- **W3C WAI, "Accessibility Conformance Testing (ACT) Overview"**, published in February 2026, https://www.w3.org/WAI/standards-guidelines/act/: "The purpose of the Accessibility Conformance Testing (ACT) effort is to establish and document rules for testing the conformance of web content to accessibility standards, such as Web Content Accessibility Guidelines (WCAG). These test rules address automated, semi-automated, and manual testing."
- **WHATWG, HTML Living Standard §1.10.3**, Last Updated 13 December 2026, https://html.spec.whatwg.org/multipage/introduction.html: "Authors are encouraged to make use of conformance checkers (also known as *validators*) to catch common mistakes."

## HTML validity

- **W3C Markup Validation Service, "Why Validate?"**, undated, https://validator.w3.org/docs/why.html.
  - The page has a section "Validation as a debugging tool" and credits the original text to Nick Kew.
  - It reads: "While contemporary Web browsers do an increasingly good job of parsing even the worst HTML “tag soup”, some errors are not always caught gracefully. Very often, different software on different platforms will not handle errors in a similar fashion, making it extremely difficult to apply style or layout consistently."
- **Google, "Google HTML/CSS Style Guide"**, [`google/styleguide` gh-pages `htmlcssguide.md`](https://github.com/google/styleguide/blob/6bd108a865999fd4b3233d4b2879e4832cac0ee9/htmlcssguide.md):
  - L275: "Use valid HTML where possible."
  - L340: "Provide alternative contents for multimedia."
  - L749: "Use valid CSS where possible."
- **html-validate project**, homepage, undated, https://html-validate.org/: "HTML-validate performs all validation locally, no markup leaves your machine".

## HTMX and templates

- **Carson Gross, "Locality of Behaviour (LoB)"**, May 29, 2020, https://htmx.org/essays/locality-of-behaviour/. The essay states the principle as "The behaviour of a unit of code should be as obvious as possible by looking only at that unit of code".
- **htmx documentation**, v2.0.11, [`www/content/docs.md` L99-102](https://github.com/bigskysoftware/htmx/blob/fa978b24e75fb03c137bf2cdae4fef0e711cf8a1/www/content/docs.md#L99-L102): "if you prefer, you can use the [`data-`] prefix when using htmx". The example is `<a data-hx-post="/click">Click Me!</a>`.
- **djLint documentation**, https://djlint.com/docs/ignoring-code/, read 2026-12-13. It documents rule-scoped ignore comments for HTML, Django/Jinja and Go templates; the syntax is in [tools.md](tools.md#template-linters).
- **templ CLI documentation**, https://templ.guide/developer-tools/cli/, read 2026-12-13. The CLI has `generate`, `fmt`, `lsp`, `info` and `version`; `templ fmt -fail` fails when files are not formatted.

## CSS architecture and linting

- **Google HTML/CSS Style Guide** ([same commit](https://github.com/google/styleguide/blob/6bd108a865999fd4b3233d4b2879e4832cac0ee9/htmlcssguide.md)):
  - L892: "Avoid qualifying class names with type selectors."
  - L922: "Avoid ID selectors."
  - L1046: "Avoid using `!important` declarations."
- **Airbnb, "CSS / Sass Styleguide"**, [`airbnb/css` README L79](https://github.com/airbnb/css/blob/c92f95c09909ab42fe65d1442658bb52d088c768/README.md#L79): "Do not use ID selectors." L177 adds: "ID selectors introduce an unnecessarily high level of specificity to your rule declarations, and they are not reusable."
- **Aleks Hudochenkov, "Stylelint: The Style Sheet Linter We've Always Wanted"**, Smashing Magazine, May 25, 2016, https://www.smashingmagazine.com/2016/05/stylelint-the-style-sheet-linter-weve-always-wanted/. An introduction to stylelint.
- **stylelint homepage**, https://stylelint.io/, read 2026-12-13: stylelint "has over **150 built-in rules**". The 18.2.0 source has 153.
- **css-modules project**, README, https://github.com/css-modules/css-modules: "A **CSS Module** is a CSS file where all class names and animation names are scoped locally by default."
- **Adam Wathan, "Tailwind CSS v4.0"**, January 22, 2025, https://tailwindcss.com/blog/tailwindcss-v4. The post describes "CSS-first configuration — a reimagined developer experience where you customize and extend the framework directly in CSS instead of a JavaScript configuration file."
- **Jonathan Reinink, "Automatic Class Sorting with Prettier"**, January 24, 2022, https://tailwindcss.com/blog/automatic-class-sorting-with-prettier: "This plugin scans your templates for class attributes containing Tailwind CSS classes, and then sorts those classes automatically following our recommended class order."
- **Biome, "Biome v2.4—Embedded Snippets, HTML Accessibility, and Better Framework Support"**, Feb 10, 2026, https://biomejs.dev/blog/biome-v2-4/: "Biome 2.4 introduces 15 comprehensive accessibility-focused lint rules for HTML".
- **Biome, "Biome v2"**, Jun 17, 2025, https://biomejs.dev/blog/biome-v2/.
- **Atlassian Design System, `@atlaskit/eslint-plugin-design-system`**, https://atlassian.design/components/eslint-plugin-design-system/, read 2026-12-13. Its rules include `ensure-design-token-usage`. The seed name `atlassian/atlaskit-mk-2` returned no GitHub repository, so Atlassian is not in the repository survey.

## Accessibility testing

### How much automation finds

- **Deque Systems, press release**, March 10, 2021, https://www.deque.com/blog/automated-testing-study-identifies-57-percent-of-digital-accessibility-issues/.
  - Headline claim: "the total of digital accessibility issues identified through its automated technology – 57 percent – is much higher than the widely-accepted belief that automated accessibility testing only provides 20-30 percent of coverage."
  - Data: "over 2,000 audits in various industries, spanning over 13,000 pages (all first-time page assessments) covering nearly 300,000 issues."
  - Dylan Barrell, CTO: "When we shifted the definition of ‘accessibility coverage’ beyond the number of WCAG Success Criteria to total volume of issues, the true impact of automated testing became clear".
- **Mehmet Duran, GDS accessibility blog**, 24 February 2017, https://accessibility.blog.gov.uk/2017/02/24/what-we-found-when-we-tested-tools-on-the-worlds-least-accessible-webpage/. The team built a test page that "contains a total of 143 failures grouped into 19 categories". Then: "We found that a large proportion of the barriers we created weren’t picked up by any of the 10 tools we tested – 29% in fact."
- **Adrian Roselli, "Comparing Manual and Free Automated WCAG Reviews"**, originally posted January 19, 2023, updated September 21, 2026, https://adrianroselli.com/2023/01/comparing-manual-and-free-automated-wcag-reviews.html.
  - "Automated accessibility testing tools cannot test 100% of WCAG".
  - His manual review "found almost seven-and-a-half times (7½×) more issues" than the tool with the next-highest count.
- **Manuel Matuzović, "Building the most inaccessible site possible with a perfect Lighthouse score"**, 31.05.2019, https://www.matuzo.at/blog/building-the-most-inaccessible-site-possible-with-a-perfect-lighthouse-score/: "If Lighthouse tells us that our site is 100% accessible, it doesn’t mean it is. It just means we’ve laid the groundwork for manual testing."
- **Lighthouse documentation, accessibility scoring**, https://developer.chrome.com/docs/lighthouse/accessibility/scoring: "The Lighthouse Accessibility score is a weighted average"; the weights come from "axe user impact assessments"; "Each accessibility audit is pass or fail."
- **axe-core README**, [v4.14.1 L19](https://github.com/dequelabs/axe-core/blob/c3f48c6357ceafa6677492091adbf89a72cad527/README.md#L19): "With axe-core, you can find **on average 57% of WCAG issues automatically**."
- **Accessibility Insights for Web**, https://accessibilityinsights.io/docs/web/overview/: FastPass "automatically checks for compliance with approximately 50 accessibility requirements."

### What companies and design systems run

- **Natalie Stormann (Software Engineer), Slack Engineering, "Automated Accessibility Testing at Slack"**, January 7, 2025, https://slack.engineering/automated-accessibility-testing-at-slack/.
  - "In 2022, we started to supplement Slack’s accessibility strategy by setting up automated accessibility tests for desktop to catch a subset of accessibility violations throughout the development process."
  - Axe inside React Testing Library and Jest was tried and dropped: "With Jest ruled out as a candidate for Axe, we turned to Playwright".
  - Playwright runs it through `@axe-core/playwright`.
- **GitLab, "Automated accessibility testing"** (developer docs), https://docs.gitlab.com/development/fe_guide/accessibility/automated_testing/:
  - "Feature tests - End-to-end accessibility testing using axe-core in feature tests to validate complete user flows and page interactions".
  - "Storybook component tests - Isolated component testing using Storybook test-runner with axe-playwright to ensure individual Vue components meet accessibility standards".
- **GitLab Pajamas design system, accessibility statement**, https://design.gitlab.com/accessibility/a11y: "We aim to conform to level AA of the World Wide Web Consortium (W3C) Web Content Accessibility Guidelines 2.2."
- **GitHub blog, Taarik Ashenafi and Keenan Zhou, "Your alt text passes automated checks. That doesn’t mean it’s any good."**, August 24, 2026, https://blog.github.com/engineering/user-experience/your-alt-text-passes-automated-checks-that-doesnt-mean-its-any-good/. The summary: "We built a plugin for the GitHub Accessibility Scanner to make sure your alt text is actually accessible."
- **GOV.UK Service Manual, "Testing for accessibility"**, published 6 March 2019, last updated 29 October 2024, https://www.gov.uk/service-manual/helping-people-to-use-your-service/testing-for-accessibility.
  - "It’s important to do both types of testing - you’ll miss some issues if you only do automated testing."
  - Automated tools it lists include Axe and WAVE.
- **U.S. Web Design System, accessibility**, https://designsystem.digital.gov/documentation/accessibility/.
  - Section heading: "We test our work. You need to test yours."
  - The text: "to ensure full WCAG compliance, you need to conduct your own research and testing."
- **The A11Y Project, checklist**, https://www.a11yproject.com/checklist/:
  - "Use a `lang` attribute on the `html` element."
  - "Make sure that all `img` elements have an `alt` attribute."
  - "Make sure that decorative images use null `alt` (empty) attribute values."
- **MDN, "HTML: A good basis for accessibility"**, last modified Oct 7, 2026, https://developer.mozilla.org/en-US/docs/Learn_web_development/Core/Accessibility/HTML.

## Accessibility measurements of the web

- **WebAIM, "The WebAIM Million"**, results from February 2026, https://webaim.org/projects/million/.
  - "95.9% of home pages had detected WCAG 2 failures."
  - "56,114,377 distinct accessibility errors were detected—an average of 56.1 errors per page".
  - Share of home pages with each of the six most common failures:

    | Failure | Pages |
    | --- | ---: |
    | Low contrast text | 83.9% |
    | Missing alternative text for images | 53.1% |
    | Missing form input labels | 51% |
    | Empty links | 46.3% |
    | Empty buttons | 30.6% |
    | Missing document language | 13.5% |

  - "96% of all errors detected fall into these six categories".
- **HTTP Archive, Web Almanac 2025, Accessibility chapter**, published Jan 15, 2026, last updated Dec 5, 2026, https://almanac.httparchive.org/en/2025/accessibility.
  - Method: "Google Lighthouse powers our analysis using Deque’s axe-core engine." "The HTTP Archive crawls 17 million sites each month across home and secondary pages using Lighthouse and other tools."
  - "the median Lighthouse Accessibility score improved by 1%, reaching over 85% in 2025."
  - "only 31% of mobile sites currently meet minimum color contrast requirements."
  - "only 19% of mobile sites and 21% of desktop sites restrict scaling".
  - "roughly 86% of sites include a valid `lang` attribute".
  - "67% of sites explicitly removed default focus outlines, up 14% from 2024."
  - "the use of `forced-colors` ... increased by 5% to 19%."
  - "Approximately 98% of sites now include a `<title>` element".

## Baseline and browser support

- **web.dev, "Baseline"**, https://web.dev/baseline: "**Widely available:** 30 months have passed since the newly interoperable date."
- **MDN glossary, "Baseline (compatibility)"**, modified Aug 27, 2026, https://developer.mozilla.org/en-US/docs/Glossary/Baseline/Compatibility: "Features listed as **widely available** have a consistent history of support in each of the Baseline browsers for at least 2.5 years."
- **web-features project page**, https://web-platform-dx.github.io/web-features/: the WebDX Community Group's feature list with Baseline status, published on npm as `web-features`.
- **web.dev, "Use Baseline with Browserslist"**, published May 7, 2025, last updated September 17, 2025, https://web.dev/articles/use-baseline-with-browserslist: "**Baseline Widely available** includes all web features that were fully supported by the Baseline core browser set 30 or more months in the past."
- **web.dev, "ESLint Baseline integration"**, published March 12, 2025, last updated March 26, 2025, https://web.dev/blog/eslint-baseline-integration: "As of 0.6.0 release of ESLint The `require-baseline` rule name has changed to `use-baseline`."
- **GOV.UK Frontend, "Browser support"**, https://frontend.design-system.service.gov.uk/browser-support/: "From GOV.UK Frontend v5.0.0 onwards, Internet Explorer 11 will no longer run GOV.UK Frontend JavaScript and support is completely removed for Internet Explorer 8 to 10. Our CSS are still compatible with Internet Explorer 11."
- **GitLab, `.browserslistrc`**, [L10-12](https://github.com/gitlabhq/gitlabhq/blob/d7b9a6176ab4e279465ba3ee09922cde2b74de47/.browserslistrc#L10-L12): "Without a date, the set is computed from the day of the build, so the same commit compiles to different assets on different days."

## Performance-related markup and CSS

- **Addy Osmani and co-authors, web.dev, "Optimize Cumulative Layout Shift"**, published May 5, 2020, last updated Feb 7, 2025, https://web.dev/articles/optimize-cls: "Always include `width` and `height` size attributes on your images and video elements. Alternatively, reserve the required space with CSS `aspect-ratio` or similar."
- **Katie Hempenius and Barry Pollard, web.dev, "Best practices for fonts"**, https://web.dev/articles/font-best-practices. The page's examples use `font-display: swap`, and it notes: "The practice of font swapping has the potential to cause layout shifts and impact Cumulative Layout Shift (CLS)."
- **Chrome for Developers, Lighthouse `font-display` audit**, https://developer.chrome.com/docs/lighthouse/performance/font-display/. The page says: "This audit has moved into the Font display insight as of Lighthouse 13."
- **MDN, `prefers-reduced-motion`**, last modified Dec 10, 2026, https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/At-rules/@media/prefers-reduced-motion: "Such animations can trigger discomfort for those with vestibular motion disorders. Animations such as scaling or panning large objects can be vestibular motion triggers."
- **MDN, "CSS logical properties and values"**, last modified Nov 18, 2025, https://developer.mozilla.org/en-US/docs/Web/CSS/Guides/Logical_properties_and_values.

## Legal context

- **U.S. Department of Justice, ADA Title II web rule fact sheet**, https://www.ada.gov/resources/2024-03-08-web-rule/.
  - "The Web Content Accessibility Guidelines (WCAG) Version 2.1, Level AA is the technical standard for state and local governments’ web content and mobile apps."
  - "On April 20, 2026, the Federal Register published the Department’s Interim Final Rule (IFR) extending the compliance date for State and local government entities with a total population of 50,000 or more to April 26, 2027."
- **European Commission, European Accessibility Act page**, https://commission.europa.eu/strategy-and-policy/policies/justice-and-fundamental-rights/disability/union-equality-strategy-rights-persons-disabilities-2021-2030/european-accessibility-act_en. The text read on 2026-12-13 gave no technical standard or test method to quote.
