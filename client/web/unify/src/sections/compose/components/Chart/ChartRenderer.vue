<template>
  <div class="relative h-full w-full">
    <!-- The chart outlives a refetch: it stays mounted while new data is on the
         way, so editing a setting updates the plot in place instead of tearing
         it down and building it again. The spinner is only for having nothing
         to show yet. -->
    <CChart
      v-if="renderer"
      ref="chartRef"
      :chart="renderer"
      :replace="isCustom"
      class="absolute inset-0 p-1"
      @click="handleChartClick"
      @rendered="scheduleFitLabels"
      @error="onDrawError"
    />

    <CLoadingState v-if="processing && !renderer" fill class="absolute inset-0" />

    <div v-if="error" class="absolute inset-0 p-3 text-red-500 bg-surface-0 dark:bg-surface-900">
      {{ error }}
    </div>
  </div>
</template>

<script setup>
import { computed, ref, watch, inject, onBeforeUnmount } from 'vue'
import { useI18n } from 'vue-i18n'
import { getInstanceByDom } from 'echarts/core'
import { compose } from '@planetcrust/human-js'
import { components, registerAllEchartsModules, useIsDark } from '@planetcrust/human-vue'
import { chartConstructor, isCustomChart, wrapLabel } from '../../lib/charts'
import { readColorSchemes } from '../../lib/chart-color-schemes'
import {
  customChartColumnLabelMap,
  customChartErrorText,
  customChartFields,
  orderRowsBySelectOptions,
} from '../../lib/custom-chart'
import { useModuleStore, useRecordStore } from '@planetcrust/human-vue'

const { CChart, CLoadingState } = components

const props = defineProps({
  chart: {
    type: Object,
    required: true,
  },
  reporter: {
    type: Function,
    required: true,
  },
  record: {
    type: Object,
    required: false,
    default: undefined,
  },
})

const emit = defineEmits(['updated', 'drill-down', 'rows'])

const { t } = useI18n()
const moduleStore = useModuleStore()
const recordStore = useRecordStore()
const $Settings = inject('$Settings', undefined)

const error = ref(undefined)
const processing = ref(false)
const renderer = ref(undefined)
const chartRef = ref(null)
// Per category axis: the width its labels were wrapped to, and the formatter doing it
const fittedLabels = new Map()
// The top this renderer gave a grid or a pie to clear a wrapped legend.
const fittedLegend = new Map()
// A cartesian chart's own top, with a one-line legend above it.
const LEGEND_GRID_TOP = 65

let measureContext
const valueMap = ref(new Map())
// The chart whose configured animation has already played. Held per chart, so
// opening a different one animates it in rather than inheriting the last one's
// spent animation.
const animatedFor = ref(undefined)

// A custom chart's option is the author's: echarts rebuilds it on each update
// rather than merging, and a click reads the row it landed on.
const isCustom = computed(() => isCustomChart(props.chart))

// A custom chart draws in echarts' dark theme while the shell is dark, and
// redraws when it toggles.
const isDark = useIsDark()
watch(isDark, () => {
  if (isCustom.value) updateChart()
})

// A Record field holds record IDs, so a chart grouped by one labelled its
// legend with raw IDs. Record lists resolve the same references through the
// record store, and this mirrors that: the field's labelField option names the
// field to show, falling back to the referenced module's first field, exactly
// as CFieldRecordViewer picks it.
async function resolveRecordLabels(labels, fieldObj) {
  const moduleID = fieldObj.options?.moduleID
  const namespaceID = props.chart?.namespaceID

  if (!moduleID || !namespaceID) return labels

  // Dimension values can carry a placeholder ('undefined') for records that
  // have no value for the field; only real IDs are worth a lookup.
  const recordIDs = labels.filter(v => /^\d+$/.test(String(v)))
  if (!recordIDs.length) return labels

  // The referenced module is often one the page never loaded — the chart's own
  // module is in the store, its neighbours need not be.
  const refModule =
    moduleStore.getByID(moduleID) ||
    (await moduleStore.findByID({ namespaceID, moduleID }).catch(() => undefined))

  const labelField = fieldObj.options?.labelField || refModule?.fields?.[0]?.name
  if (!labelField) return labels

  await recordStore.resolveRecordLabels({ namespaceID, moduleID, recordIDs }).catch(() => {})

  return labels.map(value => {
    const label = readRecordValue(value, labelField) ?? value
    valueMap.value.set(label, value)
    return label
  })
}

// The store keeps records in two shapes: compose.Record, whose values are an
// object, and the raw API record the label cache holds when the module was not
// loaded, whose values are [{ name, value }]. A label has to read from either.
function readRecordValue(recordID, labelField) {
  const { values } = recordStore.getByID(recordID) || {}
  if (!values) return undefined

  const value = Array.isArray(values)
    ? values.find(v => v?.name === labelField)?.value
    : values[labelField]

  // A multi-value label field resolves to its first value rather than "[object]".
  return Array.isArray(value) ? value[0] : value
}

