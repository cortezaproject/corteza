import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'
import CChatMessages from '../agent/CChatMessages.vue'
import CChatViews from './CChatViews.vue'
import CRecordLookupView from './CRecordLookupView.vue'
import CRecordReportView from './CRecordReportView.vue'
import { parseResult, viewDataKey } from './recordLookup'
import { VIEW_CHART, VIEW_RECORD_LOOKUP, VIEW_RECORD_REPORT, VIEW_SHOW } from './chatViews'
import { parseReport } from './recordReport'

const metricsView = (label: string) => ({
  resource: VIEW_SHOW,
  data: { kind: 'metrics', metrics: [{ label, value: '1' }] },
  result: '{"shown":"metrics","items":1}',
})

const fields = [
  { name: 'name', label: 'Name', kind: 'String' },
  {
    name: 'stage',
    label: 'Stage',
    kind: 'Select',
    options: [{ value: 'neg', text: 'Negotiation' }],
  },
  { name: 'amount', label: 'Amount', kind: 'Number' },
]
const record = (id: string, name: string) => ({
  recordID: id,
  values: [
    { name: 'name', value: name },
    { name: 'stage', value: 'neg' },
    { name: 'amount', value: '84000' },
  ],
})
const lookupView = (records: object[], extra: object = {}) => ({
  resource: VIEW_RECORD_LOOKUP,
  data: {
    module: { name: 'Opportunities', namespace: 'Demo CRM' },
    fields,
    list: 'https://human.example/records',
    ...extra,
  },
  result: JSON.stringify({ records, total: records.length > 1 ? 42 : 1 }),
})

