<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.queues.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::system:queue"
      :title="$t('system.queues.list.title')"
      :description="$t('system.queues.list.description')"
      ref="resourceListRef"
      primary-key="queueID"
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
        searchPlaceholder: $t('system.queues.list.filterForm.handle.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.queue.single'),
        resourcePlural: $t('general.label.queue.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({ name: 'system.queues.edit', params: { queueID: data.queueID } })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('system.queues.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'system.queues.create' })"
          />
          <CPermissionsButton
            v-if="canGrant"
            resource="corteza::system:queue/*"
            v-tooltip.bottom="$t('general.label.permissions')"
          />
        </div>
      </template>

      <template #body-consumer="{ data }">
        <CTypeChip
          v-if="data.consumer"
          icon="pi pi-inbox"
          :label="consumerLabels[data.consumer] || data.consumer"
        />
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
import { computed, inject, ref } from 'vue'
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
const { CResourceList, CResourceStatusFilter, CTypeChip, CViewContainer } = components

const { t } = useI18n()

// The consumers a queue can have, named as the editor names them.
const consumerLabels = {
  store: t('system.queues.editor.info.consumerOptions.store'),
  eventbus: t('system.queues.editor.info.consumerOptions.eventbus'),
  corteza: t('system.queues.editor.info.consumerOptions.human'),
  redis: t('system.queues.editor.info.consumerOptions.redis'),
}
const { confirmDelete } = useConfirmDelete()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'queue.create'))
const { open: openPermissions } = usePermissions()

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

const fields = [
  {
    key: 'queue',
    sortable: true,
    header: t('system.queues.list.columns.queue'),
  },
  {
    key: 'consumer',
    sortable: true,
    header: t('system.queues.list.columns.consumer'),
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
} = useResourceList(params => $SystemAPI.queuesListCancellable({ ...params }), {
  filter: { query: '', deleted: '0' },
  // Queues have no name; the list is keyed on the queue.
  sorting: { sortBy: 'queue', sortDesc: false },
  pagination: { limit: 50 },
})

function getActionsMenuItems(item) {
  const items = []

  if (item.canGrant || canGrant.value) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value?.hideActionsMenu?.()
        openPermissions({
          resource: `corteza::system:queue/${item.queueID}`,
          title: item.queue,
        })
      },
    })
  }

  if (item.canDeleteQueue) {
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
    header: item.queue || item.queueID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.queuesDelete({ queueID: item.queueID })
    $toast.toastSuccess(t('notification.queue.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.queue.delete.error'))(e)
  }
}

async function handleRestore(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.queuesUndelete({ queueID: item.queueID })
    $toast.toastSuccess(t('notification.queue.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore queue:', e)
    $toast.toastErrorHandler(t('notification.queue.restore.error'))(e)
  }
}
</script>
