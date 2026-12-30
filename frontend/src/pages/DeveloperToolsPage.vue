<script setup lang="ts">
// Developer tools: one backend-issued review of every host cache, grouped by
// what getting the space back costs. Nothing is preselected; Danger needs its own
// tick in the dialog; the backend revalidates every item right before it runs.
import { computed, nextTick, ref, watch } from "vue";
import {
  backend,
  formatBytes,
  formatMeasurement,
  formatWhen,
  hasBytes,
  plural,
  providerNamedIn,
  rawError,
  type CacheCandidate,
  type CacheItemStatus,
  type CacheRecoveryCost,
  type UIError,
} from "../backend";
import { cacheOutcome, cacheReview, cacheScanError, cacheScanning, navigate, refreshHistory, scanCaches } from "../store";
import AppIcon from "../components/AppIcon.vue";
import InfoBar from "../components/InfoBar.vue";
import EmptyState from "../components/EmptyState.vue";
import ContentDialog from "../components/ContentDialog.vue";

const selected = ref<string[]>([]);
const expanded = ref<string[]>([]);
const filter = ref("");
const confirmOpen = ref(false);
const dangerConfirmed = ref(false);
const cleaning = ref(false);
const cleaningSnapshot = ref<CacheCandidate[]>([]);
const cleanError = ref<UIError | null>(null);
const inUseDismissed = ref(false);
const resultDismissed = ref(false);
const announcement = ref("");
const cleanButton = ref<HTMLButtonElement | null>(null);

const knownAfterTooltip = "Freed space for this cache is known only after cleanup";

const recoveryGroups: Array<{ cost: CacheRecoveryCost; heading: string; row: string }> = [
  { cost: "Download", heading: "Downloads again when needed", row: "Downloads again" },
  { cost: "Rebuild", heading: "Rebuilds on the next build", row: "Next build is slower" },
  { cost: "Instant", heading: "Recreated right away", row: "Recreated right away" },
  { cost: "State Loss", heading: "Loses data", row: "Loses data" },
];

function recoveryText(cost?: CacheRecoveryCost) {
  return recoveryGroups.find((group) => group.cost === cost)?.row ?? "";
}

const candidates = computed(() => cacheReview.value?.candidates ?? []);
const cleanable = computed(() => candidates.value.filter((c) => c.status === "available" && !c.sizeOnly));
const sizeOnly = computed(() => candidates.value.filter((c) => c.status === "available" && c.sizeOnly));
const notOnThisPC = computed(() => candidates.value.filter((c) => c.status !== "available"));
const totalObserved = computed(() => candidates.value.filter((c) => c.status === "available" && hasBytes(c.observed)).reduce((sum, c) => sum + c.observed.bytes, 0));

function matchesFilter(candidate: CacheCandidate) {
  const query = filter.value.trim().toLocaleLowerCase();
  if (!query) return true;
  return `${candidate.name} ${(candidate.locations ?? []).join(" ")}`.toLocaleLowerCase().includes(query);
}

function bySize(left: CacheCandidate, right: CacheCandidate) {
  return (hasBytes(right.observed) ? right.observed.bytes : -1) - (hasBytes(left.observed) ? left.observed.bytes : -1);
}

const groups = computed(() => {
  const visible = cleanable.value.filter(matchesFilter);
  const result = recoveryGroups.map((group) => ({
    key: group.cost,
    heading: group.heading,
    rows: visible.filter((c) => c.recoveryCost === group.cost).sort(bySize),
  }));
  const other = visible.filter((c) => !recoveryGroups.some((group) => group.cost === c.recoveryCost)).sort(bySize);
  result.push({ key: "Other" as CacheRecoveryCost, heading: "Other caches", rows: other });
  return result.filter((group) => group.rows.length > 0);
});
const visibleSizeOnly = computed(() => sizeOnly.value.filter(matchesFilter).sort(bySize));
const nothingMatches = computed(() => filter.value.trim() !== "" && groups.value.length === 0 && visibleSizeOnly.value.length === 0);

function groupCaption(rows: CacheCandidate[]) {
  const bytes = rows.filter((c) => hasBytes(c.observed)).reduce((sum, c) => sum + c.observed.bytes, 0);
  return `${plural(rows.length, "cache", "caches")} · ${formatBytes(bytes)}`;
}

