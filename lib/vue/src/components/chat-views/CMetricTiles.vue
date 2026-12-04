<template>
  <div class="flex flex-wrap gap-px overflow-hidden" data-test-id="metric-tiles">
    <div
      v-for="tile in tiles"
      :key="tile.key"
      class="flex flex-col gap-0.5 px-4 py-3 min-w-0 shadow-[0_0_0_1px_var(--p-content-border-color)]"
      :style="{ flex: tileFlex(tiles.length, grouped) }"
      data-test-id="metric-tile"
    >
      <template v-if="tile.rows">
        <span
          class="text-xs font-semibold whitespace-normal break-words"
          data-test-id="metric-group"
        >
          <CLinkChip
            v-if="tile.chip"
            :kind="tile.chip.kind"
            :label="tile.label"
            :readable="tile.chip.readable"
            :url="tile.chip.url"
            compact
            @open="emit('open', $event)"
          />
          <template v-else>{{ tile.label }}</template>
        </span>
        <div class="grid grid-cols-[minmax(0,1fr)_auto] items-baseline gap-x-3">
          <template v-for="row in tile.rows" :key="row.label">
            <span class="text-caption whitespace-normal break-words">{{ row.label }}</span>
            <span class="font-semibold tabular-nums whitespace-nowrap text-end">
              {{ row.value }}
            </span>
          </template>
        </div>
      </template>
      <template v-else>
        <span class="text-caption whitespace-normal break-words">{{ tile.label }}</span>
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
        class="w-full h-7 mt-1 overflow-visible"
        :class="toneClass[tile.change?.tone || 'flat']"
        aria-hidden="true"
      >
        <polyline
          :points="sparkPoints(tile.series).join(' ')"
          fill="none"
          stroke="currentColor"
          stroke-width="1.6"
          vector-effect="non-scaling-stroke"
        />
        <line
          v-bind="endPoint(tile.series)"
          stroke="currentColor"
          stroke-width="5"
          stroke-linecap="round"
          vector-effect="non-scaling-stroke"
          data-test-id="metric-spark-end"
        />
      </svg>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import CLinkChip from '../chip/CLinkChip.vue'
import { PILL_MEANINGS } from '../chip/pillTones'
import { hue } from '../../utils/hues'
import { tileFlex } from './metricTiles'

// Headline figures side by side, each a label, its value, and optionally its
// change, a note on how it was worked out and a sparkline of the series it
// ends, the line's last point marked. A tile with rows is one group's
// figures, headed by the group (a compact link chip for a referenced record
// or person, opened through `open`), each value right of its label. The
// tiles fill the width the frame gives them (`tilesWidth`): a few to a row,
// one to a row in a narrow reply.
defineOptions({ name: 'CMetricTiles' })

export type MetricTile = {
  key: string
  label: string
  value: string
  rows?: { label: string; value: string }[]
  // A group tile's record or person: its kind, whether the reader may read
  // it and where it opens.
  chip?: { kind: string; readable: boolean; url?: string }
  change?: { text: string; tone: 'up' | 'down' | 'flat' }
  note?: string
  series?: number[]
}

const props = defineProps<{ tiles: MetricTile[] }>()
const emit = defineEmits<{ open: [url: string] }>()

const grouped = computed(() => props.tiles.some(t => t.rows))

const toneClass = {
  up: hue(PILL_MEANINGS.positive).text,
  down: hue(PILL_MEANINGS.negative).text,
  flat: 'text-muted-color',
}

// The series drawn into a 100 by 28 box, highest value at the top.
function sparkPoints(series: number[]) {
  const min = Math.min(...series)
  const max = Math.max(...series)
  const span = max - min || 1
  return series.map((v, i) => {
    const x = (i / (series.length - 1)) * 100
    const y = 26 - ((v - min) / span) * 24
    return `${x.toFixed(2)},${y.toFixed(2)}`
  })
}

// The line's last point as a dot: a round-capped stroke too short to show as
// a line, so the stretched box does not squash it.
function endPoint(series: number[]) {
  const [x, y] = sparkPoints(series).at(-1)!.split(',').map(Number)
  return { x1: x - 0.01, y1: y, x2: x, y2: y }
}
</script>
