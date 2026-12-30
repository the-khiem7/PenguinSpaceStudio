<script setup lang="ts">
// Containers & WSL: read only, except removing one unused Compose network after
// the backend re-checks its labels and attachments.
import { computed, ref } from "vue";
import {
  backend,
  formatBytes,
  formatMeasurement,
  hasBytes,
  plural,
  rawError,
  type DockerAwareness,
  type DockerNetworkRemovalOutcome,
  type DockerNetworkRemovalPlan,
  type DockerResourceTotal,
  type DockerScopedResource,
  type UIError,
} from "../backend";
import { dockerAwareness, dockerError, dockerLoading, refreshDocker, refreshHistory, refreshWSL, wslAwareness, wslError, wslLoading } from "../store";
import AppIcon from "../components/AppIcon.vue";
import InfoBar from "../components/InfoBar.vue";
import ContentDialog from "../components/ContentDialog.vue";

const expandedGroups = ref<string[]>([]);
const networkPlan = ref<DockerNetworkRemovalPlan | null>(null);
const networkOutcome = ref<DockerNetworkRemovalOutcome | null>(null);
const networkError = ref<UIError | null>(null);
const reviewingID = ref("");
const removing = ref(false);
const lastNetworkID = ref("");

const refreshing = computed(() => dockerLoading.value || wslLoading.value);

async function refreshAll() {
  networkPlan.value = null;
  networkOutcome.value = null;
  networkError.value = null;
  await Promise.all([refreshDocker(), refreshWSL()]);
}

const daemon = computed(() => dockerAwareness.value?.daemon);
const resourceLabels: Record<string, { label: string; one: string; many: string }> = {
  images: { label: "Images", one: "image", many: "images" },
  "stopped-containers": { label: "Stopped containers", one: "container", many: "containers" },
  "build-cache": { label: "Build cache", one: "record", many: "records" },
  networks: { label: "Networks", one: "network", many: "networks" },
  volumes: { label: "Volumes", one: "volume", many: "volumes" },
};

function tileLabel(resource: DockerResourceTotal) {
  return resourceLabels[resource.kind]?.label ?? resource.name;
}

function tileValue(resource: DockerResourceTotal) {
  if (hasBytes(resource.size)) return formatMeasurement(resource.size);
  return resource.countAvailable ? String(resource.count) : "—";
}

function tileCaption(resource: DockerResourceTotal) {
  const words = resourceLabels[resource.kind] ?? { one: "item", many: "items" };
  const parts: string[] = [];
  if (resource.countAvailable && hasBytes(resource.size)) parts.push(plural(resource.count, words.one, words.many));
  else if (resource.countAvailable) parts.push(resource.count === 1 ? words.one : words.many);
  if (hasBytes(resource.reclaimable) && resource.reclaimable.bytes > 0) parts.push(`${formatBytes(resource.reclaimable.bytes)} unused`);
  return parts.join(" · ");
}

const builderSummary = computed(() => {
  const builder = dockerAwareness.value?.builder;
  if (!builder || !builder.countAvailable) return "";
  return `The build cache belongs to the selected builder: ${plural(builder.count, "record", "records")}, ${builder.sharedCount} shared. It isn't assigned to Compose projects.`;
});

const groups = computed(() => (dockerAwareness.value?.ownershipGroups ?? []).map((group) => ({
  key: group.scope === "unscoped" ? "unscoped" : `project:${group.project}`,
  name: group.scope === "unscoped" ? "Not in a Compose project" : group.project ?? "",
  unscoped: group.scope === "unscoped",
  resources: group.resources ?? [],
})));

const kindWords: Record<string, { label: string; one: string; many: string; icon: string }> = {
  image: { label: "Image", one: "image", many: "images", icon: "copy" },
  "stopped-container": { label: "Container", one: "container", many: "containers", icon: "containers" },
  network: { label: "Network", one: "network", many: "networks", icon: "more" },
  volume: { label: "Volume", one: "volume", many: "volumes", icon: "drive" },
};

function groupCaption(resources: DockerScopedResource[]) {
  const counts = new Map<string, number>();
  for (const resource of resources) counts.set(resource.kind, (counts.get(resource.kind) ?? 0) + 1);
  return [...counts.entries()].map(([kind, count]) => {
    const words = kindWords[kind] ?? { one: "item", many: "items" };
    return plural(count, words.one, words.many);
  }).join(" · ");
}

function relation(resource: DockerScopedResource, kind: string) {
  return resource.relationships.find((entry) => entry.kind === kind && entry.available);
}

