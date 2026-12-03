<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.roles.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::system:role"
      :title="$t('system.roles.list.title')"
      :description="$t('system.roles.list.description')"
      ref="resourceListRef"
      primary-key="roleID"
      :fields="roleListFields"
      :items="roleList"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :filter-labels="filterLabels"
      :states="['archived', 'deleted']"
      @update:filter="Object.assign(filter, $event)"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('system.roles.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.role.single'),
        resourcePlural: $t('general.label.role.plural'),
      }"
      clickable
      @sort="handleSort"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <CRouterLinkButton
            v-if="canCreate"
            :to="{ name: 'system.roles.create' }"
            :label="$t('system.roles.list.new')"
            icon="pi pi-plus"
            size="small"
          />

          <Button
            v-if="canImport"
            data-test-id="button-import-role"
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
            resource="corteza::system:role/*"
          />

          <!-- Corredor scripts bound to this list's toolbar -->
          <CManualScriptButtons
            resource-type="system"
            ui-page="role/list"
            ui-slot="toolbar"
            @click="handleScriptButton"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile :icon="data.meta?.icon" :color="data.meta?.color" kind="system:role" />
          <div class="flex flex-col">
            <span class="flex flex-wrap items-center gap-2">
              {{ data.name || '-' }}
              <CLabelList :labels="data.labels" :projectID="data.projectID" />
            </span>
            <span
              v-if="data.meta?.description"
              class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
            >
              <CMarkdownLine :source="data.meta.description" />
            </span>
          </div>
        </div>
      </template>

      <template #body-kind="{ data }">
        <div class="flex gap-1 whitespace-nowrap">
          <CTypeChip
            v-for="k in kindsOf(data)"
            :key="k.key"
            v-tooltip.bottom="k.hint"
            class="shrink-0"
            :icon="k.icon"
            :label="k.label"
          />
        </div>
      </template>

      <template #body-memberCount="{ data }">
        <span v-if="!data.memberCount" class="text-sm text-muted-color">
          {{ $t(`system.roles.list.members.${data.isClosed ? 'automatic' : 'byRule'}`) }}
        </span>
        <div v-else class="flex flex-col items-end tabular-nums">
          <span
            :class="{ 'text-muted-color': !data.memberCount.users }"
            :title="$t('system.roles.list.members.users', data.memberCount.users)"
          >
            {{ data.memberCount.users }}
          </span>
          <span v-if="data.memberCount.groups" class="text-xs text-muted-color">
            {{ $t('system.roles.list.members.groups', data.memberCount.groups) }}
          </span>
        </div>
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
          :states="['archived', 'deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
        <CLabelFilter
          :model-value="filter.labels"
          @update:model-value="Object.assign(filter, { labels: $event })"
        />

        <CFormGroup :label="$t('system.roles.list.columns.kind')" input-id="role-kind-filter">
          <CInputSelect
            :model-value="filter.kind"
            input-id="role-kind-filter"
            :options="kindOptions"
            option-value="value"
            option-look="chip"
            show-clear
            :placeholder="$t('system.roles.list.kindFilter.any')"
            size="small"
            @update:model-value="filter.kind = $event || ''"
          />
        </CFormGroup>
      </div>
    </Popover>

    <ImportDialog v-model:visible="importOpen" @imported="filterList()" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="role"
      :select="exportSelect"
      :name="exportName"
    />
  </CViewContainer>
</template>

<script setup>
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { listedSelectors, mayExportRole } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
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
import { useScriptButton } from '@/sections/admin/components/Automation/useScriptButton'
import { useRouter } from 'vue-router'

const {
  CInputSelect,
  CLabelFilter,
  CLabelList,
  CManualScriptButtons,
  CMarkdownLine,
  CResourceList,
  CResourceStatusFilter,
  CRouterLinkButton,
  CTypeChip,
  CViewContainer,
} = components

const router = useRouter()
const { t } = useI18n()
const handleScriptButton = useScriptButton()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'role.create'))
const canImport = computed(() => rbac.can('system/', 'roles.import'))

// The one import, and the export of a role outside a project
const { importOpen, exportOpen, exportSelect, exportName, openExport, openExportListed } =
  useTransfer()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

// Resource list ref (for hideActionsMenu)
const resourceListRef = ref()

