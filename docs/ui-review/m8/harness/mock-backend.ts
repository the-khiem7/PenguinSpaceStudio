// Typed mock of frontend/src/backend.ts for the headless M8 gallery. The gallery
// build resolves every "./backend" import in frontend/src to this file. Fake data
// only: paths are C:\Users\dev\... and D:\work\...; nothing calls Go.
//
// Flags come from ?s=flag1,flag2 in the page URL (see shoot.py).
import type { backend as RealBackend } from "../../../../frontend/src/backend";
import type {
  AppSettings,
  CacheBatchOutcome,
  CacheCandidate,
  CacheItemStatus,
  CacheReview,
  DockerAwareness,
  HistoryRecord,
  Measurement,
  ProjectDiscovery,
  ProjectMeasurement,
  WSLAwareness,
} from "../../../../frontend/src/model";

export * from "../../../../frontend/src/model";

const flags = new Set((new URLSearchParams(location.search).get("s") ?? "").split(",").filter(Boolean));
const never = <T>() => new Promise<T>(() => undefined);
const later = <T>(value: T, ms = 30) => new Promise<T>((resolve) => setTimeout(() => resolve(structuredClone(value)), ms));
const fail = (message: string, ms = 30) => new Promise<never>((_, reject) => setTimeout(() => reject(new Error(message)), ms));

const GB = 1024 ** 3;
const MB = 1024 ** 2;
const logical = (bytes: number): Measurement => ({ bytes: Math.round(bytes), kind: "measured-logical" });
const estimate = (bytes: number): Measurement => ({ bytes: Math.round(bytes), kind: "estimated-logical" });
const unknown: Measurement = { bytes: 0, kind: "unavailable" };
const physical = (bytes: number): Measurement => ({ bytes: Math.round(bytes), kind: "measured-physical" });
const now = () => new Date();
const minutesAgo = (minutes: number) => new Date(now().getTime() - minutes * 60_000).toISOString();
const daysAgo = (days: number) => new Date(now().getTime() - days * 86_400_000).toISOString();

const free = { checked: true, blocked: false, warning: false, matches: [], messages: [] };

function cache(providerId: string, name: string, location: string, size: number, frees: Measurement, risk: CacheCandidate["risk"], recoveryCost: CacheCandidate["recoveryCost"], consequence: string, extra: Partial<CacheCandidate> = {}): CacheCandidate {
  return {
    providerId, name, status: "available", message: "", version: undefined, locations: [location],
    observed: logical(size), estimated: frees, risk, recoveryCost, consequence, sizeOnly: false, selectable: true,
    inUse: free, planId: `plan-${providerId}`, ...extra,
  };
}

