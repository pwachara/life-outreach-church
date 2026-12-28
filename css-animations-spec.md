# CSS Animations Spec

**Request:** Animate some elements of this website using ONLY latest CSS3 features, no external libraries.

**Short name:** `css-animations`

**Status:** Draft, based on 4 rounds of questions (see Decisions Log).

---

## 1. Overview

The Life Outreach Church website is a SvelteKit 5 (Svelte 5 runes) app with Tailwind CSS v4. It is a static church site: a public homepage with several sections, public Event Detail and Videos pages, a Login page, and a private admin Dashboard.

The user wants to add motion to the public site with **CSS only**: no animation libraries (no GSAP, Motion One, Lottie, etc.), no JavaScript animation code, and no new Svelte components or scripts. The feel must be **subtle and calm**, appropriate for a church website.

---

## 2. Goals

1. Add gentle, tasteful CSS animations to all public pages.
2. Use only latest CSS features: `@keyframes`, transitions, `animation-timeline` (scroll-driven animations), `@supports`, `@media (prefers-reduced-motion)`, `@starting-style`, CSS custom properties, `@property` / modern pseudo-classes where they genuinely add value.
3. Use the existing theme colors from `src/app.css` (church red palette).
4. Keep the site fast and accessible.
5. Keep all new CSS in `src/app.css` (one place for all animation code).
6. Do not add or change JavaScript logic.

## 3. Non-Goals

- No admin dashboard animation. Dashboard pages out of scope.
- No JS-based animations, IntersectionObserver, or scroll listeners.
- No new dependencies.
- No new Svelte components.
- No changes to the JS typewriter in the hero (`svelte-typewriter` stays).
- No removal or refactor of existing animations (drawer slide, dialog fade, `details` sweep, tabs slider).
- No layout-property animation (avoid animating `top`, `left`, `margin`, `height` on scroll; use `transform` and `opacity`). Note: existing legacy animations are left as they are.

---

## 4. Scope

### Pages in scope (public)
| Route | File | Main elements |
|---|---|---|
| `/` (Home) | `src/routes/+page.svelte` | `#home` hero (dynamic banner or fallback), `#services` (4 cards), `#events` (timeline), `#ministries` (accordion/`<details>`), `#leadership` (leader profile), `#about-us` (3-tab slider), `#contact` (contact info + form + map) |
| `/events/[id]` | `src/routes/events/[id]/+page.svelte` | `article`, image, prose details, Back button |
| `/videos` | `src/routes/videos/+page.svelte` | section, heading, video card grid |
| `/login` | `src/routes/(admin)/login/+page.svelte` | login card/form |

### Shared shell
| File | Notes |
|---|---|
| `src/routes/+layout.svelte` | Fixed top navbar, nav links (`.menu-horizontal`), mobile drawer, footer? (check), scrollable page |
| `src/app.css` | Existing theme tokens, `.btn`, `.card`, `.menu`, `.drawer`, `dialog` animations, `@keyframes fade-in/out/backdrop-fade-in` |

### Out of scope
- `src/routes/dashboard/**` (admin pages).
- `src/app.html`, PocketBase server code, migrations.

---

## 5. Decisions Log (from interview)