function isSelectable(candidate: CacheCandidate) {
  return candidate.selectable && candidate.status === "available" && !candidate.sizeOnly && !candidate.inUse.blocked;
}

function hasEstimate(candidate: CacheCandidate) {
  return hasBytes(candidate.estimated);
}

function inUseMessages(candidate: CacheCandidate) {
  return candidate.inUse.messages ?? [];
}

function lockNote(candidate: CacheCandidate) {
  if (candidate.inUse.blocked) return ["In use.", ...inUseMessages(candidate)].join(" ");
  if (!candidate.selectable) return candidate.message || "Can't clean this version.";
  return "";
}

function warningNote(candidate: CacheCandidate) {
  if (candidate.inUse.blocked || !candidate.inUse.warning) return "";
  return ["Possibly in use.", ...inUseMessages(candidate)].join(" ");
}

function statusText(status: CacheCandidate["status"]) {
  switch (status) {
    case "needs-configuration": return "Needs setup";
    case "unavailable": return "Not found on this PC";
    case "not-applicable": return "Not used on this PC";
    case "workspace-required": return "Needs a projects folder";
    default: return "";
  }
}

function domID(prefix: string, providerId: string) {
  return `cache-${prefix}-${providerId.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
}

const blocked = computed(() => cleanable.value.filter((c) => c.inUse.blocked));
const blockedImages = computed(() => [...new Set(blocked.value.flatMap((c) => (c.inUse.matches ?? []).map((match) => match.image)))]);
const inUseTitle = computed(() => blocked.value.length === 1 ? "1 cache is in use." : `${blocked.value.length} caches are in use.`);
const inUseText = computed(() => blockedImages.value.length
  ? `Close ${blockedImages.value.join(", ")}, then scan again.`
  : "Close the programs that use it, then scan again.");

const selectedCandidates = computed(() => cleanable.value.filter((c) => isSelectable(c) && selected.value.includes(c.providerId)));
const selectedKnown = computed(() => selectedCandidates.value.filter(hasEstimate));
const selectedKnownBytes = computed(() => selectedKnown.value.reduce((sum, c) => sum + c.estimated.bytes, 0));
const selectedUnknown = computed(() => selectedCandidates.value.length - selectedKnown.value.length);
const selectedDanger = computed(() => selectedCandidates.value.filter((c) => c.risk === "Danger"));
const canConfirm = computed(() => selectedCandidates.value.length > 0 && (selectedDanger.value.length === 0 || dangerConfirmed.value));
const cleanLabel = computed(() => `Clean ${plural(selectedCandidates.value.length, "cache", "caches")}`);

const dialogSummary = computed(() => {
  const parts: string[] = [];
  if (selectedKnown.value.length) parts.push(`About ${formatBytes(selectedKnownBytes.value)}`);
  if (selectedUnknown.value) parts.push(`${selectedKnown.value.length ? "plus " : ""}${selectedUnknown.value} known after cleanup`);
  return parts.length ? `${parts.join(", ")}.` : "";
});

function toggleSelected(candidate: CacheCandidate, event: Event) {
  if (!isSelectable(candidate)) return;
  const checked = (event.target as HTMLInputElement).checked;
  const without = selected.value.filter((id) => id !== candidate.providerId);
  selected.value = checked ? [...without, candidate.providerId] : without;
}

function toggleExpanded(candidate: CacheCandidate) {
  expanded.value = expanded.value.includes(candidate.providerId)
    ? expanded.value.filter((id) => id !== candidate.providerId)
    : [...expanded.value, candidate.providerId];
}

// A new review starts with nothing selected and nothing expanded.
watch(cacheReview, (next) => {
  selected.value = [];
  expanded.value = [];
  dangerConfirmed.value = false;
  inUseDismissed.value = false;
  if (next) {
    const count = next.candidates?.length ?? 0;
    const selectable = (next.candidates ?? []).filter(isSelectable).length;
    announcement.value = `Scan finished. ${plural(count, "cache", "caches")}, ${selectable} can be selected. Nothing is selected.`;
  }
});

async function scan() {
  cleanError.value = null;
  resultDismissed.value = false;
  announcement.value = "Scanning developer caches.";
  const ok = await scanCaches(providerNamedIn);
  if (!ok && cacheScanError.value) announcement.value = cacheScanError.value.title;
}

function openConfirm() {
  if (selectedCandidates.value.length === 0) return;
  dangerConfirmed.value = false;
  cleanError.value = null;
  confirmOpen.value = true;
}

async function cancelConfirm() {
  confirmOpen.value = false;
  dangerConfirmed.value = false;
  announcement.value = "Cleanup cancelled. Nothing was changed.";
  await nextTick();
  cleanButton.value?.focus();
}

async function executeCleanup() {
  const review = cacheReview.value;
  if (!review || !canConfirm.value) return;
  const ids = selectedCandidates.value.map((c) => c.providerId);
  const danger = selectedDanger.value.length > 0 && dangerConfirmed.value;
  cleaningSnapshot.value = selectedCandidates.value.slice();
  confirmOpen.value = false;
  cleaning.value = true;
  cleanError.value = null;
  resultDismissed.value = false;
  announcement.value = `Cleaning ${plural(ids.length, "cache", "caches")}.`;
  try {
    const result = await backend.executeCacheCleanup(review.id, ids, danger);
    cacheOutcome.value = result;
    cacheReview.value = null;
    announcement.value = `Cleaned ${result.succeeded}, skipped ${result.skipped}, failed ${result.failed}. Freed ${formatMeasurement(result.totalFreed)}.`;
    await refreshHistory();
  } catch (cause) {
    // The review may be used up; the user scans again before the next try.
    cacheReview.value = null;
    cleanError.value = { title: "Nothing was cleaned.", text: "Scan again, then try once more.", raw: rawError(cause) };
    announcement.value = cleanError.value.title;
  } finally {
    cleaning.value = false;
  }
}


// ---------- Results ----------

const outcome = cacheOutcome;
const outcomeItems = computed(() => outcome.value?.items ?? []);
const outcomeDuration = computed(() => {
  if (!outcome.value) return "";
  const started = Date.parse(outcome.value.startedAt);
  const finished = Date.parse(outcome.value.finishedAt);
  if (!Number.isFinite(started) || !Number.isFinite(finished) || finished < started) return "";
  const seconds = Math.round((finished - started) / 1000);
  return seconds < 1 ? "took under 1 s" : `took ${seconds} s`;
});
const resultSeverity = computed(() => {
  if (!outcome.value) return "success" as const;
  if (outcome.value.failed > 0) return "critical" as const;
  if (outcome.value.succeeded === 0) return "caution" as const;
  return "success" as const;
});
const resultTitle = computed(() => {
  const result = outcome.value;
  if (!result) return "";
  if (result.succeeded === 0) return "Nothing was cleaned.";
  const freed = hasBytes(result.totalFreed) ? ` ${formatMeasurement(result.totalFreed)} freed.` : "";
  return `Cleaned ${plural(result.succeeded, "cache", "caches")}.${freed}`;
});
const resultText = computed(() => {
  const result = outcome.value;
  if (!result) return "";
  const parts: string[] = [];
  if (result.skipped) parts.push(`${result.skipped} ${result.skipped === 1 ? "was" : "were"} skipped because ${result.skipped === 1 ? "it was" : "they were"} in use.`);
  if (result.failed) parts.push(`${result.failed} ${result.failed === 1 ? "wasn't" : "weren't"} cleaned; see the list below.`);
  if (result.unmeasuredItems) parts.push(`${result.unmeasuredItems} couldn't be measured after cleanup.`);
  return parts.join(" ");
});

