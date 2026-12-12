<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.apigw.list.title') }}</span>
  </Teleport>

  <CViewContainer class="flex flex-col gap-4">
    <!-- Profiler & Proxy Settings -->
    <CEditorSection
      id="settings"
      resource="system:apigw-route"
      icon="pi pi-sliders-h"
      :title="$t('system.apigw.settings.title')"
      :description="$t('system.apigw.settings.description')"
    >
      <CFormSection :columns="2">
        <CFormGroup
          :label="$t('system.apigw.settings.profiler.label')"
          :description="
            profilerSetting === 'global' ? $t('system.apigw.settings.profiler.globalHint') : ''
          "
        >
          <CSegmented
            v-model="profilerSetting"
            :options="profilerOptions"
            test-id="apigw-profiler"
            @update:model-value="onSettingsChanged"
          />
        </CFormGroup>

        <CInputToggleCard
          v-model="proxyFollowRedirects"
          :label="$t('system.apigw.settings.proxy.label')"
          :description="$t('system.apigw.settings.proxy.follow')"
          @update:model-value="onSettingsChanged"
        />
      </CFormSection>

      <div class="flex justify-end mt-4">
        <Button
          :label="$t('general.label.save')"
          icon="pi pi-save"
          size="small"
          :loading="savingSettings"
          @click="saveSettings"
        />
      </div>
    </CEditorSection>
    <CResourceList
      resource="corteza::system:apigw-route"
      :title="$t('system.apigw.list.title')"
      :description="$t('system.apigw.list.description')"
      ref="resourceListRef"
      primary-key="routeID"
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
        searchPlaceholder: $t('system.apigw.list.filterForm.query.placeholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.route.single'),
        resourcePlural: $t('general.label.route.plural'),
      }"
      clickable
      class="h-full"
      @update:filter="Object.assign(filter, $event)"
      @sort="handleSort"
      @row-click="
        ({ data }) =>
          $router.push({ name: 'system.apiGateway.edit', params: { routeID: data.routeID } })
      "
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex gap-2">
          <Button
            v-if="canCreate"
            :label="$t('system.apigw.list.new')"
            icon="pi pi-plus"
            size="small"
            @click="$router.push({ name: 'system.apiGateway.create' })"
          />
          <Button
            v-if="profilerSetting !== 'disabled'"
            :label="$t('system.apigw.list.profiler')"
            icon="pi pi-chart-line"
            severity="info"
            size="small"
            outlined
            @click="$router.push({ name: 'system.apiGateway.profiler' })"
          />
          <CPermissionsButton
            v-if="canGrant"
            resource="corteza::system:apigw-route/*"
            v-tooltip.bottom="$t('general.label.permissions')"
          />
        </div>
      </template>

      <template #body-endpoint="{ data }">
        <div class="flex flex-col">
          <div class="flex flex-wrap items-center gap-2">
            <span class="break-all">{{ data.endpoint || '-' }}</span>
            <CPill v-if="!data.enabled" tone="amber" variant="outline" icon="pi pi-ban">
              {{ $t('general.label.disabled') }}
            </CPill>
            <CPill
              v-if="data.meta?.async"
              v-tooltip.bottom="$t('system.apigw.list.asyncHint')"
              tone="indigo"
              variant="outline"
              icon="pi pi-forward"
            >
              {{ $t('system.apigw.list.async') }}
            </CPill>
          </div>
          <span
            v-if="data.meta?.description"
            class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere] me-10"
          >
            <CMarkdownLine :source="data.meta.description" />
          </span>
        </div>
      </template>

      <template #body-method="{ data }">
        <CTypeChip v-if="data.method" :label="data.method" />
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
import { computed, inject, onMounted, ref } from 'vue'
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

const {
  CEditorSection,
  CMarkdownLine,
  CPill,
  CResourceList,
  CResourceStatusFilter,
  CTypeChip,
  CViewContainer,
} = components

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const rbac = useRBACStore()
const canGrant = computed(() => rbac.can('system/', 'grant'))
const canCreate = computed(() => rbac.can('system/', 'apigw-route.create'))
const { open: openPermissions } = usePermissions()

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}

const fields = [
  {
    key: 'endpoint',
    sortable: true,
    header: t('system.apigw.list.columns.endpoint'),
  },
  {
    key: 'method',
    sortable: true,
    header: t('system.apigw.list.columns.method'),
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
} = useResourceList(params => $SystemAPI.apigwRouteListCancellable({ ...params }), {
  filter: { query: '', deleted: '0' },
  // Routes have no name; the list is keyed on the endpoint.
  sorting: { sortBy: 'endpoint', sortDesc: false },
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
          resource: `corteza::system:apigw-route/${item.routeID}`,
          title: item.endpoint || item.routeID,
        })
      },
    })
  }

  if (item.canDeleteApigwRoute) {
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
    header: item.endpoint || item.routeID,
    onConfirm: () => handleDelete(item),
  })
}

async function handleDelete(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.apigwRouteDelete({ routeID: item.routeID })
    $toast.toastSuccess(t('notification.gateway.delete.success'))
    filterList()
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.delete.error'))(e)
  }
}

async function handleRestore(item) {
  resourceListRef.value.hideActionsMenu()
  try {
    await $SystemAPI.apigwRouteUndelete({ routeID: item.routeID })
    $toast.toastSuccess(t('notification.gateway.restore.success'))
    filterList()
  } catch (e) {
    console.error('Failed to restore route:', e)
    $toast.toastErrorHandler(t('notification.gateway.restore.error'))(e)
  }
}

// --- Settings ---
const savingSettings = ref(false)
const settingsItems = ref([])
const profilerSetting = ref('disabled')
const proxyFollowRedirects = ref(false)

const profilerOptions = computed(() => [
  { value: 'disabled', label: t('system.apigw.settings.profiler.disabled') },
  { value: 'filter', label: t('system.apigw.settings.profiler.enabled') },
  { value: 'global', label: t('system.apigw.settings.profiler.global') },
])

function onSettingsChanged() {
  // Just marks dirty, save button handles persistence
}

async function fetchSettings() {
  try {
    const settings = await $SystemAPI.settingsList()
    settingsItems.value = settings || []

    const map = settings.reduce((m, { name, value }) => {
      m[name] = value
      return m
    }, {})

    // Derive profiler setting
    if (map['apigw.profiler.enabled']) {
      profilerSetting.value = map['apigw.profiler.global'] ? 'global' : 'filter'
    } else {
      profilerSetting.value = 'disabled'
    }

    proxyFollowRedirects.value = !!map['apigw.proxy.follow-redirects']
  } catch (e) {
    console.error('Failed to fetch settings:', e)
  }
}

async function saveSettings() {
  savingSettings.value = true
  try {
    const values = [
      {
        name: 'apigw.profiler.enabled',
        value: ['filter', 'global'].includes(profilerSetting.value),
      },
      { name: 'apigw.profiler.global', value: profilerSetting.value === 'global' },
      { name: 'apigw.proxy.follow-redirects', value: proxyFollowRedirects.value },
    ]

    await $SystemAPI.settingsUpdate({ values })
    $toast.toastSuccess(t('notification.settings.system.apigw.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.system.apigw.error'))(e)
  } finally {
    savingSettings.value = false
  }
}

onMounted(() => fetchSettings())
</script>
