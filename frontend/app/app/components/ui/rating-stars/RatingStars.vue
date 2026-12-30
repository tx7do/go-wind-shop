<script setup lang="ts">
import { computed } from 'vue';

const props = defineProps<{
  value: number;
  size?: number;
}>();

const starSize = computed(() => props.size ?? 14);
const clamped = computed(() => Math.max(0, Math.min(5, Math.round(props.value))));
</script>

<template>
  <div class="inline-flex items-center gap-0.5" aria-hidden="true">
    <svg
      v-for="i in 5"
      :key="i"
      :width="starSize"
      :height="starSize"
      viewBox="0 0 24 24"
      :class="i <= clamped ? 'text-amber-400' : 'text-muted-foreground/35'"
      fill="currentColor"
    >
      <path d="M12 2.25l2.92 5.91 6.53.95-4.72 4.6 1.11 6.5L12 17.14l-5.84 3.07 1.11-6.5-4.72-4.6 6.53-.95L12 2.25z" />
    </svg>
  </div>
</template>
