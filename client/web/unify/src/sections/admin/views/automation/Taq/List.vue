<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('automation.taq.list.title') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::automation:ng-automation"
      :title="$t('automation.taq.list.title')"
      :description="$t('automation.taq.list.description')"
      ref="resourceListRef"
      primary-key="automationID"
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
        searchPlaceholder: $t('automation.taq.list.filterForm.query.placeholder'),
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
      @row-click="
        ({ data }) =>
          $router.push({
            name: 'automation.taq.edit',
            params: { automationID: data.automationID },
          })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('automation.taq.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'automation.taq.create' })"
          />

          <CPermissionsButton
            v-if="canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            resource="corteza::automation:ng-automation/*"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex flex-col">
          <div class="flex flex-wrap items-center gap-2">
            <span>{{ data.meta?.short || data.handle || '-' }}</span>
            <CPill v-if="!data.enabled" tone="amber" variant="outline" icon="pi pi-ban">
              {{ $t('general.label.disabled') }}
            </CPill>
            <CPill
              v-if="issuesOf(data).length"
              v-tooltip.bottom="
                issuesOf(data)
                  .map(i => i.message)
                  .join('\n')
              "
              tone="red"
              variant="outline"
              icon="pi pi-exclamation-triangle"
            >
              {{ $t('automation.taq.list.issues', issuesOf(data).length) }}
            </CPill>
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

      <template #body-startsOn="{ data }">
        <TriggerChips :triggers="(data.triggers || []).filter(t => t.enabled)" />
      </template>

      <template #body-runsAs="{ data }">
        <CUserAvatar
          :userID="data.runAs"
          :fallback="$t('automation.taq.list.runsAsInvoker')"
          with-name
        />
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
import { useAutomationStore } from '@planetcrust/human-vue'
import TriggerChips from '@/sections/admin/components/Automation/TriggerChips.vue'

const {
  CLabelFilter,
  CLabelList,
  CMarkdownLine,
  CPill,
  CResourceList,
  CResourceStatusFilter,
  CUserAvatar,
  CViewContainer,
} = components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()
const { open: openPermissions } = usePermissions()
const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('automation/', 'grant'))
const canCreate = computed(() => rbac.can('automation/', 'ng-automation.create'))

const $toast = inject('$toast')
const $AutomationAPI = inject('$AutomationAPI')
const automationStore = useAutomationStore()

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

// The problems that keep a TAQ from running as built; an entry without a
// message says nothing and is left out.
function issuesOf(taq) {
  return (taq.issues || []).filter(i => i.message)
}

const fields = [
  {
    key: 'name',
    sortable: true,
    header: t('automation.taq.list.columns.name'),
  },
  {
    key: 'startsOn',
    header: t('automation.taq.list.columns.startsOn'),
  },
  {
    key: 'runsAs',
    header: t('automation.taq.list.columns.runsAs'),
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
} = useResourceList(params => $AutomationAPI.ngAutomationListCancellable({ ...params }), {
  filter: { query: '', deleted: '0', disabled: '0', labels: [] },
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
          resource: `corteza::automation:ng-automation/${item.automationID}`,
          title: item.meta?.short || item.handle || item.automationID,
          target: item.meta?.short || item.handle || item.automationID,
        })
      },
    })
  }

  if (item.canDeleteNgAutomation) {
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
    header: item.meta?.short || item.handle || item.automationID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $AutomationAPI.ngAutomationDelete({ automationID: item.automationID })
    automationStore.removeFromList(item.automationID)
    $toast.toastSuccess(t('notification.taq.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.taq.delete.error'))(e)
  }
}
</script>
