<template>
  <ReportEdit
    :chart="chart"
    :modules="modules"
    :supported-metrics="1"
    :uses-dimensions-field="false"
  >
    <template #dimension-options="{ dimension }">
      <CFormGroup :label="$t('chart.edit.dimension.gaugeSteps')" class="mt-4">
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            @click="addStep(dimension)"
          />
        </template>

        <CFormList
          :model-value="dimension.meta?.steps || []"
          :columns="[
            { label: $t('chart.edit.metric.labelLabel'), width: '1fr' },
            { label: $t('chart.general.value'), width: '1fr' },
            { label: $t('chart.edit.metric.gaugeColor'), width: '8rem' },
          ]"
          :empty-message="$t('chart.edit.dimension.gaugeStepsEmpty')"
          fit-width
        >
          <template #row="{ item: step }">
            <InputText v-model="step.label" class="w-full" />
            <InputNumber v-model="step.value" fluid />
            <InputText v-model="step.color" class="w-full" />
          </template>
        </CFormList>
      </CFormGroup>
    </template>

    <template #metric-options="{ metric, index }">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 mt-4">
        <CFormGroup :label="$t('chart.edit.metric.labelLabel')" :input-id="`gaugeLabel${index}`">
          <InputText :id="`gaugeLabel${index}`" v-model="metric.label" class="w-full" />
        </CFormGroup>

        <CFormGroup :label="$t('chart.edit.metric.options.label')">
          <div class="flex items-center gap-2">
            <Checkbox
              v-model="metric.fixTooltips"
              :binary="true"
              :input-id="`gaugeFixTooltips${index}`"
            />
            <label :for="`gaugeFixTooltips${index}`">
              {{ $t('chart.edit.metric.fixTooltips') }}
            </label>
          </div>
        </CFormGroup>

        <CFormGroup
          :label="$t('chart.edit.metric.angle.start')"
          :input-id="`gaugeStartAngle${index}`"
        >
          <InputNumber :input-id="`gaugeStartAngle${index}`" v-model="metric.startAngle" fluid />
        </CFormGroup>

        <CFormGroup :label="$t('chart.edit.metric.angle.end')" :input-id="`gaugeEndAngle${index}`">
          <InputNumber :input-id="`gaugeEndAngle${index}`" v-model="metric.endAngle" fluid />
        </CFormGroup>
      </div>

      <NumberFormatting v-model="metric.formatting" :id-prefix="`gauge${index}`" />
    </template>
  </ReportEdit>
</template>

<script setup>
import ReportEdit from './ReportEdit.vue'
import NumberFormatting from './NumberFormatting.vue'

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

function addStep(dimension) {
  if (!dimension.meta) dimension.meta = {}
  if (!dimension.meta.steps) dimension.meta.steps = []
  dimension.meta.steps.push({ label: '', value: 0, color: '' })
}
</script>