// Bool, Select and Record dimension values read as their labels; the map keeps
// each label's raw value for drill-down.
async function dimensionLabels(values, fieldObj) {
  if (fieldObj.kind === 'Bool') {
    const { trueLabel, falseLabel } = fieldObj.options || {}
    return values.map(value => {
      const label =
        value === '1' ? trueLabel || t('general.label.yes') : falseLabel || t('general.label.no')
      valueMap.value.set(label, value)
      return label
    })
  }

  if (fieldObj.kind === 'Select') {
    return values.map(value => {
      const found = (fieldObj.options?.options || []).find(o => o.value === value)
      const text = found?.text
      const label = text || value
      valueMap.value.set(label, value)
      return label
    })
  }

  if (fieldObj.kind === 'Record') {
    return resolveRecordLabels(values, fieldObj)
  }

  return values
}

// A custom chart's rows with every dimension column labelled the way a typed
// chart labels its one dimension; a missing value reads as the translated
// "empty" label.
async function labelCustomRows(rows, report = {}) {
  const module = moduleStore.getByID(report.moduleID)
  const fields = module
    ? [...module.fields, ...(module.systemFields ? module.systemFields() : [])]
    : []
  const out = orderRowsBySelectOptions(rows, report.dimensions, fields).map(r => ({ ...r }))

  for (const [i, { field } = {}] of (report.dimensions || []).entries()) {
    const column = `dimension_${i}`
    const fieldObj = fields.find(({ name }) => name === field)
    // A false Bool is stored empty; it reads as the field's false label, as on
    // a typed chart, rather than as a missing value.
    const missing = v => fieldObj?.kind !== 'Bool' && (v === undefined || v === null || v === '')

    const present = out.filter(r => !missing(r[column]))
    const labels = fieldObj
      ? await dimensionLabels(
          present.map(r => r[column]),
          fieldObj,
        )
      : present.map(r => r[column])

    present.forEach((r, j) => (r[column] = labels[j]))
    out.forEach(r => {
      if (missing(r[column])) r[column] = t('chart.undefined')
    })
  }

  return out
}

// The rows a custom chart last fetched, kept while the chart object and what
// its reports ask for stay the same, so editing only the option redraws
// without asking the server again.
let customRows

async function customChartOptions(chart) {
  await registerAllEchartsModules()

  const reports = chart.config.reports || []
  const key = JSON.stringify(reports.map(r => chart.formatReporterParams(r)))

  if (customRows?.chart !== props.chart || customRows.key !== key) {
    const rows = await chart.fetchReports({ reporter: props.reporter })
    customRows = { chart: props.chart, key, rows }
  }

  const { rows } = customRows
  const labelled = await Promise.all(rows.map((rr, i) => labelCustomRows(rr, reports[i])))
  emit('rows', labelled)

  return chart.makeOptions({
    rows: labelled,
    columnLabels: reports.map(r =>
      customChartColumnLabelMap(t, r, customChartFields(t, moduleStore.getByID(r.moduleID))),
    ),
    hoverLabels: reports.map(r =>
      customChartColumnLabelMap(t, r, customChartFields(t, moduleStore.getByID(r.moduleID)), {
        plain: true,
      }),
    ),
    themeVariables: getThemeVariables(),
    customColorSchemes: readColorSchemes($Settings),
    darkMode: isDark.value,
  })
}

async function updateChart() {
  error.value = undefined

  const [report = {}] = props.chart.config.reports

  if (!report.moduleID) {
    renderer.value = undefined
    return
  }

  processing.value = true

  const chart = chartConstructor(props.chart)

  try {
    if (chart instanceof compose.CustomChart) {
      const [problem] = compose.validateCustomChart(chart.config)
      if (problem) throw new Error(customChartErrorText(t, problem))
    }

    chart.isValid()

    const options =
      chart instanceof compose.CustomChart
        ? await customChartOptions(chart)
        : await typedChartOptions(chart, report)

    // The configured animation belongs to the chart arriving, not to every
    // refetch after it: an editor that replays the grow-in on each keystroke,
    // or a block that replays it per live filter, reads as the chart reloading
    // rather than updating. Later renders hand echarts the new data and let it
    // transition between states.
    const chartKey = props.chart?.chartID ?? null
    if (animatedFor.value === chartKey) {
      options.animation = false
    }

    renderer.value = options
    animatedFor.value = chartKey
  } catch (e) {
    let msg = e instanceof Error ? e.message : String(e)

    if (msg && msg.startsWith('notification.')) {
      msg = t(msg)
    }

    error.value = msg || t('notification.chart.loadFailed')
    processing.value = false
    return
  }

  setTimeout(() => {
    processing.value = false
    emit('updated')
  }, 300)
}

