<script setup lang="ts">
// Window shell: a Windows 11 navigation pane (an icon rail below 1100 px, which
// the menu button opens as an overlay) and the content layer with six pages.
// The title bar is drawn by Windows.
import { nextTick, onMounted, ref } from "vue";
import { activePage, navigate, pages, start, type PageID } from "./store";
import AppIcon from "./components/AppIcon.vue";
import HomePage from "./pages/HomePage.vue";
import DeveloperToolsPage from "./pages/DeveloperToolsPage.vue";
import ContainersPage from "./pages/ContainersPage.vue";
import ProjectsPage from "./pages/ProjectsPage.vue";
import HistoryPage from "./pages/HistoryPage.vue";
import SettingsPage from "./pages/SettingsPage.vue";

const collapsed = ref(false);
const overlayOpen = ref(false);
const mainPages = pages.filter((page) => page.id !== "settings");
const settingsPage = pages.find((page) => page.id === "settings")!;

function compact() {
  return typeof window.matchMedia === "function" && window.matchMedia("(max-width: 1099px)").matches;
}

function toggleMenu() {
  if (compact()) overlayOpen.value = !overlayOpen.value;
  else collapsed.value = !collapsed.value;
}

async function go(page: PageID) {
  overlayOpen.value = false;
  navigate(page);
  await nextTick();
  document.querySelector<HTMLElement>(`[data-page="${page}"] h1`)?.focus();
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === "Escape" && overlayOpen.value) overlayOpen.value = false;
}

onMounted(() => {
  navigate(activePage.value);
  void start();
});
</script>

<template>
  <main class="shell" :class="{ collapsed, 'overlay-open': overlayOpen }" @keydown="onKeydown">
    <nav class="nav" aria-label="Pages">
      <button
        type="button"
        class="nav-item menu-btn"
        :aria-expanded="compact() ? overlayOpen : !collapsed"
        aria-label="Navigation"
        title="Navigation"
        @click="toggleMenu"
      ><AppIcon name="menu" /></button>
      <button
        v-for="page in mainPages"
        :key="page.id"
        type="button"
        class="nav-item"
        :class="{ sel: activePage === page.id }"
        :aria-current="activePage === page.id ? 'page' : undefined"
        :aria-label="page.label"
        :title="page.label"
        @click="go(page.id)"
      ><AppIcon :name="page.icon" /><span>{{ page.label }}</span></button>
      <div class="spacer"></div>
      <button
        type="button"
        class="nav-item"
        :class="{ sel: activePage === settingsPage.id }"
        :aria-current="activePage === settingsPage.id ? 'page' : undefined"
        :aria-label="settingsPage.label"
        :title="settingsPage.label"
        @click="go(settingsPage.id)"
      ><AppIcon :name="settingsPage.icon" /><span>{{ settingsPage.label }}</span></button>
    </nav>
    <div v-if="overlayOpen" class="nav-scrim" aria-hidden="true" @click="overlayOpen = false"></div>
    <div class="layer">
      <HomePage v-show="activePage === 'home'" data-page="home" />
      <DeveloperToolsPage v-show="activePage === 'developer-tools'" data-page="developer-tools" />
      <ContainersPage v-show="activePage === 'containers'" data-page="containers" />
      <ProjectsPage v-show="activePage === 'projects'" data-page="projects" />
      <HistoryPage v-show="activePage === 'history'" data-page="history" />
      <SettingsPage v-show="activePage === 'settings'" data-page="settings" />
    </div>
  </main>
</template>
