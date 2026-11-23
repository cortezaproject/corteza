import * as _ from 'lodash-es'
import { getColorschemeColors } from '../../../shared'
import { BaseChart, PartialChart } from './base'
import {
  ChartConfig,
  Dimension,
  Metric,
  Report,
  chartFontSize,
  dimensionFunctions,
  makeAlias,
} from './util'

/**
 * A problem the custom chart validator found. `path` is the dot-joined location
 * in the option (or in `reports` for an alias), numeric for array indices; the
 * root is "". `params` carries what a translated message needs.
 */
export interface CustomChartError {
  code: string
  path: string
  message: string
  params?: { [_: string]: any }
}

export type CustomChartConfig = NonNullable<ChartConfig['custom']>

export type CustomRow = { [_: string]: any }

/** The largest option, serialized, a custom chart may store. */
export const customOptionMaxBytes = 64 * 1024

export const customShaperKinds = [
  'rows',
  'nodes',
  'links',
  'tree',
  'pivot',
  'series',
  'items',
  'boxplot',
  'values',
  'frames',
  'fraction',
]

/** The keys each shape reads, besides `$report` and `as`. */
export const customShaperParams: { [kind: string]: Array<string> } = {
  rows: ['columns'],
  nodes: ['columns'],
  links: ['source', 'target', 'value'],
  tree: ['levels', 'value'],
  pivot: ['index', 'split', 'value'],
  series: ['index', 'split', 'value', 'template'],
  items: ['name', 'value'],
  boxplot: ['group', 'value'],
  values: ['column'],
  frames: ['index', 'split', 'value', 'cumulative'],
  fraction: ['value', 'max'],
}

const aliasPattern = /^[A-Za-z_][A-Za-z0-9_]*$/

const isPlainObject = (v: unknown): v is { [_: string]: any } =>
  !!v && typeof v === 'object' && !Array.isArray(v)

const isBlank = (v: unknown) => v === undefined || v === null || v === ''

const joinPath = (base: string, key: string | number) => (base ? `${base}.${key}` : `${key}`)

const metricHasColumn = (m: Partial<Metric>) => !!m.field && m.field !== 'count'

/**
 * The columns every row of a report carries, in order: one `dimension_<i>` per
 * dimension (`dimension_0` even with none, holding "*"), then `count`, then each
 * other metric under its alias.
 */
export function customChartColumns(report: Report = {}): Array<string> {
  const dimensions = report.dimensions || []
  const columns: Array<string> = []

  for (let i = 0; i < Math.max(dimensions.length, 1); i++) {
    columns.push(`dimension_${i}`)
  }

  columns.push('count')

  for (const m of report.metrics || []) {
    if (metricHasColumn(m)) columns.push(makeAlias(m))
  }

  return columns
}

/**
 * Checks a custom chart's reports and option against the columns the reports
 * expose. The same rules, codes and paths as the server's validator; the shared
 * fixture server/compose/agentic/testdata/custom_chart_cases.json holds both to it.
 */
