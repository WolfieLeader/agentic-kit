# HTML and CSS checks atlas

How public projects and companies lint, validate, format and test HTML (including htmx and server-side templates), CSS (plain CSS, CSS modules, Tailwind CSS v4), accessibility, and browser compatibility. It covers the tools, their rules and suppression controls, what 193 public repositories run, and what standards bodies and practitioners publish.

## Snapshot

- Date: 2026-12-13, for repository default branches, npm and PyPI versions, star counts and the practitioner pages.
- Weekly npm downloads are for 2026-12-06 to 2026-12-12.
- Reference versions:
  - HTML: html-validate 11.29.0, vnu 26.12.12, markuplint 5.9.0.
  - CSS and formatting: stylelint 18.2.0, Biome 2.6.11, Prettier 3.10.2, oxlint 1.97.0.
  - Accessibility: axe-core 4.14.1, Lighthouse 13.8.0, Lighthouse CI 0.17.0.
  - Compatibility: browserslist 4.29.6, web-features 3.50.0.

## Numbers

| Count | What was counted |
| ---: | --- |
| 193 | Repositories surveyed: 168 seed repositories in six categories, plus 25 from GitHub code search (at least 300 stars, not archived, not forks). |
| 1,018 | Distinct repositories returned by the 11 code searches that succeeded. |
| 44 | Surveyed repositories with an HTML or template linter (23%). 31 match one in CI text. |
| 68 | Surveyed repositories with stylelint (35%); 44 match it in CI text. 81 have any CSS linter (stylelint, Biome or `@eslint/css`). |
| 76 | Surveyed repositories with an accessibility test tool (39%): axe in any wrapper 56, Storybook a11y 33, Lighthouse CI 10, Pa11y 8, IBM checker 1. |
| 69 | Surveyed repositories with a browserslist target (36%). 8 have a Baseline target. |
| 110 | Surveyed repositories with Prettier (57%). oxfmt 15, Biome 14. |
| 486 | Rule-off entries in 118 lint config files from 86 repositories; 76 carry a stated reason. |
| 101 | html-validate rules. stylelint has 153, axe-core 105, Biome 141 HTML and 53 CSS, djLint 65, HTMLHint 44, markuplint 115. |
| 1,242 | Features in web-features 3.50.0: 661 Baseline widely available, 129 newly available, 452 not Baseline. |
| 56.1 | Detected errors per home page in the WebAIM Million 2026; 95.9% of home pages had detected WCAG 2 failures. |

## Files

| File | Contents |
| --- | --- |
| [tools.md](tools.md) | Every tool: version, license, distribution, rule count, output formats, suppression syntax and refusal switches. Includes full rule lists and a table of findings that several tools share. |
| [repos.md](repos.md) | The 193 repositories: detection method, rates by category, disabled rules with quoted reasons, Lighthouse CI and Pa11y settings, browser targets, and a row per repository. |
| [practitioners.md](practitioners.md) | Standards bodies, company engineering blogs, design-system docs, measurements and practitioner posts, with dates and verbatim quotes. |
| [recurring-checks.md](recurring-checks.md) | Checks that recur across sources and repositories, and who states or runs each one. |

## Method

- Tool facts were read from source at a pinned release tag or commit, linked in [tools.md](tools.md):
  - rule indexes, preset files, CLI docs and READMEs;
  - npm registry metadata (`latest` dist-tag, publish time, `dist.attestations`);
  - the npm downloads API, and PyPI JSON for Python tools.
- Rule counts are counts of entries in a rule index, rule files or rule directories at that commit. Each count says which.
- Repositories were read through the GitHub GraphQL and REST APIs and as raw files at the default-branch commit, which every link pins. Detection rules are in [repos.md](repos.md#detection).
- Practitioner pages were fetched headless as text on 2026-12-13. Quotes are verbatim. Dates are the pages' own.
- Nothing was installed or executed. The `web-features` tarball was unpacked and its `data.json` parsed as data.

## Coverage limits

- Only GitHub repositories were surveyed; GitLab-hosted and private code is invisible. html-validate itself lives on GitLab and was read there.
- Three seed names returned no repository, among them `atlassian/atlaskit-mk-2`, so Atlassian's design system is absent from the survey.
- The seed was chosen by hand, and the code-search additions favour repositories that already use a checker. Rates are given for all 193 and for the 168 seed repositories separately.
- CI detection is a text match on workflows, npm scripts reached from them (up to 3 levels), Makefiles and hook configs. It is a lower bound.
- Tools that run inside another tool (axe, Storybook a11y, jsx-a11y, Tailwind plugins) are counted as declared, not as run in CI.
- stylelint configuration inside a `package.json` `stylelint` key was not parsed; 64 repositories had a stylelint config file that was.
- The `gitlabhq/gitlabhq` file tree was truncated by the API.
- Two code searches failed with HTTP 403 and were not retried: `htmx.org path:package.json stylelint` and `"lighthouse:recommended" --filename lighthouserc.js`.
- Practitioner coverage is pages read on the snapshot date. Reddit, Hacker News, Lobsters and conference talks are not covered.
- Each file lists what it could not verify.
