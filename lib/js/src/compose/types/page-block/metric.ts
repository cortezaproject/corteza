import lodash from 'lodash-es'
import { Apply } from '../../../cast'
import { PageBlock, PageBlockInput, Registry, BlockIssue, isUnsetID } from './base'
import { Options as PageBlockRecordListOptions } from './record-list'
const { merge } = lodash
const kind = 'Metric'

type Reporter = (p: ReporterParams) => Promise<any>

interface DrillDown {
  enabled: boolean
  blockID: string
  recordListOptions: Partial<PageBlockRecordListOptions>
}

interface Comparison {
  enabled: boolean
  type: string
  period: string
  customFilter: string
}

interface ReporterParams {
  moduleID: string
  filter?: string
  metrics?: string
  dimensions: string
  deleted?: number
}

interface Style {
  color?: string
  backgroundColor?: string
  fontSize?: string
}

interface Metric {
  label: string
  moduleID: string
  dimensionField: string
  dateFormat?: string
  filter?: string
  // Exclude (0, default), include (1) or return only (2) deleted records. The
  // report excludes them unless asked, so a count of deleted records is the
  // only way to get one.
  deleted?: number
  bucketSize?: string
  metricField: string
  operation: string
  numberFormat?: string
  prefix?: string
  suffix?: string
  transformFx?: string

  // @todo allow conditional styles; eg. if value is < 10 render with bold red text
  valueStyle?: Style
  drillDown: DrillDown
  comparison: Comparison
}

const defaultMetric: Readonly<Metric> = Object.freeze({
  label: '',
  moduleID: '',
  dimensionField: '',
  dateFormat: '',
  filter: '',
  deleted: 0,
  bucketSize: '',
  metricField: '',
  operation: '',
  numberFormat: '',
  prefix: '',
  suffix: '',
  transformFx: '',

  valueStyle: {
    backgroundColor: undefined,
    color: undefined,
    fontSize: undefined,
  },

  drillDown: {
    enabled: false,
    blockID: '',
    recordListOptions: {
      fields: [],
    },
  },

  comparison: {
    enabled: false,
    type: 'period',
    period: 'month',
    customFilter: '',
  },
})

interface Options {
  metrics: Array<Metric>
  refreshRate: number
  showRefresh: boolean
  magnifyOption: string
}

const defaults: Readonly<Options> = Object.freeze({
  metrics: [],
  refreshRate: 0,
  showRefresh: false,
  magnifyOption: '',
})

export class PageBlockMetric extends PageBlock {
  readonly kind = kind

  options: Options = { ...defaults }

  constructor(i?: PageBlockInput) {
    super(i)
    this.applyOptions(i?.options as Partial<Options>)
  }

  applyOptions(o?: Partial<Options>): void {
    if (!o) return
    Apply(this.options, o, Number, 'refreshRate')
    Apply(this.options, o, Boolean, 'showRefresh')
    Apply(this.options, o, String, 'magnifyOption')
    if (o.metrics) {
      this.options.metrics = o.metrics.map(m => merge({}, defaultMetric, m))
    }
  }

  /**
   * Helper function to fetch and parse reporter's reports.
   */
  async fetch({ m }: { m: Metric }, reporter: Reporter): Promise<object> {
    const w = await reporter(this.formatParams(m))
    const datasets = w.map((r: any) => (r.rp !== undefined ? r.rp : r.count))

    // Max, min and avg of no records have no value; a sum or count of them is 0
    let rtr: number | undefined
    if (m.operation === 'max') {
      rtr = datasets.sort((a: number, b: number) => b - a)[0]
    } else if (m.operation === 'min') {
      rtr = datasets.sort((a: number, b: number) => a - b)[0]
    } else if (m.operation === 'avg') {
      rtr = datasets.length
        ? datasets.reduce((acc: number, cur: number) => acc + cur, 0) / datasets.length
        : undefined
    } else {
      rtr = datasets.reduce((acc: number, cur: number) => acc + cur, 0)
    }

    if (m.transformFx && rtr !== undefined) {
      rtr = new Function('v', `return ${m.transformFx}`)(rtr)
    }

    return [{ value: rtr }]
  }

  /**
   * Helper to construct reporter's params
   */
  private formatParams({
    moduleID,
    filter,
    metricField,
    operation = '',
    deleted = 0,
  }: Metric): ReporterParams {
    let metrics = ''

    if (operation && metricField && metricField !== 'count') {
      metrics = `${operation}(${metricField}) AS rp`
    }

    return {
      moduleID,
      filter,
      metrics,
      deleted,
      // No dimension: one row aggregated over every matching record
      dimensions: '',
    }
  }

  makeMetric() {
    return merge({}, defaultMetric)
  }

  validate(): Array<BlockIssue> {
    const ee = super.validate()

    if (!this.options.metrics.length) {
      ee.push({ option: 'metrics', labelKey: 'block.issue.noMetrics' })
      return ee
    }

    this.options.metrics.forEach((m, i) => {
      if (isUnsetID(m.moduleID)) {
        ee.push({ option: `metrics.${i}.moduleID`, labelKey: 'block.issue.metricModule' })
      }
    })

    return ee
  }
}

Registry.set(kind, PageBlockMetric)
