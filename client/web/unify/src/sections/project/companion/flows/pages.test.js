import { describe, expect, it } from 'vitest'
import { runSteps } from '../shell'
import flow, {
  applySteps,
  buildStep,
  chartPayload,
  createdPages,
  dashboardPayload,
  landingOrder,
  landingProblem,
  listPagePayload,
  rebaseDraft,
  recordPagePayload,
  resolve,
  reviewRows,
  seedDraft,
  toggleModule,
  toggleSkip,
  treeRows,
  welcomeBody,
  welcomePayload,
} from './pages'

// Echoes the key and its parameters, so assertions read what was asked for.
const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)
// Plain text for the titles the flow writes, so payload assertions read as pages.
const tt = (key, params = {}) => {
  const k = key.replace('project.console.companion.pages.', '')
  const titles = {
    'titles.record': `${params.module} Details`,
    'titles.allOf': `All ${params.module}`,
    'titles.dashboard': `${params.name} Dashboard`,
    'titles.welcome': 'Welcome',
    'titles.summary': 'Summary',
    'titles.total': `Total ${params.module}`,
    'titles.chart': `${params.module} by ${params.field}`,
    'welcome.intro': `This is ${params.name}.`,
    'welcome.lists': 'Find things here:',
  }
  return titles[k] ?? t(key, params)
}

const NS = '900'

const mod = (moduleID, name, fields = [], createdAt = `2026-01-0${moduleID.length}T00:00:00Z`) => ({
  moduleID,
  name,
  handle: name,
  createdAt,
  fields,
})

const student = () => mod('101', 'Student', [{ name: 'Name', label: 'Name', kind: 'String' }])
const assessment = () =>
  mod('202', 'Assessment', [
    { name: 'Score', label: 'Score', kind: 'Number' },
    { name: 'Status', label: 'Status', kind: 'Select' },
  ])

const page = (pageID, title, extra = {}) => ({
  pageID,
  namespaceID: NS,
  title,
  selfID: '0',
  moduleID: '0',
  weight: 0,
  visible: true,
  blocks: [],
  ...extra,
})

const listBlock = moduleID => ({ blockID: '1', kind: 'RecordList', options: { moduleID } })

// An in-memory namespace: pages and charts, IDs handed out in order, every
// call recorded; `failOn` makes a call by that title throw.
const fakeAPI = ({ pages = [], charts = [], failOn = '' } = {}) => {
  let seq = 1000
  const store = { pages: [...pages], charts: [...charts], calls: [] }
  return {
    store,
    async pageList() {
      store.calls.push(['pageList'])
      return { set: store.pages.map(p => ({ ...p })) }
    },
    async moduleList() {
      return { set: [] }
    },
    async pageCreate(payload) {
      store.calls.push(['pageCreate', payload.title])
      if (payload.title === failOn) throw new Error('refused')
      const made = { ...page(String(++seq), payload.title), ...payload, pageID: String(seq) }
      store.pages.push(made)
      return made
    },
    async chartList() {
      return { set: store.charts }
    },
    async chartCreate(payload) {
      store.calls.push(['chartCreate', payload.name])
      const made = { ...payload, chartID: String(++seq) }
      store.charts.push(made)
      return made
    },
    async pageReorder(args) {
      store.calls.push(['pageReorder', args.selfID, args.pageIDs])
      args.pageIDs.forEach((id, i) => {
        const p = store.pages.find(x => x.pageID === id)
        if (p) p.weight = i + 1
      })
      return true
    },
  }
}

const project = {
  name: 'School',
  meta: { description: 'Track how students do' },
  config: { namespaceID: NS },
}
const ctxFor = composeAPI => ({ project, composeAPI, t: tt })

const draftWith = (patch = {}, live = {}) => ({
  ...seedDraft({ modules: [student(), assessment()], pages: [], ...live }, {}, project),
  ...patch,
})

