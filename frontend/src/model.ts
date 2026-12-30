// Types returned by the Go services, plus pure formatting helpers. backend.ts
// re-exports this module and adds the Wails calls; the headless UI gallery
// replaces backend.ts with a mock that re-exports the same module.

export type MeasurementKind = "measured-logical" | "estimated-logical" | "measured-physical" | "unavailable";
export type Measurement = { bytes: number; kind: MeasurementKind };

export type ProbeMode = "consent" | "cancellation-test" | "timeout-test";

export type Dashboard = {
  applicationName: string;
  stage: string;
  safetyMessage: string;
  diagnostics: boolean;
  backdrop: string;
};

export type Scenario = {
  scan: { providerId: string; items: Array<{ name: string; measured: { bytes: number } }> };
  plan: { actions: Array<{ risk: string; recoveryCost: string; consequence: string; estimated: { bytes: number } }> };
  execution: { executed: boolean; destructive: boolean; message: string };
  verification: { reclaimedActual: { bytes: number } };
};

export type ElevationStatus = {
  id: string;
  actionId: string;
  state: string;
  message: string;
  updatedAt: string;
};

export type ProviderStatus = "available" | "needs-configuration" | "unavailable" | "not-applicable" | "workspace-required";

export type WorkspaceRoot = { path: string };

export type AppSettings = {
  theme: "system" | "dark" | "light";
  workspaceRoot?: string;
  projectExclusions: string[];
  reducedMotion: boolean;
  keepRunningInBackground: boolean;
  startAtLogin: boolean;
};

export type HistoryRecord = {
  id: string;
  providerId: string;
  planId: string;
  reclaimedBytes: number;
  reclaimedKind: MeasurementKind;
  createdAt: string;
};

export type DockerRelationshipObservation = {
  kind: string;
  count: number;
  available: boolean;
};

export type DockerScopedResource = {
  id: string;
  kind: string;
  name: string;
  scope: "compose-project" | "unscoped";
  labels: { project?: string; service?: string; network?: string; volume?: string };
  relationships: DockerRelationshipObservation[];
  relatedResourceId?: string;
  stateful: boolean;
  risk: string;
};

export type DockerResourceTotal = {
  kind: string;
  name: string;
  count: number;
  countAvailable: boolean;
  size: Measurement;
  reclaimable: Measurement;
  stateful: boolean;
  boundary: string;
};

export type DockerAwareness = {
  daemon: {
    cliAvailable: boolean;
    available: boolean;
    executablePath?: string;
    version?: string;
    operatingSystem?: string;
    architecture?: string;
    message: string;
  };
  inspectedAt: string;
  resources: DockerResourceTotal[] | null;
  ownershipGroups: Array<{
    scope: "compose-project" | "unscoped";
    project?: string;
    resources: DockerScopedResource[] | null;
  }> | null;
  ownershipComplete: boolean;
  builder: {
    scope: "selected-builder";
    name: string;
    count: number;
    countAvailable: boolean;
    sharedCount: number;
    records: Array<{ id: string; shared: boolean; mutable: boolean; reclaimable: boolean }> | null;
    boundary: string;
  };
  warnings: string[] | null;
};

export type DockerNetworkRemovalPlan = {
  id: string;
  networkId: string;
  networkName: string;
  project: string;
  networkLabel: string;
  risk: "Review";
  consequence: string;
  createdAt: string;
};

export type DockerNetworkRemovalOutcome = {
  planId: string;
  networkId: string;
  networkName: string;
  removalCommandAttempted: boolean;
  removalCommandCompleted: boolean;
  verifiedAbsent: boolean;
  awarenessRefreshed: boolean;
  historyRecorded: boolean;
  reclaimedActual: Measurement;
  message: string;
  failure?: string;
  awareness: DockerAwareness;
};

export type ProjectEcosystem = "node" | "rust" | "python" | "gradle" | "maven";

export type ProjectSkipKind =
  | "reparse-point"
  | "excluded-metadata"
  | "unclaimed-generated-name"
  | "depth-limit"
  | "unreadable"
  | "excluded-by-rule"
  | "non-regular";

