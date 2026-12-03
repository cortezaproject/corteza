<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('chart.navigation.chart') }}</span>
  </Teleport>

  <CViewContainer>
    <CResourceList
      resource="corteza::compose:chart"
      :title="$t('chart.navigation.chart')"
      :description="$t('chart.list.description')"
      ref="resourceListRef"
      primary-key="chartID"
      :fields="chartFields"
      :items="chartList"
      :filter="filter"
      @update:filter="Object.assign(filter, $event)"
      :sorting="sorting"
      :pagination="pagination"
      :loading="loading"
      :action-items="getActionsMenuItems"
      :translations="{
        searchPlaceholder: $t('chart.searchPlaceholder'),
        showingPagination: 'general.resourceList.pagination.showing',
        singlePluralPagination: 'general.resourceList.pagination.single',
        prevPagination: $t('general.resourceList.pagination.prev'),
        nextPagination: $t('general.resourceList.pagination.next'),
        recordsPerPage: $t('general.resourceList.pagination.recordsPerPage'),
        resourceSingle: $t('general.label.chart.single'),
        resourcePlural: $t('general.label.chart.plural'),
      }"
      clickable
      class="h-full"
      @sort="handleSort"
      @row-click="handleRowClick"
      @page-change="handlePageChange"
    >
      <template #header>
        <div class="flex items-center gap-2">
          <Button
            v-if="namespace?.canCreateChart"
            :label="$t('chart.createLabel')"
            icon="pi pi-plus"
            size="small"
            @click="showTypeSelector = true"
          />
          <Button
            v-if="namespace?.canImportCharts"
            data-test-id="button-import-chart"
            :label="$t('general.transfer.import.button')"
            icon="pi pi-upload"
            size="small"
            severity="secondary"
            @click="importOpen = true"
          />
          <Button
            v-if="namespace?.canExportCharts"
            data-test-id="button-export-listed"
            :label="$t('general.export')"
            icon="pi pi-download"
            size="small"
            severity="secondary"
            :disabled="!listedExport.length"
            @click="exportListed"
          />
          <CPermissionsButton
            v-if="namespace?.canGrant"
            v-tooltip.bottom="$t('general.label.permissions')"
            :resource="`corteza::compose:chart/${namespace.namespaceID}/*`"
          />
        </div>
      </template>

      <template #body-name="{ data }">
        <div class="flex items-center gap-3">
          <ItemTile :icon="data.meta?.icon" :color="data.meta?.color" kind="compose:chart" />
          <div class="flex flex-col">
            <span class="flex flex-wrap items-center gap-2">
              {{ data.name }}
              <CLabelList :labels="data.labels" :projectID="namespace?.projectID" />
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

      <template #body-handle="{ data }">
        <code class="text-sm">{{ data.handle || '-' }}</code>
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

    <!-- Chart Type Selector Dialog -->
    <CDialog v-model:visible="showTypeSelector" :title="$t('chart.createLabel')" size="md">
      <div class="grid grid-cols-2 sm:grid-cols-3 gap-4 p-2">
        <div
          v-for="ct in chartTypes"
          :key="ct.category"
          class="flex flex-col items-center gap-2 p-4 border border-surface rounded cursor-pointer hover:bg-highlight transition-colors"
          @click="createChart(ct.category)"
        >
          <i :class="ct.icon" class="text-2xl text-primary" />
          <span class="text-sm font-medium text-center">{{ ct.label }}</span>
        </div>
      </div>
    </CDialog>
    <ImportDialog v-model:visible="importOpen" @imported="onImported" />
    <ExportDialog
      v-model:visible="exportOpen"
      kind="chart"
      :select="exportSelect"
      :name="exportName"
    />
  </CViewContainer>
</template>

<script setup>
import ItemTile from '@/components/ItemTile.vue'
import ExportDialog from '@/components/transfer/ExportDialog.vue'
import ImportDialog from '@/components/transfer/ImportDialog.vue'
import { listedSelectors, mayExportChart } from '@/components/transfer/transferKinds'
import { useTransfer } from '@/components/transfer/useTransfer'
import {
  changedAtText,
  changedAtField,
  components,
  useConfirmDelete,
  usePermissions,
  useResourceList,
} from '@planetcrust/human-vue'
import { useChartStore } from '@planetcrust/human-vue'
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

