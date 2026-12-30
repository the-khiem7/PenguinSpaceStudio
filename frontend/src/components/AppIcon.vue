<script setup lang="ts">
// One icon from the M8 sprite (docs/design/m8/icons), drawn in currentColor.
const props = withDefaults(defineProps<{ name: string; size?: 16 | 20 }>(), { size: 16 });
</script>

<template>
  <svg :class="props.size === 20 ? 'i20' : 'i'" aria-hidden="true" focusable="false"><use :href="`#i${props.size}-${props.name}`" /></svg>
</template>
