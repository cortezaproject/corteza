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

/**
 * The starter options a custom chart can begin from, each written against the
 * columns of report 0. `dimensions` is how many dimensions a starter needs to
 * draw anything meaningful, and `maxDimensions` how many it can show before
 * rows start drawing over each other.
 */
export const customChartStarters = [
  {
    id: 'barLine',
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
    id: 'pie',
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
            radius: ['40%', '70%'],
            encode: { itemName: dimensions[0], value: values[0] },
          },
        ],
      }
    },
  },
  {
    id: 'heatmap',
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
    id: 'sankey',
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
            detail: { formatter: '{value}', offsetCenter: [0, 0], fontSize: 28 },
            // A gauge reads its first column as the value, whatever encode says.
            data: { $report: 0, as: 'rows', columns: [values[0]] },
          },
        ],
      }
    },
  },
]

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
