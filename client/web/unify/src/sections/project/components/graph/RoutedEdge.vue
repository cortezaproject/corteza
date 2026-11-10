<template>
  <BaseEdge :id="id" :path="path" :marker-end="markerEnd" :style="style" />
</template>

<script setup>
import { BaseEdge } from '@vue-flow/core'
import { computed } from 'vue'

// A link from its source's right edge to its target's left edge, through the
// gaps the layout kept for it in every column between (`data.route`, each
// { x1, x2, y }): a curve between columns, straight across each gap.
const props = defineProps({
  id: { type: String, required: true },
  sourceX: { type: Number, required: true },
  sourceY: { type: Number, required: true },
  targetX: { type: Number, required: true },
  targetY: { type: Number, required: true },
  data: { type: Object, default: () => ({}) },
  markerEnd: { type: String, default: undefined },
  style: { type: Object, default: undefined },
})

const curve = (a, b) => {
  const mid = (b[0] - a[0]) / 2
  return `C ${a[0] + mid} ${a[1]}, ${b[0] - mid} ${b[1]}, ${b[0]} ${b[1]}`
}

const path = computed(() => {
  const rightward = props.targetX >= props.sourceX
  let at = [props.sourceX, props.sourceY]
  let d = `M ${at[0]} ${at[1]}`
  for (const g of props.data?.route || []) {
    const [enter, leave] = rightward ? [g.x1, g.x2] : [g.x2, g.x1]
    d += ` ${curve(at, [enter, g.y])} L ${leave} ${g.y}`
    at = [leave, g.y]
  }
  return `${d} ${curve(at, [props.targetX, props.targetY])}`
})
</script>
