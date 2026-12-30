---
baseline_schema: "2.0"
pack: "penguin-space"
document: "useguide"
status: "draft"
updated: "2026-12-31"
code_ref: "uncommitted"
---

# Intended product interaction contract

This is the Product Goal interaction contract. M1 implements its left-navigation shell, fixture lifecycle, and partially runtime-verified Windows UAC probe. Commit `163295b` adds the minimal approved workspace-root contract plus Developer Tools workflows for Cargo, Gradle, Maven, and Playwright hermetic local browsers. The working tree adds discovery-first provider availability: only supported host providers are rendered as full cleanup cards at launch; configuration prerequisites are concise notices, unavailable tools are collapsed diagnostics, and project providers appear only after an approved root has a matching marker. It deliberately does not add a Project storage page, broad scanner, filter, analytics, or Docker cache provider. The prior M2 providers—Bun, npm, conditional pnpm, uv, Yarn Classic, NuGet HTTP cache, and Cypress binary cache—remain available.

The UAC panel's **Test Windows consent** action is a fixed no-op probe, not a cleanup request. Commit `8fc559a` disables every start action immediately while a start is pending or active, so a second click cannot surface the previous stale `already in progress` error. Commit `d0bc468` starts the bounded execution window only after Windows elevation launches. **Test cancellation** starts a delayed no-op; select **Cancel probe** while it is active. **Test timeout** outlives the fixed execution window and ends as `timed-out`. On 2026-08-12, computer-controlled acceptance against the rebuilt executable observed `Succeeded`, `Cancelled`, and `Timed-Out`, each with explicit no-cleanup wording where applicable. These controls still cannot invoke a cleanup provider or shell command.

During acceptance, automation may open the application and operate its normal window, but the operator may need to answer the secure UAC prompt manually. The acceptance runner must wait for the operator and must not cancel merely because the response takes time; that wait is now outside the execution timeout. A host configured to Never notify auto-approves `runas`, so it can verify success/cancellation/timeout but cannot provide refusal evidence. Refusal must be tested on a session configured to show the prompt, without automation changing the security setting.

## Navigation and layout

The primary left-sidebar navigation is Home, Developer Tools, Containers & WSL, Projects, History, and Settings. Wide windows show icon and text; compact windows may use icon-focused navigation. Primary navigation is never a web-style top bar.

Use horizontal desktop space deliberately: metric rows, horizontal storage bars, dense lists/tables, master-detail panes, command bars, and dialogs. Avoid giant vertical card stacks and unnecessary route transitions.

## Provider availability at launch

At launch, PenguinSpace performs bounded availability checks only; it does not measure storage, issue a cleanup plan, or remove data. **Available caches** contains supported host providers that can be inspected. **Configuration required** is reserved for detected providers that need a safe prerequisite, such as pnpm needing an explicit `storeDir`. **Unavailable on this machine** is collapsed and retains an explanatory diagnostic rather than creating large empty cards.

After a workspace root is approved, the application checks project markers before showing project provider cards. A root without `Cargo.toml`, Gradle root configuration, `pom.xml`, or `package.json` does not show the corresponding provider. A project built exclusively inside Docker can therefore have no Cargo card: host-provider discovery does not claim to inspect Cargo or build cache that exists only inside containers.

## M7 clean developer caches

The Developer tools page opens with **Scan caches** (Home offers the same button on first run, and **Review caches** after a scan). A scan inspects every host cache (this can take tens of seconds) and shows one list grouped by what getting the space back costs (**Downloads again when needed**, **Rebuilds on the next build**, **Recreated right away**), with a **Filter caches** box: checkbox, name and folder, size, what it frees, and risk. Sizes are binary values labelled KB, MB and GB, as in the File Explorer Size column: anything under 1 KB shows as **1 KB** and an empty folder as **0 KB**, never in bytes. The header (for example "15 caches on this PC · 35.7 GB") and the status a screen reader announces after a scan count the same caches, the ones found on this PC; tools that are missing are listed under **Not on this PC** and never counted in the total. **Frees** shows **Known after** (the tooltip explains) for tools that decide what to remove themselves (uv, pnpm, Cypress, pip). Each row opens to show its folders, what happens, the tool version, and in-use messages. Nothing is selected for you.

