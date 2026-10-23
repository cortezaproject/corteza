<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.data-sources.list.title') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col gap-4">
    <CEditorSection
      id="primary"
      resource="system:dal-connection"
      :title="$t('system.data-sources.primary.title')"
      :description="$t('system.data-sources.primary.description')"
      class="shrink-0"
    >
      <template #actions>
        <Button
          v-if="primaryConnection"
          v-tooltip.bottom="$t('general.label.edit')"
          icon="pi pi-pencil"
          text
          rounded
          size="small"
          @click="
            $router.push({
              name: 'system.dataSources.edit',
              params: { connectionID: primaryConnection.connectionID },
            })
          "
        />
      </template>

      <div v-if="loadingPrimary" class="flex items-center justify-center py-4">
        <ProgressSpinner style="width: 2rem; height: 2rem" />
      </div>

      <div v-else-if="primaryConnection" class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div class="flex flex-col">
          <span class="font-medium text-primary text-sm mb-1">
            {{ $t('system.data-sources.primary.name') }}
          </span>
          <span>{{ primaryConnection.meta?.name || '—' }}</span>
        </div>
        <div class="flex flex-col">
          <span class="font-medium text-primary text-sm mb-1">
            {{ $t('system.data-sources.primary.handle') }}
          </span>
          <span>{{ primaryConnection.handle || '—' }}</span>
        </div>
        <div class="flex flex-col">
          <span class="font-medium text-primary text-sm mb-1">
            {{ $t('system.data-sources.primary.location') }}
          </span>
          <span>{{ primaryLocationLabel || '—' }}</span>
        </div>
        <div class="flex flex-col">
          <span class="font-medium text-primary text-sm mb-1">
            {{ $t('system.data-sources.primary.ownership') }}
          </span>
          <span>{{ primaryConnection.meta?.ownership || '—' }}</span>
        </div>
      </div>

      <div v-else class="text-muted-color text-sm py-2">
        {{ $t('general.resourceList.noItems') }}
      </div>
    </CEditorSection>

    <div class="flex-1 min-h-0">
      <CResourceList
        resource="corteza::system:dal-connection"
        :title="$t('system.data-sources.list.title')"
        :description="$t('system.data-sources.list.description')"
        ref="resourceListRef"
        primary-key="connectionID"
        :fields="fields"
        :items="items"
        :filter="filter"
        :filter-defaults="filterDefaults"
        :states="['deleted']"
        :sorting="sorting"
        :pagination="pagination"
        :loading="loading"
        :action-items="getActionsMenuItems"
        :translations="{
          searchPlaceholder: $t('system.data-sources.list.filterForm.query.placeholder'),
          showingPagination: 'general.resourceList.pagination.showing',
          singlePluralPagination: 'general.resourceList.pagination.single',
          prevPagination: $t('general.resourceList.pagination.prev'),
          nextPagination: $t('general.resourceList.pagination.next'),
          recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
          resourceSingle: $t('general.label.data-source.single'),
          resourcePlural: $t('general.label.data-source.plural'),
        }"
        clickable
        class="h-full"
        @update:filter="Object.assign(filter, $event)"
        @sort="handleSort"
        @row-click="
          ({ data }) =>
            $router.push({
              name: 'system.dataSources.edit',
              params: { connectionID: data.connectionID },
            })
        "
        @page-change="handlePageChange"
      >
        <template #header>
          <div class="flex gap-2">
            <Button
              v-if="canCreate"
              :label="$t('system.data-sources.list.add-button')"
              icon="pi pi-plus"
              size="small"
              @click="$router.push({ name: 'system.dataSources.create' })"
            />

            <CPermissionsButton
              v-if="canGrant"
              v-tooltip.bottom="$t('general.label.permissions')"
              resource="corteza::system:dal-connection/*"
            />
          </div>
        </template>

        <template #body-name="{ data }">
          <div class="flex flex-col">
            <div class="flex flex-wrap items-center gap-2">
              <span>{{ data.meta?.name || data.handle || '-' }}</span>
              <CPill
                v-if="connectionIssues(data).length"
                v-tooltip.bottom="connectionIssues(data).join('\n')"
                tone="red"
                variant="outline"
                icon="pi pi-exclamation-triangle"
              >
                {{ $t('system.data-sources.list.unreachable') }}
              </CPill>
            </div>
            <span
              v-if="data.meta?.description"
              class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] mr-10"
            >
              {{ data.meta.description }}
            </span>
          </div>
        </template>

        <template #body-database="{ data }">
          <CTypeChip v-if="databaseOf(data)" icon="pi pi-database" :label="databaseOf(data)" />
          <span v-else class="text-muted-color">
            {{ $t('system.data-sources.list.notConfigured') }}
          </span>
        </template>

        <template #body-location="{ data }">
          <span v-if="locationLabel(data)" class="whitespace-normal break-words">
            {{ locationLabel(data) }}
          </span>
          <span v-else class="text-muted-color">-</span>
        </template>

        <template #body-changedAt="{ data }">
          {{ changedAtText(data) }}
        </template>

        <template #filter>
          <Button
            :label="$t('general.filter.label')"
            icon="pi pi-filter"
            severity="secondary"
            size="small"
            outlined
            @click="toggleFilterMenu"
          />
        </template>
      </CResourceList>
    </div>

    <Popover ref="filterMenu">
      <div class="flex flex-col gap-4 p-2 w-64">
        <CResourceStatusFilter
          :filter="filter"
          :states="['deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
      </div>
    </Popover>
  </CViewContainer>
