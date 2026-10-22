<script setup>
import { BaseEdge, EdgeLabelRenderer, getSmoothStepPath, useVueFlow } from '@vue-flow/core'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { NODE_DIMENSIONS } from '@/sections/taq/utils/flow-constants'

// Half the rendered height of a branch label (.edge-label)
const LABEL_HALF_HEIGHT = 9

// A read-only TAQ offers no step to add.
const readOnly = inject('taq-read-only', ref(false))
const nodeRan = inject('taq-node-ran', () => false)

const { t } = useI18n()

defineOptions({
  inheritAttrs: false,
})

const props = defineProps({
  id: { type: String, required: true },
  source: { type: String, required: true },
  target: { type: String, required: true },
  sourceX: { type: Number, required: true },
  sourceY: { type: Number, required: true },
  targetX: { type: Number, required: true },
  targetY: { type: Number, required: true },
  sourcePosition: { type: String, required: true },
  targetPosition: { type: String, required: true },
  sourceHandleId: { type: String, default: null },
  data: { type: Object, default: () => ({}) },
  markerEnd: { type: String, default: '' },
  traceActive: { type: Boolean, default: false },
  traceTraversed: { type: Boolean, default: false },
})

const emit = defineEmits(['add'])

// Get nodes to check source type
const { getNodes, getEdges } = useVueFlow()

// Determine if this is a branch edge (source is a branch node)
const isBranchEdge = computed(() => {
  const sourceNode = getNodes.value.find(n => n.id === props.source)
  return sourceNode?.type === 'branch'
})

// Determine if this is an iterator edge (source is an iterator node)
const isIteratorEdge = computed(() => {
  const sourceNode = getNodes.value.find(n => n.id === props.source)
  return sourceNode?.type === 'iterator'
})

// Whether to use forked path rendering (branch or iterator)
const isForkedEdge = computed(() => isBranchEdge.value || isIteratorEdge.value)

// Lanes: the edges of several triggers' runs meeting at one node. Each lane's
// + adds a step for its trigger alone; the first plain lane also draws the
// join and its drop, whose + adds a step for every trigger.
const lanes = computed(() => getEdges.value.filter(e => e.target === props.target))
const isLane = computed(() => !isForkedEdge.value && lanes.value.length > 1)
const ownsJoin = computed(() => {
  if (!isLane.value) return false
  const forked = id => ['branch', 'iterator'].includes(getNodes.value.find(n => n.id === id)?.type)
  return lanes.value.find(e => !forked(e.source))?.id === props.id
})

// The trigger whose runs come down this lane
const laneTrigger = computed(() => {
  if (!isLane.value) return ''
  const seen = new Set()
  let id = props.source
  while (id && !seen.has(id)) {
    seen.add(id)
    const node = getNodes.value.find(n => n.id === id)
    if (!node || node.type === 'trigger') return node?.data?.label || ''
    id = getEdges.value.find(e => e.target === id)?.source
  }
  return ''
})

// Get the index of this edge among siblings from same source (for labeling)
const edgeIndex = computed(() => {
  if (!isForkedEdge.value) return -1
  const siblingEdges = getEdges.value.filter(e => e.source === props.source)
  return siblingEdges.findIndex(e => e.id === props.id)
})

// Calculate the path and center position
const path = computed(() => {
  if (isForkedEdge.value) {
    // Custom forked path for branch/iterator edges
    // Shape: down from center -> horizontal to target X -> down to target
    const startX = props.sourceX
    const startY = props.sourceY
    const forkY = startY + NODE_DIMENSIONS.FORK_DROP
    const endX = props.targetX
    const endY = props.targetY

    // Path: start -> down to fork -> horizontal to endX -> down to target
    const edgePath = `M ${startX} ${startY}
                      L ${startX} ${forkY}
                      L ${endX} ${forkY}
                      L ${endX} ${endY}`

    // Label near top of vertical segment, button centered on what the label leaves
    const labelX = endX
    const labelY = forkY + 20 // 20px from top of vertical segment
    const below = edgeLabel.value ? labelY + LABEL_HALF_HEIGHT : forkY
    const buttonY = below + (endY - below) / 2

    return { edgePath, labelX, labelY, buttonY }
  } else if (isLane.value) {
    // Down the lane and across to the join; the join's owner also draws the
    // drop from the join into the node
    const joinY = props.targetY - NODE_DIMENSIONS.JOIN_DROP
    const edgePath = `M ${props.sourceX} ${props.sourceY}
                      L ${props.sourceX} ${joinY}
                      L ${props.targetX} ${joinY}`

    return {
      edgePath,
      dropPath: ownsJoin.value
        ? `M ${props.targetX} ${joinY} L ${props.targetX} ${props.targetY}`
        : '',
      labelX: props.sourceX,
      buttonY: props.sourceY + (joinY - props.sourceY) / 2,
      joinX: props.targetX,
      joinY,
      joinButtonY: joinY + NODE_DIMENSIONS.JOIN_DROP / 2,
    }
  } else {
    // Regular smooth step path for non-forked edges
    const [edgePath, labelX, labelY] = getSmoothStepPath({
      sourceX: props.sourceX,
      sourceY: props.sourceY,
      targetX: props.targetX,
      targetY: props.targetY,
      sourcePosition: props.sourcePosition,
      targetPosition: props.targetPosition,
    })
    return { edgePath, labelX, labelY, buttonY: labelY }
  }
})

