<template>
  <Panel toggleable class="bg-surface" :data-testid="`custom-report-${index}`">
    <template #header="{ id, class: titleClass }">
      <span :id="id" :class="titleClass">
        {{ $t('chart.edit.custom.report.title', { number: index + 1, dataset: index }) }}
      </span>
    </template>

    <template #icons>
      <Button
        v-if="removable"
        icon="pi pi-trash"
        text
        rounded
        severity="danger"
        size="small"
        :aria-label="$t('chart.edit.custom.report.remove')"
        v-tooltip.bottom="$t('chart.edit.custom.report.remove')"
        @click="$emit('remove')"
      />
    </template>

    <div class="flex flex-col gap-4">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <CFormGroup
          :name="index === 0 ? 'moduleID' : ''"
          :label="$t('chart.edit.module.label')"
          :input-id="`customReportModule${index}`"
          required
        >
          <Select
            :id="`customReportModule${index}`"
            :name="index === 0 ? 'moduleID' : undefined"
            v-model="report.moduleID"
            :options="modules"
            option-label="name"
            option-value="moduleID"
            :placeholder="$t('chart.edit.module.placeholder')"
            :pt="{ overlay: { class: 'max-w-lg' } }"
            class="w-full"
            filter
            data-testid="custom-report-module"
          />
        </CFormGroup>

        <CFormGroup
          v-if="module"
          :label="$t('chart.edit.filter.preset')"
          :input-id="`customReportPreset${index}`"
        >
          <Select
            :id="`customReportPreset${index}`"
            v-model="report.filter"
            :options="predefinedFilters"
            option-label="text"
            option-value="value"
            :placeholder="$t('chart.edit.filter.noFilter')"
            class="w-full"
            show-clear
          />
        </CFormGroup>

        <CFormGroup
          v-if="module"
          :label="$t('chart.edit.filter.label')"
          class="col-span-1 lg:col-span-2"
        >
          <CInputExpression
            ref="filterInput"
            v-model="report.filter"
            dialect="ql"
            :scope="scope"
            :query-fields="module?.fields || []"
            :placeholder="$t('chart.edit.filter.placeholder')"
          />
          <small class="text-muted-color">{{ $t('chart.edit.filter.footnote') }}</small>
          <CExpressionHint
            :scope="scope"
            depends-on-placement
            class="block"
            @insert="filterInput?.insert($event)"
          />
        </CFormGroup>
      </div>

      <template v-if="module">
        <!-- Dimensions: any number, each a column dimension_<i> -->
        <div class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium text-muted-color text-sm uppercase tracking-wide">
              {{ $t('chart.edit.dimension.label') }}
            </span>
            <Button
              :label="$t('chart.edit.custom.dimension.add')"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              data-testid="custom-report-add-dimension"
              @click="addDimension"
            />
          </div>

          <p v-if="!dimensions.length" class="text-sm text-muted-color">
            {{ $t('chart.edit.custom.dimension.none') }}
          </p>

          <div
            v-if="dimensions.length"
            class="hidden lg:grid lg:grid-cols-12 gap-2 text-sm text-muted-color"
            aria-hidden="true"
          >
            <span class="lg:col-span-6">{{ $t('chart.edit.dimension.fieldLabel') }}</span>
            <span class="lg:col-span-4">{{ $t('chart.edit.dimension.function.label') }}</span>
          </div>

          <div
            v-for="(d, i) in dimensions"
            :key="i"
            class="grid grid-cols-1 lg:grid-cols-12 gap-2 items-start"
            :data-testid="`custom-report-dimension-${i}`"
          >
            <Select
              v-model="d.field"
              :options="dimensionFields"
              option-label="text"
              option-value="value"
              :placeholder="$t('chart.edit.dimension.fieldPlaceholder')"
              :aria-label="$t('chart.edit.dimension.fieldLabel')"
              :pt="{ overlay: { class: 'max-w-lg' } }"
              class="w-full lg:col-span-6"
              filter
              data-testid="custom-report-dimension-field"
              @change="e => onDimFieldChange(e.value, d)"
            />
            <Select
              v-model="d.modifier"
              :options="dimensionModifiers"
              option-label="text"
              option-value="value"
              :disabled="!d.field || !isTemporalField(d.field)"
              :placeholder="$t('chart.edit.dimension.function.placeholder')"
              :aria-label="$t('chart.edit.dimension.function.label')"
              class="w-full lg:col-span-4"
            />
            <div class="flex items-center gap-1 lg:col-span-2">
              <Button
                icon="pi pi-info-circle"
                text
                rounded
                severity="secondary"
                size="small"
                :aria-label="dimensionColumnHint(i)"
                v-tooltip.top="dimensionColumnHint(i)"
                :data-testid="`custom-report-dimension-column-${i}`"
              />
              <Button
                icon="pi pi-trash"
                text
                rounded
                severity="danger"
                size="small"
                :aria-label="$t('chart.edit.custom.dimension.remove')"
                @click="dimensions.splice(i, 1)"
              />
            </div>
          </div>
        </div>

        <!-- Metrics: count is always a column; each other metric is one under its alias -->
        <div class="flex flex-col gap-2">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium text-muted-color text-sm uppercase tracking-wide">
              {{ $t('chart.edit.metric.title') }}
            </span>
            <Button
              :label="$t('chart.edit.metric.add')"
              icon="pi pi-plus"
              severity="secondary"
              size="small"
              @click="addMetric"
            />
          </div>

          <div
            v-if="metrics.length"
            class="hidden lg:grid lg:grid-cols-12 gap-2 text-sm text-muted-color"
            aria-hidden="true"
          >
            <span class="lg:col-span-4">{{ $t('chart.edit.metric.fieldLabel') }}</span>
            <span class="lg:col-span-3">{{ $t('chart.edit.metric.function.label') }}</span>
            <span class="lg:col-span-4">{{ $t('chart.edit.custom.metric.alias') }}</span>
          </div>

          <div
            v-for="(m, i) in metrics"
            :key="i"
            class="grid grid-cols-1 lg:grid-cols-12 gap-2 items-start"
          >
            <Select
              v-model="m.field"
              :options="metricFields"
              option-label="text"
              option-value="value"
              :placeholder="$t('chart.edit.metric.fieldPlaceholder')"
              :aria-label="$t('chart.edit.metric.fieldLabel')"
              :pt="{ overlay: { class: 'max-w-lg' } }"
              class="w-full lg:col-span-4"
              filter
              @change="e => onMetricFieldChange(e.value, m)"
            />
            <Select
              v-model="m.aggregate"
              :options="metricAggregates"
              option-label="text"
              option-value="value"
              :disabled="!m.field || m.field === 'count'"
              :placeholder="$t('chart.edit.metric.function.placeholder')"
              :aria-label="$t('chart.edit.metric.function.label')"
              class="w-full lg:col-span-3"
            />
            <div class="flex flex-col gap-1 lg:col-span-4">
              <InputText
                v-model="m.alias"
                :disabled="!m.field || m.field === 'count'"
                :placeholder="aliasPlaceholder(m)"
                :aria-label="$t('chart.edit.custom.metric.alias')"
                class="w-full"
              />
              <small v-if="aliasIssue(i)" class="text-red-500 whitespace-normal break-words">
                {{ aliasIssue(i) }}
              </small>
            </div>
            <Button
              v-if="metrics.length > 1"
              icon="pi pi-trash"
              text
              rounded
              severity="danger"
              size="small"
              class="lg:col-span-1"
              :aria-label="$t('general.label.remove')"
              @click="metrics.splice(i, 1)"
            />
          </div>
          <small class="text-muted-color">{{ $t('chart.edit.custom.metric.aliasFootnote') }}</small>
        </div>
      </template>
    </div>
  </Panel>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { compose } from '@planetcrust/human-js'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'