- A row whose cache a running process uses is **In use**: its checkbox is disabled with the reason, for example uv while any uv or uvx process runs, or sccache and the Cargo registry while cargo or rustc runs. Close those programs and scan again; an InfoBar at the top names them. A **Possibly in use** row (for example gopls for the Go caches) can still be selected.
- Gradle user caches and the Maven local repository are in the **Size only** group: their size is shown and they have no clean action, because neither tool has an official whole-cache clean command.
- Tools that are not installed or need setup are in the collapsed **Not on this PC** group.

The summary bar shows how many items are selected, the total of their known sizes, and how many selected items are known only after cleanup; an unknown size is never counted as zero. **Clean N caches** opens a dialog that lists exactly those items with risk, recovery and size; its **Clean N caches** button runs them one after another. A Danger item needs its own tick in the dialog. There is no select-all. Just before each item runs, the in-use check runs again; an item now in use is skipped, not forced.

**Results** show, per item, Done, Skipped (in use), or Failed with the reason, size before and after, and bytes freed, plus the total freed. These are logical bytes. **Drive free space** shows each drive before and after; it is physical free space and can include changes other programs made at the same time. Each succeeded item is recorded in History. **Scan again** starts a new review; a review can run only once.

The 0.2 single-tool cards (**Inspect one tool**) are removed in 0.3.0; every fact they showed is in the row details.
## M3.1 Docker awareness

At launch and on **Refresh Docker**, PenguinSpace performs a bounded read-only daemon inspection. If the daemon is available, **Containers & WSL** shows separate cards for images, stopped containers, BuildKit cache, custom networks, and volumes. Each card distinguishes item-count availability from daemon-reported size and reclaimable-size availability. These values describe daemon storage, not project ownership or physical Windows disk reclaim.

Volumes are marked **Stateful** because they may contain persistent data. No M3.1 card has a review, clean, prune, or delete control. If the Docker CLI is missing or the daemon cannot be reached, the surface reports that state without showing stale resource claims. Partial category failures appear as warnings and unavailable values. A future cleanup workflow must not reuse this observation surface as authorization.

Windows acceptance on `out/penguinspace-v0.1.2.exe` confirms both M3.1 states. With Docker 29.5.3 available, the surface displayed exactly five resource categories and Stateful volumes without cleanup controls. After the operator stopped Rancher Desktop, **Refresh Docker** displayed **Daemon unavailable / Docker resources were not inspected** and removed the previous cards. Rancher was later restarted for M3.2 read-only ownership evidence.

## M3.3 Docker ownership presentation

When the daemon is available, the Docker surface first retains the five daemon-wide total cards, then shows a separate **Project groups and unscoped resources** section. A project heading comes only from a valid exact `com.docker.compose.project` label. Resource names, image tags, paths, timestamps, and prefixes never move an item into a project. Resources without valid, type-consistent canonical Compose labels appear under the explicit **unscoped** heading.

Each resource row displays a backend-observed ID and current relationships: images show container references; stopped containers show their image plus network and mount counts; custom networks show container attachments; volumes show container mounts. A dash means the relationship was unavailable, not zero. If any list/inspect batch is incomplete, the surface states that the ownership snapshot is incomplete and does not claim missing resources are unscoped or unused.

**Selected Docker builder** is a separate selected-builder card. It summarizes BuildKit record, shared, mutable, and daemon-reported reclaimable flags but never assigns records to a Compose project. Every volume remains **Stateful · Danger** even when its mount count is zero. These labels and counts are observation only: there is no Review, Clean, Prune, Delete, or volume action.

Windows UAT on `out/penguinspace-v0.1.3.exe` confirms both M3.3 states. With Docker 29.5.3 available, screenshots showed separate five-category daemon totals; Compose projects `docker` with 8 resources and `penguinspacestudio` with 6; one explicit unscoped Rancher image; ID-backed zero relationship counts; all ten volumes as **Stateful · Danger**; and selected-builder metrics of 40 records, 22 shared, 5 mutable, and 40 reported reclaimable with no project attribution or cleanup controls. After Rancher Desktop stopped, **Refresh Docker** displayed daemon unavailable and removed all totals, project/unscoped, and BuildKit cards without stale observations. No stopped-container fixture was created or removed for this acceptance.

## M3.5 exact Compose network removal

An eligible custom network row shows **Remove…** (0.3.0; it was **Review exact removal**) only when the latest ownership snapshot is complete, its Compose project and network labels are canonical, attachment metadata is available, and the attachment count is zero. Selecting review triggers a new backend inspection rather than authorizing the displayed snapshot. The review panel shows the Compose project, logical network label, compact retained ID, **Review** risk, and **Reclaimed bytes: Unavailable**. It states that Compose may recreate the network and that confirmation can run only `docker network rm <retained-ID>` without force.

