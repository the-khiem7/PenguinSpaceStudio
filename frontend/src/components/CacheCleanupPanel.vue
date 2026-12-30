<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import {
  backend,
  formatBytes,
  formatMeasurement,
  type CacheBatchOutcome,
  type CacheCandidate,
  type CacheItemStatus,
  type CacheReview,
  type Measurement,
} from "../backend";

type Phase = "idle" | "reviewing" | "list" | "confirm" | "running" | "results";

const emit = defineEmits<{
  cleaned: [outcome: CacheBatchOutcome];
}>();

const phase = ref<Phase>("idle");
const review = ref<CacheReview | null>(null);
const selected = ref<string[]>([]);
const expanded = ref<string[]>([]);
const dangerConfirmed = ref(false);
const outcome = ref<CacheBatchOutcome | null>(null);
const error = ref("");
const announcement = ref("");

const confirmHeading = ref<HTMLElement | null>(null);
const resultsHeading = ref<HTMLElement | null>(null);
const cleanSelectedButton = ref<HTMLButtonElement | null>(null);

const candidates = computed(() => review.value?.candidates ?? []);
const cleanableRows = computed(() => candidates.value.filter((c) => c.status === "available" && !c.sizeOnly));
const sizeOnlyRows = computed(() => candidates.value.filter((c) => c.status === "available" && c.sizeOnly));
const notAvailableRows = computed(() => candidates.value.filter((c) => c.status !== "available"));
const selectableCount = computed(() => cleanableRows.value.filter(isSelectable).length);

const selectedCandidates = computed(() => cleanableRows.value.filter((c) => isSelectable(c) && selected.value.includes(c.providerId)));
const selectedKnown = computed(() => selectedCandidates.value.filter((c) => hasKnownEstimate(c.estimated)));
const selectedKnownBytes = computed(() => selectedKnown.value.reduce((sum, c) => sum + c.estimated.bytes, 0));
const selectedUnknownCount = computed(() => selectedCandidates.value.length - selectedKnown.value.length);
const selectedDanger = computed(() => selectedCandidates.value.filter((c) => c.risk === "Danger"));
const canConfirm = computed(() => selectedCandidates.value.length > 0 && (selectedDanger.value.length === 0 || dangerConfirmed.value));

const outcomeItems = computed(() => outcome.value?.items ?? []);
const outcomeVolumes = computed(() => outcome.value?.volumes ?? []);
const outcomeDuration = computed(() => {
  if (!outcome.value) return "";
  const started = Date.parse(outcome.value.startedAt);
  const finished = Date.parse(outcome.value.finishedAt);
  if (!Number.isFinite(started) || !Number.isFinite(finished) || finished < started) return "";
  const seconds = Math.round((finished - started) / 1000);
  return seconds < 1 ? "took under 1 s" : `took ${seconds} s`;
});

function isSelectable(candidate: CacheCandidate) {
  return candidate.selectable && candidate.status === "available" && !candidate.sizeOnly && !candidate.inUse.blocked;
}

function hasKnownEstimate(measurement: Measurement) {
  return measurement.kind !== "unavailable" && Number.isFinite(measurement.bytes) && measurement.bytes >= 0;
}

function plural(count: number, one: string, many: string) {
  return `${count} ${count === 1 ? one : many}`;
}

function domID(prefix: string, providerId: string) {
  return `cache-${prefix}-${providerId.replace(/[^a-zA-Z0-9_-]/g, "-")}`;
}

function inUseMessages(candidate: { inUse: CacheCandidate["inUse"] }) {
  return candidate.inUse.messages ?? [];
}

function disabledReason(candidate: CacheCandidate) {
  if (candidate.inUse.blocked) {
    const messages = inUseMessages(candidate);
    return messages.length ? `In use: ${messages.join(" ")}` : "In use";
  }
  if (candidate.sizeOnly) return "Size only, no clean command";
  if (candidate.status !== "available") return candidate.message || statusLabel(candidate.status);
  if (!candidate.selectable) return candidate.message || "Not selectable in this review";
  return "";
}

function statusLabel(status: CacheCandidate["status"]) {
  switch (status) {
    case "needs-configuration": return "Needs configuration";
    case "unavailable": return "Not found on this PC";
    case "not-applicable": return "Not applicable";
    case "workspace-required": return "Needs a workspace folder";
    default: return status;
  }
}

function freesLabel(candidate: CacheCandidate) {
  return hasKnownEstimate(candidate.estimated) ? formatMeasurement(candidate.estimated) : "Known after cleanup";
}

