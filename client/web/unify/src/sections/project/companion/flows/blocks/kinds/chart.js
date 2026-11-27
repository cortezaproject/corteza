import { chartSelect, NEW_CHART, newChartName } from '../deps'
import { chartFacts, fieldChoices, moduleField, textField } from '../engine'
import { listAll } from '@/utils/listAll'

// Flow 6.6, Chart: a chart of the namespace on the page — one already made,
// or a new one set up with the block that counts a module's records by one
// of its Select fields.

const K = 'project.console.companion.blocks.kinds.Chart'

const charts = r => r.live.charts || []

const selects = r => fieldChoices(r.module, ['Select'])

const isNew = r => r.a.chartID === NEW_CHART

// The chart picked, while it is still a chart of the namespace.
const existing = r => charts(r).find(c => c.chartID === r.a.chartID) || null

// Whether a new chart can be set up: a module has a Select field to count by.
const canMake = r => r.modules.some(m => m.fields.some(f => f.kind === 'Select'))

// The module the chart reads.
const chartModule = r => (isNew(r) ? r.module?.moduleID || '' : existing(r)?.moduleID || '')

// A RecordList on this page listing the chart's module, for segments to open
// into; none means they open in a list of their own.
const drillList = r => r.draft.lists?.find(l => l.moduleID && l.moduleID === chartModule(r))

export default {
  kind: 'Chart',
  key: '6.6',
  module: 'pick',
  moduleFits: m => m.fields.some(f => f.kind === 'Select'),
  intents: [
    { key: 'breakdown', tag: 'common' },
    { key: 'trend' },
    { key: 'drill', seeds: { drill: true } },
  ],
  switches: [
    { key: 'drill', on: true },
    { key: 'livefilter', on: false },
  ],
  deps: ['chart'],
  async load({ composeAPI, namespaceID }) {
    const { set = [] } =
      (await listAll(composeAPI, 'chartList', { namespaceID, limit: 1000 })) || {}
    return { charts: (set || []).map(chartFacts) }
  },
  defaults: r => ({ chartID: charts(r)[0]?.chartID || (canMake(r) ? NEW_CHART : '') }),
  fields: r => [
    {
      key: 'chartID',
      type: 'select',
      label: r.t(`${K}.fields.chartID.label`),
      value: existing(r) || isNew(r) ? r.a.chartID : '',
      options: [
        ...charts(r).map(c => ({ value: c.chartID, label: c.name })),
        ...(canMake(r) ? [{ value: NEW_CHART, label: r.t(`${K}.newChoice`) }] : []),
      ],
      placeholder: r.t(`${K}.fields.chartID.placeholder`),
      hint: r.t(`${K}.fields.chartID.hint`),
    },
    ...(isNew(r)
      ? [
          moduleField(r),
          {
            key: 'selectField',
            type: 'select',
            label: r.t(`${K}.fields.selectField.label`),
            value: chartSelect(r)?.name || '',
            options: selects(r),
            placeholder: r.t(`${K}.fields.selectField.placeholder`),
            hint: r.t(`${K}.fields.selectField.hint`),
          },
        ]
      : []),
    textField(r, 'title', {
      value: r.a.title ?? defaultTitle(r),
    }),
  ],
  title: r => String(r.a.title ?? defaultTitle(r)).trim(),
  notes: r => (r.a.drill && !drillList(r) ? [r.t(`${K}.drillModal`)] : []),
  options: (r, made = {}) => {
    const list = r.a.drill ? drillList(r) : null
    return {
      chartID: String(made.chart?.chartID || existing(r)?.chartID || (isNew(r) ? NEW_CHART : '')),
      refreshRate: 0,
      showRefresh: false,
      magnifyOption: '',
      liveFilterEnabled: !!r.a.livefilter,
      drillDown: {
        enabled: !!r.a.drill,
        blockID: list?.blockID || '',
        recordListOptions: { fields: [] },
      },
    }
  },
  summary: r =>
    isNew(r)
      ? r.t(`${K}.summaryNew`, { name: newChartName(r) })
      : r.t(`${K}.summary`, { name: existing(r)?.name || '—' }),
}

// The block's title until one is typed: the chart's name.
function defaultTitle(r) {
  return isNew(r) ? newChartName(r) : existing(r)?.name || ''
}
