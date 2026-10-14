<template>
  <div class="flex flex-col gap-4" data-testid="custom-chart-editor">
    <CEditorSection
      id="reports"
      icon="pi pi-database"
      :title="$t('chart.edit.custom.reports.title')"
      :description="$t('chart.edit.custom.reports.description')"
    >
      <CFormGroup :label="$t('chart.edit.custom.reports.title')">
        <template #actions>
          <Button
            :label="$t('general.label.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            data-testid="custom-chart-add-report"
            @click="addReport"
          />
        </template>

        <CListDetail
          v-model="reportsModel"
          v-model:selected="selectedReport"
          :hide-remove="reports.length <= 1"
          :remove-label="$t('chart.edit.custom.report.remove')"
        >
          <template #item="{ item: r, index, selected }">
            <span
              class="block w-full text-sm whitespace-normal break-words"
              :class="selected ? 'text-primary font-medium' : ''"
              :data-testid="`custom-report-label-${index}`"
            >
              {{ r.name?.trim() || $t('chart.edit.custom.report.title', { number: index + 1 }) }}
            </span>
          </template>

          <template #detail="{ item: r, index: i }">
            <CustomReport :report="r" :index="i" :modules="modules" :issues="issues" />
          </template>
        </CListDetail>
      </CFormGroup>
    </CEditorSection>

    <CEditorSection
      id="option"
      icon="pi pi-code"
      :title="$t('chart.edit.custom.option.title')"
      :description="$t('chart.edit.custom.option.description')"
    >
      <div class="flex flex-col gap-4">
        <div class="flex flex-col gap-2">
          <span class="font-medium text-muted-color text-sm uppercase tracking-wide">
            {{ $t('chart.edit.custom.starter.label') }}
          </span>
          <div class="flex flex-wrap items-center gap-3">
            <Button
              :label="$t('chart.edit.custom.starter.open')"
              icon="pi pi-th-large"
              severity="secondary"
              size="small"
              data-testid="custom-chart-starters-open"
              @click="pickerVisible = true"
            />
            <small class="text-muted-color">{{ $t('chart.edit.custom.starter.footnote') }}</small>
          </div>
        </div>

        <CustomStarterPicker
          v-model:visible="pickerVisible"
          :dimension-count="reportDimensions"
          :value-count="reportValues"
          :fresh="freshReport"
          @pick="insertStarter"
        />

        <CFormGroup
          name="customOption"
          :label="$t('chart.edit.custom.option.label')"
          input-id="customOption"
        >
          <template #actions>
            <a
              :href="echartsOptionDocs()"
              target="_blank"
              rel="noopener noreferrer"
              class="text-primary"
              :aria-label="$t('chart.edit.custom.option.docs')"
              v-tooltip.top="$t('chart.edit.custom.option.docs')"
              data-testid="custom-chart-option-docs"
            >
              <i class="pi pi-external-link text-sm" />
            </a>
          </template>
          <div data-testid="custom-chart-option">
            <CCodeEditor id="customOption" v-model="text" language="json" min-height="360px" />
          </div>
        </CFormGroup>

        <div v-if="issues.length" class="flex flex-col gap-1" data-testid="custom-chart-issues">
          <Message
            v-for="(issue, i) in issues"
            :key="i"
            severity="error"
            size="small"
            variant="simple"
          >
            <span class="whitespace-normal break-words">{{ issueText(issue) }}</span>
            <span v-if="issue.path" class="ml-1 font-mono whitespace-normal break-words">
              ({{ issue.path }})
            </span>
          </Message>
        </div>
        <Message v-else severity="success" size="small" variant="simple">
          {{ $t('chart.edit.custom.option.valid') }}
        </Message>

        <div class="flex flex-col gap-2" data-testid="custom-chart-help">
          <button
            type="button"
            class="flex items-center gap-2 self-start font-medium text-muted-color text-sm uppercase tracking-wide hover:text-color"
            :aria-expanded="helpOpen"
            data-testid="custom-chart-help-toggle"
            @click="helpOpen = !helpOpen"
          >
            <i :class="helpOpen ? 'pi pi-chevron-down' : 'pi pi-chevron-right'" class="text-xs" />
            {{ $t('chart.edit.custom.help.label') }}
          </button>

          <div v-show="helpOpen">
            <div class="flex flex-col gap-3 text-sm">
              <p>{{ $t('chart.edit.custom.help.intro') }}</p>
              <ol class="list-decimal pl-5 flex flex-col gap-1">
                <li>{{ $t('chart.edit.custom.help.step.reports') }}</li>
                <li>{{ $t('chart.edit.custom.help.step.series') }}</li>
                <li>{{ $t('chart.edit.custom.help.step.columns') }}</li>
              </ol>

              <p>{{ $t('chart.edit.custom.help.datasets') }}</p>

              <p>{{ $t('chart.edit.custom.help.shapers') }}</p>
              <dl class="grid grid-cols-1 md:grid-cols-[max-content_1fr] gap-x-4 gap-y-2">
                <template v-for="shaper in shaperHelp" :key="shaper.as">
                  <dt class="font-mono">{{ shaper.as }}</dt>
                  <dd class="flex flex-col gap-1 min-w-0">
                    <span>{{ $t(`chart.edit.custom.help.shaper.${shaper.as}`) }}</span>
                    <code class="font-mono text-xs text-muted-color whitespace-normal break-words">
                      {{ shaper.example }}
                    </code>
                  </dd>
                </template>
              </dl>

              <p>{{ $t('chart.edit.custom.help.names') }}</p>
              <p>{{ $t('chart.edit.custom.help.formatting') }}</p>
              <p>{{ $t('chart.edit.custom.help.noScript') }}</p>
            </div>
          </div>
        </div>
      </div>
    </CEditorSection>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { compose } from '@planetcrust/human-js'