export function validateCustomChart(config: ChartConfig = {}): Array<CustomChartError> {
  const errors: Array<CustomChartError> = []
  const reports = config.reports || []
  const columns = reports.map(customChartColumns)

  reports.forEach((r, i) => {
    ;(r?.metrics || []).forEach((m, j) => {
      if (!isBlank(m.alias) && !aliasPattern.test(String(m.alias))) {
        errors.push({
          code: 'invalid_alias',
          path: `reports.${i}.metrics.${j}.alias`,
          message: `Alias "${m.alias}" may hold only letters, digits and underscores, and may not start with a digit.`,
          params: { alias: m.alias, report: i, metric: j },
        })
      }
    })
  })

  const option = config.custom?.option

  if (!isPlainObject(option)) {
    errors.push({
      code: 'option_not_object',
      path: '',
      message: 'The chart option must be a JSON object.',
    })
    return errors
  }

  const size = new TextEncoder().encode(JSON.stringify(option)).length
  if (size > customOptionMaxBytes) {
    errors.push({
      code: 'option_too_large',
      path: '',
      message: `The chart option is ${size} bytes; at most ${customOptionMaxBytes} are allowed.`,
      params: { size, max: customOptionMaxBytes },
    })
    return errors
  }

  const unknownColumn = (path: string, column: unknown, report: number) => {
    const available = columns[report] || []
    errors.push({
      code: 'unknown_column',
      path,
      message: `"${column}" is not a column of report ${report}. Its columns are: ${available.join(', ')}.`,
      params: { column: String(column), report, columns: available.join(', ') },
    })
  }

  const checkColumn = (path: string, column: unknown, report: number) => {
    if (typeof column !== 'string' || !(columns[report] || []).includes(column)) {
      unknownColumn(path, column, report)
    }
  }

  // Series and the datasets they read
  const userDatasets = Array.isArray(option.dataset)
    ? option.dataset.length
    : isPlainObject(option.dataset)
      ? 1
      : 0
  const datasetCount = reports.length + userDatasets

  const { series } = option
  const seriesList: Array<[string, unknown]> = Array.isArray(series)
    ? series.map((s, k) => [`series.${k}`, s])
    : isPlainObject(series) && Object.keys(series).length
      ? [['series', series]]
      : []

  if (!seriesList.length) {
    errors.push({
      code: 'missing_series',
      path: 'series',
      message: 'The chart option needs at least one series.',
    })
  }

  // Map data is not shipped: a geo component, a map series or a series drawn
  // on geo coordinates has nothing to draw on.
  const unsupportedMap = (path: string) =>
    errors.push({
      code: 'unsupported_map',
      path,
      message:
        'Maps are not available: no map data is installed, so geo components, map series and geo coordinates cannot be drawn.',
    })

  if (option.geo !== undefined) unsupportedMap('geo')

  for (const [path, s] of seriesList) {
    if (!isPlainObject(s)) continue

    if (s.type === 'map') unsupportedMap(path)
    if (s.coordinateSystem === 'geo') unsupportedMap(`${path}.coordinateSystem`)

    const index = s.datasetIndex ?? 0
    if (!Number.isInteger(index) || index < 0 || index >= datasetCount) {
      errors.push({
        code: 'report_out_of_range',
        path: `${path}.datasetIndex`,
        message: `Dataset ${index} does not exist: the chart has ${reports.length} report(s) and ${userDatasets} dataset(s) of its own.`,
        params: { index: String(index), reports: reports.length },
      })
      continue
    }

    // A series reading a dataset of the option's own, or carrying its own data,
    // names columns this validator cannot know.
    if (index >= reports.length || !isBlank(s.datasetId) || s.data !== undefined) continue
    if (!isPlainObject(s.encode)) continue

    for (const [key, value] of Object.entries(s.encode)) {
      const encodePath = `${path}.encode.${key}`
      if (typeof value === 'string') {
        checkColumn(encodePath, value, index)
      } else if (Array.isArray(value)) {
        value.forEach((v, i) => {
          if (typeof v === 'string') checkColumn(`${encodePath}.${i}`, v, index)
        })
      }
    }
  }

  // Shapers, wherever they sit in the option
  const checkShaper = (path: string, shaper: { [_: string]: any }) => {
    const report = shaper.$report
    if (!Number.isInteger(report) || report < 0 || report >= reports.length) {
      errors.push({
        code: 'report_out_of_range',
        path: `${path}.$report`,
        message: `Report ${report} does not exist: the chart has ${reports.length} report(s).`,
        params: { index: String(report), reports: reports.length },
      })
      return
    }

    if (!customShaperKinds.includes(shaper.as)) {
      errors.push({
        code: 'unknown_shaper',
        path: `${path}.as`,
        message: `"${shaper.as}" is not a shape; use one of: ${customShaperKinds.join(', ')}.`,
        params: { as: String(shaper.as), kinds: customShaperKinds.join(', ') },
      })
      return
    }

    const params = customShaperParams[shaper.as]
    for (const key of Object.keys(shaper)) {
      if (key === '$report' || key === 'as' || params.includes(key)) continue
      errors.push({
        code: 'unknown_shaper_param',
        path: `${path}.${key}`,
        message: `The "${shaper.as}" shape does not read "${key}"; it reads: ${params.join(', ')}.`,
        params: { as: shaper.as, param: key, params: params.join(', ') },
      })
    }

    const missing = (param: string) =>
      errors.push({
        code: 'shaper_param_missing',
        path: `${path}.${param}`,
        message: `The "${shaper.as}" shape needs "${param}".`,
        params: { as: shaper.as, param },
      })

    const columnList = (param: string) => {
      const list = shaper[param]
      if (!Array.isArray(list) || !list.length) return missing(param)
      list.forEach((c, i) => checkColumn(`${path}.${param}.${i}`, c, report))
    }

    const column = (param: string) => {
      if (typeof shaper[param] !== 'string' || isBlank(shaper[param])) return missing(param)
      checkColumn(`${path}.${param}`, shaper[param], report)
    }

    switch (shaper.as) {
      case 'rows':
      case 'nodes':
        columnList('columns')
        break
      case 'links':
        column('source')
        column('target')
        column('value')
        break
      case 'tree':
        columnList('levels')
        column('value')
        break
      case 'pivot':
        column('index')
        column('split')
        column('value')
        break
      case 'series':
        column('index')
        column('split')
        column('value')
        if (shaper.template !== undefined && !isPlainObject(shaper.template)) {
          errors.push({
            code: 'invalid_shaper_param',
            path: `${path}.template`,
            message:
              'The "series" shape\'s "template" must be an object: the series every split value gets.',
            params: { as: shaper.as, param: 'template' },
          })
        }
        break
      case 'items':
        column('name')
        if (Array.isArray(shaper.value)) columnList('value')
        else column('value')
        break
      case 'boxplot':
        column('group')
        column('value')
        break
      case 'values':
        column('column')
        break
      case 'frames':
        column('index')
        column('split')
        column('value')
        if (shaper.cumulative !== undefined && typeof shaper.cumulative !== 'boolean') {
          errors.push({
            code: 'invalid_shaper_param',
            path: `${path}.cumulative`,
            message: 'The "frames" shape\'s "cumulative" must be true or false.',
            params: { as: shaper.as, param: 'cumulative' },
          })
        }
        break
      case 'fraction':
        column('value')
        if (typeof shaper.max === 'number') {
          if (!(shaper.max > 0)) {
            errors.push({
              code: 'invalid_shaper_param',
              path: `${path}.max`,
              message:
                'The "fraction" shape\'s "max" must be a number above zero, or a column name.',
              params: { as: shaper.as, param: 'max' },
            })
          }
        } else {
          column('max')
        }
        break
    }
  }

  const walk = (node: unknown, path: string) => {
    if (Array.isArray(node)) {
      node.forEach((v, i) => walk(v, joinPath(path, i)))
    } else if (isPlainObject(node)) {
      if ('$report' in node) {
        checkShaper(path, node)
        return
      }
      for (const [k, v] of Object.entries(node)) walk(v, joinPath(path, k))
    }
  }

  walk(option, '')

  return errors
}

