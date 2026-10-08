<template>
  <div class="flex flex-col" data-test-id="record-missing">
    <RecordHeader
      :title="$t('project.console.record.notFoundTitle')"
      icon="pi pi-question-circle"
      :back-label="backLabel"
      :back-test-id="backTestId"
      @back="$emit('back')"
    />
    <div class="p-5">
      <CEmptyState>{{ $t('project.console.record.notFound') }}</CEmptyState>
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import RecordHeader from './RecordHeader.vue'

// What the pane shows for an item it is told to open that is not there: the
// header band with its back arrow, and a note.
defineProps({
  backLabel: { type: String, required: true },
  backTestId: { type: String, default: 'record-back' },
})

defineEmits(['back'])

const { CEmptyState } = components
</script>
