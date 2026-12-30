<script setup lang="ts">
// Settings: Windows 11 setting rows. Each change is saved as it is made; when
// saving fails the row shows why and the previous value comes back.
import { computed, nextTick, ref, watch } from "vue";
import { backend, folderRejection, plural, rawError, type AppSettings, type UIError } from "../backend";
import { applyAppearance, dashboard, loadSettings, normalizeSettings, projectDiscovery, refreshProjects, settings, settingsLoadError } from "../store";
import AppIcon from "../components/AppIcon.vue";
import InfoBar from "../components/InfoBar.vue";
import DiagnosticsSection from "./DiagnosticsSection.vue";

type RowKey = "theme" | "reducedMotion" | "keepRunningInBackground" | "startAtLogin" | "workspaceRoot" | "projectExclusions";

const version = __APP_VERSION__;

const rowErrors = ref<Partial<Record<RowKey, UIError>>>({});
const saving = ref<RowKey | "">("");
const editingFolder = ref(false);
const folderInput = ref("");
const folderInputElement = ref<HTMLInputElement | null>(null);
const exclusionsOpen = ref(false);
const exclusionInput = ref(settings.value.projectExclusions.join("\n"));
let queue: Promise<unknown> = Promise.resolve();

watch(() => settings.value.projectExclusions, (value) => { exclusionInput.value = value.join("\n"); });

function save(key: RowKey, patch: Partial<AppSettings>, failure: (raw: string) => UIError) {
  const previous = settings.value;
  const next = normalizeSettings({ ...previous, ...patch });
  const errors = { ...rowErrors.value };
  delete errors[key];
  rowErrors.value = errors;
  settings.value = next;
  if (key === "theme" || key === "reducedMotion") applyAppearance(next);
  const run = async () => {
    saving.value = key;
    try {
      const saved = normalizeSettings(await backend.saveSettings(next));
      settings.value = saved;
      applyAppearance(saved);
      if (key === "workspaceRoot") {
        projectDiscovery.value = null;
        editingFolder.value = false;
        await refreshProjects();
      }
      return true;
    } catch (cause) {
      settings.value = previous;
      applyAppearance(previous);
      rowErrors.value = { ...rowErrors.value, [key]: failure(rawError(cause)) };
      return false;
    } finally {
      saving.value = "";
    }
  };
  const result = queue.then(run, run);
  queue = result;
  return result;
}

const genericFailure = (raw: string): UIError => ({ title: "Couldn't save this change.", raw });

function setTheme(event: Event) {
  const input = event.target as HTMLInputElement;
  if (!input.checked) return;
  const theme = input.value as AppSettings["theme"];
  if (theme === settings.value.theme) return;
  void save("theme", { theme }, genericFailure);
}

function setToggle(key: "reducedMotion" | "keepRunningInBackground" | "startAtLogin", event: Event) {
  void save(key, { [key]: (event.target as HTMLInputElement).checked }, genericFailure);
}

async function openFolderEditor() {
  folderInput.value = settings.value.workspaceRoot ?? "";
  editingFolder.value = true;
  await nextTick();
  folderInputElement.value?.focus();
}

function saveFolder() {
  const value = folderInput.value.trim();
  void save("workspaceRoot", { workspaceRoot: value || undefined }, (raw) => ({ title: folderRejection(raw), raw }));
}

function removeFolder() {
  folderInput.value = "";
  void save("workspaceRoot", { workspaceRoot: undefined }, genericFailure);
}

function cancelFolder() {
  editingFolder.value = false;
  const errors = { ...rowErrors.value };
  delete errors.workspaceRoot;
  rowErrors.value = errors;
}

function saveExclusions() {
  const rules = exclusionInput.value.split("\n").map((entry) => entry.trim()).filter(Boolean);
  if (rules.join("\n") === settings.value.projectExclusions.join("\n")) return;
  void save("projectExclusions", { projectExclusions: rules }, genericFailure);
}

