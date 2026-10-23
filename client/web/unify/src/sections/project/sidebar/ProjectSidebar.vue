<template>
  <div class="flex flex-col h-full" data-test-id="project-sidebar">
    <CSidebarSearchNav
      class="flex-1 min-h-0"
      :items="navItems"
      :active-id="activeId"
      id-key="_id"
      parent-key="_parentId"
      label-key="_label"
      icon-key="_icon"
      hue-key="_hue"
      route-key="_route"
      match-type="exact"
      :placeholder="t('project.list.searchPlaceholder')"
      :no-results-label="t('sidebar.noResults')"
      expand-all
      @select="open"
    />
  </div>
</template>

<script setup>
import { components, resourceKind } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { projectColor, projectIcon } from '../config/projects'
import { useConsoleStore } from '../stores/console'

// The section's project switcher: every project, searchable, the open one
// highlighted. A project row names its chain, so any revision of it counts
// as open.
const { CSidebarSearchNav } = components
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const store = useConsoleStore()

onMounted(() => {
  if (!store.loaded) store.load().catch(() => {})
})

const chainOf = p =>
  String(p?.rootProjectID && p.rootProjectID !== '0' ? p.rootProjectID : p?.projectID || '')

const activeId = computed(() => {
  const open = store.projectById(route.params.projectId)
  return open ? chainOf(open) : ''
})

const navItems = computed(() => [
  {
    _id: 'projects',
    _parentId: '0',
    _label: t('project.console.landing.title'),
    _icon: resourceKind('system:project').icon,
    _hue: resourceKind('system:project').hue,
    _route: { name: 'project.list' },
  },
  ...[...store.heads]
    .sort((a, b) => (a.name || '').localeCompare(b.name || ''))
    .map(p => ({
      _id: chainOf(p),
      _parentId: 'projects',
      _label: p.name || t('project.list.untitled'),
      _icon: projectIcon(p),
      _hue: projectColor(p),
      _projectId: String(p.projectID),
    })),
])

const open = item => {
  if (!item?._projectId) return
  router.push({ name: 'project.open', params: { projectId: item._projectId } })
}
</script>
