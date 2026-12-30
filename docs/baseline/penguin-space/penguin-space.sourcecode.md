---
baseline_schema: "2.0"
pack: "penguin-space"
document: "sourcecode"
status: "active"
updated: "2026-12-31"
code_ref: "uncommitted"
---

# Architecture and implementation

The M1 bootstrap is implemented in commit `5ba3fe8`. `main.go` hosts the Wails application, `AppService` exposes typed bindings, `internal/core` owns provider lifecycle models, and `internal/history` persists verified outcomes. Eleven developer-tool provider slices are implemented through commit `163295b`; later M3/M4 commits add Docker, WSL, project discovery/measurement/removal, and versioned packaging. The 2026-08-25 working tree begins M5 with the adaptive navigation shell, honest Home aggregation, History, persistent Settings, and native tray/background/autostart wiring described below. This is an uncommitted checkpoint, not a release-complete architecture claim.

The M1 elevation continuation is implemented in `6ee788d`, with controlled probe modes/UI pending state in `8fc559a` and the consent/execution timing fix in `d0bc468`. `internal/elevation` owns a fixed `m1.elevation.probe` request contract, persistence, helper execution, and a status controller. `elevation_launcher_windows.go` launches the current executable through the Windows `runas` verb; `elevated_helper.go` accepts only `--elevated-helper --elevation-request-id <opaque-id>`, then loads and validates the stored request. The only allow-listed action is a no-op probe. The UI exposes exactly three modes: `consent` has no delay, `cancellation-test` waits for half of the fixed operation window, and `timeout-test` deliberately waits 250 ms beyond that window so timeout wins without an equality race. It passes Wails-generated `ProbeMode` values, sets a local pending state before the asynchronous start returns, and disables competing starts. No provider command, cleanup path, or arbitrary process is represented in the contract.

Contract version 2 separates request creation from execution activation. `NewRequest` records creation time and the allow-listed duration but no execution deadline. After synchronous `Launcher.Launch` returns successfully, `Controller.run` calls `Activate`, atomically persists `ExecutionStartedAt` and `ExecutionDeadline`, and starts its timer against that deadline. An elevated helper that wins the process-start race polls the request for up to five seconds until activation is published. Regression tests simulate consent taking longer than the execution timeout and prove that both immediate success and timeout begin after consent. Full Docker verification/build passed; Windows acceptance observed success, cancellation, timeout, and the full visible fixture lifecycle. Explicit UAC refusal remains unverified only because the current host's Never notify setting auto-approves `runas`.

The M2 implementation has the generic core `Provider` interface, an `AppService` registry, backend plan map, and eleven real providers: Bun 1.x, npm 10/11, conditional pnpm 11/12, uv 0.12.x, Yarn Classic 1.x, .NET SDK 6+ NuGet HTTP cache, Cypress 13–15 binary cache, Cargo 1.70+ workspace target, Gradle 8/9 root build output, Maven 3/4 workspace target, and Playwright 1.40+ hermetic local browsers. `internal/providers/common` centralizes command execution, broad-path rejection, symlink-safe traversal, overflow checks, path equality, Windows child-process creation with `CREATE_NO_WINDOW`, and workspace-root/target validation. `internal/providers/managedcache` supplies the fixed lifecycle guard used by the global-cache slices. `internal/providers/projectcleanup` applies the same confirmation, backend-plan, same-path, and before/after measurement rules to a single approved workspace root. `SetWorkspaceRoot` validates and stores one temporary regular-directory root; a changed root invalidates reviewed project plans. Cargo invokes only `cargo clean --manifest-path`; Gradle only its regular root wrapper `:clean`; Maven only `mvn -f pom.xml clean`; Playwright only local hermetic browser uninstall with `PLAYWRIGHT_BROWSERS_PATH=0`. None receives a frontend cleanup target, touches user-home tool storage, or implements general M4 discovery.

```mermaid
flowchart LR
  UI[Vue desktop UI] --> Domain[Go domain models]
  Domain --> Detect[Detection and scanner engine]
  Domain --> Provider[Provider implementations]
  Provider --> Plan[Cleanup planning engine]
  Plan --> Review[Review and confirmation]
  Review --> Execute[Cleanup executor]
  Execute --> Verify[Verification engine]
  Verify --> History[History and diagnostics]
  Provider --> Native[Official CLIs or APIs]
  Detect --> Files[Windows filesystems, projects, Docker, WSL]
```

