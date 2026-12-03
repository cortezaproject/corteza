<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('module.navigation.module') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::compose:module"
      :title="$t('module.navigation.module')"
      :description="$t('module.list.description')"
      ref="resourceListRef"
      primary-key="moduleID"
      :fields="moduleFields"
      :items="moduleList"
      :filter="filter"
      @update:filter="Object.assign(filter, $event)"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('module.searchPlaceholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.module.single'),
        resourcePlural: $t('general.label.module.plural'),
      }"
      clickable
      class="h-full"
      @sort="handleSort"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex items-center gap-2">
          <CRouterLinkButton
            v-if="namespace?.canCreateModule"
            :to="{ name: 'admin.modules.create' }"
            :label="$t('module.createLabel')"
            icon="pi pi-plus"
            size="small"
          />
          <Button
            v-if="namespace?.canImportModules"
            data-test-id="button-import-module"
            :label="$t('general.transfer.import.button')"
            icon="pi pi-upload"
            size="small"
            severity="secondary"
            @click="importOpen = true"
          />
          <Button
            v-if="namespace?.canExportModules"
            data-test-id="button-export-listed"
            :label="$t('general.export')"
            icon="pi pi-download"
            size="small"
            severity="secondary"
            :disabled="!listedExport.length"
            @click="exportListed"
          />
          <Button
            v-if="namespace?.canGrant"
            type="button"
            icon="pi pi-lock"
            v-tooltip.bottom="$t('general.label.permissions')"
            size="small"
            severity="secondary"
            outlined
            aria-haspopup="true"
            aria-controls="permissions_menu"
            @click="togglePermissionsMenu"
          />
          <Menu
            ref="permissionsMenu"
            id="permissions_menu"
            :model="permissionsMenuItems"
            :popup="true"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile :icon="data.meta?.icon" :color="data.meta?.color" kind="compose:module" />
          <div class="flex flex-col">
            <div class="flex flex-wrap items-center gap-2">
              <span>{{ data.name }}</span>
              <CPill v-if="isFederated(data)" tone="info">{{ $t('module.federated') }}</CPill>
              <CLabelList :labels="data.labels" :projectID="namespace?.projectID" />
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

      <template #body-handle="{ data }">
        {{ data.handle || '-' }}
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
      <div class="p-2 w-64">
        <CLabelFilter
          :model-value="filter.labels"
          :projectID="namespace?.projectID"
          @update:model-value="Object.assign(filter, { labels: $event })"
        />
      </div>
    </Popover>

    <CConsequencesDialog
      v-bind="consequences.dialog"
      :link-of="useLink"
      @confirm="consequences.onConfirm"
      @discard="consequences.onDiscard"
    />
    <ImportDialog v-model:visible="importOpen" @imported="onImported" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="module"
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
  useModuleConsequences,
  useModuleStore,
  usePermissions,
  useResourceList,
} from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { listedSelectors, mayExportModule } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import { consequenceUseLink } from '@/sections/project/config/consequenceLinks'

const {
  CConsequencesDialog,
  CLabelFilter,
  CLabelList,
  CMarkdownLine,
  CPill,
  CResourceList,
  CRouterLinkButton,
  CViewContainer,
} = components

const props = defineProps({
  namespace: {
    type: Object,
    required: true,
  },
})

const router = useRouter()
const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const { importOpen, exportOpen, exportSelect, exportName, openExportIn, openExportListed } =
  useTransfer()
const $toast = inject('$toast')
const $ComposeAPI = inject('$ComposeAPI')
const moduleStore = useModuleStore()

const resourceListRef = ref()
const permissionsMenu = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// Column definitions
const moduleFields = [
  {
    key: 'name',
    sortable: true,
    header: t('module.list.columns.name'),
  },
  {
    key: 'handle',
    sortable: true,
    header: t('module.list.columns.handle'),
  },
  changedAtField(t('general.columns.changedAt')),
]

