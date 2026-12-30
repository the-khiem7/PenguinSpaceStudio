# PenguinSpace 0.3.0: M8 design system and sketch board

This is the design phase of M8, the Windows 11 UI/UX overhaul (roadmap M8.1 to M8.5). Nothing here is product code. The owner picks on the board first, and the code step (M8.6) then builds from these files. The input was the UI/UX review in [`../../ui-review/README.md`](../../ui-review/README.md). The approach follows DisplayWise v0.2.0: tokens first, short copy, own icons, a working light theme, and sketches before code.

Settled before this work: Segoe UI Variable as the system font, not bundled (E1); Mica with a solid fallback (E2); version 0.3.0 (E3).

## Files

| File | What it is |
|---|---|
| [`index.html`](index.html) | The design board. Open it from disk. It has one page per use case, a light/dark/split switch on every picture, and Pick plus Copy choice buttons |
| [`tokens.css`](tokens.css) | Windows 11 tokens for light and dark in one source |
| [`icons/`](icons/) | 32 own SVG icons in `icons/20/` and `icons/16/`, an inline sprite in `icons/sprite.js`, and the overview [`icons/sheet.html`](icons/sheet.html) |
| [`copy.md`](copy.md) | Copy deck: every visible string today and its replacement |
| `sketches/*.html` | 32 static sketch pages on `tokens.css`, `sketches/sketch.css` and the sprite. `?theme=dark` switches the theme |
| `shots/*.webp` | Renders: each sketch at 1440 x 900 at 100 % and 115 % scale and at 1008 x 700 at 100 %, light and dark (192 files), plus the icon sheet |
| `<page>/round-<n>/round.json`, `board.json`, `board-data.js` | The board record |
| `tools/` | Generators: `build_icons.py`, `build_sketches.py`, `render.py` (headless Edge over `file://`, no server), `build_board.py`, `contrast.py` |

To rebuild, run these from the repository root:

```
uvx python docs/design/m8/tools/build_icons.py
uvx python docs/design/m8/tools/build_sketches.py
uvx --from playwright --with pillow python docs/design/m8/tools/render.py
uvx python docs/design/m8/tools/build_board.py
uvx python docs/design/m8/tools/contrast.py
```

## What is on the board

| Board page | Rounds | Shows |
|---|---|---|
| Navigation | Choice 1 (A, B, C) | Home with a labelled pane, a rail with labels, and top navigation |
| Home | Choice 2 (A, B) | One action first (typical and first run) against four tiles |
| Developer tools | Choice 3 (A, B), Choice 5 (A, B), Flow | The M7 multi-select list grouped or flat, a review dialog or a review page, then first run, scanning, cleaning, results and scan error |
| Containers & WSL | 1 | Typical, Docker not running, the remove-network dialog |
| Projects | Choice 6 (A, B) | List and detail (measured, measuring, removal blocked by a file in use), or a table that opens a detail page |
| History | 1 | Filled, empty, and an error with Details |
| Settings | 1 | Windows 11 setting rows; a rejected folder shown at the field |
| Mica and solid | 1 (A, B) | The same Home on simulated Mica and on the solid fallback |
| Accent colour | Choice 4 (A, B) | Developer tools in PenguinSpace teal and in the Windows default blue |
| Empty, loading and error | 1 | Every empty, loading, error and in-use state collected in one place |
| Icons | 1 | The icon sheet |

All data is fake. The paths are `C:\Users\dev\...` and `D:\work\...`, and the dates sit around today, 10:05. The cache names, risks and recovery costs come from the real providers (`cacheDisplayNames` and the `core.Risk*` values in the Go code). The in-use messages follow `cacheInUseRules`.

### Things the sketches decide that need no choice

