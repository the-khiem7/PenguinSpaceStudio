<script setup lang="ts">
// History: what was cleaned, when, and what it freed. No plan IDs or
// measurement kinds are shown.
import { computed, ref } from "vue";
import { formatBytes, formatFullDate, formatHistoryDate, plural, providerName, type HistoryRecord } from "../backend";
import { freedThisMonth, historyError, historyLoading, historyRecords, navigate, refreshHistory } from "../store";
import AppIcon from "../components/AppIcon.vue";
import InfoBar from "../components/InfoBar.vue";
import EmptyState from "../components/EmptyState.vue";

// RecentHistory returns at most this many records.
const historyLimit = 20;
const filter = ref("");

function measured(record: HistoryRecord) {
  return record.reclaimedKind === "measured-logical" && Number.isFinite(record.reclaimedBytes) && record.reclaimedBytes >= 0;
}

const filtered = computed(() => {
  const query = filter.value.trim().toLocaleLowerCase();
  if (!query) return historyRecords.value;
  return historyRecords.value.filter((record) => providerName(record.providerId).toLocaleLowerCase().includes(query));
});

const monthBytes = computed(() => freedThisMonth.value.reduce((sum, record) => sum + record.reclaimedBytes, 0));
const totalBytes = computed(() => historyRecords.value.filter(measured).reduce((sum, record) => sum + record.reclaimedBytes, 0));
const oldest = computed(() => historyRecords.value.map((record) => record.createdAt).sort()[0] ?? "");
const totalLabel = computed(() => historyRecords.value.length >= historyLimit ? `Freed in the last ${historyLimit} cleanups` : "Freed in total");
</script>

<template>
  <section class="page" aria-labelledby="history-title" :aria-busy="historyLoading">
    <header class="page-head">
      <div class="grow">
        <h1 id="history-title" tabindex="-1">History</h1>
        <p class="sub"><span v-if="historyLoading" class="ring" aria-hidden="true"></span>Cleanups confirmed on this PC</p>
      </div>
      <div class="cmdbar">
        <label v-if="historyRecords.length" class="searchbox hide-compact">
          <AppIcon name="inspect" />
          <span class="sr-only">Filter</span>
          <input v-model="filter" class="input" type="search" placeholder="Filter" />
        </label>
        <button type="button" class="btn" :disabled="historyLoading" @click="refreshHistory"><AppIcon name="refresh" />{{ historyLoading ? "Refreshing…" : "Refresh" }}</button>
      </div>
    </header>
    <div class="scroll">
      <div class="wrap">
        <InfoBar v-if="historyError" severity="critical" :title="historyError.title" :text="historyError.text" :raw="historyError.raw">
          <template #actions><button type="button" class="btn small" :disabled="historyLoading" @click="refreshHistory">Retry</button></template>
        </InfoBar>

        <div v-if="historyRecords.length === 0 && (historyLoading || historyError)" class="card list" aria-hidden="true">
          <table class="t">
            <thead><tr><th>What</th><th>Date</th><th class="num">Freed</th></tr></thead>
            <tbody><tr v-for="n in 3" :key="n"><td><div class="skel" style="width:40%"></div></td><td><div class="skel" style="width:50%"></div></td><td><div class="skel" style="width:40%;margin-left:auto"></div></td></tr></tbody>
          </table>
        </div>

        <EmptyState v-else-if="historyRecords.length === 0" icon="history" title="No cleanups yet" text="Cleanups you confirm show up here with what they freed.">
          <button type="button" class="btn accent" @click="navigate('developer-tools')">Go to Developer tools</button>
        </EmptyState>

        <template v-else>
          <div class="grid3 wrap-compact">
            <div class="card tile"><span class="label">Freed this month</span><span class="value">{{ formatBytes(monthBytes) }}</span><span class="cap sec">{{ plural(freedThisMonth.length, "cleanup", "cleanups") }}</span></div>
            <div class="card tile"><span class="label">{{ totalLabel }}</span><span class="value">{{ formatBytes(totalBytes) }}</span><span class="cap sec">Since {{ formatHistoryDate(oldest) }}</span></div>
          </div>
          <div class="card list">
            <table class="t">
              <caption class="sr-only">Cleanups</caption>
              <thead><tr><th scope="col">What</th><th scope="col">Date</th><th scope="col" class="num">Freed</th></tr></thead>
              <tbody>
                <tr v-for="record in filtered" :key="record.id">
                  <td><b>{{ providerName(record.providerId) }}</b></td>
                  <td class="sec" :title="formatFullDate(record.createdAt)">{{ formatHistoryDate(record.createdAt) }}</td>
                  <td class="num"><span v-if="measured(record)">{{ formatBytes(record.reclaimedBytes) }}</span><span v-else class="ter">No size</span></td>
                </tr>
                <tr v-if="filtered.length === 0"><td colspan="3" class="sec">No cleanup matches "{{ filter.trim() }}".</td></tr>
              </tbody>
            </table>
          </div>
          <p class="footnote cap"><AppIcon name="info" /><span>Freed is the size of the files removed. Drive free space can change by a different amount.</span></p>
        </template>
      </div>
    </div>
  </section>
</template>
