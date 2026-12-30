<script setup lang="ts">
// Projects: list and detail side by side (one column below ~900 px). Discovery
// runs when the page opens and a projects folder is saved. Removing a generated
// folder is a backend-reviewed plan that is re-checked before it runs.
import { computed, ref, watch } from "vue";
import {
  backend,
  changedTooltip,
  ecosystemNames,
  formatChanged,
  formatMeasurement,
  formatWhen,
  hasBytes,
  isSharingViolation,
  plural,
  rawError,
  type ProjectArtifactObservation,
  type ProjectArtifactRemovalOutcome,
  type ProjectArtifactRemovalPlan,
  type ProjectMeasurement,
  type ProjectObservation,
  type ProjectSkipKind,
  type UIError,
} from "../backend";
import { activePage, navigate, projectDiscovery, projectError, projectLoading, projectMeasurement, refreshHistory, refreshProjects, settings } from "../store";
import AppIcon from "../components/AppIcon.vue";
import InfoBar from "../components/InfoBar.vue";
import EmptyState from "../components/EmptyState.vue";
import ContentDialog from "../components/ContentDialog.vue";

const selectedPath = ref("");
const measurements = ref<Record<string, ProjectMeasurement>>({});
const measureErrors = ref<Record<string, UIError>>({});
const measuringPath = ref("");
const cancelling = ref(false);
const exclusionInput = ref("");
const removalPlan = ref<ProjectArtifactRemovalPlan | null>(null);
const removalOutcome = ref<ProjectArtifactRemovalOutcome | null>(null);
const removalError = ref<UIError | null>(null);
const removalProjectName = ref("");
const reviewingPath = ref("");
const lastReview = ref<{ projectPath: string; artifactPath: string } | null>(null);
const removing = ref(false);

const root = computed(() => settings.value.workspaceRoot ?? "");
const projects = computed(() => projectDiscovery.value?.projects ?? []);
const authoritative = computed(() => Boolean(projectDiscovery.value?.rootApproved && projectDiscovery.value.complete && !projectDiscovery.value.truncated));
const discoveryWarnings = computed(() => [...(projectDiscovery.value?.warnings ?? []), projectDiscovery.value?.message ?? ""].filter(Boolean));

// M8.4: discovery runs when the page opens with a saved folder, and again when
// the saved folder changes.
watch([activePage, root], ([page]) => {
  if (page !== "projects" || !root.value || projectLoading.value) return;
  if (!projectDiscovery.value || projectDiscovery.value.root !== root.value) void refreshProjects();
}, { immediate: true });

watch(projects, (list) => {
  if (list.some((project) => project.path === selectedPath.value)) return;
  // Side by side, the first project opens; in one column the list shows first.
  const wide = typeof window.matchMedia !== "function" || window.matchMedia("(min-width: 900px)").matches;
  selectedPath.value = wide ? list[0]?.path ?? "" : "";
});

const selected = computed(() => projects.value.find((project) => project.path === selectedPath.value) ?? null);
const selectedMeasurement = computed(() => selected.value ? measurements.value[selected.value.path] ?? null : null);
const measuringName = computed(() => projects.value.find((project) => project.path === measuringPath.value)?.name ?? "");

function select(project: ProjectObservation) {
  if (selectedPath.value === project.path) return;
  selectedPath.value = project.path;
  removalPlan.value = null;
  removalOutcome.value = null;
  removalError.value = null;
}

function projectCaption(project: ProjectObservation) {
  const ecosystems = (project.ecosystems ?? []).map((ecosystem) => ecosystemNames[ecosystem] ?? ecosystem);
  const folders = plural(project.artifacts?.length ?? 0, "folder", "folders");
  return [ecosystems.join(", ") || "Project", folders].join(" · ");
}

function projectSize(project: ProjectObservation) {
  const measurement = measurements.value[project.path];
  return measurement ? formatMeasurement(measurement.total) : "—";
}

function detailCaption(project: ProjectObservation) {
  return [project.path, ...(project.markers ?? []), formatChanged(project.lastModified)].filter(Boolean).join(" · ");
}

const recoveryWords: Record<string, string> = {
  Download: "Downloads again when needed",
  Rebuild: "Rebuilds on the next build",
  Instant: "Recreated right away",
  "State Loss": "Loses data",
};

function artifactCaption(artifact: ProjectArtifactObservation) {
  return [recoveryWords[artifact.recoveryCost] ?? "", formatChanged(artifact.lastModified)].filter(Boolean).join(" · ");
}

