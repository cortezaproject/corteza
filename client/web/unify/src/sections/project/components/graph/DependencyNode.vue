<template>
  <div
    class="flex items-center gap-2 rounded-lg border bg-surface-0 dark:bg-surface-900 pl-1.5 pr-2.5 py-1.5 text-[0.8rem] leading-tight text-color cursor-pointer transition-[opacity,box-shadow] hover:border-primary"
    :class="[
      data.state === 'dim' ? 'opacity-35' : data.state === 'muted' ? 'opacity-60' : '',
      data.state === 'selected' ? 'border-primary ring-4 ring-primary/20' : 'border-surface',
      data.state === 'selected' || data.state === 'focus' ? 'font-semibold' : '',
      data.node.all ? 'border-dashed' : '',
    ]"
    :style="{ width: `${width}px`, minHeight: `${height}px` }"
    :data-test-id="`dependency-node-${data.node.kind}`"
    :data-node-id="data.node.id"
    :data-state="data.state"
  >
    <Handle
      id="in"
      type="target"
      :position="Position.Left"
      class="!opacity-0 !pointer-events-none"
    />
    <CIconTile :icon="`pi ${data.node.icon}`" :hue="data.node.hue" size="sm" />
    <span class="flex-1 min-w-0 whitespace-normal break-words">{{ data.label }}</span>
    <span
      v-if="data.node.problems.length"
      class="shrink-0 rounded-full px-1.5 text-[0.65rem] font-bold bg-red-100 text-red-700 dark:bg-red-950 dark:text-red-300"
      :title="data.problemsTitle"
      data-test-id="dependency-node-problems"
    >
      {{ data.node.problems.length }}
    </span>
    <Handle
      id="out"
      type="source"
      :position="Position.Right"
      class="!opacity-0 !pointer-events-none"
    />
    <Handle
      id="beside"
      type="target"
      :position="Position.Right"
      class="!opacity-0 !pointer-events-none"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { Handle, Position } from '@vue-flow/core'

// One resource on the dependency map: its kind's tile, its name in full, and
// a red count of its broken links. `data.state` is selected, focus (a search
// match or a kind the section is about), muted (another kind), dim (outside
// the selection or the search) or plain.
defineProps({
  data: { type: Object, required: true },
  width: { type: Number, required: true },
  height: { type: Number, required: true },
})

const { CIconTile } = components
</script>