## Boundary rules

- Vue renders provider, category, action, risk, recovery-cost, size, progress, and history domain models. It does not own raw shell commands.
- A provider owns detection, inspection, estimate, plan, execution, verification, version-aware semantics, and user-facing consequence data for one ecosystem.
- The planning engine creates explicit reviewable actions before any destructive operation begins.
- The executor handles cancellation, timeout, logs, errors, elevated operations, and partial completion.
- The verification engine remeasures provider state and physical disk state when meaningful, then records actual outcomes.
- Docker resource classes and virtual disks are not treated as interchangeable cache locations.

## Build-environment boundary

Side phase H replaces Docker-driven contributor development with a Windows-native Wails workflow and removes the legacy Docker files plus every script wrapper. The documented one-time `GOBIN=.tools/bin go install ...@v3.0.0-beta.6` bootstrap creates an ignored project-local CLI; `Taskfile.yml` requires Go `1.26.1`, Bun `1.3.13`, and the executable's embedded Wails module metadata before every task. This leaves the global beta.8 CLI used by Remotune untouched and does not change PenguinSpace's pinned Wails Go module or frontend runtime.

The frontend contract is Vue 3 + TypeScript + Vite, using pinned Bun `1.3.13` as the only JavaScript package manager and script runtime. The repository commits `bun.lock` only; it does not introduce a Node/Corepack requirement or competing JavaScript lockfile. The frontend source includes `src/vite-env.d.ts`, with the `vite/client` reference and a `*.vue` module declaration, so the Bun-created Vue template type-checks reliably.

`Taskfile.yml` owns `toolchain:check`, `dev`, `bindings`, `frontend:build`, `verify`, and `windows:portable` directly through `.tools/bin/wails3.exe`. `dev` runs Wails with `-port 9246`; `build/config.yml` starts frozen Bun installation, Vite HMR, binding regeneration, a CMD-native `go build`, and `build/dev/penguinspace-dev.exe`. `verify` runs frozen Bun installation, binding generation, Vue type-check/build, `gofmt`, `go vet ./...`, `go test ./... -count=1`, and a native production build at `build/verify/penguinspace.exe`. `windows:portable` reads the semantic version from `build/config.yml`, writes `out/penguinspace-v<version>.exe`, and refuses an existing destination. The old Docker/Compose/scripts workflow is removed; Git and baseline history preserve its prior evidence.

## M5 desktop shell, settings, and native lifecycle

`frontend/src/App.vue` keeps existing domain state alive while rendering one active page at a time through a six-item left navigation model. `navigate` changes page identity, updates the document title, waits for Vue rendering, and focuses that page's heading. `aria-current`, labelled search/forms, focus-visible styling, a global busy strip, and CSS breakpoints provide the accessibility and adaptive-shell baseline. `ProviderCard` emits completed inspection and cleanup observations to the parent so Home can aggregate already-requested provider data without launching extra scans. Docker, WSL, project measurement, and history remain separate typed sources; Home distinguishes logical observations, provider-issued estimates, verified history, and physical VHDX allocation before ranking or summing anything.

`internal/core.AppSettings` owns theme, workspace root, project exclusions, reduced motion, background mode, and sign-in startup. `internal/settings.Store` persists schema `1` JSON below the Windows roaming AppData directory, normalizes theme and exclusion rules, writes a protected temporary file, syncs it, and replaces the destination atomically. Windows uses `MoveFileExW` with replace-existing and write-through semantics; other platforms use `os.Rename`. Missing settings return explicit defaults, including a non-null empty exclusion array. `AppService.Settings` clones slices before crossing the Wails binding, and `SaveSettings` revalidates the workspace root, applies Wails autostart, persists settings, rolls autostart back on persistence failure where possible, updates active scope, and invalidates retained provider plans. Saved exclusions are merged in Vue with request-specific entries, then the existing backend measurement validation remains authoritative.

