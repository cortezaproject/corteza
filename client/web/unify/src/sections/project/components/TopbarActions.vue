<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <Button
      size="small"
      :severity="mode === 'operations' ? undefined : 'secondary'"
      :variant="mode === 'operations' ? undefined : 'outlined'"
      :aria-label="$t('project.console.topbar.operations')"
      :title="$t('project.console.topbar.operations')"
      data-test-id="topbar-operations"
      @click="$emit('operations')"
    >
      <i class="topbar-modes__icon pi pi-gauge text-xs" />
      <span class="topbar-modes__label">{{ $t('project.console.topbar.operations') }}</span>
    </Button>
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
// version list. The active mode's button is primary, the other outlined. In a
// top bar narrower than 1000px Operations keeps only its icon.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  mode: { type: String, default: 'versions' },
})

defineEmits(['operations', 'versions', 'select-version'])
</script>

<style scoped>
.topbar-modes__icon {
  display: none;
}
@container (max-width: 1000px) {
  .topbar-modes__icon {
    display: inline;
  }
  .topbar-modes__label {
    display: none;
  }
}
</style>
