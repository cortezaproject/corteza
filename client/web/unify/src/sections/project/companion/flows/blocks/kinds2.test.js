import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../../shell'
import { NEW_CHART } from './deps'
import {
  applySteps,
  blockIssues,
  buildStep,
  gateOf,
  rebaseDraft,
  resolve,
  seedDraft,
} from './engine'
import agentChat, { agentChoices } from './kinds/agentChat'
import automation, { manualTargets } from './kinds/automation'
import calendar, { NO_FIELD } from './kinds/calendar'
import chart from './kinds/chart'
import chatbotInbox, { chatbotChoices } from './kinds/chatbotInbox'
import comment from './kinds/comment'
import geometry from './kinds/geometry'
import navigation from './kinds/navigation'

// What the second batch of block kinds writes for a set of answers, what
// they read from the project, and what they refuse.

const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)

const NS = '900'
const project = { projectID: '1', meta: { short: 'Field Ops' }, config: { namespaceID: NS } }

const mod = (moduleID, name, fields) => ({
  moduleID,
  name,
  createdAt: `2026-01-0${moduleID.length}T00:00:00Z`,
  config: {},
  fields,
})
const visit = mod('101', 'Visit', [
  { name: 'Subject', label: 'Subject', kind: 'String' },
  { name: 'Contact', label: 'Contact email', kind: 'Email' },
  { name: 'Starts', label: 'Starts', kind: 'DateTime' },
  { name: 'Ends', label: 'Ends', kind: 'DateTime' },
  { name: 'Due', label: 'Due', kind: 'DateTime', options: { onlyDate: true } },
  { name: 'Where', label: 'Where', kind: 'Geometry' },
  { name: 'Status', label: 'Status', kind: 'Select' },
  { name: 'Score', label: 'Score', kind: 'Number' },
])
const note = mod('2020', 'Note', [
  { name: 'Body', label: 'Body', kind: 'String' },
  { name: 'Heading', label: 'Heading', kind: 'String' },
  { name: 'Visit', label: 'Visit', kind: 'Record', options: { moduleID: '101' } },
  { name: 'Other', label: 'Other', kind: 'Record', options: { moduleID: '303' } },
  { name: 'Files', label: 'Files', kind: 'File' },
])
const tally = mod('30303', 'Tally', [{ name: 'Count', label: 'Count', kind: 'Number' }])

const page = (pageID, title, extra = {}) => ({
  pageID,
  namespaceID: NS,
  selfID: '0',
  moduleID: '0',
  title,
  visible: true,
  blocks: [],
  ...extra,
})
const visits = page('500', 'Visits', {
  blocks: [{ blockID: '11', kind: 'RecordList', title: 'All', options: { moduleID: '101' } }],
})
const visitPage = page('600', 'Visit Details', { selfID: '500', moduleID: '101', visible: false })
const overview = page('700', 'Overview')
const hidden = page('710', 'Archive', { visible: false })
const child = page('720', 'Planning', { selfID: '700' })
const PAGES = [visits, visitPage, overview, hidden, child]

const draft = (
  p,
  answers = {},
  { modules = [visit, note, tally], pages = PAGES, live = {} } = {},
) => ({
  ...seedDraft({ page: p, layouts: [], modules, pages, live }),
  answers,
})
const R = (spec, p, answers, more) => resolve(draft(p, answers, more), spec, t)

const valid = (spec, options) => expect(blockIssues(spec.kind, options)).toEqual([])

const fieldOf = (r, key) => r.spec.fields(r).find(f => f.key === key)

const step = (spec, n, d) => buildStep(spec)(n, { draft: d, set: () => {}, t })