const toNumber = (v: unknown) => {
  if (typeof v === 'string' && v.trim() !== '' && !isNaN(Number(v))) return Number(v)
  return v
}

function shape(shaper: { [_: string]: any }, rowsPerReport: Array<Array<CustomRow>>): unknown {
  const rows = rowsPerReport[shaper.$report]
  if (!Array.isArray(rows)) return []

  const { columns = [], levels = [] } = shaper

  switch (shaper.as) {
    case 'rows':
      return rows.map(r => columns.map((c: string) => r[c]))

    case 'nodes': {
      const seen = new Set<string>()
      for (const r of rows) {
        for (const c of columns) seen.add(String(r[c]))
      }
      return [...seen].map(name => ({ name }))
    }

    // A link from a node to itself is dropped: a sankey refuses the cycle, and
    // two blank columns both label as the same "empty" node.
    case 'links':
      return rows
        .map(r => ({
          source: String(r[shaper.source]),
          target: String(r[shaper.target]),
          value: toNumber(r[shaper.value]),
        }))
        .filter(l => l.source !== l.target)

    case 'tree': {
      const root: Array<any> = []
      for (const r of rows) {
        let siblings = root
        levels.forEach((level: string, i: number) => {
          const name = String(r[level])
          const leaf = i === levels.length - 1
          let node = siblings.find(n => n.name === name)
          if (!node) {
            node = leaf ? { name, value: 0 } : { name, children: [] }
            siblings.push(node)
          }
          if (leaf) {
            node.value =
              (Number(toNumber(node.value)) || 0) + (Number(toNumber(r[shaper.value])) || 0)
          } else {
            node.children ??= []
            siblings = node.children
          }
        })
      }
      return root
    }

    // One row per index value, one column per split value, zero where a pair
    // has no row: series stacked over these rows line up by position, which is
    // how echarts stacks.
    case 'pivot': {
      const splits: Array<string> = []
      const byIndex = new Map<unknown, CustomRow>()
      for (const r of rows) {
        const split = String(r[shaper.split])
        if (!splits.includes(split)) splits.push(split)
        const key = r[shaper.index]
        if (!byIndex.has(key)) byIndex.set(key, { [shaper.index]: key })
        const row = byIndex.get(key) as CustomRow
        row[split] = (Number(row[split]) || 0) + (Number(toNumber(r[shaper.value])) || 0)
      }
      return [...byIndex.values()].map(row => {
        for (const split of splits) row[split] ??= 0
        return row
      })
    }

    // One series per split value, named by it, each holding a [index, value]
    // pair for every index value (zero where the pair has no row), so stacked
    // series line up and the author never types a value the rows hold.
    case 'series': {
      const indexes: Array<unknown> = []
      const splits = new Map<string, Map<unknown, number>>()
      for (const r of rows) {
        const key = r[shaper.index]
        if (!indexes.includes(key)) indexes.push(key)
        const split = String(r[shaper.split])
        if (!splits.has(split)) splits.set(split, new Map())
        const values = splits.get(split) as Map<unknown, number>
        values.set(key, (values.get(key) || 0) + (Number(toNumber(r[shaper.value])) || 0))
      }
      const template = isPlainObject(shaper.template) ? shaper.template : {}
      return [...splits].map(([name, values]) => ({
        ..._.cloneDeep(template),
        name,
        data: indexes.map(i => [i, values.get(i) || 0]),
      }))
    }

    // A named data item per row: `value` is one column, or a list of them for
    // series that read an array (radar, parallel).
    case 'items':
      return rows.map(r => ({
        name: String(r[shaper.name]),
        value: Array.isArray(shaper.value)
          ? shaper.value.map((c: string) => toNumber(r[c]))
          : toNumber(r[shaper.value]),
      }))

    // Per group, first seen first: [group, min, Q1, median, Q3, max] over the
    // group's values, for a boxplot encoding x on 0 and y on 1 to 5.
    case 'boxplot': {
      const groups = new Map<string, Array<number>>()
      for (const r of rows) {
        const n = Number(toNumber(r[shaper.value]))
        if (!Number.isFinite(n)) continue
        const g = String(r[shaper.group])
        if (!groups.has(g)) groups.set(g, [])
        ;(groups.get(g) as Array<number>).push(n)
      }
      return [...groups].map(([g, values]) => {
        const sorted = values.sort((a, b) => a - b)
        return [g, ...[0, 0.25, 0.5, 0.75, 1].map(q => quantile(sorted, q))]
      })
    }

    // The column's distinct values, first seen first: a category axis's or a
    // timeline's data.
    case 'values':
      return [...new Set(rows.map(r => String(r[shaper.column])))]

    // One timeline frame per index value, first seen first: a title naming the
    // frame and one series whose data is a value per split value, in the order
    // `values` lists the split column, zero where the pair has no row — or the
    // running total up to that frame when `cumulative`.
    case 'frames': {
      const frames: Array<unknown> = []
      const splits: Array<string> = []
      const cells = new Map<unknown, Map<string, number>>()
      for (const r of rows) {
        const key = r[shaper.index]
        if (!cells.has(key)) {
          frames.push(key)
          cells.set(key, new Map())
        }
        const split = String(r[shaper.split])
        if (!splits.includes(split)) splits.push(split)
        const values = cells.get(key) as Map<string, number>
        values.set(split, (values.get(split) || 0) + (Number(toNumber(r[shaper.value])) || 0))
      }
      const totals = new Map<string, number>()
      return frames.map(frame => {
        const values = cells.get(frame) as Map<string, number>
        const data = splits.map(split => {
          const v = values.get(split) || 0
          if (shaper.cumulative !== true) return v
          totals.set(split, (totals.get(split) || 0) + v)
          return totals.get(split)
        })
        return { title: { text: String(frame) }, series: [{ data }] }
      })
    }

    // Each row's value over `max`, a number or a column: a fill level from 0
    // to 1 for a liquid fill.
    case 'fraction':
      return rows.map(r => {
        const max = typeof shaper.max === 'number' ? shaper.max : Number(toNumber(r[shaper.max]))
        const n = Number(toNumber(r[shaper.value]))
        return Number.isFinite(n) && max > 0 ? n / max : 0
      })
  }

  return []
}

