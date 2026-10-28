<template>
  <div v-if="loading" class="c-card-grid grid" :class="capped" :style="track" aria-busy="true">
    <template v-if="placeholders">
      <div
        v-for="n in skeletons"
        :key="n"
        class="h-44 bg-surface border border-surface rounded-xl p-4 shadow-sm motion-safe:animate-fadein"
        data-card-part="skeleton"
      >
        <div class="h-full flex flex-col gap-3 animate-pulse">
          <div class="flex items-center gap-3">
            <div class="w-10 h-10 shrink-0 rounded-lg bg-emphasis" />
            <div class="flex-1 flex flex-col gap-2">
              <div class="h-3 w-1/2 rounded bg-emphasis" />
              <div class="h-3 w-1/3 rounded bg-emphasis" />
            </div>
          </div>
          <div class="h-3 w-full rounded bg-emphasis" />
          <div class="h-3 w-2/3 rounded bg-emphasis" />
        </div>
      </div>
    </template>
  </div>

  <CEmptyState v-else-if="empty">
    <slot name="empty" />
  </CEmptyState>

  <div v-else class="c-card-grid grid motion-safe:animate-fadein" :class="capped" :style="track">
    <slot />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CEmptyState from '../CEmptyState.vue'
import { useDeferredBusy } from '../../composables/useDeferredBusy'

// The grid CCards sit in: as many columns as fit cards at least `minWidth`
// px wide, one on a screen narrower than that, and with `maxColumns` never more
// than that many, the cards stretching to fill the row. With `cardWidth` every card is
// exactly that wide instead, and what is left of the row stays empty. While `loading` it shows
// `skeletons` placeholder cards, drawn as a CCard is, once loading has lasted `delay` ms; when
// `empty` it shows the `empty` slot in a CEmptyState. The cards and the placeholders fade in.
// Attributes land on whichever of the three is shown; a `--c-card-gap` set on it spaces the
// cards (14px by default).
defineOptions({ name: 'CCardGrid' })

const props = withDefaults(
  defineProps<{
    minWidth?: number
    maxColumns?: number
    cardWidth?: number
    loading?: boolean
    skeletons?: number
    delay?: number
    empty?: boolean
  }>(),
  {
    minWidth: 320,
    maxColumns: undefined,
    cardWidth: undefined,
    loading: false,
    skeletons: 3,
    delay: 150,
    empty: false,
  },
)

const deferred = useDeferredBusy(() => props.loading, { delay: props.delay, minimum: 0 })
const placeholders = computed(() => props.loading && (!props.delay || deferred.value))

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
