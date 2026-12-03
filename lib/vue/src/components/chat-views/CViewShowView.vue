<template>
  <CChatViewPanel
    :title="spec.title || ''"
    :style="spec.kind === 'metrics' ? tilesWidth(tiles.length) : undefined"
    data-test-id="chat-view-show"
  >
    <template #kind>
      <CTypeChip
        resource="system:agent"
        :label="t('mcpApp.view.assistantFigures')"
        data-test-id="chat-view-assistant"
      />
    </template>
    <CMetricTiles v-if="spec.kind === 'metrics'" :tiles="tiles" />

    <CResourceTable
      v-else-if="spec.kind === 'table'"
      :items="tableRows"
      :fields="tableFields"
      size="small"
      embedded
      scrollable
      scroll-height="24rem"
      :pt="VIEW_TABLE_PT"
    />

    <div v-else class="px-4 py-3" data-test-id="chat-view-chart">
      <div class="h-0 w-[28rem] max-w-full" aria-hidden="true" />
      <div :style="{ height: chartHeight }">
        <CChart :chart="chartOption" />
      </div>
    </div>

    <template #footer>
      <span>{{ t('mcpApp.view.assistantFiguresNote') }}</span>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import { computed, defineAsyncComponent } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsDark } from '../../composables/useTheme'
import CTypeChip from '../chip/CTypeChip.vue'
import CResourceTable from '../resource-table/CResourceTable.vue'
import CChatViewPanel from './CChatViewPanel.vue'
import CMetricTiles, { type MetricTile } from './CMetricTiles.vue'
import { tilesWidth } from './metricTiles'
import { categoryForm, oneSeriesColor, palette } from './recordReport'
import { VIEW_TABLE_PT, viewColumn } from './chatViews'
import { type ShowSpec, cellText, isNumberColumn } from './viewShow'

// A table, chart or metrics the assistant drew from figures it supplied,
// marked as its own so they are never mistaken for figures read from a
// record.
defineOptions({ name: 'CViewShowView' })

const CChart = defineAsyncComponent(() => import('../chart/CChart.vue'))

const props = defineProps<{ spec: ShowSpec }>()

const { t, locale } = useI18n()
const isDark = useIsDark()

const tiles = computed<MetricTile[]>(() =>
  (props.spec.metrics ?? []).map((m, i) => ({
    key: String(i),
    label: m.label,
    value: m.value,
    note: m.note,
  })),
)

// A true or false cell reads in the interface language.
const yesNo = computed(() => ({ yes: t('mcpApp.view.yes'), no: t('mcpApp.view.no') }))

const tableFields = computed(() =>
  (props.spec.columns ?? []).map(c =>
    viewColumn(c.key, c.label || c.key, isNumberColumn(props.spec.rows ?? [], c.key)),
  ),
)
const tableRows = computed(() =>
  (props.spec.rows ?? []).map((r, i) => ({
    _dataKey: String(i),
    ...Object.fromEntries(
      (props.spec.columns ?? []).map(c => [c.key, cellText(r[c.key], locale.value, yesNo.value)]),
    ),
  })),
)

const chartOption = computed(() => {
  const type = props.spec.chartType || 'bar'
  const labels = props.spec.labels ?? []
  const series = props.spec.series ?? []
  const base = {
    darkMode: isDark.value,
    backgroundColor: 'transparent',
    color: type !== 'pie' && series.length === 1 ? [oneSeriesColor] : palette,
    tooltip: { trigger: type === 'pie' ? 'item' : 'axis' },
    legend: series.length > 1 || type === 'pie' ? { bottom: 0 } : undefined,
  }

  if (type === 'pie') {
    return {
      ...base,
      series: [
        {
          type: 'pie',
          radius: ['40%', '70%'],
          data: labels.map((name, i) => ({ name, value: series[0]?.values[i] })),
        },
      ],
    }
  }

  // Bars lie on their side when a label is long or there are many; no
  // category label is ever skipped.
  const horizontal = horizontalBars.value
  const category = {
    type: 'category',
    data: labels,
    axisTick: { show: false },
    inverse: horizontal,
    axisLabel: horizontal
      ? { interval: 0, width: 160, overflow: 'break' }
      : { interval: 0, hideOverlap: false },
  }
  const value = {
    type: 'value',
    splitLine: { lineStyle: { opacity: 0.35 } },
    axisLabel: { hideOverlap: true },
  }

  return {
    ...base,
    grid: { left: 8, right: 24, top: 16, bottom: series.length > 1 ? 32 : 8, containLabel: true },
    xAxis: horizontal ? value : category,
    yAxis: horizontal ? category : value,
    series: series.map(s => ({
      type,
      name: s.name,
      data: s.values,
      ...(type === 'bar'
        ? {
            barMaxWidth: 32,
            itemStyle: { borderRadius: horizontal ? [0, 4, 4, 0] : [4, 4, 0, 0] },
          }
        : { lineStyle: { width: 2 } }),
    })),
  }
})

const horizontalBars = computed(
  () =>
    (props.spec.chartType || 'bar') === 'bar' &&
    categoryForm(props.spec.labels ?? []) === 'barHorizontal',
)

// A chart on its side grows with its bars.
const chartHeight = computed(() => {
  if (!horizontalBars.value) return '240px'
  const bars = (props.spec.labels?.length ?? 0) * Math.max(1, props.spec.series?.length ?? 1)
  return `${Math.max(160, bars * 28 + 56)}px`
})
</script>
