# Mobile platform design guidelines

Primary rules and verbatim quotes from Apple Human Interface Guidelines, Samsung One UI, and Material 3 Expressive. Read 2026-11-19 and rechecked 2026-11-22.

## Apple Human Interface Guidelines

Dates in parentheses are each page's latest change-log entry at the 2026-11-22 reading.

- **Layout** (https://developer.apple.com/design/human-interface-guidelines/layout, 2026-09-09):
  - "place the most important items near the top and leading side of the window or display"
  - "For full-screen background content, be sure to extend it underneath sidebars, toolbars, and tab bars to fit the entire screen or window."
  - "Use progressive disclosure to make layouts cleaner and easier to interact with."
- **Buttons and touch targets** (https://developer.apple.com/design/human-interface-guidelines/buttons, 2025-12-16):
  - "a button needs a hit region of at least 44x44 pt"
  - "Keep the number of prominent buttons to one or two per view."
  - "Use style — not size — to visually distinguish the preferred choice among multiple options."
  - "Always include a press state for a custom button."
- **Spacing and text scaling** (https://developer.apple.com/design/human-interface-guidelines/accessibility, 2025-06-09):
  - "it works well to add about 12 points of padding around elements that include a bezel. For elements without a bezel, about 24 points of padding"
  - "Ideally, give people the option to enlarge text by at least 200 percent"
- **Typography** (https://developer.apple.com/design/human-interface-guidelines/typography, 2025-12-16):
  - Default iOS/iPadOS body size: **17 pt**; minimum: **11 pt**.
  - "In general, avoid light font weights."
  - "Minimize the number of typefaces you use, even in a highly customized interface."
- **Color and Dark Mode** (https://developer.apple.com/design/human-interface-guidelines/color, 2025-12-16; https://developer.apple.com/design/human-interface-guidelines/dark-mode, 2024-08-06):
  - "make sure the contrast ratio between colors is no lower than 4.5:1. For custom foreground and background colors, strive for a contrast ratio of 7:1, especially in small text."
  - "in apps with primarily monochromatic content or backgrounds, choosing your brand color as the app accent color can be an effective way to … reflect your company's identity"
  - "Avoid using similar colors in control labels if your app has a colorful background."
  - "if you use your brand color to indicate that a borderless button is interactive, using the same or similar color to stylize noninteractive text is confusing"
  - "Avoid offering an app-specific appearance setting." Exception noted on the same page: "it can make sense for an app that supports immersive media viewing to use a permanently dark appearance"
- **Materials** (https://developer.apple.com/design/human-interface-guidelines/materials, 2025-09-09):
  - "Don't use Liquid Glass in the content layer."
  - "If the underlying content is bright, consider adding a dark dimming layer of 35% opacity."
- **Sheets and lists** (https://developer.apple.com/design/human-interface-guidelines/sheets, 2026-03-24; https://developer.apple.com/design/human-interface-guidelines/lists-and-tables, 2023-06-21):
  - "Display only one sheet at a time from the main interface."
  - "Include a grabber in a resizable sheet." "consider supporting the medium detent to allow progressive disclosure"
  - Confirm with an action sheet before dismissing unsaved edits.
  - "Keep item text succinct so row content is comfortable to read."
- **Motion** (https://developer.apple.com/design/human-interface-guidelines/motion, 2025-09-09):
  - "Make motion optional." "In apps, generally avoid adding motion to UI interactions that occur frequently." "Let people cancel motion."

## Samsung One UI

Read at https://developer.samsung.com/one-ui on 2026-11-19 and 2026-11-22 (pages carry no dates).

- **Viewing vs. interaction area** (`layout/basic.html`, `layout/grid.html`, `comp/app-bar.html`):
  - "The top part of the screen is the viewing area where titles appear. The rest of the screen is the interaction area, where user actions occur."
  - "Components that require touch interaction are avoided here." (viewing area)
  - "When an image is placed in the viewing area, use straight lines to separate it from the interaction area."
  - "With center-aligned text in the viewing area, the top of the screen has greater visual stability."
  - "place interactive components with margins of at least 24 dp on both the left and right sides"
  - "The extended style … brings functions and buttons lower down on the screen" and "When the user scrolls down, the extended app bar condenses"
- **Controls, bars, dialogs, and lists** (`comp/button.html`, `comp/bottom-bar.html`, `comp/dialog.html`, `comp/list.html`):
  - "only one button style should be used on any given screen"
  - "apply a colored background for a high level of emphasis"
  - "The bottom toolbar can't display only one action button." Bottom bars hold at most 5 actions and "will disappear when the user scrolls down in order to allow for more immersion"
  - Bottom navigation tabs: text only, fewer than 4.
  - "Choice and confirmation dialogs appear at the bottom of the screen."
  - List labels: "keep them within 31 characters to avoid spilling over to a second line"
- **Color, depth, and motion** (`color/system.html`, `color/theme.html`, `structure/visual-depth.html`, `motion/basic.html`):
  - "Calm colors are used in large areas for visual comfort, while bright and distinctive colors are used for small areas"
  - "Focus blocks should use subdued color tones so they don't distract."
  - "Avoid applying the dim effect and shadow effect at the same time." "Shadow should not be seen as having 3D depth"
  - Motion duration: "at least 100 ms … and should never exceed 500 ms", basic cubic-bezier interpolator `[0.22, 0.25, 0.00, 1.00]`.
- **Accessibility** (`accessibility/color-contrast.html`, `accessibility/layout-and-typo.html`, `accessibility/interaction-and-control.html`):
  - "small text should have at least a 4.5:1 contrast … For large text (more than 18 dp for normal text or 14 dp for bold text), the contrast should be at least 3:1."
  - "All text except subtitles and text within images should be resizable up to 200%"
  - "Don't play content automatically, and give users controls to stop content lasting more than 5 seconds"

## Material 3 Expressive

Read 2026-11-22 at `m3.material.io`.

- **Scope and research claim** (https://m3.material.io/blog/building-with-m3-expressive, 2025-05-13):
  - "M3 Expressive isn't a new version of the system. We're not deprecating M3, and this isn't 'M4.'"
  - Google reports "46 studies with more than 18,000 participants" behind Expressive (vendor-reported).
  - "Stick to one or two hero moments in your product; too many moments can be overwhelming or distracting."
  - "Give the most important content, tasks, or actions visual prominence through ample space and the brightest surface mapping."
- **Shape** (https://m3.material.io/styles/shape/overview-principles):
  - Expanded corner scale: "Large increased (20dp) / Extra large increased (32dp) / Extra extra large (48dp)".
  - "Shape morphing should respond to user interaction"; "Smaller shapes can result in essential actions looking less important."
- **Motion and typography** (https://m3.material.io/styles/motion/overview/how-it-works; https://m3.material.io/styles/typography/overview):
  - "The physics system is replacing the previous system based on easing and duration." "The expressive motion scheme overshoots the final values to add bounce"
  - Web limitations explicitly documented on Material's pages: springs are listed as "Web: Compatible with Compose springs. See specs" (no native web implementation shipped), and Expressive emphasized type styles are listed as "Web: Expressive — Unavailable".
  - Adaptive script line height (Aug 2026): "Material's type scale can adapt line height automatically based on language script height category".

## Cross-platform conflicts

| Area | Apple HIG | Samsung One UI | Material 3 Expressive |
| --- | --- | --- | --- |
| **Motion curve** | Brief, optional, cancelable; avoid on frequent taps | 100–500 ms decelerating `[0.22, 0.25, 0.00, 1.00]` | Physics springs; expressive scheme overshoots with bounce; shape morphs on interaction |
| **Hero-to-content edge** | Extend full-screen backgrounds underneath bars | Separate viewing-area images from interaction area with straight lines | Containers and surface mapping |
| **Bottom navigation tabs** | Filled icon for active tab with label | Text-only bottom navigation tabs, fewer than 4 | Filled icon with pill indicator behind active tab |
| **Depth and shadows** | Liquid Glass on controls only, never content layer | No 3D-depth shadows; never combine dim and shadow | Surface elevation and 2.5D shape states |
| **Button variety** | One or two prominent buttons per view; distinguish preferred choice by style, not size | Only one button style per screen | Size and shape scale prominence |
| **Large color areas** | Brand accent works best on monochromatic grounds | Calm colors on large areas, bright colors on small areas | Brightest surface mapping for primary tasks |
| **Side margins** | Safe areas + 12 pt (bezeled) / 24 pt (borderless) padding | At least 24 dp margins on both left and right sides | Adaptive window-size margins |
