<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <Button
      :label="$t('project.console.topbar.operations')"
      size="small"
      :severity="mode === 'operations' ? undefined : 'secondary'"
      :variant="mode === 'operations' ? undefined : 'outlined'"
      data-test-id="topbar-operations"
      @click="$emit('operations')"
    />
    <VersionPicker
      :versions="versions"
      :current="current"
      :active="mode === 'versions'"
      @enter="$emit('versions')"
      @select="$emit('select-version', $event)"
    />
  </div>
</template>

<script setup>
import VersionPicker from './VersionPicker.vue'

// The project's two modes: Operations on the live version (the draft while
// nothing is live), and Versions, the stage bar over the draft with the
// version list. The active mode's button is primary, the other outlined.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  mode: { type: String, default: 'versions' },
})

defineEmits(['operations', 'versions', 'select-version'])
</script>