describe('AgentChat', () => {
  const provider = { llmProviderID: '5', config: { model: 'small' } }
  const agents = agentChoices(
    [
      { agentID: '1', status: 'active', meta: { short: 'Helper' } },
      { agentID: '2', status: 'inactive', meta: { short: 'Sleepy' } },
      {
        agentID: '3',
        status: 'active',
        handle: 'bare',
        execution: { model: { llmProviderID: '9' } },
      },
    ],
    [provider],
  )
  const live = { agents }

  it('reads which agents can answer: switched on, with a provider and a model', () => {
    expect(agents.map(a => [a.agentID, a.name, a.missing])).toEqual([
      ['1', 'Helper', []],
      ['2', 'Sleepy', ['inactive']],
      ['3', 'bare', ['model']],
    ])
    expect(agentChoices([{ agentID: '1', status: 'active' }], [])[0].missing).toEqual([
      'provider',
      'model',
    ])
  })

  it('binds the agent picked, and names the panel after it', () => {
    const r = R(agentChat, overview, {}, { live })
    expect(r.title).toBe(
      'project.console.companion.blocks.kinds.AgentChat.defaultTitle{"agent":"Helper"}',
    )
    expect(r.options).toEqual({ allowedAgentIDs: ['1'], defaultAgentID: '1', autoResume: true })
    valid(agentChat, r.options)
    expect(R(agentChat, overview, { resume: false }, { live }).options.autoResume).toBe(false)
  })

  it('lists the agents that cannot answer disabled, saying why, and never binds one', () => {
    const r = R(agentChat, overview, {}, { live })
    expect(fieldOf(r, 'agentID').options.map(o => [o.value, !!o.disabled])).toEqual([
      ['1', false],
      ['2', true],
      ['3', true],
    ])
    expect(fieldOf(r, 'agentID').options[1].label).toContain('missing.inactive')
    const forced = R(agentChat, overview, { agentID: '2' }, { live })
    expect(forced.options.allowedAgentIDs).toEqual([])
    expect(gateOf(forced)).toBe('project.console.companion.blocks.kinds.AgentChat.problems.agent')
  })

  it('gates at step 2 with a pointer to Build › Agents when none can answer', () => {
    const none = R(agentChat, overview, {}, { live: { agents: [agents[1]] } })
    expect(none.blocked.map(d => d.key)).toEqual(['agents'])
    expect(none.deps[0].value).toContain('agents.noneReady')
    expect(gateOf(none)).toBe('project.console.companion.blocks.kinds.AgentChat.deps.agents.gate')
    expect(R(agentChat, overview, {}, { live: { agents: [] } }).deps[0].value).toBe(
      'project.console.companion.blocks.kinds.AgentChat.deps.agents.none',
    )
    expect(step(agentChat, 2, draft(overview, {}, { live: { agents: [] } })).gate).toBe(true)
  })

  it('loads the project agents and the active providers', async () => {
    const systemAPI = {
      agentList: vi.fn(async () => ({ set: [{ agentID: '1', status: 'active' }] })),
      llmProviderList: vi.fn(async () => ({ set: [provider] })),
    }
    const live2 = await agentChat.load({ project, systemAPI })
    expect(systemAPI.agentList).toHaveBeenCalledWith({ projectID: '1', limit: 1000 })
    expect(systemAPI.llmProviderList).toHaveBeenCalledWith({ status: 'active' })
    expect(live2.agents[0].missing).toEqual([])
  })
  it('does not count a guard provider as one an agent can run on', async () => {
    const systemAPI = {
      agentList: vi.fn(async () => ({ set: [{ agentID: '1', status: 'active' }] })),
      llmProviderList: vi.fn(async () => ({ set: [{ ...provider, isGuard: true }] })),
    }
    const live2 = await agentChat.load({ project, systemAPI })
    expect(live2.agents[0].missing).not.toEqual([])
  })
})

