<template>
  <div class="flex flex-col gap-4" data-testid="custom-chart-editor">
    <Panel toggleable>
      <template #header="{ id, class: titleClass }">
        <div class="flex flex-wrap items-center gap-2">
          <span :id="id" :class="titleClass">{{ $t('chart.edit.custom.reports.title') }}</span>
          <Button
            :label="$t('chart.edit.custom.report.add')"
            icon="pi pi-plus"
            severity="secondary"
            size="small"
            data-testid="custom-chart-add-report"
            @click="addReport"
          />
        </div>
      </template>

      <p class="text-sm text-muted-color mb-4">{{ $t('chart.edit.custom.reports.description') }}</p>

      <div class="flex flex-col gap-3">
        <CustomReport
          v-for="(r, i) in reports"
          :key="reportKey(r)"
          :report="r"
          :index="i"
          :modules="modules"
          :removable="reports.length > 1"
          :issues="issues"
          @remove="reports.splice(i, 1)"
        />
      </div>
    </Panel>

    <Panel :header="$t('chart.edit.custom.option.title')" toggleable>
      <div class="flex flex-col gap-4">
        <p class="text-sm text-muted-color">{{ $t('chart.edit.custom.option.description') }}</p>

        <div class="flex flex-col gap-2">
          <span class="font-medium text-muted-color text-sm uppercase tracking-wide">
            {{ $t('chart.edit.custom.starter.label') }}
          </span>
          <div class="flex flex-wrap gap-2">
            <Button
              v-for="s in customChartStarters"
              :key="s.id"
              :label="$t(`chart.edit.custom.starter.${s.id}.label`)"
              :icon="s.icon"
              :disabled="!!starterMisfit(s)"
              v-tooltip.bottom="starterTooltip(s)"
              severity="secondary"
              outlined
              size="small"
              :data-testid="`custom-chart-starter-${s.id}`"
              @click="insertStarter(s)"
            />
          </div>
          <small class="text-muted-color">{{ $t('chart.edit.custom.starter.footnote') }}</small>
        </div>

        <CFormGroup
          name="customOption"
          :label="$t('chart.edit.custom.option.label')"
          input-id="customOption"
        >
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

        <div class="flex flex-col gap-2 text-sm text-muted-color">
          <span class="font-medium text-sm uppercase tracking-wide">
            {{ $t('chart.edit.custom.help.label') }}
          </span>
          <p>{{ $t('chart.edit.custom.help.datasets') }}</p>
          <p>{{ $t('chart.edit.custom.help.shapers') }}</p>
          <ul class="flex flex-col gap-1">
            <li v-for="example in shaperExamples" :key="example" class="font-mono break-words">
              {{ example }}
            </li>
          </ul>
          <p>{{ $t('chart.edit.custom.help.noScript') }}</p>
        </div>
      </div>
    </Panel>
  </div>
</template>

<script setup>
import { computed, inject, ref, toRaw, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { compose } from '@planetcrust/human-js'
import { components } from '@planetcrust/human-vue'
import CustomReport from './CustomReport.vue'
import {
  customChartErrorText,
  customChartIssues,
  customChartStarters,
  newCustomReport,
  parseCustomOption,
} from '../../../lib/custom-chart'

const { CCodeEditor } = components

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

const reportDimensions = computed(() => (reports.value[0]?.dimensions || []).length)

const issues = computed(() => customChartIssues(props.chart.config, jsonError.value))

const shaperExamples = [
  '{ "$report": 0, "as": "rows", "columns": ["dimension_0", "count"] }',
  '{ "$report": 0, "as": "nodes", "columns": ["dimension_0", "dimension_1"] }',
  '{ "$report": 0, "as": "links", "source": "dimension_0", "target": "dimension_1", "value": "count" }',
  '{ "$report": 0, "as": "tree", "levels": ["dimension_0", "dimension_1"], "value": "count" }',
]

function issueText(issue) {
  return customChartErrorText(t, issue)
}

// Why a starter does not fit report 1's dimensions, or '' when it does.
function starterMisfit(s) {
  const n = reportDimensions.value
  if (n < s.dimensions) {
    return t('chart.edit.custom.starter.needsDimensions', { count: s.dimensions })
  }
  if (s.maxDimensions === 0 && n > 0) {
    return t('chart.edit.custom.starter.noDimensions')
  }
  if (s.maxDimensions !== undefined && n > s.maxDimensions) {
    return t('chart.edit.custom.starter.atMostDimensions', { count: s.maxDimensions })
  }
  return ''
}

function starterTooltip(s) {
  const description = t(`chart.edit.custom.starter.${s.id}.description`)
  const misfit = starterMisfit(s)
  return misfit ? `${description} ${misfit}` : description
}

function insertStarter(s) {
  const next = stringify(s.build(compose.customChartColumns(reports.value[0] || {})))
  const apply = () => {
    text.value = next
    starterText = next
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

function addReport() {
  props.chart.config.reports ??= []
  props.chart.config.reports.push(newCustomReport())
}

// A key that stays with its report, so each panel keeps its own state when a
// report above it is removed.
const reportKeys = new WeakMap()
let lastReportKey = 0
function reportKey(r) {
  const raw = toRaw(r)
  if (!reportKeys.has(raw)) reportKeys.set(raw, ++lastReportKey)
  return reportKeys.get(raw)
}
</script>