const review = (): CacheReview => ({
  id: "review-0001",
  createdAt: minutesAgo(25),
  knownEstimate: estimate(20 * GB),
  unknownEstimateCount: 3,
  candidates: [
    cache("pnpm.global-store", "pnpm store", "D:\\.pnpm-store\\v10", 6.1 * GB, unknown, "Safe", "Download", "pnpm removes packages no project references; it downloads them again when a project needs them.", { version: "pnpm 10.4.1" }),
    cache("npm.global-cache", "npm cache", "C:\\Users\\dev\\AppData\\Local\\npm-cache\\_cacache", 4.82 * GB, estimate(4.82 * GB), "Review", "Download", "npm downloads packages again the next time a project installs them.", { version: "npm 10.9.2" }),
    cache("nuget.global-packages", "NuGet global packages", "C:\\Users\\dev\\.nuget\\packages", 3.85 * GB, estimate(3.85 * GB), "Review", "Download", "dotnet restore downloads every package again.", { version: ".NET SDK 9.0.100" }),
    cache("uv.global-cache", "uv cache", "C:\\Users\\dev\\AppData\\Local\\uv\\cache", 3.27 * GB, unknown, "Safe", "Download", "uv removes unused entries and downloads them again when needed.", {
      version: "uv 0.11.6", selectable: true,
      inUse: { checked: true, blocked: true, warning: false, matches: [{ image: "uvx.exe", count: 1 }], messages: ["uvx.exe is running. The uv cache holds its environment, so it can't be cleaned now."] },
    }),
    cache("go.module-cache", "Go module cache", "C:\\Users\\dev\\go\\pkg\\mod", 2.31 * GB, estimate(2.31 * GB), "Review", "Download", "Go downloads modules again on the next build.", { version: "go 1.26.1" }),
    cache("cargo.registry", "Cargo registry downloads and sources", "C:\\Users\\dev\\.cargo\\registry", 1.58 * GB, estimate(1.58 * GB), "Review", "Download", "Cargo downloads crates again on the next build.", { version: "cargo 1.100.1" }),
    cache("pip.cache", "pip cache", "C:\\Users\\dev\\AppData\\Local\\pip\\cache", 1.06 * GB, unknown, "Safe", "Download", "pip downloads wheels again when a project installs them.", { version: "pip 26.0.1" }),
    cache("bun.global-cache", "Bun global cache", "C:\\Users\\dev\\.bun\\install\\cache", 809 * MB, estimate(809 * MB), "Safe", "Download", "Bun downloads packages again on the next install.", { version: "bun 1.3.13" }),
    cache("nuget.http-cache", "NuGet HTTP cache", "C:\\Users\\dev\\AppData\\Local\\NuGet\\v3-cache", 635 * MB, estimate(635 * MB), "Safe", "Download", "NuGet asks the package source again on the next restore.", { version: ".NET SDK 9.0.100" }),
    cache("sccache.local-cache", "sccache local cache", "C:\\Users\\dev\\AppData\\Local\\Mozilla\\sccache\\cache", 5.2 * GB, estimate(5.2 * GB), "Review", "Rebuild", "The next Rust build compiles everything again.", {
      version: "sccache 0.21.0",
      inUse: { checked: true, blocked: false, warning: true, matches: [{ image: "clang-cl.exe", count: 1 }], messages: ["clang-cl.exe is running. If it builds through sccache, cleaning stops that build."] },
    }),
    cache("go.build-cache", "Go build cache", "C:\\Users\\dev\\AppData\\Local\\go-build", 2.74 * GB, estimate(2.74 * GB), "Safe", "Rebuild", "The next Go build compiles packages again.", { version: "go 1.26.1" }),
    cache("nuget.temp", "NuGet temporary folder", "C:\\Users\\dev\\AppData\\Local\\Temp\\NuGetScratch", 215 * MB, estimate(215 * MB), "Safe", "Instant", "NuGet recreates the folder right away."),
    cache("nuget.plugins-cache", "NuGet plugins cache", "C:\\Users\\dev\\AppData\\Local\\NuGet\\plugins-cache", 18 * MB, estimate(18 * MB), "Safe", "Instant", "NuGet recreates the plugin cache right away."),
    { ...cache("gradle.user-caches", "Gradle user caches", "C:\\Users\\dev\\.gradle\\caches", 2.05 * GB, unknown, undefined, undefined, ""), sizeOnly: true, selectable: false },
    { ...cache("maven.local-repository", "Maven local repository", "C:\\Users\\dev\\.m2\\repository", 1.12 * GB, unknown, undefined, undefined, ""), sizeOnly: true, selectable: false },
    { ...cache("yarn.classic-global-cache", "Yarn Classic cache", "", 0, unknown, undefined, undefined, ""), status: "unavailable", message: "yarn was not found on PATH.", locations: [], selectable: false, observed: unknown },
    { ...cache("cypress.binary-cache", "Cypress binary cache", "", 0, unknown, undefined, undefined, ""), status: "unavailable", message: "cypress was not found on PATH.", locations: [], selectable: false, observed: unknown },
  ],
});

