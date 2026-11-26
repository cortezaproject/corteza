<template>
  <div
    ref="box"
    class="relative w-full h-full rounded-lg border border-surface bg-emphasis overflow-hidden"
    role="img"
    :aria-label="t('project.console.graph.aria', { count: nodes.length })"
    :data-test-id="testId"
  >
    <VueFlow
      dir="ltr"
      :id="flowId"
      :nodes="flowNodes"
      :edges="flowEdges"
      :nodes-draggable="false"
      :nodes-connectable="false"
      :elements-selectable="false"
      :zoom-on-double-click="false"
      pan-on-scroll
      :min-zoom="0.2"
      :max-zoom="1.5"
      @node-click="onNodeClick"
      @node-mouse-enter="onNodeEnter"
      @node-mouse-leave="onNodeLeave"
      @pane-click="onPaneClick"
      @nodes-initialized="fit"
    >
      <template #node-dep="p">
        <DependencyNode :data="p.data" :width="NODE_WIDTH" :height="p.data.height" />
      </template>
      <template #edge-routed="p">
        <RoutedEdge v-bind="p" />
      </template>
      <template #node-lane="p">
        <div
          class="text-[0.65rem] font-semibold uppercase tracking-wider text-muted-color pointer-events-none"
          :style="{ width: `${NODE_WIDTH}px` }"
        >
          {{ p.data.label }}
        </div>
      </template>
      <Background :gap="24" :size="1.5" />
    </VueFlow>
    <!-- Zoom out, fit and zoom in, bottom centre -->
    <div
      class="absolute z-10 bottom-3 left-1/2 -translate-x-1/2 flex items-center gap-0.5 p-1 rounded-lg border border-surface bg-surface shadow-md"
      :data-test-id="`${testId}-zoom`"
    >
      <Button
        v-for="c in controls"
        :key="c.key"
        :icon="c.icon"
        :aria-label="c.label"
        v-tooltip.top="c.label"
        severity="secondary"
        text
        size="small"
        :data-test-id="`${testId}-${c.key}`"
        @click="c.run"
      />
      <template v-if="!picked">
        <span class="w-px h-5 mx-1 bg-surface-200 dark:bg-surface-700" aria-hidden="true" />
        <Button
          icon="pi pi-info-circle"
          :aria-label="t('project.console.graph.key.title')"
          :aria-expanded="keyOpen ? 'true' : 'false'"
          v-tooltip.top="keyOpen ? null : t('project.console.graph.key.title')"
          severity="secondary"
          :text="!keyOpen"
          size="small"
          :data-test-id="`${testId}-key`"
          @click="keyOpen = !keyOpen"
        />
      </template>
    </div>
    <!-- What the lines, boxes and counts mean, above the zoom bar -->
    <GraphKey
      v-if="keyOpen && !picked"
      class="absolute z-20 bottom-16 left-1/2 -translate-x-1/2"
      :has="drawnKinds"
      :colors="colors"
      :quiet="quiet"
      @close="keyOpen = false"
    />
  </div>
</template>

<script setup>
import { useIsDark } from '@planetcrust/human-vue'
import { Background } from '@vue-flow/background'
import { MarkerType, VueFlow, useVueFlow } from '@vue-flow/core'
import '@vue-flow/core/dist/style.css'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  LANE_GAP,
  LANE_START,
  layOut,
  NODE_WIDTH,
  nodeHeight,
  routeKey,
} from '../../utils/graphLayout'
import { isAccessKind, linkCounts as countLinks } from '../../config/resourceGraph'
import DependencyNode from './DependencyNode.vue'
import GraphKey from './GraphKey.vue'
import RoutedEdge from './RoutedEdge.vue'

// The project's resources in tier columns, each link an arrow from what uses
// to what is used, routed around the nodes between. A link from an end-user
// role or an end-user is drawn only while one of its ends is selected, as
// those outnumber the rest. With `selected`, that
// node and the nodes it links to keep their colours and the rest turn grey;
// otherwise a `query` greys what does not match. With `picked` (a set of
// node ids) the map picks instead: those nodes are marked and the links
// between them lit, and a click emits `pick`. `shown` (a set of node ids)
// draws only those nodes, in the places the whole graph gives them. Places
// come from the layout alone, so the same graph always draws the same way.
// While `quiet`, a link is drawn only while one of its ends is selected or
// hovered (hovering only while nothing is selected), or, picking, while both
// its ends are picked; each node carries the count of its links out on its
// left edge and in on its right, on a side no drawn link ends at.
const props = defineProps({
  nodes: { type: Array, required: true },
  edges: { type: Array, default: () => [] },
  selected: { type: String, default: null },
  query: { type: String, default: '' },
  picked: { type: Object, default: null },
  shown: { type: Object, default: null },
  // The label of a node standing for every node of its kind.
  allLabel: { type: Function, default: n => n.name },
  quiet: { type: Boolean, default: false },
  // The link counts a quiet map shows, by node id ({ uses, usedBy }); a node
  // absent from it shows the count of the links drawn to and from it.
  linkCounts: { type: Map, default: null },
  testId: { type: String, default: 'dependency-graph-view' },
})

