<template>
  <ReportEdit :chart="chart" :modules="modules" :supported-metrics="1">
    <template #dimension-options="{ index, dimension, field }">
      <div v-if="showPicker(field)" class="grid grid-cols-1 gap-4 mt-4">
        <CFormGroup
          :label="$t('chart.edit.dimension.options.label')"
          :input-id="`funnelOptions${index}`"
        >
          <CInputSelect
            multiple
            display="comma"
            :id="`funnelOptions${index}`"
            :model-value="getOptions(dimension)"
            :options="field.options.options"
            option-label="value"
            option-value="value"
            class="w-full"
            :hide-search="false"
            @update:model-value="v => setOptions(index, field, v)"
          />
        </CFormGroup>
      </div>
    </template>

    <template #metric-options="{ metric, index }">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 mt-4">
        <CFormGroup :label="$t('chart.edit.metric.labelLabel')" :input-id="`funnelLabel${index}`">
          <InputText :id="`funnelLabel${index}`" v-model="metric.label" class="w-full" />
        </CFormGroup>

        <CInputChoices
          :model-value="metric"
          flags
          :label="$t('chart.edit.metric.options.label')"
          :input-id="`funnelOptions${index}`"
          :options="[
            { value: 'fixTooltips', label: $t('chart.edit.metric.fixTooltips') },
            { value: 'relativeValue', label: $t('chart.edit.metric.relative') },
            { value: 'cumulative', label: $t('chart.edit.metric.cumulative') },
          ]"
        />
      </div>

      <NumberFormatting v-model="metric.formatting" :id-prefix="`funnel${index}`" />
    </template>
  </ReportEdit>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { inject } from 'vue'
import ReportEdit from './ReportEdit.vue'
import NumberFormatting from './NumberFormatting.vue'

const { CInputSelect } = components

defineProps({
  chart: {
    type: Object,
    default: () => ({}),
  },
  modules: {
    type: Array,
    required: true,
  },
})

const report = inject('reportDraft')

function showPicker(field) {
  return field && field.kind === 'Select' && field.options?.options
}
function getOptions(dimension) {
  const fields = dimension.meta?.fields || []
  return fields.map(f => f.value)
}
function setOptions(index, field, values) {
  if (!report.value.dimensions[index].meta) {
    report.value.dimensions[index].meta = {}
  }
  const options = field.options?.options || []
  report.value.dimensions[index].meta.fields = values
    .map(v => options.find(o => o.value === v))
    .filter(Boolean)
}
</script>
