<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.users.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      ref="resourceListRef"
      primary-key="userID"
      resource="corteza::system:user"
      :title="$t('system.users.list.title')"
      :description="$t('system.users.list.description')"
      :fields="userListFields"
      :items="userList"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :states="['suspended', 'deleted']"
      @update:filter="Object.assign(filter, $event)"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('system.users.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.user.single'),
        resourcePlural: $t('general.label.user.plural'),
      }"
      clickable
      class="h-full"
      @sort="handleSort"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <CRouterLinkButton
            v-if="canCreate"
            :to="{ name: 'system.users.create' }"
            :label="$t('system.users.list.new')"
            icon="pi pi-plus"
            size="small"
          />

          <Button
            v-if="canExport"
            :label="$t('system.users.export.buttonLabel')"
            icon="pi pi-download"
            size="small"
            severity="secondary"
            aria-haspopup="true"
            aria-controls="user_export_menu"
            data-test-id="user-export"
            @click="toggleExportMenu"
          />
          <Menu
            v-if="canExport"
            id="user_export_menu"
            ref="exportMenu"
            :model="exportMenuItems"
            popup
          >
            <template #item="{ item, props }">
              <a v-bind="props.action" class="flex flex-col items-start gap-0.5 max-w-72">
                <span>{{ item.label }}</span>
                <span class="text-xs text-muted-color whitespace-normal">
                  {{ item.description }}
                </span>
              </a>
            </template>
          </Menu>

          <UserImporter v-if="canImport" @imported="filterList" />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::system:user/*"
          />

          <!-- Corredor scripts bound to this list's toolbar -->
          <CManualScriptButtons
            resource-type="system"
            ui-page="user/list"
            ui-slot="toolbar"
            @click="handleScriptButton"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <CAvatar
            :name="data.name || data.email"
            :src="userAvatarSrc($SystemAPI.baseURL, data)"
            :color="userAvatarColors(data).color"
            :bg-color="userAvatarColors(data).bgColor"
            tooltip=""
            size="lg"
            :lift="false"
          />
          <div class="flex flex-col min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <span class="whitespace-normal break-words">{{ data.name || data.email }}</span>
              <CTypeChip
                v-if="data.kind === 'sys'"
                icon="pi pi-cog"
                :label="$t('system.users.list.kind.sys')"
              />
              <CPill v-if="!data.emailConfirmed" tone="amber">
                {{ $t('system.users.list.unconfirmed') }}
              </CPill>
              <CLabelList :labels="data.labels" :projectID="data.projectID" />
            </div>
            <span
              v-if="data.name"
              class="text-xs text-muted-color whitespace-normal break-all me-10"
            >
              {{ data.email }}
            </span>
          </div>
        </div>
      </template>

      <template #body-userGroup="{ data }">
        <span v-if="groupName(data.userGroupID)">{{ groupName(data.userGroupID) }}</span>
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
          :states="['suspended', 'deleted']"
          @update:filter="Object.assign(filter, $event)"
        />
        <CLabelFilter
          :model-value="filter.labels"
          @update:model-value="Object.assign(filter, { labels: $event })"
        />
      </div>
    </Popover>
  </CViewContainer>
</template>

<script setup>
import {
  changedAtText,
  changedAtField,
  components,
  filters,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
  useUserStore,
  userAvatarColors,
  userAvatarSrc,
} from '@planetcrust/human-vue'
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useScriptButton } from '@/sections/admin/components/Automation/useScriptButton'
import { useRouter } from 'vue-router'
import { useGroupNames } from '@/sections/admin/components/UserGroup/groupNames'
import UserImporter from '@/sections/admin/components/User/UserImporter.vue'
import { USER_EXPORTS, userExportURL } from '@/sections/admin/components/User/userExport'

const {
  CAvatar,
  CLabelFilter,
  CLabelList,
  CManualScriptButtons,
  CPill,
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
const canCreate = computed(() => rbac.can('system/', 'user.create'))
// The server imports only for someone who may import users and create both
// users and roles, and exports only for someone who may export users.
const canImport = computed(
  () =>
    rbac.can('system/', 'users.import') && canCreate.value && rbac.can('system/', 'role.create'),
)
const canExport = computed(() => rbac.can('system/', 'users.export'))
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const userStore = useUserStore()

const resourceListRef = ref()

// Filter menu
const filterMenu = ref()
function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// Export menu: one entry per export, each downloading users.zip
const exportMenu = ref()
function toggleExportMenu(event) {
  exportMenu.value.toggle(event)
}

const exportMenuItems = USER_EXPORTS.map(e => ({
  label: t(`system.users.export.${e.key}`),
  description: t(`system.users.export.${e.key}Description`),
  command: () => {
    const token = $SystemAPI.accessTokenFn ? $SystemAPI.accessTokenFn() : ''
    window.open(userExportURL($SystemAPI, token, e))
  },
}))

// Column definitions
const userListFields = [
  {
    key: 'name',
    sortable: true,
    header: t('system.users.list.columns.name'),
  },
  {
    key: 'userGroup',
    header: t('system.users.list.columns.userGroup'),
  },
  changedAtField(t('general.columns.changedAt')),
]

// Resource list composable
const {
  items: userList,
  loading,
  filter,
  filterDefaults,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(params => $SystemAPI.userListCancellable(params), {
  filter: { query: '', suspended: '0', deleted: '0', labels: [] },
  pagination: { limit: 50 },
})

// Group names by userGroupID, fetched once per page for the groups not yet
// known.
const { names: groupNames, resolve: resolveGroups } = useGroupNames($SystemAPI)

function groupName(userGroupID) {
  return groupNames[userGroupID] || ''
}

watch(userList, users => resolveGroups((users || []).map(u => u.userGroupID)))

// Methods
function handleRowClick({ data }) {
  if (!data.canUpdateUser && !data.canDeleteUser) {
    return
  }
  router.push({
    name: 'system.users.edit',
    params: { userID: data.userID },
  })
}

// Actions menu methods
function getActionsMenuItems(user) {
  const items = []

  if (user.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::system:user/${user.userID}`,
          title: user.name || user.handle || user.email || user.userID,
          target: user.name || user.handle || user.email || user.userID,
        })
      },
    })
  }

  if (user.suspendedAt ? user.canUnsuspendUser : user.canSuspendUser) {
    if (items.length > 0) items.push({ separator: true })
    if (user.suspendedAt) {
      items.push({
        label: t('system.users.list.unsuspend'),
        icon: 'pi pi-play',
        command: () => handleUnsuspend(user),
      })
    } else {
      items.push({
        label: t('system.users.list.suspend'),
        icon: 'pi pi-pause',
        command: () => handleSuspend(user),
      })
    }
  }

  if (user.canDeleteUser) {
    if (items.length > 0) {
      items.push({ separator: true })
    }
    if (user.deletedAt) {
      items.push({
        label: t('general.label.restore'),
        icon: 'pi pi-replay',
        command: () => handleRestore(user),
      })
    } else {
      items.push({
        label: t('general.label.delete'),
        icon: 'pi pi-trash',
        class: 'text-red-500',
        command: () => onConfirmDelete(user),
      })
    }
  }

  return items
}

function onConfirmDelete(user) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: user.name || user.handle || user.email,
    onConfirm: () => handleDelete(user),
  })
}

async function handleDelete(user) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.userDelete({ userID: user.userID })
    userStore.removeUsers(user.userID)
    $toast.toastSuccess(t('notification.user.delete.success'))
    filterList()
  } catch (e) {
    console.error('Failed to delete user:', e)
    $toast.toastErrorHandler(t('notification.user.delete.error'))(e)
  }
}

async function handleRestore(user) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.userUndelete({ userID: user.userID })
    userStore.storeUsers([{ ...user, deletedAt: null }])
    $toast.toastSuccess(t('notification.user.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore user:', e)
    $toast.toastErrorHandler(t('notification.user.restore.error'))(e)
  }
}

async function handleSuspend(user) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.userSuspend({ userID: user.userID })
    userStore.storeUsers([{ ...user, suspended: true }])
    $toast.toastSuccess(t('notification.user.suspend.success'))
    filterList()
  } catch (e) {
    console.error('Failed to suspend user:', e)
    $toast.toastErrorHandler(t('notification.user.suspend.error'))(e)
  }
}

async function handleUnsuspend(user) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.userUnsuspend({ userID: user.userID })
    userStore.storeUsers([{ ...user, suspended: false }])
    $toast.toastSuccess(t('notification.user.unsuspend.success'))
    filterList()
  } catch (e) {
    console.error('Failed to unsuspend user:', e)
    $toast.toastErrorHandler(t('notification.user.unsuspend.error'))(e)
  }
}
</script>