function artifactSize(artifact: ProjectArtifactObservation) {
  const measured = selectedMeasurement.value?.artifacts?.find((entry) => entry.path === artifact.path);
  if (measured) return formatMeasurement(measured.measured);
  return hasBytes(artifact.measured) ? formatMeasurement(artifact.measured) : "—";
}

function countWords(measurement: ProjectMeasurement) {
  if (measurement.cancelled) return "stopped early";
  if (measurement.truncated) return "partial count";
  if (measurement.complete) return "full count";
  const skipped = (measurement.artifacts ?? []).flatMap((artifact) => artifact.skipped ?? []);
  if (skipped.some((skip) => skip.kind !== "excluded-by-rule")) return "some files couldn't be read";
  if (skipped.length) return "some folders skipped";
  return "some files couldn't be read";
}

function measurementCaption(measurement: ProjectMeasurement) {
  return `In ${plural(measurement.artifacts?.length ?? 0, "folder", "folders")} · ${countWords(measurement)} · measured ${formatWhen(measurement.measuredAt)}`;
}

const skipLabels: Record<ProjectSkipKind, string> = {
  "reparse-point": "Link, not followed",
  "excluded-metadata": "Git folder",
  "unclaimed-generated-name": "Not claimed by a project file",
  "depth-limit": "Too deep",
  unreadable: "Couldn't read",
  "excluded-by-rule": "Skipped by you",
  "non-regular": "Not a file",
};

const notCounted = computed(() => {
  const measured = (selectedMeasurement.value?.artifacts ?? []).flatMap((artifact) => (artifact.skipped ?? []).map((skip) => ({ ...skip, key: `${artifact.path}:${skip.kind}:${skip.relativePath}` })));
  return measured;
});
const discoverySkipped = computed(() => projectDiscovery.value?.skipped ?? []);

const exclusions = computed(() => {
  const rules = [
    ...settings.value.projectExclusions,
    ...exclusionInput.value.split("\n").map((entry) => entry.trim()).filter(Boolean),
  ];
  return [...new Map(rules.map((rule) => [rule.toLocaleLowerCase(), rule])).values()];
});

async function measure(project: ProjectObservation) {
  measuringPath.value = project.path;
  cancelling.value = false;
  const errors = { ...measureErrors.value };
  delete errors[project.path];
  measureErrors.value = errors;
  try {
    const result = await backend.measureProjectStorage(project.path, exclusions.value);
    measurements.value = { ...measurements.value, [project.path]: result };
    projectMeasurement.value = result;
  } catch (cause) {
    measureErrors.value = { ...measureErrors.value, [project.path]: { title: `Couldn't measure ${project.name}.`, raw: rawError(cause) } };
  } finally {
    measuringPath.value = "";
    cancelling.value = false;
  }
}

async function cancelMeasurement() {
  if (!measuringPath.value || cancelling.value) return;
  const target = measuringPath.value;
  cancelling.value = true;
  try {
    await backend.cancelProjectMeasurement();
  } catch (cause) {
    measureErrors.value = { ...measureErrors.value, [target]: { title: "Couldn't cancel the measurement.", raw: rawError(cause) } };
  }
}

async function reviewRemoval(project: ProjectObservation, artifact: ProjectArtifactObservation) {
  reviewingPath.value = artifact.path;
  lastReview.value = { projectPath: project.path, artifactPath: artifact.path };
  removalProjectName.value = project.name;
  removalPlan.value = null;
  removalOutcome.value = null;
  removalError.value = null;
  try {
    removalPlan.value = await backend.inspectProjectArtifactRemoval(project.path, artifact.path);
  } catch (cause) {
    removalError.value = { title: "Couldn't check the folder.", raw: rawError(cause) };
  } finally {
    reviewingPath.value = "";
  }
}

async function retryRemoval() {
  const review = lastReview.value;
  const project = projects.value.find((entry) => entry.path === review?.projectPath);
  const artifact = project?.artifacts?.find((entry) => entry.path === review?.artifactPath);
  if (project && artifact) await reviewRemoval(project, artifact);
}