describe('seeding', () => {
  it('reads the modules in creation order with their first Select field, all ticked', () => {
    const d = seedDraft({ modules: [assessment(), student()], pages: [] }, {}, project)
    expect(d.modules).toEqual([
      { moduleID: '101', name: 'Student', select: null },
      { moduleID: '202', name: 'Assessment', select: { name: 'Status', label: 'Status' } },
    ])
    const r = resolve(d, tt)
    expect(r.picked.map(m => m.name)).toEqual(['Student', 'Assessment'])
    expect(r.name).toBe('School')
    expect(r.purpose).toBe('Track how students do')
    expect(r.landing).toBe('dashboard')
  })

  it('keeps earlier choices only for modules that still exist', () => {
    const d = seedDraft(
      { modules: [student()], pages: [] },
      { name: 'Grades', picked: ['101', '999'], skip: ['999'], landing: 'content' },
      project,
    )
    expect(d.picked).toEqual(['101'])
    expect(d.skip).toEqual([])
    expect(resolve(d, tt).name).toBe('Grades')
    expect(d.landing).toBe('content')
  })
})

describe('the plan', () => {
  it('pairs a list and a record page with every mapped subject, plus the landing', () => {
    const r = resolve(draftWith(), tt)
    expect(createdPages(r).map(p => [p.kind, p.title])).toEqual([
      ['list', 'Student'],
      ['record', 'Student Details'],
      ['list', 'Assessment'],
      ['record', 'Assessment Details'],
      ['dashboard', 'School Dashboard'],
    ])
  })

  it('skips what exists: a list by its RecordList or its title, a record page by module', () => {
    const pages = [
      page('1', 'Students', { blocks: [listBlock('101')] }),
      page('2', 'assessment'),
      page('3', 'Student page', { moduleID: '101', selfID: '1', visible: false }),
    ]
    const r = resolve(draftWith({}, { pages }), tt)
    expect(createdPages(r).map(p => p.title)).toEqual(['Assessment Details', 'School Dashboard'])
  })

  it('does not take a dashboard that lists a subject for its list page', () => {
    const dash = page('9', 'Other Dashboard', {
      blocks: [
        { blockID: '1', kind: 'Metric', options: {} },
        { ...listBlock('202'), blockID: '2' },
      ],
    })
    const r = resolve(draftWith({}, { pages: [dash] }), tt)
    expect(createdPages(r).map(p => p.title)).toContain('Assessment')
  })

  it('leaves a skipped or unticked subject without pages', () => {
    let d = draftWith()
    d = { ...d, ...toggleSkip(d, '101') }
    expect(createdPages(resolve(d, tt)).map(p => p.title)).toEqual([
      'Assessment',
      'Assessment Details',
      'School Dashboard',
    ])
    d = { ...d, ...toggleSkip(d, '101'), ...toggleModule(d, '202') }
    expect(createdPages(resolve(d, tt)).map(p => p.title)).toEqual([
      'Student',
      'Student Details',
      'School Dashboard',
    ])
  })

  it('adds no page for the busiest-list landing, and a Welcome page for content', () => {
    expect(createdPages(resolve(draftWith({ landing: 'list' }), tt)).map(p => p.kind)).toEqual([
      'list',
      'record',
      'list',
      'record',
    ])
    expect(createdPages(resolve(draftWith({ landing: 'content' }), tt)).pop().title).toBe('Welcome')
  })

  it('reuses a landing page that is already there', () => {
    const r = resolve(draftWith({}, { pages: [page('5', 'School Dashboard')] }), tt)
    expect(createdPages(r).some(p => p.kind === 'dashboard')).toBe(false)
  })

  it('needs a mapped subject for a dashboard or a list landing, not for content', () => {
    const none = { picked: [] }
    expect(landingProblem(resolve(draftWith({ ...none, landing: 'dashboard' }), tt))).toBe(
      'noSubjects',
    )
    expect(landingProblem(resolve(draftWith({ ...none, landing: 'list' }), tt))).toBe('noSubjects')
    expect(landingProblem(resolve(draftWith({ ...none, landing: 'content' }), tt))).toBe('')
  })

  it('charts the first subject on a dashboard only when it has a Select field', () => {
    expect(resolve(draftWith(), tt).chart).toBe(null)
    const firstAssessment = draftWith({ picked: ['202', '101'] })
    expect(
      resolve({ ...firstAssessment, ...toggleSkip(firstAssessment, '101') }, tt).chart?.name,
    ).toBe('Assessment')
  })
})

