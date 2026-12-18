# UI and UX atlas

Mobile-first interface guidelines, cross-platform design conflicts, interface writing, right-to-left (RTL) localization mechanics, mobile browser quirks, and UI/motion libraries. Complements [html-css](../html-css/README.md), which covers HTML/CSS linters, validators, and Tailwind CSS v4 tooling.

## Snapshot

- Date: 2026-12-18 for repository metadata and atlas compilation.
- Primary guideline readings and browser/device measurements carry the exact date each source was inspected (2026-11-18 to 2026-12-07).

## Numbers

| Count | What was counted |
| ---: | --- |
| 3 | Official mobile design systems compared side by side: Apple Human Interface Guidelines (11 pages), Samsung One UI (14 pages), and Material 3 Expressive (5 pages; [platform-guidelines.md](platform-guidelines.md)). |
| 7 | Explicit cross-platform guideline conflicts documented between Apple HIG, Samsung One UI, and Material 3 ([platform-guidelines.md](platform-guidelines.md#cross-platform-conflicts)). |
| 2 | Official Apple interface-writing WWDC sessions indexed (WWDC25 404 and WWDC22 10037) alongside Apple HIG Right to Left ([ux-writing-and-rtl.md](ux-writing-and-rtl.md)). |
| 4 | Mobile web platform quirk areas documented with MDN Browser Compat Data, WebKit/Chrome docs, and real-device observations: virtual keyboards, web haptics, forced dark mode, and modern CSS/Web API support ([mobile-browser-quirks.md](mobile-browser-quirks.md)). |
| 3 | Motion-engine and rolling-number implementations inspected in source (`@kitlangton/rolling-number`, `distortion-waves`, `liquid-glass`) alongside 3 motion rule/timing tables and 14 open-source animation repos ([ui-libraries-and-motion.md](ui-libraries-and-motion.md)). |

## Files

| File | Contents |
| --- | --- |
| [platform-guidelines.md](platform-guidelines.md) | Verbatim rules and metrics from Apple HIG, Samsung One UI, and Material 3 Expressive, plus a cross-platform conflict table. |
| [ux-writing-and-rtl.md](ux-writing-and-rtl.md) | Interface copy principles (WWDC25 404, WWDC22 10037), error/dialog/empty-state anatomy, RTL mirroring rules, and Hebrew UI copy mechanics. |
| [mobile-browser-quirks.md](mobile-browser-quirks.md) | Virtual keyboard avoidance (`interactive-widget`, `VisualViewport`), web haptics limits on iOS vs. Android, forced dark mode (`color-scheme` across Samsung Internet, Chrome Android, and Android WebView), and mobile browser support facts. |
| [ui-libraries-and-motion.md](ui-libraries-and-motion.md) | Rolling-number and WebGL transition engine mechanics, motion timing tables and static checks, UI component libraries, 14 animation repos, and interaction reference MCPs (`60fps.design`). |
| [practitioners.md](practitioners.md) | Public design-engineering skill and guideline repositories with live 2026-12-18 GitHub metadata. |

## Method

- Apple HIG rules were read from Apple's official DocC JSON endpoints (`developer.apple.com/tutorials/data/design/human-interface-guidelines/<page>.json`) on 2026-11-19 and rechecked 2026-11-22.
- Samsung One UI, Material 3 Expressive, WWDC transcripts, MDN Browser Compat Data (`mdn/browser-compat-data`), Chrome developer docs, and Android developer docs were read directly on the dates recorded in each file.
- Real-device forced-dark measurements come from an Android 13 / Samsung Internet 31.0.0.81 device test run on 2026-12-06 and 2026-12-07.

## Coverage limits

- Samsung One UI documentation pages at `developer.samsung.com/one-ui` carry no publication dates or version stamps.
- WebKit and Samsung Internet behavior changes across OS/browser updates; `interactive-widget` support in Safari iOS 27.3 was recorded from the 27.3 beta release notes (2026-11-18).
- Desktop-only enterprise UI systems (Fluent, Carbon, Polaris) are outside this snapshot's scope.