// The q-quantile of sorted numbers, interpolating linearly between ranks.
function quantile(sorted: Array<number>, q: number): number {
  const pos = (sorted.length - 1) * q
  const lo = Math.floor(pos)
  const hi = Math.ceil(pos)
  return sorted[lo] + (sorted[hi] - sorted[lo]) * (pos - lo)
}

/**
 * Replaces every `{ "$report": i, "as": … }` object in the option with the data
 * it describes, computed from report i's rows. The option handed in is not
 * changed; a shaper that names no report or no known shape becomes an empty list.
 * A `series` shaper inside a list adds its series to that list.
 */
export function resolveShapers(option: unknown, rowsPerReport: Array<Array<CustomRow>>): any {
  if (Array.isArray(option)) {
    return option.flatMap(v => {
      const resolved = resolveShapers(v, rowsPerReport)
      return isPlainObject(v) && v.as === 'series' && '$report' in v ? resolved : [resolved]
    })
  }
  if (!isPlainObject(option)) return option
  if ('$report' in option) return shape(option, rowsPerReport)

  return Object.fromEntries(
    Object.entries(option).map(([k, v]) => [k, resolveShapers(v, rowsPerReport)]),
  )
}

/**
 * The option echarts draws: report i's rows as `dataset[i]`, the option's own
 * datasets after them, shapers resolved, and `defaults` underneath — the user's
 * option wins every key it sets, and an array it sets replaces the default's.
 * `columnsPerReport` names report i's dataset dimensions, so a dimension index
 * (a visual map's) counts the columns in their documented order rather than in
 * the order the server wrote a row's keys. `labelsPerReport` gives a column its
 * `displayName`, which echarts shows for it in tooltips and as the name of a
 * series the option leaves unnamed.
 */
export function buildCustomOption(
  option: unknown,
  rowsPerReport: Array<Array<CustomRow>>,
  defaults: { [_: string]: any } = {},
  columnsPerReport: Array<Array<string>> = [],
  labelsPerReport: Array<{ [column: string]: string }> = [],
): any {
  const resolved = isPlainObject(option) ? resolveShapers(option, rowsPerReport) : {}
  const { dataset, ...rest } = resolved

  const merged = _.mergeWith(_.cloneDeep(defaults), rest, (_dst: unknown, src: unknown) =>
    Array.isArray(src) ? src : undefined,
  )

  const own = Array.isArray(dataset) ? dataset : isPlainObject(dataset) ? [dataset] : []
  merged.dataset = [
    ...rowsPerReport.map((rows, i) =>
      columnsPerReport[i]
        ? {
            dimensions: columnsPerReport[i].map(name =>
              labelsPerReport[i]?.[name] ? { name, displayName: labelsPerReport[i][name] } : name,
            ),
            source: rows || [],
          }
        : { source: rows || [] },
    ),
    ...own,
  ]

  return merged
}

