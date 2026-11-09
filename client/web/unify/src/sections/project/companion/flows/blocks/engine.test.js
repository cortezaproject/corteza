import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../../shell'
import {
  addedEarlier,
  applySteps,
  blockFlow,
  blockIssues,
  buildStep,
  gateOf,
  layoutDepth,
  layoutWithBlock,
  pageWithBlock,
  placement,
  rebaseDraft,
  resolve,
  resultNote,
  reviewRows,
  seedDraft,
} from './engine'
import { BLOCK_FLOWS, blockFlowFor, SPECS } from './index'
import content from './kinds/content'
import metric from './kinds/metric'
import record from './kinds/record'
import recordList from './kinds/recordList'
import recordRevisions from './kinds/recordRevisions'

// Echoes the key and its parameters, so assertions read what was asked for.
const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)

const NS = '900'
const project = { projectID: '1', config: { namespaceID: NS } }

const module = (moduleID, name, fields = [], revisions = false) => ({
  moduleID,
  name,
  handle: name,
  createdAt: `2026-01-0${moduleID.length}T00:00:00Z`,
  config: { recordRevisions: { enabled: revisions, ident: '' }, dal: { x: 1 } },
  fields,
})

const student = (revisions = false) =>
  module(
    '101',
    'Student',
    [
      { name: 'Name', label: 'Name', kind: 'String' },
      { name: 'Site', label: 'Site', kind: 'Url' },
      { name: 'Score', label: 'Score', kind: 'Number' },
    ],
    revisions,
  )
const course = () => module('2020', 'Course', [{ name: 'Title', label: 'Title', kind: 'String' }])

const page = (pageID, title, extra = {}) => ({
  pageID,
  namespaceID: NS,
  selfID: '0',
  moduleID: '0',
  title,
  handle: `h${pageID}`,
  description: 'about it',
  weight: 3,
  visible: true,
  labels: { a: 'b' },
  config: { buttons: { x: 1 } },
  meta: { m: 1 },
  updatedAt: '2026-09-01T00:00:00Z',
  blocks: [],
  ...extra,
})

const listBlock = { blockID: '11', kind: 'RecordList', title: 'All Student', xywh: [0, 0, 48, 30] }
const listPage = () =>
  page('500', 'Students', {
    blocks: [{ ...listBlock, options: { moduleID: '101' } }],
  })
const recordPage = () =>
  page('600', 'Student Details', {
    selfID: '500',
    moduleID: '101',
    visible: false,
    blocks: [{ blockID: '21', kind: 'Record', title: 'Student', xywh: [0, 0, 48, 30] }],
  })
const layoutOf = (p, blocks) => ({
  pageLayoutID: `9${p.pageID}`,
  namespaceID: NS,
  pageID: p.pageID,
  handle: 'primary',
  weight: 1,
  updatedAt: '2026-09-01T00:00:00Z',
  blocks: blocks || p.blocks.map(b => ({ blockID: b.blockID, xywh: b.xywh })),
})

const draftOn = (
  p,
  { modules = [student(), course()], pages = [listPage(), recordPage()], answers, layout } = {},
) => ({
  ...seedDraft({ page: p, layouts: [layout || layoutOf(p)], modules, pages }),
  ...(answers ? { answers } : {}),
})

// A compose API over one page and its primary layout, recording every call.
const fakeAPI = ({ p, layout, pages = [], modules = [] }) => {
  const state = { page: JSON.parse(JSON.stringify(p)), layout: JSON.parse(JSON.stringify(layout)) }
  let next = 7000
  const api = {
    state,
    pageRead: vi.fn(async () => JSON.parse(JSON.stringify(state.page))),
    pageList: vi.fn(async () => ({ set: pages })),
    pageLayoutList: vi.fn(async () => ({ set: [JSON.parse(JSON.stringify(state.layout))] })),
    pageUpdate: vi.fn(async payload => {
      state.page = {
        ...state.page,
        ...payload,
        blocks: payload.blocks.map(b =>
          b.blockID === '0' ? { ...b, blockID: String(next++) } : b,
        ),
      }
      return JSON.parse(JSON.stringify(state.page))
    }),
    pageLayoutUpdate: vi.fn(async payload => {
      state.layout = { ...state.layout, ...payload }
      return JSON.parse(JSON.stringify(state.layout))
    }),
    pageCreate: vi.fn(async payload => ({ ...payload, pageID: '8001' })),
    moduleRead: vi.fn(async ({ moduleID }) => modules.find(m => m.moduleID === moduleID)),
    moduleUpdate: vi.fn(async payload => payload),
  }
  return api
}

