<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.applications.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::system:application"
      :title="$t('system.applications.list.title')"
      :description="$t('system.applications.list.description')"
      ref="resourceListRef"
      primary-key="applicationID"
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
        searchPlaceholder: $t('system.applications.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.application.single'),
        resourcePlural: $t('general.label.application.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({
            name: 'system.applications.edit',
            params: { applicationID: data.applicationID },
          })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('system.applications.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'system.applications.create' })"
          />

          <Button
            v-if="canImport"
            data-test-id="button-import-application"
            :label="$t('general.transfer.import.button')"
            icon="pi pi-upload"
            size="small"
            severity="secondary"
            @click="importOpen = true"
          />

          <Button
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
            resource="corteza::system:application/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile
            :icon="appTile(data).icon"
            :color="appTile(data).hue"
            :image="
              appTile(data).icon ? '' : resolveAppLogoUrl(data, $SystemAPI.baseURL, appIconMap)
            "
            kind="system:application"
          />
          <div class="flex flex-col min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span>{{ data.name || '-' }}</span>
              <CTypeChip
                v-if="data.unify?.kind === 'custom'"
                icon="pi pi-code"
                :label="$t('system.applications.list.kind.custom')"
              />
              <CPill v-if="!data.enabled" tone="amber" variant="outline" icon="pi pi-ban">
                {{ $t('general.label.disabled') }}
              </CPill>
              <CPill
                v-if="!data.unify?.listed"
                v-tooltip.bottom="$t('system.applications.list.unlistedHint')"
                tone="slate"
                variant="outline"
                icon="pi pi-eye-slash"
              >
                {{ $t('system.applications.list.unlisted') }}
              </CPill>
              <CLabelList :labels="data.labels" :projectID="data.projectID" />
            </div>
            <span
              v-if="data.meta?.description"
              class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
            >
              <CMarkdownLine :source="data.meta.description" />
            </span>
          </div>
        </div>
      </template>

      <template #body-opensAt="{ data }">
        <span
          v-if="data.unify?.url"
          class="text-sm whitespace-normal break-all max-w-xs inline-block"
        >
          {{ data.unify.url }}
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

    <Popover ref="filterMenu">
      <div class="flex flex-col gap-4 p-2 w-64">
        <CResourceStatusFilter
          :filter="filter"
          :states="['deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
        <CLabelFilter
          :model-value="filter.labels"
          @update:model-value="Object.assign(filter, { labels: $event })"
        />
      </div>
    </Popover>

    <ImportDialog v-model:visible="importOpen" @imported="filterList()" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="application"
      :select="exportSelect"
      :name="exportName"
    />
  </CViewContainer>
</template>

<script setup>
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { listedSelectors, mayExportApplication } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import ItemTile from '@/components/ItemTile.vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  appTile,
  changedAtText,
  changedAtField,
  components,
  resolveAppLogoUrl,
  useApplicationsStore,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'
import { appIconMap } from '@/utils/appIcons'

const {
  CLabelFilter,
  CLabelList,
  CMarkdownLine,
  CPill,
  CResourceList,
  CResourceStatusFilter,
  CTypeChip,
  CViewContainer,
} = components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'application.create'))
const canImport = computed(() => rbac.can('system/', 'applications.import'))

// The one import, and the export of a application outside a project
const { importOpen, exportOpen, exportSelect, exportName, openExport, openExportListed } =
  useTransfer()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const applicationsStore = useApplicationsStore()

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

const fields = [
  {
    key: 'name',
    sortable: true,
    header: t('system.applications.list.columns.name'),
  },
  {
    key: 'opensAt',
    sortable: false,
    header: t('system.applications.list.columns.opensAt'),
  },
  changedAtField(t('general.columns.changedAt')),
]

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
} = useResourceList(params => $SystemAPI.applicationListCancellable({ ...params }), {
  filter: { query: '', deleted: '0', labels: [] },
  pagination: { limit: 50 },
})

function getActionsMenuItems(item) {
  const menuItems = []

  if (item.canGrant) {
    menuItems.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::system:application/${item.applicationID}`,
          title: item.name || item.applicationID,
          target: item.name || item.applicationID,
        })
      },
    })
  }

  if (!item.deletedAt && mayExportApplication(item)) {
    menuItems.push({
      label: t('general.export'),
      icon: 'pi pi-download',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openExport('application', item, item.name)
      },
    })
  }

  if (item.canDeleteApplication) {
    if (menuItems.length > 0) menuItems.push({ separator: true })
    if (item.deletedAt) {
      menuItems.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(item),
      })
    } else {
      menuItems.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(item),
      })
    }
  }

  return menuItems
}

function onConfirmDelete(item) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: item.name || item.applicationID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await applicationsStore.delete(item.applicationID)
    $toast.toastSuccess(t('notification.application.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.application.delete.error'))(e)
  }
}

async function handleRestore(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await applicationsStore.restore(item.applicationID)
    $toast.toastSuccess(t('notification.application.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore application:', e)
    $toast.toastErrorHandler(t('notification.application.restore.error'))(e)
  }
}

// What the toolbar's Export takes: every listed application that may be exported
const listedExport = computed(() => listedSelectors('application', items.value))

function exportListed() {
  openExportListed(
    listedExport.value,
    t('general.transfer.export.applications', listedExport.value.length),
  )
}
</script>