// Series whose cells are framed in the surface colour; echarts frames them white.
const surfaceFramedSeries = ['heatmap', 'pie', 'sunburst', 'treemap']

const asList = (v: unknown): Array<any> => (Array.isArray(v) ? v : isPlainObject(v) ? [v] : [])

// A dataset's column names, from its `dimensions` (names or `{ name }`) or its first row.
const datasetKeys = (dataset: any, row: CustomRow): Array<string> =>
  Array.isArray(dataset.dimensions)
    ? dataset.dimensions.map((d: any) => (isPlainObject(d) ? d.name : d))
    : Object.keys(row)

// The smallest of 1, 2, 2.5 and 5 times a power of ten that holds n.
function niceCeil(n: number): number {
  if (n <= 0) return 1
  const step = 10 ** Math.floor(Math.log10(n))
  return ([1, 2, 2.5, 5, 10].find(f => f * step >= n) || 10) * step
}

// The numbers a series draws for one column: `column` is an index into array
// data, or a dataset column name; undefined means the series' value column.
function seriesNumbers(option: any, series: any, column?: number | string): Array<number> {
  let values: Array<unknown> = []

  if (Array.isArray(series?.data)) {
    values = series.data.map((d: any) => {
      const v = isPlainObject(d) ? d.value : d
      if (!Array.isArray(v)) return typeof column === 'string' ? undefined : v
      return v[typeof column === 'number' ? column : v.length - 1]
    })
  } else {
    const dataset = asList(option.dataset)[series?.datasetIndex ?? 0]
    const rows = dataset?.source
    if (Array.isArray(rows) && rows.length && isPlainObject(rows[0])) {
      const keys = datasetKeys(dataset, rows[0])
      const name =
        typeof column === 'string'
          ? column
          : typeof column === 'number'
            ? keys[column]
            : (series?.encode?.value ?? keys[keys.length - 1])
      values = rows.map((r: any) => r[name])
    }
  }

  return values.map(Number).filter(n => typeof n === 'number' && Number.isFinite(n))
}

const isoDate = /^\d{4}-\d{2}-\d{2}/

// The dates (YYYY-MM-DD) a calendar series draws: the first item of array
// data, or the dataset column its `time` encode names, else the first column.
function seriesDates(option: any, series: any): Array<string> {
  let values: Array<unknown> = []

  if (Array.isArray(series?.data)) {
    values = series.data.map((d: any) => {
      const v = isPlainObject(d) ? d.value : d
      return Array.isArray(v) ? v[0] : v
    })
  } else {
    const dataset = asList(option.dataset)[series?.datasetIndex ?? 0]
    const rows = dataset?.source
    if (Array.isArray(rows) && rows.length && isPlainObject(rows[0])) {
      const keys = datasetKeys(dataset, rows[0])
      const name = asList(series?.encode?.time)[0] ?? keys[0]
      values = rows.map((r: any) => r[name])
    }
  }

  return values
    .map(v => String(v ?? ''))
    .filter(v => isoDate.test(v))
    .map(v => v.slice(0, 10))
}

/**
 * Ranges the option left out, taken from the data: a visual map's `min` and
 * `max` from the column it colours, and a gauge's `max` rounded up from its
 * largest value. echarts' own defaults are 0 to 100 for both, which colours or
 * pins everything outside them. A calendar without a `range` spans the first to
 * the last date drawn on it; echarts draws none without one.
 */
export function withDataRanges(option: any): any {
  const series = asList(option.series)

  for (const vm of asList(option.visualMap)) {
    if (vm.pieces || vm.categories || (vm.min !== undefined && vm.max !== undefined)) continue

    const targets =
      vm.seriesIndex === undefined
        ? series
        : asList(vm.seriesIndex)
            .map((i: number) => series[i])
            .filter(Boolean)
    const numbers = targets.flatMap((s: any) => seriesNumbers(option, s, vm.dimension))
    if (!numbers.length) continue

    const lo = Math.min(...numbers)
    const hi = Math.max(...numbers)
    if (vm.min === undefined) vm.min = lo === hi ? Math.min(0, lo) : lo
    if (vm.max === undefined) vm.max = hi
  }

  asList(option.calendar).forEach((calendar, index) => {
    if (calendar.range !== undefined) return

    const dates = series
      .filter((s: any) => s?.coordinateSystem === 'calendar' && (s.calendarIndex || 0) === index)
      .flatMap((s: any) => seriesDates(option, s))
      .sort()
    if (dates.length) calendar.range = [dates[0], dates[dates.length - 1]]
  })

  for (const s of series) {
    if (s?.type !== 'gauge' || s.max !== undefined) continue
    const numbers = seriesNumbers(option, s)
    if (numbers.length) s.max = niceCeil(Math.max(...numbers))
  }

  return option
}