`main.go` configures the Wails window with a 720×600 minimum and creates a system tray through the pinned `v3.0.0-beta.6` manager. Tray actions call only Show, Hide, and explicit Quit. A window-closing hook cancels close and hides the window only when background mode is saved and Quit was not explicitly requested. `--background` starts hidden only under that same saved preference, preventing a command-line argument from silently enabling background behavior. Start-at-sign-in uses Wails' current-user autostart manager with identifier `PenguinSpace` and adds `--background` only when background mode is also enabled. There is no timer-driven scan, cleanup, or notification producer.

History remains in schema-versioned SQLite under Local AppData, while user preferences intentionally use the smaller independent schema-versioned JSON document under roaming AppData. This checkpoint does not claim that all product settings, plans, recovery state, or diagnostics have moved into JSON; only the implemented `AppSettings` fields do.

## M7 developer cache cleanup

`cache_cleanup_service.go` adds `ReviewCacheCleanup` and `ExecuteCacheCleanup` to `AppService`. `cacheOrder` lists the host cache providers shown in the review; `sizeOnlyCaches` lists Gradle and Maven observers from `internal/providers/sizeonly`. A review inspects each provider through the existing `core.InspectProvider` (90 s per item, 5 min total), stores its plans under a review ID separate from the card plans, and fills `core.CacheCandidate` rows (`internal/core/cache_batch.go`). Execution holds `cacheMu`, validates the selection against the stored review (unknown, unselectable, size-only, or unconfirmed Danger items reject the whole request before anything runs), consumes the review, records per-volume free space with `GetDiskFreeSpaceEx`, and runs each item with a 15-minute context: in-use re-check, `Execute`, `Verify`, History append.

`internal/processguard` holds the rule evaluator and a Windows Toolhelp lister; `cacheInUseRules` in `cache_cleanup_service.go` maps provider IDs to rules. `ExecuteDeveloperProvider` (card path) applies the same blocking rules and now uses a 15-minute context. `cleanupMu` serializes card and batch cleanups (lock order: `cleanupMu`, `cacheMu`, `providerMu`); a batch run deletes the card plans of its items, and a card run drops a batch review that contains its provider. A batch item is always measured after it runs, even after a failure, and bytes it really freed are reported and recorded.

New providers: `internal/providers/pip` and `internal/providers/golang` use `managedcache`; `internal/providers/nuget` is parameterized over four `locals` kinds and keeps the `nuget.http-cache` ID; `internal/providers/cargoregistry` and `internal/providers/sccache` are custom lifecycles over `common.RemoveExactDirectory`, which re-checks that the target is a regular directory directly below the expected parent and is not a link or reparse point. `internal/providers/providertest` holds the shared fake runner for provider tests.
## Persistence and privilege boundaries

Measurements are stored as exact `uint64` byte values with a separate kind: `measured-logical`, `estimated-logical`, `measured-physical`, or `unavailable`. An observed total and an estimated reclaim are distinct fields, so a provider such as pnpm can truthfully show the store size without claiming those bytes are pruneable. Formatting into IEC units is a presentation concern only.

The implemented history store uses pure-Go `modernc.org/sqlite` `v1.56.0`. It creates a SQLite database at `%LOCALAPPDATA%\\PenguinSpace\\penguinspace.db` on Windows. Schema version 2 adds `reclaimed_kind` beside exact reclaimed bytes; version-1 rows migrate with `measured-logical`, while a database whose `user_version` is newer than supported is rejected without modification. Fixture, developer-provider, verified exact-network, and verified project-artifact outcomes are persisted; an outcome without a meaningful byte value records `unavailable` rather than treating zero bytes as measured reclaim. The M5 History page reads the twenty most recent records. Complete plan/outcome persistence, retention, diagnostics, and recovery hardening remain later work. The application does not open an untrusted database file as its own state.

The desktop process remains non-elevated. Developer-tool cache cleanup runs without the M1 elevation helper and is guarded by an inspected backend-owned plan plus path revalidation. The implemented elevated helper remains limited to the M1 no-op probe. A privileged operation for another real provider remains planned: it must be a validated, narrowly scoped plan passed to a separate UAC `runas` helper and must not reuse this test-only probe contract.

## Provider lifecycle

```text
Detect → Inspect → Measure → Classify → Estimate → Plan → Confirm → Execute → Verify → Record history
```

The UI can display a plan only after classification. A plan must expose provider/item, current and estimated reclaimable size, risk, recovery cost, consequence, privilege requirement, shutdown prerequisite, and verification approach.

