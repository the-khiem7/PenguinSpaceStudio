import { AppService } from "../bindings/github.com/the-khiem7/PenguinSpaceStudio";
import { ProbeMode } from "../bindings/github.com/the-khiem7/PenguinSpaceStudio/internal/elevation";

export { ProbeMode as ElevationProbeMode };

export type MeasurementKind = "measured-logical" | "estimated-logical" | "measured-physical" | "unavailable";
export type Measurement = { bytes: number; kind: MeasurementKind };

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

export type ProviderInspection = {
  detection: {
    providerId: string;
    detected: boolean;
    supported: boolean;
    needsConfiguration: boolean;
    version?: string;
    executablePath?: string;
    message: string;
  };
  scan: {
    providerId: string;
    items: Array<{
      name: string;
      storageClass: string;
      risk: string;
      recoveryCost: string;
      location?: string;
      measured: Measurement;
    }>;
  };
  plan: {
    actions: Array<{
	  location?: string;
      risk: string;
      recoveryCost: string;
      consequence: string;
      observed: Measurement;
      estimated: Measurement;
    }>;
  };
  executionEnabled: boolean;
};

export type ProviderAvailability = {
  providerId: string;
  status: "available" | "needs-configuration" | "unavailable" | "not-applicable" | "workspace-required";
  workspaceScoped: boolean;
  detection: {
    providerId: string;
    detected: boolean;
    supported: boolean;
    needsConfiguration: boolean;
    version?: string;
    executablePath?: string;
    message: string;
  };
  message: string;
};

export type ProviderCleanupOutcome = {
  execution: { planId: string; executed: boolean; destructive: boolean; message: string };
  verification: {
    planId: string;
    measuredAfter: Measurement;
    reclaimedActual: Measurement;
  };
};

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
  resources: Array<{
    kind: string;
    name: string;
    count: number;
    countAvailable: boolean;
    size: Measurement;
    reclaimable: Measurement;
    stateful: boolean;
    boundary: string;
  }>;
  ownershipGroups: Array<{
    scope: "compose-project" | "unscoped";
    project?: string;
    resources: DockerScopedResource[];
  }>;
  ownershipComplete: boolean;
  builder: {
    scope: "selected-builder";
    name: string;
    count: number;
    countAvailable: boolean;
    sharedCount: number;
    records: Array<{ id: string; shared: boolean; mutable: boolean; reclaimable: boolean }>;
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
// is false whenever the value is not meaningful; render "Unavailable" in that case,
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
  ecosystems: ProjectEcosystem[];
  markers: string[];
  lastModified: TimeObservation;
  artifacts: ProjectArtifactObservation[];
};

export type ProjectDiscovery = {
  root: string;
  rootApproved: boolean;
  inspectedAt: string;
  complete: boolean;
  truncated: boolean;
  projects: ProjectObservation[];
  skipped: ProjectSkippedPath[];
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
  skipped: ProjectSkippedPath[];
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
  artifacts: ProjectArtifactMeasurement[];
  total: Measurement;
  reclaimable: Measurement;
  complete: boolean;
  truncated: boolean;
  cancelled: boolean;
  exclusions: ProjectExclusionRule[];
  warnings: string[] | null;
  message: string;
  boundary: string;
};

