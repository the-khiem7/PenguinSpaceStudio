# PenguinSpace 0.3.0 copy deck (M8)

Every visible label, heading, notice and error in `frontend/src/App.vue`, `components/CacheCleanupPanel.vue` and `components/ProviderCard.vue`, mapped to its replacement. The sketches on the board use this copy.

## Rules

1. **Sentence case everywhere.** No uppercase block labels and no letter-spaced eyebrows. The `.eyebrow` paragraphs are removed, not restyled.
2. **No milestone names.** M1, M2, M3.5, M3.6, M4.1, M4.2 and M4.4 never appear, and neither does the sidebar footer "M5 ...".
3. **One short line per card.** A heading and at most one line under it. Boundary and safety prose moves behind a `Details` or `How sizes are counted` disclosure, or into one footnote per page.
4. **Errors follow one pattern:** a human sentence (what failed), an optional second sentence (what to do), a `Retry` button, and a `Details` disclosure holding the raw error string exactly as the backend returned it, with the `Error:` prefix stripped. They appear in a critical InfoBar next to what failed, never as pale red text.
5. **No internal values.** Do not show `measured-logical`, `estimated-logical`, `measured-physical`, `unavailable`, `project.artifact-removal`, `docker.network`, `selected-builder`, plan IDs or provider IDs. Provider IDs map to display names (the table below and `cacheDisplayNames` in `cache_cleanup_service.go`).
6. **Honest sizes, short words.**
   - **Freed** is the logical size of the files removed, measured before and after. This is the only word for a cleanup result.
   - **Drive free space** is what Windows reports for a volume. It is shown only with the note that other programs change it too.
   - **Size** is the measured size now. **Frees** is the estimate before cleaning. When there is no estimate, the cell reads `After cleanup` and never `0`.
   - **Size on C:** is used for WSL `.vhdx` files (physical file size). It is never added to cache totals.
   - **Reported by Docker** is used once per Docker block for daemon numbers.
   - "Unavailable" is replaced by `—` in number cells, with the reason in the row details.
7. **Buttons are verbs, and the count goes in the button** (`Clean 5 caches`, `Remove network`). Busy labels use an ellipsis and no full stop (`Scanning…`, not `Inspecting.`).
8. **Units.** Values keep binary math but use the File Explorer labels `KB`, `MB` and `GB`, so a number matches the folder's Properties dialog (choice 7 in the README).

## Shell

| Where | Today | M8 |
|---|---|---|
| Brand | `P` mark + `PenguinSpace` | Penguin mark icon + `PenguinSpace` in the title bar |
| Nav | `Home`, `Developer Tools`, `Containers & WSL`, `Projects`, `History`, `Settings` | `Home`, `Developer tools`, `Containers & WSL`, `Projects`, `History`, `Settings` (pinned at the bottom) |
| Nav icons | text glyphs | `icons/16/home.svg`, `developer-tools`, `containers`, `projects`, `history`, `settings` |
| Sidebar filter | `Filter current lists` / placeholder `Provider or history` | Removed from the sidebar. Each list page gets its own box: `Filter caches`, `Filter` (History) |
| Sidebar footer | `Connecting to the local service.` / `M5 desktop experience slices in progress` | Removed. While starting, the page subtitle reads `Starting…` |
| Activity strip | `PenguinSpace is updating local observations…` | Removed. Each page shows its own ProgressRing next to the subtitle |
| Window title | `<Page> � PenguinSpace` (broken character) | `<Page> - PenguinSpace` |
| Backend down | `Backend connection failed: <raw>` | InfoBar: **PenguinSpace couldn't start its local service.** `Restart PenguinSpace.` Details: raw |

## Home

