<script setup lang="ts">
// Windows ContentDialog: a modal on a smoke scrim, a title, a body and a footer
// with the primary action first. Escape cancels unless the dialog is busy.
// Focus moves to the element marked data-autofocus (or the dialog) and stays
// inside the dialog until it closes, then returns where it was.
import { nextTick, onBeforeUnmount, onMounted, ref } from "vue";

const props = withDefaults(defineProps<{ title: string; busy?: boolean }>(), { busy: false });
const emit = defineEmits<{ cancel: [] }>();

const dialog = ref<HTMLElement | null>(null);
const titleID = `dialog-${Math.random().toString(36).slice(2, 9)}`;
let previousFocus: HTMLElement | null = null;

function focusables() {
  return [...(dialog.value?.querySelectorAll<HTMLElement>("button, input, select, textarea, summary, [href], [tabindex]:not([tabindex='-1'])") ?? [])]
    .filter((element) => !element.hasAttribute("disabled"));
}

function onKeydown(event: KeyboardEvent) {
  if (event.key === "Escape" && !props.busy) {
    event.preventDefault();
    emit("cancel");
    return;
  }
  if (event.key !== "Tab") return;
  const items = focusables();
  if (items.length === 0) return;
  const first = items[0];
  const last = items[items.length - 1];
  if (event.shiftKey && document.activeElement === first) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && document.activeElement === last) {
    event.preventDefault();
    first.focus();
  }
}

onMounted(async () => {
  previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
  await nextTick();
  const target = dialog.value?.querySelector<HTMLElement>("[data-autofocus]") ?? dialog.value;
  target?.focus();
});

onBeforeUnmount(() => {
  previousFocus?.focus();
});
</script>

<template>
  <div class="smoke" @keydown="onKeydown">
    <div ref="dialog" class="dialog" role="dialog" aria-modal="true" :aria-labelledby="titleID" tabindex="-1">
      <div class="dbody">
        <h2 :id="titleID">{{ props.title }}</h2>
        <slot />
      </div>
      <div class="dfoot"><slot name="footer" /></div>
    </div>
  </div>
</template>