function resultBadge(status: CacheItemStatus) {
  switch (status) {
    case "succeeded": return { label: "Done", tone: "safe" };
    case "skipped-in-use": return { label: "Skipped", tone: "review" };
    default: return { label: "Failed", tone: "danger" };
  }
}

const volumeNotes = computed(() => (outcome.value?.volumes ?? [])
  .filter((volume) => hasBytes(volume.before) && hasBytes(volume.after))
  .map((volume) => `Drive free space on ${volume.volume.replace(/\\$/, "")} went from ${formatMeasurement(volume.before)} to ${formatMeasurement(volume.after)}`));

// ---------- Header ----------

const subtitle = computed(() => {
  if (cleaning.value) return "Cleaning…";
  if (cacheScanning.value) return "Scanning…";
  if (outcome.value && !cacheReview.value) {
    const when = formatWhen(outcome.value.finishedAt);
    return `Cleaned ${when}${outcomeDuration.value ? ` · ${outcomeDuration.value}` : ""}`;
  }
  if (cacheReview.value) {
    return `Scanned ${formatWhen(cacheReview.value.createdAt)} · ${plural(candidates.value.filter((c) => c.status === "available").length, "cache", "caches")} · ${formatBytes(totalObserved.value)}`;
  }
  return cacheScanError.value ? "Not scanned" : "Not scanned yet";
});