describe('the block flows', () => {
  it('registers one flow per spec, numbered as the design numbers them', () => {
    expect(BLOCK_FLOWS.map(f => [f.key, f.blockKind])).toEqual([
      ['6.3', 'AgentChat'],
      ['6.4', 'Automation'],
      ['6.5', 'Calendar'],
      ['6.6', 'Chart'],
      ['6.7', 'ChatbotInbox'],
      ['6.8', 'Comment'],
      ['6.9', 'Content'],
      ['6.10', 'File'],
      ['6.11', 'Geometry'],
      ['6.12', 'IFrame'],
      ['6.13', 'Metric'],
      ['6.14', 'Navigation'],
      ['6.15', 'Progress'],
      ['6.16', 'Record'],
      ['6.17', 'RecordList'],
      ['6.18', 'RecordOrganizer'],
      ['6.19', 'RecordRevisions'],
      ['6.21', 'Tabs'],
    ])
    expect(blockFlowFor('SocialFeed')).toBe(null)
    expect(blockFlowFor('Tabs').key).toBe('6.21')
    expect(blockFlowFor('Metric').key).toBe('6.13')
    for (const f of BLOCK_FLOWS) {
      expect(f.stage).toBe('build')
      expect(f.section).toBe('pages')
      expect(f.steps).toHaveLength(5)
      expect(f.available({ project, editable: true })).toBe(true)
      expect(f.available({ project, editable: false })).toBe(false)
      expect(f.available({ project: { config: { namespaceID: '0' } }, editable: true })).toBe(false)
    }
  })

  it('every spec names a first intent and only dependencies the engine knows', () => {
    for (const s of SPECS) {
      expect(s.intents.length).toBeGreaterThan(0)
      expect(typeof s.options).toBe('function')
      expect(typeof s.summary).toBe('function')
    }
  })
})

describe('seeding', () => {
  it('reads the page, what its primary layout places and every module and page', () => {
    const d = draftOn(listPage())
    expect(d.pageID).toBe('500')
    expect(d.page).toMatchObject({ pageID: '500', title: 'Students', moduleID: '', lead: '101' })
    expect(d.layout).toEqual({ pageLayoutID: '9500', handle: 'primary' })
    expect(d.placed).toEqual([
      { blockID: '11', kind: 'RecordList', title: 'All Student', x: 0, y: 0, w: 48, h: 30 },
    ])
    expect(d.seen).toEqual(['11'])
    expect(d.modules.map(m => [m.moduleID, m.revisions, m.fields.length])).toEqual([
      ['101', false, 3],
      ['2020', false, 1],
    ])
    expect(d.answers).toEqual({})
    expect(d.made).toEqual({})
  })

  it('keeps the answers given for the same page, not for another', () => {
    const earlier = { pageID: '500', answers: { body: 'Hello' } }
    const live = { page: listPage(), layouts: [layoutOf(listPage())], modules: [], pages: [] }
    expect(seedDraft(live, earlier).answers).toEqual({ body: 'Hello' })
    expect(seedDraft(live, { ...earlier, pageID: '600' }).answers).toEqual({})
  })

  it('remembers a block an earlier apply added but did not place, and only that', () => {
    const p = page('500', 'Students', {
      blocks: [{ ...listBlock }, { blockID: '77', kind: 'Content' }],
    })
    const layouts = [layoutOf(p, [{ blockID: '11', xywh: [0, 0, 48, 30] }])]
    const earlier = { pageID: '500', made: { blockID: '77' } }
    expect(seedDraft({ page: p, layouts }, earlier).made).toEqual({ blockID: '77' })
    const placedToo = [layoutOf(p)]
    expect(seedDraft({ page: p, layouts: placedToo }, earlier).made).toEqual({})
    expect(seedDraft({ page: p, layouts }, { ...earlier, pageID: '1' }).made).toEqual({})
  })
})