## Discovery-first provider availability

`AppService.DiscoverDeveloperProviders` performs only provider detection under one bounded context; it does not scan filesystem bytes, create cleanup plans, or execute cleanup. It returns ordered availability records: available, needs configuration, unavailable, not applicable to the selected workspace, or workspace required. The Vue shell renders full inspect cards only for available providers, shows detected configuration prerequisites such as pnpm's missing explicit `storeDir` as compact notices, and places unavailable host tools in a collapsed diagnostic section. Project-scoped providers are first checked against their marker validation (`Cargo.toml`, Gradle root configuration, `pom.xml`, or `package.json`) after the user approves a root; non-matching project providers are not rendered. Existing host-only provider semantics remain unchanged: Docker-held CLIs, cache mounts, images, and BuildKit layers are outside this M2 discovery surface.

For Bun, the current UI exposes logical measurement and the consequence that hardlinks can make physical reclaim lower. For npm, it exposes only `_cacache` bytes and warns that logs/npx are out of scope. For pnpm, an implicit per-disk store produces detection plus an explanation but no action; an explicit `storeDir` produces observed total bytes and an unavailable estimate until `store prune` completes. For uv, the total cache is observed while reclaimable bytes remain unavailable until prune; the consequence explicitly includes removal of centralized project environments and possible package downloads or source rebuilds. Yarn is limited to Classic 1.x global cache via `yarn cache dir` and `yarn cache clean`; modern Yarn caches remain excluded without M4 project context. NuGet is limited to the .NET SDK 6+ `http-cache` list/clear pair; global packages, temp, and plugins remain excluded. Cypress 13–15 measures its binary-cache root and uses only `cypress cache prune`, so its pre-prune reclaim estimate remains unavailable and the currently used binary is retained. Each new provider test covers supported/unsupported or missing detection, plan classification, required confirmation, scope change rejection, execution, and verified logical measurement. Cargo, Gradle, Maven, and Playwright use only the minimal approved workspace-root contract; broad project discovery, recursive scanning, filters, and analytics remain deferred to M4. None claims physical reclaimed bytes.

## M3.1 read-only Docker awareness

`internal/dockerinventory.Inspector` owns a fixed observation sequence through the existing no-console command runner. It first resolves `docker`, checks the server with a JSON-formatted version request, then reads daemon-wide disk-usage summaries and independently lists unique images, stopped containers, BuildKit cache records, custom networks, and volumes. Every invocation has hard-coded arguments; no Docker command, filter, ID, or path crosses from Vue. Missing CLI or daemon produces a non-actionable status, while category-level failures produce warnings and unavailable fields rather than invented zero-byte claims.

`AppService.InspectDockerAwareness` applies a 20-second context and returns `DockerAwareness`, `DockerDaemonStatus`, and ordered `DockerResourceSummary` models. The model separates count availability from byte measurement availability and labels volumes as stateful. Category commands provide counts; disk-usage byte summaries are daemon-wide. Stopped-container bytes remain unavailable rather than mixing their count with all-container storage, and the BuildKit boundary does not claim that active-builder record count is project ownership. The Vue Containers & WSL surface displays these observations but has no review, plan, execute, prune, or delete path. `docker system df` values are not physical Windows/VHDX reclaim evidence and are not attributed to a workspace.

## M3.2 ownership/scoping boundary

The accepted future grouping key is the exact `com.docker.compose.project` label. Resource-specific canonical labels (`service`, `network`, or `volume`) may refine display names. Missing, conflicting, or malformed labels produce an explicit unscoped group; repository paths, name prefixes, image tags, creation time, and BuildKit descriptions are never ownership fallback. Grouping is presentation metadata only and cannot create a cleanup plan.

Relationship observations must remain ID-backed: image references from containers, container status, network attachment IDs, and volume mount references. They can change after inspection and require action-time revalidation if cleanup is ever designed. The current runtime had no containers, two unattached custom Compose networks, and ten unmounted Compose volumes; absence of a current relationship does not mean disposable.

BuildKit remains a separate selected-builder scope. Its records expose mutable/shared/reclaimable metadata but no canonical project identity; M3.2 observed 40 records with 22 shared. Volumes remain Stateful/Danger regardless of project label or mount count. No executor or cleanup model is authorized.

