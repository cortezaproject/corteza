<template>
  <span
    v-if="at && !dirty"
    class="flex items-center gap-2 text-sm text-muted-color"
    data-toolbar-part="saved"
  >
    <i class="pi pi-check text-xs" />
    {{ $t('general.label.savedAt', { time }) }}
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

// The time a screen last saved, in the system's locale, beside its Save;
// hidden while there is something unsaved.
const props = defineProps<{ at?: Date | null; dirty?: boolean }>()

const time = computed(
  () => props.at?.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' }) || '',
)
</script>
