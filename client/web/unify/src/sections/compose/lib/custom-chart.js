import { compose } from '@planetcrust/human-js'

/**
 * What a starter reads off report 0's columns: its dimension columns, and the
 * value columns — every metric alias, or `count` when there is none.
 * @param {Array<string>} columns
 */
export function columnRoles(columns = []) {
  const dimensions = columns.filter(c => c.startsWith('dimension_'))
  const metrics = columns.filter(c => !c.startsWith('dimension_') && c !== 'count')
  const values = metrics.length ? metrics : ['count']

  return { dimensions, values }
}

// A series per value of the second dimension, along the first, from the
// `series` shaper: the author never types a value the rows hold.
const splitSeries = ([index, split], value, template) => ({
  $report: 0,
  as: 'series',
  index,
  split,
  value,
  template,
})

/** The families the template picker groups starters under, in its order. */
export const customChartStarterFamilies = ['compare', 'trend', 'part', 'relation', 'single']

/**
 * A page of the ECharts option reference: `anchor` is its path there, such as
 * "series-bar" or "series-bar.stack".
 * @param {string} anchor
 */
export function echartsOptionDocs(anchor = '') {
  return `https://echarts.apache.org/en/option.html${anchor ? `#${anchor}` : ''}`
}

/**
 * The starter options a custom chart can begin from, each written against the
 * columns of report 0. `dimensions` is how many dimensions a starter needs to
 * draw anything meaningful, and `maxDimensions` how many it can show before
 * rows start drawing over each other. `family` groups it in the picker, and
 * `docs` is its page of the ECharts option reference.
 */
