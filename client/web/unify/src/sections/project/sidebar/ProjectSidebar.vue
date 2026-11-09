<template>
  <div class="flex flex-col h-full px-2 pb-4" data-test-id="project-sidebar">
    <CGroupedNav
      class="flex-1"
      :groups="groups"
      :current="current"
      :search-placeholder="t('project.list.searchPlaceholder')"
      :no-results-label="t('sidebar.noResults')"
    />
  </div>
</template>

<script setup>
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'
import { projectColor, projectIcon } from '../config/projects'
import { useConsoleStore } from '../stores/console'

// The section's project switcher: every project, searchable, the open one
// current. A project row names its chain, so any revision of it counts as
// open.
const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()
const store = useConsoleStore()

const kind = resourceKind('system:project')

onMounted(() => {
  if (!store.loaded) store.load().catch(() => {})
})

const chainOf = p =>
  String(p?.rootProjectID && p.rootProjectID !== '0' ? p.rootProjectID : p?.projectID || '')

const groups = computed(() =>
  itemNavGroups({
    screens: [
      {
        key: 'all',
        label: t('navigation.all.projects'),
        icon: 'pi pi-list',
        to: { name: 'project.list' },
      },
    ],
    heading: t('project.console.landing.title'),
    hue: kind.hue,
    items: store.heads.map(p =>
      itemRow({
        key: chainOf(p),
        label: p.name || t('project.list.untitled'),
        icon: projectIcon(p),
        color: projectColor(p),
        kindIcon: kind.icon,
        labels: p.labels,
        projectID: String(p.projectID),
        to: { name: 'project.open', params: { projectId: String(p.projectID) } },
      }),
    ),
  }),
)

const current = computed(() => {
  const open = store.projectById(route.params.projectId)
  if (open) return chainOf(open)
  return route.name === 'project.list' ? 'all' : ''
})
</script>