describe('Automation', () => {
  const taqs = [
    {
      automationID: '41',
      enabled: true,
      meta: { short: 'Close visit' },
      triggers: [
        { handle: 'trigger_1', eventType: 'onManual', resourceType: 'compose:record' },
        { handle: 'trigger_2', eventType: 'onAfterCreate', resourceType: 'compose:record' },
      ],
    },
    {
      automationID: '42',
      enabled: true,
      handle: 'remind',
      triggers: [
        { handle: 'a', eventType: 'onManual', meta: { short: 'Now' } },
        { handle: 'b', eventType: 'onManual', meta: { short: 'Later' }, resourceType: 'system' },
      ],
    },
    {
      automationID: '43',
      enabled: false,
      meta: { short: 'Void' },
      triggers: [{ handle: 'm', eventType: 'onManual' }],
    },
    { automationID: '44', enabled: true, triggers: [{ handle: 'x', eventType: 'onInterval' }] },
  ]
  const targets = manualTargets(taqs)
  const live = { targets }

  it('finds every manual trigger of the project TAQs, as the button editor does', () => {
    expect(targets.map(x => [x.value, x.name, x.resourceType, x.enabled])).toEqual([
      ['41:trigger_1', 'Close visit', 'compose:record', true],
      ['42:a', 'remind (Now)', 'compose', true],
      ['42:b', 'remind (Later)', 'system', true],
      ['43:m', 'Void', 'compose', false],
    ])
  })

  it('writes one button that runs the TAQ by its trigger, labelled as typed', () => {
    const r = R(automation, overview, { label: ' Close it ' }, { live })
    expect(r.options).toEqual({
      buttons: [
        {
          label: 'Close it',
          variant: 'primary',
          enabled: true,
          automationID: '41',
          triggerHandle: 'trigger_1',
          resourceType: 'compose:record',
          scriptType: 'taq',
        },
      ],
      sealed: false,
      magnifyOption: '',
    })
    valid(automation, r.options)
    expect(r.title).toBe('')
  })

  it('labels the button with the TAQ until one is typed; destructive makes it a danger button', () => {
    expect(R(automation, overview, { target: '42:b' }, { live }).options.buttons[0].label).toBe(
      'remind (Later)',
    )
    const danger = R(automation, overview, { intents: ['destructive'], sealed: true }, { live })
    expect(danger.options.buttons).toHaveLength(1)
    expect(danger.options.buttons[0].variant).toBe('danger')
    expect(danger.options.sealed).toBe(true)
  })

  it('offers a switched-off TAQ disabled, and refuses an empty label', () => {
    const r = R(automation, overview, {}, { live })
    expect(fieldOf(r, 'target').options.find(o => o.value === '43:m').disabled).toBe(true)
    expect(R(automation, overview, { target: '43:m' }, { live }).options.buttons).toEqual([])
    expect(R(automation, overview, { label: '  ' }, { live }).problems.map(p => p.key)).toEqual([
      'label',
    ])
    expect(step(automation, 3, draft(overview, {}, { live })).props.notes).toEqual([
      'project.console.companion.blocks.kinds.Automation.workflows',
    ])
  })

  it('gates with a pointer to Build › Automations when nothing manual can run', () => {
    const off = R(automation, overview, {}, { live: { targets: [targets[3]] } })
    expect(off.blocked[0].key).toBe('automations')
    expect(off.blocked[0].where).toBe(
      'project.console.companion.blocks.kinds.Automation.deps.automations.where',
    )
    expect(R(automation, overview, {}, { live: { targets: [] } }).blocked).toHaveLength(1)
  })

  it('loads the project TAQs, switched-off ones too', async () => {
    const automationAPI = { ngAutomationList: vi.fn(async () => ({ set: taqs })) }
    const loaded = await automation.load({ project, automationAPI })
    expect(automationAPI.ngAutomationList).toHaveBeenCalledWith({
      projectID: '1',
      disabled: 1,
      limit: 1000,
    })
    expect(loaded.targets).toHaveLength(4)
  })
})

