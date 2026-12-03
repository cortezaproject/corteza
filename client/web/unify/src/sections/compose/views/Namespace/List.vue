<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('namespace.title') }}</span>
  </Teleport>

  <CViewContainer>
    <div
      v-if="viewMode === 'cards'"
      class="h-full w-full max-w-7xl mx-auto flex flex-col min-w-0 overflow-hidden gap-4"
    >
      <CPageHeader
        resource="corteza::compose:namespace"
        :title="$t('namespace.title')"
        :description="$t('namespace.manage.description')"
        class="shrink-0"
      >
        <template #actions>
          <CSegmented
            :model-value="viewMode"
            :options="viewModeOptions"
            option-value="key"
            test-id="namespace-view"
            @update:model-value="viewMode = $event"
          />
        </template>
        <template #toolbar>
          <div
            class="px-4 py-3 flex flex-wrap items-center justify-between gap-3 border-t border-surface"
          >
            <div class="flex-1 min-w-0 flex items-center gap-2">
              <CRouterLinkButton
                v-if="governedOnly && canCreateProject"
                :to="{ name: 'project.list' }"
                :label="$t('namespace.manage.toolbar.buttons.new-project')"
                icon="pi pi-plus"
                size="small"
                data-test-id="namespace-new-project"
              />
              <template v-else-if="!governedOnly">
                <CRouterLinkButton
                  v-if="canCreate"
                  :to="{ name: 'namespace.create' }"
                  :label="$t('namespace.manage.toolbar.buttons.create')"
                  icon="pi pi-plus"
                  size="small"
                />
                <Button
                  v-if="canImport"
                  :label="$t('general.transfer.import.button')"
                  icon="pi pi-upload"
                  size="small"
                  severity="secondary"
                  data-test-id="namespace-import"
                  @click="importOpen = true"
                />
              </template>
              <Button
                v-if="!governedOnly"
                data-test-id="button-export-listed"
                :label="$t('general.export')"
                icon="pi pi-download"
                size="small"
                severity="secondary"
                :disabled="!listedExport.length"
                @click="exportListed"
              />
              <CPermissionsButton
                v-if="canGrant"
                v-tooltip.bottom="$t('general.label.permissions')"
                resource="corteza::compose:namespace/*"
              />
            </div>
            <div class="flex-1 flex items-center justify-end gap-2">
              <Button
                :label="$t('general.filter.label')"
                icon="pi pi-filter"
                severity="secondary"
                size="small"
                outlined
                :badge="filterBadge"
                data-test-id="namespace-filter"
                @click="toggleFilterMenu"
              />
              <CInputSearch
                v-model="query"
                :placeholder="$t('namespace.searchPlaceholder')"
                size="small"
                class="flex-1 min-w-0 max-w-xl"
              />
            </div>
          </div>
        </template>
      </CPageHeader>

      <div
        v-if="projectsReady && !areNamespacesVisible"
        class="flex items-center justify-center p-4 text-muted-color"
        data-test-id="namespace-grid-empty"
      >
        {{ $t('general.resourceList.noItems') }}
      </div>
      <div v-else class="flex-1 overflow-auto min-h-0 min-w-0">
        <CCardGrid v-if="!projectsReady" class="py-2" loading />
        <CCardGrid v-else class="py-2" data-test-id="namespace-grid">
          <CCard
            v-for="namespace in sortedNamespaces"
            v-show="isNamespaceVisible(namespace)"
            :key="namespace.namespaceID"
            :title="namespace.name"
            :clickable="namespace.enabled"
            :data-test-id="`namespace-card-${namespace.namespaceID}`"
            @click="openNamespace(namespace)"
          >
            <template #title>
              <span class="inline-flex flex-wrap items-center gap-2 min-w-0 max-w-full">
                <span class="min-w-0 [overflow-wrap:anywhere]">{{ namespace.name }}</span>
                <CLabelList :labels="namespace.labels" :projectID="namespace.projectID" />
              </span>
            </template>
            <template v-if="captionOf(namespace)" #subtitle>
              <span class="whitespace-normal break-words" data-test-id="namespace-card-subtitle">
                {{ captionOf(namespace) }}
              </span>
            </template>
            <template #icon>
              <NamespaceTile :namespace="namespace" lift />
            </template>
            <CMarkdownLine v-if="namespace.meta.description" :source="namespace.meta.description" />
            <template v-if="projectOf(namespace)" #chips>
              <CEntityTag
                :name="projectOf(namespace).name"
                :detail="projectOf(namespace).version"
                :icon="projectOf(namespace).icon"
                :hue="projectOf(namespace).hue"
                data-test-id="namespace-card-project"
              />
            </template>
            <template #meta>
              <span data-test-id="namespace-card-updated">
                {{ $t('namespace.card.updated', { date: updatedAgo(namespace) }) }}
              </span>
            </template>
            <template v-if="!namespace.enabled" #footer-end>
              <CPill tone="amber" icon="pi pi-ban" data-test-id="namespace-card-disabled">
                {{ $t('namespace.card.disabled') }}
              </CPill>
            </template>
            <template v-if="getActionsMenuItems(namespace).length" #menu>
              <Button
                v-tooltip.bottom="$t('namespace.card.actions')"
                icon="pi pi-ellipsis-v"
                size="small"
                severity="secondary"
                text
                :aria-label="$t('namespace.card.actions')"
                data-test-id="namespace-card-menu"
                @click="showCardMenu($event, namespace)"
              />
            </template>
          </CCard>
        </CCardGrid>
      </div>
    </div>

    <CResourceList
      resource="corteza::compose:namespace"
      :title="$t('namespace.title')"
      :description="$t('namespace.manage.description')"
      v-else
      primary-key="namespaceID"
      :fields="namespaceFields"
      :items="namespaceList"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.namespace.single'),
        resourcePlural: $t('general.label.namespace.plural'),
        searchPlaceholder: $t('namespace.searchPlaceholder'),
      }"
      clickable
      class="h-full w-full max-w-7xl mx-auto"
      @sort="handleSort"
      @search="filterList"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
      @update:filter="onFilterUpdate"
    >
      <template #actions>
        <CSegmented
          :model-value="viewMode"
          :options="viewModeOptions"
          option-value="key"
          test-id="namespace-view"
          @update:model-value="viewMode = $event"
        />
      </template>

      <template #filter>
        <div class="flex items-center gap-2">
          <Button
            :label="$t('general.filter.label')"
            icon="pi pi-filter"
            severity="secondary"
            size="small"
            outlined
            :badge="filterBadge"
            data-test-id="namespace-filter"
            @click="toggleFilterMenu"
          />
        </div>
      </template>

      <template #header>
        <div class="flex items-center gap-2">
          <CRouterLinkButton
            v-if="governedOnly && canCreateProject"
            :to="{ name: 'project.list' }"
            :label="$t('namespace.manage.toolbar.buttons.new-project')"
            icon="pi pi-plus"
            size="small"
            data-test-id="namespace-new-project"
          />
          <template v-else-if="!governedOnly">
            <CRouterLinkButton
              v-if="canCreate"
              :to="{ name: 'namespace.create' }"
              :label="$t('namespace.manage.toolbar.buttons.create')"
              icon="pi pi-plus"
              size="small"
            />
            <Button
              v-if="canImport"
              :label="$t('general.transfer.import.button')"
              icon="pi pi-upload"
              size="small"
              severity="secondary"
              data-test-id="namespace-import"
              @click="importOpen = true"
            />
          </template>
          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::compose:namespace/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-2">
          <NamespaceTile :namespace="data" class="me-1" lift />
          <div class="flex flex-col min-w-0">
            <span class="flex flex-wrap items-center gap-2">
              <span class="text-sm whitespace-normal break-words">{{ data.name || '—' }}</span>
              <CLabelList :labels="data.labels" :projectID="data.projectID" />
            </span>
            <span
              v-if="data.meta?.subtitle"
              class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
              data-test-id="namespace-row-subtitle"
            >
              {{ data.meta.subtitle }}
            </span>
            <CEntityTag
              v-if="projectOf(data)"
              class="self-start mt-1"
              :name="projectOf(data).name"
              :detail="projectOf(data).version"
              :icon="projectOf(data).icon"
              :hue="projectOf(data).hue"
              data-test-id="namespace-row-project"
            />
          </div>
        </div>
      </template>

      <template #body-description="{ data }">
        <span class="text-description" data-test-id="namespace-row-description">
          <CMarkdownLine :source="data.meta?.description" />
        </span>
      </template>

      <template #body-changedAt="{ data }">
        {{ changedAtText(data) }}
      </template>
    </CResourceList>
  </CViewContainer>

  <!-- One status filter for both modes -->
  <Popover ref="filterMenu">
    <div class="p-2 w-64">
      <div class="flex flex-col gap-4">
        <CResourceStatusFilter
          :filter="filter"
          :states="NAMESPACE_STATES"
          all
          @update:filter="onFilterUpdate"
        />
        <CLabelFilter
          :model-value="filter.labels"
          @update:model-value="onFilterUpdate({ labels: $event })"
        />
      </div>
    </div>
  </Popover>

  <ImportDialog v-model:visible="importOpen" @imported="onImported" />
  <ExportDialog
    v-model:visible="exportOpen"
    kind="namespace"
    :select="exportSelect"
    :name="exportName"
  />

  <!-- One popup shared by every card's actions button -->
  <Menu ref="cardMenuRef" :model="cardMenuItems" popup>
    <template #item="{ item, props: menuProps }">
      <a v-ripple v-bind="menuProps.action" :class="item.class">
        <span :class="item.icon" />
        <span class="ms-2">{{ item.label }}</span>
      </a>
    </template>
  </Menu>
