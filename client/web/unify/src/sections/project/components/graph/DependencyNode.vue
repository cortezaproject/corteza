<template>
  <div
    class="relative flex items-center gap-2 rounded-lg border bg-surface-0 dark:bg-surface-900 pl-1.5 pr-2.5 py-1.5 text-[0.8rem] leading-tight cursor-pointer transition-[color,box-shadow] hover:border-primary"
    :class="[
      data.state === 'dim' || data.state === 'muted' ? 'text-muted-color' : 'text-color',
      data.state === 'selected'
        ? 'border-2 border-primary shadow-lg shadow-primary/25'
        : data.state === 'picked'
          ? 'border-2 border-primary'
          : 'border-surface',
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
      :position="Position.Right"
      class="!opacity-0 !pointer-events-none"
    />
    <span class="relative shrink-0 flex">
      <CIconTile
        :icon="`pi ${data.node.icon}`"
        :hue="data.state === 'dim' ? 'gray' : data.node.hue"
        :tile="data.state === 'dim' ? 'soft' : 'solid'"
        size="sm"
      />
      <span
        v-if="data.state === 'picked'"
        class="absolute -right-1 -bottom-1 w-3.5 h-3.5 rounded-full grid place-items-center bg-primary text-primary-contrast ring-2 ring-surface-0 dark:ring-surface-900"
        aria-hidden="true"
        data-test-id="dependency-node-picked"
      >
        <i class="pi pi-check text-[0.5rem] font-bold" />
      </span>
    </span>
    <span class="flex-1 min-w-0 flex flex-col">
      <span class="font-semibold whitespace-normal break-words">{{ data.label }}</span>
      <span v-if="data.kindLabel" class="text-[0.65rem] leading-snug font-normal text-muted-color">
        {{ data.kindLabel }}
      </span>
    </span>
    <span
      v-if="data.node.problems.length"
      class="shrink-0 rounded-full px-1.5 text-[0.65rem] font-bold bg-red-100 text-red-700 dark:bg-red-950 dark:text-red-300"
      :title="data.problemsTitle"
      data-test-id="dependency-node-problems"
    >
      {{ data.node.problems.length }}
    </span>
    <template v-if="data.counts">
      <span
        v-if="data.counts.left && data.counts.uses"
        class="-left-2.5"
        :class="COUNT"
        :title="data.countsTitle"
        data-test-id="dependency-node-uses"
      >
        {{ data.counts.uses }}
      </span>
      <span
        v-if="data.counts.right && data.counts.usedBy"
        class="-right-2.5"
        :class="COUNT"
        :title="data.countsTitle"
        data-test-id="dependency-node-used-by"
      >
        {{ data.counts.usedBy }}
      </span>
    </template>
    <Handle
      id="out"
      type="source"
      :position="Position.Left"
      class="!opacity-0 !pointer-events-none"
    />
    <Handle
      id="beside"
      type="target"
      :position="Position.Left"
      class="!opacity-0 !pointer-events-none"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { Handle, Position } from '@vue-flow/core'

// One resource on the dependency map, drawn like a small inspector heading:
// its kind's tile, its name in full in semibold with its kind under it, and
// a red count of its broken links. With `data.counts`, the number of its
// links out sits on its left edge and in on its right, each side shown only
// while `left` / `right` (no drawn link ends there). `data.state` is selected (a primary border
// and shadow), picked (a primary border and a check on the tile), focus (a
// search match), muted (not picked: its name muted), dim (outside the
// selection or the search: a grey tile and a muted name) or plain. Nothing
// fades.
defineProps({
  data: { type: Object, required: true },
  width: { type: Number, required: true },
  height: { type: Number, required: true },
})

const { CIconTile } = components

const COUNT =
  'absolute top-1/2 -translate-y-1/2 min-w-5 h-5 px-1 grid place-items-center rounded-full border border-surface bg-surface-0 dark:bg-surface-900 text-[0.65rem] font-semibold leading-none text-muted-color tabular-nums'
</script>