const showList = computed(() => Boolean(cacheReview.value) && !cleaning.value);
const showResults = computed(() => Boolean(outcome.value) && !cacheReview.value && !cleaning.value && !cacheScanning.value);
const showEmpty = computed(() => !cacheReview.value && !outcome.value && !cleaning.value && !cacheScanning.value);
</script>

<template>
  <section class="page" aria-labelledby="developer-tools-title" :aria-busy="cacheScanning || cleaning">
    <p class="sr-only" role="status" aria-live="polite">{{ announcement }}</p>
    <header class="page-head">
      <div class="grow">
        <h1 id="developer-tools-title" tabindex="-1">Developer tools</h1>
        <p class="sub"><span v-if="cacheScanning || cleaning" class="ring" aria-hidden="true"></span>{{ subtitle }}</p>
      </div>
      <div class="cmdbar">
        <label v-if="showList" class="searchbox hide-compact">
          <AppIcon name="inspect" />
          <span class="sr-only">Filter caches</span>
          <input v-model="filter" class="input" type="search" placeholder="Filter caches" />
        </label>
        <button v-if="!showEmpty || cacheScanError" type="button" class="btn" :disabled="cacheScanning || cleaning" @click="scan">
          <AppIcon name="refresh" />{{ cacheReview || outcome ? "Scan again" : "Scan caches" }}
        </button>
      </div>
    </header>

    <div class="scroll">
      <div class="wrap">
        <InfoBar v-if="cacheScanError" severity="critical" :title="cacheScanError.title" :text="cacheScanError.text" :raw="cacheScanError.raw">
          <template #actions><button type="button" class="btn small" :disabled="cacheScanning" @click="scan">Retry</button></template>
        </InfoBar>
        <InfoBar v-if="cleanError" severity="critical" :title="cleanError.title" :text="cleanError.text" :raw="cleanError.raw">
          <template #actions><button type="button" class="btn small" :disabled="cacheScanning" @click="scan">Scan again</button></template>
        </InfoBar>

        <!-- First run, or a scan that failed before any result -->
        <template v-if="showEmpty">
          <EmptyState v-if="cacheScanError" icon="developer-tools" title="No results yet" text="Retry the scan. If it keeps failing, the details above say what went wrong." />
          <EmptyState v-else icon="clean" title="See what your developer tools store" text="Scan measures npm, pnpm, uv, Go, NuGet and other caches on this PC. Nothing is selected or removed until you choose.">
            <button type="button" class="btn accent" @click="scan"><AppIcon name="inspect" />Scan caches</button>
          </EmptyState>
        </template>

        <!-- Scanning -->
        <template v-if="cacheScanning && !cacheReview">
          <div class="card pad stack">
            <div class="row-flex"><span class="ring" aria-hidden="true"></span><b>Scanning developer caches</b></div>
            <div class="progress indet"><i></i></div>
            <span class="cap sec">This can take a minute on a large drive. Nothing is removed.</span>
          </div>
          <div class="card list" aria-hidden="true">
            <div v-for="n in 6" :key="n" class="lrow cache-grid">
              <span></span>
              <div class="stack"><div class="skel" :style="{ width: `${20 + n * 6}%` }"></div><div class="skel" style="width:48%;height:8px"></div></div>
              <div class="skel"></div><div class="skel"></div><div class="skel"></div><span></span>
            </div>
          </div>
        </template>
        <div v-if="cacheScanning && cacheReview" class="card pad stack">
          <div class="row-flex"><span class="ring" aria-hidden="true"></span><b>Scanning developer caches</b></div>
          <div class="progress indet"><i></i></div>
        </div>

        <!-- Cleaning -->
        <template v-if="cleaning">
          <div class="card pad stack">
            <div class="row-flex"><span class="ring" aria-hidden="true"></span><b>Cleaning {{ plural(cleaningSnapshot.length, "cache", "caches") }}, one at a time</b></div>
            <div class="progress indet"><i></i></div>
            <span class="cap sec">Results appear when every cache has finished.</span>
          </div>
          <div class="card divided">
            <div v-for="candidate in cleaningSnapshot" :key="candidate.providerId" class="srow">
              <AppIcon name="more" class="ter" />
              <div class="text"><b>{{ candidate.name }}</b><span v-if="candidate.locations?.length" class="cap ell">{{ candidate.locations[0] }}</span></div>
              <span class="sec">Waiting</span>
            </div>
          </div>
        </template>

        <!-- List -->
        <template v-if="showList && cacheReview">
          <InfoBar v-if="blocked.length && !inUseDismissed" severity="caution" :title="inUseTitle" :text="inUseText" closable @close="inUseDismissed = true">
            <template #actions><button type="button" class="btn small" :disabled="cacheScanning" @click="scan">Scan again</button></template>
          </InfoBar>

          <EmptyState v-if="cleanable.length === 0 && sizeOnly.length === 0" icon="developer-tools" :title="candidates.length ? 'Nothing can be cleaned right now.' : 'No supported developer tool was found on this PC.'" />
          <div v-else class="card list">
            <div class="lhead cache-grid"><span><span class="sr-only">Select</span></span><span>Cache</span><span class="num">Size</span><span class="num">Frees</span><span>Risk</span><span></span></div>
            <p v-if="nothingMatches" class="empty-line">No cache matches "{{ filter.trim() }}".</p>
            <template v-for="group in groups" :key="group.key">
              <div class="ghead">{{ group.heading }} <span class="cap">{{ groupCaption(group.rows) }}</span></div>
              <div
                v-for="candidate in group.rows"
                :key="candidate.providerId"
                class="lrow cache-grid"
                :class="{ sel: selected.includes(candidate.providerId) && isSelectable(candidate), blocked: !isSelectable(candidate) }"
              >
                <input
                  :id="domID('select', candidate.providerId)"
                  class="cb"
                  type="checkbox"
                  :checked="selected.includes(candidate.providerId) && isSelectable(candidate)"
                  :disabled="!isSelectable(candidate)"
                  :aria-describedby="lockNote(candidate) || warningNote(candidate) ? domID('note', candidate.providerId) : undefined"
                  @change="toggleSelected(candidate, $event)"
                />
                <div class="ell">
                  <label class="name ell" :for="domID('select', candidate.providerId)">{{ candidate.name }}</label>
                  <div v-if="candidate.locations?.length" class="path cap ell" :title="candidate.locations.join('\n')">{{ candidate.locations[0] }}</div>
                </div>
                <span class="num">{{ formatMeasurement(candidate.observed) }}</span>
                <span v-if="hasEstimate(candidate)" class="num">{{ formatMeasurement(candidate.estimated) }}</span>
                <span v-else class="num ter" :title="knownAfterTooltip">Known after</span>
                <span><span v-if="candidate.risk" class="badge" :class="candidate.risk.toLowerCase()">{{ candidate.risk }}</span></span>
                <button
                  type="button"
                  class="btn subtle icon-only small"
                  :aria-expanded="expanded.includes(candidate.providerId)"
                  :aria-controls="domID('detail', candidate.providerId)"
                  :aria-label="`${expanded.includes(candidate.providerId) ? 'Hide' : 'Show'} details for ${candidate.name}`"
                  :title="expanded.includes(candidate.providerId) ? 'Hide details' : 'Show details'"
                  @click="toggleExpanded(candidate)"
                ><AppIcon :name="expanded.includes(candidate.providerId) ? 'chevron-down' : 'chevron-right'" /></button>
                <div v-if="lockNote(candidate)" :id="domID('note', candidate.providerId)" class="note lock cap"><AppIcon name="lock" /><span>{{ lockNote(candidate) }}</span></div>
                <div v-else-if="warningNote(candidate)" :id="domID('note', candidate.providerId)" class="note caution cap"><AppIcon name="warning" /><span>{{ warningNote(candidate) }}</span></div>
                <div v-if="expanded.includes(candidate.providerId)" :id="domID('detail', candidate.providerId)" class="row-detail cap">
                  <dl class="kv">
                    <template v-if="candidate.consequence"><dt>What happens</dt><dd>{{ candidate.consequence }}</dd></template>
                    <template v-if="recoveryText(candidate.recoveryCost)"><dt>Getting it back</dt><dd>{{ recoveryText(candidate.recoveryCost) }}</dd></template>
                    <template v-if="candidate.locations?.length"><dt>Location</dt><dd class="mono"><div v-for="location in candidate.locations" :key="location">{{ location }}</div></dd></template>
                    <template v-if="candidate.version"><dt>Version</dt><dd>{{ candidate.version }}</dd></template>
                    <template v-if="inUseMessages(candidate).length"><dt>In use</dt><dd>{{ inUseMessages(candidate).join(" ") }}</dd></template>
                    <template v-if="candidate.message && candidate.message !== lockNote(candidate)"><dt>Note</dt><dd>{{ candidate.message }}</dd></template>
                  </dl>
                </div>
              </div>
            </template>
            <template v-if="visibleSizeOnly.length">
              <div class="ghead">Size only <span class="cap">No clean command in PenguinSpace</span></div>
              <div v-for="candidate in visibleSizeOnly" :key="candidate.providerId" class="lrow cache-grid">
                <span></span>
                <div class="ell">
                  <div class="name ell">{{ candidate.name }}</div>
                  <div v-if="candidate.locations?.length" class="path cap ell" :title="candidate.locations.join('\n')">{{ candidate.locations[0] }}</div>
                </div>
                <span class="num">{{ formatMeasurement(candidate.observed) }}</span>
                <span class="num ter">—</span>
                <span><span class="badge neutral">Size only</span></span>
                <span></span>
              </div>
            </template>
            <details v-if="notOnThisPC.length" class="lfoot-details">
              <summary><AppIcon name="chevron-right" class="chev" /><span>Not on this PC ({{ notOnThisPC.length }})</span></summary>
              <div class="inner">
                <ul class="simple-list">
                  <li v-for="candidate in notOnThisPC" :key="candidate.providerId">
                    <b>{{ candidate.name }}</b><span class="sec">{{ statusText(candidate.status) }}</span>
                    <span v-if="candidate.message" class="cap ter grow">{{ candidate.message }}</span>
                  </li>
                </ul>
              </div>
            </details>
          </div>
        </template>

        <!-- Results -->
        <template v-if="showResults && outcome">
          <InfoBar v-if="!resultDismissed" :severity="resultSeverity" :title="resultTitle" :text="resultText" closable @close="resultDismissed = true">
            <template #actions><button type="button" class="btn small" @click="navigate('history')">View history</button></template>
          </InfoBar>
          <div class="grid3">
            <div class="card tile"><span class="label">Freed</span><span class="value">{{ formatMeasurement(outcome.totalFreed) }}</span><span class="cap sec">Measured after cleanup</span></div>
            <div class="card tile"><span class="label">Skipped</span><span class="value">{{ outcome.skipped }}</span><span class="cap sec">{{ outcome.skipped ? "In use when cleaning started" : "Nothing was skipped" }}</span></div>
            <div class="card tile"><span class="label">Failed</span><span class="value">{{ outcome.failed }}</span><span class="cap sec">{{ outcome.failed ? "See the list below" : "Nothing failed" }}</span></div>
          </div>
          <div class="card list">
            <table class="t">
              <caption class="sr-only">Result for each cache</caption>
              <thead><tr><th scope="col">Cache</th><th scope="col">Result</th><th scope="col" class="num">Before</th><th scope="col" class="num">After</th><th scope="col" class="num">Freed</th></tr></thead>
              <tbody>
                <tr v-for="item in outcomeItems" :key="item.providerId">
                  <td><b>{{ item.name }}</b><div v-if="item.status !== 'succeeded' && item.message" class="cap sec">{{ item.message }}</div></td>
                  <td><span class="badge" :class="resultBadge(item.status).tone"><AppIcon v-if="item.status === 'succeeded'" name="check" />{{ resultBadge(item.status).label }}</span></td>
                  <td class="num">{{ formatMeasurement(item.before) }}</td>
                  <td class="num">{{ formatMeasurement(item.after) }}</td>
                  <td class="num">{{ formatMeasurement(item.freed) }}</td>
                </tr>
              </tbody>
              <tfoot><tr><td>Total</td><td></td><td></td><td></td><td class="num">{{ formatMeasurement(outcome.totalFreed) }}</td></tr></tfoot>
            </table>
          </div>
          <p class="footnote cap"><AppIcon name="info" /><span>Freed is the size of the files removed.<template v-for="note in volumeNotes" :key="note"> {{ note }};</template><template v-if="volumeNotes.length"> other programs can change it too.</template></span></p>
        </template>
      </div>
    </div>

    <div v-if="showList && cacheReview && cleanable.length" class="footbar" role="region" aria-label="Selection">
      <div class="grow">
        <div class="row-flex row-wrap">
          <b>{{ selectedCandidates.length ? `${selectedCandidates.length} selected` : "Nothing selected" }}</b>
          <span v-if="selectedKnown.length" class="total">About {{ formatBytes(selectedKnownBytes) }}</span>
          <span v-if="selectedUnknown" class="sec">{{ selectedKnown.length ? "+ " : "" }}{{ selectedUnknown }} known after cleanup</span>
        </div>
        <div class="cap sec">Each cache is checked again right before it is cleaned.</div>
      </div>
      <button type="button" class="btn subtle" :disabled="selectedCandidates.length === 0" @click="selected = []">Clear selection</button>
      <button ref="cleanButton" type="button" class="btn accent" :disabled="selectedCandidates.length === 0" @click="openConfirm"><AppIcon name="clean" />{{ selectedCandidates.length ? cleanLabel : "Clean caches" }}</button>
    </div>

    <ContentDialog v-if="confirmOpen" :title="`${cleanLabel}?`" @cancel="cancelConfirm">
      <p v-if="dialogSummary">{{ dialogSummary }}</p>
      <div class="mini">
        <div v-for="candidate in selectedCandidates" :key="candidate.providerId">
          <div class="grow">
            <b>{{ candidate.name }}</b>
            <div class="cap sec">{{ recoveryText(candidate.recoveryCost) || candidate.consequence }}</div>
            <div v-if="warningNote(candidate)" class="cap caution-text">{{ warningNote(candidate) }}</div>
          </div>
          <span v-if="candidate.risk" class="badge" :class="candidate.risk.toLowerCase()">{{ candidate.risk }}</span>
          <span class="num dialog-size" :class="{ ter: !hasEstimate(candidate) }" :title="hasEstimate(candidate) ? undefined : knownAfterTooltip">{{ hasEstimate(candidate) ? formatMeasurement(candidate.estimated) : "Known after" }}</span>
        </div>
      </div>
      <div v-if="selectedDanger.length" class="danger-confirm">
        <input id="cache-danger-confirm" v-model="dangerConfirmed" class="cb" type="checkbox" aria-describedby="cache-danger-hint" />
        <label for="cache-danger-confirm">
          <b>I understand what happens to {{ selectedDanger.map((c) => c.name).join(", ") }}</b>
          <span v-for="candidate in selectedDanger" :key="candidate.providerId" class="cap">{{ candidate.consequence }}</span>
          <span v-if="!dangerConfirmed" id="cache-danger-hint" class="cap">Tick this to continue.</span>
        </label>
      </div>
      <p class="footnote cap"><AppIcon name="info" /><span>Each cache is checked again just before it is cleaned. Anything in use is skipped, not forced.</span></p>
      <template #footer>
        <button type="button" class="btn" :class="selectedDanger.length ? 'danger' : 'accent'" :disabled="!canConfirm" @click="executeCleanup">{{ cleanLabel }}</button>
        <button type="button" class="btn" data-autofocus @click="cancelConfirm">Cancel</button>
      </template>
    </ContentDialog>
  </section>
</template>