## M3.3 ownership presentation implementation

`DockerAwareness` preserves the ordered daemon-wide `DockerResourceSummary` list and adds `DockerOwnershipGroup`, `DockerScopedResource`, canonical Compose label fields, typed relationship observations, `OwnershipComplete`, and `DockerBuilderScope`. The explicit `unscoped` group is always returned. A project group requires a valid lowercase Compose project name and no resource-type-conflicting service/network/volume labels; missing, malformed, and conflicting metadata fail closed to `unscoped` without inference.

The inspector lists backend-owned identifiers, then uses bounded batches of at most 48 arguments for image, container, network, and volume inspect calls. All containers contribute image-reference and named-volume-mount counts; only created/exited/dead containers become ownership cards. Network attachment maps and container mounts supply point-in-time counts. Every dependent relationship carries an availability flag. Failed lists, failed inspect batches, or malformed rows emit warnings and make `OwnershipComplete` false, so omitted resources cannot be presented as a complete empty/unscoped result.

BuildKit remains outside project groups. `docker builder du --format json` yields ID-backed selected-builder records and shared/mutable/reclaimable flags; daemon-wide cache bytes remain separate. Vue renders daemon totals, project/unscoped resources, relationships, and builder metrics as observation-only surfaces. Volumes receive `RiskDanger`, Stateful styling, and no action. Refresh clears the prior awareness payload before requesting a new one. No cleanup endpoint, plan, prune/delete command, frontend-supplied Docker argument, or mutation control exists.

Final Compose verification regenerated 12-method/25-model bindings, passed Vue type-check/build, gofmt, vet, internal tests, and Windows production cross-build. Live read-only commands against Docker Engine 29.5.3 confirmed 3 images, 0 containers, projects `docker` and `penguinspacestudio`, 1 unscoped image, 2 custom networks with zero attachments, 10 volumes with zero mounts, and 40 selected-builder records including 22 shared. Windows UAT on `out/penguinspace-v0.1.3.exe` then confirmed the complete available presentation—including 8 `docker` resources, 6 `penguinspacestudio` resources, one explicit unscoped image, Stateful/Danger volumes, and selected-builder 40/22 shared/5 mutable metrics—and the unavailable refresh state with every prior Docker card removed. No cleanup control or mutation was exposed.

## M3.5 exact-network removal implementation

`internal/dockerinventory.NetworkRemovalController` retains one backend-issued plan at a time. `InspectDockerNetworkRemoval` accepts an exact network ID only as a review selector, then independently reruns the complete ownership snapshot. Eligibility requires a one-to-one set of list/inspect identities, valid canonical Compose project and network labels, and exactly one available zero-attachment relationship. Missing/null `Containers` metadata, malformed rows, partial batches, conflicting labels, and unscoped or attached networks cannot issue a plan.

`ExecuteDockerNetworkRemoval` accepts the retained plan ID and explicit confirmation, consumes the plan, resolves Docker again, and immediately inspects that exact ID. Identity, name, project label, network label, and non-null zero attachments must still match. The only mutating invocation is `docker network rm <retained-ID>`; there is no force, prune, batch, name fallback, or path/argument channel. Exact-ID listing verifies absence. If the CLI reports an error after daemon-side mutation, an independent refresh context reruns exact-ID verification before the broad awareness refresh; a proven absence becomes a verified outcome while retaining the CLI warning, and an unavailable/present result remains a structured follow-up state.

`DockerNetworkRemovalOutcome` independently records command attempted/completed, exact absence, awareness refresh, history persistence, unavailable reclaimed bytes, and failure text. The result is returned even when post-command verification or local history persistence fails, so known mutation state is not lost behind a rejected bridge call. Verified outcomes are written as provider `docker.network` with measurement kind `unavailable`. Vue offers **Review exact removal** only for complete, canonically labeled, unattached network observations, then displays the retained boundary and requires explicit confirmation; outcome status sits outside daemon-available rendering so reconciliation remains visible after daemon loss.