export const customChartStarters = [
  {
    id: 'barLine',
    family: 'compare',
    docs: 'series-bar',
    icon: 'pi pi-chart-bar',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value' },
        series: values.map((v, i) => ({
          type: i === 0 ? 'bar' : 'line',
          name: v,
          encode: { x: dimensions[0], y: v },
        })),
      }
    },
  },
  {
    id: 'stackedBar',
    family: 'compare',
    docs: 'series-bar.stack',
    icon: 'pi pi-server',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value' },
        series: splitSeries(dimensions, values[0], { type: 'bar', stack: 'total' }),
      }
    },
  },
  {
    id: 'groupedBar',
    family: 'compare',
    docs: 'series-bar',
    icon: 'pi pi-pause',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'value' },
        series: splitSeries(dimensions, values[0], { type: 'bar' }),
      }
    },
  },
  {
    id: 'horizontalBar',
    family: 'compare',
    docs: 'series-bar',
    icon: 'pi pi-align-left',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        // Sorted ascending, so the largest bar is drawn at the top.
        dataset: [
          {
            id: 'sorted',
            fromDatasetIndex: 0,
            transform: { type: 'sort', config: { dimension: values[0], order: 'asc' } },
          },
        ],
        grid: { top: 10, bottom: 10, left: 16, right: 80, containLabel: true },
        // The bars carry their values, so the value axis shows none.
        xAxis: { type: 'value', axisLabel: { show: false }, splitLine: { show: false } },
        yAxis: { type: 'category' },
        series: [
          {
            type: 'bar',
            name: values[0],
            datasetId: 'sorted',
            encode: { y: dimensions[0], x: values[0] },
            label: { show: true, position: 'right' },
          },
        ],
      }
    },
  },
  {
    id: 'stackedArea',
    family: 'trend',
    docs: 'series-line.areaStyle',
    icon: 'pi pi-chart-line',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category', boundaryGap: false },
        yAxis: { type: 'value' },
        series: splitSeries(dimensions, values[0], {
          type: 'line',
          stack: 'total',
          areaStyle: {},
          emphasis: { focus: 'series' },
        }),
      }
    },
  },
  {
    id: 'dualAxis',
    family: 'compare',
    docs: 'yAxis',
    icon: 'pi pi-wave-pulse',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [bar, line = values[0] === 'count' ? undefined : 'count'] = values
      return {
        tooltip: { trigger: 'axis' },
        legend: {},
        xAxis: { type: 'category' },
        yAxis: [{ type: 'value', name: bar }, ...(line ? [{ type: 'value', name: line }] : [])],
        series: [
          { type: 'bar', name: bar, encode: { x: dimensions[0], y: bar } },
          ...(line
            ? [{ type: 'line', name: line, yAxisIndex: 1, encode: { x: dimensions[0], y: line } }]
            : []),
        ],
      }
    },
  },
  {
    id: 'scatter',
    family: 'relation',
    docs: 'series-scatter',
    icon: 'pi pi-chart-scatter',
    dimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [x, y = values[0] === 'count' ? values[0] : 'count'] = values
      return {
        tooltip: {},
        xAxis: { type: 'value', name: x, scale: true },
        yAxis: { type: 'value', name: y, scale: true },
        series: [
          {
            type: 'scatter',
            encode: { x, y, tooltip: [...dimensions, x, y] },
          },
        ],
      }
    },
  },
  {
    id: 'pie',
    family: 'part',
    docs: 'series-pie',
    icon: 'pi pi-chart-pie',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'item' },
        legend: {},
        series: [
          {
            type: 'pie',
            radius: ['35%', '60%'],
            encode: { itemName: dimensions[0], value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'heatmap',
    family: 'relation',
    docs: 'series-heatmap',
    icon: 'pi pi-th-large',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        xAxis: { type: 'category' },
        yAxis: { type: 'category' },
        // No min or max: the chart takes the range of the values it colours.
        visualMap: {
          calculable: true,
          orient: 'vertical',
          right: 0,
          top: 'middle',
        },
        grid: { right: 120, bottom: 40 },
        series: [
          {
            // A heatmap reads x, y and value by position, not through encode.
            type: 'heatmap',
            label: { show: true },
            data: {
              $report: 0,
              as: 'rows',
              columns: [dimensions[1] || dimensions[0], dimensions[0], values[0]],
            },
          },
        ],
      }
    },
  },
  {
    id: 'funnel',
    family: 'part',
    docs: 'series-funnel',
    icon: 'pi pi-filter',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: { trigger: 'item' },
        legend: {},
        series: [
          {
            // Unsorted: stages keep the order the rows come in.
            type: 'funnel',
            sort: 'none',
            gap: 2,
            minSize: '18%',
            // Outlined, so a label reads on a pale stage as well as a dark one.
            label: {
              position: 'inside',
              formatter: `{b}: {@${values[0]}}`,
              color: '#fff',
              textBorderColor: 'rgba(0, 0, 0, 0.55)',
              textBorderWidth: 2,
            },
            encode: { itemName: dimensions[0], value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'radar',
    family: 'compare',
    docs: 'series-radar',
    icon: 'pi pi-bullseye',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const axes = values.includes('count') ? values : [...values, 'count']
      return {
        tooltip: {},
        legend: { bottom: 0 },
        radar: { radius: '62%', indicator: axes.map(name => ({ name })) },
        series: [
          {
            type: 'radar',
            areaStyle: { opacity: 0.1 },
            data: { $report: 0, as: 'items', name: dimensions[0], value: axes },
          },
        ],
      }
    },
  },
  {
    id: 'sunburst',
    family: 'part',
    docs: 'series-sunburst',
    icon: 'pi pi-sun',
    dimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        series: [
          {
            type: 'sunburst',
            radius: [0, '90%'],
            label: { rotate: 'radial', minAngle: 12 },
            data: { $report: 0, as: 'tree', levels: dimensions, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'calendar',
    family: 'trend',
    docs: 'calendar',
    icon: 'pi pi-calendar',
    dimensions: 1,
    maxDimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        // No range: the chart takes the span of the dates it draws.
        visualMap: { calculable: true, orient: 'horizontal', left: 'center', bottom: 0 },
        calendar: { cellSize: ['auto', 16], top: 30, left: 50, right: 20 },
        series: [
          {
            // A calendar heatmap reads the date and the value by position.
            type: 'heatmap',
            coordinateSystem: 'calendar',
            data: { $report: 0, as: 'rows', columns: [dimensions[0], values[0]] },
          },
        ],
      }
    },
  },
  {
    id: 'sankey',
    family: 'relation',
    docs: 'series-sankey',
    icon: 'pi pi-share-alt',
    dimensions: 2,
    maxDimensions: 2,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      const [source, target = source] = dimensions
      return {
        tooltip: {},
        series: [
          {
            type: 'sankey',
            data: { $report: 0, as: 'nodes', columns: [source, target] },
            links: { $report: 0, as: 'links', source, target, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'treemap',
    family: 'part',
    docs: 'series-treemap',
    icon: 'pi pi-objects-column',
    dimensions: 1,
    build: columns => {
      const { dimensions, values } = columnRoles(columns)
      return {
        tooltip: {},
        series: [
          {
            type: 'treemap',
            data: { $report: 0, as: 'tree', levels: dimensions, value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'gauge',
    family: 'single',
    docs: 'series-gauge',
    icon: 'pi pi-gauge',
    dimensions: 0,
    maxDimensions: 0,
    build: columns => {
      const { values } = columnRoles(columns)
      return {
        series: [
          {
            // No max: the chart rounds one up from the value.
            type: 'gauge',
            startAngle: 210,
            endAngle: -30,
            progress: { show: true, width: 16, roundCap: true },
            axisLine: { lineStyle: { width: 16 } },
            pointer: { show: false },
            axisTick: { show: false },
            splitLine: { show: false },
            axisLabel: { show: false },
            title: { show: false },
            detail: { offsetCenter: [0, 0], fontSize: 28 },
            // A gauge reads its first column as the value, whatever encode says.
            data: { $report: 0, as: 'rows', columns: [values[0]] },
          },
        ],
      }
    },
  },
]

/**
 * Why a starter does not fit report 1's dimension count, or '' when it does;
 * `short` gives the one-line form a template tile carries.
 * @param {(key: string, params?: object) => string} t
 * @param {object} starter
 * @param {number} count
 */
export function starterMisfit(t, starter, count, short = false) {
  const key = (long, brief) => `chart.edit.custom.starter.${short ? `fit.${brief}` : long}`
  if (count < starter.dimensions) {
    return t(key('needsDimensions', 'needs'), { count: starter.dimensions })
  }
  if (starter.maxDimensions === 0 && count > 0) {
    return t(key('noDimensions', 'none'))
  }
  if (starter.maxDimensions !== undefined && count > starter.maxDimensions) {
    return t(key('atMostDimensions', 'atMost'), { count: starter.maxDimensions })
  }
  return ''
}

/**
 * Every column a report's rows carry, each with what it holds in words: a
 * dimension's field (and its bucket), the record count, a metric's function and
 * field. `fields` are the module's, system fields included.
 * @param {(key: string, params?: object) => string} t
 * @param {object} report
 * @param {Array<{ name: string, label?: string }>} fields
 * @returns {Array<{ column: string, label: string }>}
 */
export function customChartColumnLabels(t, report = {}, fields = []) {
  const fieldLabel = name => {
    const f = fields.find(f => f.name === name)
    return f?.label || name
  }
  const bucket = modifier => {
    const fn = compose.chartUtil.dimensionFunctions.find(d => d.value === modifier)
    return fn && fn.value !== compose.chartUtil.dimensionFunctions[0]?.value
      ? t(`chart.edit.dimension.function.${fn.text}`)
      : ''
  }
  const aggregate = value => {
    const fn = compose.chartUtil.aggregateFunctions.find(a => a.value === value)
    return fn ? t(`chart.edit.metric.function.${fn.text}`) : value
  }

  const dimensions = (report.dimensions || []).filter(d => d?.field)
  const metrics = (report.metrics || []).filter(m => m?.field && m.field !== 'count')

  return compose.customChartColumns(report).map(column => {
    const d = /^dimension_(\d+)$/.exec(column)
    if (d) {
      const dim = dimensions[Number(d[1])]
      if (!dim) return { column, label: t('chart.edit.custom.columns.everything') }
      const by = bucket(dim.modifier)
      return {
        column,
        label: by
          ? t('chart.edit.custom.columns.bucketed', { field: fieldLabel(dim.field), bucket: by })
          : fieldLabel(dim.field),
      }
    }
    if (column === 'count') return { column, label: t('chart.edit.custom.columns.count') }

    const m = metrics.find(m => compose.customChartColumns({ metrics: [m] }).at(-1) === column)
    return {
      column,
      label: m
        ? t('chart.edit.custom.columns.metric', {
            function: aggregate(m.aggregate),
            field: fieldLabel(m.field),
          })
        : column,
    }
  })
}

// The field kinds a default dimension is taken from, best first, each with the
// bucket it groups by.
const defaultDimensionKinds = [
  ['Select', '(no grouping / buckets)'],
  ['Bool', '(no grouping / buckets)'],
  ['DateTime', 'MONTH'],
  ['String', '(no grouping / buckets)'],
  ['Record', '(no grouping / buckets)'],
]

/**
 * Whether a report is still as `newCustomReport` made it: no dimensions and
 * only the count metric. Only such a report takes defaults from its module.
 * @param {object} report
 */
export function isUntouchedReport(report = {}) {
  const metrics = report.metrics || []
  return !(report.dimensions || []).length && metrics.length === 1 && metrics[0]?.field === 'count'
}

/**
 * A first dimension and metric for a report over a module's fields: the first
 * Select field, else Bool, a date by month, text or record; and the total of
 * the first Number field, else the count. A rich-text, multi-line or multi-value
 * field is never a dimension.
 * @param {Array<{ name: string, kind: string, isMulti?: boolean, options?: object }>} fields
 */
export function defaultReportFields(fields = []) {
  const groupable = fields.filter(
    ({ options = {}, isMulti }) => !isMulti && !options.useRichTextEditor && !options.multiLine,
  )

  let dimension
  for (const [kind, modifier] of defaultDimensionKinds) {
    const f = groupable.find(f => f.kind === kind)
    if (f) {
      dimension = { field: f.name, modifier }
      break
    }
  }

  const number = fields.find(f => f.kind === 'Number' && !f.isMulti)
  const metric = number ? { field: number.name, aggregate: 'SUM' } : { field: 'count' }

  return { dimensions: dimension ? [dimension] : [], metrics: [metric] }
}

/**
 * The report a new custom chart starts with: no module yet, one count metric
 * and no dimensions.
 */
export function newCustomReport() {
  return { moduleID: undefined, filter: '', dimensions: [], metrics: [{ field: 'count' }] }
}

/**
 * A new custom chart's config: one report and the bar starter over it.
 */
export function newCustomConfig() {
  const report = newCustomReport()
  const starter = customChartStarters.find(({ id }) => id === 'barLine')

  return {
    reports: [report],
    custom: { option: starter.build(compose.customChartColumns(report)) },
  }
}

/**
 * A report's raw rows with every Select dimension in the order its field lists
 * the options, a value the field does not offer after them. Each other
 * dimension keeps the order its values first appear in, so rows the reporter
 * grouped stay grouped. Rows are not copied; the list is.
 * @param {Array<object>} rows
 * @param {Array<{ field?: string }>} dimensions
 * @param {Array<{ name: string, kind: string, options?: object }>} fields
 */
export function orderRowsBySelectOptions(rows = [], dimensions = [], fields = []) {
  const ranks = dimensions.map(({ field } = {}, i) => {
    const column = `dimension_${i}`
    const fieldObj = fields.find(({ name }) => name === field)
    const options = fieldObj?.kind === 'Select' ? fieldObj.options?.options || [] : []
    const order = new Map()

    options.forEach((o, j) => order.set(String(typeof o === 'object' ? o?.value : o), j))
    for (const r of rows) {
      const v = String(r[column] ?? '')
      if (!order.has(v)) order.set(v, order.size)
    }

    return r => order.get(String(r[column] ?? ''))
  })

  if (!dimensions.some(({ field } = {}) => fields.find(f => f.name === field)?.kind === 'Select')) {
    return rows
  }

  return rows
    .map((r, i) => ({ r, i, key: ranks.map(rank => rank(r)) }))
    .sort((a, b) => {
      for (let k = 0; k < a.key.length; k++) {
        if (a.key[k] !== b.key[k]) return a.key[k] - b.key[k]
      }
      return a.i - b.i
    })
    .map(({ r }) => r)
}

/**
 * A validator error as the author reads it.
 * @param {(key: string, params?: object) => string} t
 * @param {{ code: string, path: string, message: string, params?: object }} error
 */
export function customChartErrorText(t, { code, path, message, params = {} }) {
  const key = `chart.edit.custom.error.${code}`
  const text = t(key, { ...params, path })
  return text === key ? message : text
}

/**
 * Parses the option editor's text. An error carries the parser's message.
 * @param {string} text
 * @returns {{ option?: unknown, error?: string }}
 */
export function parseCustomOption(text) {
  try {
    return { option: JSON.parse(text) }
  } catch (e) {
    return { error: e instanceof Error ? e.message : String(e) }
  }
}

/**
 * Everything that keeps a custom chart from saving: an option that does not
 * parse, a report missing what the reporter needs, and every validator error.
 * Same shape as the validator's errors; while the text does not parse the
 * option's own checks wait, since they would describe the last version that did.
 * @param {object} config
 * @param {string} [jsonError] What the parser said about the editor's text
 */
export function customChartIssues(config = {}, jsonError) {
  const issues = []

  ;(config.reports || []).forEach((r = {}, i) => {
    const report = i + 1

    if (!r.moduleID) {
      issues.push({ code: 'missing_module', path: `reports.${i}.moduleID`, params: { report } })
    }

    ;(r.dimensions || []).forEach((d, j) => {
      if (!d?.field) {
        issues.push({
          code: 'missing_dimension_field',
          path: `reports.${i}.dimensions.${j}.field`,
          params: { report, dimension: j + 1 },
        })
      }
    })
    ;(r.metrics || []).forEach((m, j) => {
      if (!m?.field) {
        issues.push({
          code: 'missing_metric_field',
          path: `reports.${i}.metrics.${j}.field`,
          params: { report, metric: j + 1 },
        })
      } else if (m.field !== 'count' && !m.aggregate) {
        issues.push({
          code: 'missing_metric_aggregate',
          path: `reports.${i}.metrics.${j}.aggregate`,
          params: { report, metric: j + 1 },
        })
      }
    })
  })

  if (jsonError) {
    issues.push({ code: 'invalid_json', path: '', params: { error: jsonError } })
    return issues.map(withMessage)
  }

  return [...issues.map(withMessage), ...compose.validateCustomChart(config)]
}

function withMessage(issue) {
  return { message: issue.code, ...issue }
}