describe('Calendar', () => {
  it('picks a module with a date field, and offers the others disabled', () => {
    const r = R(calendar, overview, {}, { modules: [tally, visit] })
    expect(r.module.moduleID).toBe('101')
    expect(fieldOf(r, 'moduleID').options.map(o => [o.value, !!o.disabled])).toEqual([
      ['101', false],
      ['30303', true],
    ])
    expect(
      R(calendar, overview, { moduleID: '30303' }, { modules: [tally, visit] }).module.moduleID,
    ).toBe('101')
  })

  it('writes a record feed with its module inside the feed options', () => {
    const r = R(calendar, overview, { endField: 'Ends', titleField: 'Contact', view: 'week' })
    expect(r.options).toEqual({
      defaultView: 'timeGridWeek',
      feeds: [
        {
          resource: 'compose:record',
          startField: 'Starts',
          endField: 'Ends',
          titleField: 'Contact',
          allDay: false,
          options: { moduleID: '101', color: '#09344E', prefilter: '' },
        },
      ],
      header: {
        hide: false,
        hidePrevNext: false,
        hideToday: false,
        hideTitle: false,
        views: ['dayGridMonth', 'timeGridWeek', 'timeGridDay', 'listMonth'],
      },
      locale: 'en-gb',
      refreshRate: 0,
      showRefresh: false,
      magnifyOption: '',
      eventDisplayOption: 'sameTab',
    })
    valid(calendar, r.options)
  })

  it('offers date fields for the dates and text fields for the title; a date-only start is all day', () => {
    const r = R(calendar, overview, { startField: 'Due', titleField: NO_FIELD })
    expect(fieldOf(r, 'startField').options.map(o => o.value)).toEqual(['Starts', 'Ends', 'Due'])
    expect(fieldOf(r, 'endField').options.map(o => o.value)).toEqual([NO_FIELD, 'Starts', 'Ends'])
    expect(fieldOf(r, 'titleField').options.map(o => o.value)).toEqual([
      NO_FIELD,
      'Subject',
      'Contact',
    ])
    expect(r.options.feeds[0]).toMatchObject({ startField: 'Due', titleField: '', allDay: true })
    expect(r.options.feeds[0].endField).toBe('')
  })

  it('maps the views and the header switches', () => {
    expect(R(calendar, overview, { view: 'day' }).options.defaultView).toBe('timeGridDay')
    expect(R(calendar, overview, { intents: ['load'] }).options.defaultView).toBe('timeGridWeek')
    const bare = R(calendar, overview, { prevnext: false, today: false }).options.header
    expect([bare.hidePrevNext, bare.hideToday]).toEqual([true, true])
  })

  it('gates when no module has a date field', () => {
    const r = R(calendar, overview, {}, { modules: [tally] })
    expect(r.module).toBe(null)
    expect(gateOf(r)).toBe('project.console.companion.blocks.kinds.Calendar.deps.modules.gate')
    expect(gateOf(R(calendar, overview, {}, { modules: [] }))).toBe(
      'project.console.companion.blocks.deps.modules.gate',
    )
  })
})