**Cancel** closes the confirmation surface without running removal. **Confirm exact network removal** consumes the backend-retained plan; the backend immediately rechecks exact identity, labels, and non-null zero attachments. A changed, attached, missing, malformed, or partially inspected network fails without a removal command. After an attempted command, PenguinSpace reconciles the exact ID and refreshes the full Docker awareness view. The result independently reports whether the command was attempted/completed, whether absence was verified, whether awareness refreshed, and whether history was recorded. This result remains visible when the refreshed daemon is unavailable or local history persistence fails.

Only a verified exact-ID absence is a successful network removal. No byte reclaim is displayed because Docker network removal has no meaningful storage-byte claim. A CLI error may still be reconciled as verified if the independent exact-ID check proves the network absent; the warning remains visible. Images, containers, BuildKit, volumes, multi-selection, force, system/builder prune, and frontend-supplied Docker arguments have no removal controls. No existing Docker resource was removed during automated verification; the phase uses deterministic fake-runner fixtures.

## M3.6 read-only WSL/VHDX awareness

**Refresh WSL** clears stale WSL observations and runs only backend-owned list and metadata inspection. Each distribution card shows its exact reported name, running/stopped/unknown state, and WSL version only when those fields are unambiguous. Registry, CLI, encoding, version, or file-access uncertainty appears as a warning and leaves the affected value unavailable rather than inferred.

A physical VHDX size appears only for an exact, unambiguous WSL 2 identity whose paired current-user registration supplies an absolute base path and whose exact `ext4.vhdx` can be opened as a regular non-reparse file. The displayed value is allocated Windows host bytes, not logical EOF. **Logical usage** and **Compactable** remain **Unavailable** in M3.6. A path or unknown/mismatched measurement kind cannot make the UI display bytes.

The surface is marked **Observation only** and has no action beyond refresh. It cannot start or stop a distribution, run Linux `df`, launch elevation, mount/unmount a disk, change sparse mode, optimize, compact, import/export, unregister, or claim reclaimed storage. Windows-native sparse and reparse fixtures plus the full Docker gate verify implementation behavior; installed-distribution layout and visual acceptance remain open, so the UI must not describe them as runtime-confirmed.

## M4.1 read-only project discovery

**Projects** appears only after a workspace root has been approved; without one, the surface states that PenguinSpace never scans an implicit root or the user profile. Since 0.3.0 that bounded backend pass runs when the page opens with a saved folder (and again after the folder changes); **Refresh** runs it again. It returns observations only. Projects and their detail sit side by side; below about 900 px the list and the detail take turns.

A project card is rendered only when an exact marker file was found in that directory, and it lists the markers plus the ecosystems they prove. A generated directory is listed only when its allow-list name is claimed by a marker in the same project; every artifact shows storage class, risk, recovery cost, its claiming ecosystem, and a **Size** of **Unavailable**. There is no Inspect, Review, Confirm, Clean, or delete control on this surface in M4.1.

The status badge reads **Snapshot complete** only when the root was approved, no read failed, and no bound was reached; otherwise it reads **Snapshot truncated** or **Snapshot incomplete**, and the zero-project message explicitly refuses to present the root as empty. A collapsed **Recorded and not traversed** list shows every skipped path with its reason: a reparse point that was never followed, version-control metadata, an allow-list name without a claiming marker, the depth bound, or an unreadable directory.

## M4.2 project storage measurement

Each discovered project renders as a compact card: name, ecosystems, markers, **Last modified**, a claimed-artifact count, and a **View details** toggle. Selecting it opens one shared detail panel below the grid; selecting a different project or **Close** clears whatever measurement result or error the panel was showing, so nothing from one project can appear attributed to another.

Inside the detail panel, a project with at least one claimed artifact exposes its artifact list plus **Measure logical bytes**. Measurement is a separate, explicit step: discovery alone never reads a byte.

**Exclusions for the next measurement** takes one path per line, resolved against the approved root rather than the open project. The backend rejects a pattern, a path outside the root, the root itself, and any path that runs through a reparse point. Settings may persist default exclusions; the project detail may add request-specific entries. The two lists are trimmed, deduplicated, merged only when the user explicitly starts measurement, and each accepted rule is listed with the result as either applied or as having matched nothing. Persisting a rule does not bypass backend validation or trigger a scan.

