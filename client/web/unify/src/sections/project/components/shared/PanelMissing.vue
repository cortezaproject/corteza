<template>
  <div class="flex flex-col" data-test-id="panel-missing">
    <PanelHeader
      :title="$t('project.console.panel.notFoundTitle')"
      icon="pi pi-question-circle"
      :back-label="backLabel"
      :back-test-id="backTestId"
      @back="$emit('back')"
    />
    <PanelBody>
      <CEmptyState>{{ $t('project.console.panel.notFound') }}</CEmptyState>
    </PanelBody>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import PanelBody from './PanelBody.vue'
import PanelHeader from './PanelHeader.vue'

// What the pane shows for an item it is told to open that is not there: the
// header band with its back arrow, and a note.
defineProps({
  backLabel: { type: String, required: true },
  backTestId: { type: String, default: 'panel-back' },
})

defineEmits(['back'])

const { CEmptyState } = components
</script>
