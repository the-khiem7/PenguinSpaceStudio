<script setup lang="ts">
import AppIcon from "./AppIcon.vue";

const props = defineProps<{ icon: string; title: string; text?: string }>();
</script>

<template>
  <div class="card">
    <div class="empty">
      <span class="icon-wrap"><AppIcon :name="props.icon" :size="20" /></span>
      <h2>{{ props.title }}</h2>
      <p v-if="props.text">{{ props.text }}</p>
      <div v-if="$slots.default" class="row-flex"><slot /></div>
    </div>
  </div>
</template>
