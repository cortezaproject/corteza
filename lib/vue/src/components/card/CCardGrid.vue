<template>
  <div v-if="loading" class="c-card-grid grid" :class="capped" :style="track" aria-busy="true">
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

  <div v-else class="c-card-grid grid" :class="capped" :style="track">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CEmptyState from '../CEmptyState.vue'

// The grid CCards sit in: as many columns as fit cards at least `minWidth`
// px wide, one on a screen narrower than that, and with `maxColumns` never more
// than that many, the cards stretching to fill the row. With `cardWidth` every card is
// exactly that wide instead, and what is left of the row stays empty. While `loading` it shows
// `skeletons` placeholder cards; when `empty` it shows the `empty` slot in a
// CEmptyState. Attributes land on whichever of the three is shown; a
// `--c-card-gap` set on it spaces the cards (14px by default).
defineOptions({ name: 'CCardGrid' })

const props = withDefaults(
  defineProps<{
    minWidth?: number
    maxColumns?: number
    cardWidth?: number
    loading?: boolean
    skeletons?: number
    empty?: boolean
  }>(),
  {
    minWidth: 320,
    maxColumns: undefined,
    cardWidth: undefined,
    loading: false,
    skeletons: 3,
    empty: false,
  },
)

const track = computed(() =>
  props.cardWidth
    ? { gridTemplateColumns: `repeat(auto-fill, min(100%, ${props.cardWidth}px))` }
    : {
        '--c-card-min': `${props.minWidth}px`,
        ...(props.maxColumns ? { '--c-card-cols': props.maxColumns } : {}),
      },
)

const capped = computed(() => (props.maxColumns && !props.cardWidth ? 'c-card-grid-capped' : ''))
</script>

<style scoped>
.c-card-grid {
  grid-template-columns: repeat(auto-fill, minmax(min(100%, var(--c-card-min)), 1fr));
  gap: var(--c-card-gap, 14px);
}

.c-card-grid-capped {
  grid-template-columns: repeat(
    auto-fill,
    minmax(
      max(
        min(100%, var(--c-card-min)),
        calc((100% - (var(--c-card-cols) - 1) * var(--c-card-gap, 14px)) / var(--c-card-cols))
      ),
      1fr
    )
  );
}
</style>
