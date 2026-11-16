<template>
  <v-chart
    :key="generation"
    ref="chartRef"
    dir="ltr"
    :theme="theme"
    manual-update
    autoresize
    class="w-full h-full overflow-hidden"
  />
</template>

<script setup>
import { computed, nextTick, ref, watch, onMounted, onBeforeUnmount } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import {
  BarChart,
  LineChart,
  PieChart,
  ScatterChart,
  RadarChart,
  FunnelChart,
  GaugeChart,
} from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DatasetComponent,
  ToolboxComponent,
  DataZoomComponent,
} from 'echarts/components'
import VChart from 'vue-echarts'

use([
  CanvasRenderer,
  BarChart,
  LineChart,
  PieChart,
  ScatterChart,
  RadarChart,
  FunnelChart,
  GaugeChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent,
  DatasetComponent,
  ToolboxComponent,
  DataZoomComponent,
])

const props = defineProps({
  chart: {
    type: Object,
    required: true,
  },
  // Rebuild from each new option instead of merging into the last one, for an
  // option whose components come and go wholesale (a custom chart's).
  replace: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['error'])

const chartRef = ref(null)
// Bumped to swap in a fresh echarts instance: one whose setOption threw is left
// mid-process and refuses every option, and every resize, after it.
const generation = ref(0)
let remounting = false

// Left to itself, vue-echarts diffs the option and puts every top-level array
// that lost an entry into replaceMerge. `color` is one — the palette, not a
// list of components — and echarts refuses it, then reports the update after it
// as arriving mid-process. Naming the component arrays here keeps the replace a
// rebuilt option needs and keeps the palette out of it.
const updateOptions = computed(() =>
  props.replace ? { notMerge: true } : { replaceMerge: ['series', 'xAxis', 'yAxis'] },
)

const theme = computed(() => {
  const { darkMode } = props.chart || {}
  return darkMode ? 'dark' : 'light'
})

// echarts draws inside setOption, so an option it cannot draw (a map series
// whose map is not registered) throws here. The error goes to the `error`
// listener instead of escaping as an uncaught page error.
async function draw() {
  if (remounting) {
    remounting = false
    await nextTick()
  }

  const vchart = chartRef.value
  if (!vchart?.chart || !props.chart) return

  try {
    vchart.setOption(props.chart, updateOptions.value)
  } catch (e) {
    remounting = true
    generation.value++
    emit('error', e)
  }
}

watch(() => props.chart, draw, { deep: true })

onMounted(draw)

onBeforeUnmount(() => {
  if (chartRef.value) {
    chartRef.value.dispose()
  }
})
</script>
