<template>
  <div class="flex flex-col h-full px-2 pb-4">
    <CGroupedNav
      class="flex-1"
      :groups="groups"
      :current="current"
      :search-placeholder="t('agent.list.searchPlaceholder')"
      :no-results-label="t('sidebar.noResults')"
    />
  </div>
</template>

<script setup>
import { CONCERN_HUES, components, resourceKind, useAgentStore } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()

const kind = resourceKind('system:agent')
const agentStore = useAgentStore()

// The shell does global setup only; each section fetches what its own nav needs.
onMounted(() => {
  if (!agentStore.list.length) {
    agentStore.fetchList()
  }
})

const groups = computed(() =>
  itemNavGroups({
    screens: [
      {
        key: 'all',
        label: t('navigation.all.agents'),
        icon: 'pi pi-list',
        to: { name: 'agentic' },
      },
    ],
    heading: t('navigation.agents'),
    hue: CONCERN_HUES.ai,
    items: agentStore.list.map(a =>
      itemRow({
        key: a.agentID,
        label: a.meta?.short || a.handle || t('agent.list.untitled'),
        search: a.handle,
        icon: a.meta?.icon,
        color: a.meta?.color,
        kindIcon: kind.icon,
        labels: a.labels,
        projectID: a.projectID,
        to: { name: 'agentic.edit', params: { agentID: a.agentID } },
      }),
    ),
  }),
)

const current = computed(() => (route.params.agentID ? String(route.params.agentID) : ''))
</script>
