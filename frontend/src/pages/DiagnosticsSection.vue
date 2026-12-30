<script setup lang="ts">
// Diagnostics: the in-memory fixture cleanup and the Windows UAC probe. Shown
// only in a debug build or when PenguinSpace runs with --diagnostics. Neither
// can run a shell command or touch a real cache.
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { backend, formatBytes, rawError, type ElevationStatus, type ProbeMode, type Scenario, type UIError } from "../backend";
import InfoBar from "../components/InfoBar.vue";

const scenario = ref<Scenario | null>(null);
const running = ref(false);
const elevation = ref<ElevationStatus | null>(null);
const starting = ref(false);
const error = ref<UIError | null>(null);
let poller: ReturnType<typeof setInterval> | undefined;

const terminal = ["succeeded", "failed", "cancelled", "timed-out"];
const probeBusy = computed(() => starting.value || (elevation.value !== null && !terminal.includes(elevation.value.state)));

onMounted(() => {
  poller = setInterval(async () => {
    try {
      const status = await backend.elevationStatus();
      if (status.id) elevation.value = status;
    } catch {
      // A failed poll leaves the last status in place.
    }
  }, 500);
});

onBeforeUnmount(() => {
  if (poller) clearInterval(poller);
});

async function runFixture() {
  running.value = true;
  error.value = null;
  try {
    scenario.value = await backend.runFixtureScenario();
  } catch (cause) {
    error.value = { title: "The test cleanup didn't run.", raw: rawError(cause) };
  } finally {
    running.value = false;
  }
}

async function startProbe(mode: ProbeMode) {
  if (probeBusy.value) return;
  starting.value = true;
  error.value = null;
  try {
    elevation.value = await backend.startElevationProbe(mode);
  } catch (cause) {
    error.value = { title: "The administrator check didn't start.", raw: rawError(cause) };
  } finally {
    starting.value = false;
  }
}

async function cancelProbe() {
  error.value = null;
  try {
    elevation.value = await backend.cancelElevationProbe();
  } catch (cause) {
    error.value = { title: "The administrator check couldn't be cancelled.", raw: rawError(cause) };
  }
}
</script>

<template>
  <h2 class="section-title">Diagnostics</h2>
  <InfoBar v-if="error" severity="critical" :title="error.title" :raw="error.raw" />
  <div class="cardgroup">
    <div class="card srow">
      <div class="text">
        <span>Test cleanup</span>
        <span class="cap">Runs scan, plan, confirm, clean and check on an in-memory test cache. Nothing on disk changes.</span>
        <span v-if="scenario" class="cap">Done. {{ formatBytes(scenario.verification.reclaimedActual.bytes) }} freed from the test cache.</span>
      </div>
      <button type="button" class="btn" :disabled="running" @click="runFixture">{{ running ? "Running…" : "Run test" }}</button>
    </div>
    <div class="card">
      <div class="srow">
        <div class="text">
          <span>Administrator check</span>
          <span class="cap">Starts an elevated helper that does nothing but report back. Windows asks for permission first.</span>
          <span v-if="elevation" class="cap">State: {{ elevation.state }}<template v-if="elevation.message"> · {{ elevation.message }}</template></span>
        </div>
      </div>
      <div class="srow-extra">
        <div class="row-flex row-wrap">
          <button type="button" class="btn" :disabled="probeBusy" @click="startProbe('consent')">Test permission</button>
          <button type="button" class="btn" :disabled="probeBusy" @click="startProbe('cancellation-test')">Test cancel</button>
          <button type="button" class="btn" :disabled="probeBusy" @click="startProbe('timeout-test')">Test timeout</button>
          <button type="button" class="btn subtle" :disabled="!probeBusy || starting" @click="cancelProbe">Cancel check</button>
        </div>
      </div>
    </div>
  </div>
</template>