describe('resolving the answers', () => {
  it('starts from the size in the block list and the switch defaults', () => {
    const r = resolve(draftOn(listPage()), content, t)
    expect([r.a.w, r.a.h]).toEqual([24, 20])
    expect(r.a.bullets).toBe(true)
    expect(r.a.top).toBe(true)
    expect(r.a.intents).toEqual(['explain'])
    const m = resolve(draftOn(listPage()), metric, t)
    expect([m.a.w, m.a.h]).toEqual([12, 20])
  })

  it('lets a ticked intent seed answers, and an answer given win over both', () => {
    const seeded = resolve(
      draftOn(listPage(), { answers: { intents: ['register'] } }),
      recordList,
      t,
    )
    expect([seeded.a.create, seeded.a.importexport, seeded.a.open]).toEqual([false, false, true])
    const given = resolve(
      draftOn(listPage(), { answers: { intents: ['register'], create: true } }),
      recordList,
      t,
    )
    expect(given.a.create).toBe(true)
  })

  it('takes a width and a height only from the choices offered', () => {
    const r = resolve(draftOn(listPage(), { answers: { w: 36, h: 40 } }), content, t)
    expect([r.a.w, r.a.h]).toEqual([36, 40])
    const odd = resolve(draftOn(listPage(), { answers: { w: 30, h: 7 } }), content, t)
    expect([odd.a.w, odd.a.h]).toEqual([24, 20])
  })

  it('picks the module the page lists, then the first, for a block that reads one', () => {
    expect(resolve(draftOn(listPage()), metric, t).module.moduleID).toBe('101')
    const blank = page('700', 'Overview')
    expect(resolve(draftOn(blank), metric, t).module.moduleID).toBe('101')
    const chosen = resolve(draftOn(blank, { answers: { moduleID: '2020' } }), metric, t)
    expect(chosen.module.moduleID).toBe('2020')
  })
})

describe('placement', () => {
  it('goes under every block, at the left, when the bottom row is full', () => {
    const blocks = [
      { blockID: '1', xywh: [0, 0, 24, 30] },
      { blockID: '2', xywh: [24, 10, 24, 30] },
    ]
    expect(layoutDepth(blocks)).toBe(40)
    expect(placement(blocks, 12, 20, false)).toEqual([0, 40, 12, 20])
    expect(placement([], 24, 20, false)).toEqual([0, 0, 24, 20])
    expect(placement(blocks, 24, 20, true)).toEqual([0, 0, 24, 20])
  })

  it('goes beside the bottom row when it fits there', () => {
    const tiles = [
      { blockID: '1', xywh: [0, 0, 48, 30] },
      { blockID: '2', xywh: [0, 30, 12, 20] },
    ]
    expect(placement(tiles, 12, 20, false)).toEqual([12, 30, 12, 20])
    const full = [...tiles, { blockID: '3', xywh: [12, 30, 36, 20] }]
    expect(placement(full, 12, 20, false)).toEqual([0, 50, 12, 20])
    // A row that already reaches the right edge.
    const ragged = [
      { blockID: '1', xywh: [0, 0, 12, 20] },
      { blockID: '2', xywh: [24, 0, 24, 40] },
      { blockID: '3', xywh: [0, 30, 12, 10] },
    ]
    expect(placement(ragged, 12, 20, false)).toEqual([0, 40, 12, 20])
  })

  it('appends to the layout, or puts it first and moves the rest down by its height', () => {
    const layout = layoutOf(listPage())
    const end = layoutWithBlock(layout, '77', [0, 30, 24, 20], false)
    expect(end.blocks).toEqual([
      { blockID: '11', xywh: [0, 0, 48, 30] },
      { blockID: '77', xywh: [0, 30, 24, 20] },
    ])
    expect(end).toMatchObject({ pageLayoutID: '9500', pageID: '500', namespaceID: NS })
    expect(end.updatedAt).toBe(layout.updatedAt)
    const top = layoutWithBlock(layout, '77', [0, 0, 24, 20], true)
    expect(top.blocks).toEqual([
      { blockID: '77', xywh: [0, 0, 24, 20] },
      { blockID: '11', xywh: [0, 20, 48, 30] },
    ])
  })

  it('sends the whole page back with the new block last under ID 0', () => {
    const p = listPage()
    const payload = pageWithBlock(p, {
      kind: 'Content',
      title: 'Notes',
      xywh: [0, 30, 24, 20],
      options: { body: '<p>Hi</p>' },
    })
    expect(payload).toMatchObject({
      namespaceID: NS,
      pageID: '500',
      selfID: '0',
      title: 'Students',
      handle: 'h500',
      description: 'about it',
      weight: 3,
      visible: true,
      labels: { a: 'b' },
      config: { buttons: { x: 1 } },
      meta: { m: 1 },
      updatedAt: '2026-09-01T00:00:00Z',
    })
    expect(payload.blocks).toEqual([
      { ...listBlock, options: { moduleID: '101' } },
      {
        blockID: '0',
        kind: 'Content',
        title: 'Notes',
        xywh: [0, 30, 24, 20],
        options: { body: '<p>Hi</p>' },
        style: {},
        meta: {},
      },
    ])
  })

  it('finds what an earlier apply added: by its ID, else a new block of the kind and title', () => {
    const blocks = [
      { blockID: '11', kind: 'Content', title: 'Notes' },
      { blockID: '12', kind: 'Content', title: 'Notes' },
    ]
    expect(addedEarlier(blocks, { seen: ['11'], kind: 'Content', title: ' notes ' }).blockID).toBe(
      '12',
    )
    expect(addedEarlier(blocks, { seen: ['11', '12'], kind: 'Content', title: 'Notes' })).toBe(null)
    expect(
      addedEarlier(blocks, { seen: ['11', '12'], kind: 'Content', title: 'x', blockID: '11' })
        .blockID,
    ).toBe('11')
    expect(addedEarlier(blocks, { seen: [], kind: 'Metric', title: 'Notes' })).toBe(null)
  })
})