describe('Chart', () => {
  const charts = [{ chartID: '77', name: 'Visits by status', moduleID: '101' }]

  it('shows a chart picked; a click opens the list of its module on the page', () => {
    const r = R(chart, visits, {}, { live: { charts } })
    expect(r.title).toBe('Visits by status')
    expect(r.options).toEqual({
      chartID: '77',
      refreshRate: 0,
      showRefresh: false,
      magnifyOption: '',
      liveFilterEnabled: false,
      drillDown: { enabled: true, blockID: '11', recordListOptions: { fields: [] } },
    })
    valid(chart, r.options)
    expect(r.deps[0].ok).toBe(true)
  })

  it('opens segments in a window of their own with no list of its module here', () => {
    const r = R(chart, overview, { livefilter: true }, { live: { charts } })
    expect(r.options.drillDown).toEqual({
      enabled: true,
      blockID: '',
      recordListOptions: { fields: [] },
    })
    expect(r.options.liveFilterEnabled).toBe(true)
    expect(r.spec.notes(r)).toEqual(['project.console.companion.blocks.kinds.Chart.drillModal'])
    expect(R(chart, visits, { drill: false }, { live: { charts } }).options.drillDown.enabled).toBe(
      false,
    )
  })

  it('sets a new chart up with the block when there is none, counting by a Select field', async () => {
    const p = overview
    const d = draft(p, {}, { live: { charts: [] } })
    const r = resolve(d, chart, t)
    expect(r.a.chartID).toBe(NEW_CHART)
    expect(r.module.moduleID).toBe('101')
    expect(r.deps[0]).toMatchObject({ ok: false, canCreate: true, staged: true, blocks: false })
    expect(gateOf(r)).toBe('')
    const composeAPI = {
      chartList: vi.fn(async () => ({ set: [] })),
      chartCreate: vi.fn(async payload => ({ ...payload, chartID: '88' })),
      pageRead: vi.fn(async () => JSON.parse(JSON.stringify(p))),
      pageLayoutList: vi.fn(async () => ({
        set: [
          { pageLayoutID: '9', namespaceID: NS, pageID: p.pageID, handle: 'primary', blocks: [] },
        ],
      })),
      pageUpdate: vi.fn(async payload => ({
        ...payload,
        blocks: payload.blocks.map(b => ({ ...b, blockID: '7000' })),
      })),
      pageLayoutUpdate: vi.fn(async x => x),
    }
    const result = await runSteps(applySteps(chart)(d, { project, composeAPI, t }))
    expect(result.ok).toBe(true)
    expect(result.applied.map(s => s.type)).toEqual(['chart', 'block', 'layout'])
    expect(composeAPI.chartCreate).toHaveBeenCalledWith({
      namespaceID: NS,
      name: 'project.console.companion.blocks.kinds.Chart.newName{"module":"Visit","field":"Status"}',
      config: {
        reports: [
          {
            moduleID: '101',
            filter: '',
            dimensions: [{ field: 'Status', modifier: '(no grouping / buckets)', conditions: {} }],
            metrics: [{ field: 'count', type: 'doughnut' }],
          },
        ],
      },
    })
    const block = composeAPI.pageUpdate.mock.calls[0][0].blocks[0]
    expect(block.options.chartID).toBe('88')
    expect(block.title).toContain('Chart.newName')
    const next = rebaseDraft(d, result)
    expect(next.live.charts.map(c => [c.chartID, c.moduleID])).toEqual([['88', '101']])
  })

  it('finds a chart of the same name at apply time instead of making a second', async () => {
    const d = draft(overview, {}, { live: { charts: [] } })
    const r = resolve(d, chart, t)
    const name = r.deps[0].made.match(/"name":"(.*)"\}$/)[1].replace(/\\"/g, '"')
    const composeAPI = {
      chartList: vi.fn(async () => ({ set: [{ chartID: '99', name }] })),
      chartCreate: vi.fn(),
    }
    const [first] = applySteps(chart)(d, { project, composeAPI, t })
    expect((await first.run()).chartID).toBe('99')
    expect(composeAPI.chartCreate).not.toHaveBeenCalled()
  })

  it('gates when no chart exists and none can be set up, or the new one is declined', () => {
    const none = R(chart, overview, {}, { modules: [tally], live: { charts: [] } })
    expect(gateOf(none)).toBe('project.console.companion.blocks.kinds.Chart.deps.chart.gate')
    const declined = R(chart, overview, { stage: { chart: false } }, { live: { charts: [] } })
    expect(gateOf(declined)).toBe('project.console.companion.blocks.kinds.Chart.deps.chart.gateOff')
  })

  it('offers the charts, then a new one, and the module and field only for a new one', () => {
    const r = R(chart, overview, {}, { live: { charts } })
    expect(fieldOf(r, 'chartID').options.map(o => o.value)).toEqual(['77', NEW_CHART])
    expect(r.spec.fields(r).map(f => f.key)).toEqual(['chartID', 'title'])
    const n = R(
      chart,
      overview,
      { chartID: NEW_CHART },
      { modules: [tally, visit], live: { charts } },
    )
    expect(n.spec.fields(n).map(f => f.key)).toEqual([
      'chartID',
      'moduleID',
      'selectField',
      'title',
    ])
    expect(fieldOf(n, 'selectField').options.map(o => o.value)).toEqual(['Status'])
    expect(fieldOf(n, 'moduleID').options.find(o => o.value === '30303').disabled).toBe(true)
  })
})

describe('ChatbotInbox', () => {
  const chatbots = chatbotChoices([
    { chatbotID: '61', name: 'Front desk', enabled: true },
    { chatbotID: '62', handle: 'night', enabled: false },
  ])
  const live = { chatbots }

  it('maps the status choices onto the conversation states', () => {
    const of = status => R(chatbotInbox, overview, { status }, { live }).options.statusFilter
    expect(of('open')).toEqual(['handoff_requested', 'handoff_active'])
    expect(of('pending')).toEqual(['handoff_requested', 'handoff_active', 'active'])
    expect(of('everything')).toEqual(['handoff_requested', 'handoff_active', 'active', 'closed'])
  })

  it('writes the chatbot and every option', () => {
    const r = R(chatbotInbox, overview, {}, { live })
    expect(r.options).toEqual({
      chatbotIDs: ['61'],
      statusFilter: ['handoff_requested', 'handoff_active'],
      refreshRate: 5,
      showRefresh: false,
      autoOpenFirst: true,
      showFilter: true,
    })
    valid(chatbotInbox, r.options)
    const review = R(chatbotInbox, overview, { intents: ['review'] }, { live })
    expect([review.options.statusFilter.length, review.options.autoOpenFirst]).toEqual([4, false])
  })

  it('lets a switched-off chatbot be picked, and says its inbox stays empty', () => {
    const r = R(chatbotInbox, overview, { chatbotID: '62' }, { live })
    expect(r.options.chatbotIDs).toEqual(['62'])
    expect(fieldOf(r, 'chatbotID').options.every(o => !o.disabled)).toBe(true)
    expect(r.spec.notes(r)[0]).toContain('ChatbotInbox.offNote')
    expect(r.problems).toEqual([])
  })

  it('gates with a pointer to Build › Chatbots when the project has none', () => {
    const r = R(chatbotInbox, overview, {}, { live: { chatbots: [] } })
    expect(gateOf(r)).toBe('project.console.companion.blocks.kinds.ChatbotInbox.deps.chatbots.gate')
  })
})

