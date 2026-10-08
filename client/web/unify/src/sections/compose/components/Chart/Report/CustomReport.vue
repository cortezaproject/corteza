<template>
  <Panel toggleable class="bg-surface" :data-testid="`custom-report-${index}`">
    <template #header="{ id, class: titleClass }">
      <div class="flex items-center gap-2 min-w-0">
        <template v-if="renaming">
          <InputText
            ref="nameInput"
            v-model="report.name"
            :placeholder="$t('chart.edit.custom.report.title', { number: index + 1 })"
            :aria-label="$t('chart.edit.custom.report.rename')"
            size="small"
            class="min-w-0"
            data-testid="custom-report-name"
            @keydown.enter.prevent="confirmName"
            @keydown.esc.prevent="cancelName"
          />
          <Button
            icon="pi pi-check"
            text
            rounded
            severity="success"
            size="small"
            :aria-label="$t('chart.edit.custom.report.renameConfirm')"
            v-tooltip.bottom="$t('chart.edit.custom.report.renameConfirm')"
            data-testid="custom-report-name-confirm"
            @click="confirmName"
          />
          <Button
            icon="pi pi-times"
            text
            rounded
            severity="secondary"
            size="small"
            :aria-label="$t('chart.edit.custom.report.renameCancel')"
            v-tooltip.bottom="$t('chart.edit.custom.report.renameCancel')"
            data-testid="custom-report-name-cancel"
            @click="cancelName"
          />
        </template>
        <span v-else :id="id" :class="titleClass" class="whitespace-normal break-words">
          {{ title }}
        </span>
        <Button
          v-if="!renaming"
          icon="pi pi-pencil"
          text
          rounded
          severity="secondary"
          size="small"
          :aria-label="$t('chart.edit.custom.report.rename')"
          v-tooltip.bottom="$t('chart.edit.custom.report.rename')"
          data-testid="custom-report-rename"
          @click="startRenaming"
        />
      </div>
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

    <div class="flex flex-col gap-8">
      <div class="grid grid-cols-1 lg:grid-cols-2 gap-x-4 gap-y-6">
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
            :invalid="missing('moduleID')"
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

          <CFormList
            :model-value="dimensions"
            :columns="dimensionColumns"
            :empty-message="$t('chart.edit.custom.dimension.none')"
            :remove-label="$t('chart.edit.custom.dimension.remove')"
            fit-width
          >
            <template #row="{ item: d, index: i }">
              <div class="contents" :data-testid="`custom-report-dimension-${i}`">
                <Select
                  v-model="d.field"
                  :options="dimensionFields"
                  option-label="text"
                  option-value="value"
                  :placeholder="$t('chart.edit.dimension.fieldPlaceholder')"
                  :invalid="missing(`dimensions.${i}.field`)"
                  :aria-label="$t('chart.edit.dimension.fieldLabel')"
                  :pt="{ overlay: { class: 'max-w-lg' } }"
                  size="small"
                  class="w-full min-w-0"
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
                  size="small"
                  class="w-full min-w-0"
                />
                <div class="flex justify-center">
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
                </div>
              </div>
            </template>
          </CFormList>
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

          <CFormList
            :model-value="metrics"
            :columns="metricColumns"
            :min-items="1"
            :empty-message="$t('chart.edit.custom.metric.none')"
            :remove-label="$t('chart.edit.custom.metric.remove')"
            fit-width
          >
            <template #row="{ item: m, index: i }">
              <Select
                v-model="m.field"
                :options="metricFields"
                option-label="text"
                option-value="value"
                :placeholder="$t('chart.edit.metric.fieldPlaceholder')"
                :invalid="missing(`metrics.${i}.field`)"
                :aria-label="$t('chart.edit.metric.fieldLabel')"
                :pt="{ overlay: { class: 'max-w-lg' } }"
                size="small"
                class="w-full min-w-0"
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
                :invalid="missing(`metrics.${i}.aggregate`)"
                :aria-label="$t('chart.edit.metric.function.label')"
                size="small"
                class="w-full min-w-0"
              />
              <div class="flex flex-col gap-1 min-w-0">
                <InputText
                  v-model="m.alias"
                  :disabled="!m.field || m.field === 'count'"
                  :placeholder="aliasPlaceholder(m)"
                  :aria-label="$t('chart.edit.custom.metric.alias')"
                  size="small"
                  class="w-full"
                />
                <small v-if="aliasIssue(i)" class="text-red-500 whitespace-normal break-words">
                  {{ aliasIssue(i) }}
                </small>
              </div>
            </template>
          </CFormList>
          <small class="text-muted-color">{{ $t('chart.edit.custom.metric.aliasFootnote') }}</small>
        </div>

        <!-- What the option reads: every column, and the first rows the chart drew -->
        <div class="flex flex-col gap-2" :data-testid="`custom-report-columns-${index}`">
          <button
            type="button"
            class="flex items-center gap-2 self-start font-medium text-muted-color text-sm uppercase tracking-wide hover:text-color"
            :aria-expanded="columnsOpen"
            @click="columnsOpen = !columnsOpen"
          >
            <i
              :class="columnsOpen ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
              class="text-xs"
            />
            {{ $t('chart.edit.custom.columns.title') }}
          </button>

          <div v-show="columnsOpen">
            <div class="flex flex-col gap-3">
              <p class="text-sm text-muted-color">
                {{ $t('chart.edit.custom.columns.description', { index }) }}
              </p>

              <div class="flex flex-wrap gap-2">
                <button
                  v-for="c in columnLabels"
                  :key="c.column"
                  type="button"
                  class="flex items-center gap-2 rounded-border border border-surface px-2 py-1 text-sm hover:border-primary"
                  v-tooltip.top="
                    copied === c.column
                      ? $t('chart.edit.custom.columns.copied')
                      : $t('chart.edit.custom.columns.copy')
                  "
                  :data-testid="`custom-report-column-${c.column}`"
                  @click="copyColumn(c.column)"
                >
                  <code class="font-mono">{{ c.column }}</code>
                  <span class="text-muted-color whitespace-normal break-words">{{ c.label }}</span>
                  <i :class="copied === c.column ? 'pi pi-check' : 'pi pi-copy'" class="text-xs" />
                </button>
              </div>

              <DataTable
                v-if="sampleRows.length"
                :value="sampleRows"
                size="small"
                class="text-sm"
                :data-testid="`custom-report-sample-${index}`"
              >
                <Column v-for="c in columnLabels" :key="c.column" :header="c.label">
                  <template #body="{ data }">{{ formatCell(c.column, data[c.column]) }}</template>
                </Column>
              </DataTable>
              <small class="text-muted-color">
                {{
                  sampleRows.length
                    ? $t('chart.edit.custom.columns.sample', {
                        shown: sampleRows.length,
                        total: reportRows.length,
                      })
                    : $t('chart.edit.custom.columns.noSample')
                }}
              </small>
            </div>
          </div>
        </div>
      </template>
    </div>
  </Panel>
