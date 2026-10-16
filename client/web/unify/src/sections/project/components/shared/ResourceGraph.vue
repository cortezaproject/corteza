<template>
  <div class="flex flex-col gap-3" :class="{ 'h-full': fill }" :data-test-id="testId">
    <div v-if="filters" class="flex flex-wrap gap-2">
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
      :class="{ 'flex-1 min-h-0': fill }"
      :style="fill ? {} : { height }"
      role="img"
      :aria-label="$t('project.console.graph.aria', { count: nodes.length })"
      :data-test-id="`${testId}-canvas`"
    />
  </div>
</template>

<script setup>
import { hue, useIsDark } from '@planetcrust/human-vue'
import { GraphChart } from 'echarts/charts'
import { TooltipComponent } from 'echarts/components'
import { init, use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { labelWidth, spread } from '../../utils/graphSpread'
import { kindTileUri, TILE_SIZE } from '../../utils/kindTile'

use([CanvasRenderer, GraphChart, TooltipComponent])

// A project's resources and the links between them, laid out by a force
// simulation once per set of nodes and size of box and then held: ticking,
// filtering or a theme change restyles the nodes but never moves them. Each
// node is its kind's tile (`icon`, `hue`) with its name beside it. Chips count each kind
// and show or hide it, unless `filters` is off. With `selectable`, a click on a node emits `toggle`
// and the nodes in `selected` (keys "<kind>:<id>") are ringed.
const props = defineProps({
  nodes: { type: Array, required: true },
  edges: { type: Array, default: () => [] },
  selectable: { type: Boolean, default: false },
  selected: { type: Object, default: () => new Set() },
  height: { type: String, default: '28rem' },
  // Takes the height of its container instead of `height`.
  fill: { type: Boolean, default: false },
  // Shows only the nodes in `selected`, in the places the whole layout gave
  // them.
  onlySelected: { type: Boolean, default: false },
  // The kind chips that count and filter the nodes.
  filters: { type: Boolean, default: true },
  testId: { type: String, default: 'resource-graph' },
})

const emit = defineEmits(['toggle'])

const { t } = useI18n()
const isDark = useIsDark()
const canvas = ref(null)
let chart = null
let resize = null

// A kind's colour, from its hue: canvas cannot read utility classes.
const hueOf = kind => props.nodes.find(n => n.kind === kind)?.hue || 'slate'
const kindColor = kind => hue(hueOf(kind)).stroke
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

const shownNodes = computed(() =>
  props.nodes.filter(
    n => !hidden.value.has(n.kind) && (!props.onlySelected || props.selected.has(keyOf(n))),
  ),
)

// Positions by node key, from the last force run; held until the node set
// changes.
let positions = null
let laidOutFor = ''
// Two invisible corners widening the held layout to the box's proportions:
// echarts fits a layout to the box per axis, so one grown taller or wider
// than the box would squash the tiles.
let corners = []

const cornersFor = (pos, width, height) => {
  const at = Object.values(pos)
  const [x0, x1] = [Math.min(0, ...at.map(p => p[0])), Math.max(width, ...at.map(p => p[0]))]
  const [y0, y1] = [Math.min(0, ...at.map(p => p[1])), Math.max(height, ...at.map(p => p[1]))]
  const ratio = width / height
  const [w, h] = [x1 - x0, y1 - y0]
  const [padX, padY] = w / h < ratio ? [(h * ratio - w) / 2, 0] : [0, (w / ratio - h) / 2]
  const corner = (id, x, y) => ({
    id,
    x,
    y,
    fixed: true,
    symbolSize: 0,
    visible: false,
    silent: true,
    label: { show: false },
    tooltip: { show: false },
  })
  return [corner('\u0000tl', x0 - padX, y0 - padY), corner('\u0000br', x1 + padX, y1 + padY)]
}

// Every node is drawn, so the drawing keeps its scale; a node filtered out is
// invisible and inert rather than gone.
const nodeData = (all = false) => {
  const text = cssVar('--p-text-color', isDark.value ? '#e4e4e7' : '#27272a')
  const muted = cssVar('--p-text-muted-color', isDark.value ? '#a1a1aa' : '#52525b')
  const ring = cssVar('--p-primary-color', '#6d28d9')
  const shown = new Set(shownNodes.value.map(keyOf))
  return props.nodes.map(n => {
    const key = keyOf(n)
    const on = props.selectable && props.selected.has(key)
    const visible = all || shown.has(key)
    const at = positions?.[key]
    return {
      id: key,
      name: n.name,
      visible,
      itemStyle: { opacity: visible ? 1 : 0 },
      tooltip: { show: visible },
      kindLabel: t(`project.console.graph.kinds.${n.kind}`),
      symbol: `image://${kindTileUri(n.icon, kindColor(n.kind), on ? ring : '')}`,
      symbolSize: TILE_SIZE,
      ...(at ? { x: at[0], y: at[1], fixed: true } : {}),
      label: {
        show: visible,
        position: 'right',
        distance: 4,
        color: on || !props.selectable ? text : muted,
        fontSize: 12.5,
        fontWeight: on ? 600 : 400,
        width: 150,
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

// Room kept around the held layout: names sit right of their tiles.
const MARGIN = { left: 32, right: 170, top: 32, bottom: 32 }

const series = (layout, all = false) => ({
  type: 'graph',
  layout,
  ...(layout === 'none' ? MARGIN : {}),
  roam: true,
  draggable: false,
  edgeSymbol: ['none', 'arrow'],
  edgeSymbolSize: 6,
  force: { repulsion: 1600, edgeLength: [120, 220], gravity: 0.03, layoutAnimation: false },
  data: layout === 'none' ? nodeData(all).concat(corners) : nodeData(all),
  links: edgeData(all),
})

const tooltip = {
  formatter: p =>
    p.dataType === 'node' && p.data.visible ? `${p.data.kindLabel}: ${p.data.name}` : '',
}

// Runs the force layout over every node, hidden kinds included, spreads it so
// no tile or name covers another, and pins the result.
const layOut = () => {
  positions = null
  chart.setOption({ animation: false, tooltip, series: [series('force', true)] }, true)
  const data = chart.getModel().getSeriesByIndex(0)?.getData()
  if (!data) return
  const placed = []
  props.nodes.forEach((n, i) => {
    const l = data.getItemLayout(i)
    if (l)
      placed.push({
        key: keyOf(n),
        x: l[0],
        y: l[1],
        w: TILE_SIZE + 4 + labelWidth(n.name),
        h: TILE_SIZE,
      })
  })
  positions = spread(
    placed,
    chart.getWidth() - MARGIN.left - MARGIN.right,
    chart.getHeight() - MARGIN.top - MARGIN.bottom,
    { tile: TILE_SIZE },
  )
  corners = cornersFor(
    positions,
    chart.getWidth() - MARGIN.left - MARGIN.right,
    chart.getHeight() - MARGIN.top - MARGIN.bottom,
  )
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
    if (!props.selectable || p.dataType !== 'node' || !p.data.visible) return
    const node = props.nodes.find(n => keyOf(n) === p.data.id)
    if (node) emit('toggle', node)
  })
  // A held layout stretched to a new box squashes the tiles, so a resize
  // lays the nodes out again for the box they now have.
  resize = new ResizeObserver(() => {
    if (!chart) return
    const size = `${chart.getWidth()}x${chart.getHeight()}`
    chart.resize()
    if (`${chart.getWidth()}x${chart.getHeight()}` === size) return
    positions = null
    render()
  })
  resize.observe(canvas.value)
  render()
})

onBeforeUnmount(() => {
  resize?.disconnect()
  chart?.dispose()
  chart = null
})

watch(() => [props.nodes, props.edges], render)
watch(() => [props.selected, props.onlySelected, hidden.value, isDark.value], render)
</script>