const outcome = (ids: string[]): CacheBatchOutcome => {
  const all = review().candidates ?? [];
  const items: CacheBatchOutcome["items"] & object = ids.map((id) => {
    const c = all.find((entry) => entry.providerId === id)!;
    const before = c.observed.bytes;
    // 228 bytes stay in the Go build cache after cleanup, as in the owner's 0.3.0 slot, so the shot shows how a size under 1 KB is written.
    const freed = id === "go.build-cache" ? before - 228 : c.estimated.kind === "unavailable" ? Math.round(before * 0.06) : Math.round(before * 0.99);
    return { providerId: id, name: c.name, status: "succeeded" as CacheItemStatus, message: "", before: logical(before), after: logical(before - freed), freed: logical(freed), inUse: free, historyRecorded: true, attempted: true };
  });
  if (items.length > 1) {
    // Skip the last item that is not the Go build cache, so the Go build cache row shows its 228 bytes after cleanup.
    const index = items.map((item) => item.providerId).lastIndexOf(items.filter((item) => item.providerId !== "go.build-cache").at(-1)!.providerId);
    const last = items[index];
    const tool = last.providerId === "bun.global-cache" ? "bun.exe started an install" : "cargo.exe started a build";
    items[index] = { ...last, status: "skipped-in-use", message: `${tool}, so it was left alone.`, after: last.before, freed: unknown, historyRecorded: false, attempted: false };
  }
  const total = items.filter((item) => item.status === "succeeded").reduce((sum, item) => sum + item.freed.bytes, 0);
  return {
    reviewId: "review-0001", startedAt: minutesAgo(1), finishedAt: new Date(now().getTime() - 19_000).toISOString(),
    items, totalFreed: logical(total), unmeasuredItems: 0,
    succeeded: items.filter((item) => item.status === "succeeded").length, skipped: items.filter((item) => item.status === "skipped-in-use").length, failed: 0,
    volumes: [{ volume: "C:\\", before: physical(48.2 * GB), after: physical(48.2 * GB + total) }],
  };
};

const rel = (kind: string, count: number) => [{ kind, count, available: true }];
const docker = (): DockerAwareness => ({
  daemon: flags.has("dockerOff")
    ? { cliAvailable: true, available: false, message: "docker version: error during connect: open //./pipe/dockerDesktopLinuxEngine: The system cannot find the file specified." }
    : { cliAvailable: true, available: true, version: "27.3.1", operatingSystem: "linux", architecture: "amd64", message: "Docker daemon responded." },
  inspectedAt: minutesAgo(2),
  resources: flags.has("dockerOff") ? [] : [
    { kind: "images", name: "Images", count: 23, countAvailable: true, size: logical(14.2 * GB), reclaimable: logical(6.8 * GB), stateful: false, boundary: "" },
    { kind: "stopped-containers", name: "Stopped containers", count: 3, countAvailable: true, size: logical(412 * MB), reclaimable: logical(412 * MB), stateful: false, boundary: "" },
    { kind: "build-cache", name: "BuildKit cache", count: 312, countAvailable: true, size: logical(2.9 * GB), reclaimable: logical(1.1 * GB), stateful: false, boundary: "" },
    { kind: "networks", name: "Custom networks", count: 4, countAvailable: true, size: unknown, reclaimable: unknown, stateful: false, boundary: "" },
    { kind: "volumes", name: "Volumes", count: 11, countAvailable: true, size: logical(5.6 * GB), reclaimable: logical(0), stateful: true, boundary: "" },
  ],
  ownershipComplete: true,
  ownershipGroups: flags.has("dockerOff") ? [] : [
    { scope: "compose-project", project: "web-shop", resources: [
      { id: "c1a2b3c4d5e6f708", kind: "stopped-container", name: "web-shop-db-1", scope: "compose-project", labels: { project: "web-shop", service: "db" }, relationships: [...rel("networks", 1), ...rel("mounts", 1)], stateful: false, risk: "Review" },
      { id: "web-shop_db-data", kind: "volume", name: "web-shop_db-data", scope: "compose-project", labels: { project: "web-shop", volume: "db-data" }, relationships: rel("container-mounts", 1), stateful: true, risk: "Danger" },
      { id: "3f9c2a1b7e04d5c6a7b8", kind: "network", name: "web-shop_default", scope: "compose-project", labels: { project: "web-shop", network: "default" }, relationships: rel("container-attachments", 0), stateful: false, risk: "Review" },
    ] },
    { scope: "compose-project", project: "billing", resources: [
      { id: "b1", kind: "stopped-container", name: "billing-api-1", scope: "compose-project", labels: { project: "billing", service: "api" }, relationships: rel("networks", 1), stateful: false, risk: "Review" },
      { id: "b2", kind: "stopped-container", name: "billing-db-1", scope: "compose-project", labels: { project: "billing", service: "db" }, relationships: rel("networks", 1), stateful: false, risk: "Review" },
      { id: "billing_pg", kind: "volume", name: "billing_pg", scope: "compose-project", labels: { project: "billing", volume: "pg" }, relationships: rel("container-mounts", 1), stateful: true, risk: "Danger" },
      { id: "b4", kind: "network", name: "billing_default", scope: "compose-project", labels: { project: "billing", network: "default" }, relationships: rel("container-attachments", 2), stateful: false, risk: "Review" },
    ] },
    { scope: "unscoped", resources: [
      { id: "sha256:aa11", kind: "image", name: "node:22-alpine", scope: "unscoped", labels: {}, relationships: rel("container-references", 0), stateful: false, risk: "Review" },
      { id: "sha256:bb22", kind: "image", name: "postgres:16", scope: "unscoped", labels: {}, relationships: rel("container-references", 2), stateful: false, risk: "Review" },
      { id: "scratch", kind: "volume", name: "scratch", scope: "unscoped", labels: {}, relationships: rel("container-mounts", 0), stateful: true, risk: "Danger" },
    ] },
  ],
  builder: { scope: "selected-builder", name: "Selected Docker builder", count: 312, countAvailable: true, sharedCount: 22, records: [], boundary: "" },
  warnings: [],
});

