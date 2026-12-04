<template>
  <CChatViewPanel
    :title="report.view?.chart?.name || report.view?.module.name || ''"
    :style="figures ? tilesWidth(tiles.length) : undefined"
    data-test-id="chat-view-report"
  >
    <template #kind>
      <CTypeChip
        v-if="report.view?.chart"
        resource="compose:chart"
        :label="t('mcpApp.view.chart')"
      />
      <CTypeChip v-else resource="compose:module" :label="t('mcpApp.view.module')" />
    </template>
    <template v-if="!figures" #aside>
      <CSegmented v-model="mode" :options="modes" size="medium" test-id="chat-view-mode" />
    </template>

    <CMetricTiles v-if="figures" :tiles="tiles" @open="emit('open', $event)" />

    <CResourceTable
      v-else-if="mode === 'table'"
      :items="tableRows"
      :fields="tableFields"
      size="small"
      embedded
      :pt="VIEW_TABLE_PT"
    >
      <template #body-group="{ data }">
        <CLinkChip
          v-if="data._chip"
          :kind="data._chip.kind"
          :label="data.group"
          :readable="data._chip.readable"
          :url="data._chip.url"
          compact
          @open="emit('open', $event)"
        />
        <span v-else>{{ data.group }}</span>
      </template>
    </CResourceTable>

    <div v-else class="flex flex-col gap-4 px-4 py-3" data-test-id="chat-view-chart">
      <div v-for="m in metrics" :key="m.key">
        <div class="h-0 w-[28rem] max-w-full" aria-hidden="true" />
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
        <template v-if="figuresPeriod">{{ figuresPeriod }} ·</template>
        {{ t('mcpApp.view.fromRecords') }}
        <template v-if="report.view?.dimension">· {{ dimensionName }}</template>
      </span>
      <a
        v-if="chartUrl"
        :href="chartUrl"
        target="_blank"
        rel="noopener noreferrer"
        class="ms-auto text-primary font-medium no-underline hover:underline"
        data-test-id="chat-view-open-chart"
        @click.prevent="emit('open', chartUrl)"
      >
        {{ t('mcpApp.view.openChart') }} ↗
      </a>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsDark } from '../../composables/useTheme'
import { linkKindKey } from '../../utils/links'
import CLinkChip from '../chip/CLinkChip.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import CSegmented from '../input/CSegmented.vue'
import CResourceTable from '../resource-table/CResourceTable.vue'
import CChatViewPanel from './CChatViewPanel.vue'
import { VIEW_TABLE_PT, viewColumn } from './chatViews'
import CMetricTiles, { type MetricTile } from './CMetricTiles.vue'
import { tilesWidth } from './metricTiles'
import {
  type Metric,
  type Report,
  type Tile,
  dimensionKey,
  formOf,
  formatValue,
  groupChip,
  groupLabel,
  groupTilesOf,
  isCount,
  isTimeAxis,
  metricTitleOf,
  metricsOf,
  oneSeriesColor,
  periodLabel,
  previousLabel,
  tilesOf,
  unitOf,
} from './recordReport'

// What a compose_record_report returned: a chart per metric with a table
// view beside it, or headline figures for a report over the whole set or one
// asked to be drawn as metrics: the latest date bucket's, or a tile per group.
defineOptions({ name: 'CRecordReportView' })

const CChart = defineAsyncComponent(() => import('../chart/CChart.vue'))

const props = defineProps<{ report: Report }>()
const emit = defineEmits<{ open: [url: string] }>()

const { t, te, locale } = useI18n()
const isDark = useIsDark()

const mode = ref<'chart' | 'table'>(props.report.view?.display === 'table' ? 'table' : 'chart')
const chartUrl = computed(() => props.report.view?.chart?.url || '')
const modes = computed(() => [
  { label: t('mcpApp.recordReport.chart'), value: 'chart' },
  { label: t('mcpApp.recordReport.table'), value: 'table' },
])

const metrics = computed(() => metricsOf(props.report))
const bucket = computed(() => props.report.view?.bucket || '')
const labels = computed(() => props.report.rows.map(r => label(r[dimensionKey])))
const form = computed(() => formOf(props.report, labels.value))
const figures = computed(() => form.value === 'total' || form.value === 'groups')
const dimensionName = computed(() => {
  const d = props.report.view?.dimension
  if (!d) return t('mcpApp.recordReport.group')
  const system = `mcpApp.view.systemField.${d.name}`
  return d.label || (te(system) ? t(system) : d.name)
})

// A group as a person reads it: a date bucket by its name, anything else by
// its option text or referenced name, a record or person the reader may not
// read by its kind.
function label(value: unknown) {
  if (bucket.value && value !== null && value !== undefined && value !== '')
    return periodLabel(value, bucket.value, t, locale.value)
  return groupLabel(value, props.report, t('mcpApp.recordReport.empty'), hiddenWord.value)
}

// What a Record or User group the reader may not read is called: its kind.
const hiddenWord = computed(() => {
  const key = linkKindKey(
    props.report.view?.dimension?.kind === 'User' ? 'system:user' : 'compose:record',
  )
  return te(key) ? t(key) : t('messaging.links.kinds.other')
})