</template>

<script setup>
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'

const { CEditorSection, CPill, CResourceList, CResourceStatusFilter, CTypeChip, CViewContainer } =
  components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'dal-connection.create'))

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const PRIMARY_TYPE = 'corteza::system:primary-dal-connection'
const EXTERNAL_TYPE = 'corteza::system:dal-connection'

const resourceListRef = ref()
const filterMenu = ref()

const primaryConnection = ref(null)
const loadingPrimary = ref(false)

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

const fields = [
  {
    key: 'name',
    sortable: true,
    header: t('system.data-sources.list.columns.name'),
  },
  {
    key: 'database',
    sortable: false,
    header: t('system.data-sources.list.columns.database'),
  },
  {
    key: 'location',
    sortable: false,
    header: t('system.data-sources.list.columns.location'),
  },
  changedAtField(t('general.columns.changedAt')),
]

// Database products by the scheme a connection string starts with.
const DATABASES = {
  postgres: 'PostgreSQL',
  postgresql: 'PostgreSQL',
  mysql: 'MySQL',
  sqlite3: 'SQLite',
  sqlite: 'SQLite',
  sqlserver: 'SQL Server',
}

// The database a connection reaches, read off its connection string's
// scheme; the string itself, which may hold a password, is never shown.
function databaseOf(connection) {
  const dsn = connection.config?.dal?.params?.dsn || ''
  const scheme = (dsn.match(/^([a-z0-9]+)/i)?.[1] || '').toLowerCase()
  return DATABASES[scheme] || (scheme ? scheme : '')
}

// Problems the server met reaching the connection.
function connectionIssues(connection) {
  return (connection.issues || []).filter(i => i.kind === 'connection' && i.issue).map(i => i.issue)
}

const {
  items,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(
  params => $SystemAPI.dalConnectionListCancellable({ ...params, type: EXTERNAL_TYPE }),
  {
    filter: { query: '', deleted: '0' },
    pagination: { limit: 50 },
  },
)

// Where a connection's data lives: its named place, else its coordinates.
function locationLabel(connection) {
  const loc = connection?.meta?.location || {}
  const name = loc.properties?.name
  const coords = loc.geometry?.coordinates || []
  if (name) return name
  if (coords.length === 2) {
    return coords.map(c => c?.toFixed?.(7) || c).join(', ')
  }
  return ''
}

const primaryLocationLabel = computed(() => locationLabel(primaryConnection.value))

async function loadPrimary() {
  loadingPrimary.value = true
  try {
    const { set = [] } = await $SystemAPI.dalConnectionList({ type: PRIMARY_TYPE })
    primaryConnection.value = set.find(c => c.type === PRIMARY_TYPE) || null
  } catch (e) {
    $toast.toastErrorHandler(t('notification.data-source.fetch.error'))(e)
  } finally {
    loadingPrimary.value = false
  }
}

function getActionsMenuItems(item) {
  const items = []

  if (item.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::system:dal-connection/${item.connectionID}`,
          title: item.meta?.name || item.handle || item.connectionID,
          target: item.meta?.name || item.handle || item.connectionID,
        })
      },
    })
  }

  if (item.canDeleteConnection) {
    if (item.deletedAt) {
      items.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(item),
      })
    } else {
      items.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(item),
      })
    }
  }

  return items
}

function onConfirmDelete(item) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: item.meta?.name || item.handle || item.connectionID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.dalConnectionDelete({ connectionID: item.connectionID })
    $toast.toastSuccess(t('notification.data-source.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.data-source.delete.error'))(e)
  }
}

async function handleRestore(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.dalConnectionUndelete({ connectionID: item.connectionID })
    $toast.toastSuccess(t('notification.data-source.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore data source:', e)
    $toast.toastErrorHandler(t('notification.data-source.restore.error'))(e)
  }
}

onMounted(loadPrimary)
</script>