export type ProjectSkippedPath = { relativePath: string; kind: ProjectSkipKind; reason: string };

// A modification-time-only signal, decided 2026-08-14: it is never "last used" or
// "last accessed" because NTFS disables access-time updates by default. Available
// is false whenever the value is not meaningful; show nothing in that case,
// never a fallback date.
export type TimeObservation = { value?: string; available: boolean };

export type ProjectArtifactObservation = {
  name: string;
  path: string;
  relativePath: string;
  ecosystem: ProjectEcosystem;
  storageClass: string;
  risk: string;
  recoveryCost: string;
  measured: Measurement;
  lastModified: TimeObservation;
  boundary: string;
};

export type ProjectObservation = {
  name: string;
  path: string;
  relativePath: string;
  ecosystems: ProjectEcosystem[] | null;
  markers: string[] | null;
  lastModified: TimeObservation;
  artifacts: ProjectArtifactObservation[] | null;
};

export type ProjectDiscovery = {
  root: string;
  rootApproved: boolean;
  inspectedAt: string;
  complete: boolean;
  truncated: boolean;
  projects: ProjectObservation[] | null;
  skipped: ProjectSkippedPath[] | null;
  warnings: string[] | null;
  message: string;
  boundary: string;
};

export type ProjectExclusionRule = { rule: string; relativePath: string; matched: boolean };

export type ProjectArtifactMeasurement = {
  name: string;
  path: string;
  relativePath: string;
  ecosystem: ProjectEcosystem;
  storageClass: string;
  risk: string;
  recoveryCost: string;
  measured: Measurement;
  reclaimable: Measurement;
  files: number;
  directories: number;
  complete: boolean;
  truncated: boolean;
  lastModified: TimeObservation;
  skipped: ProjectSkippedPath[] | null;
  boundary: string;
};

export type ProjectArtifactRemovalMethod = "filesystem-fallback";

export type ProjectArtifactRemovalPlan = {
  id: string;
  root: string;
  projectPath: string;
  artifactPath: string;
  artifactName: string;
  relativePath: string;
  ecosystem: ProjectEcosystem;
  risk: "Review";
  recoveryCost: string;
  method: ProjectArtifactRemovalMethod;
  consequence: string;
  measuredBefore: Measurement;
  createdAt: string;
};

export type ProjectArtifactRemovalOutcome = {
  planId: string;
  artifactPath: string;
  artifactName: string;
  method: ProjectArtifactRemovalMethod;
  removalAttempted: boolean;
  removalCompleted: boolean;
  verifiedAbsent: boolean;
  measuredBefore: Measurement;
  measuredAfter: Measurement;
  reclaimedActual: Measurement;
  historyRecorded: boolean;
  message: string;
  failure?: string;
};

export type ProjectMeasurement = {
  name: string;
  path: string;
  relativePath: string;
  root: string;
  measuredAt: string;
  artifacts: ProjectArtifactMeasurement[] | null;
  total: Measurement;
  reclaimable: Measurement;
  complete: boolean;
  truncated: boolean;
  cancelled: boolean;
  exclusions: ProjectExclusionRule[] | null;
  warnings: string[] | null;
  message: string;
  boundary: string;
};

export type WSLDistribution = {
  name: string;
  state: "running" | "stopped" | "unknown";
  version: number;
  versionAvailable: boolean;
  vhdx: {
    path?: string;
    pathAvailable: boolean;
    physicalSize: Measurement;
    logicalUsage: Measurement;
    compactable: Measurement;
    message: string;
  };
};

export type WSLAwareness = {
  cliAvailable: boolean;
  available: boolean;
  executablePath?: string;
  inspectedAt: string;
  distributions: WSLDistribution[] | null;
  warnings: string[] | null;
  message: string;
};

export type CacheRisk = "Safe" | "Review" | "Danger";
export type CacheRecoveryCost = "Instant" | "Download" | "Rebuild" | "State Loss";