const wsl = (): WSLAwareness => ({
  cliAvailable: true, available: true, inspectedAt: minutesAgo(2), message: "WSL responded.", warnings: [],
  distributions: [
    { name: "Ubuntu-24.04", state: "running", version: 2, versionAvailable: true, vhdx: { path: "C:\\Users\\dev\\AppData\\Local\\wsl\\{6c1d0e2a}\\ext4.vhdx", pathAvailable: true, physicalSize: physical(38.2 * GB), logicalUsage: unknown, compactable: unknown, message: "" } },
    { name: "docker-desktop", state: "stopped", version: 2, versionAvailable: true, vhdx: { path: "C:\\Users\\dev\\AppData\\Local\\Docker\\wsl\\main\\ext4.vhdx", pathAvailable: true, physicalSize: physical(4.1 * GB), logicalUsage: unknown, compactable: unknown, message: "" } },
  ],
});

const changed = (days: number) => ({ value: daysAgo(days), available: true });
const artifact = (project: string, name: string, ecosystem: "node" | "gradle" | "maven" | "rust", recoveryCost = "Rebuild") => ({
  name, path: `D:\\work\\${project}\\${name}`, relativePath: `${project}\\${name}`, ecosystem, storageClass: "generated", risk: "Review", recoveryCost,
  measured: unknown, lastModified: changed(13), boundary: "",
});
const discovery = (): ProjectDiscovery => ({
  root: "D:\\work", rootApproved: true, inspectedAt: minutesAgo(1), complete: true, truncated: false, warnings: [], message: "Discovery complete.", boundary: "", skipped: [],
  projects: [
    { name: "web-shop", path: "D:\\work\\web-shop", relativePath: "web-shop", ecosystems: ["node"], markers: ["package.json"], lastModified: changed(13), artifacts: [artifact("web-shop", "node_modules", "node", "Download"), artifact("web-shop", ".next", "node"), artifact("web-shop", "dist", "node")] },
    { name: "android-app", path: "D:\\work\\android-app", relativePath: "android-app", ecosystems: ["gradle"], markers: ["settings.gradle.kts"], lastModified: changed(40), artifacts: [artifact("android-app", "build", "gradle"), artifact("android-app", ".gradle", "gradle")] },
    { name: "billing", path: "D:\\work\\billing", relativePath: "billing", ecosystems: ["maven"], markers: ["pom.xml"], lastModified: changed(19), artifacts: [artifact("billing", "target", "maven")] },
    { name: "tracer", path: "D:\\work\\tracer", relativePath: "tracer", ecosystems: ["rust"], markers: ["Cargo.toml"], lastModified: changed(5), artifacts: [artifact("tracer", "target", "rust")] },
    { name: "notes", path: "D:\\work\\notes", relativePath: "notes", ecosystems: ["node"], markers: ["package.json"], lastModified: changed(90), artifacts: [] },
  ],
});
const measurement = (): ProjectMeasurement => {
  const sizes: Record<string, number> = { node_modules: 1.21 * GB, ".next": 498 * MB, dist: 132 * MB };
  const artifacts = (discovery().projects ?? [])[0].artifacts!.map((entry) => ({
    ...entry, measured: logical(sizes[entry.name]), reclaimable: logical(sizes[entry.name]), files: 41000, directories: 5200, complete: true, truncated: false, skipped: [],
  }));
  return {
    name: "web-shop", path: "D:\\work\\web-shop", relativePath: "web-shop", root: "D:\\work", measuredAt: minutesAgo(10),
    artifacts, total: logical(artifacts.reduce((sum, entry) => sum + entry.measured.bytes, 0)), reclaimable: logical(artifacts.reduce((sum, entry) => sum + entry.measured.bytes, 0)),
    complete: true, truncated: false, cancelled: false, exclusions: [], warnings: [], message: "", boundary: "",
  };
};