describe('CChatViews', () => {
  // TL;DR: a reply that looked many things up draws its last three views and
  // folds the rest behind a button.
  it('draws the last three views and the rest on request', async () => {
    const w = mount(CChatViews, { props: { views: ['a', 'b', 'c', 'd', 'e'].map(metricsView) } })
    const labels = () => w.findAll('[data-test-id="metric-tile"]').map(t => t.text())

    expect(labels().map(l => l[0])).toEqual(['c', 'd', 'e'])
    await w.find('[data-test-id="chat-views-more"]').trigger('click')
    expect(labels().map(l => l[0])).toEqual(['a', 'b', 'c', 'd', 'e'])
    expect(w.find('[data-test-id="chat-views-more"]').exists()).toBe(false)
  })

  // TL;DR: the assistant's own figures say so with a square kind chip in
  // the header, titled or not, and its frame is only as wide as its tiles.
  it("marks the assistant's figures with a kind chip in the header", () => {
    const w = mount(CChatViews, { props: { views: [metricsView('a')] } })
    const chip = w.find('header [data-test-id="chat-view-assistant"]')
    expect(chip.exists()).toBe(true)
    expect(chip.classes()).toContain('rounded-md')
    expect(chip.find('.pi-sparkles').exists()).toBe(true)
    expect(w.find('[data-test-id="chat-view-show"]').attributes('style')).toContain('width: 16rem')
  })

  // TL;DR: the assistant's table reads true and false as words, under the
  // headings of a resource list.
  it("writes the assistant's yes and no in words, under list headings", () => {
    const table = {
      resource: VIEW_SHOW,
      data: {
        kind: 'table',
        title: 'Deals at risk',
        columns: [{ key: 'deal' }, { key: 'overdue' }],
        rows: [
          { deal: 'Helios', overdue: true },
          { deal: 'Vitala', overdue: false },
        ],
      },
      result: '{"shown":"table","items":2}',
    }
    const w = mount(CChatViews, { props: { views: [table] } })
    const cells = w.findAll('tbody td').map(c => c.text())
    expect(cells).toEqual(['Helios', 'mcpApp.view.yes', 'Vitala', 'mcpApp.view.no'])
    expect(w.findAll('th').every(h => h.classes().includes('uppercase'))).toBe(true)
  })

  // TL;DR: one record is a card with its status; several are a table that
  // opens the module's records.
  it('draws one record as a card and several as a table', () => {
    const one = mount(CChatViews, {
      props: { views: [lookupView([record('1', 'Fleet renewal')])] },
    })
    expect(one.find('[data-test-id="chat-view-record"]').exists()).toBe(true)
    expect(one.find('[data-test-id="chat-view-status"]').text()).toBe('Negotiation')
    expect(one.find('header .pi-table').exists()).toBe(true)
    expect(one.find('header').text()).toContain('mcpApp.view.record')
    // Every field it holds is shown, so the footer names only its module.
    expect(one.find('[data-test-id="chat-view-source"]').text()).toBe(
      'mcpApp.view.fromModule · Demo CRM',
    )

    const many = mount(CChatViews, {
      props: { views: [lookupView([record('1', 'Fleet renewal'), record('2', 'Clinic rollout')])] },
    })
    expect(many.find('[data-test-id="chat-view-table"]').exists()).toBe(true)
    expect(many.find('[data-test-id="chat-view-open-list"]').attributes('href')).toBe(
      'https://human.example/records',
    )
  })

  // TL;DR: a view's table has the panel as its only frame, and its numbers
  // sit right under headings that do not wrap.
  it('draws a table without a frame of its own, numbers set right', () => {
    const w = mount(CChatViews, {
      props: { views: [lookupView([record('1', 'Fleet renewal'), record('2', 'Clinic rollout')])] },
    })
    const table = w.find('[data-test-id="chat-view-table"] [data-pc-name="datatable"]')
    expect(table.classes()).not.toContain('border')
    expect(table.classes()).not.toContain('rounded-border')

    const heads = w.findAll('[data-test-id="chat-view-table"] th')
    expect(heads.every(h => h.classes().includes('whitespace-nowrap'))).toBe(true)
    expect(heads.every(h => h.classes().includes('uppercase'))).toBe(true)
    expect(heads.every(h => h.classes().includes('text-xs'))).toBe(true)
    const cells = w.findAll('[data-test-id="chat-view-table"] tbody tr')[0].findAll('td')
    expect(cells.map(c => c.classes().includes('text-end'))).toEqual([false, false, true])
  })

  // TL;DR: a report's switch is the medium size, and a figure is titled by
  // what it is rather than by its alias.
  it('heads a report with a medium switch and readable figure titles', async () => {
    const report = {
      resource: VIEW_RECORD_REPORT,
      data: {
        module: { name: 'Opportunities' },
        dimension: fields[1],
        metrics: [{ key: 'total_amount', field: 'amount', aggregate: 'SUM', label: 'Amount' }],
      },
      result: JSON.stringify({
        rows: [
          { dimension_0: 'neg', total_amount: 185000 },
          { dimension_0: 'won', total_amount: 12500 },
        ],
      }),
    }
    const w = mount(CChatViews, {
      props: { views: [report] },
      global: { stubs: { CChart: true } },
    })
    const mode = w.find('[data-test-id="chat-view-mode-table"]')
    expect(mode.classes()).toContain('h-7')
    await mode.trigger('click')

    const heads = w.findAll('[data-test-id="chat-view-report"] th').map(h => h.text())
    expect(heads).toEqual(['Stage', 'mcpApp.recordReport.metric.SUM'])
    const cells = w.findAll('[data-test-id="chat-view-report"] tbody tr')[0].findAll('td')
    expect(cells.map(c => c.classes().includes('text-end'))).toEqual([false, true])
  })

  // TL;DR: one record is a card when it is the first in the lookup's order,
  // even though more match, and its values read by their field's options: a
  // date with no time, an amount with its prefix.
  it('draws one record as a card with its fields read by their options', () => {
    const view = lookupView([record('1', 'Fleet renewal')], {
      sorted: true,
      fields: [
        fields[0],
        fields[1],
        {
          name: 'amount',
          label: 'Amount',
          kind: 'Number',
          options: { prefix: '€ ', precision: 0 },
        },
        { name: 'close', label: 'Close', kind: 'DateTime', options: { onlyDate: true } },
      ],
    })
    view.result = JSON.stringify({
      records: [
        {
          recordID: '1',
          values: [...record('1', 'Fleet renewal').values, { name: 'close', value: '2026-09-30' }],
        },
      ],
      nextPageCursor: 'more',
    })
    const w = mount(CChatViews, { props: { views: [view] } })
    const card = w.find('[data-test-id="chat-view-record"]')
    expect(card.exists()).toBe(true)
    expect(card.text()).toContain('€ 84,000')
    expect(card.text()).toContain(
      new Date('2026-09-30T00:00:00Z').toLocaleDateString(undefined, { timeZone: 'UTC' }),
    )
    expect(card.text()).not.toMatch(/AM|PM|:00/)
  })

  // TL;DR: figures asked for over groups that are not dates name each group
  // and give its own figures.
  it('draws a figure tile per group', () => {
    const report = {
      resource: VIEW_RECORD_REPORT,
      data: {
        module: { name: 'Opportunities' },
        dimension: { ...fields[1], options: [...fields[1].options, { value: 'won', text: 'Won' }] },
        metrics: [
          { key: 'count', aggregate: 'COUNT' },
          { key: 'total', field: 'amount', aggregate: 'SUM', label: 'Amount' },
        ],
        display: 'metrics',
      },
      result: JSON.stringify({
        rows: [
          { dimension_0: 'neg', count: 1, total: 185000 },
          { dimension_0: 'won', count: 7, total: 92000 },
        ],
      }),
    }
    const w = mount(CChatViews, { props: { views: [report] } })
    const tiles = w.findAll('[data-test-id="metric-tile"]')
    expect(tiles.map(t => t.find('[data-test-id="metric-group"]').text())).toEqual([
      'Negotiation',
      'Won',
    ])
    expect(tiles[1].text()).toContain('7')
    expect(tiles[1].text()).toContain('92,000')
    expect(w.find('[data-test-id="chat-view-mode"]').exists()).toBe(false)
  })

  // TL;DR: monthly figures name their month once, under the tiles; a count
  // changes by its difference, an amount by percent or as a rise from zero.
  it('names the month once and words each change for its figure', () => {
    const report = (rows: object[]) => ({
      resource: VIEW_RECORD_REPORT,
      data: {
        module: { name: 'Opportunities' },
        bucket: 'MONTH',
        metrics: [{ key: 'count', aggregate: 'COUNT' }, { key: 'total' }],
        display: 'metrics',
      },
      result: JSON.stringify({ rows }),
    })
    const changes = (rows: object[]) =>
      mount(CChatViews, { props: { views: [report(rows)] } })
        .findAll('[data-test-id="metric-change"]')
        .map(c => c.text())

    const w = mount(CChatViews, {
      props: {
        views: [
          report([
            { dimension_0: '2026-07-01', count: 9, total: 0 },
            { dimension_0: '2026-08-01', count: 7, total: 500 },
          ]),
        ],
      },
    })
    const tiles = w.findAll('[data-test-id="metric-tile"]')
    expect(tiles[0].find('.text-caption').text()).toBe('mcpApp.recordReport.count')
    expect(w.find('[data-section-part="footer"]').text()).toContain('August 2026 ·')
    expect(tiles.map(t => t.find('[data-test-id="metric-change"]').text())).toEqual([
      '▼ 2 mcpApp.view.vsPeriod',
      '▲ mcpApp.view.fromZero',
    ])
    expect(w.findAll('[data-test-id="metric-spark-end"]')).toHaveLength(2)

    expect(
      changes([
        { dimension_0: '2026-07-01', count: 4, total: 200 },
        { dimension_0: '2026-08-01', count: 4, total: 250 },
      ]),
    ).toEqual(['— mcpApp.view.noChange', '▲ 25% mcpApp.view.vsPeriod'])
  })

  // TL;DR: counts step in whole numbers, and every category keeps its label;
  // the assistant's chart lies on its side for long labels.
  it('keeps every label and whole-number counts', () => {
    const report = {
      resource: VIEW_RECORD_REPORT,
      data: {
        module: { name: 'Opportunities' },
        dimension: fields[1],
        metrics: [{ key: 'count', aggregate: 'COUNT' }],
      },
      result: JSON.stringify({
        rows: [
          { dimension_0: 'neg', count: 1 },
          { dimension_0: 'x', count: 1 },
        ],
      }),
    }
    const show = {
      resource: VIEW_SHOW,
      data: {
        kind: 'chart',
        labels: ['Helios — production line automation', 'Brightline', 'Vitala'],
        series: [{ name: 'Weighted', values: [3, 2, 1] }],
      },
      result: '{"shown":"chart","items":3}',
    }
    const w = mount(CChatViews, {
      props: { views: [report, show] },
      global: { stubs: { CChart: { name: 'CChart', props: ['chart'], template: '<i />' } } },
    })
    const [r, v] = w.findAllComponents({ name: 'CChart' }).map(c => c.props('chart'))

    expect(r.yAxis.minInterval).toBe(1)
    expect(r.xAxis.axisLabel.interval).toBe(0)
    expect(r.yAxis.axisLabel.hideOverlap).toBe(true)

    expect(v.yAxis.type).toBe('category')
    expect(v.yAxis.axisLabel).toMatchObject({ interval: 0, overflow: 'break' })
    expect(v.xAxis.type).toBe('value')
  })

  // TL;DR: a lookup over a wide module draws six columns, the ones its
  // filter and sort used among them, and says how many fields it left out.
  it('draws a wide module as six columns, the asked-about ones first', () => {
    const wide = Array.from({ length: 10 }, (_, i) => ({
      name: `f${i}`,
      label: `F${i}`,
      kind: 'String',
    }))
    const rec = (id: string) => ({
      recordID: id,
      values: wide.map(f => ({ name: f.name, value: `${f.name}-${id}` })),
    })
    const view = lookupView([rec('1'), rec('2')], { fields: wide, named: ['f8', 'f9'] })
    const w = mount(CChatViews, { props: { views: [view] } })
    const heads = w.findAll('[data-test-id="chat-view-table"] th').map(h => h.text())
    expect(heads).toEqual(['F0', 'F8', 'F9', 'F1', 'F2', 'F3'])
    expect(w.find('[data-test-id="chat-view-source"]').text()).toContain('mcpApp.view.fieldsShown')
  })

  // TL;DR: a card's status takes its option's own colours.
  it("draws a card's status in its option's colours", () => {
    const view = lookupView([record('1', 'Fleet renewal')], {
      fields: [
        fields[0],
        {
          ...fields[1],
          options: [
            { value: 'neg', text: 'Negotiation', style: { backgroundColor: 'rgb(220, 252, 231)' } },
          ],
        },
      ],
    })
    const w = mount(CChatViews, { props: { views: [view] } })
    expect(w.find('[data-test-id="chat-view-status"]').attributes('style')).toContain(
      'background: rgb(220, 252, 231)',
    )
  })

  // TL;DR: a Record or User value is a chip: in a card the reply's chip with
  // its coloured status, in a table a compact one without it; a chip opens
  // what it names, not the row's record; an unreadable one names its kind,
  // never its ID.
  it('draws reference values as chips that open what they name', async () => {
    const refFields = [
      fields[0],
      { name: 'account', label: 'Account', kind: 'Record' },
      { name: 'owner', label: 'Owner', kind: 'User' },
    ]
    const rec = (id: string, account: string, owner: string) => ({
      recordID: id,
      values: [
        { name: 'name', value: `Deal ${id}` },
        { name: 'account', value: account },
        { name: 'owner', value: owner },
      ],
    })
    const extra = {
      fields: refFields,
      links: { '1': '/deal/1', '2': '/deal/2' },
      references: {
        '11': {
          url: '/account/11',
          status: 'Active',
          statusStyle: { backgroundColor: 'rgb(227, 244, 238)' },
        },
        '21': {},
      },
    }
    const refs = { '11': 'Northwind', '21': 'Maja Novak' }
    const pageOf = (records: object[]) =>
      parseResult({
        structuredContent: { records, refs },
        _meta: { [viewDataKey]: { ...lookupView(records).data, ...extra } },
      })

    const card = mount(CRecordLookupView, {
      props: { page: pageOf([rec('1', '11', '21')]) },
    })
    const account = card.find('[data-kind="compose:record"]')
    expect(account.element.tagName).toBe('A')
    expect(account.attributes('href')).toBe('/account/11')
    expect(account.find('[data-testid="link-chip-status"]').attributes('style')).toContain(
      'rgb(227, 244, 238)',
    )
    const owner = card.find('[data-kind="system:user"]')
    expect(owner.element.tagName).toBe('SPAN')
    expect(owner.text()).toBe('Maja Novak')

    const table = mount(CRecordLookupView, {
      props: { page: pageOf([rec('1', '11', '21'), rec('2', '12', '99')]) },
    })
    const chips = table.findAll('[data-testid="link-chip"]')
    expect(chips.every(c => c.classes('link-chip-compact'))).toBe(true)
    expect(table.find('[data-testid="link-chip-status"]').exists()).toBe(false)
    const unreadable = chips.filter(c => c.classes('link-chip-muted')).map(c => c.text())
    expect(unreadable).toHaveLength(2)
    expect(unreadable.join(' ')).not.toMatch(/12|99/)

    await table.find('a[data-kind="compose:record"]').trigger('click')
    expect(table.emitted('open')).toEqual([['/account/11']])
  })

  // TL;DR: a report grouped by a Record or User field names each group with
  // the lookup table's compact chip, in its table and its group tiles; a
  // chip opens what it names; one the reader may not read names its kind,
  // never its ID; the empty group stays text.
  it('draws reference groups as compact chips in the table and the tiles', async () => {
    const reportOf = (display: string) =>
      parseReport({
        structuredContent: {
          rows: [
            { dimension_0: '11', count: 4 },
            { dimension_0: '12', count: 3 },
            { dimension_0: '519', count: 1 },
            { dimension_0: '', count: 1 },
          ],
          refs: { '11': 'Northwind', '12': 'Sava Health' },
        },
        _meta: {
          [viewDataKey]: {
            module: { name: 'Opportunities' },
            dimension: { name: 'account', label: 'Account', kind: 'Record' },
            metrics: [{ key: 'count', aggregate: 'COUNT' }],
            display,
            references: { '11': { url: '/account/11' }, '12': {} },
          },
        },
      })

    const table = mount(CRecordReportView, { props: { report: reportOf('table') } })
    const cells = table.findAll('tbody tr').map(r => r.findAll('td')[0])
    const chips = table.findAll('[data-testid="link-chip"]')
    expect(chips).toHaveLength(3)
    expect(chips.every(c => c.classes('link-chip-compact'))).toBe(true)
    expect(chips[0].element.tagName).toBe('A')
    expect(chips[0].attributes('href')).toBe('/account/11')
    expect(chips[1].element.tagName).toBe('SPAN')
    expect(chips[1].text()).toBe('Sava Health')
    expect(chips[2].classes('link-chip-muted')).toBe(true)
    expect(cells[2].text()).not.toContain('519')
    expect(cells[3].find('[data-testid="link-chip"]').exists()).toBe(false)
    await chips[0].trigger('click')
    expect(table.emitted('open')).toEqual([['/account/11']])

    const tiles = mount(CRecordReportView, { props: { report: reportOf('metrics') } })
    const heads = tiles.findAll('[data-test-id="metric-group"]')
    expect(heads[0].find('a[data-testid="link-chip"]').attributes('href')).toBe('/account/11')
    expect(heads[2].find('.link-chip-muted').exists()).toBe(true)
    expect(heads[2].text()).not.toContain('519')
    await heads[0].find('a').trigger('click')
    expect(tiles.emitted('open')).toEqual([['/account/11']])
  })

  // TL;DR: one record of several that match is a table saying how many match,
  // "1 of 2" with a total and "1 shown · more match" without; the first in
  // the lookup's order stays a card.
  it('draws one record of several that match as a table that says so', () => {
    const one = (result: object, extra: object = {}) => {
      const view = lookupView([record('1', 'Helios')], extra)
      view.result = JSON.stringify({ records: [record('1', 'Helios')], ...result })
      return mount(CChatViews, { props: { views: [view] } })
    }

    const counted = one({ total: 2, nextPageCursor: 'more' })
    expect(counted.find('[data-test-id="chat-view-record"]').exists()).toBe(false)
    expect(counted.findAll('[data-test-id="chat-view-table"] tbody tr')).toHaveLength(1)
    expect(counted.find('[data-test-id="chat-view-count"]').text()).toBe('mcpApp.view.shownOf')

    const paged = one({ nextPageCursor: 'more' })
    expect(paged.find('[data-test-id="chat-view-table"]').exists()).toBe(true)
    expect(paged.find('[data-test-id="chat-view-count"]').text()).toBe('mcpApp.view.shownMore')

    const first = one({ total: 2, nextPageCursor: 'more' }, { sorted: true })
    expect(first.find('[data-test-id="chat-view-record"]').exists()).toBe(true)

    const only = one({ total: 1 })
    expect(only.find('[data-test-id="chat-view-record"]').exists()).toBe(true)
  })

  // TL;DR: records holding a location open on a map with a Map / Table
  // switch, the count moving to the footer with those left off the map; the
  // table writes a location as its two numbers.
  it('draws located records on a map that switches to a table', async () => {
    const located = (id: string, name: string, at?: [number, number]) => ({
      recordID: id,
      values: [
        { name: 'name', value: name },
        { name: 'stage', value: 'neg' },
        ...(at ? [{ name: 'location', value: JSON.stringify({ coordinates: at }) }] : []),
      ],
    })
    const view = lookupView(
      [
        located('1', 'Kras', [45.7097, 13.873]),
        located('2', 'Sava', [46.2389, 14.3556]),
        located('3', 'Mobile unit'),
      ],
      { fields: [...fields, { name: 'location', label: 'Location', kind: 'Geometry' }] },
    )
    const w = mount(CChatViews, { props: { views: [view] } })

    expect(w.find('[data-test-id="chat-view-map"]').exists()).toBe(true)
    expect(w.find('[data-test-id="chat-view-map-legend"]').text()).toBe('Negotiation')
    expect(w.find('[data-test-id="chat-view-mode-map"]').exists()).toBe(true)
    expect(w.find('[data-test-id="chat-view-source"]').text()).toContain(
      'mcpApp.view.shownOf · mcpApp.recordMap.unplaced ·',
    )
    expect(w.find('[data-pc-name="datatable"]').exists()).toBe(false)

    await w.find('[data-test-id="chat-view-mode-table"]').trigger('click')
    expect(w.find('[data-test-id="chat-view-map"]').exists()).toBe(false)
    const rows = w.findAll('[data-test-id="chat-view-table"] tbody tr').map(r => r.text())
    expect(rows[0]).toContain('45.7097, 13.873')
    expect(rows.join()).not.toContain('coordinates')
  })

  // TL;DR: without a location there is no map and no switch, and one
  // located record is a card with a map strip and no legend.
  it('keeps records without a location in a table, and strips a located card', () => {
    const plain = mount(CChatViews, {
      props: { views: [lookupView([record('1', 'Fleet renewal'), record('2', 'Clinic rollout')])] },
    })
    expect(plain.find('[data-test-id="chat-view-map"]').exists()).toBe(false)
    expect(plain.find('[data-test-id="chat-view-mode-map"]').exists()).toBe(false)
    expect(plain.find('[data-test-id="chat-view-count"]').exists()).toBe(true)

    const one = mount(CChatViews, {
      props: {
        views: [
          lookupView(
            [
              {
                recordID: '1',
                values: [
                  { name: 'name', value: 'Kras' },
                  { name: 'location', value: '{"coordinates":[45.7,13.87]}' },
                ],
              },
            ],
            { fields: [...fields, { name: 'location', label: 'Location', kind: 'Geometry' }] },
          ),
        ],
      },
    })
    expect(
      one.find('[data-test-id="chat-view-record"] [data-test-id="chat-view-map"]').exists(),
    ).toBe(true)
    expect(one.find('[data-test-id="chat-view-map-legend"]').exists()).toBe(false)
    expect(one.find('dl').text()).toContain('45.7, 13.87')
  })

  // TL;DR: a caller that draws no maps (an MCP Apps page) keeps the table
  // and its count, with the locations written out.
  it('keeps the table where no map is drawn', () => {
    const w = mount(CRecordLookupView, {
      props: {
        page: parseResult({
          structuredContent: {
            records: [
              {
                recordID: '1',
                values: [
                  { name: 'name', value: 'Kras' },
                  { name: 'location', value: '{"coordinates":[45.7,13.87]}' },
                ],
              },
              { recordID: '2', values: [{ name: 'name', value: 'Sava' }] },
            ],
          },
          _meta: {
            [viewDataKey]: {
              module: { name: 'Clinic sites' },
              fields: [fields[0], { name: 'location', label: 'Location', kind: 'Geometry' }],
            },
          },
        }),
      },
    })
    expect(w.find('[data-test-id="chat-view-map"]').exists()).toBe(false)
    expect(w.find('[data-test-id="chat-view-mode-map"]').exists()).toBe(false)
    expect(w.find('[data-test-id="chat-view-count"]').exists()).toBe(true)
    expect(w.find('tbody').text()).toContain('45.7, 13.87')
  })

  // TL;DR: a saved chart looked up is drawn as a report, titled by the chart,
  // from the figures its view names, and opens in its editor when linked.
  const chartView = (data: object, figures: object[]) => ({
    resource: VIEW_CHART,
    data: {
      module: { name: 'Opportunities' },
      dimension: fields[1],
      metrics: [{ key: 'sum_amount', field: 'amount', aggregate: 'SUM', label: 'Amount' }],
      chart: { name: 'Pipeline by stage' },
      ...data,
    },
    result: JSON.stringify({ chartID: '9', name: 'Pipeline by stage', figures }),
  })
  const figures = [
    { report: 0, note: 'the filter reads ${…} from the page or record the chart is placed on' },
    {
      report: 1,
      rows: [
        { dimension_0: 'Negotiation', count: 2, sum_amount: 185000 },
        { dimension_0: 'Won', count: 1, sum_amount: 92000 },
      ],
      total: 2,
      units: { amount: { prefix: '€' } },
    },
  ]

  it('draws a saved chart titled by its name, from the figures its view names', async () => {
    const opened = vi.spyOn(window, 'open').mockReturnValue(null)
    const w = mount(CChatViews, {
      props: {
        views: [
          chartView({ report: 1, chart: { name: 'Pipeline by stage', url: '/edit/9' } }, figures),
        ],
      },
      global: { stubs: { CChart: true } },
    })
    const view = w.find('[data-test-id="chat-view-report"]')
    expect(view.text()).toContain('Pipeline by stage')
    expect(view.text()).toContain('mcpApp.view.chart')
    expect(view.text()).not.toContain('Opportunities')
    expect(w.find('[data-test-id="chat-view-chart"]').exists()).toBe(true)

    await w.find('[data-test-id="chat-view-mode-table"]').trigger('click')
    const cells = w.findAll('[data-test-id="chat-view-report"] tbody tr')[0].findAll('td')
    expect(cells.map(c => c.text())).toEqual(['Negotiation', '€185,000'])

    await w.find('[data-test-id="chat-view-open-chart"]').trigger('click')
    expect(opened).toHaveBeenCalledWith('/edit/9', '_blank', 'noopener,noreferrer')
    opened.mockRestore()
  })

  it("opens a custom chart on its table, and links no editor it wasn't given", () => {
    const w = mount(CChatViews, {
      props: { views: [chartView({ report: 1, display: 'table' }, figures)] },
      global: { stubs: { CChart: true } },
    })
    expect(w.find('[data-test-id="chat-view-report"] tbody').text()).toContain('Negotiation')
    expect(w.find('[data-test-id="chat-view-chart"]').exists()).toBe(false)
    expect(w.find('[data-test-id="chat-view-open-chart"]').exists()).toBe(false)
  })

  it('draws nothing for a chart whose figures hold no rows', () => {
    const w = mount(CChatViews, { props: { views: [chartView({ report: 0 }, figures)] } })
    expect(w.find('[data-test-id="chat-view"]').exists()).toBe(false)
  })

  it('draws nothing for a lookup that found nothing', () => {
    const w = mount(CChatViews, { props: { views: [lookupView([])] } })
    expect(w.find('[data-test-id="chat-view"]').exists()).toBe(false)
  })
})

