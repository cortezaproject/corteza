<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <VersionPicker
      :versions="versions"
      :current="current"
      active
      exportable
      :start="start"
      @enter="$emit('versions')"
      @select="$emit('select-version', $event)"
      @export="$emit('export-version', $event)"
      @start="$emit('start-version')"
    />
  </div>
</template>

<script setup>
import VersionPicker from './VersionPicker.vue'

// Versions, the stage bar over the draft with the version list and the open
// version's export, beside the project's name. `start` is the label of the
// draft the chain could start.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  start: { type: String, default: '' },
})

defineEmits(['versions', 'select-version', 'export-version', 'start-version'])
</script>
