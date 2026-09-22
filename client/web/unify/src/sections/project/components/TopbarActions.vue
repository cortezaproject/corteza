<template>
  <div class="flex items-center gap-2">
    <Button
      :label="$t('project.console.topbar.dashboard')"
      icon="pi pi-gauge"
      size="small"
      severity="secondary"
      variant="outlined"
      disabled
      data-test-id="topbar-dashboard"
    />
    <VersionPicker
      :versions="versions"
      :current="current"
      @select="$emit('select-version', $event)"
    />
    <Button
      v-tooltip.bottom="$t('project.console.topbar.ask')"
      icon="pi pi-comment"
      size="small"
      severity="secondary"
      variant="text"
      rounded
      disabled
      data-test-id="topbar-ask"
    />
    <Button
      :label="$t('project.console.topbar.ai')"
      icon="pi pi-sparkles"
      size="small"
      severity="help"
      variant="outlined"
      disabled
      data-test-id="topbar-ai"
    />
    <Button
      :label="$t('project.console.topbar.viewNamespace')"
      icon="pi pi-external-link"
      size="small"
      severity="contrast"
      disabled
      data-test-id="topbar-namespace"
    />
  </div>
</template>

<script setup>
import VersionPicker from './VersionPicker.vue'

// The project's top-bar actions. Only the version picker is live; the rest
// are placeholders for the Dashboard, Ask, @Human AI and runtime surfaces.
defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
})

defineEmits(['select-version'])
</script>