// Where each custom series that writes its own text takes that text's style.
const customSeriesText: { [renderItem: string]: string } = {
  barRange: 'label',
  segmentedDoughnut: 'label',
  stage: 'axisLabel',
}

/**
 * The theme's text colour on the text a custom series writes itself, which
 * otherwise comes out black or grey in either theme. Set only where the option
 * left it unset.
 */
export function withThemeText(option: any, color?: string): any {
  if (!color) return option

  for (const s of asList(option.series)) {
    const key = s?.type === 'custom' ? customSeriesText[s.renderItem] : undefined
    if (key) _.defaultsDeep(s, { itemPayload: { [key]: { color } } })
  }

  return option
}

/**
 * The app's surface and border colours where echarts hard-codes its own — white
 * or black in either theme: the frame around heatmap, pie, sunburst and treemap
 * cells, and a calendar's empty days, borders and month lines. Each is set only
 * where the option left it unset.
 */
export function withThemeSurfaces(option: any, surface?: string, border?: string): any {
  if (!surface) return option

  for (const s of asList(option.series)) {
    if (surfaceFramedSeries.includes(s?.type)) {
      _.defaultsDeep(s, { itemStyle: { borderColor: surface } })
    }
    // A liquid fill's empty glass is pale blue in either theme.
    if (s?.type === 'custom' && s.renderItem === 'liquidFill' && border) {
      _.defaultsDeep(s, { itemPayload: { backgroundStyle: { color: border } } })
    }
  }

  for (const c of asList(option.calendar)) {
    _.defaultsDeep(c, {
      itemStyle: { color: surface, borderColor: border || surface },
      splitLine: { lineStyle: { color: border || surface } },
    })
  }

  return option
}

const numberFormat = new Intl.NumberFormat('en-US', { maximumFractionDigits: 2 })
const compactFormat = new Intl.NumberFormat('en-US', {
  notation: 'compact',
  maximumFractionDigits: 1,
})

/**
 * A number grouped as echarts groups axis labels, with at most two decimals, or
 * `compact` as 186.3K; anything else as it is.
 */
export function formatCustomNumber(v: unknown, compact = false): unknown {
  const n = typeof v === 'string' && v.trim() !== '' ? Number(v) : v
  if (typeof n !== 'number' || !Number.isFinite(n)) return v
  return (compact ? compactFormat : numberFormat).format(n)
}

// Series whose label shows the value by default; the rest label their name.
const valueLabelledSeries = ['bar', 'line', 'scatter', 'effectScatter', 'pictorialBar', 'heatmap']

// The encode keys that hold a series' value, most likely first: the value axis
// of its cartesian or polar coordinates, else `value`.
function valueKeys(option: any, s: any): Array<string> {
  const axisType = (key: string, index: number, fallback: string) =>
    asList(option[key])[index]?.type || fallback

  if (s.coordinateSystem === 'polar') {
    const radius = axisType('radiusAxis', s.radiusAxisIndex || 0, 'value')
    return radius === 'value' ? ['radius', 'angle', 'value'] : ['angle', 'radius', 'value']
  }
  if (s.type === 'heatmap' || s.coordinateSystem === 'calendar') return ['value']

  const x = axisType('xAxis', s.xAxisIndex || 0, 'category')
  const y = axisType('yAxis', s.yAxisIndex || 0, 'value')
  return x === 'value' && y !== 'value' ? ['x', 'value', 'y'] : ['y', 'value', 'x']
}

// The value a label shows: the data item itself when it is a number, else the
// first of `keys` that encode maps to a number in the row.
function labelValue(params: any, keys: Array<string>): unknown {
  const v = params?.value
  if (!Array.isArray(v) && !isPlainObject(v)) return v

  for (const key of keys) {
    for (const index of asList(params.encode?.[key])) {
      const cell = Array.isArray(v) ? v[index] : v[params.dimensionNames?.[index]]
      if (cell !== undefined && cell !== null && cell !== '' && Number.isFinite(Number(cell))) {
        return cell
      }
    }
  }

  return params.name
}

const unset = (o: any, key: string) => isPlainObject(o) && o[key] === undefined

/**
 * Names each series the option leaves unnamed after the column holding its
 * value, by pointing its `encode.seriesName` there: echarts then names it by
 * that column's `displayName` in the legend and tooltip, where it otherwise
 * draws a blank. Only a series reading one of the `reportCount` reports' datasets
 * (by index, or by id through a transform of one) is named. The option handed
 * in is changed and returned.
 */
