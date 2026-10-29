<template>
  <div class="flex flex-col gap-3">
    <CFormSection>
      <CFormGroup :label="$t('block.chart.display')" required>
        <div class="flex gap-2">
          <CInputChart
            v-model="chartID"
            :namespaceID="namespace?.namespaceID"
            :placeholder="$t('block.chart.pick')"
            class="flex-1"
          />
          <Button
            v-if="chartID"
            icon="pi pi-external-link"
            severity="secondary"
            :title="$t('block.chart.openInBuilder')"
            @click="goToChart"
          />
        </div>
      </CFormGroup>
    </CFormSection>

    <template v-if="chartID && isDrillDownAvailable">
      <CFormSection :title="$t('block.chart.drillDown.label')">
        <div class="flex flex-col gap-3">
          <CInputToggleCard
            v-model="drillDownEnabled"
            :label="$t('block.chart.drillDown.enabled')"
            :description="$t('block.chart.drillDown.description')"
          />

          <template v-if="drillDownEnabled">
            <CFormGroup
              :label="$t('block.chart.drillDown.blockID')"
              :description="$t('block.chart.drillDown.blockIDFootnote')"
            >
              <CInputSelect
                v-model="drillDownBlockID"
                :options="drillDownOptions"
                option-label="label"
                option-value="value"
                :placeholder="$t('block.chart.drillDown.openInModal')"
                class="w-full"
                show-clear
              />
            </CFormGroup>

            <CFormGroup v-if="!drillDownBlockID" :label="$t('block.chart.drillDown.fields')">
              <CFieldPicker
                :all-fields="allModuleFields"
                :model-value="drillDownFields"
                :available-label="$t('field.selector.available')"
                :selected-label="$t('field.selector.selected')"
                :select-all-label="$t('field.selector.selectAll')"
                :unselect-all-label="$t('field.selector.unselectAll')"
                :search-placeholder="$t('field.selector.search')"
                :no-items-label="$t('field.no-items-found')"
                @update:model-value="onFieldPickerUpdate"
              />
            </CFormGroup>
          </template>
        </div>
      </CFormSection>
    </template>

    <CFormSection v-if="chartID && selectedChart">
      <CInputToggleCard
        v-model="liveFilterEnabled"
        :label="$t('block.chart.enableLiveFilter')"
        :description="$t('block.chart.enableLiveFilterDescription')"
      />
    </CFormSection>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import CInputChart from '@planetcrust/human-vue/src/components/input/CInputChart.vue'
import { components, useModuleStore } from '@planetcrust/human-vue'
import { useChartStore } from '@planetcrust/human-vue'
import { NoID } from '@planetcrust/human-js'

const { CInputSelect } = components

const router = useRouter()
const { t } = useI18n()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
  // The builder's working blocks, unsaved edits included
  blocks: { type: Array, default: undefined },
})

const block = inject('blockDraft')
const $ComposeAPI = inject('$ComposeAPI')

const moduleStore = useModuleStore()
const chartStore = useChartStore()

function updateOptions(key, value) {
  if (!block.value.options) block.value.options = {}
  block.value.options[key] = value
}

const emptyDrillDown = () => ({ enabled: false, blockID: '', recordListOptions: { fields: [] } })

// A drill-down names a record list and fields of the chart's module, so another
// chart starts without one.
const chartID = computed({
  get: () => block.value.options?.chartID,
  set: v => {
    if (v === block.value.options?.chartID) return
    updateOptions('chartID', v)
    updateOptions('drillDown', emptyDrillDown())
  },
})

const liveFilterEnabled = computed({
  get: () => !!block.value.options?.liveFilterEnabled,
  set: v => updateOptions('liveFilterEnabled', v),
})

const drillDownEnabled = computed({
  get: () => !!block.value.options?.drillDown?.enabled,
  set: v => updateOptions('drillDown', { ...block.value.options?.drillDown, enabled: v }),
})

const drillDownBlockID = computed({
  get: () => block.value.options?.drillDown?.blockID || '',
  set: v => updateOptions('drillDown', { ...block.value.options?.drillDown, blockID: v }),
})

const drillDownFields = computed({
  get: () => {
    // Names, objects with a name, or field IDs as Corteza stored them
    const fields = block.value.options?.drillDown?.recordListOptions?.fields || []
    return fields.map(f => {
      const ref = f?.name ?? f
      return allModuleFields.value.find(mf => mf.fieldID && mf.fieldID === ref)?.name ?? ref
    })
  },
  set: v => {
    const drillDown = block.value.options?.drillDown || {}
    const recordListOptions = drillDown.recordListOptions || {}
    updateOptions('drillDown', {
      ...drillDown,
      recordListOptions: { ...recordListOptions, fields: v },
    })
  },
})

function onFieldPickerUpdate(names) {
  drillDownFields.value = names
}

const selectedChart = ref(null)

watch(
  () => block.value.options?.chartID,
  async id => {
    if (id && props.namespace?.namespaceID) {
      try {
        selectedChart.value = await chartStore.findByID({
          namespaceID: props.namespace.namespaceID,
          chartID: id,
        })
      } catch {
        selectedChart.value = null
      }
    } else {
      selectedChart.value = null
    }
  },
  { immediate: true },
)

const selectedChartModuleID = computed(() => {
  return selectedChart.value?.config?.reports?.[0]?.moduleID
})

const selectedChartModule = computed(() => {
  if (!selectedChartModuleID.value) return null
  return moduleStore.getByID(selectedChartModuleID.value) || null
})

const isDrillDownAvailable = computed(() => {
  if (!selectedChart.value) return false
  const metrics = selectedChart.value?.config?.reports?.[0]?.metrics || []
  return !metrics.some(({ type }) => type === 'gauge' || type === 'radar')
})

const drillDownOptions = computed(() => {
  const blocks = props.blocks ?? props.page?.blocks ?? []
  return blocks
    .filter(
      b =>
        b.kind === 'RecordList' &&
        b.blockID &&
        b.blockID !== NoID &&
        b.options?.moduleID === selectedChartModuleID.value,
    )
    .map(b => ({
      label: b.title || b.kind,
      value: b.blockID,
    }))
})

const allModuleFields = computed(() => {
  if (!selectedChartModule.value) return []
  const regular = selectedChartModule.value.fields || []
  const system = (selectedChartModule.value.systemFields?.() || []).map(f => ({
    ...f,
    label: t(`field.system.${f.name}`, f.label || f.name),
    isSystem: true,
  }))
  return [...regular, ...system]
})

function goToChart() {
  if (!chartID.value) return
  router.push({
    name: 'admin.charts.edit',
    params: { chartID: chartID.value },
  })
}
</script>
