<template>
  <Button
    v-bind="$attrs"
    data-test-id="button-export-workflow"
    :label="$t('general.export')"
    icon="pi pi-download"
    :severity="severity"
    :size="size"
    :disabled="!workflows.length"
    @click="open = true"
  >
    <slot />
  </Button>
  <ExportDialog
    v-model:visible="open"
    kind="workflow"
    :select="workflows.map(id => exportSelector('workflow', id))"
    :name="name"
  />
</template>

<script setup>
import { ref } from 'vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { exportSelector } from '@/components/transfer/transferKinds'

// Export for workflows, by ID: opens the export dialog on them.
defineOptions({ inheritAttrs: false })

defineProps({
  workflows: {
    type: Array,
    default: () => [],
  },

  name: {
    type: String,
    default: '',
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

const open = ref(false)
</script>
