# UI and UX engineering repositories and sources

Public repositories and guidelines covering interface craft, motion, accessibility, layout shift, and frontend quality. Repository metadata queried on 2026-12-18 via the GitHub REST API (rows marked 2026-12-13 carry their pinned-commit readings from [SKILLS.md](../../SKILLS.md)).

## Public repositories

| Repository | Stars (2026-12-18) | License | Focus |
| --- | ---: | --- | --- |
| [anthropics/skills](https://github.com/anthropics/skills) (`frontend-design`) | 209,245 | Apache-2.0 (folder) | Short design-judgment instructions keeping visible focus, reduced motion, and contrast floors. |
| [pbakaus/impeccable](https://github.com/pbakaus/impeccable) | 127,939 | Apache-2.0 | Design vocabulary, critique/audit skills, and a 64-rule UI detector with SARIF output. |
| [addyosmani/agent-skills](https://github.com/addyosmani/agent-skills) | 125,554 | MIT | Production engineering skills including UI, accessibility, and frontend quality checklists. |
| [emilkowalski/skills](https://github.com/emilkowalski/skills) | 66,500 | MIT | Motion curves, duration ranges, spring settings, interruptible UI, layout-shift measurement (`fix-layout-shift`), and mobile-web native feel. |
| [vercel-labs/web-interface-guidelines](https://github.com/vercel-labs/web-interface-guidelines) | 1,419 | MIT | Concrete web interface, form, focus, typography, and interaction rules. |
| [kitlangton/rolling-number](https://github.com/kitlangton/rolling-number) | 143 | MIT | Interruptible, locale-aware rolling numbers (`Intl.NumberFormat`, `BigInt`, React and Solid adapters, zero-dependency DOM core). |

## Additional UI/UX references (verified 2026-12-13)

- [addyosmani/web-quality-skills](https://github.com/addyosmani/web-quality-skills) (MIT, `afa8da9`): Core Web Vitals, performance, SEO, and accessibility skills.
- [shadcn-ui/ui](https://github.com/shadcn-ui/ui) (`skills/shadcn`, MIT, `c666d3c`): Semantic token, spacing (`gap-*`), overlay, and component composition rules.
- [ChromeDevTools/chrome-devtools-mcp](https://github.com/ChromeDevTools/chrome-devtools-mcp) (Apache-2.0): Headless DevTools automation with LCP and accessibility debugging skills.
- [expo/skills](https://github.com/expo/skills) (MIT, `6ec5639`) and [callstackincubator/agent-skills](https://github.com/callstackincubator/agent-skills) (MIT, `59e9d17`): React Native native-UI, routing, animation, and measured performance references.
- [skills-il/localization](https://github.com/skills-il/localization): Hebrew RTL layout, bidi, and localization guidance.

## Primary official standards referenced across this atlas

- Apple Human Interface Guidelines: https://developer.apple.com/design/human-interface-guidelines/
- Apple WWDC UX Writing sessions: WWDC25 404 (https://developer.apple.com/videos/play/wwdc2025/404/) and WWDC22 10037 (https://developer.apple.com/videos/play/wwdc2022/10037/)
- Samsung One UI Design Guidelines: https://developer.samsung.com/one-ui
- Material Design 3 Expressive: https://m3.material.io/blog/building-with-m3-expressive
- MDN Browser Compat Data: https://github.com/mdn/browser-compat-data
- Chrome Developers viewport & dark-mode documentation: https://developer.chrome.com/blog/viewport-resize-behavior and https://developer.chrome.com/blog/auto-dark-theme
- Android WebView & IME documentation: https://developer.android.com/develop/ui/views/layout/webapps/dark-theme and https://developer.android.com/develop/ui/views/touch-and-input/keyboard-input/visibility