const emit = defineEmits(['select', 'pick'])

const { t } = useI18n()
const isDark = useIsDark()
const flowId = `dependency-map-${Math.random().toString(36).slice(2)}`
const { setViewport, zoomIn, zoomOut } = useVueFlow(flowId)
const box = ref(null)

const labelOf = n => (n.all ? props.allLabel(n) : n.name)

const layout = computed(() => layOut(props.nodes, props.edges, { label: labelOf }))

const byId = computed(() => new Map(props.nodes.map(n => [n.id, n])))

// Whether a link is one of the selected node's: it starts or ends there, or
// it ends at the node standing for every node of the selected one's kind.
const touchesNode = (e, id) =>
  e.source === id || e.target === id || e.target === `all:${byId.value.get(id)?.kind}`
const touches = e => touchesNode(e, props.selected)

// The node under the pointer, while quiet and nothing is selected.
const hovered = ref(null)
const preview = computed(() => (props.quiet && !props.selected ? hovered.value : null))

const onDemand = e => isAccessKind(byId.value.get(e.source)?.kind)

const lit = computed(() => {
  if (!props.selected) return null
  const ids = new Set([props.selected])
  for (const e of props.edges.filter(touches)) {
    ids.add(e.source)
    ids.add(e.target)
  }
  return ids
})

const matches = computed(() => {
  const q = props.query.trim().toLowerCase()
  if (!q) return null
  return new Set(props.nodes.filter(n => labelOf(n).toLowerCase().includes(q)).map(n => n.id))
})

const stateOf = n => {
  if (props.picked) {
    if (props.picked.has(n.id)) return 'picked'
    if (matches.value) return matches.value.has(n.id) ? 'focus' : 'dim'
    return 'muted'
  }
  if (lit.value) return n.id === props.selected ? 'selected' : lit.value.has(n.id) ? 'plain' : 'dim'
  if (matches.value) return matches.value.has(n.id) ? 'focus' : 'dim'
  return 'plain'
}

const isShown = id => !props.shown || props.shown.has(id)
const drawnNodes = computed(() => props.nodes.filter(n => isShown(n.id)))

const ownCounts = computed(() =>
  countLinks(props.edges.filter(e => isShown(e.source) && isShown(e.target))),
)
const countOf = id => props.linkCounts?.get(id) || ownCounts.value.get(id) || { uses: 0, usedBy: 0 }

const flowNodes = computed(() => [
  ...layout.value.columns.map(c => ({
    id: `lane:${c.tier}`,
    type: 'lane',
    position: { x: c.x, y: -36 },
    selectable: false,
    focusable: false,
    data: { label: t(`project.console.graph.tiers.${c.tier}`) },
  })),
  ...drawnNodes.value.map(n => ({
    id: n.id,
    type: 'dep',
    position: layout.value.positions[n.id],
    data: {
      node: n,
      label: labelOf(n),
      state: stateOf(n),
      kindLabel: n.all ? '' : t(`project.console.graph.kind.${n.kind}`),
      height: nodeHeight(labelOf(n), !n.all),
      counts: props.quiet
        ? {
            ...countOf(n.id),
            left: !endsLeft.value.has(n.id),
            right: !endsRight.value.has(n.id),
          }
        : null,
      countsTitle: t('project.console.graph.counts', countOf(n.id)),
      problemsTitle: t(
        'project.console.graph.problems.count',
        { count: n.problems.length },
        n.problems.length,
      ),
    },
  })),
])

// Edge colours from the theme: an SVG marker cannot read a CSS variable.
const cssVar = (name, fallback) =>
  getComputedStyle(document.documentElement).getPropertyValue(name).trim() || fallback

// The selected resource's links in the primary colour, the rest a mid grey
// that reads on the canvas in both themes, and access links (from end-user
// roles and end-users) in the roles' violet, so they never read as "uses".
const colors = computed(() => ({
  on: cssVar('--p-primary-color', '#0f9488'),
  off: isDark.value ? cssVar('--p-surface-500', '#71717a') : cssVar('--p-surface-400', '#a1a1aa'),
  access: isDark.value ? cssVar('--p-purple-400', '#c084fc') : cssVar('--p-purple-600', '#9333ea'),
}))

// The links drawn: while quiet, those of the selected or previewed node and,
// picking, those between picked nodes; otherwise all but access links.
const drawnEdges = computed(() => {
  const picked = props.picked
  const near = e =>
    (!!props.selected && touches(e)) || (!!preview.value && touchesNode(e, preview.value))
  return props.edges
    .filter(e => isShown(e.source) && isShown(e.target))
    .filter(e => {
      if (props.quiet) return near(e) || (!!picked && picked.has(e.source) && picked.has(e.target))
      return !onDemand(e) || (!!lit.value && touches(e))
    })
})