A result shows the project total and each artifact's logical bytes, file and directory counts, and **Reclaimable** as **Unavailable**. A count is labelled **Full count** only when nothing was excluded, skipped, or truncated; otherwise it reads **Excluded scope** when only rules reduced it, **Incomplete count** when a path could not be read or was not a regular file, or **Partial count** when a budget or depth bound stopped the walk. An artifact that was excluded, or whose own directory could not be read, shows **Unavailable** rather than `0 B`, because its bytes are unknown rather than zero, and it is left out of the project total with a warning.

The boundary statement is displayed with every result: measured values are logical bytes counted once per path, not physical host reclaim, because hardlinks, sparse files, and cluster size break that equivalence. There is no plan, confirmation, cleanup, or delete control on this surface in M4.2 or M4.3.

While a measurement is running, **Cancel measurement** appears beside **Measure logical bytes**. Selecting it does not error and does not discard progress: the result still appears with every byte value counted before the stop, labelled **Cancelled, partial** so it reads differently from a budget-truncated **Partial count** or a **Full count**. There is no need to wait for the fixed measurement timeout to stop a long-running count. Only one measurement runs at a time; opening a different project's detail panel while another project is still being measured shows a background-progress notice naming that project and keeps its Cancel control reachable, so a measurement never becomes unreachable just because its own panel was closed.

Each project card and each artifact, in both the discovery list and a measurement result, shows **Last modified** with the date the directory's own contents last changed. Hovering it always shows the same disclosure: it reflects modification, not reading or use. When the value is not available, it reads **Unavailable** rather than showing any date. This value never affects ordering, never appears as a badge, and is never used to suggest that a project is unused.

## Scan-to-clean flow

```text
Launch → Scan → Measure → Classify → Dashboard → Review & Clean → Cleanup plan → Confirm → Execute → Verify → Result and history
```

The application must not run cleanup as part of scanning or at launch. Home is observability and routes the user to **Review & Clean**.

M1's only runnable lifecycle is deliberately non-destructive: it scans one in-memory fixture, produces one Safe plan, requires backend confirmation, mutates no filesystem/tool state, verifies exact fixture bytes, and records history. It demonstrates the boundary only; it is not user-facing cleanup support.

The Bun card is the first real cleanup workflow. **Inspect Bun cache** detects only supported Bun 1.x installations, measures logical cache bytes, and displays the cache location plus Safe/Download consequence text. **Review Bun cleanup** reveals an explicit second-stage choice. **Cancel** must close review without executing or invalidating the displayed measurement. **Confirm and clear** may invoke the backend-owned plan; the backend rejects a missing plan or a cache path that changed after review, then remeasures logical bytes and records the outcome. The UI must never describe the logical result as physical reclaim because Bun may hardlink cache entries on Windows.

The npm card uses the same review contract for npm 10/11 but is Review/Download rather than Safe. It measures only `_cacache`, not `_logs`, npx cache, or arbitrary cache-root files. Its consequence must say that `--force` is required and future installs may download packages again. Windows acceptance must preserve the measurement when review is cancelled; real user cache deletion still requires action-time confirmation.

The pnpm card supports pnpm 11/12 and must distinguish detection from actionable support. Without an explicit absolute `storeDir`, it explains that pnpm's default stores are per disk and that project-root drive context is deferred to M4; it shows no measured size, no estimate, and no review button. With an explicit `storeDir`, it shows the versioned store's observed logical size, labels the reclaim estimate unavailable, and offers a Safe/Download review for `pnpm store prune`. Confirmation is still mandatory. After execution, the card reports the before/after difference as verified logical bytes; it must never relabel the entire pre-prune store as reclaimable.

The uv card supports uv 0.12.x. **Inspect uv cache** resolves the actual cache location and shows its total observed size, but labels the pre-prune reclaim estimate unavailable because `uv cache prune` decides what is unused. The Safe/Download consequence must disclose that prune also removes all cached centralized project environments, which will be recreated, and that future work may download packages or rebuild source distributions. Review and explicit confirmation remain mandatory. Windows acceptance detected uv 0.12.1, displayed 3.45 GiB, opened review, and cancelled with the measurement intact; the real user cache was not pruned. The common command runner suppresses child console windows; the 2026-08-13 Windows inspection observed no Windows Terminal or console flash.