- Milestone names, uppercase eyebrows, "Backend-owned execution" and the activity strip are removed.
- Each page has one accent button. A Danger confirm uses the critical fill. Every other button is the standard style.
- The contradictory "No project cleanup path" notice on Projects is removed (M8.4). Projects runs discovery when the page opens if a folder is saved.
- An error is a sentence, a Retry button and a Details disclosure with the raw error. A Docker that is not running is a caution InfoBar, not an error string.
- History has three columns: what, date and freed. Plan IDs and measurement kinds are not shown.
- `<meta name="color-scheme" content="light dark">` follows Windows from the first paint, so there is no dark flash at launch (see "First paint" under the token notes).
- The window keeps its title bar height of 48 px with the mark, the app name and the caption buttons. Whether the Windows title bar or a custom one draws it is code-step work (see choice 10).

## Choices for the owner

Answer on the board (Pick, then Copy choice, then paste into the chat), or by number here. Each choice has a recommendation.

1. **Navigation style.** A: pane with labels. B: rail with labels under the icons. C: top navigation. **Recommend A.** It is what Windows Settings and File Explorer use, it collapses to an icon rail below 1100 px (the 1008 renders show this), and it scales to more pages.
2. **Home layout.** A: one action first, with a hero card holding the cache total and Review caches (Scan caches on first run). B: four tiles and two lists. **Recommend A.** It fixes the empty Home the review found and gives one next action.
3. **Developer tools list.** A: grouped by recovery cost. B: flat, sorted by size, with filter chips. **Recommend A**, with B's `Filter caches` box kept. The group heading says what getting the space back costs, which is the decision the user makes. Also recommended: **remove the "Inspect one tool" provider cards**, because each cache row's details hold the same facts (version, location, what happens) and the list cleans one cache as easily as five.
4. **Accent.** A: PenguinSpace glacier teal, `#0b6e63` light and `#4fd1bc` dark. B: Windows accent, the default `#005fb8` and `#60cdff`, and later the user's own accent. **Recommend A** for 0.3.0. It keeps the brand, and a user-defined accent would need a backend call plus a contrast check per accent. `[data-accent="system"]` is already in `tokens.css` for a later switch.
5. **Review step.** A: ContentDialog. B: a review page with a breadcrumb. **Recommend A**, the Windows pattern for confirming a destructive action. Use B only if selections often exceed about 8 caches.
6. **Projects layout.** A: list and detail side by side. B: a table that opens a detail page. **Recommend A.** The measure result appears next to the Measure button, which fixes the "result renders far below" finding. Below about 900 px it can fall back to B.
7. **Size units.** Show the binary values (what the code computes today, `GiB`) as `GB`, `MB` and `KB`, as File Explorer does, so a number matches the folder's Properties dialog. The other option is to keep `GiB`. **Recommend GB labels.** The sketches use them.
8. **Settings saving.** Save each change at once, as Windows Settings does, and show an error at the row if saving fails. The other option is to keep a Save button and add an unsaved-changes bar. **Recommend saving at once.** Theme then also applies at once, which the review asked for.
9. **Advanced diagnostics** (the M1 fixture and UAC probe buttons). Options: remove them from the release UI; show them only in a debug build or with a `--diagnostics` flag; or keep them under a collapsed expander. **Recommend a debug or flag-only build.** End users should not see them.
10. **Title bar.** A: the Windows-drawn title bar, coloured to the theme with Mica behind the web view. B: a frameless window with a custom title bar drawn in HTML. **Recommend A.** Snap layouts, the caption buttons, accessibility and drag behave natively, and the sketches look the same either way. Use B only if a search box in the title bar becomes a goal.

## Token notes

