<template>
  <span
    v-if="note"
    v-tooltip.bottom="note"
    class="inline-flex items-center gap-1.5 rounded-full border border-surface bg-surface px-2.5 py-1 text-xs font-semibold text-muted-color whitespace-nowrap"
    :aria-label="note"
    data-test-id="read-only-note"
  >
    <i class="pi pi-lock text-xs" />
    {{ $t('project.console.readOnlyShort') }}
  </span>
</template>

<script setup>
import { inject } from 'vue'

// The shown version cannot be edited: a lock and "Read-only", with what to do
// about it on hover. The project shell provides the sentence, empty on a draft.
const note = inject('projectReadOnly', null)
</script>
