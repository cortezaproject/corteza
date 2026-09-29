<template>
  <div class="flex items-center gap-2" data-test-id="topbar-modes">
    <span v-tooltip.bottom="live ? null : $t('project.console.topbar.noLive')">
      <Button
        :label="$t('project.console.topbar.operations')"
        size="small"
        :severity="mode === 'operations' ? 'contrast' : 'secondary'"
        :variant="mode === 'operations' ? undefined : 'outlined'"
        :disabled="!live"
        data-test-id="topbar-operations"
        @click="$emit('operations')"
      />
    </span>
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
import { computed } from 'vue'
import { liveVersion } from '../stores/console'
import VersionPicker from './VersionPicker.vue'

// The project's two modes: Operations on the live version, and Versions,
// the stage bar over the draft with the version list.
const props = defineProps({
  versions: { type: Array, required: true },
  current: { type: Object, default: null },
  mode: { type: String, default: 'versions' },
})

defineEmits(['operations', 'versions', 'select-version'])

const live = computed(() => !!liveVersion(props.versions))
</script>
