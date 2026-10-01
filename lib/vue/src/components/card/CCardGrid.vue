<template>
  <div v-if="loading" class="grid gap-4" :class="COLS[colCount]" aria-busy="true">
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

  <div v-else class="grid gap-4" :class="COLS[colCount]">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CEmptyState from '../CEmptyState.vue'

// The responsive grid CCards sit in. While `loading` it shows `skeletons`
// placeholder cards; when `empty` it shows the `empty` slot in a CEmptyState.
// Attributes land on whichever of the three is shown.
defineOptions({ name: 'CCardGrid' })

const props = withDefaults(
  defineProps<{
    // Columns at the widest breakpoint: one on phones, two from md, then this.
    cols?: 2 | 3 | 4
    loading?: boolean
    skeletons?: number
    empty?: boolean
  }>(),
  { cols: 3, loading: false, skeletons: 3, empty: false },
)

const COLS: Record<2 | 3 | 4, string> = {
  2: 'md:grid-cols-2',
  3: 'md:grid-cols-2 xl:grid-cols-3',
  4: 'md:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4',
}

const colCount = computed(() => (props.cols in COLS ? props.cols : 3))
</script>