function resourceCaption(resource: DockerScopedResource) {
  const label = kindWords[resource.kind]?.label ?? "Resource";
  if (resource.kind === "image") {
    const used = relation(resource, "container-references");
    return used ? `${label} · ${used.count ? `used by ${plural(used.count, "container", "containers")}` : "not used by a container"}` : label;
  }
  if (resource.kind === "volume") {
    const used = relation(resource, "container-mounts");
    return used ? `${label} · ${used.count ? `used by ${plural(used.count, "container", "containers")}` : "not used by a container"}` : label;
  }
  if (resource.kind === "network") {
    const attached = relation(resource, "container-attachments");
    return attached ? `${label} · ${attached.count ? `${plural(attached.count, "container", "containers")} attached` : "no containers attached"}` : label;
  }
  if (resource.kind === "stopped-container") return `${label} · stopped${resource.labels.service ? ` · ${resource.labels.service}` : ""}`;
  return label;
}

function shortID(id: string) {
  const value = id.startsWith("sha256:") ? id.slice(7) : id;
  return value.length > 12 ? value.slice(0, 12) : value;
}

function toggleGroup(key: string) {
  expandedGroups.value = expandedGroups.value.includes(key)
    ? expandedGroups.value.filter((entry) => entry !== key)
    : [...expandedGroups.value, key];
}

function canRemove(resource: DockerScopedResource) {
  const attachments = resource.relationships.filter((entry) => entry.kind === "container-attachments");
  return dockerAwareness.value?.ownershipComplete === true &&
    resource.kind === "network" &&
    resource.scope === "compose-project" &&
    Boolean(resource.labels.project && resource.labels.network) &&
    attachments.length === 1 && attachments[0].available && attachments[0].count === 0;
}

async function reviewNetwork(networkId: string) {
  reviewingID.value = networkId;
  lastNetworkID.value = networkId;
  networkPlan.value = null;
  networkOutcome.value = null;
  networkError.value = null;
  try {
    networkPlan.value = await backend.inspectDockerNetworkRemoval(networkId);
  } catch (cause) {
    networkError.value = { title: "Couldn't check the network.", raw: rawError(cause) };
  } finally {
    reviewingID.value = "";
  }
}

async function removeNetwork() {
  if (!networkPlan.value) return;
  removing.value = true;
  networkError.value = null;
  try {
    const outcome = await backend.executeDockerNetworkRemoval(networkPlan.value.id);
    networkOutcome.value = outcome;
    dockerAwareness.value = outcome.awareness as DockerAwareness;
    await refreshHistory();
  } catch (cause) {
    networkError.value = { title: "Couldn't remove the network.", raw: rawError(cause) };
  } finally {
    networkPlan.value = null;
    removing.value = false;
  }
}

function yesNo(value: boolean) {
  return value ? "yes" : "no";
}

const outcomeDetails = computed(() => {
  const outcome = networkOutcome.value;
  if (!outcome) return "";
  return [
    outcome.failure ?? "",
    `Command attempted: ${yesNo(outcome.removalCommandAttempted)}`,
    `Command completed: ${yesNo(outcome.removalCommandCompleted)}`,
    `Docker read again: ${yesNo(outcome.awarenessRefreshed)}`,
    `Recorded in History: ${yesNo(outcome.historyRecorded)}`,
  ].filter(Boolean).join("\n");
});

const dockerWarnings = computed(() => dockerAwareness.value?.warnings ?? []);
const wslDistributions = computed(() => wslAwareness.value?.distributions ?? []);
const wslWarnings = computed(() => wslAwareness.value?.warnings ?? []);
const wslFootnote = computed(() => {
  const drives = [...new Set(wslDistributions.value.map((d) => /^([A-Za-z]:)/.exec(d.vhdx.path ?? "")?.[1]?.toUpperCase()).filter(Boolean))];
  const where = drives.length === 1 ? `on ${drives[0]}` : "on its drive";
  return `Size is the disk file ${where}. PenguinSpace doesn't compact or change WSL disks.`;
});

function stateLabel(state: string) {
  return state === "running" ? "Running" : state === "stopped" ? "Stopped" : "State unknown";
}
</script>