function outcomeLabel(status: CacheItemStatus) {
  switch (status) {
    case "succeeded": return "Succeeded";
    case "skipped-in-use": return "Skipped, in use";
    case "failed": return "Failed";
    default: return status;
  }
}

function estimateSummary(known: number, knownBytes: number, unknown: number) {
  if (known === 0 && unknown === 0) return "";
  const parts: string[] = [];
  if (known > 0) parts.push(`About ${formatBytes(knownBytes)}`);
  if (unknown > 0) parts.push(known > 0 ? `+ ${plural(unknown, "item", "items")} known after cleanup` : `${plural(unknown, "item", "items")} known after cleanup`);
  return parts.join(" ");
}

const selectedEstimate = computed(() => estimateSummary(selectedKnown.value.length, selectedKnownBytes.value, selectedUnknownCount.value));

function isSelected(candidate: CacheCandidate) {
  return selected.value.includes(candidate.providerId);
}

function setSelected(candidate: CacheCandidate, checked: boolean) {
  if (!isSelectable(candidate)) return;
  const without = selected.value.filter((id) => id !== candidate.providerId);
  selected.value = checked ? [...without, candidate.providerId] : without;
}

function onCheckboxChange(candidate: CacheCandidate, event: Event) {
  setSelected(candidate, (event.target as HTMLInputElement).checked);
}

function isExpanded(candidate: CacheCandidate) {
  return expanded.value.includes(candidate.providerId);
}

function toggleExpanded(candidate: CacheCandidate) {
  expanded.value = isExpanded(candidate)
    ? expanded.value.filter((id) => id !== candidate.providerId)
    : [...expanded.value, candidate.providerId];
}

async function runReview() {
  phase.value = "reviewing";
  error.value = "";
  announcement.value = "Reviewing developer caches.";
  try {
    const next = await backend.reviewCacheCleanup();
    review.value = next;
    selected.value = [];
    expanded.value = [];
    dangerConfirmed.value = false;
    outcome.value = null;
    phase.value = "list";
    const count = next.candidates?.length ?? 0;
    announcement.value = `Review finished. ${plural(count, "cache", "caches")} listed, ${selectableCount.value} can be selected. Nothing is selected.`;
  } catch (cause) {
    error.value = `The cache review did not finish: ${String(cause)}`;
    announcement.value = error.value;
    phase.value = review.value ? "list" : "idle";
  }
}

async function openConfirm() {
  if (selectedCandidates.value.length === 0) return;
  dangerConfirmed.value = false;
  error.value = "";
  phase.value = "confirm";
  await nextTick();
  confirmHeading.value?.focus();
}

async function cancelConfirm() {
  dangerConfirmed.value = false;
  phase.value = "list";
  announcement.value = "Cleanup cancelled. Nothing was changed.";
  await nextTick();
  cleanSelectedButton.value?.focus();
}

function clearSelection() {
  selected.value = [];
}

async function executeCleanup() {
  if (!review.value || !canConfirm.value) return;
  const ids = selectedCandidates.value.map((c) => c.providerId);
  const danger = selectedDanger.value.length > 0 && dangerConfirmed.value;
  phase.value = "running";
  error.value = "";
  announcement.value = `Cleaning ${plural(ids.length, "cache", "caches")}.`;
  try {
    const result = await backend.executeCacheCleanup(review.value.id, ids, danger);
    outcome.value = result;
    review.value = null;
    selected.value = [];
    phase.value = "results";
    announcement.value = `Cleanup finished. ${result.succeeded} succeeded, ${result.skipped} skipped, ${result.failed} failed. Freed ${formatMeasurement(result.totalFreed)}${result.unmeasuredItems > 0 ? `, plus ${result.unmeasuredItems} not measured` : ""}.`;
    emit("cleaned", result);
    await nextTick();
    resultsHeading.value?.focus();
  } catch (cause) {
    error.value = `Cleanup did not run: ${String(cause)}. Review the caches again before retrying.`;
    announcement.value = error.value;
    phase.value = "list";
  }
}
</script>