describe('the steps', () => {
  const set = vi.fn()

  it('step 1 offers the intents as cards, ticked from the answers', () => {
    const s = buildStep(content)(1, { draft: draftOn(listPage()), set, t })
    expect(s.kind).toBe('cards')
    expect(s.props.cards.map(c => [c.key, c.on, c.tone])).toEqual([
      ['explain', true, 'suggested'],
      ['rule', false, 'neutral'],
      ['divide', false, 'neutral'],
    ])
    expect(s.visual.kind).toBe('blockGrid')
    expect(s.visual.props.placed.at(-1)).toMatchObject({
      blockID: 'new',
      kind: 'Content',
      x: 0,
      y: 0,
    })
    s.on.toggle('rule')
    expect(set).toHaveBeenLastCalledWith({ answers: { intents: ['explain', 'rule'] } })
  })

  it('step 2 of a kind with no dependencies says so in two rows', () => {
    const s = buildStep(content)(2, { draft: draftOn(listPage()), set, t })
    expect(s.kind).toBe('checks')
    expect(s.props.rows.map(r => [r.key, r.ok])).toEqual([
      ['external', true],
      ['own', true],
    ])
    expect(s.gate).toBe(false)
  })

  it('step 3 has the kind fields, then width and height', () => {
    const s = buildStep(content)(3, { draft: draftOn(listPage()), set, t })
    expect(s.props.fields.map(f => f.key)).toEqual(['title', 'body', 'w', 'h'])
    expect(s.props.fields.find(f => f.key === 'w').options.map(o => o.value)).toEqual([
      12, 24, 36, 48,
    ])
    expect(s.props.fields.find(f => f.key === 'h').options.map(o => o.value)).toEqual([20, 30, 40])
    expect(s.gate).toBe(true)
    s.on.change('body', 'Hello')
    expect(set).toHaveBeenLastCalledWith({ answers: { body: 'Hello' } })
  })

  it('step 4 lists the switches with their inputs when on', () => {
    const s = buildStep(content)(4, { draft: draftOn(listPage()), set, t })
    expect(s.kind).toBe('switches')
    expect(s.props.switches.map(w => [w.key, w.on])).toEqual([
      ['bullets', true],
      ['top', true],
    ])
    s.on.toggle('top')
    expect(set).toHaveBeenLastCalledWith({ answers: { top: false } })
  })

  it('the review gates while the block would not work, and not once it would', () => {
    const empty = buildStep(content)(5, { draft: draftOn(listPage()), set, t })
    expect(empty.gate).toBe(true)
    expect(empty.gateNote).toBe('project.console.companion.blocks.kinds.Content.problems.body')
    const ok = buildStep(content)(5, {
      draft: draftOn(listPage(), { answers: { body: 'Hi' } }),
      set,
      t,
    })
    expect(ok.gate).toBe(false)
    expect(ok.visual.props.label).toBe(
      'project.console.companion.blocks.visual.withIt{"page":"Students","kind":"Content"}',
    )
    expect(ok.visual.props.chip).toBe(
      'project.console.companion.blocks.visual.parts{"count":2} · project.console.companion.blocks.visual.rows{"count":50}',
    )
    expect(ok.visual.props.placed.map(c => [c.blockID, c.y])).toEqual([
      ['11', 20],
      ['new', 0],
    ])
    expect(ok.props.rows.map(r => [r.key, r.step])).toEqual([
      ['what', 3],
      ['page', 1],
      ['intents', 1],
      ['setup', 3],
      ['can', 4],
      ['made', 2],
      ['outstanding', 2],
    ])
  })
})