// The nodes a drawn link ends at on their left edge (it leaves there, or
// comes in from beside) and on their right edge (it comes in there).
const sameTier = e => byId.value.get(e.source)?.tier === byId.value.get(e.target)?.tier
const endsLeft = computed(
  () => new Set(drawnEdges.value.flatMap(e => (sameTier(e) ? [e.source, e.target] : [e.source]))),
)
const endsRight = computed(
  () => new Set(drawnEdges.value.filter(e => !sameTier(e)).map(e => e.target)),
)

const flowEdges = computed(() => {
  const { on, off, access } = colors.value
  const picked = props.picked
  return drawnEdges.value.map(e => {
    const hot = picked
      ? picked.has(e.source) && picked.has(e.target)
      : (!!lit.value && touches(e)) || (!!preview.value && touchesNode(e, preview.value))
    // A link within one column runs out to its lane right of it and back in.
    const beside = sameTier(e)
    const faded = picked
      ? !!matches.value && !hot
      : (!!lit.value && !hot) || (!!matches.value && !lit.value)
    const color = onDemand(e) ? access : hot ? on : off
    return {
      id: `${e.source}>${e.target}`,
      source: e.source,
      target: e.target,
      type: 'routed',
      data: beside
        ? { lane: layout.value.lanes[routeKey(e)] ?? 0 }
        : { route: layout.value.routes[routeKey(e)] || [] },
      sourceHandle: 'out',
      targetHandle: beside ? 'beside' : 'in',
      markerEnd: { type: MarkerType.ArrowClosed, color, width: 14, height: 14 },
      style: {
        stroke: color,
        strokeWidth: hot ? 2 : 1.3,
        strokeDasharray: e.wildcard ? '5 4' : undefined,
        opacity: faded ? 0.5 : 1,
      },
      zIndex: hot ? 1 : 0,
    }
  })
})

// The key, opened from the zoom bar, lists only what the map draws.
const keyOpen = ref(false)
const drawnKinds = computed(() => ({
  wildcard: props.edges.some(e => e.wildcard),
  every: props.nodes.some(n => n.all),
  access: props.nodes.some(n => isAccessKind(n.kind)),
  problems: props.nodes.some(n => n.problems?.length),
}))

const onPaneClick = () => {
  keyOpen.value = false
  if (!props.picked) emit('select', null)
}

const onNodeEnter = ({ node }) => {
  if (node.type === 'dep') hovered.value = node.id
}
const onNodeLeave = ({ node }) => {
  if (hovered.value === node.id) hovered.value = null
}

const onNodeClick = ({ node }) => {
  if (node.type !== 'dep') return
  if (props.picked) return emit('pick', node.id)
  emit('select', node.id === props.selected ? null : node.id)
}

// Every column across the box's width, centred in the box above the zoom
// bar, and zoomed past full size (up to MAX_FIT) while the whole graph still
// fits that height; a graph taller than that starts at the top and is
// scrolled. A box narrower than NARROW keeps the names readable and is
// dragged sideways instead. The arc is the room
// left of the first column, where links within it run in their lanes.
const PAD = 16
const LANE = 36
const ARC = 56
const arc = () =>
  Math.max(
    ARC,
    LANE_START + (Math.max(-1, ...Object.values(layout.value.lanes)) + 1) * LANE_GAP + 16,
  )
const NARROW = 640
// The room the zoom bar takes at the bottom.
const BAR = 56
const MAX_FIT = 1.3
const fit = () => {
  const width = box.value?.clientWidth || 0
  const height = box.value?.clientHeight || 0
  if (!width || !layout.value.width) return
  const floor = width < NARROW ? 0.55 : 0.2
  const room = arc()
  const across = (width - 2 * PAD - room) / layout.value.width
  const down = (height - BAR - 2 * PAD) / (layout.value.height + LANE)
  const zoom = Math.max(floor, Math.min(across, Math.max(1, Math.min(MAX_FIT, down))))
  const left = Math.max(PAD, (width - room * zoom - layout.value.width * zoom) / 2)
  const tall = (layout.value.height + LANE) * zoom
  const top = Math.max(PAD, (height - BAR - tall) / 2)
  setViewport({ x: left + room * zoom, y: top + LANE * zoom, zoom })
}

// A new set of nodes is a new layout: fit it to the box.
watch(
  () => props.nodes.map(n => n.id).join(','),
  () => nextTick(fit),
)

// A box that changes width (the panel widened or narrowed) is fitted again.
let resize = null
let lastWidth = 0
onMounted(() => {
  resize = new ResizeObserver(() => {
    const width = box.value?.clientWidth || 0
    if (width === lastWidth) return
    lastWidth = width
    fit()
  })
  resize.observe(box.value)
})
onBeforeUnmount(() => resize?.disconnect())

const ZOOM = { duration: 150 }
const controls = computed(() => [
  {
    key: 'zoom-out',
    icon: 'pi pi-minus',
    label: t('project.console.graph.zoomOut'),
    run: () => zoomOut(ZOOM),
  },
  { key: 'fit', icon: 'pi pi-expand', label: t('project.console.graph.fit'), run: fit },
  {
    key: 'zoom-in',
    icon: 'pi pi-plus',
    label: t('project.console.graph.zoomIn'),
    run: () => zoomIn(ZOOM),
  },
])

defineExpose({ fit })
</script>