const history = (): HistoryRecord[] => {
  const entry = (id: string, providerId: string, bytes: number, at: string, kind: HistoryRecord["reclaimedKind"] = "measured-logical") => ({ id, providerId, planId: `plan-${id}`, reclaimedBytes: Math.round(bytes), reclaimedKind: kind, createdAt: at });
  return [
    entry("h1", "npm.global-cache", 4.82 * GB, minutesAgo(18)),
    entry("h2", "go.build-cache", 2.73 * GB, minutesAgo(18)),
    entry("h3", "bun.global-cache", 796 * MB, minutesAgo(18)),
    entry("h4", "pnpm.global-store", 352 * MB, minutesAgo(18)),
    entry("h5", "docker.network", 0, daysAgo(1), "unavailable"),
    entry("h6", "project.artifact-removal", 1.48 * GB, daysAgo(4)),
    entry("h7", "uv.global-cache", 2.3 * GB, daysAgo(9)),
    entry("h8", "nuget.http-cache", 635 * MB, daysAgo(12)),
  ];
};

let savedSettings: AppSettings = {
  theme: "system",
  workspaceRoot: flags.has("noRoot") || flags.has("first") ? undefined : "D:\\work",
  projectExclusions: ["web-shop\\node_modules\\.cache", "android-app\\.gradle\\caches"],
  reducedMotion: false, keepRunningInBackground: true, startAtLogin: false,
};

let lastExecute: string[] = [];

