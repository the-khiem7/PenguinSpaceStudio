<script setup lang="ts">
// Home: one hero card with the developer cache total and one next action, then
// tiles for history, WSL disks and projects, and the largest measured items.
// Home only shows what a page already measured; it never starts a scan itself.
import { computed } from "vue";
import { cacheScanCounts, formatBytes, formatMeasurement, formatWhen, hasBytes, plural, providerNamedIn } from "../backend";
import {
  cacheOutcome,
  cacheReview,
  cacheScanning,
  dockerAwareness,
  dockerLoading,
  freedThisMonth,
  navigate,
  projectDiscovery,
  projectMeasurement,
  scanCaches,
  settings,
  starting,
  startError,
  wslAwareness,
  wslLoading,
} from "../store";
import AppIcon from "../components/AppIcon.vue";
import InfoBar from "../components/InfoBar.vue";

const candidates = computed(() => (cacheReview.value?.candidates ?? []).filter((c) => c.status === "available"));
// Same set and total as the Developer tools header: the caches on this PC.
const cacheTotal = computed(() => cacheScanCounts(cacheReview.value?.candidates).bytes);
const safeBytes = computed(() => candidates.value
  .filter((c) => c.risk === "Safe" && !c.sizeOnly && c.selectable && !c.inUse.blocked && hasBytes(c.estimated))
  .reduce((sum, c) => sum + c.estimated.bytes, 0));
const inUseCount = computed(() => candidates.value.filter((c) => c.inUse.blocked).length);
const heroLine = computed(() => {
  const parts = [`${formatBytes(safeBytes.value)} is marked Safe to clean`];
  if (inUseCount.value) parts.push(`${plural(inUseCount.value, "cache is", "caches are")} in use`);
  return parts.join(" · ");
});
const scanned = computed(() => Boolean(cacheReview.value || cacheOutcome.value));

const freedMonthBytes = computed(() => freedThisMonth.value.reduce((sum, record) => sum + record.reclaimedBytes, 0));

const wslDisks = computed(() => (wslAwareness.value?.distributions ?? []).filter((d) => d.vhdx.pathAvailable && d.vhdx.physicalSize.kind === "measured-physical"));
const wslBytes = computed(() => wslDisks.value.reduce((sum, d) => sum + d.vhdx.physicalSize.bytes, 0));
const wslDrive = computed(() => {
  const drives = [...new Set(wslDisks.value.map((d) => /^([A-Za-z]:)/.exec(d.vhdx.path ?? "")?.[1]?.toUpperCase()).filter(Boolean))];
  return drives.length === 1 ? ` · size on ${drives[0]}` : "";
});
const wslCaption = computed(() => {
  if (wslLoading.value && !wslAwareness.value) return "Checking WSL…";
  if (!wslAwareness.value?.available) return "WSL isn't installed or didn't answer";
  return `${plural(wslDisks.value.length, "disk", "disks")}${wslDrive.value}`;
});

const root = computed(() => settings.value.workspaceRoot ?? "");
const projectCount = computed(() => projectDiscovery.value?.projects?.length ?? 0);
const projectsCaption = computed(() => {
  if (!root.value) return "Choose a folder to look for projects";
  if (!projectDiscovery.value) return root.value;
  if (projectMeasurement.value) return `1 of ${projectCount.value} measured in ${root.value}`;
  return `${root.value} · ${plural(projectCount.value, "project", "projects")}`;
});

const containersCaption = computed(() => {
  const parts: string[] = [];
  if (dockerLoading.value && !dockerAwareness.value) parts.push("Checking Docker…");
  else if (dockerAwareness.value?.daemon.available) parts.push("Docker is running");
  else parts.push("Docker isn't running");
  if (wslAwareness.value?.available) parts.push(plural(wslAwareness.value.distributions?.length ?? 0, "WSL disk", "WSL disks"));
  return parts.join(" · ");
});

type LargestEntry = { id: string; name: string; kind: string; bytes: number };
const largest = computed<LargestEntry[]>(() => {
  const entries: LargestEntry[] = [];
  for (const c of candidates.value) {
    if (hasBytes(c.observed)) entries.push({ id: `cache:${c.providerId}`, name: c.name, kind: "Developer cache", bytes: c.observed.bytes });
  }
  for (const d of wslDisks.value) entries.push({ id: `wsl:${d.name}`, name: d.name, kind: "WSL disk", bytes: d.vhdx.physicalSize.bytes });
  for (const resource of dockerAwareness.value?.daemon.available ? dockerAwareness.value.resources ?? [] : []) {
    if (hasBytes(resource.size)) entries.push({ id: `docker:${resource.kind}`, name: `Docker ${resource.name.toLocaleLowerCase()}`, kind: "Docker", bytes: resource.size.bytes });
  }
  for (const artifact of projectMeasurement.value?.artifacts ?? []) {
    if (hasBytes(artifact.measured)) entries.push({ id: `project:${artifact.path}`, name: `${projectMeasurement.value?.name} › ${artifact.name}`, kind: "Project folder", bytes: artifact.measured.bytes });
  }
  return entries.sort((a, b) => b.bytes - a.bytes).slice(0, 6);
});
const largestMax = computed(() => largest.value[0]?.bytes || 1);

async function scanAndOpen() {
  navigate("developer-tools");
  await scanCaches(providerNamedIn);
}
</script>

