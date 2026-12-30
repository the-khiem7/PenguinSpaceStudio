// Shared state for the six pages. Every value comes from a backend call; the
// frontend never owns a cleanup target or command.
import { computed, ref } from "vue";
import {
  backend,
  rawError,
  isDatabaseBusy,
  type AppSettings,
  type CacheBatchOutcome,
  type CacheReview,
  type Dashboard,
  type DockerAwareness,
  type HistoryRecord,
  type ProjectDiscovery,
  type ProjectMeasurement,
  type UIError,
  type WSLAwareness,
} from "./backend";

export type PageID = "home" | "developer-tools" | "containers" | "projects" | "history" | "settings";

export const pages: Array<{ id: PageID; label: string; icon: string }> = [
  { id: "home", label: "Home", icon: "home" },
  { id: "developer-tools", label: "Developer tools", icon: "developer-tools" },
  { id: "containers", label: "Containers & WSL", icon: "containers" },
  { id: "projects", label: "Projects", icon: "projects" },
  { id: "history", label: "History", icon: "history" },
  { id: "settings", label: "Settings", icon: "settings" },
];

export const activePage = ref<PageID>("home");

export function navigate(page: PageID) {
  activePage.value = page;
  const label = pages.find((entry) => entry.id === page)?.label ?? "PenguinSpace";
  const title = `${label} - PenguinSpace`;
  document.title = title;
  backend.setWindowTitle(title).catch(() => undefined);
}

// ---------- Startup ----------

export const dashboard = ref<Dashboard | null>(null);
export const starting = ref(true);
export const startError = ref<UIError | null>(null);

// ---------- Settings ----------

export const defaultSettings: AppSettings = { theme: "system", projectExclusions: [], reducedMotion: false, keepRunningInBackground: false, startAtLogin: false };
export const settings = ref<AppSettings>({ ...defaultSettings });
export const settingsLoadError = ref<UIError | null>(null);

// The theme is applied before the first paint by color-scheme "light dark";
// data-theme is set on <html> only when the saved setting forces a theme.
export function applyAppearance(value: AppSettings) {
  const root = document.documentElement;
  if (value.theme === "light" || value.theme === "dark") root.dataset.theme = value.theme;
  else delete root.dataset.theme;
  root.classList.toggle("reduced-motion", value.reducedMotion);
}

export function normalizeSettings(value: AppSettings): AppSettings {
  return { ...value, projectExclusions: value.projectExclusions ?? [] };
}

export async function loadSettings() {
  settingsLoadError.value = null;
  try {
    settings.value = normalizeSettings(await backend.settings());
    applyAppearance(settings.value);
  } catch (cause) {
    settingsLoadError.value = { title: "Settings couldn't be loaded. Defaults are in use.", raw: rawError(cause) };
  }
}

// ---------- History ----------

export const historyRecords = ref<HistoryRecord[]>([]);
export const historyLoading = ref(false);
export const historyError = ref<UIError | null>(null);

export async function refreshHistory() {
  historyLoading.value = true;
  historyError.value = null;
  try {
    historyRecords.value = ((await backend.recentHistory()) ?? []) as HistoryRecord[];
  } catch (cause) {
    const raw = rawError(cause);
    historyError.value = {
      title: "History couldn't be loaded.",
      text: isDatabaseBusy(raw) ? "Another PenguinSpace window may be using it." : undefined,
      raw,
    };
  } finally {
    historyLoading.value = false;
  }
}

export const freedThisMonth = computed(() => {
  const now = new Date();
  return historyRecords.value
    .filter((record) => record.reclaimedKind === "measured-logical")
    .filter((record) => {
      const date = new Date(record.createdAt);
      return date.getFullYear() === now.getFullYear() && date.getMonth() === now.getMonth();
    });
});

// ---------- Docker and WSL ----------

export const dockerAwareness = ref<DockerAwareness | null>(null);
export const dockerLoading = ref(false);
export const dockerError = ref<UIError | null>(null);
export const wslAwareness = ref<WSLAwareness | null>(null);
export const wslLoading = ref(false);
export const wslError = ref<UIError | null>(null);

export async function refreshDocker() {
  dockerLoading.value = true;
  dockerError.value = null;
  try {
    dockerAwareness.value = await backend.inspectDockerAwareness();
  } catch (cause) {
    dockerAwareness.value = null;
    dockerError.value = { title: "Couldn't read Docker.", raw: rawError(cause) };
  } finally {
    dockerLoading.value = false;
  }
}

export async function refreshWSL() {
  wslLoading.value = true;
  wslError.value = null;
  try {
    wslAwareness.value = await backend.inspectWSLAwareness();
  } catch (cause) {
    wslAwareness.value = null;
    wslError.value = { title: "Couldn't read WSL.", raw: rawError(cause) };
  } finally {
    wslLoading.value = false;
  }
}

// ---------- Projects ----------

export const projectDiscovery = ref<ProjectDiscovery | null>(null);
export const projectLoading = ref(false);
export const projectError = ref<UIError | null>(null);
// The last measurement, kept here so Home can show it.
export const projectMeasurement = ref<ProjectMeasurement | null>(null);

export async function refreshProjects() {
  if (!settings.value.workspaceRoot) {
    projectDiscovery.value = null;
    projectError.value = null;
    return;
  }
  projectLoading.value = true;
  projectError.value = null;
  try {
    projectDiscovery.value = await backend.discoverProjectStorage();
  } catch (cause) {
    projectError.value = { title: "Couldn't look for projects.", raw: rawError(cause) };
  } finally {
    projectLoading.value = false;
  }
}

// ---------- Developer caches ----------

export const cacheReview = ref<CacheReview | null>(null);
export const cacheScanning = ref(false);
export const cacheScanError = ref<UIError | null>(null);
export const cacheOutcome = ref<CacheBatchOutcome | null>(null);

export async function scanCaches(nameFor: (raw: string) => string) {
  if (cacheScanning.value) return false;
  cacheScanning.value = true;
  cacheScanError.value = null;
  try {
    cacheReview.value = await backend.reviewCacheCleanup();
    cacheOutcome.value = null;
    return true;
  } catch (cause) {
    const raw = rawError(cause);
    const name = nameFor(raw);
    cacheScanError.value = { title: "The scan didn't finish.", text: name ? `PenguinSpace couldn't read the ${name}.` : undefined, raw };
    return false;
  } finally {
    cacheScanning.value = false;
  }
}

// ---------- Startup sequence ----------

export async function start() {
  starting.value = true;
  try {
    dashboard.value = await backend.dashboard();
    if (dashboard.value.backdrop === "mica") document.documentElement.dataset.backdrop = "mica";
    else delete document.documentElement.dataset.backdrop;
  } catch (cause) {
    startError.value = { title: "PenguinSpace couldn't start its local service.", text: "Restart PenguinSpace.", raw: rawError(cause) };
  }
  await loadSettings();
  starting.value = false;
  await Promise.all([refreshHistory(), refreshDocker(), refreshWSL()]);
}