export function withSeriesNames(option: any, reportCount: number): any {
  for (const s of asList(option.series)) {
    if (!isPlainObject(s) || !isBlank(s.name) || s.data !== undefined) continue
    if (!isPlainObject(s.encode) || s.encode.seriesName !== undefined) continue
    if (isBlank(s.datasetId) && (s.datasetIndex ?? 0) >= reportCount) continue

    const key = valueKeys(option, s).find(k => !isBlank(s.encode[k]))
    if (key) s.encode.seriesName = s.encode[key]
  }

  return option
}

const escapeHTML = (v: unknown) =>
  String(v ?? '').replace(
    /[&<>"']/g,
    c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c] as string,
  )

/**
 * A hover box that names what it lists: a series whose `encode.tooltip` holds
 * several columns, and which sets no hover text of its own, shows one row per
 * column, named by `labelsPerReport` for the report the series reads, else by
 * the column's `displayName`. echarts would join the bare values with commas. A tooltip formatter the option sets, on the series or
 * for the chart, wins. The option handed in is changed and returned.
 */
export function withNamedTooltips(
  option: any,
  labelsPerReport: Array<{ [column: string]: string }> = [],
): any {
  if (asList(option.tooltip).some(t => !unset(t, 'formatter'))) return option

  const labels: { [column: string]: string } = {}
  for (const d of asList(option.dataset)) {
    for (const dim of asList(d.dimensions)) {
      if (isPlainObject(dim) && dim.displayName) labels[dim.name] = dim.displayName
    }
  }

  for (const s of asList(option.series)) {
    if (!isPlainObject(s) || !isPlainObject(s.encode)) continue
    if (!Array.isArray(s.encode.tooltip) || s.encode.tooltip.length < 2) continue
    if (s.tooltip !== undefined && !unset(s.tooltip, 'formatter')) continue

    const columns: Array<string | number> = s.encode.tooltip
    const hover = (isBlank(s.datasetId) && labelsPerReport[s.datasetIndex ?? 0]) || {}
    s.tooltip = {
      ...(s.tooltip || {}),
      formatter: (params: any) => {
        const v = params?.value
        const rows = columns.map(c => {
          const name = typeof c === 'number' ? params?.dimensionNames?.[c] : c
          const cell = isPlainObject(v) ? v[name] : Array.isArray(v) ? v[c as number] : v
          return (
            '<div style="display:flex;justify-content:space-between;gap:24px">' +
            `<span style="opacity:0.7">${escapeHTML(hover[name] || labels[name] || name)}</span>` +
            `<span style="font-weight:600">${escapeHTML(formatCustomNumber(cell))}</span></div>`
          )
        })
        const title = isBlank(params?.seriesName)
          ? ''
          : `<div style="font-weight:600;margin-bottom:4px">${params.marker || ''}${escapeHTML(params.seriesName)}</div>`
        return title + rows.join('')
      },
    }
  }

  return option
}

/**
 * Numbers as people read them wherever echarts would print them raw and the
 * option left the text to it: value labels, mark points and lines, visual map
 * ends, tooltips and a gauge's detail. A formatter the option sets wins.
 */
export function withNumberFormat(option: any): any {
  const format = (v: unknown) => String(formatCustomNumber(v) ?? '')

  for (const tooltip of asList(option.tooltip)) {
    if (unset(tooltip, 'formatter') && unset(tooltip, 'valueFormatter')) {
      tooltip.valueFormatter = (v: unknown) =>
        Array.isArray(v) ? v.map(format).join(', ') : format(v)
    }
  }

  for (const vm of asList(option.visualMap)) {
    if (unset(vm, 'formatter')) {
      vm.formatter = (a: unknown, b?: unknown) =>
        b === undefined ? format(a) : `${format(a)} – ${format(b)}`
    }
  }

  for (const s of asList(option.series)) {
    if (!isPlainObject(s)) continue

    // A heatmap cell holds a few characters; its labels are compact.
    if (valueLabelledSeries.includes(s.type) && unset(s.label, 'formatter')) {
      const keys = valueKeys(option, s)
      const compact = s.type === 'heatmap'
      s.label.formatter = (p: any) => String(formatCustomNumber(labelValue(p, keys), compact) ?? '')
    }

    for (const mark of ['markPoint', 'markLine']) {
      const m = s[mark]
      if (!isPlainObject(m)) continue
      m.label ??= {}
      if (unset(m.label, 'formatter')) m.label.formatter = (p: any) => format(p?.value)
    }

    if (s.type === 'gauge') {
      s.detail ??= {}
      if (unset(s.detail, 'formatter')) s.detail.formatter = format
    }

    // A segmented ring prints its value raw through `{c}`: the one value it
    // shows goes in already formatted.
    if (s.type === 'custom' && s.renderItem === 'segmentedDoughnut' && s.itemPayload?.label) {
      const label = s.itemPayload.label
      const first = asList(s.data)[0]
      const value = Array.isArray(first) ? first[0] : first
      label.formatter = String(label.formatter ?? '{c}/{b}').replace(/\{c\}/g, format(value))
    }
  }

  return option
}