<template>
  <section class="page" aria-labelledby="containers-title" :aria-busy="refreshing">
    <header class="page-head">
      <div class="grow">
        <h1 id="containers-title" tabindex="-1">Containers &amp; WSL</h1>
        <p class="sub"><span v-if="refreshing" class="ring" aria-hidden="true"></span>Read only, except removing an unused Compose network</p>
      </div>
      <div class="cmdbar">
        <button type="button" class="btn" :disabled="refreshing || removing || Boolean(reviewingID)" @click="refreshAll"><AppIcon name="refresh" />{{ refreshing ? "Refreshing…" : "Refresh" }}</button>
      </div>
    </header>
    <div class="scroll">
      <div class="wrap">
        <h2 class="section-title first">Docker</h2>

        <InfoBar v-if="dockerError" severity="critical" :title="dockerError.title" :raw="dockerError.raw">
          <template #actions><button type="button" class="btn small" :disabled="dockerLoading" @click="refreshDocker">Retry</button></template>
        </InfoBar>
        <div v-else-if="dockerLoading && !dockerAwareness" class="card srow"><span class="ring" aria-hidden="true"></span><div class="text"><span>Checking Docker…</span></div></div>
        <template v-else-if="dockerAwareness && daemon">
          <InfoBar v-if="!daemon.available" severity="caution" :title="daemon.cliAvailable ? `Docker Desktop isn't running.` : `Docker isn't installed on this PC.`" :text="daemon.cliAvailable ? 'Start it, then select Retry.' : undefined" :raw="daemon.message">
            <template #actions><button type="button" class="btn small" :disabled="dockerLoading" @click="refreshDocker">Retry</button></template>
          </InfoBar>
          <template v-else>
            <div class="card">
              <div class="srow">
                <AppIcon name="success" :size="20" class="status-ic success" />
                <div class="text"><b>Docker is running</b><span class="cap">Docker {{ daemon.version }}<template v-if="daemon.operatingSystem"> · {{ daemon.operatingSystem }}/{{ daemon.architecture }}</template></span></div>
              </div>
              <details class="lfoot-details">
                <summary><AppIcon name="chevron-right" class="chev" /><span>How sizes are counted</span></summary>
                <div class="inner cap sec">
                  <p>Sizes and unused space are reported by Docker for the whole Docker engine. Image layers shared between images are counted once.</p>
                  <p>Compose projects are grouped only by their Compose labels. Everything else is listed as not in a Compose project.</p>
                  <p v-if="builderSummary">{{ builderSummary }}</p>
                  <p>Volumes hold data. PenguinSpace never removes them. The only change it makes here is removing one unused Compose network after you confirm.</p>
                </div>
              </details>
            </div>

            <InfoBar v-if="networkOutcome && networkOutcome.verifiedAbsent && !networkOutcome.failure" severity="success" title="Network removed." :text="networkOutcome.networkName" closable @close="networkOutcome = null" />
            <InfoBar v-else-if="networkOutcome" severity="critical" title="The network wasn't removed." :text="networkOutcome.message" :raw="outcomeDetails">
              <template #actions><button type="button" class="btn small" :disabled="dockerLoading" @click="refreshAll">Refresh</button></template>
            </InfoBar>
            <InfoBar v-if="networkError" severity="critical" :title="networkError.title" :raw="networkError.raw" closable @close="networkError = null">
              <template #actions><button v-if="lastNetworkID" type="button" class="btn small" :disabled="Boolean(reviewingID)" @click="reviewNetwork(lastNetworkID)">Retry</button></template>
            </InfoBar>
            <InfoBar v-if="!dockerAwareness.ownershipComplete || dockerWarnings.length" severity="caution" title="Some Docker objects couldn't be read." text="Counts may be incomplete." :raw="dockerWarnings.join('\n') || undefined" />

            <div class="grid-tiles">
              <div v-for="resource in dockerAwareness.resources ?? []" :key="resource.kind" class="card tile">
                <span class="label row-flex">{{ tileLabel(resource) }}<span v-if="resource.stateful" class="badge danger">Holds data</span></span>
                <span class="value">{{ tileValue(resource) }}</span>
                <span class="cap sec">{{ tileCaption(resource) }}</span>
              </div>
            </div>

            <div class="card list">
              <div class="srow head"><b class="grow">Compose projects</b><span class="cap sec">Sizes are reported by Docker</span></div>
              <template v-for="group in groups" :key="group.key">
                <div class="lrow compose-grid">
                  <button
                    type="button"
                    class="btn subtle icon-only small"
                    :aria-expanded="expandedGroups.includes(group.key)"
                    :aria-label="`${expandedGroups.includes(group.key) ? 'Hide' : 'Show'} ${group.name}`"
                    :disabled="group.resources.length === 0"
                    @click="toggleGroup(group.key)"
                  ><AppIcon :name="expandedGroups.includes(group.key) ? 'chevron-down' : 'chevron-right'" /></button>
                  <div class="ell">
                    <div class="name ell">{{ group.name }}</div>
                    <div class="cap sec">{{ group.resources.length ? groupCaption(group.resources) : dockerAwareness.ownershipComplete ? "None" : "None found, but the list may be incomplete" }}</div>
                  </div>
                  <span></span><span></span>
                </div>
                <template v-if="expandedGroups.includes(group.key)">
                  <div v-for="resource in group.resources" :key="`${resource.kind}:${resource.id}`" class="lrow compose-grid indent">
                    <AppIcon :name="kindWords[resource.kind]?.icon ?? 'more'" class="sec" />
                    <div class="ell">
                      <div class="ell" :title="`ID ${shortID(resource.id)}`">{{ resource.name }}</div>
                      <div class="cap sec">{{ resourceCaption(resource) }}</div>
                    </div>
                    <span><span v-if="resource.stateful" class="badge danger">Holds data</span><span v-else-if="canRemove(resource)" class="badge review">Review</span></span>
                    <span class="row-end">
                      <button
                        v-if="canRemove(resource)"
                        type="button"
                        class="btn small"
                        :disabled="removing || Boolean(reviewingID)"
                        @click="reviewNetwork(resource.id)"
                      >{{ reviewingID === resource.id ? "Checking…" : "Remove…" }}</button>
                    </span>
                  </div>
                </template>
              </template>
            </div>
          </template>
        </template>

        <h2 class="section-title">WSL</h2>
        <InfoBar v-if="wslError" severity="critical" :title="wslError.title" :raw="wslError.raw">
          <template #actions><button type="button" class="btn small" :disabled="wslLoading" @click="refreshWSL">Retry</button></template>
        </InfoBar>
        <div v-else-if="wslLoading && !wslAwareness" class="card srow"><span class="ring" aria-hidden="true"></span><div class="text"><span>Checking WSL…</span></div></div>
        <template v-else-if="wslAwareness">
          <InfoBar v-if="!wslAwareness.available" severity="caution" title="WSL isn't installed or didn't answer." :raw="wslAwareness.message">
            <template #actions><button type="button" class="btn small" :disabled="wslLoading" @click="refreshWSL">Retry</button></template>
          </InfoBar>
          <template v-else>
            <InfoBar v-if="wslWarnings.length" severity="caution" title="Some WSL details couldn't be read." :raw="wslWarnings.join('\n')" />
            <div class="card list">
              <p v-if="wslDistributions.length === 0" class="empty-line">No WSL distributions on this PC.</p>
              <div v-for="distribution in wslDistributions" :key="distribution.name" class="lrow wsl-grid">
                <AppIcon name="drive" class="sec" />
                <div class="ell">
                  <div class="name ell">{{ distribution.name }}</div>
                  <div v-if="distribution.vhdx.path" class="cap ter ell" :title="distribution.vhdx.path">{{ distribution.vhdx.path }}</div>
                </div>
                <span class="sec">{{ stateLabel(distribution.state) }}<template v-if="distribution.versionAvailable"> · WSL {{ distribution.version }}</template></span>
                <span class="num">{{ distribution.vhdx.pathAvailable ? formatMeasurement(distribution.vhdx.physicalSize) : "—" }}</span>
              </div>
              <div class="lfoot cap sec"><AppIcon name="info" /><span class="grow">{{ wslFootnote }}</span></div>
            </div>
          </template>
        </template>
      </div>
    </div>

    <ContentDialog v-if="networkPlan" :title="`Remove network ${networkPlan.networkName}?`" :busy="removing" @cancel="networkPlan = null">
      <dl class="kv">
        <dt>Project</dt><dd>{{ networkPlan.project }}</dd>
        <dt>Network ID</dt><dd class="mono">{{ shortID(networkPlan.networkId) }}</dd>
        <dt>Containers</dt><dd>None attached</dd>
        <dt>Frees</dt><dd>No disk space; removes clutter</dd>
      </dl>
      <p class="footnote cap"><AppIcon name="info" /><span>PenguinSpace checks the labels and attachments again, then removes this network ID only.</span></p>
      <details class="details cap">
        <summary><AppIcon name="chevron-right" />Command</summary>
        <pre>docker network rm {{ shortID(networkPlan.networkId) }}</pre>
      </details>
      <template #footer>
        <button type="button" class="btn accent" :disabled="removing" @click="removeNetwork">{{ removing ? "Removing…" : "Remove network" }}</button>
        <button type="button" class="btn" data-autofocus :disabled="removing" @click="networkPlan = null">Cancel</button>
      </template>
    </ContentDialog>
  </section>
</template>