Deterministic fake-runner tests cover incomplete and mismatched inspect identity sets, absent attachment metadata, action-time attachment changes, confirmation/plan retention, exact command arguments, post-command absence checks, available/unavailable-daemon reconciliation after mutate-then-error, history failure, and prohibition of force/prune. Full Compose verification passed 14 service methods, 7 enums, 27 models, Vue type-check/build, formatting, vet, all internal tests, and Windows cross-build. No existing Docker network was used or removed.

## M3.6 read-only WSL/VHDX discovery

`internal/wslinventory.Inspector` owns three fixed commands: `wsl.exe --list --quiet`, `--list --running --quiet`, and `--list --verbose`. `common.SystemRunner.RunRaw` preserves command bytes so WSL-specific decoding can strictly accept UTF-8, BOM-tagged UTF-16LE/BE, and only unambiguous alternating-NUL BOM-less UTF-16. Odd lengths, malformed surrogates, ambiguous encodings, duplicate quiet/running/verbose identities, and command diagnostics fail closed instead of being repaired or case-folded.

Current-user registration discovery reads paired `DistributionName` and `BasePath` values under the WSL `Lxss` key. Any enumeration, open, value-read, close, or context error discards every registry result for that inspection. CLI-to-registry correlation is exact-case; duplicate identities enter a permanent ambiguity set. Allocation lookup additionally requires affirmative unambiguous WSL 2 version evidence. No package-name inference, filesystem scan, prefix match, or guessed path can authorize `ext4.vhdx`.

The Windows allocation adapter opens the exact candidate with `FILE_READ_ATTRIBUTES`, shared read/write/delete access, and `FILE_FLAG_OPEN_REPARSE_POINT`. `FileAttributeTagInfo` rejects reparse points and directories; `FileStandardInfo.AllocationSize` supplies `measured-physical`. `EndOfFile` is retained only to prove in tests that logical EOF is not surfaced as host allocation. Logical distro usage and compactable bytes always remain `unavailable`. A non-Windows adapter cannot measure VHDX allocation.

`AppService.InspectWSLAwareness` exposes this bounded report to Vue. The frontend uses a closed `MeasurementKind` union and displays physical bytes only when `pathAvailable` is true and the kind is exactly `measured-physical`; mismatched, unknown, logical, and compactable values display **Unavailable**. There is no plan, confirmation, elevation, cleanup, shutdown, terminate, mount, manage, sparse, optimize, compact, import/export, unregister, or arbitrary argument endpoint.

Tests cover partial registry rejection, exact-case mismatch, permanent two/three-plus ambiguity, duplicate verbose rows, strict CJK/surrogate/BOM/BOM-less decoding, malformed output, raw UTF-16 diagnostics, command prohibition, and allocation-size-versus-EOF behavior. Windows-native tests create a sparse file to prove `AllocationSize < EndOfFile` and a symlink to prove real reparse rejection. Final Compose verification passed 15 methods, 8 enums, 30 models, Vue type-check/build, formatting, vet, all internal tests, and Windows production cross-build; final semantic review found no Critical, High, or Medium issue. Installed-distribution layout and Windows visual behavior remain unverified.

M3.6 is implemented. All WSL/VHDX mutation remains separately unauthorized.

## M4.1 read-only project discovery

`internal/projectinventory.Inspector` performs one bounded, read-only pass below exactly one workspace root that `common.ValidateWorkspaceRoot` revalidates at inspection time. Its only filesystem seam is a `DirectoryReader` with a single `ReadDir` method, so the package has no create, write, rename, or remove capability; the seam exists so fail-closed branches such as a permission denial are covered deterministically instead of depending on host privileges.

A project exists only where an exact-case marker file was found: `package.json`, `Cargo.toml`, `pyproject.toml`, `pom.xml`, or a Gradle root `settings.gradle`/`settings.gradle.kts`/`build.gradle`/`build.gradle.kts`. A generated directory is reported only when its name is on the fixed allow-list (`node_modules`, `target`, `.venv`, `.next`, `dist`, `build`, `.gradle`, `.turbo`) and one of that name's rules matches an ecosystem detected in the same directory; the rule slice fixes the claiming priority, so `target` resolves to Cargo before Maven and `build` to Gradle before a JavaScript project. Every artifact is `StorageRebuildable` with `RiskReview`, a per-name recovery cost, and a `MeasurementUnavailable` measurement. Nothing in this package measures bytes, estimates reclaim, issues a plan, or removes a path.