| Today | M8 |
|---|---|
| eyebrow `Storage control center`, h1 `Review before reclaiming space.` | h1 `Home` |
| `Backend-owned execution` status pill | Removed |
| `Detected providers` / `{labels joined by +}` | (variant B) `Found` / `17 developer caches` |
| `Observed logical storage` / `n source(s) remain unmeasured or unavailable` | (A) hero `38.8 GB in developer caches`; (B) tile `Found` |
| `Reviewable estimate` / `Only provider-issued non-unavailable estimates` | `Safe to clean` / `Estimate, Safe items only` |
| `Verified logical reclaimed` / `Summed from local verified history` | `Freed this month` / `View history` |
| eyebrow `Observed size`, h2 `Largest consumers`, button `Inspect more` | `Largest`, link `See all` |
| `No measured storage observation yet. Inspect a provider or measure a project; PenguinSpace does not scan cleanup targets just to fill Home.` | First run hero: **Find out what your developer tools store** / `Scan measures each cache on this PC. Nothing is removed until you choose and confirm.` / button `Scan caches` |
| row kind `Developer tool · measured-logical` | `Developer cache`, `WSL disk`, `Docker`, `Project folder` |
| eyebrow `Backend plans only`, h2 `Top reclaim opportunities` | (B) `Ready to clean`, button `Review caches` |
| `No provider currently exposes a numeric reclaim estimate. Unknown is not treated as zero or as reclaimable.` | `Nothing to clean yet. Scan caches to see estimates.` |
| eyebrow `Separate physical boundary`, h2 `Virtual disks`, `View WSL` | Tile `WSL disks` / `2 disks · size on C:` (links to Containers & WSL) |
| `VHDX allocated host bytes are never added to logical cache totals. Compactability remains unavailable.` | Moved to the WSL footnote: `Size is the disk file on C:. PenguinSpace doesn't compact or change WSL disks.` |
| eyebrow `Observation freshness`, `No observation yet`, `Home aggregates only observations…` | Caption `Scanned today at 10:05` under the hero. The paragraph is removed |
| `Safe estimate` / `Needs review` | Hero line `5.44 GB is marked Safe to clean · 1 cache is in use` |

## Developer tools (cache panel)