import { components } from '@planetcrust/human-vue'
import CustomReport from './CustomReport.vue'
import CustomStarterPicker from './CustomStarterPicker.vue'
import {
  columnRoles,
  customChartColumnLabelMap,
  customChartErrorText,
  customChartFields,
  customChartIssues,
  customChartStarters,
  echartsOptionDocs,
  isUntouchedReport,
  newCustomDimension,
  newCustomReport,
  starterMisfit,
  parseCustomOption,
} from '../../../lib/custom-chart'

const { CCodeEditor, CEditorSection } = components

const { t } = useI18n()
const confirm = useConfirm()

const props = defineProps({
  // A compose.CustomChart, edited in place.
  chart: {
    type: Object,
    required: true,
  },
  modules: {
    type: Array,
    required: true,
  },
})

// What the parser said about the text, shared with the editor view, which
// holds the save until it parses.
const jsonError = inject('customOptionError', ref(undefined))

const stringify = option => JSON.stringify(option ?? {}, null, 2)

// The text being edited. The option is written only when the text parses, so
// the chart always holds the last option that did.
const text = ref(stringify(props.chart.config.custom?.option))

// The text a starter last put there: replacing it asks nothing.
let starterText = props.chart.chartID && props.chart.chartID !== '0' ? undefined : text.value
// The starter that wrote starterText; a new chart begins with the bar starter.
let lastStarter =
  starterText === undefined ? undefined : customChartStarters.find(s => s.id === 'barLine')

watch(text, value => {
  const { option, error } = parseCustomOption(value)
  jsonError.value = error
  if (!error) {
    props.chart.config.custom ??= {}
    props.chart.config.custom.option = option
  }
})

// A saved chart comes back as a new instance: the editor shows what it holds.
watch(
  () => props.chart,
  chart => {
    text.value = stringify(chart.config.custom?.option)
    jsonError.value = undefined
  },
)

const reports = computed(() => props.chart.config.reports || [])

const reportsModel = computed({
  get: () => reports.value,
  set: v => {
    props.chart.config.reports = v
  },
})

const selectedReport = ref(0)

const reportDimensions = computed(() => (reports.value[0]?.dimensions || []).length)

// How many value columns report 1 gives a starter: its metrics, or count.
const reportValues = computed(
  () => columnRoles(compose.customChartColumns(reports.value[0] || {})).values.length,
)

// Report 1's columns in words, by column name: what a starter names an axis or
// a radar indicator with.
const reportLabels = computed(() => {
  const report = reports.value[0] || {}
  const module = props.modules.find(m => m.moduleID === report.moduleID)
  return customChartColumnLabelMap(t, report, customChartFields(t, module))
})