- **One source, both themes.** Every colour is written once as `light-dark(<light>, <dark>)`. `:root { color-scheme: light dark }` follows Windows, and `[data-theme="light"]` or `[data-theme="dark"]` forces a theme. The same `color-scheme` switch fixes the dark scrollbars and form controls the review found in light mode. `light-dark()` needs Chromium 123 or later, and the WebView2 Evergreen runtime is past that. If a fixed older runtime ever matters, a build step can expand the tokens into two blocks.
- **First paint.** `index.html` gets `<meta name="color-scheme" content="light dark">`, and the background comes from `--color-window`, so the window is right before Vue mounts. After `Settings()` returns, set `data-theme` on `<html>` only when the setting is not "system".
- **Mica.** `[data-backdrop="mica"]` makes the window and pane transparent, the content layer translucent (50 % white in light, 30 % `#3a3a3a` in dark), and cards slightly translucent. Text tokens stay opaque, and contrast is measured on the composite over an assumed Mica tint range (`#e6e9ef` to `#f3f3f3` in light, `#1c1f24` to `#2a2a2a` in dark). The Mica on the board is a simulated blurred tint. Real Mica comes from the wallpaper and was not observed (no app launch). The solid fallback is the default with no attribute: window `#f3f3f3` / `#202020`, layer `#f9f9f9` / `#272727`, card `#ffffff` / `#2d2d2d`.
- **Type ramp.** Caption 12/16 (Segoe UI Variable Small), Body 14/20, BodyStrong 14/20 at 600, BodyLarge 18/24 (Text), Subtitle 20/28 at 600, and Title 28/36 at 600 (Display). Edge reported `Segoe UI Variable Text` as available during rendering, so the renders use the real font.
- **Spacing and radii.** Spacing runs 2, 4, 8, 12, 16, 24, 32, 40 and 48 px. Controls have a 4 px radius. Cards, dialogs and the page layer corner have 8 px.
- **Tertiary text** is `#636363` / `#a8a8a8`, darker than Fluent's `#8a8a8a`, so that captions pass 4.5:1. Disabled text is exempt and is never the only signal.
- **Caution** in light is `#8a5100`, darker than Fluent's `#9d5d00`, so that it passes on white cards as well as on its InfoBar.

## Contrast

Measured by `tools/contrast.py` (WCAG 2.x relative luminance) on the composited colours. Four pairs were cross-checked with `fd contrast`, and they agree: `#636363`/`#f3f3f3` 5.41, `#8a5100`/`#fff4ce` 5.86, `#a8a8a8`/`#2d2d2d` 5.79, `#0b6e63`/`#ffffff` 6.13. Body and caption text needs 4.5:1. Strokes, the focus ring and the accent fill as a non-text mark need 3:1. All 96 pairs pass. The lowest are 4.76 (success on its InfoBar, light), 4.78 (tertiary on a Mica card, dark) and 4.79 (critical on its InfoBar, light).