describe('CChatMessages views', () => {
  const messages = [
    { role: 'user', content: 'deals?' },
    { role: 'agent', content: 'Here.', views: [metricsView('a')] },
  ]
  const mountWith = (hideViews: boolean) =>
    mount(CChatMessages, {
      props: { messages, readonly: true, hideViews },
      global: { stubs: { CChatComposer: true } },
    })

  // TL;DR: an agent set not to show views answers in text only.
  it('draws a reply’s views unless the agent hides them', async () => {
    const [shown, hidden] = [mountWith(false), mountWith(true)]
    await vi.dynamicImportSettled()
    await flushPromises()
    expect(shown.find('[data-test-id="chat-views"]').exists()).toBe(true)
    expect(hidden.find('[data-test-id="chat-views"]').exists()).toBe(false)
  })
})

describe('CChatMessages link chips', () => {
  // TL;DR: a link into @Human in a reply is named for the reader and drawn as
  // a chip with its status; it still opens beside the chat.
  it('names the links in replies and draws them as chips', async () => {
    const href = `${window.location.origin}/compose/namespace/crm/admin/modules/1/records/2`
    const asked: string[][] = []
    const api = {
      aiConversationLinks: async ({ links }: { links: string[] }) => {
        asked.push(links)
        return {
          set: [
            {
              url: href,
              kind: 'compose:record',
              readable: true,
              label: 'Fleet renewal',
              status: 'Negotiation',
              statusStyle: { backgroundColor: '#fcebe2', textColor: '#c45a2b' },
            },
          ],
        }
      },
    }
    const w = mount(CChatMessages, {
      props: { messages: [{ role: 'agent', content: `Moved [it](${href}).` }], readonly: true },
      global: { stubs: { CChatComposer: true }, provide: { $SystemAPI: api } },
    })
    await new Promise(r => setTimeout(r, 0))
    await w.vm.$nextTick()

    expect(asked).toEqual([[href]])
    const chip = w.find('a.link-chip')
    expect(chip.find('.link-chip-label').text()).toBe('Fleet renewal')
    expect(chip.find('[data-testid="link-chip-status"]').text()).toBe('Negotiation')
    expect(chip.attributes('target')).toBe('_blank')
  })
})