<template>
  <section class="panel cache-cleanup" aria-labelledby="cache-cleanup-title" :aria-busy="phase === 'reviewing' || phase === 'running'">
    <p class="cache-sr-only" role="status" aria-live="polite">{{ announcement }}</p>

    <div class="panel-heading">
      <div>
        <p class="eyebrow">All developer caches</p>
        <h2 id="cache-cleanup-title">Clean developer caches</h2>
        <p class="muted cache-lede">Review measures every cache on this PC. Nothing is selected or removed until you choose and confirm.</p>
      </div>
      <button
        v-if="phase !== 'confirm' && phase !== 'running'"
        :class="{ secondary: phase === 'list' || phase === 'results' }"
        :disabled="phase === 'reviewing'"
        :aria-busy="phase === 'reviewing'"
        @click="runReview"
      >{{ phase === "reviewing" ? "Reviewing…" : phase === "idle" ? "Review caches" : "Review again" }}</button>
    </div>

    <p v-if="error" class="error" role="alert">{{ error }}</p>

    <div v-if="phase === 'reviewing'" class="cache-busy">
      <span class="cache-progress" aria-hidden="true"><i></i></span>
      <p>Measuring every developer cache. This can take a minute on a large drive.</p>
    </div>

    <!-- Selection list -->
    <template v-if="phase === 'list' && review">
      <p class="cache-meta muted">
        Reviewed {{ new Date(review.createdAt).toLocaleTimeString() }} · {{ plural(candidates.length, "cache", "caches") }} · {{ selectableCount }} can be cleaned
      </p>

      <p v-if="cleanableRows.length === 0" class="empty-state">No developer cache can be cleaned on this PC right now.</p>
      <div v-else class="cache-table-wrap">
        <table class="cache-table">
          <caption class="cache-sr-only">Developer caches that can be cleaned. Select the ones to clean.</caption>
          <thead>
            <tr>
              <th scope="col" class="cache-col-check"><span class="cache-sr-only">Select</span></th>
              <th scope="col">Cache</th>
              <th scope="col" class="cache-num">Size</th>
              <th scope="col" class="cache-num">Frees</th>
              <th scope="col">Risk</th>
              <th scope="col">Recovery</th>
              <th scope="col">In use</th>
            </tr>
          </thead>
          <tbody
            v-for="candidate in cleanableRows"
            :key="candidate.providerId"
            :class="{ 'cache-danger-row': candidate.risk === 'Danger', 'cache-disabled-row': !isSelectable(candidate), 'cache-selected-row': isSelected(candidate) }"
          >
            <tr>
              <td class="cache-col-check">
                <input
                  :id="domID('select', candidate.providerId)"
                  type="checkbox"
                  :checked="isSelected(candidate)"
                  :disabled="!isSelectable(candidate)"
                  :aria-describedby="disabledReason(candidate) ? domID('reason', candidate.providerId) : undefined"
                  @change="onCheckboxChange(candidate, $event)"
                />
              </td>
              <td class="cache-name">
                <div>
                  <button
                    type="button"
                    class="cache-disclosure"
                    :aria-expanded="isExpanded(candidate)"
                    :aria-controls="domID('detail', candidate.providerId)"
                    :aria-label="`${isExpanded(candidate) ? 'Hide' : 'Show'} details for ${candidate.name}`"
                    @click="toggleExpanded(candidate)"
                  ><span aria-hidden="true">{{ isExpanded(candidate) ? "▾" : "▸" }}</span></button>
                  <label :for="domID('select', candidate.providerId)">{{ candidate.name }}</label>
                </div>
                <small v-if="disabledReason(candidate)" :id="domID('reason', candidate.providerId)" class="cache-reason">{{ disabledReason(candidate) }}</small>
              </td>
              <td class="cache-num">{{ formatMeasurement(candidate.observed) }}</td>
              <td class="cache-num" :class="{ 'cache-unknown': !hasKnownEstimate(candidate.estimated) }">{{ freesLabel(candidate) }}</td>
              <td>
                <span v-if="candidate.risk" class="cache-badge" :class="`cache-risk-${candidate.risk.toLowerCase()}`">{{ candidate.risk }}</span>
                <span v-else class="muted">—</span>
              </td>
              <td>{{ candidate.recoveryCost ?? "—" }}</td>
              <td>
                <span v-if="candidate.inUse.blocked" class="cache-badge cache-inuse">In use</span>
                <span v-else-if="candidate.inUse.warning" class="cache-badge cache-warning" :title="inUseMessages(candidate).join(' ')">Possibly in use</span>
                <span v-else-if="candidate.inUse.checked" class="muted">No known user running</span>
                <span v-else class="muted">Not checked</span>
              </td>
            </tr>
            <tr v-show="isExpanded(candidate)" :id="domID('detail', candidate.providerId)" class="cache-detail-row">
              <td></td>
              <td colspan="6">
                <dl class="cache-detail">
                  <div v-if="candidate.consequence"><dt>What happens</dt><dd>{{ candidate.consequence }}</dd></div>
                  <div><dt>Locations</dt><dd>
                    <ul v-if="candidate.locations?.length" class="cache-locations"><li v-for="location in candidate.locations" :key="location"><code>{{ location }}</code></li></ul>
                    <span v-else class="muted">No location reported</span>
                  </dd></div>
                  <div v-if="candidate.version"><dt>Version</dt><dd>{{ candidate.version }}</dd></div>
                  <div v-if="inUseMessages(candidate).length || candidate.inUse.matches?.length"><dt>In use check</dt><dd>
                    <ul class="cache-locations">
                      <li v-for="message in inUseMessages(candidate)" :key="message">{{ message }}</li>
                      <li v-for="match in candidate.inUse.matches ?? []" :key="match.image"><code>{{ match.image }}</code> × {{ match.count }}</li>
                    </ul>
                  </dd></div>
                  <div v-if="candidate.message"><dt>Note</dt><dd>{{ candidate.message }}</dd></div>
                </dl>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div v-if="sizeOnlyRows.length" class="cache-group">
        <h3>Measured only</h3>
        <p class="muted">PenguinSpace shows the size of these caches but has no clean command for them.</p>
        <ul class="cache-simple-list">
          <li v-for="candidate in sizeOnlyRows" :key="candidate.providerId">
            <span><strong>{{ candidate.name }}</strong><small>Size only, no clean command<template v-if="candidate.consequence"> · {{ candidate.consequence }}</template></small>
              <small v-if="candidate.locations?.length" class="cache-paths">{{ candidate.locations.join(" · ") }}</small>
            </span>
            <b>{{ formatMeasurement(candidate.observed) }}</b>
          </li>
        </ul>
      </div>

      <details v-if="notAvailableRows.length" class="cache-group cache-unavailable">
        <summary>Not available on this PC ({{ notAvailableRows.length }})</summary>
        <ul class="cache-simple-list">
          <li v-for="candidate in notAvailableRows" :key="candidate.providerId">
            <span class="cache-unavailable-item">
              <input :id="domID('select', candidate.providerId)" type="checkbox" disabled :aria-describedby="domID('reason', candidate.providerId)" />
              <span>
                <label :for="domID('select', candidate.providerId)"><strong>{{ candidate.name }}</strong></label>
                <small :id="domID('reason', candidate.providerId)">{{ statusLabel(candidate.status) }}<template v-if="candidate.message"> · {{ candidate.message }}</template></small>
              </span>
            </span>
          </li>
        </ul>
      </details>

      <div class="cache-summary-bar" role="region" aria-label="Selection summary">
        <div>
          <strong>{{ selectedCandidates.length ? `${selectedCandidates.length} selected` : "Nothing selected" }}</strong>
          <span v-if="selectedEstimate" class="muted">{{ selectedEstimate }}</span>
          <small class="muted">Estimates use logical size. Each cache is checked again right before it is cleaned.</small>
        </div>
        <div class="cache-summary-actions">
          <button type="button" class="secondary" :disabled="selectedCandidates.length === 0" @click="clearSelection">Clear selection</button>
          <button ref="cleanSelectedButton" type="button" :disabled="selectedCandidates.length === 0" @click="openConfirm">Clean selected</button>
        </div>
      </div>
    </template>

    <!-- Review step -->
    <div v-if="phase === 'confirm'" class="cache-confirm" role="group" aria-labelledby="cache-confirm-title">
      <h3 id="cache-confirm-title" ref="confirmHeading" tabindex="-1">Clean {{ plural(selectedCandidates.length, "developer cache", "developer caches") }}?</h3>
      <p class="muted">
        <template v-if="selectedEstimate">{{ selectedEstimate }}. </template>Each cache is checked again just before it is cleaned; anything in use is skipped, not forced.
      </p>
      <ul class="cache-confirm-list">
        <li v-for="candidate in selectedCandidates" :key="candidate.providerId" :class="{ 'cache-danger-row': candidate.risk === 'Danger' }">
          <div>
            <strong>{{ candidate.name }}</strong>
            <span class="cache-confirm-meta">
              <span v-if="candidate.risk" class="cache-badge" :class="`cache-risk-${candidate.risk.toLowerCase()}`">{{ candidate.risk }}</span>
              <span>{{ freesLabel(candidate) }}</span>
              <span v-if="candidate.recoveryCost">· {{ candidate.recoveryCost }}</span>
            </span>
          </div>
          <p>{{ candidate.consequence || "No consequence text was reported for this cache." }}</p>
          <p v-if="candidate.inUse.warning" class="cache-confirm-warning">{{ inUseMessages(candidate).join(" ") || "The in-use check reported a warning." }}</p>
        </li>
      </ul>

      <div v-if="selectedDanger.length" class="cache-danger-confirm">
        <input id="cache-danger-confirm" v-model="dangerConfirmed" type="checkbox" />
        <label for="cache-danger-confirm">
          <strong>Confirm the Danger items</strong>
          <span>I have read what happens to {{ selectedDanger.map((c) => c.name).join(", ") }} and want to clean {{ selectedDanger.length === 1 ? "it" : "them" }}.</span>
        </label>
      </div>

      <div class="cache-confirm-actions">
        <button type="button" class="secondary" @click="cancelConfirm">Cancel</button>
        <button type="button" :disabled="!canConfirm" :aria-describedby="selectedDanger.length && !dangerConfirmed ? 'cache-danger-hint' : undefined" @click="executeCleanup">Clean {{ plural(selectedCandidates.length, "cache", "caches") }}</button>
      </div>
      <p v-if="selectedDanger.length && !dangerConfirmed" id="cache-danger-hint" class="muted cache-hint">Tick the Danger confirmation to continue.</p>
    </div>

    <!-- Running -->
    <div v-if="phase === 'running'" class="cache-busy">
      <span class="cache-progress" aria-hidden="true"><i></i></span>
      <p>Cleaning {{ plural(selectedCandidates.length, "cache", "caches") }} one at a time. Results appear when every item has finished.</p>
    </div>

    <!-- Results -->
    <div v-if="phase === 'results' && outcome" class="cache-results">
      <h3 ref="resultsHeading" tabindex="-1">Cleanup finished</h3>
      <p class="muted">{{ new Date(outcome.finishedAt).toLocaleString() }}<template v-if="outcomeDuration"> · {{ outcomeDuration }}</template> · The review is used up; review again before the next cleanup.</p>

      <dl class="cache-result-metrics">
        <div><dt>Freed (logical)</dt><dd>{{ formatMeasurement(outcome.totalFreed) }}<template v-if="outcome.unmeasuredItems > 0"> + {{ outcome.unmeasuredItems }} not measured</template></dd></div>
        <div><dt>Succeeded</dt><dd>{{ outcome.succeeded }}</dd></div>
        <div><dt>Skipped</dt><dd>{{ outcome.skipped }}</dd></div>
        <div><dt>Failed</dt><dd>{{ outcome.failed }}</dd></div>
      </dl>

      <div class="cache-table-wrap">
        <table class="cache-table">
          <caption class="cache-sr-only">Result for each cleaned cache</caption>
          <thead>
            <tr>
              <th scope="col">Cache</th>
              <th scope="col">Result</th>
              <th scope="col" class="cache-num">Before → after</th>
              <th scope="col" class="cache-num">Freed</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in outcomeItems" :key="item.providerId">
              <td class="cache-name"><strong>{{ item.name }}</strong><small v-if="item.message" class="cache-reason cache-reason-flat">{{ item.message }}</small></td>
              <td><span class="cache-badge" :class="`cache-status-${item.status}`">{{ outcomeLabel(item.status) }}</span></td>
              <td class="cache-num">{{ formatMeasurement(item.before) }} → {{ formatMeasurement(item.after) }}</td>
              <td class="cache-num">{{ formatMeasurement(item.freed) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="muted cache-hint">Freed values are logical sizes measured before and after each cache was cleaned.</p>

      <section class="cache-volumes" aria-labelledby="cache-volumes-title">
        <h4 id="cache-volumes-title">Drive free space</h4>
        <p class="muted">Physical free space reported by Windows before and after the whole run. It also moves with changes other programs made during cleanup, so it can differ from the freed total.</p>
        <ul v-if="outcomeVolumes.length" class="cache-simple-list">
          <li v-for="volume in outcomeVolumes" :key="volume.volume">
            <span><strong>{{ volume.volume }}</strong></span>
            <b>{{ formatMeasurement(volume.before) }} → {{ formatMeasurement(volume.after) }}</b>
          </li>
        </ul>
        <p v-else class="muted">Unavailable</p>
      </section>
    </div>

    <p v-if="phase === 'idle' && !error" class="muted cache-idle">Select Review caches to see sizes, risk and recovery cost for each developer cache.</p>
  </section>
</template>
