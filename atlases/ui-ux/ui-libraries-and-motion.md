# UI libraries, motion engines, and interaction references

Factual inventory of public UI component libraries, rolling-number and WebGL transition engines, motion timing/lint rules, animation repositories, and interaction reference catalogs. Every entry names the date it was inspected (2026-12-12 or 2026-12-18).

## Rolling numbers, WebGL transitions, and motion-engine mechanics

### `@kitlangton/rolling-number` (inspected 2026-12-18)

- **Source:** [kitlangton/rolling-number](https://github.com/kitlangton/rolling-number) (MIT, 143 stars on 2026-12-18), showcase at https://rolling.kitlangton.dev/ and agent docs at https://rolling.kitlangton.dev/llms.txt and https://rolling.kitlangton.dev/index.md.
- **Architecture:** Framework-independent TypeScript DOM core with zero runtime dependencies and thin optional peer adapters for React 18/19 (`use client` boundary preserved) and Solid 1.9+. Uses native browser animation playback (`Intl.NumberFormat` for numbers and `BigInt`, plus `RollingText` split-flap text, motion blur, and reduced motion).
- **Accessibility and hydration:** In the React and Solid adapters, the framework owns the accessible formatted text while the engine owns a separate decorative mount; there are no per-frame framework state updates, SSR produces readable text, and initial hydration adopts the rendered value without rolling.
- **Agent-readable docs and benchmarks:** The site answers `Accept: text/markdown` with `index.md`, exposes `/llms.txt`, and publishes a qualified DOM benchmark comparing against NumberFlow 0.6.2 (`perf/current.md`).

### `distortion-waves` (`Jakubantalik/Libraries.dev`, inspected 2026-12-12)

- **Source:** `packages/distortion-waves` in [Jakubantalik/Libraries.dev](https://github.com/Jakubantalik/Libraries.dev); npm `distortion-waves@0.1.0` (MIT, React 18+ peer), https://libraries.dev/waves.
- **Size:** `dist/index.es.js` measures 97,368 bytes raw and 31,856 bytes gzipped (measured from the npm tarball on 2026-12-12).
- **Rendering mechanics:** Places one WebGL2 canvas over stacked DOM views. `src/capture.ts` serializes each view to XHTML with computed styles inlined inside an SVG `<foreignObject>`, draws it to a canvas texture, and prewarms captures via `requestIdleCallback` (600 ms timeout, `controller.ts:191`). Elements inside the captured view freeze unless placed in a `<canvas data-dw-live>` or excluded with `data-dw-skip`.
- **Defaults and reduced motion:** Default timings (`src/model.ts:210-242`) are anticipation 0.5 s, travel 2.28 s, edge fade (`rimFade`) 3.03 s, and cubic-bezier `(0.22, 1, 0.36, 1)`; light-surface multipliers (`model.ts:120`) scale color `×0.6`, blur `×0.35`, and trail `×0.5`. Reduced motion (`controller.ts:103-105, 179`) falls back to a crossfade.

### `bilalgursen/liquid-glass` (inspected 2026-12-12)

- **Source:** [bilalgursen/liquid-glass](https://github.com/bilalgursen/liquid-glass) (MIT), showcase at https://liquidglass.onemorethink.dev (21 verb-named WebGL2 React components: Press, Merge, Travel, Flow, Drag, Hold, Share, Open, Unfold, Grow, Rise, Part, Arrive, Spin, Turn, Slide, Flip, Tick, Find, Type, Stretch).
- **Documented mobile performance bottleneck:** Because a WebGL2 lens cannot sample arbitrary page pixels directly, `src/components/liquid-glass/dom-snapshot.ts` (48,012 bytes) redraws the DOM into a canvas and uploads it as a GPU texture (`texImage2D`). The repo's own `perf/README.md` benchmarks `drawDom` snapshots, `texImage2D` uploads, and late frames (>25 ms) under a 393×780 @ 2.75× touch profile with 6× CPU throttling, noting that CPU throttling does not throttle a desktop GPU.
- **CSS and spring patterns in source:** `glass-layer.tsx` uses a blurred vertical label swap (`opacity: 0; filter: blur(3px); transform: translateY(4px)` over 0.38 s `cubic-bezier(.2, .8, .2, 1)`, or 0.25 s in `glass-action-button.tsx:135`), a self-drawing SVG check (`stroke-dasharray: 25`, 0.42 s after 0.12 s delay), `-webkit-tap-highlight-color: transparent`, reduced-motion 0.15 s fades and opacity-breathing spinners (1.6 s), and velocity-preserving springs in `controls/glass/physics.ts`.

## Motion timing tables and automated motion checks

| Source | Date inspected | Documented rules and ranges |
| --- | --- | --- |
| [LottieFiles/motion-design-skill](https://github.com/LottieFiles/motion-design-skill) (MIT, `timing-easing-tables.md`) | 2026-12-12 | Button/toggle 120–180 ms; card enter/exit 200–350 ms; modal 300–400 ms; page 400–600 ms; exits run at 65–75% of entrance duration; press feedback starts <150 ms; list stagger 50–100 ms per item capped <400 ms total. |
| [transitions.dev](https://transitions.dev) Motion Agent (`lib/rules.mjs` and skill recipes) | 2026-12-12 | CLI scores a codebase's motion 0–100 and flags: literal durations, tokens >400 ms, `transition: all`, overlays lacking enter/exit, missing reduced-motion guards, and >2–3 distinct durations in a project. Stacked-box recipes (`08-page-side-by-side.md`: 8 px slide + 3 px blur over 250 ms; `36-number-subtle-change.md`: changed-digit-only slot in `tabular-nums` over 455 ms) avoid layout reflow. |
| [emilkowalski/skills](https://github.com/emilkowalski/skills) (`performance-cheatsheet.md`, `ui-cheatsheet.md`) | 2026-12-12 | Animate `transform` and `opacity` instead of `width`/`top`; keep animated `blur()` under 20 px; ban `transition: all`; apply `will-change: transform` only where a 1 px start shift appears; use `font-variant-numeric: tabular-nums`; apply `transform: scale(0.97)` on `:active`; use `ease-out` under 300 ms (never `ease-in`); set popover `transform-origin` at the trigger. |

## UI component and animated block libraries

### Inspected headless on 2026-12-12 (cited via `@neropursue`, 2026-12-11)

- **affectUI** (https://affectui.com): React components for AI agent interfaces (runs, tool calls, approvals, chat; site lists 75 free / 300 total components, remainder paid).
- **boardui** (https://boardui.com): 105 React + Tailwind v4 components (including 19 charts) built on React Aria and installed as owned source code.
- **beUI** (https://beui.dev): 243 React and 89 React Native animated components built with Motion and Tailwind, installed via the shadcn CLI.
- **bencho** (https://bencho.dev): Free interactive blocks (rolling counter, toast stack, card swap, signature pad); Pro adds UI sounds and an MCP server.
- **transitions.dev** (https://transitions.dev): 48+ CSS transitions, Motion Agent CLI, skill, and MCP server (same author as Libraries.dev).
- **Libraries.dev** (https://libraries.dev): React, SwiftUI, and React Native effects (border beam, thinking orbs, gooey, voice ring, distortion waves, bot avatars, metal).
- **evilcharts** (https://evilcharts.com): Animated Recharts and ECharts components in shadcn style.
- **kobra.systems** (https://kobra.systems): Free UI components plus generative-UI, agent, table, and chart blocks.
- **uiarc** (https://uiarc.dev) and **horizonx** (https://horizonx.so): Commercial animated component/block kits (uiarc lists 266 animated components / 136 blocks; horizonx is subscription-based).

### Additional component libraries listed by Craftwork (`@craftworkdesign`, 2026-12-14)

- Spell UI (`spell.sh`), Craftwork (`craftwork.design/components`), Aceternity UI (`ui.aceternity.com`), 8bitcn (`8bitcn.com`), Cult UI (`cult-ui.com`), Smooth UI (`smoothui.dev`), Planes (`useplanes.com`), Magic UI (`magicui.design`), and Park UI (`park-ui.com`).

## Open-source motion and animation repositories

Fourteen public repositories commonly cited together for programmatic web, 2D/3D, and video motion (listed verbatim by `@maxinspo` on 2026-12-16 and `@Ethanm876` on 2026-12-15):

- **UI & DOM motion:** [motiondivision/motion](https://github.com/motiondivision/motion), [juliangarnier/anime](https://github.com/juliangarnier/anime), [flohoeller/affectui](https://github.com/flohoeller/affectui), [franciscop/ola](https://github.com/franciscop/ola), [jeremyckahn/shifty](https://github.com/jeremyckahn/shifty), [CreateJS/TweenJS](https://github.com/CreateJS/TweenJS).
- **Vector, canvas, and 3D:** [airbnb/lottie-web](https://github.com/airbnb/lottie-web), [konvajs/konva](https://github.com/konvajs/konva), [jonobr1/two.js](https://github.com/jonobr1/two.js), [lume/lume](https://github.com/lume/lume), [mattdesl/gifenc](https://github.com/mattdesl/gifenc).
- **Programmatic video & math animation:** [remotion-dev/skills](https://github.com/remotion-dev/skills), [motion-canvas/motion-canvas](https://github.com/motion-canvas/motion-canvas), [ManimCommunity/manim](https://github.com/ManimCommunity/manim).

## Interaction reference libraries and MCP servers

- **60fps.design** (https://60fps.design, inspected 2026-12-12 and 2026-12-18): Catalogs "Real interactions from the best iOS apps, recorded and broken down frame by frame" (2,193 shots across 505 apps as of 2026-12-12). Announced an MCP server at https://60fps.design/mcp (`@60fps.design`, 2026-12-12) allowing coding agents to query real app motion references directly inside chat sessions.

## Coverage limits

- Commercial kits (`horizonx.so`, `uiarc.dev`, `scrolltide.co`, Craftwork Pro) were not purchased or inspected behind paywalls; only public landing-page descriptions or social listings are recorded.
- The 9 Craftwork-listed libraries and the 14 motion repositories were verified by URL/listing on 2026-12-14 through 2026-12-18 rather than audited line-by-line for bundle size or runtime performance.