// Filter menu
const filterMenu = ref()
function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// Column definitions
const roleListFields = [
  {
    key: 'name',
    sortable: true,
    header: t('system.roles.list.columns.name'),
  },
  {
    key: 'kind',
    header: t('system.roles.list.columns.kind'),
  },
  {
    key: 'memberCount',
    sortable: true,
    header: t('system.roles.list.columns.members'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
  },
  changedAtField(t('general.columns.changedAt')),
]

const KIND_ICONS = {
  system: 'pi pi-cog',
  bypass: 'pi pi-shield',
  autoAssigned: 'pi pi-users',
  contextual: 'pi pi-code',
}

// What kind of role a row is; a plain role has none.
function kindsOf(role) {
  const kinds = []
  if (role.isSystem) kinds.push({ key: 'system', icon: KIND_ICONS.system })
  if (role.isBypass) kinds.push({ key: 'bypass', icon: KIND_ICONS.bypass })
  if (role.isClosed) kinds.push({ key: 'autoAssigned', icon: KIND_ICONS.autoAssigned })
  if (role.meta?.context?.expr) kinds.push({ key: 'contextual', icon: KIND_ICONS.contextual })
  return kinds.map(k => ({
    ...k,
    label: t(`system.roles.list.kind.${k.key}`),
    hint: t(`system.roles.list.kindHint.${k.key}`),
  }))
}

// Kinds the list can be filtered by, as the kind column's chips; the value is
// the API's.
const kindOptions = [
  { value: 'system', label: t('system.roles.list.kind.system'), icon: KIND_ICONS.system },
  { value: 'bypass', label: t('system.roles.list.kind.bypass'), icon: KIND_ICONS.bypass },
  {
    value: 'closed',
    label: t('system.roles.list.kind.autoAssigned'),
    icon: KIND_ICONS.autoAssigned,
  },
  {
    value: 'contextual',
    label: t('system.roles.list.kind.contextual'),
    icon: KIND_ICONS.contextual,
  },
  { value: 'plain', label: t('system.roles.list.kindFilter.plain') },
]

const filterLabels = {
  kind: {
    label: t('system.roles.list.columns.kind'),
    value: v => kindOptions.find(o => o.value === v)?.label ?? v,
  },
}

// Resource list composable
const {
  items: roleList,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(params => $SystemAPI.roleListCancellable(params), {
  filter: { query: '', deleted: '0', archived: '0', kind: '', labels: [] },
  pagination: { limit: 50 },
})

// Methods
function handleRowClick({ data }) {
  if (!data.canUpdateRole && !data.canDeleteRole) {
    return
  }
  router.push({
    name: 'system.roles.edit',
    params: { roleID: data.roleID },
  })
}

// Actions menu methods
function getActionsMenuItems(role) {
  const items = []

  if (role.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::system:role/${role.roleID}`,
          title: role.name || role.handle || role.roleID,
          target: role.name || role.handle || role.roleID,
        })
      },
    })
  }

  if (!role.deletedAt && mayExportRole(role)) {
    items.push({
      label: t('general.export'),
      icon: 'pi pi-download',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openExport('role', role, role.name || role.handle)
      },
    })
  }

  if (role.canDeleteRole) {
    if (items.length > 0) items.push({ separator: true })
    if (role.deletedAt) {
      items.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(role),
      })
    } else {
      items.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(role),
      })
    }
  }

  return items
}

function onConfirmDelete(role) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: role.name || role.handle || t('system.roles.list.new'),
    onConfirm: () => handleDelete(role),
  })
}

async function handleDelete(role) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.roleDelete({
      roleID: role.roleID,
    })
    $toast.toastSuccess(t('notification.role.delete.success'))
    filterList() // Refresh the list
  } catch (e) {
    console.error('Failed to delete role:', e)
    $toast.toastErrorHandler(t('notification.role.delete.error'))(e)
  }
}

async function handleRestore(role) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.roleUndelete({ roleID: role.roleID })
    $toast.toastSuccess(t('notification.role.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore role:', e)
    $toast.toastErrorHandler(t('notification.role.restore.error'))(e)
  }
}

// What the toolbar's Export takes: every listed role that may be exported
const listedExport = computed(() => listedSelectors('role', roleList.value))

function exportListed() {
  openExportListed(
    listedExport.value,
    t('general.transfer.export.roles', listedExport.value.length),
  )
}
</script>
