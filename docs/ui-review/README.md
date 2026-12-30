# PenguinSpace UI/UX review

Reviewed build: frontend at the commit named in the gallery footer (`index.html`), rendered headless with the Wails backend mocked. Every claim below is tied to a screenshot in [`shots/`](shots/) and was checked in the DOM or in `frontend/src/App.vue` / `frontend/src/components/ProviderCard.vue`. The mocks prove what the frontend draws for the data they return; they do not prove how the built app behaves against the live Go backend.

- Gallery: [`index.html`](index.html) (open it from disk; 73 states, light and dark, 1440 x 900, 1008 x 700 and 720 x 600)
- State list and notes: [`gallery.json`](gallery.json)
- M7 proposal mock: [`proposal/m7-developer-caches.html`](proposal/m7-developer-caches.html) (`?state=select|confirm|results`)

## Verdict

PenguinSpace does not read as a Windows 11 app today. It reads as a dark web dashboard: a fixed teal accent, uppercase letter-spaced eyebrows on every block ("M2 PROVIDER SLICE", "M4.1 DISCOVERY · M4.2 MEASUREMENT"), 2.7 rem display headings, cards inside cards, and paragraphs of safety prose on every surface. The safety model is careful and honest, but the UI makes the user read the model instead of using it. Light theme is half-implemented and in places unreadable. One functional bug is serious: on Developer Tools an Inspect result is never painted.

Typography (Segoe UI Variable), the left navigation rail and the Home metric row are the parts worth keeping.

## Problems that cross every page

1. **Inspect results never appear on Developer Tools (P0).** `ProviderCard` emits `inspected`; `App.vue#handleProviderInspection` immediately calls `refreshDeveloperProviders()`, which sets `discoveryLoading`, and the `v-else-if="discoveryLoading"` branch unmounts every card. The remounted cards have no inspection, so Review and Confirm are unreachable on this page; the size only shows up on Home. Measured in the DOM: before the provider refresh resolves `.provider-result` is absent and the card count drops from 5 to 0, then returns to 5 without a result. See [`dev-inspect-real`](shots/dev-inspect-real-dark.webp) (identical to [`dev-typical`](shots/dev-typical-dark.webp)) and [`dev-inspect-refresh`](shots/dev-inspect-refresh-dark.webp). The gallery's `dev-inspected`, `dev-review`, `dev-cleaning`, `dev-cleaned`, `dev-cleanup-failed`, `dev-uv-no-estimate`, `dev-unsupported` shots use a harness-only patch that keeps the cards mounted, so the card states can still be reviewed. Fix: keep the list mounted during a refresh (show the activity strip only), or keep the inspection in the parent's `providerSnapshots` and pass it into the card.
2. **Light theme is broken.** `styles.css` defines light variables, but most component rules hard-code dark values. Measured in light mode: project names (`.project-card h3`), project detail title, Docker resource numbers, WSL distribution names and the builder title are `rgb(244,247,251)` on white; the pnpm notice title is `rgb(16,24,40)` on `rgb(24,43,49)`; status pills and empty states are `rgb(181,195,213)` on near-white; artifact rows, ownership groups, metric tiles, code chips and textareas stay dark navy blocks. See [`projects-list-light`](shots/projects-list-light.webp), [`containers-typical-light`](shots/containers-typical-light.webp), [`dev-typical-light`](shots/dev-typical-light.webp), [`projects-detail-light`](shots/projects-detail-light.webp). `index.html` also sets `<meta name="color-scheme" content="dark">`, so form controls and scrollbars stay dark in light mode.
3. **Theme applies late.** The theme is set only after `Settings()` returns; until then the page is dark whatever Windows uses ([`home-connecting-light`](shots/home-connecting-light.webp)). Users on light Windows see a dark flash on every launch.
4. **Wall of text.** Every heading carries a paragraph about boundaries, and every card repeats it: the Containers page at 1440 px is 3,300 px tall ([`containers-typical`](shots/containers-typical-dark.webp)); one project detail is 2,600 px ([`projects-detail`](shots/projects-detail-dark.webp)). Internal milestone names (M2, M3.5, M3.6, M4.1, M4.2, M4.4) and the sidebar footer "M5 desktop experience slices in progress" are shown to users.
5. **No hierarchy of actions.** Every card has its own accent-filled primary button (5 identical teal "Inspect ..." buttons on one page), the destructive "Confirm and clear" uses the same accent as Inspect, and there is no command bar. Windows apps put one primary action per surface.
6. **Raw internal values in the UI.** `measured-logical`, `unavailable`, `project.artifact-removal`, `docker.network`, `selected-builder` are printed verbatim ([`history-filled`](shots/history-filled-light.webp), [`home-filled`](shots/home-filled-dark.webp), [`containers-typical`](shots/containers-typical-dark.webp)).
7. **Errors are raw strings.** Every catch prints `String(cause)`, so messages read "History could not be loaded: Error: list cleanup history: database is locked ..." with the `Error:` prefix and the Go chain, as one line of pale red text with no icon or retry; in light theme it is close to invisible ([`history-error-light`](shots/history-error-light.webp), [`settings-save-error`](shots/settings-save-error-light.webp), [`projects-measure-failed`](shots/projects-measure-failed-light.webp)).
8. **Icons are text glyphs** (⌂ ◇ ▣ ▤ ↺ ⚙) at different optical sizes, not Segoe Fluent Icons. At 720 px the brand mark squeezes into a thin pill and the sidebar filter shows "Prc" ([`home-filled-720`](shots/home-filled-720-dark.webp)).
9. **No window chrome integration.** No custom title bar, no Mica or acrylic, square-ish 12 px cards on a flat `#121824`; nothing signals "Windows 11".

