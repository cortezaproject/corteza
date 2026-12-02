<template>
  <CChatViewPanel :title="report.view?.module.name || ''" data-test-id="chat-view-report">
    <template #kind>
      <CTypeChip resource="compose:module" :label="t('mcpApp.view.module')" />
    </template>
    <template v-if="form !== 'total'" #aside>
      <CSegmented v-model="mode" :options="modes" size="small" test-id="chat-view-mode" />
    </template>

    <CMetricTiles v-if="form === 'total'" :tiles="tiles" />

    <CResourceTable
      v-else-if="mode === 'table'"
      :items="tableRows"
      :fields="tableFields"
      size="small"
      embedded
    />

    <div v-else class="flex flex-col gap-4 px-4 py-3" data-test-id="chat-view-chart">
      <div v-for="m in metrics" :key="m.key">
        <div v-if="metrics.length > 1 || m.key !== 'count'" class="text-xs text-muted-color mb-1">
          {{ metricTitle(m) }}
        </div>
        <div :style="{ height: chartHeight }">
          <CChart :chart="optionFor(m)" />
        </div>
      </div>
    </div>

    <template #footer>
      <span>
        {{ t('mcpApp.view.fromRecords') }}
        <template v-if="report.view?.dimension">· {{ dimensionName }}</template>
      </span>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsDark } from '../../composables/useTheme'
import CChart from '../chart/CChart.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import CSegmented from '../input/CSegmented.vue'
import CResourceTable from '../resource-table/CResourceTable.vue'
import CChatViewPanel from './CChatViewPanel.vue'
import { viewColumn } from './chatViews'
import CMetricTiles, { type MetricTile } from './CMetricTiles.vue'
import {
  type Metric,
  type Report,
  dimensionKey,
  formOf,
  formatValue,
  groupLabel,
  metricsOf,
  palette,
  tilesOf,
  unitOf,
} from './recordReport'

// What a compose_record_report returned: a chart per metric with a table
// view beside it, or headline figures for a report over the whole set or one
// asked to be drawn as metrics.
defineOptions({ name: 'CRecordReportView' })

const props = defineProps<{ report: Report }>()

const { t, locale } = useI18n()
const isDark = useIsDark()

const mode = ref<'chart' | 'table'>('chart')
const modes = computed(() => [
  { label: t('mcpApp.recordReport.chart'), value: 'chart' },
  { label: t('mcpApp.recordReport.table'), value: 'table' },
])

const metrics = computed(() => metricsOf(props.report))
const labels = computed(() =>
  props.report.rows.map(r =>
    groupLabel(r[dimensionKey], props.report, t('mcpApp.recordReport.empty')),
  ),
)
const form = computed(() => formOf(props.report, labels.value))
const dimensionName = computed(() => {
  const d = props.report.view?.dimension
  return d ? d.label || d.name : t('mcpApp.recordReport.group')
})

function metricTitle(m: Metric) {
  if (m.key === 'count') return t('mcpApp.recordReport.count')
  return m.key
}

function format(value: unknown, m: Metric) {
  return formatValue(value, unitOf(m, props.report), locale.value)
}

const tiles = computed<MetricTile[]>(() => {
  const bucket = props.report.view?.bucket || ''
  const vs = ['DATE', 'WEEK', 'MONTH', 'QUARTER', 'YEAR'].includes(bucket) ? bucket : 'other'
  const byKey = Object.fromEntries(metrics.value.map(m => [m.key, m]))
  return tilesOf(props.report).map(tile => {
    const m = byKey[tile.key]
    const out: MetricTile = { key: tile.key, label: metricTitle(m), value: format(tile.value, m) }
    if (tile.change !== undefined) {
      const pct = Math.round(tile.change * 100)
      out.change = pct
        ? {
            text: `${pct > 0 ? '▲' : '▼'} ${Math.abs(pct)}% ${t(`mcpApp.view.vsPrevious.${vs}`)}`,
            tone: pct > 0 ? 'up' : 'down',
          }
        : { text: t('mcpApp.view.noChange'), tone: 'flat' }
    }
    if (tile.series) out.series = tile.series
    return out
  })
})

// One chart per metric: metrics differ in scale and a chart has one axis.
function optionFor(m: Metric) {
  const values = props.report.rows.map(r => r[m.key] as number)
  const horizontal = form.value === 'barHorizontal'
  const category = {
    type: 'category',
    data: labels.value,
    axisTick: { show: false },
    inverse: horizontal,
  }
  const value = {
    type: 'value',
    splitLine: { lineStyle: { opacity: 0.35 } },
    axisLabel: { formatter: (v: number) => format(v, m) },
  }
  const directLabels = labels.value.length <= 12

  // Dates sit on a time axis, so uneven gaps between groups read as uneven.
  const line = form.value === 'line'
  const times = props.report.rows.map(r => r[dimensionKey] as string)

  const series = line
    ? {
        type: 'line',
        data: values.map((v, i) => [times[i], v]),
        lineStyle: { width: 2 },
        symbolSize: 8,
        showSymbol: values.length <= 30,
      }
    : {
        type: 'bar',
        data: values,
        barMaxWidth: 32,
        itemStyle: { borderRadius: horizontal ? [0, 4, 4, 0] : [4, 4, 0, 0] },
        label: {
          show: directLabels,
          position: horizontal ? 'right' : 'top',
          formatter: (p: { value: number }) => format(p.value, m),
        },
      }

  return {
    darkMode: isDark.value,
    backgroundColor: 'transparent',
    color: palette,
    grid: { left: 8, right: 24, top: 16, bottom: 8, containLabel: true },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: line ? 'line' : 'shadow' },
      valueFormatter: (v: number) => format(v, m),
    },
    xAxis: horizontal ? value : line ? { type: 'time', splitLine: { show: false } } : category,
    yAxis: horizontal ? category : value,
    series: [{ ...series, name: metricTitle(m) }],
  }
}

const chartHeight = computed(() =>
  form.value === 'barHorizontal' ? `${Math.max(160, labels.value.length * 28 + 40)}px` : '220px',
)

const tableFields = computed(() => [
  viewColumn('group', dimensionName.value),
  ...metrics.value.map(m => viewColumn(m.key, metricTitle(m), true)),
])
const tableRows = computed(() =>
  props.report.rows.map((r, i) => ({
    _dataKey: String(i),
    group: labels.value[i],
    ...Object.fromEntries(metrics.value.map(m => [m.key, format(r[m.key], m)])),
  })),
)
</script>