// A group's chip, without one for a date bucket.
function chipOf(value: unknown) {
  return bucket.value ? undefined : groupChip(value, props.report)
}

function metricTitle(m: Metric) {
  return metricTitleOf(m, t)
}

function format(value: unknown, m: Metric) {
  return formatValue(value, unitOf(m, props.report), locale.value)
}

const tiles = computed<MetricTile[]>(() => {
  const byKey = Object.fromEntries(metrics.value.map(m => [m.key, m]))
  if (form.value === 'groups')
    return groupTilesOf(props.report).map((g, i) => ({
      key: String(i),
      label: label(g.group),
      chip: chipOf(g.group),
      value: '',
      rows: g.values.map(v => ({
        label: metricTitle(byKey[v.key]),
        value: format(v.value, byKey[v.key]),
      })),
    }))

  return tilesOf(props.report).map(tile => {
    const m = byKey[tile.key]
    const out: MetricTile = {
      key: tile.key,
      label: metricTitle(m),
      value: format(tile.value, m),
    }
    const change = changeOf(tile, m)
    if (change) out.change = change
    if (tile.series) out.series = tile.series
    return out
  })
})

// The bucket the figures are for, said once beneath them.
const figuresPeriod = computed(() => {
  if (!figures.value || form.value === 'groups') return ''
  const period = tilesOf(props.report).find(tile => tile.period !== undefined)?.period
  return period === undefined ? '' : label(period)
})

// A figure's change against the bucket before: a count by the difference,
// anything else by percent ("▲ 3 vs October", "▼ 8% vs October").
function changeOf(tile: Tile, m: Metric): MetricTile['change'] {
  if (tile.previous === undefined) return undefined
  const period = previousLabel(tile.previousPeriod, tile.period, bucket.value, t, locale.value)
  const last = Number(tile.value) || 0
  const vs = t('mcpApp.view.vsPeriod', { period })
  const signed = (d: number, text: string) =>
    d === 0
      ? { text: `— ${t('mcpApp.view.noChange')}`, tone: 'flat' as const }
      : { text: `${d > 0 ? '▲' : '▼'} ${text}`, tone: d > 0 ? ('up' as const) : ('down' as const) }

  if (isCount(m)) {
    const d = last - tile.previous
    return signed(d, `${format(Math.abs(d), m)} ${vs}`)
  }
  if (tile.fromZero) return signed(last, t('mcpApp.view.fromZero', { period }, last > 0 ? 1 : 2))
  const pct = Math.round((tile.change ?? 0) * 100)
  return signed(pct, `${Math.abs(pct)}% ${vs}`)
}

// One chart per metric: metrics differ in scale and a chart has one axis.
function optionFor(m: Metric) {
  const values = props.report.rows.map(r => r[m.key] as number)
  const horizontal = form.value === 'barHorizontal'
  const category: Record<string, unknown> = {
    type: 'category',
    data: labels.value,
    axisTick: { show: false },
    inverse: horizontal,
  }
  const value = {
    type: 'value',
    minInterval: isCount(m) ? 1 : undefined,
    splitLine: { lineStyle: { opacity: 0.35 } },
    axisLabel: { formatter: (v: number) => format(v, m), hideOverlap: true },
  }
  const directLabels = labels.value.length <= 12
  // Room past the longest bar for its value, which the grid does not count.
  const valueRoom = directLabels
    ? Math.max(24, ...values.map(v => format(v, m).length * 7 + 12))
    : 24

  // Dates sit on a time axis, so uneven gaps between groups read as uneven,
  // ticked no closer than one bucket apart. Every other group is a category
  // whose label is never skipped.
  const line = form.value === 'line'
  const time = line && isTimeAxis(props.report)
  const times = props.report.rows.map(r => r[dimensionKey] as string)
  const timeAxis = {
    type: 'time',
    minInterval: bucketSpan[bucket.value],
    splitLine: { show: false },
    axisLabel: { hideOverlap: true },
  }
  category.axisLabel = horizontal
    ? { interval: 0, width: 160, overflow: 'break' }
    : { interval: 0, hideOverlap: false }

  const series = line
    ? {
        type: 'line',
        data: time ? values.map((v, i) => [times[i], v]) : values,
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
    color: [oneSeriesColor],
    grid: { left: 8, right: horizontal ? valueRoom : 24, top: 20, bottom: 8, containLabel: true },
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: line ? 'line' : 'shadow' },
      valueFormatter: (v: number) => format(v, m),
    },
    xAxis: horizontal ? value : time ? timeAxis : category,
    yAxis: horizontal ? category : value,
    series: [{ ...series, name: metricTitle(m) }],
  }
}

// The least time between two ticks of a date bucket's axis.
const day = 864e5
const bucketSpan: Record<string, number> = { DATE: day, MONTH: 28 * day, YEAR: 365 * day }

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
    _chip: chipOf(r[dimensionKey]),
    group: labels.value[i],
    ...Object.fromEntries(metrics.value.map(m => [m.key, format(r[m.key], m)])),
  })),
)
</script>
