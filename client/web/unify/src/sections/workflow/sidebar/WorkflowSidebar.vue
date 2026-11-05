<template>
  <div class="flex flex-col h-full px-2 pb-4">
    <CGroupedNav
      class="flex-1"
      :groups="groups"
      :current="current"
      :search-placeholder="t('general.workflow.searchPlaceholder')"
      :no-results-label="t('sidebar.noResults')"
    />
  </div>
</template>

<script setup>
import { CONCERN_HUES, components, resourceKind, useWorkflowStore } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()

const kind = resourceKind('automation:workflow')
const workflowStore = useWorkflowStore()

// The shell does global setup only; each section fetches what its own nav
// needs: every workflow, disabled ones included.
onMounted(() => {
  if (!workflowStore.list.length) {
    workflowStore.fetchList({ disabled: 1 })
  }
})

const groups = computed(() =>
  itemNavGroups({
    screens: [
      {
        key: 'all',
        label: t('navigation.all.workflows'),
        icon: 'pi pi-list',
        to: { name: 'workflow.list' },
      },
    ],
    heading: t('navigation.workflows'),
    hue: CONCERN_HUES.automation,
    items: workflowStore.list.map(w =>
      itemRow({
        key: w.workflowID,
        label: w.meta?.name || w.handle || t('workflow.untitled'),
        search: w.handle,
        icon: w.meta?.icon,
        color: w.meta?.color,
        kindIcon: kind.icon,
        labels: w.labels,
        projectID: w.projectID,
        to: { name: 'workflow.edit', params: { workflowID: w.workflowID } },
      }),
    ),
  }),
)

const current = computed(() => (route.params.workflowID ? String(route.params.workflowID) : ''))
</script>
