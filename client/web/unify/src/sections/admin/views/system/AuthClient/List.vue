<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.authclients.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      ref="resourceListRef"
      primary-key="authClientID"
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
        searchPlaceholder: $t('system.authclients.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.auth-client.single'),
        resourcePlural: $t('general.label.auth-client.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({
            name: 'system.authClients.edit',
            params: { authClientID: data.authClientID },
          })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('system.authclients.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'system.authClients.create' })"
          />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::system:auth-client/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex flex-col">
          <div class="flex flex-wrap items-center gap-2">
            <span>{{ data.meta?.name || data.handle || '-' }}</span>
            <CPill v-if="!data.enabled" tone="amber" variant="outline" icon="pi pi-ban">
              {{ $t('general.label.disabled') }}
            </CPill>
            <CPill
              v-if="data.isDefault"
              v-tooltip.bottom="$t('system.authclients.list.defaultHint')"
              tone="blue"
              variant="outline"
              icon="pi pi-desktop"
            >
              {{ $t('system.authclients.list.default') }}
            </CPill>
            <CPill
              v-if="data.trusted"
              v-tooltip.bottom="$t('system.authclients.list.trustedHint')"
              tone="emerald"
              variant="outline"
              icon="pi pi-verified"
            >
              {{ $t('system.authclients.list.trusted') }}
            </CPill>
          </div>
          <span
            v-if="data.meta?.description"
            class="text-xs text-muted-color whitespace-normal break-words max-w-lg"
          >
            {{ data.meta.description }}
          </span>
        </div>
      </template>

      <template #body-validGrant="{ data }">
        <CTypeChip
          v-if="grantKinds[data.validGrant]"
          v-tooltip.bottom="$t(`system.authclients.list.grantHint.${data.validGrant}`)"
          class="whitespace-nowrap"
          :icon="grantKinds[data.validGrant].icon"
          :label="$t(`system.authclients.list.grant.${data.validGrant}`)"
        />
        <span v-else class="text-muted-color">{{ data.validGrant || '-' }}</span>
      </template>

      <template #body-runsAs="{ data }">
        <div v-if="runsAs(data)" class="flex items-center gap-2">
          <CAvatar
            :name="runsAs(data).name || runsAs(data).email"
            :src="userAvatarSrc($SystemAPI.baseURL, runsAs(data))"
            tooltip=""
            :lift="false"
          />
          <span class="whitespace-normal break-words">
            {{ runsAs(data).name || runsAs(data).email }}
          </span>
        </div>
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
      </div>
    </Popover>
  </CViewContainer>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useRBACStore,
  useResourceList,
  useUserStore,
  userAvatarSrc,
} from '@planetcrust/human-vue'

const { CAvatar, CPill, CResourceList, CResourceStatusFilter, CTypeChip, CViewContainer } =
  components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'auth-client.create'))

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
    header: t('system.authclients.list.columns.meta.name'),
  },
  {
    key: 'validGrant',
    header: t('system.authclients.list.columns.validGrant'),
  },
  {
    key: 'runsAs',
    header: t('system.authclients.list.columns.runsAs'),
  },
  changedAtField(t('general.columns.changedAt')),
]

// The grant types a client can have, as the kind of client it makes.
const grantKinds = {
  authorization_code: { icon: 'pi pi-sign-in' },
  client_credentials: { icon: 'pi pi-cog' },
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
} = useResourceList(params => $SystemAPI.authClientListCancellable({ ...params }), {
  filter: { query: '', deleted: '0' },
  pagination: { limit: 50 },
})

// Users the listed machine clients act as, fetched once per page.
const userStore = useUserStore()

// The user a machine client acts as.
function runsAs(client) {
  const userID = client.security?.impersonateUser
  return userID && userID !== '0' ? userStore.findByID(userID) : undefined
}

watch(items, clients => {
  userStore.resolveUsers(
    (clients || []).map(c => c.security?.impersonateUser).filter(id => id && id !== '0'),
  )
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
          resource: `corteza::system:auth-client/${item.authClientID}`,
          title: item.meta?.name || item.handle || item.authClientID,
          target: item.meta?.name || item.handle || item.authClientID,
        })
      },
    })
  }

  if (item.canDeleteAuthClient) {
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
    header: item.meta?.name || item.handle || item.authClientID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.authClientDelete({ clientID: item.authClientID })
    $toast.toastSuccess(t('notification.authclient.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.authclient.delete.error'))(e)
  }
}

async function handleRestore(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.authClientUndelete({ clientID: item.authClientID })
    $toast.toastSuccess(t('notification.authclient.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore auth client:', e)
    $toast.toastErrorHandler(t('notification.authclient.restore.error'))(e)
  }
}
</script>
