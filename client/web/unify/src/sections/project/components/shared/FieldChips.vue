<template>
  <div class="flex flex-wrap gap-1.5" :data-test-id="`${testId}-fields`">
    <span
      v-for="f in fields.slice(0, max)"
      :key="f.name"
      class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs text-color whitespace-normal break-words"
      :class="{ 'pr-0.5': removable }"
      :title="kindLabelKey(f.kind) ? $t(kindLabelKey(f.kind)) : f.kind"
      :data-test-id="`${testId}-field`"
    >
      <i :class="kindIcon(f.kind)" class="text-[0.7rem] text-muted-color" />
      {{ f.label || f.name }}
      <span v-if="f.isRequired" class="text-red-500" aria-hidden="true">*</span>
      <button
        v-if="removable"
        type="button"
        class="w-5 h-5 grid place-items-center rounded text-muted-color hover:bg-emphasis hover:text-color"
        :aria-label="$t('project.console.fieldChips.remove', { field: f.label || f.name })"
        :title="$t('project.console.fieldChips.remove', { field: f.label || f.name })"
        :data-test-id="`${testId}-field-${f.name}-remove`"
        @click="$emit('remove', f.name)"
      >
        <i class="pi pi-times text-[0.6rem]" />
      </button>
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

// A module's fields as square chips, each with its kind's icon and a mark when
// required: the first `max`, then how many more there are, so a card or a row
// keeps one size whatever the module holds. Removable, each chip carries a
// remove control that emits the field's name.
defineProps({
  fields: { type: Array, required: true },
  max: { type: Number, default: 5 },
  removable: { type: Boolean, default: false },
  testId: { type: String, required: true },
})

defineEmits(['remove'])
</script>