// A starter's option over report 1's columns and their labels.
const buildStarter = s =>
  s.build(compose.customChartColumns(reports.value[0] || {}), c => reportLabels.value[c] || c)

// An option still as its starter wrote it follows report 1's columns and their
// labels, so picking a module on a new chart redraws the template over what it
// returns.
watch(
  () => JSON.stringify(reportLabels.value),
  () => {
    if (!lastStarter || text.value !== starterText) return
    if (starterMisfit(t, lastStarter, reportDimensions.value, false, reportValues.value)) return
    const next = stringify(buildStarter(lastStarter))
    text.value = next
    starterText = next
  },
)

const issues = computed(() => customChartIssues(props.chart.config, jsonError.value))

// One example per shape, as it is written in the option.
const shaperHelp = [
  { as: 'rows', example: '{ "$report": 0, "as": "rows", "columns": ["dimension_0", "count"] }' },
  {
    as: 'items',
    example: '{ "$report": 0, "as": "items", "name": "dimension_0", "value": "count" }',
  },
  {
    as: 'series',
    example:
      '{ "$report": 0, "as": "series", "index": "dimension_0", "split": "dimension_1", "value": "count", "template": { "type": "bar", "stack": "total" } }',
  },
  {
    as: 'pivot',
    example:
      '{ "$report": 0, "as": "pivot", "index": "dimension_0", "split": "dimension_1", "value": "count" }',
  },
  {
    as: 'nodes',
    example: '{ "$report": 0, "as": "nodes", "columns": ["dimension_0", "dimension_1"] }',
  },
  {
    as: 'links',
    example:
      '{ "$report": 0, "as": "links", "source": "dimension_0", "target": "dimension_1", "value": "count" }',
  },
  {
    as: 'tree',
    example:
      '{ "$report": 0, "as": "tree", "levels": ["dimension_0", "dimension_1"], "value": "count" }',
  },
  {
    as: 'boxplot',
    example: '{ "$report": 0, "as": "boxplot", "group": "dimension_1", "value": "count" }',
  },
  { as: 'values', example: '{ "$report": 0, "as": "values", "column": "dimension_0" }' },
  {
    as: 'frames',
    example:
      '{ "$report": 0, "as": "frames", "index": "dimension_0", "split": "dimension_1", "value": "count", "cumulative": true }',
  },
  {
    as: 'fraction',
    example: '{ "$report": 0, "as": "fraction", "value": "count", "max": 100 }',
  },
]

const helpOpen = ref(false)

// Report 1 still as it was added: a starter picked now gives it the rows it needs.
const freshReport = computed(() => isUntouchedReport(reports.value[0] || {}))

// A new chart opens on the templates.
const pickerVisible = ref(starterText !== undefined && freshReport.value)

function issueText(issue) {
  return customChartErrorText(t, issue)
}

function insertStarter(s) {
  if (freshReport.value) addStarterRows(s, reports.value[0])

  const next = stringify(buildStarter(s))
  const apply = () => {
    text.value = next
    starterText = next
    lastStarter = s
    pickerVisible.value = false
  }

  if (!text.value.trim() || text.value === starterText) {
    apply()
    return
  }

  confirm.require({
    header: t('chart.edit.custom.starter.replace.header'),
    message: t('chart.edit.custom.starter.replace.message'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('general.label.cancel'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('chart.edit.custom.starter.replace.accept'),
      severity: 'warn',
      size: 'small',
    },
    accept: apply,
  })
}

// The empty dimension and metric rows a starter needs, for the author to pick
// their fields: one per dimension it reads, and a metric per value when it
// reads more than one, or one for a starter showing a single number.
function addStarterRows(s, report) {
  if (!report) return
  report.dimensions = Array.from({ length: s.dimensions }, () => newCustomDimension())
  const metrics = s.values > 1 ? s.values : s.dimensions === 0 ? 1 : 0
  report.metrics = [
    ...(report.metrics || []),
    ...Array.from({ length: metrics }, () => ({ field: undefined })),
  ]
}

function addReport() {
  props.chart.config.reports ??= []
  props.chart.config.reports.push(newCustomReport())
  selectedReport.value = props.chart.config.reports.length - 1
}
</script>
