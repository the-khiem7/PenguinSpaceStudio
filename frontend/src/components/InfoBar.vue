<script setup lang="ts">
// Windows InfoBar: a status icon, a bold sentence, an optional second sentence,
// an optional Details disclosure holding the raw backend text, and actions.
import { computed } from "vue";
import AppIcon from "./AppIcon.vue";

const props = withDefaults(defineProps<{
  severity?: "info" | "success" | "caution" | "critical";
  title: string;
  text?: string;
  raw?: string;
  detailsOpen?: boolean;
  closable?: boolean;
}>(), { severity: "info", closable: false, detailsOpen: false });

const emit = defineEmits<{ close: [] }>();

const icon = computed(() => ({
  info: "info-filled",
  success: "success-filled",
  caution: "warning-filled",
  critical: "error-filled",
}[props.severity]));
</script>

<template>
  <div class="infobar" :class="props.severity" :role="props.severity === 'critical' || props.severity === 'caution' ? 'alert' : 'status'">
    <AppIcon :name="icon" />
    <div class="body">
      <b>{{ props.title }}</b>
      <span v-if="props.text">{{ props.text }}</span>
      <slot />
      <details v-if="props.raw" class="details" :open="props.detailsOpen">
        <summary><AppIcon name="chevron-right" />Details</summary>
        <pre>{{ props.raw }}</pre>
      </details>
    </div>
    <div v-if="$slots.actions || props.closable" class="actions">
      <slot name="actions" />
      <button v-if="props.closable" type="button" class="btn subtle icon-only small" aria-label="Close" title="Close" @click="emit('close')"><AppIcon name="close" /></button>
    </div>
  </div>
</template>