</template>

<script setup>
import { computed, inject, nextTick, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { compose } from '@planetcrust/human-js'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'
import {
  customChartColumnLabels,
  customChartErrorText,
  isUntouchedReport,
} from '../../../lib/custom-chart'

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

// The report's own name, else its number.
const title = computed(
  () =>
    props.report.name?.trim() || t('chart.edit.custom.report.title', { number: props.index + 1 }),
)

const renaming = ref(false)
const nameInput = ref(null)
// The name before this rename began, which cancelling puts back.
let nameBefore

async function startRenaming() {
  nameBefore = props.report.name
  renaming.value = true
  await nextTick()
  nameInput.value?.$el?.focus?.()
}

function confirmName() {
  renaming.value = false
}

function cancelName() {
  props.report.name = nameBefore
  renaming.value = false
}

// A report still as it was added gets an empty dimension row once it has a
// module, for the author to pick the field it groups by.
watch(
  () => props.report.moduleID,
  (moduleID, previous) => {
    if (!moduleID || moduleID === previous) return
    if (isUntouchedReport(props.report)) addDimension()
  },
)

// Whether the chart is missing something at this path, so its input shows it.
const missing = path => props.issues.some(issue => issue.path === `reports.${props.index}.${path}`)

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

const dimensionColumns = computed(() => [
  { label: t('chart.edit.dimension.fieldLabel'), width: 'minmax(12rem, 3fr)' },
  { label: t('chart.edit.dimension.function.label'), width: 'minmax(9rem, 2fr)' },
  { width: '2.5rem' },
])

const metricColumns = computed(() => [
  { label: t('chart.edit.metric.fieldLabel'), width: 'minmax(12rem, 3fr)' },
  { label: t('chart.edit.metric.function.label'), width: 'minmax(9rem, 2fr)' },
  { label: t('chart.edit.custom.metric.alias'), width: 'minmax(10rem, 3fr)' },
])

// The rows the preview last drew, per report, labelled as the chart sees them.
const chartRows = inject('customChartRows', ref([]))
const reportRows = computed(() => chartRows.value?.[props.index] || [])
const sampleRows = computed(() => reportRows.value.slice(0, 5))

const columnLabels = computed(() =>
  customChartColumnLabels(t, props.report, [
    ...(module.value?.fields || []),
    ...(module.value?.systemFields
      ? module.value.systemFields().map(sf => ({ ...sf, label: t(`field.system.${sf.name}`) }))
      : []),
  ]),
)

// Dimension values as the rows hold them; counts and metrics as the chart prints them.
const formatCell = (column, v) =>
  column.startsWith('dimension_') ? v : compose.formatCustomNumber(v)

const columnsOpen = ref(true)

// The column whose name was copied last, for the moment it says so.
const copied = ref('')
async function copyColumn(column) {
  try {
    await navigator.clipboard.writeText(column)
    copied.value = column
    setTimeout(() => {
      if (copied.value === column) copied.value = ''
    }, 1500)
  } catch {
    copied.value = ''
  }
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