## Top problems per page

### Home
- The headline "Review before reclaiming space." and "Backend-owned execution" are slogans, not status ([`home-typical`](shots/home-typical-light.webp)). "Backend-owned execution" is low contrast in light.
- On a typical launch two of four metrics read "Unavailable" and Top reclaim opportunities is an empty dashed box with a philosophy sentence, because nothing is measured until the user visits another page ([`home-typical`](shots/home-typical-dark.webp)). Home should offer one "Scan developer caches" action instead.
- "3 source(s) remain unmeasured or unavailable" and "Only provider-issued non-unavailable estimates" are hard to parse ([`home-filled`](shots/home-filled-dark.webp)).
- Virtual disks repeats the same two-line VHDX message under every distribution.

### Developer Tools
- P0 bug above ([`dev-inspect-real`](shots/dev-inspect-real-dark.webp)).
- One card per provider with a paragraph each; cleaning three caches takes three inspect / review / confirm cycles ([`dev-typical`](shots/dev-typical-dark.webp)). This is what M7 should replace.
- The confirmation repeats the consequence text already shown in Reviewable plan ([`dev-review`](shots/dev-review-dark.webp)).
- The result tile shows a path but no "freed" number next to the size; the verified outcome is a sentence ([`dev-cleaned`](shots/dev-cleaned-dark.webp)).
- The busy label is "Inspecting." with a full stop ([`dev-inspecting`](shots/dev-inspecting-dark.webp)).
- Providers with status `not-applicable` or `workspace-required` are not shown anywhere, so Cargo, Gradle, Maven and Playwright silently disappear on first run ([`home-first-run`](shots/home-first-run-dark.webp)).

### Containers & WSL
- The page is read-only except one network action, yet it is the longest page ([`containers-typical`](shots/containers-typical-dark.webp)); "READ-ONLY", "OBSERVATION ONLY", "ID-BACKED", "NO PROJECT ATTRIBUTION" tags sit on almost every block.
- Docker not running is presented as a raw daemon error string ([`containers-docker-unreachable`](shots/containers-docker-unreachable-dark.webp)); it should be an InfoBar "Docker Desktop is not running" with a Retry.
- The review panel for network removal appears below the fold, far from the button that opened it ([`containers-network-review`](shots/containers-network-review-dark.webp)).
- WSL tiles show three "Unavailable" values out of four for most distributions ([`containers-typical`](shots/containers-typical-dark.webp)); show what is known and put the rest behind a disclosure.

### Projects
- With an approved root the page is empty until Refresh projects is pressed; discovery is not run on mount or navigation ([`projects-not-refreshed`](shots/projects-not-refreshed-dark.webp)).
- The page ends with "No project cleanup path" and a boundary saying deletion is unavailable while every artifact row offers Review removal ([`projects-detail`](shots/projects-detail-dark.webp)). The two texts contradict each other.
- Project cards show no size; artifact Size reads "Unavailable" until Measure, and the result renders far below the button, after the exclusions editor ([`projects-measured`](shots/projects-measured-dark.webp)).
- A file locked by another process during removal is reported as "Removal needs follow-up" with the raw Go error ([`projects-removal-failed`](shots/projects-removal-failed-dark.webp)); the user is not told which process or what to do next.

### History
- The cleanest page. It needs friendly provider names, a total, a relative date, and no raw measurement kind column ([`history-filled`](shots/history-filled-light.webp)).
- The loading and error states are single text lines with no retry ([`history-error`](shots/history-error-dark.webp)).