| Today | M8 |
|---|---|
| eyebrow `Developer tools`, h1 `Available caches`, `Review and clean several developer caches at once, or inspect one tool at a time below.` | h1 `Developer tools`, subtitle `Scanned today at 10:05 · 17 caches · 38.8 GB` (or `Not scanned yet`) |
| eyebrow `All developer caches`, h2 `Clean developer caches` | Removed; the page is the panel |
| `Review measures every cache on this PC. Nothing is selected or removed until you choose and confirm.` | Empty state: **See what your developer tools store** / `Scan measures npm, pnpm, uv, Go, NuGet and other caches on this PC. Nothing is selected or removed until you choose.` |
| Button `Review caches` / `Reviewing…` / `Review again` | `Scan caches` / `Scanning…` / `Scan again` |
| `Measuring every developer cache. This can take a minute on a large drive.` | **Scanning developer caches** `npm cache` `6 of 17` / `This can take a minute on a large drive. Nothing is removed.` |
| `Reviewed 10:05 · 17 caches · 14 can be cleaned` | Page subtitle (above) |
| Columns `Cache`, `Size`, `Frees`, `Risk`, `Recovery`, `In use` | `Cache`, `Size`, `Frees`, `Risk`. Recovery becomes the group heading (grouped) or a column (flat). In use becomes a note under the row |
| Recovery `Download` / `Rebuild` / `Instant` / `State Loss` | Group `Downloads again when needed` / `Rebuilds on the next build` / `Recreated right away` / `Loses data` (row text: `Downloads again`, `Next build is slower`, `Recreated right away`, `Loses data`) |
| Risk `Safe` / `Review` / `Danger` | Same words, as badges (success / caution / critical colours) |
| Frees `Known after cleanup` | `After cleanup` |
| In use `In use` / `Possibly in use` / `No known user running` / `Not checked` | Lock note `In use. <message>` (checkbox disabled) / warning note `Possibly in use. <message>` / nothing / nothing |
| `In use: <messages>` (disabled reason) | Note under the row, plus one InfoBar for the page: **1 cache is in use.** `Close uvx.exe, then scan again.` `[Scan again]` |
| Disclosure `▸` / `▾` | `chevron-right` / `chevron-down` icon button, accessible name `Show details for npm cache` |
| Detail `What happens` / `Locations` / `Version` / `In use check` / `Note`, `No location reported` | `What happens`, `Location`, `Version`, `In use`, `Note`. Nothing is shown when a value is missing |
| `Measured only` / `PenguinSpace shows the size of these caches but has no clean command for them.` / `Size only, no clean command` | Group `Size only` / `No clean command in PenguinSpace`, badge `Size only` |
| `Not available on this PC (3)` | `Not on this PC (3)` (collapsed) |
| Status `Needs configuration` / `Not found on this PC` / `Not applicable` / `Needs a workspace folder` | `Needs setup` / `Not found on this PC` / `Not used on this PC` / `Needs a projects folder` |
| `No developer cache can be cleaned on this PC right now.` | `Nothing can be cleaned right now.` |
| Footer `Nothing selected` / `5 selected` / `About 9 GB + 1 item known after cleanup` | `Nothing selected` / `5 selected` `About 13.5 GB` `+ 1 known after cleanup` |
| `Estimates use logical size. Each cache is checked again right before it is cleaned.` | `Each cache is checked again right before it is cleaned.` |
| `Clear selection` / `Clean selected` | `Clear selection` / `Clean 5 caches` |
| Confirm h3 `Clean 5 developer caches?` | Dialog title `Clean 5 caches?` |
| `<estimate>. Each cache is checked again just before it is cleaned; anything in use is skipped, not forced.` | `About 13.5 GB, plus 1 known after cleanup.` + info line `Each cache is checked again just before it is cleaned. Anything in use is skipped, not forced.` |
| `No consequence text was reported for this cache.` | Row shows the recovery text only |
| `The in-use check reported a warning.` | `Possibly in use.` + message |
| `Confirm the Danger items` / `I have read what happens to X and want to clean it.` | Checkbox `I understand what happens to X` (shown only when a Danger row is selected); hint `Tick this to continue.` |
| `Cancel` / `Clean 5 caches` | Primary `Clean 5 caches`, close `Cancel` |
| `Cleaning 5 caches one at a time. Results appear when every item has finished.` | **Cleaning 5 caches, one at a time** `2 of 5`; rows `Freed 4.82 GB` / `Cleaning…` / `Waiting` |
| `Cleanup finished` / `<date> · took 41 s · The review is used up; review again before the next cleanup.` | Success InfoBar **Cleaned 4 caches. 8.67 GB freed.** `1 was skipped because it was in use.` `[View history]`; subtitle `Cleaned today at 10:12 · took 41 s`; button `Scan again` |
| `Freed (logical)` / `Succeeded` / `Skipped` / `Failed` | Tiles `Freed` (`Measured after cleanup`), `Skipped` (`In use when cleaning started`), `Failed` |
| Result `Succeeded` / `Skipped, in use` / `Failed` | Badge `Done` / `Skipped` / `Failed`, with the item message under the name |
| Column `Before → after` | `Before`, `After`, `Freed` columns, plus a `Total` row |
| `Freed values are logical sizes measured before and after each cache was cleaned.` | `Freed is the size of the files removed.` |
| `Drive free space` / `Physical free space reported by Windows before and after the whole run. It also moves with changes other programs made during cleanup, so it can differ from the freed total.` | Same footnote line: `Drive free space on C: went from 48.2 GB to 56.5 GB; other programs can change it too.` (per volume) |
| `Select Review caches to see sizes, risk and recovery cost for each developer cache.` | Removed (the empty state covers it) |
| Error `The cache review did not finish: <raw>` | **The scan didn't finish.** `PenguinSpace couldn't read <cache>.` (when the raw error names a provider) `[Retry]` Details: raw |
| Error `Cleanup did not run: <raw>. Review the caches again before retrying.` | **Nothing was cleaned.** `Scan again, then try once more.` `[Scan again]` Details: raw |
| Announcements (live region) | Same content in the new words: `Scan finished. 17 caches, 14 can be selected. Nothing is selected.`, `Cleanup cancelled. Nothing was changed.`, `Cleaned 4, skipped 1, failed 0. Freed 8.67 GB.` |

### Inspect one tool (ProviderCard) and provider sections

M8 recommends removing the per-provider cards (choice 3). The copy below applies if they stay.

| Today | M8 |
|---|---|
| h2 `Inspect one tool` / `Discovery checks provider availability only. Storage is measured only after Inspect.` | Removed |
| `Refresh detected tools` / `Checking…` / `Checking installed developer tools…` | Covered by `Scan again` |
| eyebrow `M2 provider slice` | Removed |
| Card titles (`Bun global module cache`, `npm managed content cache`, `pnpm configured store`, `uv global cache`, `Yarn Classic global cache`, `NuGet HTTP cache`, `Cypress binary cache`, `Cargo workspace target`, `Gradle root build output`, `Maven workspace target`, `Playwright hermetic browsers`) | `Bun global cache`, `npm cache`, `pnpm store`, `uv cache`, `Yarn Classic cache`, `NuGet HTTP cache`, `Cypress binary cache`, `Cargo target`, `Gradle build output`, `Maven target`, `Playwright browsers` |
| Card descriptions (one paragraph per provider) | One line of `What happens` in row details, for example `npm downloads packages again the next time a project installs them.` |
| `Inspect <x>` / `Inspecting…` | `Scan` / `Scanning…` |
| `Detection` / `Not detected` / `unknown` | `Version` / `Not found on this PC` / `—` |
| `Measured cache` / `No cache path scanned` | `Size` / `—` |
| `Reviewable plan` / `No plan` / `Unsupported or unavailable versions never produce a plan.` | Risk badge / `Can't clean this version` |
| `Review npm cleanup` / `Confirm npm managed content cache cleanup?` / `Confirm and clear` / `Cleaning…` | `Clean…` / dialog `Clean npm cache?` / `Clean npm cache` / `Cleaning…` |
| `<message> Logical bytes removed: 4.82 GiB.` | `Freed 4.82 GB.` |
| `<label> inspection failed: <raw>` / `<label> cleanup failed: <raw>` | **Couldn't scan npm cache.** `[Retry]` / **npm cache wasn't cleaned.** `[Retry]`, Details: raw |
| eyebrow `Detected, needs setup`, h2 `Configuration required`, `Additional configuration is required before this provider can inspect storage.` | Row in `Not on this PC`: `<name> · Needs setup` + backend message in details |
| `Unavailable on this machine (n)` / `These providers are not rendered as cleanup cards because…` | `Not on this PC (n)`; the sentence is removed |
| `No available provider matches the current filter.` / `No supported provider is ready to inspect on this host.` | `No cache matches "<filter>".` / `No supported developer tool was found on this PC.` |
| `Developer tool discovery failed: <raw>` | **Couldn't check which developer tools are installed.** `[Retry]` Details |

