<template>
  <div class="flex flex-col h-full px-3 pb-4">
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
import {
  ASSISTANT_LOGO_URL,
  components,
  isShippedFace,
  resourceKind,
  useAgentStore,
} from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()

const agentStore = useAgentStore()

// The shell does global setup only; each section fetches what its own nav needs.
onMounted(() => {
  if (!agentStore.list.length) {
    agentStore.fetchList()
  }
})

const kind = resourceKind('system:agent')

const groups = computed(() =>
  itemNavGroups({
    screens: [
      {
        key: 'all',
        label: t('navigation.all.agents'),
        icon: kind.icon,
        hue: kind.hue,
        to: { name: 'agentic' },
      },
    ],
    heading: t('navigation.agents'),
    hue: kind.hue,
    items: agentStore.list.map(a => ({
      ...itemRow({
        key: a.agentID,
        label: a.meta?.short || a.handle || t('agent.list.untitled'),
        search: a.handle,
        icon: a.meta?.icon,
        color: a.meta?.color,
        to: { name: 'agentic.edit', params: { agentID: a.agentID } },
        brand: a.meta?.system
          ? { label: t('agent.list.builtIn'), icon: 'pi pi-verified' }
          : undefined,
      }),
      // the shipped assistant wears the @ logo
      ...(isShippedFace(a.meta) ? { icon: '', image: ASSISTANT_LOGO_URL, fill: true } : {}),
    })),
  }),
)

const current = computed(() => (route.params.agentID ? String(route.params.agentID) : ''))
</script>