export const backend = {
  dashboard: () => flags.has("startNever") ? never() : flags.has("startError")
    ? fail("call AppService.Dashboard: connection refused")
    : later({ applicationName: "PenguinSpace", stage: "Ready", safetyMessage: "", diagnostics: flags.has("diagnostics"), backdrop: "solid" }),
  runFixtureScenario: () => later({ scan: { providerId: "fixture.cache", items: [] }, plan: { actions: [] }, execution: { executed: true, destructive: false, message: "" }, verification: { reclaimedActual: { bytes: 3 * MB } } }),
  startElevationProbe: () => later({ id: "e1", actionId: "probe", state: "succeeded", message: "", updatedAt: minutesAgo(0) }),
  cancelElevationProbe: () => later({ id: "e1", actionId: "probe", state: "cancelled", message: "", updatedAt: minutesAgo(0) }),
  elevationStatus: () => later({ id: "", actionId: "", state: "", message: "", updatedAt: "" }),
  recentHistory: () => flags.has("historyNever") ? never<HistoryRecord[] | null>()
    : flags.has("historyError") ? fail("list cleanup history: database is locked (5) (SQLITE_BUSY)")
      : later(flags.has("historyEmpty") || flags.has("first") ? null : history()),
  settings: () => later(savedSettings),
  saveSettings: (value: AppSettings) => {
    if (value.workspaceRoot && /^C:\\Users\\dev\\?$/i.test(value.workspaceRoot)) return fail("workspace storage path resolves to the user home directory");
    savedSettings = structuredClone(value);
    return later(savedSettings);
  },
  inspectDockerAwareness: () => flags.has("dockerNever") ? never<DockerAwareness>() : later(docker(), 60),
  inspectWSLAwareness: () => flags.has("wslNever") ? never<WSLAwareness>() : later(wsl(), 60),
  inspectDockerNetworkRemoval: (networkId: string) => later({ id: "net-plan-1", networkId, networkName: "web-shop_default", project: "web-shop", networkLabel: "default", risk: "Review" as const, consequence: "", createdAt: minutesAgo(0) }),
  executeDockerNetworkRemoval: () => later({ planId: "net-plan-1", networkId: "3f9c2a1b7e04", networkName: "web-shop_default", removalCommandAttempted: true, removalCommandCompleted: true, verifiedAbsent: true, awarenessRefreshed: true, historyRecorded: true, reclaimedActual: unknown, message: "", awareness: docker() }),
  setWorkspaceRoot: (path: string) => later({ path }),
  discoverProjectStorage: () => flags.has("projectsNever") ? never<ProjectDiscovery>() : later(discovery(), 60),
  measureProjectStorage: () => flags.has("measureNever") ? never<ProjectMeasurement>() : later(measurement(), 60),
  cancelProjectMeasurement: () => later(true),
  inspectProjectArtifactRemoval: (projectPath: string, artifactPath: string) => later({
    id: "rm-plan-1", root: "D:\\work", projectPath, artifactPath, artifactName: artifactPath.split("\\").pop() ?? "", relativePath: artifactPath.replace("D:\\work\\", ""),
    ecosystem: "node" as const, risk: "Review" as const, recoveryCost: "Download", method: "filesystem-fallback" as const, consequence: "npm install restores it.", measuredBefore: logical(1.21 * GB), createdAt: minutesAgo(0),
  }),
  executeProjectArtifactRemoval: () => later(flags.has("removalBlocked")
    ? { planId: "rm-plan-1", artifactPath: "D:\\work\\web-shop\\node_modules", artifactName: "node_modules", method: "filesystem-fallback" as const, removalAttempted: true, removalCompleted: false, verifiedAbsent: false, measuredBefore: logical(1.21 * GB), measuredAfter: logical(388 * MB), reclaimedActual: logical(1.21 * GB - 388 * MB), historyRecorded: true, message: "Removal stopped before every file was deleted.", failure: "remove D:\\work\\web-shop\\node_modules\\@esbuild\\win32-x64\\esbuild.exe: The process cannot access the file because it is being used by another process." }
    : { planId: "rm-plan-1", artifactPath: "D:\\work\\web-shop\\node_modules", artifactName: "node_modules", method: "filesystem-fallback" as const, removalAttempted: true, removalCompleted: true, verifiedAbsent: true, measuredBefore: logical(1.21 * GB), measuredAfter: logical(0), reclaimedActual: logical(1.21 * GB), historyRecorded: true, message: "" }),
  reviewCacheCleanup: () => flags.has("reviewNever") ? never<CacheReview>()
    : flags.has("reviewError") ? fail("review cache cleanup: inspect pnpm.global-store: read pnpm store path: exec: \"pnpm\": pnpm store path exited with status 1: ERR_PNPM_UNSUPPORTED_ENGINE  Unsupported environment (bad pnpm and/or Node.js version)", 60)
      : later(review(), 60),
  executeCacheCleanup: (_reviewId: string, providerIds: string[]) => {
    lastExecute = providerIds;
    return flags.has("cleanNever") ? never<CacheBatchOutcome>() : later(outcome(lastExecute), 60);
  },
  setWindowTitle: () => Promise.resolve(),
} satisfies typeof RealBackend;