describe('payloads', () => {
  const m = { moduleID: '202', name: 'Assessment', select: { name: 'Status', label: 'Status' } }

  it('a list page is visible and top level, with a placed RecordList of the module', () => {
    expect(
      listPagePayload({
        namespaceID: NS,
        module: m,
        title: 'Assessment',
        blockTitle: 'All Assessment',
      }),
    ).toEqual({
      namespaceID: NS,
      selfID: '0',
      title: 'Assessment',
      visible: true,
      blocks: [
        {
          kind: 'RecordList',
          title: 'All Assessment',
          xywh: [0, 0, 48, 30],
          options: { moduleID: '202', fields: [], perPage: 20 },
          style: {},
        },
      ],
    })
  })

  it('a record page is hidden under its list, the module on the page, the Record block bare', () => {
    expect(
      recordPagePayload({
        namespaceID: NS,
        module: m,
        selfID: 77,
        title: 'Assessment Details',
        blockTitle: 'Assessment',
      }),
    ).toEqual({
      namespaceID: NS,
      selfID: '77',
      moduleID: '202',
      title: 'Assessment Details',
      visible: false,
      blocks: [
        { kind: 'Record', title: 'Assessment', xywh: [0, 0, 48, 30], options: {}, style: {} },
      ],
    })
  })

  it('a chart counts the module’s records by the Select field, as a doughnut', () => {
    expect(chartPayload({ namespaceID: NS, module: m, name: 'Assessment by Status' })).toEqual({
      namespaceID: NS,
      name: 'Assessment by Status',
      config: {
        reports: [
          {
            moduleID: '202',
            filter: '',
            dimensions: [{ field: 'Status', modifier: '(no grouping / buckets)', conditions: {} }],
            metrics: [{ field: 'count', type: 'doughnut' }],
          },
        ],
      },
    })
  })

  it('a dashboard has a count per subject and the first list, beside the chart when there is one', () => {
    const base = {
      namespaceID: NS,
      title: 'School Dashboard',
      summary: 'Summary',
      tiles: [
        { label: 'Total Assessment', moduleID: '202' },
        { label: 'Total Student', moduleID: 101 },
      ],
      list: { moduleID: '202', title: 'All Assessment' },
    }
    const withChart = dashboardPayload({
      ...base,
      chart: { chartID: 55, title: 'Assessment by Status' },
    })
    expect(withChart.blocks.map(b => [b.kind, b.xywh])).toEqual([
      ['Metric', [0, 0, 48, 20]],
      ['Chart', [0, 20, 24, 30]],
      ['RecordList', [24, 20, 24, 30]],
    ])
    expect(withChart.blocks[0].options.metrics[1]).toEqual({
      label: 'Total Student',
      moduleID: '101',
      metricField: 'count',
      operation: '',
      filter: '',
    })
    expect(withChart.blocks[1].options).toEqual({ chartID: '55' })
    const plain = dashboardPayload({ ...base, chart: null })
    expect(plain.blocks.map(b => [b.kind, b.xywh])).toEqual([
      ['Metric', [0, 0, 48, 20]],
      ['RecordList', [0, 20, 48, 30]],
    ])
    expect(plain).toMatchObject({ selfID: '0', visible: true })
  })

  it('a welcome page says what the application is for and names its lists, escaped', () => {
    const body = welcomeBody({
      intro: 'Grades <b>& more</b>',
      listsLead: 'Lists:',
      lists: ['Student', 'A&B'],
    })
    expect(body).toBe(
      '<p>Grades &lt;b&gt;&amp; more&lt;/b&gt;</p><p>Lists:</p><ul><li>Student</li><li>A&amp;B</li></ul>',
    )
    expect(welcomeBody({ intro: 'Hi', listsLead: 'Lists:', lists: [] })).toBe('<p>Hi</p>')
    expect(
      welcomePayload({ namespaceID: NS, title: 'Welcome', blockTitle: 'School', body }).blocks[0],
    ).toEqual({
      kind: 'Content',
      title: 'School',
      xywh: [0, 0, 48, 20],
      options: { body },
      style: {},
    })
  })

  it('orders the top level with the landing first, then what was there, then what was made', () => {
    const pages = [
      page('1', 'A', { weight: 1 }),
      page('2', 'B', { weight: 2 }),
      page('3', 'Child', { selfID: '1' }),
      page('8', 'New list'),
      page('9', 'Dashboard'),
    ]
    expect(landingOrder(pages, '9', ['8', '9'])).toEqual(['9', '1', '2', '8'])
    expect(landingOrder(pages, '2', [])).toEqual(['2', '8', '9', '1'])
  })
})