async function executeRemoval() {
  const plan = removalPlan.value;
  if (!plan) return;
  removing.value = true;
  removalError.value = null;
  try {
    removalOutcome.value = await backend.executeProjectArtifactRemoval(plan.id);
    // A removal changes the folder, so the measurement and snapshot are stale.
    const next = { ...measurements.value };
    delete next[plan.projectPath];
    measurements.value = next;
    if (projectMeasurement.value?.path === plan.projectPath) projectMeasurement.value = null;
    await refreshProjects();
    await refreshHistory();
  } catch (cause) {
    removalError.value = { title: "Couldn't remove the folder.", raw: rawError(cause) };
  } finally {
    removalPlan.value = null;
    removing.value = false;
  }
}

function yesNo(value: boolean) {
  return value ? "yes" : "no";
}

const removalFailed = computed(() => Boolean(removalOutcome.value && (removalOutcome.value.failure || !removalOutcome.value.verifiedAbsent)));
const removalFailureText = computed(() => {
  const outcome = removalOutcome.value;
  if (!outcome) return "";
  return isSharingViolation(outcome.failure ?? outcome.message)
    ? `A program is using a file in it. Close programs that use ${removalProjectName.value}, then try again.`
    : "Some files couldn't be deleted.";
});
const removalDetails = computed(() => {
  const outcome = removalOutcome.value;
  if (!outcome) return "";
  return [
    outcome.failure ?? outcome.message,
    `Removal attempted: ${yesNo(outcome.removalAttempted)}`,
    `Removal completed: ${yesNo(outcome.removalCompleted)}`,
    `Checked gone: ${yesNo(outcome.verifiedAbsent)}`,
    `Recorded in History: ${yesNo(outcome.historyRecorded)}`,
  ].filter(Boolean).join("\n");
});
const removalSuccessTitle = computed(() => {
  const outcome = removalOutcome.value;
  if (!outcome) return "";
  return `${outcome.artifactName} removed.${hasBytes(outcome.reclaimedActual) ? ` ${formatMeasurement(outcome.reclaimedActual)} freed.` : ""}`;
});

const subtitle = computed(() => {
  if (!root.value) return "";
  if (projectLoading.value) return "Looking for projects…";
  if (!projectDiscovery.value) return root.value;
  return `${root.value} · ${plural(projects.value.length, "project", "projects")}`;
});
</script>

