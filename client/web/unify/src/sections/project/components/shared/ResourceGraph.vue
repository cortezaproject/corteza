<template>
  <div class="flex flex-col gap-3" :data-test-id="testId">
    <div class="flex flex-wrap gap-2">
      <button
        v-for="k in kindCounts"
        :key="k.kind"
        type="button"
        class="rounded-md border border-surface px-2 py-1 flex items-center gap-2 text-xs transition-opacity hover:border-primary"
        :class="hidden.has(k.kind) ? 'opacity-40' : ''"
        :aria-pressed="!hidden.has(k.kind)"
        :title="$t('project.console.graph.chipTitle')"
        :data-test-id="`${testId}-chip-${k.kind}`"
        @click="toggleKind(k.kind)"
      >
        <span class="w-2.5 h-2.5 rounded-sm" :style="{ background: kindColor(k.kind) }" />
        <span class="font-semibold text-color">{{ k.count }}</span>
        <span class="text-muted-color">{{ $t(`project.console.graph.kinds.${k.kind}`) }}</span>
      </button>
    </div>
    <div
      ref="canvas"
      class="w-full rounded-lg border border-surface bg-emphasis/40"
      :style="{ height }"
      role="img"
      :aria-label="$t('project.console.graph.aria', { count: nodes.length })"
      :data-test-id="`${testId}-canvas`"
    />
  </div>
</template>

