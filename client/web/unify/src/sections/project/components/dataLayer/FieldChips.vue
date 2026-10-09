<template>
  <div class="flex flex-wrap gap-1.5" :data-test-id="`${testId}-fields`">
    <span
      v-for="f in fields.slice(0, max)"
      :key="f.name"
      class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs text-color whitespace-normal break-words"
      :title="kindLabelKey(f.kind) ? $t(kindLabelKey(f.kind)) : f.kind"
      :data-test-id="`${testId}-field`"
    >
      <i :class="kindIcon(f.kind)" class="text-[0.7rem] text-muted-color" />
      {{ f.label || f.name }}
      <span v-if="f.isRequired" class="text-red-500" aria-hidden="true">*</span>
    </span>
    <span
      v-if="fields.length > max"
      class="inline-flex items-center rounded-md bg-emphasis px-1.5 py-0.5 text-xs font-semibold text-muted-color"
      :data-test-id="`${testId}-more-fields`"
    >
      {{ $t('project.console.dataLayer.moreFields', { count: fields.length - max }) }}
    </span>
  </div>
</template>

<script setup>
import { kindIcon, kindLabelKey } from '../../config/dataLayer'

// A module's fields as chips, each with its kind's icon and a mark when
// required: the first `max`, then how many more there are, so a card or a
// row keeps one size whatever the module holds.
defineProps({
  fields: { type: Array, required: true },
  max: { type: Number, default: 5 },
  testId: { type: String, required: true },
})
</script>