| # | Topic | Decision |
|---|---|---|
| 1 | Pages in scope | **All public pages** (home, event detail, videos, login). Not the dashboard. |
| 2 | Motion style | **Subtle and calm.** Small fades/slides, gentle hover lifts. No bouncing or loud effects. |
| 3 | Browser support | **Modern browsers can lead.** Use scroll-driven animations (`animation-timeline: view()`) inside `@supports`, with a fallback for Safari/Firefox. All content must stay readable and usable in every current browser. |
| 4 | Reduced motion | **Strictly respect `prefers-reduced-motion: reduce`.** Disable/remove scroll reveals, ambient motion, and movement-based hover effects. Keep instant state changes. |
| 5 | Featured effects | (a) Scroll reveal on sections and cards, (b) hover polish, (c) hero banner animation, (d) nav link indicator, (e) modern CSS extras (`@property`, `color-mix`, view transitions where useful). |
| 6 | Code constraint | **CSS only. No JS changes.** No new libraries, no Svelte components, no script changes. Animation is implemented purely in CSS. Markup should stay unchanged; target existing IDs/classes/structures. (See Open Questions if a class hook is needed.) |
| 7 | CSS location | **All new CSS in `src/app.css`.** Page-specific rules can use existing IDs (e.g. `#services`, `#events`) to avoid leaking. |
| 8 | Existing animations | **Only add new.** Keep the typewriter, drawer slide, dialog fade, details sweep and tabs slider exactly as they are. |
| 9 | Hero target | **Both cases.** Animate the hero background and hero text in the CMS-banner case and in the fallback `praise-worship.webp` case. |
| 10 | Reveal detail | **Section headings + each card, staggered.** Headings fade/slide in, then cards one after another with a small delay. Applies across sections. |
| 11 | Unsupported-browser fallback | **Content stays visible, no scroll reveal.** For browsers without `animation-timeline`, content is plain visible (no hidden state). A light `@starting-style` fade on first render is acceptable as a bonus, but content must never depend on it to become visible. |
| 12 | Ambient motion | **Keep ambient motion limited.** Prefer one-shot reveals and hover effects over infinite animations. Where an infinite/ambient animation exists (e.g. hero motion, subtle pulse), limit it and pause it when offscreen or when the tab is hidden where CSS allows. |
| 13 | Timing | **Gentle.** Hover ≈ 250–300ms, reveals ≈ 600–700ms, soft easing (e.g. `cubic-bezier(0.22, 1, 0.36, 1)`). Define durations/easings as CSS variables in `:root` so they are easy to tune. |
| 14 | Mobile/touch | **Hover effects only on hover-capable devices.** Wrap hover animations in `@media (hover: hover) and (pointer: fine)`. Mobile still gets scroll reveals. |
| 15 | Color theme | **Existing church red palette.** Use tokens from `src/app.css`: `--color-primary: #740d0d`, `--color-primary-light: #91202b`, `--color-primary-medium: #8e1515`, `--color-primary-dark: #5a0a0a`, `--site-background-color: #2c3440`. No new colors except `color-mix()` derivatives of these. |

---

## 6. Detailed Requirements

### 6.1 Shared animation tokens (`:root` in `src/app.css`)
- `--motion-duration-fast` (~250ms), `--motion-duration-base` (~450ms), `--motion-duration-reveal` (~650ms)
- `--motion-ease-out` = `cubic-bezier(0.22, 1, 0.36, 1)`
- `--motion-ease-soft` = `cubic-bezier(0.4, 0, 0.2, 1)`
- `--motion-distance` = small offset (e.g. `1.5rem` / `24px`) for slide-in transforms
- Optional `@property --motion-progress` if used for gradient/sheen effects.

### 6.2 Scroll reveal (Chrome/Edge via scroll-driven animations)
- Technique: `animation: reveal-up linear both; animation-timeline: view(); animation-range: entry 0% entry 45%` (tune so the animation finishes when the element is comfortably visible, not when it is barely peeking).
- Wrap in `@supports (animation-timeline: view())` so unsupported browsers keep content at `opacity: 1; transform: none`.
- Animate only `opacity` and `transform: translateY(...)` (and maybe tiny `scale`). No layout properties.
- Targets per page:
  - **Home:** each `<section>` heading (`#services h2`, `#events h3`, `#ministries h2`, `#leadership h2`, `#about-us h1`), the 4 service cards in `#services`, event timeline items in `#events`, ministry `<details>` groups in `#ministries`, leadership list items, tab container in `#about-us`, contact columns in `#contact`.
  - **Event detail:** `article`, image, prose block.
  - **Videos:** heading, intro paragraph, each video card.
  - **Login:** the login card.
- Stagger: use `animation-delay`-like approach that works with scroll timelines (e.g. CSS custom property `--i` with `animation-range` offsets or `calc()` delays; or `nth-child` rules with slightly different `animation-range` start offsets). Keep stagger small (e.g. 60–90ms equivalent) so nothing feels slow.
- Sections must not stay hidden if the browser doesn't support `animation-timeline` — base rule = visible.

