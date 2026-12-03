<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.templates.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::system:template"
      :title="$t('system.templates.list.title')"
      :description="$t('system.templates.list.description')"
      ref="resourceListRef"
      primary-key="templateID"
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
        searchPlaceholder: $t('system.templates.list.filterForm.handle.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.template.single'),
        resourcePlural: $t('general.label.template.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({ name: 'system.templates.edit', params: { templateID: data.templateID } })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('system.templates.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'system.templates.create' })"
          />

          <Button
            v-if="canImport"
            data-test-id="button-import-template"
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
            resource="corteza::system:template/*"
          />

          <!-- Corredor scripts bound to this list's toolbar -->
          <CManualScriptButtons
            resource-type="system"
            ui-page="template/list"
            ui-slot="toolbar"
            @click="handleScriptButton"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex flex-col">
          <span class="flex items-center gap-2 flex-wrap">
            <span>{{ data.meta?.short || '—' }}</span>
            <CTypeChip
              v-if="data.partial"
              icon="pi pi-clone"
              :label="$t('system.templates.list.partial')"
            />
            <CLabelList :labels="data.labels" :projectID="data.projectID" />
          </span>
          <span
            v-if="data.meta?.description"
            class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
          >
            <CMarkdownLine :source="data.meta.description" />
          </span>
        </div>
      </template>

      <template #body-type="{ data }">
        <CTypeChip
          v-if="templateType(data.type)"
          :icon="templateType(data.type).icon"
          :label="$t(templateType(data.type).labelKey)"
        />
        <CTypeChip v-else :label="data.type || '—'" />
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
      kind="template"
      :select="exportSelect"
      :name="exportName"
    />
  </CViewContainer>
</template>

<script setup>
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { listedSelectors, mayExportTemplate } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useScriptButton } from '@/sections/admin/components/Automation/useScriptButton'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
} from '@planetcrust/human-vue'
import { templateType } from '@/sections/admin/components/Template/templateTypes'

const {
  CLabelFilter,
  CLabelList,
  CManualScriptButtons,
  CMarkdownLine,
  CResourceList,
  CResourceStatusFilter,
  CTypeChip,
  CViewContainer,
} = components

const { t } = useI18n()
const handleScriptButton = useScriptButton()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'template.create'))
const canImport = computed(() => rbac.can('system/', 'templates.import'))

// The one import, and the export of a template outside a project
const { importOpen, exportOpen, exportSelect, exportName, openExport, openExportListed } =
  useTransfer()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

const fields = [
  {
    key: 'name',
    sortable: true,
    header: t('system.templates.list.columns.meta.short'),
  },
  {
    key: 'type',
    sortable: true,
    header: t('system.templates.list.columns.type'),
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
} = useResourceList(params => $SystemAPI.templateListCancellable({ ...params }), {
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
          resource: `corteza::system:template/${item.templateID}`,
          title: item.meta?.short || item.handle || item.templateID,
          target: item.meta?.short || item.handle || item.templateID,
        })
      },
    })
  }

  if (!item.deletedAt && mayExportTemplate(item)) {
    menuItems.push({
      label: t('general.export'),
      icon: 'pi pi-download',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openExport('template', item, item.meta?.short || item.handle || item.templateID)
      },
    })
  }

  if (item.canDeleteTemplate) {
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
    header: item.meta?.short || item.handle || item.templateID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.templateDelete({ templateID: item.templateID })
    $toast.toastSuccess(t('notification.template.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.template.delete.error'))(e)
  }
}

async function handleRestore(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.templateUndelete({ templateID: item.templateID })
    $toast.toastSuccess(t('notification.template.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore template:', e)
    $toast.toastErrorHandler(t('notification.template.restore.error'))(e)
  }
}

// What the toolbar's Export takes: every listed template that may be exported
const listedExport = computed(() => listedSelectors('template', items.value))

function exportListed() {
  openExportListed(
    listedExport.value,
    t('general.transfer.export.templates', listedExport.value.length),
  )
}
</script>