async function typedChartOptions(chart, report) {
  const data = await chart.fetchReports({ reporter: props.reporter })

  const module = moduleStore.getByID(report.moduleID)

  if (module) {
    const fields = [...module.fields, ...(module.systemFields ? module.systemFields() : [])]

    if (data.labels && Array.isArray(data.labels)) {
      const [dimension = {}] = report.dimensions
      let { field } = dimension

      const fieldObj = fields.find(({ name }) => name === field)

      if (fieldObj) {
        data.labels = await dimensionLabels(data.labels, fieldObj)
      }
    }

    // Map dataset labels to field labels
    data.datasets = (data.datasets || []).map(dataset => {
      if (!dataset) dataset = {}
      const { label } = dataset

      if (label === 'count') {
        dataset.label = t('chart.general.label.count')
      } else {
        const matchedField = fields.find(({ name }) => name === label)
        dataset.label = matchedField?.label || label
      }

      return dataset
    })

    // Replace 'undefined' labels
    if (data.labels) {
      data.labels = data.labels.map(l => (l === 'undefined' ? t('chart.undefined') : l))
    }
  }

  // Add theme variables for chart styling
  data.themeVariables = getThemeVariables()

  // The built-in palettes are compiled in; the ones an admin defines live in
  // settings, and a chart naming one resolves to no palette without them.
  data.customColorSchemes = readColorSchemes($Settings)

  return chart.makeOptions(data)
}

// An option echarts throws on while drawing shows echarts' message where the
// chart would be.
function onDrawError(e) {
  const message = e instanceof Error ? e.message : String(e)
  error.value = t('chart.notification.drawFailed', { error: message })
  processing.value = false
}

function handleChartClick(e) {
  if (isCustom.value) {
    emit('drill-down', customDrillDown(e))
    return
  }

  const trueName = valueMap.value.get(e.name) ?? e.name
  emit('drill-down', { ...e, trueName })
}

// A click on a custom chart drills into report 0's first dimension, by the row
// it landed on when the series reads one, else by the item's name. `dimension`
// is the expression to filter by ('' for a report without dimensions).
function customDrillDown(e) {
  const row =
    e.data && typeof e.data === 'object' && !Array.isArray(e.data) && 'dimension_0' in e.data
      ? e.data
      : undefined
  const name = row ? row.dimension_0 : e.name
  const [dimension] = props.chart.config?.reports?.[0]?.dimensions || []

  return {
    ...e,
    name,
    trueName: valueMap.value.get(name) ?? name,
    dimension: dimension?.field ? compose.chartUtil.dimensionFunctions.convert(dimension) : '',
  }
}

// echarts can report a render from inside its own setOption (a rebuild with
// notMerge flushes there), where a second setOption is refused; the fit waits
// for that one to finish.
function scheduleFitLabels() {
  queueMicrotask(fitLabels)
}

// Labels that no longer fit where echarts put them. A category label wraps
// between words: on a horizontal axis to the width of its band, on a vertical
// one to a third of the chart, and hideOverlap only drops what still collides;
// rotated labels keep their own layout. A radar shrinks until the names beside
// it fit on the canvas.
function fitLabels() {
  const el = chartRef.value?.$el
  const instance = el && getInstanceByDom(el)
  // A fresh instance swapped in after a failed draw holds no option yet.
  if (!instance || instance.isDisposed() || !instance.getModel()) return

  const patch = { ...fitCategoryAxes(instance), ...fitRadars(instance), ...fitLegend(instance) }
  if (Object.keys(patch).length) instance.setOption(patch)
}

// Room for a legend that wraps onto more lines: a legend kept at the top, not
// scrolling, pushes the plot and the pie down by the lines it adds. A chart
// with offsets of its own, and a custom chart, keeps its layout.
function fitLegend(instance) {
  if (isCustom.value) return {}

  let extra = 0
  instance.getModel().eachComponent('legend', legendModel => {
    const view = instance.getViewOfComponentModel(legendModel)
    if (
      !view ||
      !legendModel.get('show') ||
      legendModel.get('type') !== 'plain' ||
      legendModel.get('orient') !== 'horizontal' ||
      legendModel.get('top') !== undefined ||
      legendModel.get('bottom') !== undefined
    ) {
      return
    }
    const line = Math.max(
      legendModel.get('itemHeight'),
      +legendModel.get(['textStyle', 'fontSize']) || 12,
    )
    const height = view.group.getBoundingRect().height
    if (height > line * 1.8) extra = Math.max(extra, Math.ceil(height - line))
  })

  const patch = {}
  for (const [mainType, base] of [
    ['grid', LEGEND_GRID_TOP],
    ['series', 0],
  ]) {
    const parts = []
    let changed = false
    instance.getModel().eachComponent(mainType, (model, i) => {
      const part = {}
      const key = `${mainType}${i}`
      const top = model.get('top')
      const mine = fittedLegend.get(key)
      const fits = mainType === 'grid' || model.subType === 'pie'
      // Only a top this fit set, or the default one, is moved.
      if (fits && (top === mine || top === base || (base === 0 && top === undefined))) {
        const next = base + extra
        if (top !== next && (extra || mine !== undefined)) {
          part.top = next
          fittedLegend.set(key, next)
          changed = true
        }
      }
      parts.push(part)
    })
    if (changed) patch[mainType] = parts
  }

  return patch
}