describe('Comment', () => {
  it('on a record page, keeps notes in a module that points at it, tied by that field', () => {
    const r = R(comment, visitPage)
    expect(r.module.moduleID).toBe('2020')
    expect(fieldOf(r, 'referenceField').options.map(o => o.value)).toEqual(['Visit'])
    expect(r.options).toEqual({
      moduleID: '2020',
      filter: '',
      titleField: '',
      contentField: 'Body',
      replyField: '',
      referenceField: 'Visit',
      sortDirection: 'desc',
      refreshRate: 0,
      showRefresh: false,
      magnifyOption: '',
      attachmentField: 'Files',
      reactionsField: '',
    })
    valid(comment, r.options)
  })

  it('newest first is ascending in Human', () => {
    expect(R(comment, visitPage, { newest: true }).options.sortDirection).toBe('asc')
    expect(R(comment, visitPage, { newest: false }).options.sortDirection).toBe('desc')
  })

  it('offers only text fields for the note and its heading', () => {
    const r = R(comment, visitPage, { titleField: 'Heading' })
    expect(fieldOf(r, 'contentField').options.map(o => o.value)).toEqual(['Body', 'Heading'])
    expect(fieldOf(r, 'titleField').options.map(o => o.value)).toEqual(['-', 'Heading'])
    expect(r.options.titleField).toBe('Heading')
    expect(fieldOf(r, 'moduleID').options.find(o => o.value === '30303').disabled).toBe(true)
  })

  it('refuses a module with no Record field pointing at the record page', () => {
    const r = R(comment, visitPage, { moduleID: '101' })
    expect(r.problems.map(p => [p.key, p.step])).toEqual([['referenceField', 3]])
    expect(r.options.referenceField).toBe('')
    const attach = R(comment, visitPage, { moduleID: '101', attach: true })
    expect(attach.problems.map(p => [p.key, p.step])).toEqual([
      ['referenceField', 3],
      ['attachmentField', 4],
    ])
  })

  it('elsewhere, writes no reference and says every note is in one thread', () => {
    const r = R(comment, overview)
    expect(r.spec.fields(r).map(f => f.key)).not.toContain('referenceField')
    expect(r.options.referenceField).toBe('')
    expect(r.spec.notes(r)).toEqual(['project.console.companion.blocks.kinds.Comment.oneThread'])
    expect(r.problems).toEqual([])
  })

  it('starts attachments off for a module with no file field', () => {
    const r = R(comment, overview, { moduleID: '101' })
    expect(r.a.attach).toBe(false)
    expect(r.options.attachmentField).toBe('')
  })
})

describe('Geometry', () => {
  it('writes a record feed of the Geometry field, its module inside the feed options', () => {
    const r = R(geometry, overview, { search: false })
    expect(r.options).toEqual({
      defaultView: '',
      center: [35, -30],
      feeds: [
        {
          resource: 'compose:record',
          titleField: 'Subject',
          geometryField: 'Where',
          displayMarker: true,
          displayPolygon: false,
          options: { moduleID: '101', color: '#09344E', prefilter: '' },
        },
      ],
      zoomStarting: 2,
      zoomMin: 1,
      zoomMax: 18,
      bounds: null,
      lockBounds: false,
      refreshRate: 0,
      showRefresh: false,
      magnifyOption: '',
      displayOption: 'sameTab',
      hideGeoSearch: true,
    })
    valid(geometry, r.options)
    expect(R(geometry, overview).options.hideGeoSearch).toBe(false)
  })

  it('offers only Geometry fields to place by, and text fields to name by', () => {
    const r = R(geometry, overview)
    expect(fieldOf(r, 'geometryField').options.map(o => o.value)).toEqual(['Where'])
    expect(fieldOf(r, 'titleField').options.map(o => o.value)).toEqual(['-', 'Subject', 'Contact'])
  })

  it('draws areas for coverage, and refuses drawing nothing', () => {
    const area = R(geometry, overview, { intents: ['coverage'] }).options.feeds[0]
    expect([area.displayMarker, area.displayPolygon]).toEqual([false, true])
    const nothing = R(geometry, overview, { marker: false, polygon: false })
    expect(nothing.problems.map(p => [p.key, p.step])).toEqual([['marker', 4]])
  })

  it('gates when no module has a Geometry field', () => {
    expect(gateOf(R(geometry, overview, {}, { modules: [note] }))).toBe(
      'project.console.companion.blocks.kinds.Geometry.deps.modules.gate',
    )
  })
})

