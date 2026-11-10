<template>
  <span
    v-if="status === 'saving'"
    class="flex items-center gap-2 text-sm text-muted-color"
    data-test-id="panel-status"
    data-status="saving"
  >
    <i class="pi pi-spin pi-spinner text-xs" />
    {{ $t('project.console.panel.saving') }}
  </span>
  <span
    v-else-if="status === 'saved' && !dirty"
    class="flex items-center gap-2 text-sm text-muted-color"
    data-test-id="panel-status"
    data-status="saved"
  >
    <i class="pi pi-check text-xs" />
    {{ $t('project.console.panel.savedAt', { time: savedTime }) }}
  </span>
  <span
    v-else-if="status === 'error'"
    class="flex items-center gap-1 text-sm text-red-600 dark:text-red-400"
    data-test-id="panel-status"
    data-status="error"
  >
    <span v-tooltip.bottom="errorText" class="flex items-center gap-2">
      <i class="pi pi-exclamation-circle text-xs" />
      {{ $t('project.console.panel.saveError') }}
    </span>
    <span aria-hidden="true">—</span>
    <Button
      :label="$t('project.console.panel.retry')"
      size="small"
      variant="link"
      class="p-0"
      data-test-id="panel-retry"
      @click="$emit('retry')"
    />
  </span>
</template>

<script setup>
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// An editor's save status beside its Save: saving, saved at, or failed with a
// retry.
const props = defineProps({
  status: { type: String, default: 'idle' },
  savedAt: { type: Date, default: null },
  dirty: { type: Boolean, default: false },
  error: { type: [Error, Object], default: null },
})

defineEmits(['retry'])

const { locale } = useI18n()

const savedTime = computed(
  () =>
    props.savedAt?.toLocaleTimeString(locale.value, { hour: '2-digit', minute: '2-digit' }) || '',
)

const errorText = computed(() => props.error?.message || String(props.error || ''))
</script>