import { customChartErrorText } from '../../../lib/custom-chart'

const { t } = useI18n()

const props = defineProps({
  // The report, edited in place.
  report: {
    type: Object,
    required: true,
  },
  index: {
    type: Number,
    required: true,
  },
  modules: {
    type: Array,
    required: true,
  },
  removable: {
    type: Boolean,
    default: false,
  },
  // Everything currently wrong with the chart, as customChartIssues lists it.
  issues: {
    type: Array,
    default: () => [],
  },
})

defineEmits(['remove'])

const metricAggregates = compose.chartUtil.aggregateFunctions.map(af => ({
  ...af,
  text: t(`chart.edit.metric.function.${af.text}`),
}))

const dimensionModifiers = compose.chartUtil.dimensionFunctions.map(df => ({
  ...df,
  text: t(`chart.edit.dimension.function.${df.text}`),
}))

const predefinedFilters = compose.chartUtil.predefinedFilters.map(pf => ({
  ...pf,
  text: t(`chart.edit.filter.${pf.text}`),
}))

const filterInput = ref(null)
const { scope } = useExpressionScope({ hasRecord: true })

const module = computed(() => props.modules.find(m => m.moduleID === props.report.moduleID))

const dimensions = computed(() => props.report.dimensions || [])
const metrics = computed(() => props.report.metrics || [])