const exclusionCaption = computed(() => settings.value.projectExclusions.length
  ? `${plural(settings.value.projectExclusions.length, "folder", "folders")}, relative to the projects folder`
  : "Nothing skipped");

const themeOptions: Array<{ value: AppSettings["theme"]; label: string }> = [
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
  { value: "system", label: "Use Windows setting" },
];
</script>

<template>
  <section class="page" aria-labelledby="settings-title">
    <header class="page-head">
      <div class="grow"><h1 id="settings-title" tabindex="-1">Settings</h1></div>
    </header>
    <div class="scroll">
      <div class="wrap">
        <InfoBar v-if="settingsLoadError" severity="critical" :title="settingsLoadError.title" :raw="settingsLoadError.raw">
          <template #actions><button type="button" class="btn small" @click="loadSettings">Retry</button></template>
        </InfoBar>

        <h2 class="section-title first">Appearance</h2>
        <div class="cardgroup">
          <div class="card">
            <div class="srow">
              <div class="text"><span id="setting-theme-label">Theme</span><span id="setting-theme-hint" class="cap">Changes apply right away</span></div>
            </div>
            <div class="srow-extra">
              <!-- Native radio buttons: UI Automation exposes each one with SelectionItem,
                   and the arrow keys move and select inside the group (0.3.1). -->
              <div class="radio-group" role="radiogroup" aria-labelledby="setting-theme-label" aria-describedby="setting-theme-hint">
                <label v-for="option in themeOptions" :key="option.value" class="radio-option">
                  <input
                    :id="`setting-theme-${option.value}`"
                    class="radio"
                    type="radio"
                    name="setting-theme"
                    :value="option.value"
                    :checked="settings.theme === option.value"
                    @change="setTheme"
                  />
                  <span>{{ option.label }}</span>
                </label>
              </div>
            </div>
            <div v-if="rowErrors.theme" class="srow-extra"><InfoBar severity="critical" :title="rowErrors.theme.title" :raw="rowErrors.theme.raw" /></div>
          </div>
          <div class="card">
            <div class="srow">
              <div class="text"><label for="setting-motion">Reduce motion</label><span class="cap">Turns off animations</span></div>
              <span class="toggle-label"><span class="sec" aria-hidden="true">{{ settings.reducedMotion ? "On" : "Off" }}</span><input id="setting-motion" class="toggle" type="checkbox" role="switch" :checked="settings.reducedMotion" @change="setToggle('reducedMotion', $event)" /></span>
            </div>
            <div v-if="rowErrors.reducedMotion" class="srow-extra"><InfoBar severity="critical" :title="rowErrors.reducedMotion.title" :raw="rowErrors.reducedMotion.raw" /></div>
          </div>
        </div>

        <h2 class="section-title">Startup</h2>
        <div class="cardgroup">
          <div class="card">
            <div class="srow">
              <div class="text"><label for="setting-background">Keep running in the notification area</label><span class="cap">Closing the window hides it. Quit from the tray icon.</span></div>
              <span class="toggle-label"><span class="sec" aria-hidden="true">{{ settings.keepRunningInBackground ? "On" : "Off" }}</span><input id="setting-background" class="toggle" type="checkbox" role="switch" :checked="settings.keepRunningInBackground" @change="setToggle('keepRunningInBackground', $event)" /></span>
            </div>
            <div v-if="rowErrors.keepRunningInBackground" class="srow-extra"><InfoBar severity="critical" :title="rowErrors.keepRunningInBackground.title" :raw="rowErrors.keepRunningInBackground.raw" /></div>
          </div>
          <div class="card">
            <div class="srow">
              <div class="text"><label for="setting-login">Start when I sign in</label><span class="cap">Starts hidden when the option above is on</span></div>
              <span class="toggle-label"><span class="sec" aria-hidden="true">{{ settings.startAtLogin ? "On" : "Off" }}</span><input id="setting-login" class="toggle" type="checkbox" role="switch" :checked="settings.startAtLogin" @change="setToggle('startAtLogin', $event)" /></span>
            </div>
            <div v-if="rowErrors.startAtLogin" class="srow-extra"><InfoBar severity="critical" :title="rowErrors.startAtLogin.title" :raw="rowErrors.startAtLogin.raw" /></div>
          </div>
        </div>

        <h2 class="section-title">Projects</h2>
        <div class="cardgroup">
          <div class="card">
            <div class="srow">
              <div class="text"><span>Projects folder</span><span class="cap">PenguinSpace looks for projects only inside this folder.</span></div>
              <template v-if="!editingFolder">
                <span class="sec ell folder-value">{{ settings.workspaceRoot || "Not set" }}</span>
                <button type="button" class="btn" :disabled="saving === 'workspaceRoot'" @click="openFolderEditor"><AppIcon name="folder" />{{ settings.workspaceRoot ? "Change…" : "Choose…" }}</button>
              </template>
            </div>
            <div v-if="editingFolder" class="srow-extra">
              <label class="sr-only" for="setting-folder">Projects folder path</label>
              <input
                id="setting-folder"
                ref="folderInputElement"
                v-model="folderInput"
                class="input folder-input"
                :class="{ invalid: Boolean(rowErrors.workspaceRoot) }"
                type="text"
                placeholder="For example D:\work"
                :aria-invalid="Boolean(rowErrors.workspaceRoot)"
                :aria-describedby="rowErrors.workspaceRoot ? 'setting-folder-error' : undefined"
                @keydown.enter.prevent="saveFolder"
                @keydown.escape.prevent="cancelFolder"
              />
              <template v-if="rowErrors.workspaceRoot">
                <span id="setting-folder-error" class="row-flex cap critical-text" role="alert"><AppIcon name="error" />{{ rowErrors.workspaceRoot.title }}</span>
                <details class="details cap"><summary><AppIcon name="chevron-right" />Details</summary><pre>{{ rowErrors.workspaceRoot.raw }}</pre></details>
              </template>
              <div class="row-flex">
                <button type="button" class="btn accent" :disabled="saving === 'workspaceRoot' || !folderInput.trim()" @click="saveFolder">{{ saving === "workspaceRoot" ? "Saving…" : "Use this folder" }}</button>
                <button type="button" class="btn" :disabled="saving === 'workspaceRoot'" @click="cancelFolder">Cancel</button>
                <span class="grow"></span>
                <button v-if="settings.workspaceRoot" type="button" class="btn subtle" :disabled="saving === 'workspaceRoot'" @click="removeFolder">Remove folder</button>
              </div>
            </div>
          </div>
          <div class="card">
            <div class="srow">
              <div class="text"><span>Skip when measuring</span><span class="cap">{{ exclusionCaption }}</span></div>
              <button
                type="button"
                class="btn subtle icon-only"
                :aria-expanded="exclusionsOpen"
                aria-controls="setting-exclusions"
                :aria-label="exclusionsOpen ? 'Hide folders to skip' : 'Show folders to skip'"
                @click="exclusionsOpen = !exclusionsOpen"
              ><AppIcon :name="exclusionsOpen ? 'chevron-down' : 'chevron-right'" /></button>
            </div>
            <div v-if="exclusionsOpen" id="setting-exclusions" class="srow-extra">
              <textarea v-model="exclusionInput" class="textarea" rows="4" aria-label="Folders to skip, one per line" placeholder="web-shop\node_modules\.cache" @change="saveExclusions"></textarea>
              <span class="cap sec">One folder per line, relative to the projects folder. Saved when you leave the box.</span>
              <InfoBar v-if="rowErrors.projectExclusions" severity="critical" :title="rowErrors.projectExclusions.title" :raw="rowErrors.projectExclusions.raw" />
            </div>
          </div>
        </div>

        <h2 class="section-title">About</h2>
        <div class="cardgroup">
          <div class="card srow">
            <div class="text"><span>PenguinSpace {{ version }}</span><span class="cap">Every cleanup asks you first. Danger items are never preselected.</span></div>
          </div>
        </div>

        <DiagnosticsSection v-if="dashboard?.diagnostics" />
      </div>
    </div>
  </section>
</template>
