<template>
  <div class="flex items-center self-center gap-2 leading-normal" data-test-id="topbar-modes">
    <Button
      as="router-link"
      :to="deskRoute"
      size="small"
      severity="secondary"
      variant="outlined"
      :aria-label="$t('project.console.topbar.operations')"
      :title="$t('project.console.topbar.operationsHint')"
      data-test-id="topbar-operations"
    >
      <i class="topbar-modes__icon pi pi-gauge text-xs" />
      <span class="topbar-modes__label">{{ $t('project.console.topbar.operations') }}</span>
    </Button>
    <VersionPicker
      :versions="versions"
      :current="current"
      active
      @enter="$emit('versions')"
      @select="$emit('select-version', $event)"
    />
  </div>
</template>

<script setup>
import VersionPicker from './VersionPicker.vue'

// Operations, a link to the Service Desk showing the project's live requests,
// and Versions, the stage bar over the draft with the version list. In a top
// bar narrower than 1000px Operations keeps only its icon.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  deskRoute: { type: [Object, String], required: true },
})

defineEmits(['versions', 'select-version'])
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