Traversal is bounded by fixed depth, directory-count, and project-count limits that `NewInspector` restores whenever a caller passes a non-positive value. Reparse points are recorded and never followed; `.git`, `.hg`, and `.svn` are recorded and never traversed; a claimed artifact is reported without descending into it; and an allow-list name without a claiming marker is recorded as explicitly unclaimed rather than traversed or presented as an artifact. Directory-name boundaries match case-insensitively because Windows volumes are case-insensitive, while marker detection stays exact-case so a mismatch can only claim less. Because a cached parent entry can be stale, the resolved path is re-checked with a no-follow `Lstat` immediately before it is read, so a directory that became a reparse point after the descend decision is skipped instead of escaping the root.

Failures fail closed. A read or revalidation error records the path, emits a warning, and clears `Complete`; an exhausted depth, directory, project, or recorded-skip bound sets `Truncated` and clears `Complete`; a cancelled context stops the pass with a warning. The summary counts only directories that were actually read, so an omission is never presented as absence.

`AppService.DiscoverProjectStorage` serializes discovery under its own mutex, requires an approved root, and applies a 30-second context.

## M4.2 project storage measurement

`Inspector.MeasureProject` measures the claimed artifacts of one project as exact `uint64` logical bytes. It first re-runs discovery, so the project identity, its markers, and its artifact list all come from a fresh pass rather than from the caller; an artifact path, a marker-less directory, and an unapproved root are rejected. When the project is absent, the error distinguishes a cancelled pass, an incomplete or truncated snapshot, and a genuinely non-project path, so an unfinished traversal is never reported as proof of absence.

Exclusion rules arrive per request. A relative rule resolves against the approved root, an absolute rule must already be inside it, and every candidate passes `common.ValidateWorkspaceTarget`, which rejects escapes, the root itself, and any component that is a symbolic link. Globs are refused outright. Accepted rules are deduplicated case-insensitively, never persisted, and returned with the result together with a matched flag; a rule that matched nothing produces a warning, and a rule subsumed by a broader applied rule is marked matched so overlapping scopes are not misreported. `isWithin` compares cleaned path components, so `build-output` is never treated as being inside `build`.

Safety precedes scope inside the walk. A reparse point is recorded as `reparse-point` even when an exclusion also covers it, an unreadable directory or unreadable size is `unreadable`, and a device, socket, or pipe is `non-regular`. Only regular files contribute bytes, counted once per path, so a hardlinked file is counted in every artifact that links it. Every directory is re-checked with a no-follow `Lstat` before it is read.

Honesty rules govern the numbers. An excluded artifact, and an artifact whose own root could not be read, report `unavailable` instead of a measured zero, and such artifacts are left out of the project total with an explicit warning rather than summed as zero. Per-artifact and per-project additions are overflow-checked; an overflowing artifact stops with a partial count, and an overflowing total becomes `unavailable`. A 400,000-entry budget, a 64-level measurement depth bound independent of the shallower discovery depth, and a per-artifact skip-record cap bound one pass, and each of them clears completeness. Reclaimable bytes are `unavailable` on every artifact and on the project total.

`AppService.MeasureProjectStorage` serializes measurement under the same project mutex, requires an approved root, and applies a 120-second context. Vue adds a per-project measure control, a non-persisted exclusion textarea whose copy states that rules resolve against the approved root, per-artifact and per-project values, a count label that separates a full count from an excluded scope, an incomplete count, and a partial count, the applied-rule list, the recorded skips, and the logical-versus-physical boundary. `formatBytes` now refuses to render a value whose measurement kind is not a measured or estimated kind. No plan, confirmation, executor, prune, or deletion path exists on this surface.

## M4.3 measurement cancellation

`MeasureProject` takes an optional `*CancelSignal`, a `sync/atomic.Bool` wrapper whose zero value never cancels and whose `Cancel()` is safe to call from another goroutine. The walk checks it before every directory descent in `measureDirectory` and, inside one large listing, every 2,000 entries via `cancelCheckInterval`, so a cancel request stops within a bounded number of entries rather than only at the next directory boundary. The check runs before the context-deadline check and before the entry-budget check, so a cancel landing at the same instant as the fixed timeout or the budget is attributed to the deliberate stop rather than to an unrelated deadline or exhaustion.