describe('the steps', () => {
  const at = (n, draft) => buildStep(n, { draft, set: () => {}, t })

  it('gates the first step on a name', () => {
    expect(at(1, draftWith()).gate).toBe(false)
    expect(at(1, draftWith({ name: '  ' })).gate).toBe(true)
  })

  it('offers only the Data Layer’s modules, and gates when there are none', () => {
    const s = at(2, draftWith())
    expect(s.kind).toBe('cards')
    expect(s.props.cards.map(c => [c.key, c.on])).toEqual([
      ['101', true],
      ['202', true],
    ])
    expect(s.props.add).toBeUndefined()
    const empty = at(2, seedDraft({ modules: [], pages: [] }, {}, project))
    expect(empty.gate).toBe(true)
    expect(empty.blurb).toContain('subjects.noneBlurb')
  })

  it('marks screens that exist and offers no toggle when both do', () => {
    const pages = [
      page('1', 'Student', { blocks: [listBlock('101')] }),
      page('2', 'Student Details', { moduleID: '101', selfID: '1' }),
    ]
    const rows = at(3, draftWith({}, { pages })).props.rows
    expect(rows[0]).toMatchObject({ key: '101', ok: true, toggle: '' })
    expect(rows[0].tag).toContain('screens.exists')
    expect(rows[1]).toMatchObject({ key: '202', ok: true, tag: '' })
    expect(rows[1].toggle).toContain('screens.leave')
  })

  it('draws the planned tree on steps 2 to 5', () => {
    expect(at(1, draftWith()).visual).toBeUndefined()
    for (const n of [2, 3, 4, 5]) expect(at(n, draftWith()).visual.kind).toBe('pageTree')
    const rows = treeRows(tt, resolve(draftWith(), tt))
    expect(rows.map(r => [r.name, r.depth])).toEqual([
      ['School Dashboard', 0],
      ['Student', 0],
      ['Student Details', 1],
      ['Assessment', 0],
      ['Assessment Details', 1],
    ])
  })

  it('gates the landing and the review when a dashboard has no subject', () => {
    expect(at(4, draftWith({ picked: [] })).gate).toBe(true)
    expect(at(5, draftWith({ picked: [] })).gate).toBe(true)
    expect(at(5, draftWith({ picked: [], landing: 'content' })).gate).toBe(false)
  })

  it('reviews the name, purpose, subjects, new screens and landing', () => {
    const rows = reviewRows(tt, resolve(draftWith(), tt))
    expect(rows.map(r => r.key)).toEqual(['name', 'purpose', 'subjects', 'screens', 'landing'])
    expect(rows[3].value).toContain('"count":5')
  })
})