function fitCategoryAxes(instance) {
  const patch = {}

  for (const mainType of ['xAxis', 'yAxis']) {
    const axes = []
    let changed = false

    instance.getModel().eachComponent(mainType, (axisModel, i) => {
      const axisPatch = {}
      // A formatter template the option wrote itself is the author's to keep.
      const authored = typeof axisModel.get(['axisLabel', 'formatter']) === 'string'
      if (
        axisModel.axis.type === 'category' &&
        !authored &&
        !+axisModel.get(['axisLabel', 'rotate'])
      ) {
        const width =
          mainType === 'xAxis'
            ? Math.floor(axisModel.axis.getBandWidth()) - 8
            : Math.floor(instance.getWidth() / 3)
        const fit = fittedLabels.get(`${mainType}${i}`)

        if (fit?.width !== width || fit.formatter !== axisModel.get(['axisLabel', 'formatter'])) {
          const font = axisModel.getModel('axisLabel').getFont()
          const formatter = value => wrapLabel(value, width, text => measureText(text, font))
          fittedLabels.set(`${mainType}${i}`, { width, formatter })
          axisPatch.axisLabel = { formatter }
          changed = true
        }
      }
      axes.push(axisPatch)
    })

    if (changed) patch[mainType] = axes
  }

  return patch
}

function fitRadars(instance) {
  const radars = []
  let changed = false

  instance.getModel().eachComponent('radar', radarModel => {
    const { cx, startAngle } = radarModel.coordinateSystem
    const names = radarModel.get('indicator').map(({ name }) => String(name))
    const font = radarModel.getModel('axisName').getFont()
    const gap = radarModel.get('axisNameGap') + 4
    const width = instance.getWidth()

    // echarts' own radius, half of half the shorter side, as the ceiling
    let radius = Math.min(width, instance.getHeight()) / 4
    names.forEach((name, i) => {
      const cos = Math.cos(startAngle + (i * Math.PI * 2) / names.length)
      if (Math.abs(cos) < 0.1) return
      const room = cos > 0 ? width - cx : cx
      radius = Math.min(radius, (room - measureText(name, font)) / Math.abs(cos) - gap)
    })
    radius = Math.max(Math.floor(radius), 20)

    const radarPatch = {}
    if (radius !== radarModel.get('radius')) {
      radarPatch.radius = radius
      changed = true
    }
    radars.push(radarPatch)
  })

  return changed ? { radar: radars } : {}
}

function measureText(text, font) {
  measureContext ??= document.createElement('canvas').getContext('2d')
  measureContext.font = font
  return measureContext.measureText(text).width
}

function getThemeVariables() {
  const getCssVariable = variableName => {
    return getComputedStyle(document.documentElement).getPropertyValue(variableName).trim()
  }

  return {
    white: getCssVariable('--p-content-background') || '#ffffff',
    black: getCssVariable('--p-text-color') || '#333333',
    primary: getCssVariable('--p-primary-color') || '#3B82F6',
    secondary: getCssVariable('--p-text-muted-color') || '#6B7280',
    success: getCssVariable('--p-green-500') || '#22C55E',
    warning: getCssVariable('--p-yellow-500') || '#F59E0B',
    danger: getCssVariable('--p-red-500') || '#EF4444',
    light: getCssVariable('--p-content-border-color') || '#E5E7EB',
    'extra-light': getCssVariable('--p-content-hover-background') || '#F3F4F6',
    dark: getCssVariable('--p-text-color') || '#374151',
    'font-regular': getComputedStyle(document.body).fontFamily || 'sans-serif',
  }
}

function setDefaultValues() {
  customRows = undefined
  processing.value = false
  renderer.value = undefined
  valueMap.value.clear()
  animatedFor.value = undefined
}

// Watch chart itself for changes (immediate to trigger first render)
watch(
  () => props.chart,
  () => {
    updateChart()
  },
  { immediate: true, deep: true },
)

// Watch for record changes to re-render (not immediate — chart watcher handles mount)
watch(
  () => props.record?.recordID,
  () => {
    customRows = undefined
    updateChart()
  },
)

onBeforeUnmount(() => {
  setDefaultValues()
})

defineExpose({
  updateChart,
})
</script>
