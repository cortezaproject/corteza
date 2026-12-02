<template>
  <div class="flex flex-wrap gap-px overflow-hidden" data-test-id="metric-tiles">
    <div
      v-for="tile in tiles"
      :key="tile.key"
      class="flex flex-col gap-0.5 grow basis-36 max-w-64 px-4 py-3 min-w-0 shadow-[0_0_0_1px_var(--p-content-border-color)]"
      data-test-id="metric-tile"
    >
      <template v-if="tile.rows">
        <span
          class="text-xs font-semibold whitespace-normal break-words"
          data-test-id="metric-group"
        >
          {{ tile.label }}
        </span>
        <div
          v-for="row in tile.rows"
          :key="row.label"
          class="flex flex-wrap items-baseline justify-between gap-x-3"
        >
          <span class="text-caption">{{ row.label }}</span>
          <span class="font-semibold tabular-nums whitespace-nowrap">{{ row.value }}</span>
        </div>
      </template>
      <template v-else>
        <span class="text-caption">{{ tile.label }}</span>
        <span
          class="text-2xl font-semibold tabular-nums leading-tight whitespace-normal break-words"
        >
          {{ tile.value }}
        </span>
      </template>
      <span
        v-if="tile.change"
        class="text-xs font-medium tabular-nums"
        :class="toneClass[tile.change.tone]"
        data-test-id="metric-change"
      >
        {{ tile.change.text }}
      </span>
      <span v-if="tile.note" class="text-caption">
        {{ tile.note }}
      </span>
      <svg
        v-if="tile.series && tile.series.length > 1"
        viewBox="0 0 100 28"
        preserveAspectRatio="none"
        class="w-full h-7 mt-1"
        aria-hidden="true"
      >
        <polyline
          :points="sparkPoints(tile.series)"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          vector-effect="non-scaling-stroke"
          :class="toneClass[tile.change?.tone || 'flat']"
        />
      </svg>
    </div>
  </div>
</template>

<script setup lang="ts">
// Headline figures side by side, each at most 16rem wide so one or two do
// not stretch across the view: each a label, its value, and optionally its
// change, a note on how it was worked out and a sparkline of the series it
// ends. A tile with rows is one group's figures, headed by the group.
defineOptions({ name: 'CMetricTiles' })

export type MetricTile = {
  key: string
  label: string
  value: string
  rows?: { label: string; value: string }[]
  change?: { text: string; tone: 'up' | 'down' | 'flat' }
  note?: string
  series?: number[]
}

defineProps<{ tiles: MetricTile[] }>()

const toneClass = {
  up: 'text-green-600 dark:text-green-400',
  down: 'text-red-600 dark:text-red-400',
  flat: 'text-muted-color',
}

// The series drawn into a 100 by 28 box, highest value at the top.
function sparkPoints(series: number[]) {
  const min = Math.min(...series)
  const max = Math.max(...series)
  const span = max - min || 1
  return series
    .map((v, i) => {
      const x = (i / (series.length - 1)) * 100
      const y = 26 - ((v - min) / span) * 24
      return `${x.toFixed(2)},${y.toFixed(2)}`
    })
    .join(' ')
}
</script>