</template>

<script>
// Project labels, kept across visits to the list for the session.
const projectLabels = { byID: {}, loaded: false }
</script>

<script setup>
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import {
  exportSelector,
  listedSelectors,
  mayExportNamespace,
} from '@/components/transfer/transferKinds'
import NamespaceTile from '@/sections/compose/components/NamespaceTile.vue'
import { useNamespaceStore } from '@planetcrust/human-vue'
import {
  changedAtText,
  changedAtField,
  components,
  labelKeys,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'
import { projectColor, projectIcon } from '@/sections/project/config/projects'
import { relativeTime } from '@/sections/project/utils/time'
import { useViewMode } from '@/sections/project/composables/useViewMode'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { listAll } from '@/utils/listAll'
const {
  CCard,
  CCardGrid,
  CEntityTag,
  CInputSearch,
  CLabelFilter,
  CLabelList,
  CMarkdownLine,
  CPageHeader,
  CPermissionsButton,
  CPill,
  CResourceList,
  CResourceStatusFilter,
  CRouterLinkButton,
  CSegmented,
  CViewContainer,
} = components

const { t, locale } = useI18n()
const router = useRouter()
const $ComposeAPI = inject('$ComposeAPI')
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')

const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const namespaceStore = useNamespaceStore()
const rbac = useRBACStore()

const canGrant = computed(() => rbac.can('compose/', 'grant'))
const canCreate = computed(() => rbac.can('compose/', 'namespace.create'))
const canImport = computed(() => rbac.can('compose/', 'namespaces.import'))

// While the instance only allows governed projects, a namespace is made by
// creating a project: New leads to the console for whoever may create one.
const $Settings = inject('$Settings')
const governedOnly = computed(() => !!$Settings?.get('compose.namespace.governedOnly', false))
const canCreateProject = computed(() => rbac.can('system/', 'project.create'))

// Cards or a list, remembered in this browser.
const { mode: storedView, setMode: setView } = useViewMode('compose.namespaces')
const viewMode = computed({ get: () => storedView.value, set: setView })
const viewModeOptions = computed(() => [
  { key: 'cards', icon: 'pi pi-th-large', label: t('namespace.view-mode.cards') },
  { key: 'list', icon: 'pi pi-list', label: t('namespace.view-mode.list') },
])

// Cards mode
const query = ref('')

const normalizedQuery = computed(() => (query.value || '').trim().toUpperCase())

const isNamespaceVisible = namespace => {
  if (!matchesStatus(namespace) || !matchesLabels(namespace)) return false
  const q = normalizedQuery.value
  if (!q) return true
  return (namespace.slug + namespace.name).toUpperCase().indexOf(q) > -1
}

// The status filter, shared by both modes: the list sends `disabled` to the
// server, the cards apply it to the store's set the same way ('0' hides
// disabled namespaces, '2' shows only them).
const NAMESPACE_STATES = ['disabled']

function matchesStatus(namespace) {
  switch (String(filter.disabled)) {
    case '0':
      return !!namespace.enabled
    case '2':
      return !namespace.enabled
    default:
      return true
  }
}

// The Labels filter on the cards: a namespace carries every key picked.
function matchesLabels(namespace) {
  const carried = namespace.labels || {}
  return labelKeys(filter.labels).every(k => Object.prototype.hasOwnProperty.call(carried, k))
}

const filterMenu = ref()
function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// Each mode has its own Filter button; an open popover would lose its anchor.
watch(viewMode, () => filterMenu.value?.hide())

// Counts the filters on the Filter button that differ from their default.
const filterBadge = computed(() => {
  const n =
    (String(filter.disabled) === String(filterDefaults.disabled) ? 0 : 1) +
    (labelKeys(filter.labels).length ? 1 : 0)
  return n ? String(n) : undefined
})

const sortedNamespaces = computed(() =>
  [...namespaceStore.set].sort((a, b) =>
    (a.name || '').localeCompare(b.name || '', undefined, { sensitivity: 'base' }),
  ),
)

const areNamespacesVisible = computed(() => sortedNamespaces.value.some(isNamespaceVisible))

// "Updated 2 hours ago", as on project cards.
const updatedAgo = namespace =>
  relativeTime(namespace.updatedAt || namespace.createdAt, locale.value)

const openNamespace = namespace =>
  router.push({ name: 'pages', params: { slug: namespace.slug || namespace.namespaceID } })

// The name, version, icon and colour of every project version, by ID, read in
// one call; held for the session (projectLabels) so a later visit shows them at
// once and refreshes them behind the cards.
const projectNames = ref(projectLabels.byID)
const projectsReady = ref(projectLabels.loaded)

const projectOf = namespace => projectNames.value[String(namespace.projectID || '')] || null

// The line under a card's title: the namespace's subtitle, else its slug.
const captionOf = namespace => namespace.meta?.subtitle || namespace.slug || ''

listAll($SystemAPI, 'projectList', { limit: 1000 })
  .then(({ set = [] } = {}) => {
    const byID = {}
    for (const p of set || []) {
      const name = p?.meta?.short || p?.handle || ''
      if (name) {
        byID[String(p.projectID)] = {
          name,
          version: `v${(Number(p.revision) || 0) + 1}`,
          icon: projectIcon(p),
          hue: projectColor(p),
        }
      }
    }
    projectLabels.byID = byID
    projectNames.value = byID
  })
  .catch(() => {})
  .finally(() => {
    projectLabels.loaded = true
    projectsReady.value = true
  })

const cardMenuRef = ref()
const cardMenuItems = ref([])

// show() rather than toggle(): one popup serves every card, so clicking a second
// card's button must re-anchor and open there rather than close the first.
function showCardMenu(event, namespace) {
  cardMenuItems.value = getActionsMenuItems(namespace)
  cardMenuRef.value?.show(event, event.currentTarget)
}

// List mode
const namespaceFields = [
  {
    key: 'name',
    sortable: true,
    header: t('namespace.manage.table.columns.name'),
    style: 'max-width: 32rem;',
  },
  {
    key: 'description',
    header: t('namespace.manage.table.columns.description'),
    style: 'max-width: 32rem;',
  },
  changedAtField(t('general.columns.changedAt')),
]

const {
  items: namespaceList,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(params => $ComposeAPI.namespaceListCancellable(params), {
  filter: { query: '', disabled: '0', labels: [] },
  pagination: { limit: 50 },
})

function handleRowClick({ data }) {
  router.push({
    name: 'pages',
    params: { slug: data.slug || data.namespaceID },
  })
}

function onFilterUpdate(newFilter) {
  Object.assign(filter, newFilter)
}

function goToEdit(namespace) {
  router.push({
    name: 'namespace.edit',
    params: { slug: namespace.slug || namespace.namespaceID },
  })
}

const getActionsMenuItems = namespace => {
  const items = []

  if (namespace.canUpdateNamespace) {
    items.push({
      label: t('general.label.edit'),
      icon: 'pi pi-pencil',
      command: () => goToEdit(namespace),
    })
  }

  if (mayExportNamespace(namespace)) {
    items.push({
      label: t('namespace.export'),
      icon: 'pi pi-download',
      command: () => exportNamespace(namespace),
    })
  }

  if (namespace.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        openPermissions({
          resource: `corteza::compose:namespace/${namespace.namespaceID}`,
          title: namespace.name || namespace.slug || namespace.namespaceID,
        })
      },
    })
  }

  if (namespace.canDeleteNamespace) {
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => handleDelete(namespace),
    })
  }

  return items
}