// Edge label for branches: If (first), Else (second/last)
// Edge label for iterators: Body (first), Done (second/last)
const edgeLabel = computed(() => {
  if (isBranchEdge.value) {
    const siblingEdges = getEdges.value.filter(e => e.source === props.source)
    if (edgeIndex.value === 0) return t('builder.branch.if')
    if (edgeIndex.value === siblingEdges.length - 1) return t('builder.branch.else')
    return t('builder.branch.elseIf')
  }
  if (isIteratorEdge.value) {
    const siblingEdges = getEdges.value.filter(e => e.source === props.source)
    if (edgeIndex.value === 0) return ''
    if (edgeIndex.value === siblingEdges.length - 1) return t('builder.iterator.done')
    return ''
  }
  return null
})

// Check if this edge is on the highlighted path
const isHighlighted = computed(() => props.data?.highlighted === true)

// Compute edge style for trace mode
function styleFor(traversed) {
  if (props.traceActive && traversed) {
    return { stroke: 'var(--p-green-500)', strokeWidth: '2.5px' }
  }
  if (isHighlighted.value) {
    return { stroke: 'var(--p-primary-color)', strokeWidth: '2.5px' }
  }
  return {}
}
const edgeStyle = computed(() => styleFor(props.traceTraversed))

// The drop below the join carries every lane's run, so it is lit when the
// node it leads into ran, whichever lane got there
const dropStyle = computed(() => styleFor(props.traceActive && nodeRan(props.target)))

function handleAdd() {
  emit('add', { edgeId: props.id, source: props.source, target: props.target })
}

function handleAddForEveryTrigger() {
  emit('add', { join: props.target })
}
</script>

<template>
  <!-- The edge path wrapped for highlighting -->
  <g :class="{ 'highlighted-edge': isHighlighted && !traceActive }">
    <BaseEdge
      :id="id"
      :path="path.edgePath"
      :marker-end="path.dropPath ? undefined : markerEnd"
      :style="edgeStyle"
    />
    <BaseEdge
      v-if="path.dropPath"
      :id="`${id}-drop`"
      :path="path.dropPath"
      :marker-end="markerEnd"
      :style="dropStyle"
    />
  </g>

  <!-- Edge label and + button -->
  <EdgeLabelRenderer>
    <!-- Label for branch paths (positioned separately) -->
    <span
      v-if="edgeLabel"
      class="edge-label"
      :style="{
        position: 'absolute',
        transform: `translate(-50%, -50%) translate(${path.labelX}px, ${path.labelY}px)`,
        pointerEvents: 'all',
      }"
    >
      {{ edgeLabel }}
    </span>

    <!-- Add button (centered) -->
    <div
      v-if="!readOnly"
      class="edge-button"
      :style="{
        position: 'absolute',
        transform: `translate(-50%, -50%) translate(${path.labelX}px, ${path.buttonY}px)`,
        pointerEvents: 'all',
      }"
    >
      <Button
        v-tooltip.top="isLane ? $t('builder.canvas.addOnlyFor', { trigger: laneTrigger }) : null"
        icon="pi pi-plus"
        size="small"
        severity="secondary"
        class="!p-1 !min-w-0 !w-7 !h-7 bg-surface"
        :aria-label="
          isLane
            ? $t('builder.canvas.addOnlyFor', { trigger: laneTrigger })
            : $t('builder.canvas.addStepHere')
        "
        :data-test-id="isLane ? 'taq-lane-add' : undefined"
        @click.stop="handleAdd"
      />
    </div>

    <!-- Where the lanes meet -->
    <template v-if="ownsJoin">
      <div
        class="join-dot"
        :style="{
          position: 'absolute',
          transform: `translate(-50%, -50%) translate(${path.joinX}px, ${path.joinY}px)`,
        }"
      />
      <div
        v-if="!readOnly"
        :style="{
          position: 'absolute',
          transform: `translate(-50%, -50%) translate(${path.joinX}px, ${path.joinButtonY}px)`,
          pointerEvents: 'all',
        }"
      >
        <Button
          v-tooltip.top="$t('builder.canvas.addForEveryTrigger')"
          icon="pi pi-plus"
          size="small"
          severity="secondary"
          class="!p-1 !min-w-0 !w-7 !h-7 bg-surface"
          :aria-label="$t('builder.canvas.addForEveryTrigger')"
          data-test-id="taq-add-for-every-trigger"
          @click.stop="handleAddForEveryTrigger"
        />
      </div>
    </template>
  </EdgeLabelRenderer>
</template>

<style scoped>
.edge-content {
  position: absolute;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
}

.edge-label {
  font-size: 12px;
  color: var(--p-text-muted-color);
  font-weight: 500;
  background: var(--p-content-background);
  padding: 2px 8px;
  border-radius: 4px;
}

.join-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
  background: var(--p-text-muted-color);
}

/* Highlighted path styling */
.highlighted-edge :deep(path) {
  stroke: var(--p-primary-color) !important;
  stroke-width: 2.5 !important;
}
</style>