## Containers & WSL

| Today | M8 |
|---|---|
| eyebrow `M3.5 · Exact network lifecycle`, h1 `Docker resource ownership and network review` | h1 `Containers & WSL`, subtitle `Read only, except removing an unused Compose network`, section `Docker` |
| `Daemon totals stay separate from exact Compose-label grouping. Only one canonically labeled…` | Disclosure `How sizes are counted` on the Docker status row |
| `Refresh Docker` / `Inspecting…` / `Refresh WSL` | One `Refresh` for the page, busy `Refreshing…` |
| `Checking Docker daemon, ownership labels, and relationships…` | ProgressRing + `Checking Docker…` |
| `Daemon available` / `Docker 27.3.1 · linux/amd64` | **Docker is running** / `Docker 27.3.1 · linux/amd64` |
| `Daemon unavailable` / `Docker resources were not inspected` / raw daemon message | Caution InfoBar **Docker Desktop isn't running.** `Start it, then select Retry.` `[Retry]` Details: daemon message |
| `Docker awareness failed: <raw>` | **Couldn't read Docker.** `[Retry]` Details |
| eyebrow `Daemon-wide`, h3 `Resource totals`, tag `Observation only` | Tiles without a heading; footnote `Sizes are reported by Docker` |
| Resource tile `items` / `daemon size` / `reported reclaimable`, tag `Read-only`, `Stateful · Danger`, boundary paragraph | Value = size; caption `23 images · 6.8 GB unused`; volumes badge `Holds data`; paragraph moves into the disclosure |
| eyebrow `Canonical Compose labels`, h3 `Project groups and unscoped resources`, tag `ID-backed` | `Compose projects` |
| `Ownership snapshot is incomplete. Missing inspect results are not treated as unscoped resources or zero relationships.` | Caution InfoBar **Some Docker objects couldn't be read.** `Counts may be incomplete.` Details |
| `Explicit boundary` / `unscoped` / `Compose project` / `n resources` | `Not in a Compose project` / project name / `3 containers · 1 volume · 1 network` |
| `No resources lack a valid canonical Compose project label.` / `No unscoped resources were available in this partial snapshot.` | `None` / `None found, but the list may be incomplete` |
| Resource kind + name + short ID + `service: db` + relationship counts | Name, caption `Container · running` / `Volume · used by 1 container` / `Network · no containers attached`. The ID goes in details |
| `Review exact removal` / `Re-inspecting…` | `Remove…` / `Checking…` |
| eyebrow `Review · exact ID only`, h3 `Remove web-shop_default?` + `Compose project`, `Network label`, `Retained network ID`, `Reclaimed bytes: Unavailable` | Dialog **Remove network web-shop_default?** `Project`, `Network ID`, `Containers: None attached`, `Frees: No disk space; removes clutter` |
| `Confirmation triggers one immediate label and attachment re-inspection, then only docker network rm <retained-ID>. No force flag is available.` | `PenguinSpace checks the labels and attachments again, then removes this network ID only.` + disclosure `Command` |
| `Cancel` / `Confirm exact network removal` / `Removing and verifying…` | `Cancel` / `Remove network` / `Removing…` |
| `Removal verified` / `Removal needs follow-up` + `Command attempted: yes · …` | Success InfoBar **Network removed.** / critical **The network wasn't removed.** `<message>` `[Retry]` Details: failure + the four yes/no flags |
| `Docker network review failed: <raw>` / `Docker network removal failed: <raw>` | **Couldn't check the network.** / **Couldn't remove the network.** `[Retry]` Details |
| Builder `selected-builder` / `cache records`, `shared records`, `mutable records`, `reported reclaimable`, tag `No project attribution` | Tile `Build cache` / `312 records · 1.1 GB unused`; the rest in the disclosure |
| eyebrow `M3.6 · Read-only discovery`, h2 `WSL distributions and backing VHDX files` + paragraph | Section `WSL` |
| `Checking WSL registrations, state, version, and backing-disk metadata…` | ProgressRing + `Checking WSL…` |
| `WSL available` / `n registered distributions` / `WSL unavailable` / `No WSL metadata inspected` | Rows only / caution InfoBar **WSL isn't installed or didn't answer.** `[Retry]` Details |
| `WSL awareness failed: <raw>` | **Couldn't read WSL.** `[Retry]` Details |
| `No registered WSL distributions were reported.` | `No WSL distributions on this PC.` |
| Distribution tile `WSL version`, `Physical VHDX size`, `Logical usage: Unavailable`, `Compactable: Unavailable`, path, message, tag `Observation only` | Row: name, `Running · WSL 2`, size, path as a caption. Unknown values are not listed |
| `No mutation path` / `PenguinSpace does not start or stop a distribution, run Linux commands, mount a disk, change sparse mode, optimize, compact, or claim physical reclaim in M3.6.` | Footnote `Size is the disk file on C:. PenguinSpace doesn't compact or change WSL disks.` |
| Warnings list | Caution InfoBar per warning group, details hold the list |