| Theme | Backdrop | Foreground | Surface | Fg | Bg | Ratio | Need |
|---|---|---|---|---|---|---|---|
| Light | solid | text-primary | window | `#1b1b1b` | `#f3f3f3` | 15.52 | 4.5 pass |
| Light | solid | text-primary | layer | `#1b1b1b` | `#f9f9f9` | 16.36 | 4.5 pass |
| Light | solid | text-primary | card | `#1b1b1b` | `#ffffff` | 17.22 | 4.5 pass |
| Light | solid | text-primary | card-secondary | `#1b1b1b` | `#f6f6f6` | 15.94 | 4.5 pass |
| Light | solid | text-secondary | window | `#5c5c5c` | `#f3f3f3` | 6.03 | 4.5 pass |
| Light | solid | text-secondary | layer | `#5c5c5c` | `#f9f9f9` | 6.35 | 4.5 pass |
| Light | solid | text-secondary | card | `#5c5c5c` | `#ffffff` | 6.69 | 4.5 pass |
| Light | solid | text-secondary | card-secondary | `#5c5c5c` | `#f6f6f6` | 6.19 | 4.5 pass |
| Light | solid | text-tertiary | window | `#636363` | `#f3f3f3` | 5.41 | 4.5 pass |
| Light | solid | text-tertiary | layer | `#636363` | `#f9f9f9` | 5.71 | 4.5 pass |
| Light | solid | text-tertiary | card | `#636363` | `#ffffff` | 6.01 | 4.5 pass |
| Light | solid | text-tertiary | card-secondary | `#636363` | `#f6f6f6` | 5.56 | 4.5 pass |
| Light | solid | accent-text | window | `#0b6e63` | `#f3f3f3` | 5.53 | 4.5 pass |
| Light | solid | accent-text | layer | `#0b6e63` | `#f9f9f9` | 5.82 | 4.5 pass |
| Light | solid | accent-text | card | `#0b6e63` | `#ffffff` | 6.13 | 4.5 pass |
| Light | solid | accent-text | card-secondary | `#0b6e63` | `#f6f6f6` | 5.67 | 4.5 pass |
| Light | solid | text-on-accent | accent | `#ffffff` | `#0b6e63` | 6.13 | 4.5 pass |
| Light | solid | text-on-danger | danger-fill | `#ffffff` | `#c42b1c` | 5.66 | 4.5 pass |
| Light | solid | success | success-bg | `#0f7b0f` | `#dff6dd` | 4.76 | 4.5 pass |
| Light | solid | caution | caution-bg | `#8a5100` | `#fff4ce` | 5.86 | 4.5 pass |
| Light | solid | critical | critical-bg | `#c42b1c` | `#fde7e9` | 4.79 | 4.5 pass |
| Light | solid | success | card | `#0f7b0f` | `#ffffff` | 5.44 | 4.5 pass |
| Light | solid | caution | card | `#8a5100` | `#ffffff` | 6.45 | 4.5 pass |
| Light | solid | critical | card | `#c42b1c` | `#ffffff` | 5.66 | 4.5 pass |
| Light | solid | info | card | `#005fb8` | `#ffffff` | 6.31 | 4.5 pass |
| Light | solid | text-primary | success-bg | `#1b1b1b` | `#dff6dd` | 15.06 | 4.5 pass |
| Light | solid | text-primary | caution-bg | `#1b1b1b` | `#fff4ce` | 15.65 | 4.5 pass |
| Light | solid | text-primary | critical-bg | `#1b1b1b` | `#fde7e9` | 14.59 | 4.5 pass |
| Light | solid | stroke-strong | card | `#00000073` | `#ffffff` | 3.36 | 3.0 pass |
| Light | solid | focus-outer | layer | `#1b1b1b` | `#f9f9f9` | 16.36 | 3.0 pass |
| Light | solid | accent | card | `#0b6e63` | `#ffffff` | 6.13 | 3.0 pass |
| Light | solid, system accent | accent-text | window | `#005fb8` | `#f3f3f3` | 5.68 | 4.5 pass |
| Light | solid, system accent | accent-text | layer | `#005fb8` | `#f9f9f9` | 5.99 | 4.5 pass |
| Light | solid, system accent | accent-text | card | `#005fb8` | `#ffffff` | 6.31 | 4.5 pass |
| Light | solid, system accent | accent-text | card-secondary | `#005fb8` | `#f6f6f6` | 5.84 | 4.5 pass |
| Light | solid, system accent | text-on-accent | accent | `#ffffff` | `#005fb8` | 6.31 | 4.5 pass |
| Light | mica | text-primary | window | `#1b1b1b` | `#e6e9ef` | 14.16 | 4.5 pass |
| Light | mica | text-primary | layer | `#1b1b1b` | `#f3f4f7` | 15.66 | 4.5 pass |
| Light | mica | text-primary | card | `#1b1b1b` | `#fbfcfd` | 16.77 | 4.5 pass |
| Light | mica | text-secondary | window | `#5c5c5c` | `#e6e9ef` | 5.50 | 4.5 pass |
| Light | mica | text-secondary | layer | `#5c5c5c` | `#f3f4f7` | 6.08 | 4.5 pass |
| Light | mica | text-secondary | card | `#5c5c5c` | `#fbfcfd` | 6.51 | 4.5 pass |
| Light | mica | text-tertiary | window | `#636363` | `#e6e9ef` | 4.94 | 4.5 pass |
| Light | mica | text-tertiary | layer | `#636363` | `#f3f4f7` | 5.46 | 4.5 pass |
| Light | mica | text-tertiary | card | `#636363` | `#fbfcfd` | 5.85 | 4.5 pass |
| Light | mica | accent-text | window | `#0b6e63` | `#e6e9ef` | 5.04 | 4.5 pass |
| Light | mica | accent-text | layer | `#0b6e63` | `#f3f4f7` | 5.58 | 4.5 pass |
| Light | mica | accent-text | card | `#0b6e63` | `#fbfcfd` | 5.97 | 4.5 pass |
| Dark | solid | text-primary | window | `#ffffff` | `#202020` | 16.29 | 4.5 pass |
| Dark | solid | text-primary | layer | `#ffffff` | `#272727` | 14.94 | 4.5 pass |
| Dark | solid | text-primary | card | `#ffffff` | `#2d2d2d` | 13.77 | 4.5 pass |
| Dark | solid | text-primary | card-secondary | `#ffffff` | `#292929` | 14.55 | 4.5 pass |
| Dark | solid | text-secondary | window | `#cfcfcf` | `#202020` | 10.46 | 4.5 pass |
| Dark | solid | text-secondary | layer | `#cfcfcf` | `#272727` | 9.59 | 4.5 pass |
| Dark | solid | text-secondary | card | `#cfcfcf` | `#2d2d2d` | 8.84 | 4.5 pass |
| Dark | solid | text-secondary | card-secondary | `#cfcfcf` | `#292929` | 9.34 | 4.5 pass |
| Dark | solid | text-tertiary | window | `#a8a8a8` | `#202020` | 6.85 | 4.5 pass |
| Dark | solid | text-tertiary | layer | `#a8a8a8` | `#272727` | 6.28 | 4.5 pass |
| Dark | solid | text-tertiary | card | `#a8a8a8` | `#2d2d2d` | 5.79 | 4.5 pass |
| Dark | solid | text-tertiary | card-secondary | `#a8a8a8` | `#292929` | 6.12 | 4.5 pass |
| Dark | solid | accent-text | window | `#5fd9c5` | `#202020` | 9.48 | 4.5 pass |
| Dark | solid | accent-text | layer | `#5fd9c5` | `#272727` | 8.69 | 4.5 pass |
| Dark | solid | accent-text | card | `#5fd9c5` | `#2d2d2d` | 8.01 | 4.5 pass |
| Dark | solid | accent-text | card-secondary | `#5fd9c5` | `#292929` | 8.46 | 4.5 pass |
| Dark | solid | text-on-accent | accent | `#002a23` | `#4fd1bc` | 8.25 | 4.5 pass |
| Dark | solid | text-on-danger | danger-fill | `#3b0a0f` | `#ff99a4` | 8.37 | 4.5 pass |
| Dark | solid | success | success-bg | `#6ccb5f` | `#393d1b` | 5.57 | 4.5 pass |
| Dark | solid | caution | caution-bg | `#fce100` | `#433519` | 9.03 | 4.5 pass |
| Dark | solid | critical | critical-bg | `#ff99a4` | `#442726` | 6.61 | 4.5 pass |
| Dark | solid | success | card | `#6ccb5f` | `#2d2d2d` | 6.78 | 4.5 pass |
| Dark | solid | caution | card | `#fce100` | `#2d2d2d` | 10.43 | 4.5 pass |
| Dark | solid | critical | card | `#ff99a4` | `#2d2d2d` | 6.78 | 4.5 pass |
| Dark | solid | info | card | `#60cdff` | `#2d2d2d` | 7.66 | 4.5 pass |
| Dark | solid | text-primary | success-bg | `#ffffff` | `#393d1b` | 11.31 | 4.5 pass |
| Dark | solid | text-primary | caution-bg | `#ffffff` | `#433519` | 11.92 | 4.5 pass |
| Dark | solid | text-primary | critical-bg | `#ffffff` | `#442726` | 13.43 | 4.5 pass |
| Dark | solid | stroke-strong | card | `#ffffff8b` | `#2d2d2d` | 5.20 | 3.0 pass |
| Dark | solid | focus-outer | layer | `#ffffff` | `#272727` | 14.94 | 3.0 pass |
| Dark | solid | accent | card | `#4fd1bc` | `#2d2d2d` | 7.33 | 3.0 pass |
| Dark | solid, system accent | accent-text | window | `#99ebff` | `#202020` | 12.17 | 4.5 pass |
| Dark | solid, system accent | accent-text | layer | `#99ebff` | `#272727` | 11.16 | 4.5 pass |
| Dark | solid, system accent | accent-text | card | `#99ebff` | `#2d2d2d` | 10.28 | 4.5 pass |
| Dark | solid, system accent | accent-text | card-secondary | `#99ebff` | `#292929` | 10.86 | 4.5 pass |
| Dark | solid, system accent | text-on-accent | accent | `#000000` | `#60cdff` | 11.67 | 4.5 pass |
| Dark | mica | text-primary | window | `#ffffff` | `#2a2a2a` | 14.35 | 4.5 pass |
| Dark | mica | text-primary | layer | `#ffffff` | `#2f2f2f` | 13.39 | 4.5 pass |
| Dark | mica | text-primary | card | `#ffffff` | `#3a3a3a` | 11.37 | 4.5 pass |
| Dark | mica | text-secondary | window | `#cfcfcf` | `#2a2a2a` | 9.21 | 4.5 pass |
| Dark | mica | text-secondary | layer | `#cfcfcf` | `#2f2f2f` | 8.59 | 4.5 pass |
| Dark | mica | text-secondary | card | `#cfcfcf` | `#3a3a3a` | 7.30 | 4.5 pass |
| Dark | mica | text-tertiary | window | `#a8a8a8` | `#2a2a2a` | 6.04 | 4.5 pass |
| Dark | mica | text-tertiary | layer | `#a8a8a8` | `#2f2f2f` | 5.63 | 4.5 pass |
| Dark | mica | text-tertiary | card | `#a8a8a8` | `#3a3a3a` | 4.78 | 4.5 pass |
| Dark | mica | accent-text | window | `#5fd9c5` | `#2a2a2a` | 8.35 | 4.5 pass |
| Dark | mica | accent-text | layer | `#5fd9c5` | `#2f2f2f` | 7.79 | 4.5 pass |
| Dark | mica | accent-text | card | `#5fd9c5` | `#3a3a3a` | 6.62 | 4.5 pass |