### Settings
- One long card with a Save button at the top right; no unsaved-changes indicator, theme only applies after Save ([`settings-typical`](shots/settings-typical-dark.webp)).
- Advanced diagnostics exposes the M1 fixture and UAC probe buttons to end users ([`settings-advanced`](shots/settings-advanced-dark.webp)).
- The rejected-root error appears at the bottom, away from the field it is about ([`settings-save-error`](shots/settings-save-error-dark.webp)).
- Windows 11 Settings pattern (SettingsCard rows with a control on the right, auto-save) would fit better.

## Proposal: M7 developer caches

Mock: [`proposal/m7-developer-caches.html`](proposal/m7-developer-caches.html), rendered as the last gallery section. Fake data, WinUI 3 vocabulary: custom title bar with search, NavigationView pane (collapses to icons below 1100 px), one page per task, list rows instead of cards, one accent button per screen, InfoBars for warnings, a ContentDialog for confirmation.

| Select | Confirm | Results |
|---|---|---|
| ![M7 select, light](shots/m7-select-light.webp) | ![M7 confirm, dark](shots/m7-confirm-dark.webp) | ![M7 results, dark](shots/m7-results-dark.webp) |

Full list: [`m7-select-full`](shots/m7-select-full-dark.webp). Compact: [`m7-select-1008`](shots/m7-select-1008-light.webp), [`m7-results-1008`](shots/m7-results-1008-dark.webp).

**Select screen.** One list of every detected cache, grouped by what the user pays to get it back (package caches: download again; build caches: next build slower; measured only). Each row: checkbox, name, path (ellipsised), size, risk badge (Safe / Review / Danger), recovery cost with an icon. Safe rows are preselected; Review rows are unchecked; Danger rows (example: Cargo git checkouts, where local edits are lost) are never preselected. Gradle and Maven are size-only rows with a disabled checkbox and a hint at the tool's own cleanup. Filter chips with counts replace the per-provider cards.

**In-use handling.** A caution InfoBar at the top summarises locked caches; each locked row is dimmed, its checkbox disabled, with a lock line naming the holder ("uvx.exe (ruff) holds the cache lock", "sccache server is serving a running build (cargo.exe)") and a Show process button. "Check again" re-probes.

**Footer.** Sticky: number selected, total estimate, a bar, the one-sentence safety promise ("Every cache is checked again right before it is cleaned"), Clear selection, and the single accent action "Clean 6 caches…".

**Confirm.** A ContentDialog listing exactly the selected caches with size and recovery cost. Primary button names the action and count. This replaces the per-card inline confirmation and the repeated consequence prose.

**Results.** Three summary cards (freed measured after cleanup vs estimate, skipped, failed), an InfoBar for the most important failure with a concrete next step and Retry, then a table: Before, Freed, Result per cache, a Total row, and one footnote on logical vs physical bytes. Skipped (in use at execution time) and partly cleaned rows say what happened in one line.

**What this keeps from today's safety model:** per-item revalidation before execution, logical-byte honesty (one footnote instead of a paragraph per card), no Danger preselection, backend-owned execution. What it drops: milestone labels, per-card boundary prose, raw measurement kinds.

## Recommended order

1. Fix the Developer Tools remount bug (small change in `App.vue`).
2. Make light theme use the variables everywhere; drop `color-scheme: dark`; apply the theme before the first paint (read the Windows preference immediately and refine after `Settings()`).
3. Remove milestone labels and the "M5 ..." footer; move boundary prose behind an info button or a "How PenguinSpace measures" page.
4. Replace text glyph icons with Segoe Fluent Icons; add a custom title bar and Mica (Wails v3 `BackdropType`).
5. Build M7 as the multi-select list above; reuse its row, badge, InfoBar and dialog for Projects and Containers.

## How the gallery was made

- The real `frontend/src` was built with Vite where `src/backend.ts` resolves to a typed mock (`satisfies Mocked<typeof backend>` against the real module; `tsc` passes). No product file was changed.
- Screens were shot headless with `frontdoor-ui-gallery`'s `shoot.py`, patched in the throwaway harness to answer requests from the static build (no local server) and to pin `en-US`/UTC. The clock is fixed at 2026-08-20 10:30.
- One harness-only template patch (`?keepcards=1`) keeps provider cards mounted during the provider refresh; it is used only by the Developer Tools card states and is marked in each state's description.
- Mock data uses `C:\Users\dev\...` and `D:\work\...` only. The harness lived in `%TEMP%` and was deleted.
- Not checked: the mocks against the live backend, the built Wails window (no app launch by rule), other browsers, keyboard and screen-reader behaviour.
- Skipped states and the reasons are listed at the end of each gallery section.
