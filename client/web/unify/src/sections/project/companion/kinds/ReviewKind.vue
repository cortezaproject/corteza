<template>
  <div class="border border-surface rounded-lg overflow-hidden" data-test-id="companion-review">
    <div
      v-for="(r, i) in rows"
      :key="r.key || r.label"
      class="flex items-start gap-3 px-3 py-2.5"
      :class="[i ? 'border-t border-surface' : '', i % 2 ? 'bg-surface' : 'bg-emphasis']"
      :data-test-id="`companion-review-row-${r.key || i}`"
    >
      <span class="w-44 shrink-0 text-xs font-bold uppercase tracking-wide text-muted-color">
        {{ r.label }}
      </span>
      <span
        class="flex-1 min-w-0 text-sm"
        :class="
          r.warn
            ? ['font-medium', WARN]
            : isEmptyValue(r.value, empties)
              ? 'text-muted-color'
              : 'text-color'
        "
        :data-warn="r.warn || undefined"
        data-test-id="companion-review-value"
      >
        <i v-if="r.warn" class="pi pi-exclamation-triangle text-xs me-1" />
        {{ r.value }}
      </span>
      <button
        type="button"
        class="shrink-0 text-sm font-semibold hover:underline"
        :class="EDIT"
        :data-test-id="`companion-review-edit-${r.step}`"
        @click="$emit('edit', r.step)"
      >
        {{ $t('project.console.companion.edit') }}
      </button>
    </div>
  </div>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { isEmptyValue } from '../shell'

// Step kind `review`: one striped row per decision, each with an Edit that
// goes back to the step it was made on; a row marked `warn` stands out.
defineProps({
  rows: { type: Array, required: true },
  empties: { type: Array, default: () => [] },
})

defineEmits(['edit'])

const EDIT = hue('blue').text
const WARN = hue('amber').text
</script>