describe('Navigation', () => {
  const live = { projectName: 'Field Ops' }
  const items = r => r.options.navigationItems
  const compose = (label, pageID, displaySubPages = false) => ({
    type: 'compose',
    options: {
      enabled: true,
      textColor: '',
      backgroundColor: '',
      item: {
        label,
        url: '',
        target: 'sameTab',
        delimiter: false,
        pageID,
        pageLayoutID: '',
        moduleID: '',
        displaySubPages,
        align: 'bottom',
        dropdown: { items: [] },
      },
    },
  })

  it('links the top-level menu pages after the project name, never a record page', () => {
    const r = R(navigation, overview, {}, { live })
    expect(items(r)[0]).toMatchObject({
      type: 'text-section',
      options: { item: { label: 'Field Ops', pageID: '' } },
    })
    expect(items(r).slice(1)).toEqual([compose('Visits', '500'), compose('Overview', '700')])
    expect(r.options.display).toEqual({ appearance: 'tabs', alignment: 'left', justify: 'none' })
    valid(navigation, r.options)
  })

  it('links every menu page, or the ones picked', () => {
    const every = R(navigation, overview, { items: 'visible', brand: '' }, { live })
    expect(items(every).map(i => i.options.item.pageID)).toEqual(['500', '700', '720'])
    const picked = R(navigation, overview, { items: 'picked', pageIDs: ['710', '600'] }, { live })
    expect(items(picked).map(i => i.options.item.pageID)).toEqual(['', '710'])
    expect(fieldOf(picked, 'pageIDs').options.map(o => o.value)).toEqual([
      '500',
      '700',
      '710',
      '720',
    ])
  })

  it('with the dropdown on, a page with pages under it lists them, and they leave the bar', () => {
    const r = R(navigation, overview, { items: 'visible', dropdown: true, brand: '' }, { live })
    expect(items(r)).toEqual([compose('Visits', '500'), compose('Overview', '700', true)])
  })

  it('links out to a web address when asked', () => {
    const r = R(
      navigation,
      overview,
      { intents: ['menu', 'external'], linkUrl: 'https://example.org', linkLabel: 'Help' },
      { live },
    )
    expect(items(r).at(-1)).toMatchObject({
      type: 'url',
      options: { item: { label: 'Help', url: 'https://example.org', target: 'newTab' } },
    })
    const bad = R(navigation, overview, { intents: ['external'], linkUrl: 'example' }, { live })
    expect(bad.problems.map(p => p.key)).toEqual(['linkUrl'])
  })

  it('gates with fewer than two pages to link, and refuses an empty pick', () => {
    const one = R(navigation, overview, {}, { pages: [overview, visitPage], live })
    expect(gateOf(one)).toBe('project.console.companion.blocks.kinds.Navigation.deps.pages.gate')
    const empty = R(navigation, overview, { items: 'picked' }, { live })
    expect(gateOf(empty)).toBe('project.console.companion.blocks.kinds.Navigation.problems.picked')
  })

  it('names the bar after the project, read when it opens', () => {
    expect(navigation.load({ project })).toEqual({ projectName: 'Field Ops' })
    expect(R(navigation, overview, {}, { live }).a.brand).toBe('Field Ops')
  })
})

describe('the module facts the kinds read', () => {
  it('keep where a Record field points and whether a date has a time', () => {
    const d = draft(overview)
    const n = d.modules.find(m => m.moduleID === '2020')
    expect(n.fields.find(f => f.name === 'Visit').target).toBe('101')
    expect(d.modules[0].fields.find(f => f.name === 'Due').dateOnly).toBe(true)
    expect(draft(visits).lists).toEqual([{ blockID: '11', title: 'All', moduleID: '101' }])
  })
})