### 6.3 Fallback for Safari/Firefox
- No JS scroll detection. Content is visible by default.
- Optional `@supports not (animation-timeline: view())` block using `@starting-style` for a gentle first-render fade on main containers (card/menu), guarded by `prefers-reduced-motion`.
- Confirm the optional starting-style fade does not conflict with Svelte hydration/initial paint (if it causes a flash or looks odd, drop it).

### 6.4 Hover polish (hover-capable devices only)
- Wrap in `@media (hover: hover) and (pointer: fine)`.
- Effects:
  - Service cards / video cards / event cards: slight lift (`translateY(-4px)`), stronger soft shadow, gentle transition.
  - Card images: subtle `scale(1.03)` with `overflow: hidden` on the card and `transition: transform`.
  - Buttons (`.btn`): existing `scale(1.05)` hover stays; add smooth transition for shadow/background using the new tokens, but do not break the existing look. Confirm the existing `.btn:hover { transform: scale(1.05) }` is kept.
  - Nav links: underline or background sweep using `color-mix()` of primary red; transition color and background.
  - Social icons in contact: subtle scale/lift.
  - Ministry `<summary>`: subtle background shift.
- Do not animate hover-only effects on mobile/touch.

### 6.5 Hero banner animation
- Applies to both the CMS-banner case (`#dynamic-background` using `--bg-landscape`/`--bg-portrait`) and the fallback hero (`bg-[url('/praise-worship.webp')]`).
- Keep it very gentle and calm:
  - A slow, small-scale Ken Burns-style background drift (e.g. `scale(1)` → `scale(1.04)` over ~20s, alternate) — CSS only, `transform`, GPU-friendly; OR a soft gradient overlay shimmer.
  - Fade/slide-up on the hero heading, subtitle and CTA button on page load (one-shot, ~700–900ms with slight stagger).
  - Ensure the existing JS typewriter text stays visible and unaffected; animate the hero content wrapper, not the typewriter internals.
- Because ambient motion should be limited: use one slow background motion only; pause it when the hero is offscreen using `animation-timeline: view()` where supported, and stop it for `prefers-reduced-motion`.
- Check the hero image is never distorted or clipped in a way that shows gaps (test `scale` with `background-size: cover`).

### 6.6 Nav link indicator
- Fixed top navbar (`nav.menu-horizontal` links in `+layout.svelte`) and mobile drawer menu links.
- Add a CSS-only moving indicator/underline:
  - Desktop nav links: animated underline that grows from center/left on hover and stays for `.active` links (using `transform: scaleX()` on a pseudo-element).
  - The current active link is tracked via the existing Svelte `.active` class — CSS only reacts to that class.
  - Mobile drawer links: subtle background/active bar, no JS.
- Keep colors in the primary red palette.

### 6.7 Tabs and accordion (existing, do not break)
- Existing checkbox tab slider and `<details>` sweep animation stay as they are. Optionally, the tab content change can get a short fade/slide via CSS on the `li` (e.g. `animation` on `display: block` transition); only if it does not conflict with the radio/checked logic.
- Do not rewrite the tab slider's JS or structure.

### 6.8 Modern CSS extras (as appropriate, not forced)
- `@property` for animating a custom property (e.g. a gradient angle or progress value) if a tasteful use exists.
- `color-mix()` for hover/active tint variations from existing theme colors.
- `clamp()`/`calc()` for smooth sizing where relevant.
- `@starting-style` only for the optional fallback fades.
- `view-transition-name` / `::view-transition-*` — optional, only if it is safe with SvelteKit routing and does not require JS. Treat as a stretch item; note limitations.

### 6.9 Accessibility and reduced motion
- Global block:
  ```css
  @media (prefers-reduced-motion: reduce) {
    *, *::before, *::after {
      animation-duration: 0.01ms !important;
      animation-iteration-count: 1 !important;
      transition-duration: 0.01ms !important;
      scroll-behavior: auto !important;
    }
  }
  ```
  in `src/app.css`.