## Projects

| Today | M8 |
|---|---|
| eyebrow `M4.1 discovery · M4.2 measurement`, h1 `Projects below the approved root` + paragraph | h1 `Projects`, subtitle `D:\work · 5 projects` |
| `Refresh projects` / `Discovering…` | `Refresh` / `Refreshing…`. Discovery runs on page open when a folder is saved (M8.4) |
| `Approve a workspace root in Settings to discover projects. PenguinSpace never scans an implicit root or the user profile.` + `Open Settings` | Empty state **Choose a projects folder** / `PenguinSpace looks for projects only inside the folder you choose, for example D:\work.` / `Choose folder` |
| `Reading project markers and claimed generated directories…` | ProgressRing + `Looking for projects…` |
| `Project discovery failed: <raw>` | **Couldn't look for projects.** `[Retry]` Details |
| `Snapshot complete` / `Snapshot truncated` / `Snapshot incomplete` + `n project(s) · n claimed generated director(ies)` | Subtitle `D:\work · 5 projects`; truncated or incomplete adds a caution InfoBar **Not every folder could be read.** `The list may be incomplete.` Details |
| `No marker-backed project was found below the approved root.` / `…this snapshot is incomplete, so the approved root cannot be presented as empty.` | `No projects found in D:\work.` / `No projects found so far, but some folders couldn't be read.` |
| `approved root` / relative path, tag `Observation only`, ecosystem tags + marker codes | Caption `Node.js · 3 folders`; markers in detail (`package.json`) |
| `Last modified: Aug 18` (title: `Last modified reflects when this directory's contents last changed, not when it was last read or used.`) | `changed Aug 18`, tooltip `When the folder's contents last changed, not when it was last used` |
| `No allow-listed generated directory is claimed by this project's markers.` / `3 claimed generated directories` | `No generated folders` / `3 folders` |
| `View details` / `Viewing details` / `Close` | Row selection (variant A) or row click (variant B); no Close button |
| eyebrow `Project detail · …`, h3 name, `Ecosystems`, `Markers`, `Last modified`, `Absolute path` | Title `web-shop`, caption `D:\work\web-shop · package.json · changed Aug 18` |
| `…so there is nothing to measure here.` | `No generated folders to measure.` |
| Artifact `review-tag: Review · Rebuild`, `Storage class`, `Claimed by`, `Size: Unavailable`, boundary | Row: name, `Rebuilds: npm install restores it · changed Aug 18`, size or `—` |
| `Review removal` / `Reviewing…` | `Remove…` / `Checking…` |
| `Measure logical bytes` / `Measuring…` / `Cancel measurement` / `Cancel web-shop measurement` / `Cancelling…` | `Measure` (accent the first time) / `Measuring…` / `Cancel` / `Cancel web-shop` / `Cancelling…` |
| Tooltip `Waiting for the measurement of X to finish or be cancelled` | `Measuring X. One project at a time.` |
| `Counting exact logical bytes; this can take a while on a large dependency tree. Use Cancel measurement above to stop early.` | **Measuring web-shop** / `Large node_modules folders can take a while.` |
| `Cancelling; the partial count gathered so far will still be shown.` | `Cancelling. The count so far will be shown.` |
| `Measuring X in the background; only one measurement runs at a time.` | `Measuring X. One project at a time.` |
| eyebrow `M4.2 · Measurement scope`, h4 `Exclusions for the next measurement`, tag `Not persisted` + paragraph | Disclosure `Skip when measuring (2)`; inside: textarea + `One folder per line, relative to D:\work. Skipped folders aren't counted.` + `Only for the next measurement` |
| `No exclusion is applied; measurement will count every readable regular file.` / `n exclusion(s) will be sent…` | `Nothing skipped` / `2 folders skipped` |
| eyebrow `Measured`, h4 `Measured logical bytes for web-shop` + tag `Full count` / `Partial count` / `Cancelled, partial` / `Incomplete count` / `Excluded scope` | Big number `1.84 GB` + caption `In 3 folders · full count · measured today at 10:20` (`partial count`, `stopped early`, `some files couldn't be read`, `some folders skipped`) |
| `Project total (logical)` / `Reclaimable` / `Artifacts measured` | The big number; the per-folder sizes are the reclaimable part |
| Per artifact `Logical bytes`, `Files · directories`, `Reclaimable`, `Last modified` | Size column; file counts in row details |
| Skip kinds `Reparse point, not followed` / `Version-control metadata` / `Generated name without a claiming marker` / `Depth bound reached` / `Unreadable` / `Excluded by rule` / `Not a regular file` | `Link, not followed` / `Git folder` / `Not claimed by a project file` / `Too deep` / `Couldn't read` / `Skipped by you` / `Not a file` |
| Exclusion result `Applied; its bytes are not in the total` / `Matched nothing in this project` | `Skipped` / `Not found in this project` |
| `Recorded and not traversed (n)` / `These paths are listed for honesty. A skipped path is never treated as empty, absent, or reclaimable.` | `Not counted (n)` / `These folders were not counted. They are not treated as empty.` |
| **`No project cleanup path` + boundary paragraph** | **Removed** (it contradicted `Remove…`, M8.4) |
| eyebrow `M4.4 · Review exact removal`, h4 `Remove node_modules?`, `Method: Filesystem removal (no tool-native command)`, `Recovery cost`, `Measured before`, `Path` + two paragraphs | Dialog **Remove node_modules?** `Frees about 1.21 GB` · `Rebuilds: npm install restores it` · path caption · info line `PenguinSpace checks this folder again, then deletes only this folder.` |
| `Cancel` / `Confirm exact removal` / `Removing and verifying…` | `Cancel` / `Remove folder` / `Removing…` |
| `Removal verified` + flags + `Reclaimed: X (logical only, not physical host reclaim)` | Success InfoBar **node_modules removed. 1.21 GB freed.** |
| `Removal needs follow-up` + raw failure | Critical InfoBar **node_modules wasn't fully removed.** `A program is using a file in it. Close programs that use web-shop, then try again.` `[Try again]` Details: raw error + flags. The in-use sentence is shown only when the raw error is a Windows sharing violation; otherwise `Some files couldn't be deleted.` |
| `Removal review failed: <raw>` / `Removal failed: <raw>` | **Couldn't check the folder.** / **Couldn't remove the folder.** `[Retry]` Details |
| `Project measurement failed: <raw>` / `Cancel request failed: <raw>` | **Couldn't measure web-shop.** `[Retry]` / **Couldn't cancel the measurement.** Details |

## History

| Today | M8 |
|---|---|
| eyebrow `Local verified outcomes`, h1 `Cleanup history`, paragraph about measurement kinds | h1 `History`, subtitle `Cleanups confirmed on this PC` |
| `Refresh history` / `Refreshing…` | `Refresh` / `Refreshing…` |
| `Reading local SQLite history…` | ProgressRing + skeleton rows |
| `History could not be loaded: Error: list cleanup history: database is locked …` | **History couldn't be loaded.** `Another PenguinSpace window may be using it.` (only for SQLITE_BUSY) `[Retry]` Details: raw |
| `No verified cleanup outcome has been recorded yet.` | Empty state **No cleanups yet** / `Cleanups you confirm show up here with what they freed.` / `Go to Developer tools` |
| `No history record matches the current filter.` | `No cleanup matches "<filter>".` |
| Columns `Completed`, `Provider`, `Verified reclaimed`, `Measurement`, `Plan` | `What`, `Date`, `Freed` |
| `measured-logical` / `unavailable` / plan ID | Not shown. Unmeasured rows read `No size` |
| `project.artifact-removal`, `docker.network` | `billing › target · project folder`, `web-shop_default · Docker network` |
| `8/20/2026, 10:12:04 AM` | `Today, 10:12`, `Yesterday`, `Aug 18`, with the full date in a tooltip |
| (none) | Totals `Freed this month`, `Freed in total`; footnote `Freed is the size of the files removed. Drive free space can change by a different amount.` |

## Settings

| Today | M8 |
|---|---|
| eyebrow `Local application preferences`, h1 `Settings`, `Save settings` / `Saving…` | h1 `Settings`; each change is saved as it is made (choice 8). On failure an InfoBar appears at the row |
| `Theme` / `Use Windows preference`, `Dark`, `Light` / `Applied after Save; system follows the Windows preference observed when the app loads.` | `Theme` / `Use Windows setting`, `Light`, `Dark` / `Changes apply right away` |
| `Reduce motion` / `Disables smooth scrolling and non-essential transitions.` | `Reduce motion` / `Turns off animations` |
| `Keep running in the notification area` / `Closing the main window hides it; use the tray menu's explicit Quit action to end PenguinSpace.` | Same title / `Closing the window hides it. Quit from the tray icon.` |
| `Start at Windows sign-in` / `Uses the current-user Wails autostart registration. When background mode is enabled, sign-in starts with the window hidden.` | `Start when I sign in` / `Starts hidden when the option above is on` |
| `Approved workspace root` / `Absolute project path` / `Project providers and discovery stay scoped to this backend-validated root. Clear the field to disable project scanning.` | `Projects folder` / `PenguinSpace looks for projects only inside this folder.` / value + `Change…`; clearing is `Remove folder` in the Change flyout |
| `Default project measurement exclusions` / `One path relative to the approved root per line` / long note | `Skip when measuring` / `2 folders, relative to the projects folder` (expander with the textarea) |
| `Confirmation is always required. No setting can auto-select Danger data, bypass review, or provide frontend-owned cleanup commands.` | About row caption `Every cleanup asks you first. Danger items are never preselected.` |
| `Settings saved locally.` | Not shown (auto-save). Optional: none |
| `Settings could not be loaded: <raw>` / `Settings could not be saved: <raw>` | **Settings couldn't be loaded. Defaults are in use.** `[Retry]` / **Couldn't save this change.** `[Retry]` Details |
| Rejected root (today at the page bottom) | At the field: `Your user folder is too wide. Choose the folder that holds your projects.` + Details: raw (the sentence depends on the backend reason; fallback `PenguinSpace can't use this folder.`) |
| `Approved: D:\work` / `No workspace root approved.` | The row value / `Not set` |
| `Matching project providers are shown with the other developer tools.` etc. | Removed |
| `Advanced diagnostics` with `M1 vertical slice`, `Fixture cache lifecycle`, `Run safe fixture`, lifecycle steps, `Safety contract` list, `Windows UAC probe` and its four buttons | Removed from the release UI (choice 9) |
| (none) | About: `PenguinSpace 0.3.0`, link `Source` |