## Mapping to styles.css for the code step

The code step replaces the `:root` variables in `frontend/src/styles.css` with `tokens.css` (import it first) and rewrites each rule on the tokens. Most findings come from hard-coded hex values (`#1a2231`, `#2c3648`, `#68d6c0`, `#f4f7fb`, `#9eacc0`, `#b5c3d5`, and others), so the rule for M8.4 is that no hex value remains outside `tokens.css`.

| Today in `styles.css` | Becomes |
|---|---|
| `--app-bg`, `body` background | `--color-window` (transparent with Mica) |
| `--sidebar`, `.sidebar` | Pane: no fill (`--color-window`), no right border, width `--size-nav-pane`, rail `--size-nav-rail` below 1100 px |
| `.content` | Content layer: `--color-layer`, `--color-stroke-card` top and left border, `--radius-overlay` top-left corner |
| `--surface`, `.panel`, `.metrics article`, `.provider-result article`, `.docker-resource`, `.wsl-distribution`, `.project-card`, `.ownership-group` | `.card`: `--color-card`, 1 px `--color-stroke-card`, `--radius-overlay`, `--shadow-card`, padding `--space-lg` |
| `--surface-quiet`, nested cards (`.artifact-list li`, `.ownership-resource`, `.cache-detail-row`) | List rows inside one card, divided by `--color-stroke-divider`; group headers on `--color-card-secondary`. No cards inside cards |
| `--line` | `--color-stroke-card` (card edge) and `--color-stroke-divider` (rows) |
| `--text`, `--heading`, `h1`, `h2`, `.project-card h3` | `--color-text-primary`; `h1` uses `.type-title`, section headings `.type-body-strong`, card titles `.type-subtitle` |
| `--muted`, `.muted`, `.metrics small`, `.status` | `--color-text-secondary`; paths and small notes `--color-text-tertiary` with `.type-caption` |
| `--accent`, `button`, `.brand-mark` | `--color-accent`, `--color-text-on-accent`; only the one primary button per page is accent |
| `.secondary` | Standard button: `--color-control`, `--color-stroke-control`, `--radius-control`, height `--size-control` |
| `.danger-button` | `--color-danger-fill`, `--color-text-on-danger`, only for Danger confirmation |
| `.eyebrow` | Deleted, together with the paragraphs it labels (see `copy.md`) |
| `.nav-item`, `.nav-item.active` | Nav item: `--size-nav-item`, `--radius-control`, hover `--color-subtle-hover`, selected `--color-subtle-selected` plus the 3 x 16 px `--color-accent` pill; the icon is an SVG from `icons/16/` instead of the text glyph |
| `.sidebar-search`, `.stage`, `.activity-strip` | Removed (page filter boxes, page subtitle and per-page ProgressRing instead) |
| `.error`, `.ownership-incomplete`, `.docker-warnings`, `.provider-notice`, `.safety-lock`, `.boundary-note`, `.measurement-boundary` | `.infobar` with `info`, `success`, `caution` and `critical` variants on `--color-*-bg` and a filled status icon, plus a `.details` disclosure for raw text; boundary prose becomes one footnote line |
| `.empty-state` | `.empty`: icon in a circle, `.type-subtitle` heading, one line, one button |
| `.readonly-tag`, `.review-tag`, `.danger-tag`, `.cache-badge`, `.cache-risk-*`, `.cache-status-*`, `.cache-inuse`, `.cache-warning`, `.ecosystem-tag` | `.badge` with `safe`, `review`, `danger` and `neutral` variants. Read-only tags are removed; in use becomes a lock note under the row |
| `.cache-table`, `.history-table`, `.cache-simple-list` | List or table inside a `.card`: headers in `.type-caption` `--color-text-secondary` (no uppercase), rows of at least `--size-row`, numbers right-aligned with `tabular-nums` |
| `.cache-summary-bar` | Sticky footer bar: `--color-card`, top `--color-stroke-card`, total in `.type-subtitle` |
| `.cache-confirm`, `.removal-review`, `.network-removal-review`, `.cleanup-confirmation` | ContentDialog: `--color-flyout`, `--radius-overlay`, `--shadow-dialog`, `--color-smoke` scrim, footer on `--color-card-secondary` |
| `.cache-progress`, `.provider-loading` | Progress bar (`--color-track`, `--color-accent`) or ProgressRing |
| `.setting-field`, `.setting-toggle`, `.settings-grid` | Setting rows: text on the left, control on the right, `--size-row-tall`, grouped with `--space-2xs` gaps |
| `input`, `select`, `textarea` | `--color-control`, `--color-stroke-control`, bottom edge `--color-stroke-strong`, focus with `--focus-ring` |
| `.reduced-motion` | Already in `tokens.css`; it zeroes the `--motion-*` durations |
| `index.html` `<meta name="color-scheme" content="dark">` | `content="light dark"` |

Component names for the code step, which the board uses: `TitleBar`, `NavPane`, `PageHeader`, `InfoBar` (with Details), `Badge`, `ListCard` / `ListRow`, `SettingRow`, `ContentDialog`, `EmptyState`, `FooterBar`, `AppIcon` (reads `icons/16` or `icons/20`).

## Not checked

- The sketches were rendered headless in Edge. They were not seen in the WebView2 window: no app launch, no Mica from the real system, no title bar behaviour, no 125 % or 150 % scaling, no high-contrast theme.
- The keyboard order and the screen reader output of the new layouts.
- Whether every backend error can be mapped to a specific sentence. `copy.md` gives a generic sentence per call site and a specific one where the raw error is recognisable (SQLITE_BUSY, Windows sharing violation, Docker pipe missing).
- The 16 px icons are scaled from the 20 px drawings and snapped to a 0.25 px grid. Look at each at 100 % in the app and redraw any that blur.
