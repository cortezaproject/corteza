<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.user-groups.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::system:user-group"
      :title="$t('system.user-groups.list.title')"
      :description="$t('system.user-groups.list.description')"
      ref="resourceListRef"
      primary-key="userGroupID"
      :fields="userGroupListFields"
      :items="userGroupList"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :states="['archived', 'deleted']"
      @update:filter="Object.assign(filter, $event)"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('system.user-groups.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.user-group.single'),
        resourcePlural: $t('general.label.user-group.plural'),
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
            :to="{ name: 'system.userGroups.create' }"
            :label="$t('system.user-groups.list.new')"
            icon="pi pi-plus"
            size="small"
          />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::system:user-group/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex flex-col">
          <div class="flex flex-wrap items-center gap-2">
            <span>{{ data.meta?.short || data.handle || '-' }}</span>
            <CTypeChip
              v-if="data.isRoot"
              v-tooltip.bottom="$t('system.user-groups.list.rootHint')"
              icon="pi pi-sitemap"
              :label="$t('system.user-groups.list.root')"
            />
            <CLabelList :labels="data.labels" :projectID="data.projectID" />
          </div>
          <span
            v-if="data.meta?.description"
            class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] mr-10"
          >
            <CMarkdownLine :source="data.meta.description" />
          </span>
        </div>
      </template>

      <template #body-reportsTo="{ data }">
        <span v-if="parentNames(data).length" class="whitespace-normal break-words">
          {{ parentNames(data).join(', ') }}
        </span>
        <span v-else class="text-muted-color">-</span>
      </template>

      <template #body-memberCount="{ data }">
        <span
          class="tabular-nums"
          :class="{ 'text-muted-color': !data.memberCount }"
          :title="$t('system.user-groups.list.members', data.memberCount || 0)"
        >
          {{ data.memberCount || 0 }}
        </span>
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
      </div>
    </Popover>

    <UserGroupDeleteBlocked
      v-model:visible="blocked.visible"
      :name="blocked.name"
      :members="blocked.members"
      :child-groups="blocked.childGroups"
    />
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
import { computed, inject, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import UserGroupDeleteBlocked from '@/sections/admin/components/UserGroup/UserGroupDeleteBlocked.vue'
import { userGroupDeleteBlockers } from '@/sections/admin/components/UserGroup/deleteBlockers'
import { useGroupNames } from '@/sections/admin/components/UserGroup/groupNames'

const {
  CLabelFilter,
  CLabelList,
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
const canCreate = computed(() => rbac.can('system/', 'user-group.create'))
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const resourceListRef = ref()
const blocked = reactive({ visible: false, name: '', members: 0, childGroups: 0 })

// Filter menu
const filterMenu = ref()
function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// Column definitions
const userGroupListFields = [
  {
    key: 'name',
    sortable: true,
    header: t('system.user-groups.list.columns.meta.short'),
  },
  {
    key: 'reportsTo',
    header: t('system.user-groups.list.columns.reportsTo'),
  },
  {
    key: 'memberCount',
    sortable: true,
    header: t('system.user-groups.list.columns.memberCount'),
    class: 'text-right',
    pt: { columnHeaderContent: 'justify-end' },
  },
  changedAtField(t('general.columns.changedAt')),
]

// Resource list composable
const {
  items: userGroupList,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(params => $SystemAPI.userGroupListCancellable(params), {
  filter: { query: '', deleted: '0', archived: '0', labels: [] },
  pagination: { limit: 50 },
})

// Group names by userGroupID: the listed groups, plus parents off the page
// fetched once per page.
const {
  names: groupNames,
  remember: rememberGroups,
  resolve: resolveGroups,
} = useGroupNames($SystemAPI)

// The names of the groups this one reports to.
function parentNames(group) {
  return (group.config?.path || []).map(p => groupNames[p.selfID]).filter(Boolean)
}

watch(userGroupList, groups => {
  rememberGroups(groups)
  resolveGroups((groups || []).flatMap(g => (g.config?.path || []).map(p => p.selfID)))
})

// Methods
function handleRowClick({ data }) {
  if (!data.canUpdateUserGroup && !data.canDeleteUserGroup) {
    return
  }
  router.push({
    name: 'system.userGroups.edit',
    params: { userGroupID: data.userGroupID },
  })
}

// Actions menu methods
function getActionsMenuItems(userGroup) {
  const items = []

  if (userGroup.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::system:user-group/${userGroup.userGroupID}`,
          title: userGroup.meta?.short || userGroup.handle || userGroup.userGroupID,
          target: userGroup.meta?.short || userGroup.handle || userGroup.userGroupID,
        })
      },
    })
  }

  if (userGroup.canDeleteUserGroup) {
    if (items.length > 0) items.push({ separator: true })
    if (userGroup.deletedAt) {
      items.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(userGroup),
      })
    } else {
      items.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(userGroup),
      })
    }
  }

  return items
}

async function onConfirmDelete(userGroup) {
  resourceListRef.value.hideActionsMenu()
  try {
    const { members, childGroups } = await userGroupDeleteBlockers(
      $SystemAPI,
      userGroup.userGroupID,
    )
    if (members || childGroups) {
      Object.assign(blocked, {
        visible: true,
        name: userGroup.meta?.short || userGroup.handle || userGroup.userGroupID,
        members,
        childGroups,
      })
      return
    }
  } catch {
    // counting failed; the server still refuses a delete it cannot take
  }

  confirmDelete({
    message: t('general.confirm.delete'),
    header: userGroup.meta?.short || userGroup.handle || t('system.user-groups.list.new'),
    onConfirm: () => handleDelete(userGroup),
  })
}

async function handleDelete(userGroup) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.userGroupDelete({
      userGroupID: userGroup.userGroupID,
    })
    $toast.toastSuccess(t('notification.userGroup.delete.success'))
    filterList() // Refresh the list
  } catch (e) {
    console.error('Failed to delete user group:', e)
    $toast.toastErrorHandler(t('notification.userGroup.delete.error'))(e)
  }
}

async function handleRestore(userGroup) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.userGroupUndelete({ userGroupID: userGroup.userGroupID })
    $toast.toastSuccess(t('notification.userGroup.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore user group:', e)
    $toast.toastErrorHandler(t('notification.userGroup.restore.error'))(e)
  }
}
</script>
