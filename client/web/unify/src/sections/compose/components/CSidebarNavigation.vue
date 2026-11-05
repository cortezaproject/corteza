<template>
  <!-- The nav scrolls its own rows under a search box that stays put; the admin
       panel sits at the foot while the pages leave room and travels with them
       once they do not. -->
  <div class="flex flex-col min-h-0 border-t surface-border px-2 pb-4">
    <CGroupedNav
      class="flex-1"
      :groups="groups"
      :current="current"
      :search-placeholder="searchPlaceholder"
      :no-results-label="$t('sidebar.noResults')"
    />
  </div>
</template>

<script setup>
import {
  components,
  resourceKind,
  useModuleStore,
  useNamespaceStore,
  usePageStore,
} from '@planetcrust/human-vue'
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { composeCurrent, composeNavGroups } from '../sidebar/composeNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()
const $ComposeAPI = inject('$ComposeAPI')

const moduleStore = useModuleStore()
const namespaceStore = useNamespaceStore()
const pageStore = usePageStore()

const searchPlaceholder = computed(() =>
  String(route.name || '').startsWith('admin.')
    ? t('sidebar.searchPlaceholder.admin')
    : t('sidebar.searchPlaceholder.public'),
)

// The admin panel opens on the namespace's `manage` op and nothing else. Without
// it the group is absent rather than disabled: every entry in it leads to a
// screen the server refuses.
const canManageNamespace = computed(
  () => !!namespaceStore.getByUrlPart(route.params.slug)?.canManageNamespace,
)

const groups = computed(() =>
  composeNavGroups({
    slug: route.params.slug,
    pages: pageStore.set,
    modules: moduleStore.set,
    canManage: canManageNamespace.value,
    icons: {
      page: resourceKind('compose:page').icon,
      module: resourceKind('compose:module').icon,
      chart: resourceKind('compose:chart').icon,
    },
    labels: {
      pages: t('sidebar.pages'),
      adminPanel: t('sidebar.adminPanel'),
      modules: t('sidebar.modules'),
      charts: t('sidebar.charts'),
    },
    baseURL: $ComposeAPI?.baseURL || '',
  }),
)

const current = computed(() => composeCurrent(route))
</script>
