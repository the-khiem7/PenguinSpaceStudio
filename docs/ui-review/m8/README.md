# PenguinSpace 0.3.1 (M8) headless UI gallery

The real `frontend/src` at the M8 commit, built with Vite where `src/backend.ts` resolves to the typed mock [`harness/mock-backend.ts`](harness/mock-backend.ts) (`satisfies typeof backend`, `tsc` passes), and rendered in headless Microsoft Edge by [`harness/shoot.py`](harness/shoot.py). en-US, UTC, clock fixed at 2026-12-31 10:30. Fake data only (`C:\Users\dev\...`, `D:\work\...`). The mocks show what the frontend draws for the data they return; they do not prove the live Go backend, the WebView2 window, Mica or the Windows title bar.

- Gallery page: [`index.html`](index.html) (open from disk), state list with per-shot checks: [`gallery.json`](gallery.json)
- 68 WebP shots in [`shots/`](shots/): 26 states at 1440 x 900 in light and dark, and the six main pages plus the cleanup dialog and Home first run at 1008 x 700 in light and dark. Light and dark come from the Windows colour scheme (`prefers-color-scheme`) with the Theme setting on "Use Windows setting", so the shots also prove the `light-dark()` tokens follow the system.

## Automatic check

For every shot `shoot.py` reads the visible text (`document.body.innerText`; closed Details are not visible) and fails on a milestone name (`M1`…`M8.6`), a provider ID (`npm.global-cache`), a measurement kind (`measured-logical`, `unavailable`), a plan or object ID, or raw error text (`Error:`, `SQLITE_BUSY`, `exited with status`, `being used by another process`, `error during connect`, `home directory`). It also fails on an `.eyebrow` element, horizontal overflow of a page, and any page script error. **Result: 68 shots, 0 problems.** Raw errors exist only inside the closed Details disclosure of each error InfoBar.

## 0.3.1 re-shoot

After the product-level slot on v0.3.0, four defects were fixed and only the states they touch were shot again (20 shots): `dev-scanning`, `dev-list`, `dev-details`, `dev-dialog` and `dev-results` (header and screen-reader status both count "caches on this PC"; 36 px between the Frees value and the Risk badge; a 228-byte After value now reads `1 KB`), and `settings` and `settings-root-error` (Theme is a radio group; About 0.3.1). The mock leaves 228 bytes in the Go build cache after cleanup and skips the Bun cache instead, so the results table shows the small-size case. The other 48 shots are from 0.3.0 and unchanged by the fixes. Text check after the re-shoot: 68 shots, 0 problems.

## Shots

| State | What it shows | Files |
|---|---|---|
| home-starting | Ring and skeletons while the local service starts (loading) | `home-starting-{light,dark}` |
| home-first-run | Empty profile: one hero with Scan caches, Containers and Projects rows | `home-first-run[-1008]-{light,dark}` |
| home-typical | Hero with cache total, Safe estimate and in-use count; Freed this month, WSL disks, Projects tiles; Largest list | `home-typical[-1008]-{light,dark}` |
| dev-first-run | Developer tools before the first scan (empty) | `dev-first-run-{light,dark}` |
| dev-scanning | Scan in progress (loading) | `dev-scanning-{light,dark}` |
| dev-list | Grouped by recovery cost, Filter caches box, three caches picked by the user, uv in use (lock note and caution InfoBar), sccache possibly in use, `Known after` in Frees, Size only group, Not on this PC | `dev-list[-1008]-{light,dark}` |
| dev-details | A row with What happens, Getting it back, Location, Version | `dev-details-{light,dark}` |
| dev-dialog | Cleanup review as a ContentDialog, Cancel focused | `dev-dialog[-1008]-{light,dark}` |
| dev-cleaning | Cleaning, one at a time | `dev-cleaning-{light,dark}` |
| dev-results | Success InfoBar, Freed/Skipped/Failed tiles, per-cache table with Total, drive free space footnote | `dev-results-{light,dark}` |
| dev-scan-error | Critical InfoBar: sentence, Retry, Details (error) | `dev-scan-error-{light,dark}` |
| containers | Docker running, resource tiles, Compose projects with web-shop open, WSL disks | `containers[-1008]-{light,dark}` |
| containers-loading | Checking Docker and WSL (loading) | `containers-loading-{light,dark}` |
| containers-docker-off | Caution InfoBar "Docker Desktop isn't running." with Retry (error) | `containers-docker-off-{light,dark}` |
| containers-network-dialog | Remove an unused Compose network | `containers-network-dialog-{light,dark}` |
| projects-no-root | No projects folder (empty) | `projects-no-root-{light,dark}` |
| projects-loading | Discovery running on page open (loading) | `projects-loading-{light,dark}` |
| projects | List and detail side by side, web-shop measured next to the Measure button | `projects[-1008]-{light,dark}` |
| projects-measuring | Measuring with Cancel | `projects-measuring-{light,dark}` |
| projects-removal-blocked | Folder removal stopped by a file in use: sentence, Try again, Details (error, in use) | `projects-removal-blocked-{light,dark}` |
| history | What, Date, Freed; this month and total tiles | `history[-1008]-{light,dark}` |
| history-empty | No cleanups yet (empty) | `history-empty-{light,dark}` |
| history-loading | Loading | `history-loading-{light,dark}` |
| history-error | "History couldn't be loaded." with the SQLITE_BUSY sentence, Retry, Details (error) | `history-error-{light,dark}` |
| settings | Setting rows saved as they change, Theme as a radio group, About 0.3.1, no diagnostics | `settings[-1008]-{light,dark}` |
| settings-root-error | Rejected projects folder shown at the field | `settings-root-error-{light,dark}` |