// Resource list composable
const {
  items: moduleList,
  loading,
  filter,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(
  params =>
    $ComposeAPI.moduleListCancellable({
      namespaceID: props.namespace.namespaceID,
      ...params,
    }),
  {
    filter: { query: '', labels: [] },
    pagination: { limit: 50 },
  },
)

// Methods
function isFederated(module) {
  return Object.keys(module.labels || {}).includes('federation')
}

function handleRowClick({ data }) {
  if (!(data.canUpdateModule || data.canDeleteModule)) {
    return
  }
  router.push({
    name: 'admin.modules.edit',
    params: { moduleID: data.moduleID },
  })
}

// Permissions
function togglePermissionsMenu(event) {
  permissionsMenu.value?.toggle(event)
}

// The namespace's every module, field and record — the same three targets the
// module editor offers for one module.
const permissionsMenuItems = computed(() => {
  const namespaceID = props.namespace.namespaceID
  return [
    {
      label: t('module.tooltip.permissions'),
      command: () => openPermissions({ resource: `corteza::compose:module/${namespaceID}/*` }),
    },
    {
      label: t('module.fieldPermissions'),
      command: () =>
        openPermissions({ resource: `corteza::compose:module-field/${namespaceID}/*/*` }),
    },
    {
      label: t('module.recordPermissions'),
      command: () => openPermissions({ resource: `corteza::compose:record/${namespaceID}/*/*` }),
    },
  ]
})

// Actions menu methods
function getActionsMenuItems(module) {
  const items = []

  if (module.canGrant) {
    const namespaceID = props.namespace.namespaceID
    const target = module.name || module.handle || module.moduleID

    const openFor = opts => {
      resourceListRef.value.hideActionsMenu()
      openPermissions({ title: target, target, ...opts })
    }

    items.push(
      {
        label: t('module.tooltip.permissions'),
        icon: 'pi pi-lock',
        command: () =>
          openFor({ resource: `corteza::compose:module/${namespaceID}/${module.moduleID}` }),
      },
      {
        label: t('module.fieldPermissions'),
        icon: 'pi pi-lock',
        command: () =>
          openFor({
            resource: `corteza::compose:module-field/${namespaceID}/${module.moduleID}/*`,
            allSpecific: true,
          }),
      },
      {
        label: t('module.recordPermissions'),
        icon: 'pi pi-lock',
        command: () =>
          openFor({
            resource: `corteza::compose:record/${namespaceID}/${module.moduleID}/*`,
            allSpecific: true,
          }),
      },
    )
  }

  if (mayExportModule(props.namespace, module)) {
    items.push({
      label: t('general.label.export'),
      icon: 'pi pi-download',
      command: () =>
        openExportIn(
          'module',
          props.namespace,
          module.handle || module.moduleID,
          module.name || module.handle || module.moduleID,
        ),
    })
  }

  if (module.canDeleteModule) {
    if (items.length > 0) items.push({ separator: true })
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => onConfirmDelete(module),
    })
  }

  return items
}

// What deleting a module costs, asked before the delete.
const consequences = useModuleConsequences()

// Where each configuration the dialog names is edited.
const useLink = use =>
  consequenceUseLink(router, {
    projectID: props.namespace?.projectID,
    namespace: props.namespace?.slug || props.namespace?.namespaceID,
  })(use)

// A module nothing uses and without records takes the plain confirm, any
// other the consequences dialog.
async function onConfirmDelete(module) {
  let decision
  try {
    decision = await consequences.ask({
      namespaceID: props.namespace.namespaceID,
      moduleID: module.moduleID,
      deleting: true,
      title: t('general.editor.consequences.title.module', { name: module.name }),
    })
  } catch (e) {
    $toast.toastErrorHandler(t('notification.module.deleteFailed'))(e)
    return
  }

  if (decision.confirmed) return handleDelete(module, true)
  if (!decision.go) return
  confirmDelete({
    message: t('module.list.delete'),
    header: module.name,
    onConfirm: () => handleDelete(module, false),
  })
}

async function handleDelete(module, confirmConsequences) {
  resourceListRef.value.hideActionsMenu()
  try {
    await moduleStore.delete({
      namespaceID: props.namespace.namespaceID,
      moduleID: module.moduleID,
      confirmConsequences,
    })
    $toast.toastSuccess(t('notification.module.deleted'))
    filterList()
  } catch (e) {
    console.error('Failed to delete module:', e)
    $toast.toastErrorHandler(t('notification.module.deleteFailed'))(e)
  }
}

// What the toolbar's Export takes: every listed module the caller may export
const listedExport = computed(() => listedSelectors('module', moduleList.value, props.namespace))

function exportListed() {
  openExportListed(
    listedExport.value,
    t('general.transfer.export.modules', listedExport.value.length),
  )
}

// The list and the module store take in what an import wrote
function onImported() {
  moduleStore.load({ namespaceID: props.namespace.namespaceID }).catch(() => {})
  filterList()
}
</script>