export type InUseState = {
  checked: boolean;
  blocked: boolean;
  warning: boolean;
  matches: Array<{ image: string; count: number }> | null;
  messages: string[] | null;
};

export type CacheCandidate = {
  providerId: string;
  name: string;
  status: ProviderStatus;
  message: string;
  version?: string;
  locations: string[] | null;
  observed: Measurement;
  estimated: Measurement;
  risk?: CacheRisk;
  recoveryCost?: CacheRecoveryCost;
  consequence?: string;
  sizeOnly: boolean;
  selectable: boolean;
  inUse: InUseState;
  planId?: string;
};

export type CacheReview = {
  id: string;
  createdAt: string;
  candidates: CacheCandidate[] | null;
  knownEstimate: Measurement;
  unknownEstimateCount: number;
};

export type CacheItemStatus = "succeeded" | "skipped-in-use" | "failed";

export type CacheItemOutcome = {
  providerId: string;
  name: string;
  status: CacheItemStatus;
  message: string;
  before: Measurement;
  after: Measurement;
  freed: Measurement;
  inUse: InUseState;
  historyRecorded: boolean;
  attempted: boolean;
};

export type CacheBatchOutcome = {
  reviewId: string;
  startedAt: string;
  finishedAt: string;
  items: CacheItemOutcome[] | null;
  totalFreed: Measurement;
  unmeasuredItems: number;
  succeeded: number;
  skipped: number;
  failed: number;
  volumes: Array<{ volume: string; before: Measurement; after: Measurement }> | null;
};

// ---------- Sizes ----------

export function hasBytes(measurement: Measurement | null | undefined): measurement is Measurement {
  return Boolean(measurement) &&
    (measurement!.kind === "measured-logical" || measurement!.kind === "estimated-logical" || measurement!.kind === "measured-physical") &&
    Number.isFinite(measurement!.bytes) && measurement!.bytes >= 0;
}

// Binary values (1 KB = 1024 bytes) with the File Explorer labels KB, MB and GB,
// so a number matches the folder's Properties dialog (M8 choice 7). At most three
// significant digits. A kind outside the known measurement kinds, or a value that
// is not a finite non-negative number, renders "—" so an unknown size is never 0.
export function formatBytes(bytes: number, kind?: string) {
  if (kind !== undefined && kind !== "measured-logical" && kind !== "estimated-logical" && kind !== "measured-physical") return "—";
  if (!Number.isFinite(bytes) || bytes < 0) return "—";
  if (bytes === 0) return "0 KB";
  const units = ["bytes", "KB", "MB", "GB", "TB"];
  const exponent = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  if (exponent === 0) return `${bytes} bytes`;
  return `${(bytes / 1024 ** exponent).toLocaleString("en-US", { maximumSignificantDigits: 3 })} ${units[exponent]}`;
}

export function formatMeasurement(measurement: Measurement | null | undefined) {
  if (!measurement) return "—";
  return formatBytes(measurement.bytes, measurement.kind);
}

export function plural(count: number, one: string, many: string) {
  return `${count} ${count === 1 ? one : many}`;
}

// ---------- Dates ----------

function sameDay(a: Date, b: Date) {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

function parseDate(value: string | undefined) {
  if (!value) return null;
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? null : parsed;
}

function clock(date: Date) {
  return date.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
}

function shortDate(date: Date, now: Date) {
  return date.toLocaleDateString(undefined, date.getFullYear() === now.getFullYear()
    ? { month: "short", day: "numeric" }
    : { year: "numeric", month: "short", day: "numeric" });
}

// "today at 10:05", "yesterday at 9:40", "Aug 18 at 10:05".
export function formatWhen(value: string | undefined, now = new Date()) {
  const date = parseDate(value);
  if (!date) return "";
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, now)) return `today at ${clock(date)}`;
  if (sameDay(date, yesterday)) return `yesterday at ${clock(date)}`;
  return `${shortDate(date, now)} at ${clock(date)}`;
}