describe('record pages only', () => {
  for (const spec of [record, recordRevisions]) {
    it(`${spec.kind} gates on a page with no module, from step 2 on`, () => {
      const d = draftOn(listPage())
      const r = resolve(d, spec, t)
      expect(r.blocked.map(b => b.key)).toEqual(['pageModule'])
      expect(r.options).toEqual({})
      for (const n of [2, 5]) {
        const s = buildStep(spec)(n, { draft: d, set: () => {}, t })
        expect(s.gate).toBe(true)
        expect(s.gateNote).toBe('project.console.companion.blocks.deps.pageModule.gate')
      }
      const on = resolve(draftOn(recordPage()), spec, t)
      expect(on.blocked).toEqual([])
      expect(on.pageModule.moduleID).toBe('101')
    })
  }

  it('hides a switch that only works on a record page elsewhere, and forces it off', async () => {
    const { default: iframe } = await import('./kinds/iframe')
    const d = draftOn(listPage(), { answers: { intents: ['fromRecord'] } })
    const r = resolve(d, iframe, t)
    expect(r.a.fromfield).toBe(false)
    const s = buildStep(iframe)(4, { draft: d, set: () => {}, t })
    expect(s.props.switches.map(w => w.key)).toEqual(['refresh'])
    const onRecord = resolve(
      draftOn(recordPage(), { answers: { intents: ['fromRecord'] } }),
      iframe,
      t,
    )
    expect(onRecord.a.fromfield).toBe(true)
  })
})