The Yarn Classic card supports only version 1.x. **Inspect Yarn cache** resolves the global cache with `yarn cache dir`; **Confirm and clear** invokes only `yarn cache clean`, after revalidating that same global location. It is Review/Download because packages may need downloading again. Yarn modern cache modes are explicitly not inspected or cleaned because they can be project-local or shared and need M4 workspace scope.

The NuGet card supports .NET SDK 6 or later. **Inspect NuGet HTTP cache** lists and measures only the `http-cache` root; **Confirm and clear** invokes only `dotnet nuget locals http-cache --clear`. It is Safe/Download. Global packages, temporary resources, and plugins cache are excluded and must never be presented as part of this action.

The Cypress card supports versions 13 through 15. **Inspect Cypress cache** resolves the binary cache with `cypress cache path`, shows its total observed size, and labels the pre-prune reclaim estimate unavailable. **Confirm and prune** invokes only `cypress cache prune`, which retains the version in use while removing other cached binaries. It is Safe/Download; Cypress App Data and project dependencies remain outside this action.

## Home contract

Home shows only data already observed through an explicit domain inspection or recorded as a verified backend outcome. It reports detected host providers, observed logical storage, provider-issued reviewable estimates, verified logical reclaimed history, Safe/Review estimate breakdown, domain totals, largest consumers, top reclaim opportunities, observation freshness, and—when present—virtual-disk allocation. It does not inspect cleanup targets merely to fill a metric.

Largest consumer and largest reclaim opportunity are distinct. Unknown and unavailable values are never displayed as zero. VHDX allocated host bytes are a separate physical boundary and never join logical cache totals; compactability remains unavailable until a separately authorized implementation can prove it.

## Review and confirmation

Each cleanup row must show item/provider, current and estimated reclaimable size, risk, recovery cost, consequence, privilege requirement, and required environment/process shutdown.

- Safe: disposable data, but state the recovery cost.
- Review: source/state is retained but a rebuild or download is expected.
- Danger: never preselected; visually distinct; selected only deliberately and confirmed in a separate step that cannot be disabled by ordinary confirmation preferences.

VHDX workflows must clearly explain the distinction between cleaning data inside the environment and shrinking physical Windows host allocation. UAC requirements must be announced at planning time.

## Results, history, and tone

Results report actual outcome: before/after measurements, actual reclaimed bytes, individual actions, failures, and a refreshed state. For VHDX, report logical deletion and physical before/after separately.

The **History** page lists only backend-recorded outcomes. Each row includes completed time, provider, verified reclaimed amount, explicit measurement kind, and plan ID. The sidebar filter narrows provider/plan text without changing records. Refresh History after a verified provider, project-artifact, or Docker-network attempt; an `unavailable` measurement must stay unavailable rather than becoming `0 B` or physical reclaim.

Maintain a calm technical tone. Use factual statements such as “14.8 GB reclaimable” and consequences such as “Projects may rebuild more slowly next time.” Do not use scare tactics, health scores, boost claims, or aggressive-cleaner language.

## Settings contract

Settings currently persists theme (`system`, `dark`, or `light`), reduced motion, one approved workspace root, default project-measurement exclusions, notification-area background behavior, and start-at-Windows-sign-in. Each change is saved as soon as it is made (0.3.0); Theme is a group of three options (Light, Dark, Use Windows setting) that the arrow keys and UI Automation can set, and the window follows at once (0.3.1); when saving fails, the row shows why and the previous value returns. A rejected projects folder is explained at the field, with the backend reason under Details. Changing workspace scope invalidates retained provider plans, and all roots/exclusions are revalidated by the backend.

When **Keep running in the notification area** is off, closing the main window exits normally. When it is on, close hides the window and the tray's explicit **Quit** action ends PenguinSpace. **Start at Windows sign-in** is current-user scoped; background launch is hidden only when both preferences require it. These lifecycle behaviors are implemented but remain subject to the roadmap's native Windows acceptance gate.

The **Diagnostics** section (test cleanup on the in-memory fixture and the fixed no-op UAC probe) appears only in a debug build or when PenguinSpace is started with `--diagnostics`. It is not part of normal cleanup. No setting can disable mandatory confirmation, preselect Danger data, authorize an implicit user-profile scan, or supply a frontend cleanup command. Notifications are not yet exposed because there is no real background operation/event to notify about.

For the full page-level direction, examples, layouts, and surface list, see the preserved proposal sections 10–20 and 24–37 in [sources/PROPOSAL.md](sources/PROPOSAL.md).
