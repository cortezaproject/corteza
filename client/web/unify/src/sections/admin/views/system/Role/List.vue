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

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::system:role/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex flex-col">
          <span>{{ data.name || '-' }}</span>
          <span
            v-if="data.meta?.description"
            class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] mr-10"
          >
            <CMarkdownLine :source="data.meta.description" />
          </span>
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

        <CFormGroup :label="$t('system.roles.list.columns.kind')" input-id="role-kind-filter">
          <Select
            v-model="kindFilter"
            input-id="role-kind-filter"
            :options="kindOptions"
            option-label="label"
            option-value="value"
            size="small"
            class="w-full"
          >
            <template #value="{ value, placeholder }">
              <span class="flex items-center gap-2">
                <i v-if="kindOption(value)?.icon" :class="kindOption(value).icon" class="text-xs" />
                {{ kindOption(value)?.label ?? placeholder }}
              </span>
            </template>
            <template #option="{ option }">
              <span class="flex items-center gap-2">
                <span class="w-3 shrink-0 inline-flex justify-center">
                  <i v-if="option.icon" :class="option.icon" class="text-xs text-muted-color" />
                </span>
                {{ option.label }}
              </span>
            </template>
          </Select>
        </CFormGroup>
      </div>
    </Popover>
  </CViewContainer>
</template>

<script setup>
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

const {
  CMarkdownLine,
  CResourceList,
  CResourceStatusFilter,
  CRouterLinkButton,
  CTypeChip,
  CViewContainer,
} = components

const router = useRouter()
const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'role.create'))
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

// Kinds the list can be filtered by; the value is the API's.
const kindOptions = [
  { value: 'any', label: t('system.roles.list.kindFilter.any') },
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

// The kind filter as the select shows it: 'any' while none is set, since
// the select reads an empty value as nothing selected.
const kindFilter = computed({
  get: () => filter.kind || 'any',
  set: value => (filter.kind = value === 'any' ? '' : value),
})

function kindOption(value) {
  return kindOptions.find(o => o.value === value)
}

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
  filter: { query: '', deleted: '0', archived: '0', kind: '' },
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
</script>
