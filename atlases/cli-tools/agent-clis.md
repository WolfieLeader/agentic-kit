# Agent-facing CLIs (browser, mobile, secrets, and feedback)

Command-line tools built specifically for—or widely paired with—coding agents to browse the web, drive mobile simulators/emulators, isolate secrets, capture visual bug reports, or schedule wakeups. Metadata queried from the GitHub REST API on 2026-12-18.

## Web browsing and UI automation

| Repository | Stars | License | Language | Last push | Stated role and operational notes |
| --- | ---: | --- | --- | --- | --- |
| [lightpanda-io/browser](https://github.com/lightpanda-io/browser) | 43,460 | AGPL-3.0 | Zig | 2026-12-18 | Headless browser designed for AI and automation (`lightpanda fetch --dump markdown <url>`); fast text/DOM extraction without pixel rendering; supports `LIGHTPANDA_DISABLE_TELEMETRY=true`. |
| [microsoft/playwright-cli](https://github.com/microsoft/playwright-cli) | 16,092 | Apache-2.0 | TypeScript | 2026-12-17 | Official Playwright CLI for headless browser driving, selector inspection, screenshots, and test generation; supports `NO_UPDATE_NOTIFIER`. |

## Mobile simulator and E2E automation

| Repository | Stars | License | Language | Last push | Stated role and operational notes |
| --- | ---: | --- | --- | --- | --- |
| [mobile-dev-inc/Maestro](https://github.com/mobile-dev-inc/Maestro) | 16,765 | Apache-2.0 | Kotlin | 2026-12-18 | Declarative YAML UI end-to-end test runner for iOS, Android, and Web. |
| [cameroncooke/AXe](https://github.com/cameroncooke/AXe) | 2,468 | GPL-3.0 | Swift | 2026-12-13 | CLI interacting with iOS Simulators via Apple's Accessibility APIs (`axe describe-ui`, `tap --label`). |

## Secrets, visual capture, and event-driven agent helpers

| Repository | Stars | License | Language | Last push | Stated role and operational notes |
| --- | ---: | --- | --- | --- | --- |
| [kitlangton/scrawl](https://github.com/kitlangton/scrawl) | 1,042 | MIT | — | 2026-12-12 | "Show an agent a problem: mark up, record, send" — visual markup and recording handoff to coding agents. |
| [kitlangton/2password](https://github.com/kitlangton/2password) | 354 | MIT | — | 2026-10-04 | "1Password for coding agents: find, use, and save secrets without exposing them" — mediates secret lookup/injection without printing raw values into agent context. |
| [kitlangton/skulk](https://github.com/kitlangton/skulk) | 31 | MIT | — | 2026-10-13 | "Your agent sleeps. The event wakes it. Durable timers and event triggers that wake OpenCode sessions." |
| [kitlangton/rune](https://github.com/kitlangton/rune) | 20 | MIT | — | 2026-05-29 | "A confined TypeScript-shaped code mode runtime for Effect-native tools." |

## Related platform CLIs

- **GitHub CLI (`cli/cli`):** Used by unattended agents for issue/PR triage, reviews, and API calls (cited in Mitchell Hashimoto's Step 3 and OpenAI Harness Engineering; see [developer-clis.md](developer-clis.md)).
- **Android / iOS native SDK CLIs:** `xcrun simctl` (Xcode iOS Simulators) and Android SDK / `adb` drive headless mobile verification without GUI windows.