describe('applying', () => {
  const ctx = api => ({ project, composeAPI: api, t })

  it('writes the whole page with the block, then places it on the primary layout a row down', async () => {
    const p = listPage()
    const layout = layoutOf(p)
    const api = fakeAPI({ p, layout })
    const d = draftOn(p, { answers: { body: 'One\nTwo', title: 'Notes', top: false } })
    const result = await runSteps(applySteps(content)(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(result.applied.map(s => s.type)).toEqual(['block', 'layout'])
    const sent = api.pageUpdate.mock.calls[0][0]
    expect(sent.title).toBe('Students')
    expect(sent.handle).toBe('h500')
    expect(sent.blocks).toHaveLength(2)
    expect(sent.blocks[1]).toEqual({
      blockID: '0',
      kind: 'Content',
      title: 'Notes',
      xywh: [0, 30, 24, 20],
      options: { body: '<ul><li>One</li><li>Two</li></ul>' },
      style: {},
      meta: {},
    })
    expect(result.applied[0].value).toEqual({ pageID: '500', blockID: '7000' })
    const placed = api.pageLayoutUpdate.mock.calls[0][0]
    expect(placed.pageLayoutID).toBe('9500')
    expect(placed.updatedAt).toBe(layout.updatedAt)
    expect(placed.blocks).toEqual([
      { blockID: '11', xywh: [0, 0, 48, 30] },
      { blockID: '7000', xywh: [0, 30, 24, 20] },
    ])
  })

  it('at the top, moves every other block down by its height', async () => {
    const p = listPage()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    const d = draftOn(p, { answers: { body: 'Read me', bullets: false } })
    await runSteps(applySteps(content)(d, ctx(api)))
    expect(api.pageUpdate.mock.calls[0][0].blocks[1].xywh).toEqual([0, 0, 24, 20])
    expect(api.pageLayoutUpdate.mock.calls[0][0].blocks).toEqual([
      { blockID: '7000', xywh: [0, 0, 24, 20] },
      { blockID: '11', xywh: [0, 20, 48, 30] },
    ])
  })

  it('fails the block step when the response names no new block', async () => {
    const p = listPage()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    api.pageUpdate.mockImplementationOnce(async payload => ({
      ...payload,
      blocks: payload.blocks.slice(0, 1),
    }))
    const d = draftOn(p, { answers: { body: 'x' } })
    const result = await runSteps(applySteps(content)(d, ctx(api)))
    expect(result.ok).toBe(false)
    expect(result.failed.type).toBe('block')
    expect(api.pageLayoutUpdate).not.toHaveBeenCalled()
  })

  it('a retry after the layout failed places the block it added, and adds no second', async () => {
    const p = listPage()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    api.pageLayoutUpdate.mockRejectedValueOnce(new Error('offline'))
    const flow = blockFlow(content)
    const d = draftOn(p, { answers: { body: 'x', top: false } })
    const first = await runSteps(flow.applySteps(d, ctx(api)))
    expect(first.ok).toBe(false)
    expect(first.failed.type).toBe('layout')
    const rebased = flow.rebase(d, ctx(api), first)
    expect(rebased.made).toEqual({ blockID: '7000' })
    const second = await runSteps(flow.applySteps(rebased, ctx(api)))
    expect(second.ok).toBe(true)
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.state.page.blocks.filter(b => b.kind === 'Content')).toHaveLength(1)
    expect(api.state.layout.blocks.filter(b => b.blockID === '7000')).toHaveLength(1)
  })

  it('a retry after the page was written but the answer lost finds the block by kind and title', async () => {
    const p = listPage()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    const real = api.pageUpdate.getMockImplementation()
    api.pageUpdate.mockImplementationOnce(async payload => {
      await real(payload)
      throw new Error('gateway timeout')
    })
    const flow = blockFlow(content)
    const d = draftOn(p, { answers: { body: 'x', title: 'Notes' } })
    const first = await runSteps(flow.applySteps(d, ctx(api)))
    expect(first.failed.type).toBe('block')
    const second = await runSteps(flow.applySteps(flow.rebase(d, ctx(api), first), ctx(api)))
    expect(second.ok).toBe(true)
    expect(second.applied[0].value).toEqual({ pageID: '500', blockID: '7000', found: true })
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.state.page.blocks.filter(b => b.kind === 'Content')).toHaveLength(1)
  })

  it('stops with a readable error when the page has no layout', async () => {
    const p = listPage()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    api.pageLayoutList.mockResolvedValue({ set: [] })
    const result = await runSteps(
      applySteps(content)(draftOn(p, { answers: { body: 'x' } }), ctx(api)),
    )
    expect(result.ok).toBe(false)
    expect(result.error.message).toBe(
      'project.console.companion.blocks.apply.noLayout{"page":"Students"}',
    )
    expect(api.pageUpdate).not.toHaveBeenCalled()
  })
})