const metricFields = computed(() => {
  if (!module.value) return []
  return [
    { value: 'count', text: t('chart.general.label.count') },
    ...module.value.fields
      .filter(f => f.kind === 'Number')
      .sort((a, b) => (a.label || a.name).localeCompare(b.label || b.name))
      .map(({ label, name }) => ({ value: name, text: label || name })),
  ]
})

const dimensionFields = computed(() => {
  if (!module.value) return []
  return [
    ...[...module.value.fields].sort((a, b) =>
      (a.label || a.name).localeCompare(b.label || b.name),
    ),
    ...(module.value.systemFields
      ? module.value.systemFields().map(sf => ({ ...sf, label: t(`field.system.${sf.name}`) }))
      : []),
  ]
    .filter(({ options = {} }) => !(options.useRichTextEditor || options.multiLine))
    .map(({ name, label, kind }) => ({ value: name, text: `${label || name} (${kind})`, kind }))
})

function isTemporalField(name) {
  return dimensionFields.value.some(f => f.value === name && f.kind === 'DateTime')
}

function onDimFieldChange(field, d) {
  if (!isTemporalField(field)) {
    d.modifier = dimensionModifiers[0]?.value
  }
}

function onMetricFieldChange(field, m) {
  if (field === 'count') {
    m.aggregate = undefined
    m.alias = undefined
  } else if (field && !m.aggregate) {
    m.aggregate = metricAggregates[0]?.value
  }
}

function addDimension() {
  props.report.dimensions ??= []
  props.report.dimensions.push({ field: undefined, modifier: dimensionModifiers[0]?.value })
}

function addMetric() {
  props.report.metrics ??= []
  props.report.metrics.push({ field: undefined })
}

// What the option calls a dimension's column.
function dimensionColumnHint(i) {
  return t('chart.edit.custom.dimension.column', { column: `dimension_${i}` })
}

// The column a metric is read under when it has no alias of its own.
function aliasPlaceholder(m) {
  if (!m.field || m.field === 'count') return 'count'
  return compose.customChartColumns({ metrics: [{ ...m, alias: undefined }] }).at(-1)
}

function aliasIssue(i) {
  const issue = props.issues.find(
    ({ code, path }) =>
      code === 'invalid_alias' && path === `reports.${props.index}.metrics.${i}.alias`,
  )
  return issue ? customChartErrorText(t, issue) : ''
}
</script>
