<template>
  <li
    class="flex items-start gap-3 border-b border-surface py-2 shrink-0"
    :data-kind="item.kind"
    :data-handle="item.handle"
  >
    <slot name="start" />
    <span class="w-28 shrink-0 flex">
      <CTypeChip :resource="look.resource" :hue="look.hue" :label="look.label" data-part="kind" />
    </span>
    <span class="flex-1 min-w-0 flex flex-col gap-0.5">
      <span class="text-item-title" data-part="name">
        {{ item.name || item.handle }}
      </span>
      <span v-if="item.name && item.handle" class="text-caption" data-part="handle">
        {{ item.handle }}
      </span>
      <span v-if="note" class="text-description" data-part="note">
        {{ note }}
      </span>
    </span>
    <slot name="end" />
  </li>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { transferKind } from './transferKinds'

// One resource an export or import names: its kind as a chip in the kind's own
// glyph and hue, its name over its handle, a line saying more when there is
// one. `start` takes a checkbox, `end` a status pill or an action.
const { CTypeChip } = components

const props = defineProps({
  item: { type: Object, required: true },
  note: { type: String, default: '' },
})

const { t, te } = useI18n()
const look = computed(() => transferKind(props.item.kind, { t, te }))
</script>
