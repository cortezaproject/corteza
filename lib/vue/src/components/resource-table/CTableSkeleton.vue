<template>
  <div ref="root" class="relative" aria-busy="true" data-table-part="skeleton">
    <div v-if="shown" class="motion-safe:animate-fadein">
      <div
        v-for="r in rows"
        :key="r"
        class="relative h-12 border-b border-surface last:border-b-0"
        data-table-part="skeleton-row"
      >
        <div
          v-for="(bar, i) in bars"
          :key="i"
          class="absolute top-1/2 -translate-y-1/2 h-3 rounded bg-emphasis animate-pulse"
          :style="{
            left: `${bar.left}px`,
            width: `${bar.width * SHAPE[(r - 1) % SHAPE.length]}px`,
          }"
          data-table-part="skeleton-bar"
        />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useDeferredBusy } from '../../composables/useDeferredBusy'

// Placeholder rows for a table that is loading, placed in its empty row (a
// DataTable's #empty slot): `rows` rows, each with one bar under every header
// cell of the table it sits in, measured from those cells and kept in step as
// they resize. It shows once loading has lasted `delay` ms, and fades in. A
// header cell too narrow for a bar, such as an actions column, gets none.
defineOptions({ name: 'CTableSkeleton' })

const props = withDefaults(defineProps<{ rows?: number; delay?: number }>(), {
  rows: 5,
  delay: 150,
})

// How much of its column a bar fills, by column, and how much of that by row
const FILL = [0.6, 0.45, 0.55, 0.4]
const SHAPE = [1, 0.75, 0.9, 0.65, 0.85]
const NARROW = 48

const root = ref<HTMLElement | null>(null)
const bars = ref<{ left: number; width: number }[]>([])

const deferred = useDeferredBusy(() => true, { delay: props.delay, minimum: 0 })
const shown = computed(() => !props.delay || deferred.value)

function measure() {
  const el = root.value
  const cells = [...(el?.closest('table')?.querySelectorAll('thead th') ?? [])] as HTMLElement[]
  const origin = el?.getBoundingClientRect().left ?? 0
  const measured = cells
    .map((th, i) => {
      const rect = th.getBoundingClientRect()
      const style = getComputedStyle(th)
      const left = parseFloat(style.paddingLeft) || 0
      const inner = rect.width - left - (parseFloat(style.paddingRight) || 0)
      return { left: rect.left - origin + left, width: inner * FILL[i % FILL.length], inner }
    })
    .filter(c => c.inner >= NARROW)
    .map(({ left, width }) => ({ left, width }))

  // Without header cells to follow, one bar across most of the row
  bars.value = measured.length
    ? measured
    : [{ left: 0, width: (el?.getBoundingClientRect().width || 480) * 0.6 }]
}

let observer: ResizeObserver | null = null

onMounted(() => {
  measure()
  const table = root.value?.closest('table')
  if (table && typeof ResizeObserver !== 'undefined') {
    observer = new ResizeObserver(measure)
    observer.observe(table)
  }
})

onBeforeUnmount(() => observer?.disconnect())
</script>
