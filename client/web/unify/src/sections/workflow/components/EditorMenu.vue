<template>
  <template v-if="items.length">
    <Button
      v-tooltip.bottom="$t('editor.more-actions')"
      data-test-id="button-workflow-menu"
      icon="pi pi-ellipsis-v"
      severity="secondary"
      size="small"
      :aria-label="$t('editor.more-actions')"
      aria-haspopup="true"
      @click="menu.toggle($event)"
    />
    <Menu ref="menu" :model="items" popup data-test-id="workflow-menu" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="workflow"
      :select="[exportSelector('workflow', workflow.workflowID)]"
      :name="name"
      :unsaved="unsaved"
    />
  </template>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { usePermissions } from '@planetcrust/human-vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import { exportSelector } from '@/components/transfer/transferKinds'
import { editorMenuActions } from './editorMenu'

// The editor's three-dot menu: what can be done with the whole workflow
// besides configuring it.
const props = defineProps({
  workflow: { type: Object, default: () => ({}) },
  // The canvas holds changes not yet saved
  unsaved: { type: Boolean, default: false },
})

const { t } = useI18n()
const { open: openPermissions } = usePermissions()

const menu = ref(null)
const exportOpen = ref(false)

const name = computed(
  () => props.workflow.meta?.name || props.workflow.handle || props.workflow.workflowID,
)

const ITEMS = {
  export: () => ({
    label: t('general.export'),
    icon: 'pi pi-download',
    command: () => (exportOpen.value = true),
  }),
  permissions: () => ({
    label: t('general.label.permissions'),
    icon: 'pi pi-lock',
    command: () =>
      openPermissions({
        resource: `corteza::automation:workflow/${props.workflow.workflowID}`,
        title: name.value,
        target: name.value,
      }),
  }),
}

const items = computed(() => editorMenuActions(props.workflow).map(key => ITEMS[key]()))
</script>