// History dates: "Today, 10:12", "Yesterday", "Aug 18".
export function formatHistoryDate(value: string, now = new Date()) {
  const date = parseDate(value);
  if (!date) return "—";
  const yesterday = new Date(now);
  yesterday.setDate(now.getDate() - 1);
  if (sameDay(date, now)) return `Today, ${clock(date)}`;
  if (sameDay(date, yesterday)) return "Yesterday";
  return shortDate(date, now);
}

export function formatFullDate(value: string) {
  const date = parseDate(value);
  return date ? date.toLocaleString(undefined, { dateStyle: "full", timeStyle: "short" }) : "";
}

// Project and folder change dates: "changed Aug 18". Empty when unknown.
export function formatChanged(observation: TimeObservation | undefined, now = new Date()) {
  if (!observation?.available) return "";
  const date = parseDate(observation.value);
  return date ? `changed ${shortDate(date, now)}` : "";
}

export const changedTooltip = "When the folder's contents last changed, not when it was last used";

// ---------- Names ----------

const providerNames: Record<string, string> = {
  "bun.global-cache": "Bun global cache",
  "npm.global-cache": "npm cache",
  "pnpm.global-store": "pnpm store",
  "uv.global-cache": "uv cache",
  "yarn.classic-global-cache": "Yarn Classic cache",
  "nuget.http-cache": "NuGet HTTP cache",
  "nuget.global-packages": "NuGet global packages",
  "nuget.temp": "NuGet temporary folder",
  "nuget.plugins-cache": "NuGet plugins cache",
  "cypress.binary-cache": "Cypress binary cache",
  "pip.cache": "pip cache",
  "go.build-cache": "Go build cache",
  "go.module-cache": "Go module cache",
  "cargo.registry": "Cargo registry downloads and sources",
  "sccache.local-cache": "sccache local cache",
  "cargo.workspace-target": "Cargo target",
  "gradle.workspace-build": "Gradle build output",
  "maven.workspace-target": "Maven target",
  "playwright.hermetic-browsers": "Playwright browsers",
  "fixture.cache": "Test cache",
  "docker.network": "Docker network",
  "project.artifact-removal": "Project folder",
};

export function providerName(providerId: string) {
  return providerNames[providerId] ?? "Developer cache";
}

// The provider a raw backend error names, if any, for a specific error sentence.
export function providerNamedIn(raw: string) {
  const id = Object.keys(providerNames).find((key) => raw.includes(key));
  return id ? providerNames[id] : "";
}

export const ecosystemNames: Record<string, string> = {
  node: "Node.js",
  rust: "Rust",
  python: "Python",
  gradle: "Gradle",
  maven: "Maven",
};

// ---------- Errors ----------

// The raw error exactly as the backend returned it, with the "Error:" prefix
// stripped. It is shown only inside a Details disclosure.
export function rawError(cause: unknown): string {
  let text: string;
  if (cause instanceof Error) text = cause.message;
  else if (typeof cause === "string") text = cause;
  else if (cause && typeof cause === "object" && "message" in cause) text = String((cause as { message: unknown }).message);
  else text = String(cause);
  return text.replace(/^(\s*Error:\s*)+/i, "").trim();
}

export const isDatabaseBusy = (raw: string) => /SQLITE_BUSY|database is locked/i.test(raw);
export const isSharingViolation = (raw: string) => /being used by another process|sharing violation/i.test(raw);

// The sentence shown at the Projects folder field when the backend rejects a
// folder. The raw reason stays under Details.
export function folderRejection(raw: string) {
  if (/home directory/i.test(raw)) return "Your user folder is too wide. Choose the folder that holds your projects.";
  if (/filesystem root/i.test(raw)) return "A whole drive is too wide. Choose the folder that holds your projects.";
  if (/not absolute/i.test(raw)) return "Enter the full path, for example D:\\work.";
  if (/cannot find|not find|no such file|does not exist/i.test(raw)) return "PenguinSpace can't find this folder.";
  return "PenguinSpace can't use this folder.";
}

export type UIError = { title: string; text?: string; raw: string };
