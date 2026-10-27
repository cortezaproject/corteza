<template>
  <CPill :tone="tone" class="tabular-nums" data-count>{{ value }}</CPill>
</template>

<script setup lang="ts">
import CPill from './CPill.vue'

// How many of something there are, beside a label, tab or nav entry: a small
// pill holding the number. Neutral unless the count itself is a state, such
// as open issues.
defineOptions({ name: 'CCount' })

withDefaults(defineProps<{ value: number | string; tone?: string }>(), { tone: 'neutral' })
</script>
