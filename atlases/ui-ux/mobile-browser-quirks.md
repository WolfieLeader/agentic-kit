# Mobile browser quirks and web platform facts

Verified browser-compatibility data, official vendor documentation, and real-device test results covering mobile web edge cases. Dates indicate when each source or device was checked.

## Virtual keyboard avoidance

Browser compatibility from MDN Browser Compat Data (`mdn/browser-compat-data`, `main`, commit `b6a9698f48`, checked 2026-11-18):

| Feature | Chrome Android | Safari iOS | Samsung Internet | Firefox Android | MDN BCD path |
| --- | --- | --- | --- | --- | --- |
| `interactive-widget` (`resizes-visual`, `resizes-content`, `overlays-content`) | 108 | 27.3 beta | mirrors Chrome | 133 | `html/elements/meta/name/viewport/interactive-widget.json` |
| `VirtualKeyboard` / `navigator.virtualKeyboard` | 94 | unsupported (WebKit bug 230225) | mirrors Chrome | unsupported | `api/VirtualKeyboard.json`, `api/Navigator.json` |
| `env(keyboard-inset-height)` | 94 (experimental) | unsupported | mirrors Chrome | unsupported | `css/types/env.json` |
| `VisualViewport` | 61 | 13 | mirrors Chrome | 68 | `api/VisualViewport.json` |

- **Resize divergence:** Chrome Android 108+ defaults to `resizes-visual`; with `interactive-widget=resizes-content`, Chrome shrinks the layout viewport so `window.innerHeight == visualViewport.height` (https://developer.chrome.com/blog/viewport-resize-behavior). Safari iOS ≤27.2 ignores `interactive-widget`, shrinking only `visualViewport` and panning (`visualViewport.offsetTop > 0`). Safari 27.3 beta release notes (read 2026-11-18, https://developer.apple.com/documentation/safari-release-notes/safari-27_3-release-notes) add support for `interactive-widget`.
- **Known iOS viewport bugs:** WebKit bug 292603 (extra bottom offset while keyboard is open, https://bugs.webkit.org/show_bug.cgi?id=292603) and Apple Developer Forums thread 800125 (`visualViewport.offsetTop` / height not fully restored after keyboard dismissal, https://developer.apple.com/forums/thread/800125).
- **Double-lift detection pattern:** `@base-ui/react@1.9.0` (`DrawerVirtualKeyboardProvider.js:159-185`, inspected 2026-11-18) combines `innerHeight - visualViewport.height` (60 px threshold) with a hidden `100svh` probe to detect when the browser layout viewport already shrank with the keyboard so an inset calculation does not lift bottom controls twice.
- **Native vs. web sign-in placement:** Android's IME visibility docs endorse `adjustResize` so a bottom action bar rides above the soft keyboard (https://developer.android.com/develop/ui/views/touch-and-input/keyboard-input/visibility); UIKit offers `UIKeyboardLayoutGuide` (iOS 15+, https://developer.apple.com/documentation/uikit/uiview/keyboardlayoutguide). A Playwright inspection (2026-11-18, Chromium 390×844) of five major web sign-in flows (Google, Microsoft, Uber, Revolut, Airbnb) found all five place the submit button inline 20–160 px beneath the input with no fixed/sticky ancestor and no `interactive-widget` meta tag.

## Web haptics on iOS vs. Android

- **`navigator.vibrate`:** Supported on Android Chrome, Samsung Internet, and Android WebView; unsupported in Safari iOS and all iOS WebViews (which use WebKit; MDN BCD checked 2026-11-19).
- **Safari switch control tick:** Safari iOS 17.4+ plays a system haptic tick on a direct trusted user tap of `<input type="checkbox" switch>` (experimental in MDN BCD). Since May 2026, WebKit refuses scripted clicks triggered through an associated `<label>` (WebKit commit `fc1ef83eae`, inspected 2026-11-19). Consequently, asynchronous server responses (which arrive outside a user gesture) cannot trigger web haptics on iOS.

## Forced dark mode and `color-scheme`

Documented vendor behavior (read 2026-12-06) plus real-device probe on Android 13 / Samsung Internet 31.0.0.81 (Chromium 148 engine, tested 2026-12-06 and 2026-12-07):

| Browser | When it darkens a light page | Documented / observed opt-out | Source |
| --- | --- | --- | --- |
| **Chrome on Android** (Auto Dark Theme) | User enables dark themes for sites | `<meta name="color-scheme" content="only light">` or CSS `color-scheme: only light` on root or element | https://developer.chrome.com/blog/auto-dark-theme |
| **Android WebView** (app targeting API 33+ / Android 13+) | Host app is dark and explicitly enables algorithmic darkening (off by default) | Page provides dark styles or disables darkening; `prefers-color-scheme` follows the app's theme | https://developer.android.com/develop/ui/views/layout/webapps/dark-theme |
| **Android WebView** (app targeting API ≤32) | Host app enables force dark | Sending a `color-scheme` meta tag including `dark` opts into the page's own dark styles | Same Android WebView docs & `WebSettingsCompat` |
| **Samsung Internet 31.0.0.81** | Phone dark mode is on and "Force Dark mode for web content" is enabled | On device (2026-12-06): `:root { color-scheme: light dark }`, `<meta name="color-scheme" content="light dark">`, and `<meta name="color-scheme" content="only light">` were all repainted alike, and `prefers-color-scheme: dark` reported `false`. Only `<canvas>` pixels and SVG flood filters bypassed the CSS color remapper; `invert(1) hue-rotate(180deg)` on `<html>` had `invert()` stripped | Device run 2026-12-06/07; Samsung 2020 post https://developer.samsung.com/internet/blog/en/2020/12/15/dark-mode-in-samsung-internet |

- **Bottom URL bar in Samsung Internet:** Samsung Internet introduced an optional bottom address bar in release `16.0.2.19` (2021-11-25, https://developer.samsung.com/browser/release-note/android-release-note.html), placing fixed/sticky bottom bars directly above the browser chrome.

## Modern CSS and Web API support on mobile browsers

Checked against `caniuse-lite@1.0.30001812` and MDN BCD on 2026-11-19 and 2026-11-22:

- **Supported across Chrome Android, Safari iOS 27.0, and Samsung Internet 30:** CSS Grid, Subgrid, Container Queries, `svh`/`dvh` dynamic viewport units, `<dialog>`, Popover API, `@starting-style`, `:has()`, `backdrop-filter`, CSS Scroll Snap, and same-document / cross-document View Transitions.
- **Partial or missing support:**
  - `text-wrap: balance`: partial support in Samsung Internet 30 (`a #1` in `caniuse-lite@1.0.30001812`).
  - `overscroll-behavior`: partial behavior on iOS Safari.
  - **Web Share API (`navigator.share`):** Missing in Android WebView (in-app browsers such as Instagram/Facebook on Android require a copy-to-clipboard fallback).
  - **`<meta name="theme-color">`:** Safari 26+ uses `theme-color` only for installed web apps, not regular browser tabs (checked 2026-11-19).
