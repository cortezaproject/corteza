import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import CChatMessages from '../agent/CChatMessages.vue'
import CChatViews from './CChatViews.vue'
import { VIEW_RECORD_LOOKUP, VIEW_RECORD_REPORT, VIEW_SHOW } from './chatViews'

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
  result: JSON.stringify({ records, total: 42 }),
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

  // TL;DR: the assistant's own figures say so.
  it("marks the assistant's figures", () => {
    const w = mount(CChatViews, { props: { views: [metricsView('a')] } })
    expect(w.find('[data-test-id="chat-view-assistant"]').exists()).toBe(true)
  })

  // TL;DR: one record is a card with its status; several are a table that
  // opens the module's records.
  it('draws one record as a card and several as a table', () => {
    const one = mount(CChatViews, {
      props: { views: [lookupView([record('1', 'Fleet renewal')])] },
    })
    expect(one.find('[data-test-id="chat-view-record"]').exists()).toBe(true)
    expect(one.find('[data-test-id="chat-view-status"]').text()).toBe('Negotiation')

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
    const cells = w.findAll('[data-test-id="chat-view-table"] tbody tr')[0].findAll('td')
    expect(cells.map(c => c.classes().includes('text-end'))).toEqual([false, false, true])
  })

  // TL;DR: a report's switch is as small as the chip beside its title, and a
  // figure is titled by what it is rather than by its alias.
  it('heads a report with a small switch and readable figure titles', async () => {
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
    expect(mode.classes()).toContain('h-5')
    await mode.trigger('click')

    const heads = w.findAll('[data-test-id="chat-view-report"] th').map(h => h.text())
    expect(heads).toEqual(['Stage', 'mcpApp.recordReport.metric.SUM'])
    const cells = w.findAll('[data-test-id="chat-view-report"] tbody tr')[0].findAll('td')
    expect(cells.map(c => c.classes().includes('text-end'))).toEqual([false, true])
  })

  // TL;DR: one record is a card even when the lookup could page on, and its
  // values read by their field's options: a date with no time, an amount
  // with its prefix.
  it('draws one record as a card with its fields read by their options', () => {
    const view = lookupView([record('1', 'Fleet renewal')], {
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

  // TL;DR: a monthly figure names its month and says it rose from nothing.
  it('names the month of a figure and a rise from zero', () => {
    const report = {
      resource: VIEW_RECORD_REPORT,
      data: {
        module: { name: 'Opportunities' },
        bucket: 'MONTH',
        metrics: [{ key: 'count', aggregate: 'COUNT' }],
        display: 'metrics',
      },
      result: JSON.stringify({
        rows: [
          { dimension_0: '2026-07-01', count: 0 },
          { dimension_0: '2026-08-01', count: 5 },
        ],
      }),
    }
    const w = mount(CChatViews, { props: { views: [report] } })
    const tile = w.find('[data-test-id="metric-tile"]')
    expect(tile.text()).toContain('mcpApp.recordReport.count · August 2026')
    expect(tile.find('[data-test-id="metric-change"]').text()).toBe('▲ mcpApp.view.fromZero.MONTH')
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
      global: { stubs: { CChart: true } },
    })
    const [r, v] = w.findAllComponents({ name: 'CChart' }).map(c => c.props('chart'))

    expect(r.yAxis.minInterval).toBe(1)
    expect(r.xAxis.axisLabel.interval).toBe(0)
    expect(r.yAxis.axisLabel.hideOverlap).toBe(true)

    expect(v.yAxis.type).toBe('category')
    expect(v.yAxis.axisLabel).toMatchObject({ interval: 0, overflow: 'break' })
    expect(v.xAxis.type).toBe('value')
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
  it('draws a reply’s views unless the agent hides them', () => {
    expect(mountWith(false).find('[data-test-id="chat-views"]').exists()).toBe(true)
    expect(mountWith(true).find('[data-test-id="chat-views"]').exists()).toBe(false)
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
