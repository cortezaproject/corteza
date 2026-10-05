<template>
  <div v-if="loading" class="c-card-grid grid" :style="track" aria-busy="true">
    <div
      v-for="n in skeletons"
      :key="n"
      class="h-44 rounded-xl bg-emphasis animate-pulse"
      data-card-part="skeleton"
    />
  </div>

  <CEmptyState v-else-if="empty">
    <slot name="empty" />
  </CEmptyState>

  <div v-else class="c-card-grid grid" :style="track">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CEmptyState from '../CEmptyState.vue'

// The grid CCards sit in: as many columns as fit cards at least `minWidth`
// px wide, one on a screen narrower than that. While `loading` it shows
// `skeletons` placeholder cards; when `empty` it shows the `empty` slot in a
// CEmptyState. Attributes land on whichever of the three is shown.
defineOptions({ name: 'CCardGrid' })

const props = withDefaults(
  defineProps<{
    minWidth?: number
    loading?: boolean
    skeletons?: number
    empty?: boolean
  }>(),
  { minWidth: 320, loading: false, skeletons: 3, empty: false },
)

const track = computed(() => ({ '--c-card-min': `${props.minWidth}px` }))
</script>

<style scoped>
.c-card-grid {
  grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--c-card-min)), 1fr));
  gap: 14px;
}
</style>