- Make sure the reduced-motion block does not break the existing `dialog` open/close animations or cause hidden content when animations are cancelled. Reveal animations must use `both`/`forwards` fill only in supported, non-reduced contexts; base state is always visible.
- Focus states remain visible; hover effects must not remove outlines.
- Scroll reveal must not hide content from screen readers (opacity-only animations do not; avoid `visibility: hidden`).

### 6.10 Performance and battery
- Prefer `transform` and `opacity`; add `will-change: transform, opacity` only on animated elements that need it and avoid leaving it on too many elements.
- Ambient/infinite motion limited to the hero drift at most; pause offscreen where possible.
- Reveals should be one-shot (they play once per element view via scroll timeline; no infinite loops).
- No animation on layout properties (`width`, `height`, `top`, `left`, `margin`) in new code.

### 6.11 File-level plan
Files likely touched:
- `src/app.css` — tokens, keyframes, scroll reveal rules, hover polish, hero animation, nav indicator, reduced-motion block, `@supports` blocks. All new CSS lives here.
- `src/routes/+page.svelte` — **no markup/script changes**, unless a selector needs a small hook (see Open Questions). Existing `<style>` left untouched.
- `src/routes/events/[id]/+page.svelte`, `src/routes/videos/+page.svelte`, `src/routes/(admin)/login/+page.svelte` — same: CSS-only targeting existing structure.
- `src/routes/+layout.svelte` — no script changes; nav indicator via CSS only.

---

## 7. Acceptance Criteria

1. Public pages have gentle scroll reveal (Chrome/Edge) and hover polish; content is fully visible and usable in Safari/Firefox.
2. Hero banner gets a subtle one-shot content reveal and a very slow, limited background drift; works for both CMS banner and fallback image.
3. Desktop nav has an animated underline/indicator that reflects the `.active` link; mobile drawer has a simple active style.
4. All new CSS is in `src/app.css`; no JS changes; no new dependencies.
5. `prefers-reduced-motion: reduce` removes movement and ambient motion.
6. Hover effects apply only on hover-capable devices.
7. `npm run build` succeeds; no new console errors; no broken existing animations (drawer, dialog, details sweep, tabs, typewriter).
8. `npm run lint` / `npm run check` pass or produce only pre-existing warnings.

---

## 8. Verification Plan (after implementation, not now)

- `npm run build` and `npm run check`.
- Manual check in Chrome/Edge: scroll homepage, event page, videos, login; check hero drift, reveals, nav underline, card hovers.
- Manual check in Firefox (or Safari): content visible, no reveal animation, hovers still work.
- Toggle OS "reduce motion" and confirm animations stop.
- Check mobile viewport: no hover artifacts, reveals work, drawer still slides.
- Check in DevTools that no JS animation code was added.

---

## 9. Open Questions / Risks

1. **Markup hooks:** If a target element has no existing ID/class and structural selectors are too fragile, is a tiny added class (no JS) allowed? Default assumption: no markup change; use IDs/existing classes and robust selectors. Revisit only if a selector is truly unreliable.
2. **Selector fragility:** `#services` cards are unlabelled `div`s; `#events` items are `#each` blocks; `#ministries` details are plain `<details>`. Stagger via `nth-child` is feasible but must be verified against the DOM.
3. **Scroll reveal inside SvelteKit client-side navigation:** scroll-driven animations must replay correctly when navigating back to the homepage from `/videos` or an event page. Verify.
4. **Hero drift and dynamic background:** `#dynamic-background` is an empty div with `--bg-*` variables set by JS; animate it via CSS only (e.g. pseudo-element or the div itself). Verify no conflict with `background-attachment` or mobile viewport (`100dvh`).
5. **View transitions:** optional only; may interact with SvelteKit. Confirm whether to include or skip.
6. **Tailwind v4 `@theme` tokens:** confirm custom properties are usable inside `@keyframes`/`calc()` as expected; avoid hardcoding colors.

---

## 10. Out of Scope Reminder

- No dashboard animations.
- No JS, no new libraries, no new components.
- No redesign of existing layout/colors.
- No refactor of existing animations.