export type WSLAwareness = {
  cliAvailable: boolean;
  available: boolean;
  executablePath?: string;
  inspectedAt: string;
  distributions: Array<{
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
  }>;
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
  status: ProviderAvailability["status"];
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

// IEC units with at most three significant digits. A kind outside the known
// measurement kinds, or a value that is not a finite non-negative number,
// renders "Unavailable" so an unknown size is never shown as 0.
export function formatBytes(bytes: number, kind?: string) {
  if (kind !== undefined && kind !== "measured-logical" && kind !== "estimated-logical" && kind !== "measured-physical") return "Unavailable";
  if (!Number.isFinite(bytes) || bytes < 0) return "Unavailable";
  if (bytes === 0) return "0 B";
  const units = ["B", "KiB", "MiB", "GiB", "TiB"];
  const exponent = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  return `${(bytes / 1024 ** exponent).toLocaleString(undefined, { maximumSignificantDigits: 3 })} ${units[exponent]}`;
}

export function formatMeasurement(measurement: Measurement | null | undefined) {
  if (!measurement) return "Unavailable";
  return formatBytes(measurement.bytes, measurement.kind);
}

export const backend = {
  dashboard: () => AppService.Dashboard(),
  runFixtureScenario: (): Promise<Scenario> => AppService.RunFixtureScenario() as Promise<Scenario>,
  startElevationProbe: (mode: ProbeMode): Promise<ElevationStatus> => AppService.StartElevationProbe(mode) as Promise<ElevationStatus>,
  cancelElevationProbe: (): Promise<ElevationStatus> => AppService.CancelElevationProbe() as Promise<ElevationStatus>,
  elevationStatus: (): Promise<ElevationStatus> => AppService.ElevationStatus() as Promise<ElevationStatus>,
  recentHistory: () => AppService.RecentHistory(),
  settings: (): Promise<AppSettings> => AppService.Settings() as Promise<AppSettings>,
  saveSettings: (settings: AppSettings): Promise<AppSettings> => AppService.SaveSettings(settings as unknown as Parameters<typeof AppService.SaveSettings>[0]) as Promise<AppSettings>,
  inspectDockerAwareness: (): Promise<DockerAwareness> => AppService.InspectDockerAwareness() as Promise<DockerAwareness>,
  inspectWSLAwareness: (): Promise<WSLAwareness> => AppService.InspectWSLAwareness() as Promise<WSLAwareness>,
  inspectDockerNetworkRemoval: (networkId: string): Promise<DockerNetworkRemovalPlan> => AppService.InspectDockerNetworkRemoval(networkId) as Promise<DockerNetworkRemovalPlan>,
  executeDockerNetworkRemoval: (planId: string): Promise<DockerNetworkRemovalOutcome> => AppService.ExecuteDockerNetworkRemoval(planId, true) as Promise<DockerNetworkRemovalOutcome>,
  setWorkspaceRoot: (path: string): Promise<WorkspaceRoot> => AppService.SetWorkspaceRoot(path) as Promise<WorkspaceRoot>,
  discoverDeveloperProviders: (): Promise<ProviderAvailability[]> => AppService.DiscoverDeveloperProviders() as Promise<ProviderAvailability[]>,
  discoverProjectStorage: (): Promise<ProjectDiscovery> => AppService.DiscoverProjectStorage() as Promise<ProjectDiscovery>,
  measureProjectStorage: (projectPath: string, exclusions: string[]): Promise<ProjectMeasurement> =>
    AppService.MeasureProjectStorage(projectPath, exclusions) as Promise<ProjectMeasurement>,
  cancelProjectMeasurement: (): Promise<boolean> => AppService.CancelProjectMeasurement() as Promise<boolean>,
  inspectProjectArtifactRemoval: (projectPath: string, artifactPath: string): Promise<ProjectArtifactRemovalPlan> =>
    AppService.InspectProjectArtifactRemoval(projectPath, artifactPath) as Promise<ProjectArtifactRemovalPlan>,
  executeProjectArtifactRemoval: (planId: string): Promise<ProjectArtifactRemovalOutcome> =>
    AppService.ExecuteProjectArtifactRemoval(planId, true) as Promise<ProjectArtifactRemovalOutcome>,
  inspectDeveloperProvider: (providerId: string): Promise<ProviderInspection> => AppService.InspectDeveloperProvider(providerId) as Promise<ProviderInspection>,
  executeDeveloperProvider: (providerId: string): Promise<ProviderCleanupOutcome> => AppService.ExecuteDeveloperProvider(providerId, true) as Promise<ProviderCleanupOutcome>,
  reviewCacheCleanup: (): Promise<CacheReview> => AppService.ReviewCacheCleanup() as Promise<CacheReview>,
  executeCacheCleanup: (reviewId: string, providerIds: string[], dangerConfirmed: boolean): Promise<CacheBatchOutcome> =>
    AppService.ExecuteCacheCleanup(reviewId, providerIds, true, dangerConfirmed) as Promise<CacheBatchOutcome>,
};
