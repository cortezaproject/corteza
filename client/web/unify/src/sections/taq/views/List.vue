<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::automation:ng-automation"
      :title="$t('list.title')"
      :description="$t('list.description')"
      ref="resourceListRef"
      primary-key="automationID"
      :fields="listFields"
      :items="items"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :states="['disabled', 'deleted']"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.taq.single'),
        resourcePlural: $t('general.label.taq.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('list.new')"
            icon="pi pi-plus"
            size="small"
            @click="openCreateDialog"
          />
          <Button
            v-if="canImport"
            data-test-id="button-import-taq"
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
            resource="corteza::automation:ng-automation/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile
            :icon="data.meta?.icon"
            :color="data.meta?.color"
            kind="automation:ng-automation"
          />
          <div class="flex flex-col">
            <div class="flex flex-wrap items-center gap-2">
              <span>{{ data.meta?.short || $t('list.untitled') }}</span>
              <CPill
                v-if="issuesOf(data).length"
                v-tooltip.bottom="
                  issuesOf(data)
                    .map(i => i.message)
                    .join('\n')
                "
                tone="negative"
                variant="outline"
                icon="pi pi-exclamation-triangle"
                data-test-id="taq-list-issues"
              >
                {{ $t('automation.taq.list.issues', issuesOf(data).length) }}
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

      <template #body-enabled="{ data }">
        <CPill :tone="data.enabled ? 'positive' : 'neutral'">
          {{ data.enabled ? $t('list.active') : $t('list.disabled') }}
        </CPill>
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
          :states="['disabled', 'deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
        <CLabelFilter
          :model-value="filter.labels"
          @update:model-value="Object.assign(filter, { labels: $event })"
        />
      </div>
    </Popover>

    <!-- Create TAQ Dialog -->
    <TaqConfigModal v-model:visible="showCreateDialog" mode="create" />

    <ImportDialog v-model:visible="importOpen" @imported="onImported" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="taq"
      :select="exportSelect"
      :name="exportName"
    />
  </CViewContainer>
</template>

<script setup>
import ItemTile from '@/components/ItemTile.vue'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import TaqConfigModal from '../components/common/TaqConfigModal.vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { listedSelectors, mayExportTAQ } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import { useAutomationStore } from '@planetcrust/human-vue'

const {
  CLabelFilter,
  CLabelList,
  CMarkdownLine,
  CPill,
  CResourceList,
  CResourceStatusFilter,
  CViewContainer,
} = components

const router = useRouter()
const { t } = useI18n()
const automationStore = useAutomationStore()
const { confirmDelete } = useConfirmDelete()

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const rbac = useRBACStore()
const canCreate = computed(() => rbac.can('automation/', 'ng-automation.create'))
const canImport = computed(() => rbac.can('automation/', 'ng-automations.import'))
const canGrant = computed(() => rbac.can('automation/', 'grant'))
const { open: openPermissions } = usePermissions()

const resourceListRef = ref()

// Filter menu
const filterMenu = ref()
function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// The problems that keep a TAQ from running as built; an entry without a
// message says nothing and is left out.
function issuesOf(taq) {
  return (taq.issues || []).filter(i => i.message)
}

// Column definitions
const listFields = [
  {
    key: 'name',
    sortable: true,
    header: t('list.columns.name'),
  },
  {
    key: 'enabled',
    sortable: false,
    header: t('list.columns.enabled'),
  },
  changedAtField(t('general.columns.changedAt')),
]

// Resource list composable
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
} = useResourceList(params => $AutomationAPI.ngAutomationListCancellable(params), {
  filter: { query: '', deleted: '0', disabled: '0', labels: [] },
  pagination: { limit: 50 },
})

// Create dialog state
const showCreateDialog = ref(false)

function openCreateDialog() {
  showCreateDialog.value = true
}

// Import and export: a TAQ outside a project travels by its handle, a
// project's only in its project package
const { importOpen, exportOpen, exportSelect, exportName, openExport, openExportListed } =
  useTransfer()

function handleExport(automation) {
  resourceListRef.value?.hideActionsMenu?.()
  openExport('taq', automation, automation.meta?.short || automation.handle)
}

// The list and the sidebar's store take in what an import wrote
function onImported() {
  automationStore.fetchList()
  filterList()
}

// Row click navigation
function handleRowClick({ data }) {
  router.push(`/taq/builder/${data.automationID}`)
}

// Actions menu methods
function getActionsMenuItems(automation) {
  const items = []

  if (automation.canGrant || canGrant.value) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value?.hideActionsMenu?.()
        openPermissions({
          resource: `corteza::automation:ng-automation/${automation.automationID}`,
          title: automation.meta?.short || automation.automationID,
        })
      },
    })
  }

  if (!automation.deletedAt && mayExportTAQ(automation)) {
    items.push({
      label: t('general.export'),
      icon: 'pi pi-download',
      command: () => handleExport(automation),
    })
  }

  if (automation.deletedAt) {
    if (automation.canUndeleteNgAutomation) {
      if (items.length > 0) items.push({ separator: true })
      items.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(automation),
      })
    }
  } else if (automation.canDeleteNgAutomation) {
    if (items.length > 0) items.push({ separator: true })
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => onConfirmDelete(automation),
    })
  }

  return items
}

function onConfirmDelete(automation) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: automation.meta?.short || t('list.untitled'),
    onConfirm: () => handleDelete(automation),
  })
}

async function handleDelete(automation) {
  resourceListRef.value.hideActionsMenu()
  try {
    await automationStore.remove(automation.automationID)
    $toast.toastSuccess(t('notification.automation.delete.success'))
    filterList()
  } catch (e) {
    console.error('Failed to delete automation:', e)
    $toast.toastErrorHandler(t('notification.automation.delete.error'))(e)
  }
}

async function handleRestore(automation) {
  resourceListRef.value.hideActionsMenu()
  try {
    // Undelete answers with a bare OK, so the row that comes back into the
    // sidebar is the one the list is holding, with its deletion cleared.
    await $AutomationAPI.ngAutomationUndelete({ automationID: automation.automationID })
    automationStore.updateInList({ ...automation, deletedAt: null })
    $toast.toastSuccess(t('notification.taq.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore automation:', e)
    $toast.toastErrorHandler(t('notification.taq.restore.error'))(e)
  }
}

// What the toolbar's Export takes: every listed taq that may be exported
const listedExport = computed(() => listedSelectors('taq', items.value))

function exportListed() {
  openExportListed(listedExport.value, t('general.transfer.export.taqs', listedExport.value.length))
}
</script>
