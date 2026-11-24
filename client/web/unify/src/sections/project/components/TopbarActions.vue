<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <VersionPicker
      :versions="versions"
      :current="current"
      active
      :start="start"
      @enter="$emit('versions')"
      @select="$emit('select-version', $event)"
      @start="$emit('start-version')"
    />
    <slot />
  </div>
</template>

<script setup>
import VersionPicker from './VersionPicker.vue'

// Versions, the stage bar over the draft with the version list, beside the
// project's name. `start` offers to start
// the chain's next draft. The default slot follows the picker on its row.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  start: { type: Boolean, default: false },
})

defineEmits(['versions', 'select-version', 'start-version'])
</script>