<template>
  <section class="page" aria-labelledby="projects-title" :aria-busy="projectLoading || Boolean(measuringPath)">
    <header class="page-head">
      <div class="grow">
        <h1 id="projects-title" tabindex="-1">Projects</h1>
        <p v-if="subtitle" class="sub"><span v-if="projectLoading" class="ring" aria-hidden="true"></span><span class="ell">{{ subtitle }}</span></p>
      </div>
      <div v-if="root" class="cmdbar">
        <button type="button" class="btn" :disabled="projectLoading || Boolean(measuringPath) || removing" @click="refreshProjects"><AppIcon name="refresh" />{{ projectLoading ? "Refreshing…" : "Refresh" }}</button>
      </div>
    </header>
    <div class="scroll">
      <div class="wrap">
        <EmptyState v-if="!root" icon="folder" title="Choose a projects folder" text="PenguinSpace looks for projects only inside the folder you choose, for example D:\work.">
          <button type="button" class="btn accent" @click="navigate('settings')"><AppIcon name="folder" />Choose folder</button>
        </EmptyState>

        <template v-else>
          <InfoBar v-if="projectError" severity="critical" :title="projectError.title" :raw="projectError.raw">
            <template #actions><button type="button" class="btn small" :disabled="projectLoading" @click="refreshProjects">Retry</button></template>
          </InfoBar>

          <div v-if="projectLoading && !projectDiscovery" class="card list" aria-hidden="true">
            <div v-for="n in 4" :key="n" class="lrow"><div class="stack"><div class="skel" :style="{ width: `${18 + n * 8}%` }"></div><div class="skel" style="width:30%;height:8px"></div></div></div>
          </div>

          <template v-else-if="projectDiscovery">
            <InfoBar v-if="!authoritative" severity="caution" title="Not every folder could be read." text="The list may be incomplete." :raw="discoveryWarnings.join('\n') || undefined" />

            <div v-if="projects.length === 0" class="card"><p class="empty-line">{{ authoritative ? `No projects found in ${root}.` : "No projects found so far, but some folders couldn't be read." }}</p></div>

            <div v-else class="md" :class="{ 'has-selection': Boolean(selected) }">
              <div class="card list md-list" role="listbox" aria-label="Projects">
                <div
                  v-for="project in projects"
                  :key="project.path"
                  class="lrow clickable project-grid"
                  :class="{ sel: project.path === selectedPath }"
                  role="option"
                  :aria-selected="project.path === selectedPath"
                  tabindex="0"
                  @click="select(project)"
                  @keydown.enter.prevent="select(project)"
                  @keydown.space.prevent="select(project)"
                >
                  <div class="ell"><div class="name ell">{{ project.name }}</div><div class="cap sec ell">{{ projectCaption(project) }}</div></div>
                  <span class="num" :class="{ ter: !measurements[project.path] }">{{ projectSize(project) }}</span>
                </div>
              </div>

              <div v-if="selected" class="card list md-detail" aria-live="polite">
                <div class="srow detail-head">
                  <button type="button" class="btn subtle icon-only md-back" aria-label="Back to projects" title="Back" @click="selectedPath = ''"><AppIcon name="back" /></button>
                  <div class="text">
                    <h2 class="title">{{ selected.name }}</h2>
                    <span class="cap ell" :title="changedTooltip">{{ detailCaption(selected) }}</span>
                  </div>
                  <template v-if="selected.artifacts?.length">
                    <button
                      v-if="measuringPath === selected.path"
                      type="button"
                      class="btn"
                      :disabled="cancelling"
                      @click="cancelMeasurement"
                    >{{ cancelling ? "Cancelling…" : "Cancel" }}</button>
                    <button
                      v-else
                      type="button"
                      class="btn"
                      :class="{ accent: !selectedMeasurement }"
                      :disabled="Boolean(measuringPath) || projectLoading"
                      :title="measuringPath ? `Measuring ${measuringName}. One project at a time.` : undefined"
                      @click="measure(selected)"
                    ><AppIcon name="inspect" />{{ selectedMeasurement ? "Measure again" : "Measure" }}</button>
                  </template>
                </div>

                <div v-if="measuringPath === selected.path" class="srow" role="status">
                  <span class="ring" aria-hidden="true"></span>
                  <div class="text"><b>Measuring {{ selected.name }}</b><span class="cap">{{ cancelling ? "Cancelling. The count so far will be shown." : "Large node_modules folders can take a while." }}</span></div>
                </div>
                <div v-else-if="measuringPath" class="srow">
                  <div class="text"><span class="cap">Measuring {{ measuringName }}. One project at a time.</span></div>
                  <button type="button" class="btn small" :disabled="cancelling" @click="cancelMeasurement">{{ cancelling ? "Cancelling…" : `Cancel ${measuringName}` }}</button>
                </div>
                <div v-else-if="selectedMeasurement" class="srow">
                  <div class="text"><span class="big">{{ formatMeasurement(selectedMeasurement.total) }}</span><span class="cap">{{ measurementCaption(selectedMeasurement) }}</span></div>
                </div>

                <div v-if="measureErrors[selected.path] || removalError || removalOutcome || selectedMeasurement?.warnings?.length" class="detail-bars">
                  <InfoBar v-if="measureErrors[selected.path]" severity="critical" :title="measureErrors[selected.path].title" :raw="measureErrors[selected.path].raw">
                    <template #actions><button type="button" class="btn small" :disabled="Boolean(measuringPath)" @click="measure(selected)">Retry</button></template>
                  </InfoBar>
                  <InfoBar v-if="selectedMeasurement?.warnings?.length" severity="caution" title="Some files couldn't be read." text="The size may be lower than the real one." :raw="selectedMeasurement.warnings.join('\n')" />
                  <InfoBar v-if="removalError" severity="critical" :title="removalError.title" :raw="removalError.raw">
                    <template #actions><button type="button" class="btn small" :disabled="Boolean(reviewingPath)" @click="retryRemoval">Retry</button></template>
                  </InfoBar>
                  <InfoBar v-if="removalOutcome && removalFailed" severity="critical" :title="`${removalOutcome.artifactName} wasn't fully removed.`" :text="removalFailureText" :raw="removalDetails">
                    <template #actions><button type="button" class="btn small" :disabled="Boolean(reviewingPath)" @click="retryRemoval">Try again</button></template>
                  </InfoBar>
                  <InfoBar v-else-if="removalOutcome" severity="success" :title="removalSuccessTitle" closable @close="removalOutcome = null" />
                </div>

                <template v-if="selected.artifacts?.length">
                  <div class="ghead">Generated folders <span class="cap">Removing one is a Review action</span></div>
                  <div v-for="artifact in selected.artifacts" :key="artifact.path" class="lrow artifact-grid">
                    <AppIcon name="folder" class="sec" />
                    <div class="ell"><div class="name ell" :title="artifact.relativePath">{{ artifact.name }}</div><div class="cap sec ell" :title="changedTooltip">{{ artifactCaption(artifact) }}</div></div>
                    <span class="num" :class="{ ter: artifactSize(artifact) === '—' }">{{ artifactSize(artifact) }}</span>
                    <span class="row-end">
                      <button
                        type="button"
                        class="btn small"
                        :disabled="Boolean(reviewingPath) || removing || measuringPath === selected.path"
                        @click="reviewRemoval(selected, artifact)"
                      >{{ reviewingPath === artifact.path ? "Checking…" : "Remove…" }}</button>
                    </span>
                  </div>
                </template>
                <p v-else class="empty-line">No generated folders to measure.</p>

                <details v-if="notCounted.length" class="lfoot-details">
                  <summary><AppIcon name="chevron-right" class="chev" /><span>Not counted ({{ notCounted.length }})</span></summary>
                  <div class="inner">
                    <p class="cap sec">These folders were not counted. They are not treated as empty.</p>
                    <ul class="simple-list cap">
                      <li v-for="skip in notCounted" :key="skip.key"><span class="mono grow ell">{{ skip.relativePath }}</span><span class="sec">{{ skipLabels[skip.kind] ?? "Not counted" }}</span></li>
                    </ul>
                  </div>
                </details>

                <details v-if="selected.artifacts?.length" class="lfoot-details">
                  <summary><AppIcon name="chevron-right" class="chev" /><span>Skip when measuring ({{ exclusions.length }})</span></summary>
                  <div class="inner">
                    <textarea v-model="exclusionInput" class="textarea" aria-label="Folders to skip, one per line" placeholder="web-shop\node_modules\.cache" rows="3"></textarea>
                    <span class="cap sec">One folder per line, relative to {{ root }}. Skipped folders aren't counted. Only for the next measurement.</span>
                    <span class="cap sec">{{ exclusions.length ? plural(exclusions.length, "folder skipped", "folders skipped") : "Nothing skipped" }}<template v-if="settings.projectExclusions.length">, including {{ settings.projectExclusions.length }} from Settings</template></span>
                    <ul v-if="selectedMeasurement?.exclusions?.length" class="simple-list cap">
                      <li v-for="rule in selectedMeasurement.exclusions" :key="rule.rule"><span class="mono grow ell">{{ rule.relativePath }}</span><span class="sec">{{ rule.matched ? "Skipped" : "Not found in this project" }}</span></li>
                    </ul>
                  </div>
                </details>
              </div>
            </div>

            <details v-if="discoverySkipped.length" class="card lfoot-details standalone">
              <summary><AppIcon name="chevron-right" class="chev" /><span>Folders not searched ({{ discoverySkipped.length }})</span></summary>
              <div class="inner">
                <p class="cap sec">These folders were not searched for projects. They are not treated as empty.</p>
                <ul class="simple-list cap">
                  <li v-for="skip in discoverySkipped" :key="`${skip.kind}:${skip.relativePath}`"><span class="mono grow ell">{{ skip.relativePath }}</span><span class="sec">{{ skipLabels[skip.kind] ?? "Not searched" }}</span></li>
                </ul>
              </div>
            </details>
          </template>
        </template>
      </div>
    </div>

    <ContentDialog v-if="removalPlan" :title="`Remove ${removalPlan.artifactName}?`" :busy="removing" @cancel="removalPlan = null">
      <p>{{ hasBytes(removalPlan.measuredBefore) ? `Frees about ${formatMeasurement(removalPlan.measuredBefore)}` : "Freed space is known after removal" }} · {{ recoveryWords[removalPlan.recoveryCost] ?? removalPlan.recoveryCost }}</p>
      <p class="cap ter mono" :title="removalPlan.artifactPath">{{ removalPlan.artifactPath }}</p>
      <p v-if="removalPlan.consequence" class="cap sec">{{ removalPlan.consequence }}</p>
      <p class="footnote cap"><AppIcon name="info" /><span>PenguinSpace checks this folder again, then deletes only this folder.</span></p>
      <template #footer>
        <button type="button" class="btn accent" :disabled="removing" @click="executeRemoval">{{ removing ? "Removing…" : "Remove folder" }}</button>
        <button type="button" class="btn" data-autofocus :disabled="removing" @click="removalPlan = null">Cancel</button>
      </template>
    </ContentDialog>
  </section>
</template>