<template>
  <section class="page" aria-labelledby="home-title">
    <header class="page-head">
      <div class="grow">
        <h1 id="home-title" tabindex="-1">Home</h1>
        <p v-if="starting" class="sub"><span class="ring" aria-hidden="true"></span>Starting…</p>
      </div>
    </header>
    <div class="scroll">
      <div class="wrap">
        <InfoBar v-if="startError" severity="critical" :title="startError.title" :text="startError.text" :raw="startError.raw" />

        <template v-if="starting">
          <div class="card hero" aria-hidden="true"><span class="icon-wrap"></span><div class="grow stack"><div class="skel" style="width:40%;height:18px"></div><div class="skel" style="width:62%"></div></div></div>
          <div class="grid3" aria-hidden="true">
            <div v-for="n in 3" :key="n" class="card tile stack"><div class="skel" style="width:50%"></div><div class="skel" style="width:35%;height:20px"></div></div>
          </div>
        </template>

        <template v-else>
          <div v-if="cacheReview" class="card hero">
            <span class="icon-wrap"><AppIcon name="clean" :size="20" /></span>
            <div class="grow">
              <div class="title">{{ formatBytes(cacheTotal) }} in developer caches</div>
              <div class="sec">{{ heroLine }}</div>
              <div class="cap ter">Scanned {{ formatWhen(cacheReview.createdAt) }}</div>
            </div>
            <button type="button" class="btn accent" @click="navigate('developer-tools')">Review caches</button>
          </div>
          <div v-else-if="cacheScanning" class="card hero" role="status">
            <span class="icon-wrap"><span class="ring" aria-hidden="true"></span></span>
            <div class="grow">
              <div class="title">Scanning developer caches…</div>
              <div class="sec">This can take a minute on a large drive. Nothing is removed.</div>
            </div>
            <button type="button" class="btn" @click="navigate('developer-tools')">Open</button>
          </div>
          <div v-else-if="cacheOutcome" class="card hero">
            <span class="icon-wrap"><AppIcon name="success" :size="20" /></span>
            <div class="grow">
              <div class="title">{{ formatMeasurement(cacheOutcome.totalFreed) }} freed</div>
              <div class="sec">Scan again to see what is left.</div>
              <div class="cap ter">Cleaned {{ formatWhen(cacheOutcome.finishedAt) }}</div>
            </div>
            <button type="button" class="btn accent" @click="scanAndOpen">Scan caches</button>
          </div>
          <div v-else class="card hero">
            <span class="icon-wrap"><AppIcon name="inspect" :size="20" /></span>
            <div class="grow">
              <div class="title">Find out what your developer tools store</div>
              <div class="sec">Scan measures each cache on this PC. Nothing is removed until you choose and confirm.</div>
            </div>
            <button type="button" class="btn accent" @click="scanAndOpen">Scan caches</button>
          </div>

          <template v-if="scanned">
            <div class="grid3">
              <div class="card tile">
                <span class="label row-flex"><AppIcon name="history" />Freed this month</span>
                <span class="value">{{ formatBytes(freedMonthBytes) }}</span>
                <button type="button" class="link cap" @click="navigate('history')">View history</button>
              </div>
              <div class="card tile">
                <span class="label row-flex"><AppIcon name="containers" />WSL disks</span>
                <span class="value">{{ wslDisks.length ? formatBytes(wslBytes) : "—" }}</span>
                <span class="cap sec">{{ wslCaption }}</span>
              </div>
              <div class="card tile">
                <span class="label row-flex"><AppIcon name="projects" />Projects</span>
                <span class="value">{{ projectMeasurement ? formatMeasurement(projectMeasurement.total) : "—" }}</span>
                <button v-if="!root" type="button" class="link cap" @click="navigate('settings')">{{ projectsCaption }}</button>
                <span v-else class="cap sec ell">{{ projectsCaption }}</span>
              </div>
            </div>
            <div v-if="largest.length" class="card list">
              <div class="srow head"><b class="grow">Largest</b><button type="button" class="link" @click="navigate('developer-tools')">See all</button></div>
              <div v-for="entry in largest" :key="entry.id" class="lrow largest-grid">
                <div class="ell"><div class="name ell">{{ entry.name }}</div><div class="cap sec">{{ entry.kind }}</div></div>
                <div class="bar" aria-hidden="true"><i :style="{ width: `${Math.max(2, Math.round(entry.bytes / largestMax * 100))}%` }"></i></div>
                <span class="num">{{ formatBytes(entry.bytes) }}</span>
              </div>
            </div>
          </template>
          <div v-else class="grid2">
            <div class="card srow">
              <AppIcon name="containers" :size="20" />
              <div class="text"><b>Containers &amp; WSL</b><span class="cap">{{ containersCaption }}</span></div>
              <button type="button" class="btn" @click="navigate('containers')">Open</button>
            </div>
            <div class="card srow">
              <AppIcon name="projects" :size="20" />
              <div class="text"><b>Projects</b><span class="cap ell">{{ projectsCaption }}</span></div>
              <button v-if="root" type="button" class="btn" @click="navigate('projects')">Open</button>
              <button v-else type="button" class="btn" @click="navigate('settings')">Choose folder</button>
            </div>
          </div>
        </template>
      </div>
    </div>
  </section>
</template>