function handleDelete(namespace) {
  confirmDelete({
    message: t('namespace.manage.delete.confirm', {
      name: namespace.name || namespace.slug || namespace.namespaceID,
    }),
    header: t('general.label.delete'),
    onConfirm: () => {
      // Through the store, not the API: the store drops the namespace from the
      // shared set, which is what the card grid and every sidebar read. A bare
      // API call leaves it in all of them until a page reload, because the
      // store's load only upserts.
      namespaceStore
        .delete({ namespaceID: namespace.namespaceID })
        .then(() => {
          $toast.toastSuccess(t('namespace.manage.delete.success'))
          refreshAll()
        })
        .catch(error => {
          $toast.toastDanger(error.message || t('namespace.manage.delete.error'))
        })
    },
  })
}

// The export and import dialogs, one of each for every namespace
const importOpen = ref(false)
const exportOpen = ref(false)
const exportSelect = ref([])
const exportName = ref('')

function exportNamespace(namespace) {
  exportSelect.value = [exportSelector('namespace', namespace.slug || namespace.namespaceID)]
  exportName.value = namespace.name || namespace.slug || namespace.namespaceID
  exportOpen.value = true
}

function onImported() {
  namespaceStore.load({ force: true }).catch(() => {})
  filterList()
}

function refreshAll() {
  namespaceStore.load()
  filterList()
}

// What the toolbar's Export takes: every listed namespace that may be exported
const listedExport = computed(() => listedSelectors('namespace', namespaceList.value))

function exportListed() {
  exportSelect.value = [...listedExport.value]
  exportName.value = t('general.transfer.export.namespaces', listedExport.value.length)
  exportOpen.value = true
}
</script>
