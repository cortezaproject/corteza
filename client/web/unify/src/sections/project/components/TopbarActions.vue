<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <VersionPicker
      :versions="versions"
      :current="current"
      active
      exportable
      @enter="$emit('versions')"
      @select="$emit('select-version', $event)"
      @export="$emit('export-version', $event)"
    />
  </div>
</template>

<script setup>
import VersionPicker from './VersionPicker.vue'

// Versions, the stage bar over the draft with the version list and the open
// version's export, beside the project's name.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
})

defineEmits(['versions', 'select-version', 'export-version'])
</script>
