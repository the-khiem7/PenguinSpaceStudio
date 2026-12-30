import { Window } from "@wailsio/runtime";
import { AppService } from "../bindings/github.com/the-khiem7/PenguinSpaceStudio";
import { ProbeMode as BindingProbeMode } from "../bindings/github.com/the-khiem7/PenguinSpaceStudio/internal/elevation";
import type {
  AppSettings,
  CacheBatchOutcome,
  CacheReview,
  Dashboard,
  DockerAwareness,
  DockerNetworkRemovalOutcome,
  DockerNetworkRemovalPlan,
  ElevationStatus,
  HistoryRecord,
  ProbeMode,
  ProjectArtifactRemovalOutcome,
  ProjectArtifactRemovalPlan,
  ProjectDiscovery,
  ProjectMeasurement,
  Scenario,
  WSLAwareness,
  WorkspaceRoot,
} from "./model";

export * from "./model";

// Every call the UI makes to the Go services. The headless gallery swaps this
// file for a typed mock, so nothing else imports the bindings directly.
export const backend = {
  dashboard: (): Promise<Dashboard> => AppService.Dashboard() as Promise<Dashboard>,
  runFixtureScenario: (): Promise<Scenario> => AppService.RunFixtureScenario() as Promise<Scenario>,
  startElevationProbe: (mode: ProbeMode): Promise<ElevationStatus> => AppService.StartElevationProbe(mode as BindingProbeMode) as Promise<ElevationStatus>,
  cancelElevationProbe: (): Promise<ElevationStatus> => AppService.CancelElevationProbe() as Promise<ElevationStatus>,
  elevationStatus: (): Promise<ElevationStatus> => AppService.ElevationStatus() as Promise<ElevationStatus>,
  recentHistory: (): Promise<HistoryRecord[] | null> => AppService.RecentHistory() as Promise<HistoryRecord[] | null>,
  settings: (): Promise<AppSettings> => AppService.Settings() as Promise<AppSettings>,
  saveSettings: (settings: AppSettings): Promise<AppSettings> => AppService.SaveSettings(settings as unknown as Parameters<typeof AppService.SaveSettings>[0]) as Promise<AppSettings>,
  inspectDockerAwareness: (): Promise<DockerAwareness> => AppService.InspectDockerAwareness() as Promise<DockerAwareness>,
  inspectWSLAwareness: (): Promise<WSLAwareness> => AppService.InspectWSLAwareness() as Promise<WSLAwareness>,
  inspectDockerNetworkRemoval: (networkId: string): Promise<DockerNetworkRemovalPlan> => AppService.InspectDockerNetworkRemoval(networkId) as Promise<DockerNetworkRemovalPlan>,
  executeDockerNetworkRemoval: (planId: string): Promise<DockerNetworkRemovalOutcome> => AppService.ExecuteDockerNetworkRemoval(planId, true) as Promise<DockerNetworkRemovalOutcome>,
  setWorkspaceRoot: (path: string): Promise<WorkspaceRoot> => AppService.SetWorkspaceRoot(path) as Promise<WorkspaceRoot>,
  discoverProjectStorage: (): Promise<ProjectDiscovery> => AppService.DiscoverProjectStorage() as Promise<ProjectDiscovery>,
  measureProjectStorage: (projectPath: string, exclusions: string[]): Promise<ProjectMeasurement> =>
    AppService.MeasureProjectStorage(projectPath, exclusions) as Promise<ProjectMeasurement>,
  cancelProjectMeasurement: (): Promise<boolean> => AppService.CancelProjectMeasurement() as Promise<boolean>,
  inspectProjectArtifactRemoval: (projectPath: string, artifactPath: string): Promise<ProjectArtifactRemovalPlan> =>
    AppService.InspectProjectArtifactRemoval(projectPath, artifactPath) as Promise<ProjectArtifactRemovalPlan>,
  executeProjectArtifactRemoval: (planId: string): Promise<ProjectArtifactRemovalOutcome> =>
    AppService.ExecuteProjectArtifactRemoval(planId, true) as Promise<ProjectArtifactRemovalOutcome>,
  reviewCacheCleanup: (): Promise<CacheReview> => AppService.ReviewCacheCleanup() as Promise<CacheReview>,
  executeCacheCleanup: (reviewId: string, providerIds: string[], dangerConfirmed: boolean): Promise<CacheBatchOutcome> =>
    AppService.ExecuteCacheCleanup(reviewId, providerIds, true, dangerConfirmed) as Promise<CacheBatchOutcome>,
  setWindowTitle: (title: string): Promise<void> => Window.SetTitle(title).then(() => undefined),
};