## Findings from [the 0.2 review](../README.md) and their state

| Finding | State in 0.3.0 | Shots |
|---|---|---|
| 1. Inspect results never appear (Developer Tools) | Fixed in M7; M8 removes the per-tool cards (choice 3), the list holds every fact | dev-list, dev-details |
| 2. Light theme broken | Fixed: every colour is a `light-dark()` token; no hard-coded dark values in components | every `-light` shot |
| 3. Theme applies late, dark flash | Fixed in code: `color-scheme: light dark`, first-paint colours in `index.html`, a forced theme passed in the window URL, window colour from the theme. The flash itself needs the Windows slot to observe | home-starting-light |
| 4. Wall of text, milestone names | Fixed: one line per card, prose behind disclosures, no milestone names (checked) | all |
| 5. No hierarchy of actions | Fixed: one accent button per page, Danger confirm uses the critical fill | all |
| 6. Raw internal values | Fixed: no measurement kinds or IDs (checked) | history, containers |
| 7. Raw error strings | Fixed: InfoBar with sentence, Retry and Details | dev-scan-error, history-error, projects-removal-blocked, containers-docker-off, settings-root-error |
| 8. Text-glyph icons | Fixed: own SVG sprite from `docs/design/m8/icons` | all |
| 9. No window chrome integration | In code: Windows-drawn title bar following the theme, Mica (Windows 11 22H2+) with solid fallback. Not visible in a headless browser | none |
| Projects empty until Refresh | Fixed: discovery runs when the page opens with a saved folder | projects-loading, projects |
| "No project cleanup path" beside "Review removal" | Fixed: the notice is removed | projects |
| Measure result far below the button | Fixed: result next to Measure in the detail pane | projects |
| History internal IDs | Fixed: What, Date, Freed | history |
| Settings Save button, diagnostics visible, error far from field | Fixed: saved on change, diagnostics only in a debug build or with `--diagnostics`, error at the field | settings, settings-root-error |

## Deviations from the sketches

- No select-all checkbox in the list header or footer: selection stays per item (decision D1, no preselection).
- Scanning and cleaning show an indeterminate bar without "6 of 17" or per-item progress, because `ReviewCacheCleanup` and `ExecuteCacheCleanup` return once.
- No Copy details button and no Source link (no clipboard or browser launch from the UI); the Details disclosure holds the raw error.
- History rows name the kind only for Docker networks and project folders (`Docker network`, `Project folder`); the history record has no object name.
- The projects folder is changed in an inline editor, not a flyout or a folder picker.
- The Frees column says `Known after` (owner wording change) instead of `After cleanup`.

## Rebuild

```
$env:GALLERY_OUT = "$env:TEMP\ps-m8-gallery\dist"
cd frontend; bunx vite build --config ../docs/ui-review/m8/harness/vite.gallery.mjs; cd ..
uvx --from playwright --with pillow python docs/ui-review/m8/harness/shoot.py $env:GALLERY_OUT docs/ui-review/m8
```

Add a comma-separated list of state ids as a third argument to shoot only those states again and keep the other shots and records.

Not checked: the live backend, the WebView2 window, Mica, the title bar, 125 %/150 % scaling, high contrast, keyboard order and screen-reader output.