const { CLabelFilter, CLabelList, CMarkdownLine, CResourceList, CViewContainer } = components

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
const chartStore = useChartStore()

const resourceListRef = ref()
const filterMenu = ref()

function toggleFilterMenu(event) {
  filterMenu.value.toggle(event)
}
const showTypeSelector = ref(false)

const chartTypes = [
  { category: '', label: t('block.chart.addGeneric'), icon: 'pi pi-chart-bar' },
  { category: 'funnel', label: t('block.chart.addFunnel'), icon: 'pi pi-sort-amount-down' },
  { category: 'gauge', label: t('block.chart.addGauge'), icon: 'pi pi-gauge' },
  { category: 'radar', label: t('block.chart.addRadar'), icon: 'pi pi-chart-scatter' },
  { category: 'custom', label: t('block.chart.addCustom'), icon: 'pi pi-code' },
]

// Column definitions
const chartFields = [
  {
    key: 'name',
    sortable: true,
    header: t('chart.list.columns.name'),
  },
  {
    key: 'handle',
    sortable: true,
    header: t('chart.list.columns.handle'),
  },
  changedAtField(t('general.columns.changedAt')),
]

// Resource list composable
const {
  items: chartList,
  loading,
  filter,
  sorting,
  pagination,
  handleSort,
  handlePageChange,
  filterList,
} = useResourceList(
  params =>
    $ComposeAPI.chartListCancellable({
      namespaceID: props.namespace.namespaceID,
      ...params,
    }),
  {
    filter: { query: '', labels: [] },
    pagination: { limit: 50 },
  },
)

// Methods
function handleRowClick({ data }) {
  if (!(data.canUpdateChart || data.canDeleteChart)) {
    return
  }
  router.push({
    name: 'admin.charts.edit',
    params: { chartID: data.chartID },
  })
}

function createChart(category) {
  showTypeSelector.value = false
  router.push({
    name: 'admin.charts.create',
    query: category ? { category } : {},
  })
}

// Actions menu methods
function getActionsMenuItems(chart) {
  const items = []

  if (chart.canGrant) {
    items.push({
      label: t('general.label.permissions'),
      icon: 'pi pi-lock',
      command: () => {
        resourceListRef.value.hideActionsMenu()
        openPermissions({
          resource: `corteza::compose:chart/${props.namespace.namespaceID}/${chart.chartID}`,
          title: chart.name || chart.handle || chart.chartID,
          target: chart.name || chart.handle || chart.chartID,
        })
      },
    })
  }

  if (mayExportChart(props.namespace, chart)) {
    items.push({
      label: t('general.label.export'),
      icon: 'pi pi-download',
      command: () =>
        openExportIn(
          'chart',
          props.namespace,
          chart.handle || chart.chartID,
          chart.name || chart.handle || chart.chartID,
        ),
    })
  }

  if (chart.canDeleteChart) {
    if (items.length > 0) items.push({ separator: true })
    items.push({
      label: t('general.label.delete'),
      icon: 'pi pi-trash',
      class: 'text-red-500',
      command: () => onConfirmDelete(chart),
    })
  }

  return items
}

function onConfirmDelete(chart) {
  confirmDelete({
    message: t('chart.list.delete'),
    header: chart.name,
    onConfirm: () => handleDelete(chart),
  })
}

async function handleDelete(chart) {
  resourceListRef.value.hideActionsMenu()
  try {
    await chartStore.delete({ namespaceID: props.namespace.namespaceID, chartID: chart.chartID })
    $toast.toastSuccess(t('notification.chart.deleted'))
    filterList()
  } catch (e) {
    console.error('Failed to delete chart:', e)
    $toast.toastErrorHandler(t('notification.chart.deleteFailed'))(e)
  }
}

// What the toolbar's Export takes: every listed chart the caller may export
const listedExport = computed(() => listedSelectors('chart', chartList.value, props.namespace))

function exportListed() {
  openExportListed(
    listedExport.value,
    t('general.transfer.export.charts', listedExport.value.length),
  )
}

// The list and the chart store take in what an import wrote
function onImported() {
  chartStore.load({ namespaceID: props.namespace.namespaceID }).catch(() => {})
  filterList()
}
</script>