<script setup>
import { useIsDark } from '@planetcrust/human-vue'
import { GraphChart } from 'echarts/charts'
import { TooltipComponent } from 'echarts/components'
import { init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

use([CanvasRenderer, GraphChart, TooltipComponent])

// A project's resources and the links between them, laid out by a force
// simulation once per set of nodes and then held: ticking, filtering or a
// theme change restyles the nodes but never moves them. Chips count each kind
// and show or hide it. With `selectable`, a click on a node emits `toggle`
// and the nodes in `selected` (keys "<kind>:<id>") stand out.
const props = defineProps({
  nodes: { type: Array, required: true },
  edges: { type: Array, default: () => [] },
  selectable: { type: Boolean, default: false },
  selected: { type: Object, default: () => new Set() },
  height: { type: String, default: '28rem' },
  testId: { type: String, default: 'resource-graph' },
})

const emit = defineEmits(['toggle'])

const { t } = useI18n()
const isDark = useIsDark()
const canvas = ref(null)
let chart = null
let resize = null

// Kind colours for the canvas, which cannot read utility classes: the
// 600 and 400 steps of each kind's hue.
const KIND_COLORS = {
  indigo: ['#4f46e5', '#818cf8'],
  blue: ['#2563eb', '#60a5fa'],
  teal: ['#0d9488', '#2dd4bf'],
  orange: ['#ea580c', '#fb923c'],
  amber: ['#d97706', '#fbbf24'],
  violet: ['#7c3aed', '#a78bfa'],
  red: ['#dc2626', '#f87171'],
  emerald: ['#059669', '#34d399'],
  slate: ['#475569', '#94a3b8'],
}
const hueOf = kind => props.nodes.find(n => n.kind === kind)?.hue || 'slate'
const kindColor = kind => (KIND_COLORS[hueOf(kind)] || KIND_COLORS.slate)[isDark.value ? 1 : 0]

const cssVar = (name, fallback) =>
  getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback

const keyOf = n => `${n.kind}:${n.id}`

const hidden = ref(new Set())
const toggleKind = kind => {
  const next = new Set(hidden.value)
  next.has(kind) ? next.delete(kind) : next.add(kind)
  hidden.value = next
}

const kindCounts = computed(() => {
  const counts = new Map()
  for (const n of props.nodes) counts.set(n.kind, (counts.get(n.kind) || 0) + 1)
  return [...counts].map(([kind, count]) => ({ kind, count }))
})

const shownNodes = computed(() => props.nodes.filter(n => !hidden.value.has(n.kind)))

const degree = computed(() => {
  const d = new Map()
  for (const e of props.edges) {
    d.set(e.source, (d.get(e.source) || 0) + 1)
    d.set(e.target, (d.get(e.target) || 0) + 1)
  }
  return d
})

// Positions by node key, from the last force run; held until the node set
// changes.
let positions = null
let laidOutFor = ''

const nodeData = (all = false) => {
  const text = cssVar('--p-text-color', isDark.value ? '#e4e4e7' : '#27272a')
  const ring = cssVar('--p-primary-color', '#6d28d9')
  return (all ? props.nodes : shownNodes.value).map(n => {
    const key = keyOf(n)
    const on = !props.selectable || props.selected.has(key)
    const at = positions?.[key]
    return {
      id: key,
      name: n.name,
      kindLabel: t(`project.console.graph.kinds.${n.kind}`),
      symbol: 'roundRect',
      symbolSize: 20 + Math.min(16, (degree.value.get(n.id) || 0) * 3),
      ...(at ? { x: at[0], y: at[1], fixed: true } : {}),
      itemStyle: {
        color: kindColor(n.kind),
        opacity: on ? 1 : 0.45,
        borderColor: props.selectable && on ? ring : 'transparent',
        borderWidth: props.selectable && on ? 3 : 0,
      },
      label: {
        show: true,
        position: 'bottom',
        color: text,
        fontSize: 11,
        fontWeight: props.selectable && on ? 700 : 400,
        width: 120,
        overflow: 'break',
      },
    }
  })
}

const edgeData = (all = false) => {
  const shown = new Set((all ? props.nodes : shownNodes.value).map(n => n.id))
  const byId = new Map(props.nodes.map(n => [n.id, n]))
  const ring = cssVar('--p-primary-color', '#6d28d9')
  const muted = cssVar('--p-content-border-color', isDark.value ? '#3f3f46' : '#d4d4d8')
  return props.edges
    .filter(e => shown.has(e.source) && shown.has(e.target))
    .map(e => {
      const a = byId.get(e.source)
      const b = byId.get(e.target)
      const on = props.selectable && props.selected.has(keyOf(a)) && props.selected.has(keyOf(b))
      return {
        source: keyOf(a),
        target: keyOf(b),
        lineStyle: { color: on ? ring : muted, width: on ? 2 : 1.2, opacity: 1 },
      }
    })
}

const series = (layout, all = false) => ({
  type: 'graph',
  layout,
  roam: true,
  draggable: false,
  edgeSymbol: ['none', 'arrow'],
  edgeSymbolSize: 6,
  force: { repulsion: 1600, edgeLength: [120, 220], gravity: 0.03, layoutAnimation: false },
  data: nodeData(all),
  links: edgeData(all),
})

const tooltip = {
  formatter: p => (p.dataType === 'node' ? `${p.data.kindLabel}: ${p.data.name}` : ''),
}

// Runs the force layout over every node, hidden kinds included, and pins the
// result.
const layOut = () => {
  positions = null
  chart.setOption({ animation: false, tooltip, series: [series('force', true)] }, true)
  const data = chart.getModel().getSeriesByIndex(0)?.getData()
  if (!data) return
  positions = {}
  props.nodes.forEach((n, i) => {
    const l = data.getItemLayout(i)
    if (l) positions[keyOf(n)] = [l[0], l[1]]
  })
  laidOutFor = props.nodes.map(keyOf).sort().join(',')
  chart.setOption({ series: [series('none')] })
}

const render = () => {
  if (!chart) return
  const forNodes = props.nodes.map(keyOf).sort().join(',')
  if (!positions || forNodes !== laidOutFor) return layOut()
  chart.setOption({ series: [series('none')] })
}

onMounted(() => {
  chart = init(canvas.value)
  chart.on('click', p => {
    if (!props.selectable || p.dataType !== 'node') return
    const node = props.nodes.find(n => keyOf(n) === p.data.id)
    if (node) emit('toggle', node)
  })
  resize = new ResizeObserver(() => chart?.resize())
  resize.observe(canvas.value)
  render()
})

onBeforeUnmount(() => {
  resize?.disconnect()
  chart?.dispose()
  chart = null
})

watch(() => [props.nodes, props.edges], render)
watch(() => [props.selected, hidden.value, isDark.value], render)
</script>
