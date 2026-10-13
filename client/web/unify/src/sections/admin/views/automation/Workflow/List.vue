<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('automation.workflows.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      ref="resourceListRef"
      primary-key="workflowID"
      :fields="fields"
      :items="items"
      :filter="filter"
      :filter-defaults="filterDefaults"
      :states="['disabled', 'deleted']"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('automation.workflows.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.workflow.single'),
        resourcePlural: $t('general.label.workflow.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({
            name: 'automation.workflows.edit',
            params: { workflowID: data.workflowID },
          })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('automation.workflows.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'automation.workflows.create' })"
          />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::automation:workflow/*"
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
              v-if="data.trace"
              v-tooltip.bottom="$t('automation.workflows.list.tracingHint')"
              tone="violet"
              variant="outline"
              icon="pi pi-eye"
            >
              {{ $t('automation.workflows.list.tracing') }}
            </CPill>
          </div>
          <span
            v-if="data.meta?.description"
            class="text-xs text-muted-color whitespace-normal break-words max-w-md"
          >
            {{ data.meta.description }}
          </span>
        </div>
      </template>

      <template #body-startsOn="{ data }">
        <div v-if="triggersOf(data).length" class="flex flex-wrap items-center gap-1">
          <CTypeChip
            v-for="trg in triggersOf(data).slice(0, 2)"
            :key="trg.triggerID"
            class="whitespace-nowrap"
            v-tooltip.bottom="triggerLabel(trg)"
            :icon="triggerIcon(trg)"
            :label="triggerShortLabel(trg)"
          />
          <span
            v-if="triggersOf(data).length > 2"
            v-tooltip.bottom="triggersOf(data).slice(2).map(triggerLabel).join('\n')"
            class="text-xs text-muted-color"
          >
            +{{ triggersOf(data).length - 2 }}
          </span>
        </div>
        <span v-else class="text-muted-color">-</span>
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
        <span v-else class="text-muted-color">
          {{ $t('automation.workflows.list.runsAsInvoker') }}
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
          :states="['disabled', 'deleted']"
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
  triggerLabel,
  triggerShortLabel,
  userAvatarSrc,
} from '@planetcrust/human-vue'
import { useWorkflowStore } from '@planetcrust/human-vue'

const { CAvatar, CPill, CResourceList, CResourceStatusFilter, CTypeChip, CViewContainer } =
  components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('automation/', 'grant'))
const canCreate = computed(() => rbac.can('automation/', 'workflow.create'))

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const $SystemAPI = inject('$SystemAPI')
const workflowStore = useWorkflowStore()

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

const fields = [
  {
    key: 'name',
    sortable: true,
    header: t('automation.workflows.list.columns.name'),
  },
  {
    key: 'startsOn',
    header: t('automation.workflows.list.columns.startsOn'),
  },
  {
    key: 'runsAs',
    header: t('automation.workflows.list.columns.runsAs'),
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
} = useResourceList(params => $AutomationAPI.workflowListCancellable({ ...params }), {
  filter: { query: '', deleted: '0', disabled: '0' },
  pagination: { limit: 50 },
})

// Enabled triggers and run-as users of the listed workflows, fetched once
// per page.
const userStore = useUserStore()
const triggers = ref({})

function triggersOf(workflow) {
  return triggers.value[workflow.workflowID] || []
}

// A manual trigger plays, a scheduled one ticks, an event one fires.
function triggerIcon({ eventType = '' }) {
  if (eventType === 'onManual') return 'pi pi-play'
  if (eventType === 'onInterval' || eventType === 'onTimestamp') return 'pi pi-clock'
  return 'pi pi-bolt'
}

// The user a workflow runs as; none means whoever triggers it.
function runsAs(workflow) {
  const userID = workflow.runAs
  return userID && userID !== '0' ? userStore.findByID(userID) : undefined
}

watch(items, async workflows => {
  const ids = (workflows || []).map(w => w.workflowID)
  userStore.resolveUsers((workflows || []).map(w => w.runAs).filter(id => id && id !== '0'))
  if (!ids.length) return

  try {
    const { set = [] } = await $AutomationAPI.triggerList({ workflowID: ids, limit: 0 })
    const byWorkflow = {}
    for (const trg of set) (byWorkflow[trg.workflowID] ||= []).push(trg)
    triggers.value = byWorkflow
  } catch (e) {
    console.error('Failed to load workflow triggers:', e)
  }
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
          resource: `corteza::automation:workflow/${item.workflowID}`,
          title: item.meta?.name || item.handle || item.workflowID,
          target: item.meta?.name || item.handle || item.workflowID,
        })
      },
    })
  }

  if (item.canDeleteWorkflow) {
    if (menuItems.length > 0) menuItems.push({ separator: true })
    menuItems.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => onConfirmDelete(item),
    })
  }

  return menuItems
}

function onConfirmDelete(item) {
  confirmDelete({
    message: t('general.confirm.delete'),
    header: item.meta?.name || item.handle || item.workflowID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $AutomationAPI.workflowDelete({ workflowID: item.workflowID })
    workflowStore.removeFromList(item.workflowID)
    $toast.toastSuccess(t('notification.workflow.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.workflow.delete.error'))(e)
  }
}
</script>
