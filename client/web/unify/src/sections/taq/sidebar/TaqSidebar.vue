<template>
  <div class="flex flex-col h-full px-2 pb-4">
    <CGroupedNav
      class="flex-1"
      :groups="groups"
      :current="current"
      :search-placeholder="t('list.filterForm.query.placeholder')"
      :no-results-label="t('sidebar.noResults')"
    />
  </div>
</template>

<script setup>
import { CONCERN_HUES, components, resourceKind, useAutomationStore } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()

const kind = resourceKind('automation:ng-automation')
const automationStore = useAutomationStore()

// The drawer loads the list it renders; the builder loads its own catalog.
onMounted(() => {
  if (!automationStore.list.length) {
    automationStore.fetchList()
  }
})

const groups = computed(() =>
  itemNavGroups({
    screens: [
      {
        key: 'all',
        label: t('navigation.all.taqs'),
        icon: kind.icon,
        hue: CONCERN_HUES.automation,
        to: { name: 'taq' },
      },
    ],
    heading: t('navigation.taqs'),
    hue: CONCERN_HUES.automation,
    items: automationStore.list.map(a =>
      itemRow({
        key: a.automationID,
        label: a.meta?.short || t('list.untitled'),
        search: a.handle,
        icon: a.meta?.icon,
        color: a.meta?.color,
        // A TAQ shows only an icon of its own; the kind's heads All TAQs.
        kindIcon: '',
        labels: a.labels,
        projectID: a.projectID,
        to: { name: 'taq.builder-edit', params: { id: a.automationID } },
      }),
    ),
  }),
)

const current = computed(() => (route.name === 'taq.builder-edit' ? route.params.id : ''))
</script>