A cancelled measurement sets `Cancelled: true` on `core.ProjectMeasurement` and returns no error, because a deliberate stop is not a failure; `Complete` and `Truncated` are both false. Bytes counted before the stop remain exact, and an artifact whose root directory was never reached still reports `unavailable` rather than a measured zero, following the same rule as an excluded or unreadable artifact.

`AppService` holds `projectMu` for the whole measurement call, exactly as for discovery, and tracks the active `CancelSignal` under a separate `projectCancelMu` so `CancelProjectMeasurement` can reach it without waiting for the in-flight call to return. The tracked signal is created before the call and cleared, under the same mutex, only when the call returns, so a cancel request cannot land on a stale signal from an already-finished measurement or on the next one that starts immediately after. `CancelProjectMeasurement` is a harmless no-op returning `false` when nothing is running. Vue exposes **Cancel measurement** beside the measure control while a measurement is in flight, disables it while a cancel is pending, and labels a cancelled result **Cancelled, partial**, distinct from **Partial count** and **Full count**, so the 120-second context timeout is no longer the only way to stop a long measurement.

## M4.3 Last modified

`core.TimeObservation` reports a timestamp only when `Available` is true; `Value` is `*time.Time` so JSON `omitempty` genuinely omits the field for an unavailable observation instead of serializing `0001-01-01T00:00:00Z`, which would render as a real, wrong date on any consumer that checked `value` before `available`. `ProjectObservation`, `ProjectArtifactObservation`, and `ProjectArtifactMeasurement` all carry a `LastModified` field of this type.

Discovery sources the project root's value from the `os.Lstat` result it already obtains to revalidate the directory before reading it, and each claimed artifact's value from `fs.DirEntry.Info()` on the same directory-listing entry already read to detect and classify it. On Windows, Go's `ReadDir` retains this metadata from the underlying enumeration, so no additional filesystem call is introduced; on other platforms, `DirEntry.Info()` may cost one bounded, non-recursive `Lstat` per claimed artifact, never a scan into the artifact's contents. A reparse-point candidate is filtered out of the claimed-artifact list entirely before any `LastModified` is derived, so a followed symbolic link can never produce a value. `MeasureProject` copies the discovery-observed value onto its `ProjectArtifactMeasurement` unchanged; it is never re-derived from a second stat.

This implements the decided last-used heuristic: no access-time signal exists anywhere in the codebase, the field means modification only, Vue attaches a fixed disclosure sentence to every rendering of the value, and nothing sorts, ranks, badges, or preselects on it. The Vue **Projects** surface renders projects, markers, ecosystems, claimed artifacts with **Unavailable** sizes, and the recorded skip list. Its status badge is authoritative only when the snapshot is approved, complete, and untruncated, and its zero-project message refuses to describe an incomplete snapshot as an empty root. No inspect, review, confirm, plan, or delete control exists on this surface.

## Required core models

- Provider and detected environment
- Storage item and storage class
- Cleanup action and cleanup plan
- Risk and recovery-cost enums
- Measurement, estimate, logical deletion result, and physical reclamation result
- Execution status, progress, cancellation/error outcome, log/diagnostic context
- Scan result and cleanup-history record
- Workspace root, exclusions, and scanner rule

## Docker and WSL design constraints

Docker M3.1 inspection distinguishes build cache, images, stopped containers, custom networks, and volumes. Volumes are persistent-state candidates and visually Stateful/Danger, but this slice exposes no cleanup. Category counts and daemon-wide `docker system df` summaries are distinct observations, not project ownership or physical-host reclaim claims; stopped-container bytes remain unavailable because the daemon summary includes all containers.

Future Docker cleanup must preserve these categories and establish ownership/scoping evidence before planning. WSL/VHDX needs a separate measurement path: distro/filesystem logical usage, backing VHDX path, physical size, estimated compactability, and physical size after compaction. Logical deletion is never evidence of host-disk reclaim until post-operation verification.

## Proposed UI architecture

The app shell contains the left navigation and compact/responsive behavior. Domain pages use metrics, horizontal breakdowns, dense tables/lists, master-detail interactions, detail panes, review dialogs, progress, and contextual warning/confirmation surfaces. Design details are in [penguin-space.useguide.md](penguin-space.useguide.md).
