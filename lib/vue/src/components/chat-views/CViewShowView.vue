<template>
  <CChatViewPanel :title="spec.title || ''" data-test-id="chat-view-show">
    <CMetricTiles v-if="spec.kind === 'metrics'" :tiles="tiles" />

    <CResourceTable
      v-else-if="spec.kind === 'table'"
      :items="tableRows"
      :fields="tableFields"
      size="small"
      embedded
      scrollable
      scroll-height="24rem"
    />

    <div v-else class="px-4 py-3" :style="{ height: '240px' }" data-test-id="chat-view-chart">
      <CChart :chart="chartOption" />
    </div>

    <template #footer>
      <CPill tone="violet" data-test-id="chat-view-assistant">
        {{ t('mcpApp.view.assistantFigures') }}
      </CPill>
      <span>{{ t('mcpApp.view.assistantFiguresNote') }}</span>
    </template>
  </CChatViewPanel>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useIsDark } from '../../composables/useTheme'
import CChart from '../chart/CChart.vue'
import CPill from '../chip/CPill.vue'
import CResourceTable from '../resource-table/CResourceTable.vue'
import CChatViewPanel from './CChatViewPanel.vue'
import CMetricTiles, { type MetricTile } from './CMetricTiles.vue'
import { palette } from './recordReport'
import { viewColumn } from './chatViews'
import { type ShowSpec, cellText, isNumberColumn } from './viewShow'

// A table, chart or metrics the assistant drew from figures it supplied,
// marked as its own so they are never mistaken for figures read from a
// record.
defineOptions({ name: 'CViewShowView' })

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

const tableFields = computed(() =>
  (props.spec.columns ?? []).map(c =>
    viewColumn(c.key, c.label || c.key, isNumberColumn(props.spec.rows ?? [], c.key)),
  ),
)
const tableRows = computed(() =>
  (props.spec.rows ?? []).map((r, i) => ({
    _dataKey: String(i),
    ...Object.fromEntries(
      (props.spec.columns ?? []).map(c => [c.key, cellText(r[c.key], locale.value)]),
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
    color: palette,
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

  return {
    ...base,
    grid: { left: 8, right: 24, top: 16, bottom: series.length > 1 ? 32 : 8, containLabel: true },
    xAxis: { type: 'category', data: labels, axisTick: { show: false } },
    yAxis: { type: 'value', splitLine: { lineStyle: { opacity: 0.35 } } },
    series: series.map(s => ({
      type,
      name: s.name,
      data: s.values,
      ...(type === 'bar'
        ? { barMaxWidth: 32, itemStyle: { borderRadius: [4, 4, 0, 0] } }
        : { lineStyle: { width: 2 } }),
    })),
  }
})
</script>