/**
 * CustomChart is a chart whose ECharts option the author writes: its reports
 * supply rows (any number of dimensions each) and the option says how to draw
 * them. The option is data — nothing in it is ever evaluated.
 */
export default class CustomChart extends BaseChart {
  merge(c: PartialChart) {
    super.merge(c)

    const custom = c.config?.custom
    if (isPlainObject(custom)) {
      this.config.custom = _.cloneDeep(custom)
    }
    if (!isPlainObject(this.config.custom)) {
      this.config.custom = { option: {} }
    }

    // A report with no dimensions picks up the generic default one when a
    // plain Chart is made from it first; a dimension without a field groups by
    // nothing and is not one.
    this.config.reports?.forEach(r => {
      r.dimensions = (r.dimensions || []).filter(d => !!d?.field)
    })
  }

  isValid() {
    if (!this.config.reports || !this.config.reports.length) {
      throw new Error('notification.chart.invalidConfig.missingReports')
    }

    this.config.reports.forEach(({ moduleID, dimensions, metrics }) => {
      if (!moduleID) {
        throw new Error('notification.chart.invalidConfig.missingModuleID')
      }

      dimensions?.forEach(this.dimCheck)
      metrics?.forEach(this.mtrCheck)
    })

    const [first] = validateCustomChart(this.config)
    if (first) throw new Error(first.message)

    return true
  }

  dimCheck({ field }: Dimension) {
    if (!field) {
      throw new Error('notification.chart.invalidConfig.missingDimensionsField')
    }
  }

  // The metric type picks a typed chart's series; a custom chart has none.
  mtrCheck({ field, aggregate }: Metric) {
    if (!field) {
      throw new Error('notification.chart.invalidConfig.missingMetricsField')
    }
    if (field !== 'count' && !aggregate) {
      throw new Error('notification.chart.invalidConfig.missingMetricsAggregate')
    }
  }

  /**
   * Every dimension goes to the reporter, joined with ", ", and every metric but
   * count under its alias. Called unbound, like the base class's.
   */
  formatReporterParams({ moduleID, metrics, dimensions, filter }: Report) {
    return {
      moduleID,
      filter,
      metrics: (metrics || [])
        .filter(metricHasColumn)
        .map((m: Metric) => `${m.aggregate}(${m.field}) AS ${makeAlias(m)}`)
        .join(','),
      dimensions: (dimensions || [])
        .filter(d => !!d.field)
        .map((d: Dimension) => dimensionFunctions.convert(d))
        .join(', '),
    }
  }

  /**
   * The raw rows of every report, in report order.
   */
  async fetchReports({
    reporter,
  }: {
    reporter(p: any): Promise<any>
  }): Promise<Array<Array<CustomRow>>> {
    const reports = this.config.reports || []

    return Promise.all(
      reports.map(r =>
        reporter(this.formatReporterParams(r)).then((rows: unknown) =>
          Array.isArray(rows) ? rows : [],
        ),
      ),
    )
  }

  /**
   * `data.rows` are fetchReports' rows (labels already resolved by the caller)
   * and `data.columnLabels` each report's column names in words, by column;
   * `themeVariables` and `customColorSchemes` give the defaults the option sits on,
   * and `darkMode` asks for echarts' dark theme over a transparent background.
   */
  makeOptions(data: any = {}): any {
    const { colorScheme, noAnimation = false, toolbox } = this.config
    const {
      rows = [],
      columnLabels = [],
      hoverLabels = [],
      themeVariables = {},
      customColorSchemes,
      darkMode = false,
    } = data

    const defaults: { [_: string]: any } = {
      darkMode,
      backgroundColor: 'transparent',
      animation: !noAnimation,
      color: getColorschemeColors(colorScheme, customColorSchemes),
      textStyle: {
        fontFamily: themeVariables['font-regular'],
        fontSize: chartFontSize,
        color: themeVariables.black,
      },
    }

    if (toolbox?.saveAsImage) {
      defaults.toolbox = { feature: { saveAsImage: { name: this.name } } }
    }

    const columns = (this.config.reports || []).map(customChartColumns)
    const option = buildCustomOption(this.custom.option, rows, defaults, columns, columnLabels)
    return withNumberFormat(
      withNamedTooltips(
        withSeriesNames(
          withDataRanges(
            withThemeText(
              withThemeSurfaces(option, themeVariables.white, themeVariables.light),
              themeVariables.black,
            ),
          ),
          columns.length,
        ),
        hoverLabels,
      ),
    )
  }

  get custom(): CustomChartConfig {
    return this.config.custom || {}
  }

  defMetric(): Metric {
    return {} as Metric
  }

  defReport(): Report {
    return {
      moduleID: undefined,
      filter: '',
      dimensions: [],
      metrics: [],
    }
  }

  defConfig(): ChartConfig {
    return {
      colorScheme: '',
      reports: [this.defReport()],
      noAnimation: false,
      toolbox: {
        saveAsImage: false,
        timeline: '',
      },
    }
  }
}
