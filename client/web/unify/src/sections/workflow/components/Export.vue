<template>
  <Button
    data-test-id="button-export-workflow"
    :label="$t('general.export')"
    icon="pi pi-download"
    :severity="severity"
    :size="size"
    :loading="exporting"
    :disabled="!workflows.length"
    @click="onExport"
  >
    <slot />
  </Button>
</template>

<script setup>
import { inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useToast } from 'primevue/usetoast'
import { exportWorkflows } from '../lib/exportWorkflows'

const props = defineProps({
  workflows: {
    type: Array,
    default: () => [],
  },

  fileName: {
    type: String,
    default: 'workflows-export',
  },

  size: {
    type: String,
    default: undefined,
  },

  severity: {
    type: String,
    default: 'secondary',
  },
})

const $AutomationAPI = inject('$AutomationAPI')
const { t } = useI18n()
const toast = useToast()
const exporting = ref(false)

async function onExport() {
  exporting.value = true
  try {
    await exportWorkflows($AutomationAPI, props.workflows, props.fileName)
  } catch (e) {
    toast.add({
      severity: 'error',
      summary: t('notification.export-failed'),
      detail: e?.message,
      life: 8000,
    })
  } finally {
    exporting.value = false
  }
}
</script>