describe('applying', () => {
  it('creates lists before their record pages, then the landing, then puts it first', async () => {
    const api = fakeAPI({ pages: [page('1', 'Old', { weight: 1 })] })
    const d = draftWith({}, { pages: [page('1', 'Old', { weight: 1 })] })
    const result = await runSteps(applySteps(d, ctxFor(api)))
    expect(result.ok).toBe(true)
    expect(api.store.calls.filter(c => c[0] === 'pageCreate').map(c => c[1])).toEqual([
      'Student',
      'Student Details',
      'Assessment',
      'Assessment Details',
      'School Dashboard',
    ])
    const byTitle = title => api.store.pages.find(p => p.title === title)
    expect(byTitle('Student Details').selfID).toBe(byTitle('Student').pageID)
    expect(byTitle('Assessment Details').selfID).toBe(byTitle('Assessment').pageID)
    const reorder = api.store.calls.find(c => c[0] === 'pageReorder')
    expect(reorder[1]).toBe('0')
    expect(reorder[2]).toEqual([
      byTitle('School Dashboard').pageID,
      '1',
      byTitle('Student').pageID,
      byTitle('Assessment').pageID,
    ])
    for (const p of api.store.pages.filter(p => p.blocks.length))
      for (const b of p.blocks)
        expect(b.xywh.length === 4 && b.xywh[2] > 0 && b.xywh[3] > 0).toBe(true)
  })

  it('creates the chart before the dashboard and points the Chart block at its ID', async () => {
    const api = fakeAPI()
    const d = draftWith({ picked: ['202'] })
    await runSteps(applySteps(d, ctxFor(api)))
    const chart = api.store.charts[0]
    expect(chart.name).toBe('Assessment by Status')
    const dash = api.store.pages.find(p => p.title === 'School Dashboard')
    expect(dash.blocks.find(b => b.kind === 'Chart').options.chartID).toBe(chart.chartID)
    expect(api.store.calls.findIndex(c => c[0] === 'chartCreate')).toBeLessThan(
      api.store.calls.findIndex(c => c[1] === 'School Dashboard'),
    )
  })

  it('lands on the first subject’s list page, existing or new, without a new page', async () => {
    const api = fakeAPI({ pages: [page('1', 'Old', { weight: 1 })] })
    const d = draftWith({ landing: 'list' }, { pages: [page('1', 'Old', { weight: 1 })] })
    await runSteps(applySteps(d, ctxFor(api)))
    const student = api.store.pages.find(p => p.title === 'Student')
    expect(api.store.calls.find(c => c[0] === 'pageReorder')[2][0]).toBe(student.pageID)
    expect(api.store.pages).toHaveLength(5)
  })

  it('writes a Welcome page naming the lists', async () => {
    const api = fakeAPI()
    await runSteps(applySteps(draftWith({ landing: 'content' }), ctxFor(api)))
    const welcome = api.store.pages.find(p => p.title === 'Welcome')
    expect(welcome.blocks[0].options.body).toBe(
      '<p>Track how students do</p><p>Find things here:</p><ul><li>Student</li><li>Assessment</li></ul>',
    )
  })

  it('makes nothing twice: a partial apply rebased and retried, then a full rerun', async () => {
    const api = fakeAPI({ failOn: 'Assessment' })
    const d = draftWith()
    const first = await runSteps(applySteps(d, ctxFor(api)))
    expect(first.ok).toBe(false)
    expect(first.applied.map(s => s.key)).toEqual(['list:101', 'record:101'])
    const rebased = flow.rebase(d, ctxFor(api), first)
    expect(rebaseDraft(d, first).pages.map(p => p.title)).toEqual(['Student', 'Student Details'])
    expect(createdPages(resolve(rebased, tt)).map(p => p.title)).toEqual([
      'Assessment',
      'Assessment Details',
      'School Dashboard',
    ])
    const ok = fakeAPI({ pages: api.store.pages })
    const retry = await runSteps(applySteps(rebased, ctxFor(ok)))
    expect(retry.ok).toBe(true)
    expect(ok.store.pages.map(p => p.title).sort()).toEqual(
      ['Assessment', 'Assessment Details', 'School Dashboard', 'Student', 'Student Details'].sort(),
    )
    const reseeded = seedDraft(
      { modules: [student(), assessment()], pages: ok.store.pages },
      rebased,
      project,
    )
    const again = applySteps(reseeded, ctxFor(ok))
    expect(again.map(s => s.type)).toEqual(['reorder'])
  })

  it('finds a page an earlier attempt made without answering instead of making it again', async () => {
    const api = fakeAPI({ pages: [page('5', 'Student', { blocks: [listBlock('101')] })] })
    const stale = draftWith()
    const result = await runSteps(applySteps(stale, ctxFor(api)))
    expect(result.ok).toBe(true)
    expect(api.store.pages.filter(p => p.title === 'Student')).toHaveLength(1)
    expect(api.store.pages.find(p => p.title === 'Student Details').selfID).toBe('5')
  })

  it('is offered on a draft with a namespace, and seeds from the namespace', async () => {
    expect(flow.available({ project, editable: true })).toBe(true)
    expect(flow.available({ project, editable: false })).toBe(false)
    expect(flow.available({ project: { config: { namespaceID: '0' } }, editable: true })).toBe(
      false,
    )
    const api = {
      moduleList: async () => ({ set: [student()] }),
      pageList: async () => ({ set: [page('1', 'Student', { blocks: [listBlock('101')] })] }),
    }
    const d = await flow.seed({ project, composeAPI: api })
    expect(d.pages[0]).toMatchObject({ pageID: '1', lead: '101' })
  })
})