describe('a detail page with a list', () => {
  const blank = () => page('700', 'Overview')
  const ctx = api => ({ project, composeAPI: api, t })

  it('is there when any page carries the module, wherever it sits', () => {
    const r = resolve(draftOn(blank(), { pages: [recordPage()] }), recordList, t)
    const dep = r.deps.find(d => d.key === 'detailPage')
    expect([dep.ok, dep.canCreate]).toEqual([true, false])
    expect(
      applySteps(recordList)(draftOn(blank(), { pages: [recordPage()] }), ctx({})).map(s => s.type),
    ).toEqual(['block', 'layout'])
  })

  it('is created under the page, hidden, with its Record block, when none has the module', async () => {
    const p = blank()
    const api = fakeAPI({ p, layout: layoutOf(p, []), pages: [p] })
    const d = draftOn(p, { pages: [p] })
    const r = resolve(d, recordList, t)
    expect(r.deps.find(x => x.key === 'detailPage')).toMatchObject({
      ok: false,
      canCreate: true,
      staged: true,
    })
    const result = await runSteps(applySteps(recordList)(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(result.applied.map(s => s.type)).toEqual(['page', 'block', 'layout'])
    expect(api.pageCreate).toHaveBeenCalledWith({
      namespaceID: NS,
      selfID: '700',
      moduleID: '101',
      title: 'project.console.companion.pages.titles.record{"module":"Student"}',
      visible: false,
      blocks: [{ kind: 'Record', title: 'Student', xywh: [0, 0, 48, 30], options: {}, style: {} }],
    })
    expect(api.state.layout.blocks).toEqual([{ blockID: '7000', xywh: [0, 0, 48, 30] }])
  })

  it('is found at apply time when one appeared since the flow opened', async () => {
    const p = blank()
    const api = fakeAPI({ p, layout: layoutOf(p, []), pages: [p, recordPage()] })
    const result = await runSteps(applySteps(recordList)(draftOn(p, { pages: [p] }), ctx(api)))
    expect(result.ok).toBe(true)
    expect(api.pageCreate).not.toHaveBeenCalled()
    expect(result.applied[0].value.pageID).toBe('600')
  })

  it('is left alone when declined', () => {
    const p = blank()
    const d = draftOn(p, { pages: [p], answers: { stage: { detailPage: false } } })
    expect(applySteps(recordList)(d, ctx({})).map(s => s.type)).toEqual(['block', 'layout'])
    const rows = reviewRows(resolve(d, recordList, t))
    expect(rows.find(x => x.key === 'outstanding').value).toContain(
      'project.console.companion.blocks.kinds.RecordList.deps.detailPage.label',
    )
  })

  it('joins the draft once made, so a retry shows it as there', () => {
    const p = blank()
    const d = draftOn(p, { pages: [p] })
    const made = { ...recordPage(), pageID: '8001', selfID: '700' }
    const next = rebaseDraft(d, { applied: [{ type: 'page', value: made }] })
    expect(next.pages.map(x => [x.pageID, x.moduleID])).toEqual([
      ['700', ''],
      ['8001', '101'],
    ])
    expect(resolve(next, recordList, t).deps.find(x => x.key === 'detailPage').ok).toBe(true)
  })
})

describe('revisions with a history', () => {
  const ctx = api => ({ project, composeAPI: api, t })

  it('switches revisions on for the page module first, keeping the rest of its config', async () => {
    const p = recordPage()
    const api = fakeAPI({ p, layout: layoutOf(p), modules: [student(false)] })
    const d = draftOn(p, { modules: [student(false)] })
    const result = await runSteps(applySteps(recordRevisions)(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(result.applied.map(s => s.type)).toEqual(['module', 'block', 'layout'])
    const sent = api.moduleUpdate.mock.calls[0][0]
    expect(sent.config).toEqual({ recordRevisions: { enabled: true, ident: '' }, dal: { x: 1 } })
    expect(sent.fields).toHaveLength(3)
    expect(sent.name).toBe('Student')
  })

  it('writes nothing to a module already keeping revisions', async () => {
    const p = recordPage()
    const api = fakeAPI({ p, layout: layoutOf(p), modules: [student(true)] })
    const d = draftOn(p, { modules: [student(false)] })
    const result = await runSteps(applySteps(recordRevisions)(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(api.moduleUpdate).not.toHaveBeenCalled()
    const on = draftOn(p, { modules: [student(true)] })
    expect(applySteps(recordRevisions)(on, ctx(api)).map(s => s.type)).toEqual(['block', 'layout'])
  })

  it('names it in the result note', () => {
    const d = draftOn(recordPage(), { modules: [student(false)] })
    expect(resultNote(recordRevisions, d, t)).toBe(
      'project.console.companion.blocks.resultMade{"kind":"RecordRevisions","page":"Student Details","made":"project.console.companion.blocks.deps.revisions.made{\\"module\\":\\"Student\\"}"}',
    )
    const plain = draftOn(listPage(), { answers: { body: 'x' } })
    expect(resultNote(content, plain, t)).toBe(
      'project.console.companion.blocks.result{"kind":"Content","page":"Students"}',
    )
  })
})

describe("@Human's own block check", () => {
  it('finds what an empty block lacks', () => {
    expect(blockIssues('Content', { body: '' }).map(i => i.option)).toEqual(['body'])
    expect(blockIssues('RecordList', { moduleID: '' }).map(i => i.option)).toEqual(['moduleID'])
    expect(blockIssues('Metric', { metrics: [] }).map(i => i.option)).toEqual(['metrics'])
    expect(blockIssues('Content', { body: '<p>x</p>' })).toEqual([])
  })

  it('gates the review on it even when no answer is wrong', () => {
    const r = { ...resolve(draftOn(listPage(), { answers: { body: 'x' } }), content, t) }
    expect(gateOf(r)).toBe('')
    expect(
      gateOf({ ...r, issues: [{ option: 'body', labelKey: 'block.issue.contentBody' }] }),
    ).toBe('project.console.companion.blocks.invalid{"what":"block.issue.contentBody"}')
  })
})
