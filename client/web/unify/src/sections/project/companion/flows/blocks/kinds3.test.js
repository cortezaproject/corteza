import { afterEach, describe, expect, it, vi } from 'vitest'
import { runSteps } from '../../shell'
import {
  blockFlow,
  blockIssues,
  buildStep,
  gateOf,
  gridVisual,
  placeParts,
  resolve,
  reviewRows,
  seedDraft,
} from './engine'
import file, { withFiles } from './kinds/file'
import recordOrganizer, { columnWidth, groupsKey } from './kinds/recordOrganizer'
import tabs from './kinds/tabs'

// What the third batch of block kinds writes for a set of answers, what they
// read from the page and the project, and how they apply: File uploads its
// files once, RecordOrganizer adds a column per value in one update, Tabs
// hides the blocks it wraps.

const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)

const NS = '900'
const project = { projectID: '1', config: { namespaceID: NS } }

const deal = {
  moduleID: '101',
  name: 'Deal',
  createdAt: '2026-01-01T00:00:00Z',
  config: {},
  fields: [
    { name: 'Name', label: 'Name', kind: 'String' },
    { name: 'Owner', label: 'Owner', kind: 'Email' },
    { name: 'Rank', label: 'Rank', kind: 'Number' },
    {
      name: 'Stage',
      label: 'Stage',
      kind: 'Select',
      options: {
        options: [
          { value: 'new', text: 'New' },
          { value: 'won', text: 'Won' },
          { value: 'lost', text: 'Lost' },
        ],
      },
    },
    { name: 'Tier', label: 'Tier', kind: 'Select', options: { options: ['A', 'B'] } },
  ],
}
const bare = {
  moduleID: '202',
  name: 'Bare',
  createdAt: '2026-01-02T00:00:00Z',
  config: {},
  fields: [
    { name: 'Flag', label: 'Flag', kind: 'Select', options: { options: [] } },
    { name: 'N', label: 'N', kind: 'Number' },
  ],
}
const plain = {
  moduleID: '303',
  name: 'Plain',
  createdAt: '2026-01-03T00:00:00Z',
  config: {},
  fields: [{ name: 'Kind', label: 'Kind', kind: 'Select', options: { options: ['x'] } }],
}

const page = (pageID, title, blocks = [], extra = {}) => ({
  pageID,
  namespaceID: NS,
  selfID: '0',
  moduleID: '0',
  handle: `h${pageID}`,
  title,
  visible: true,
  blocks,
  ...extra,
})
const layoutOf = (p, blocks) => ({
  pageLayoutID: `9${p.pageID}`,
  namespaceID: NS,
  pageID: p.pageID,
  handle: 'primary',
  weight: 1,
  meta: { title: 'Primary' },
  config: {},
  updatedAt: '2026-02-02T00:00:00Z',
  blocks: blocks ?? (p.blocks || []).map(b => ({ blockID: b.blockID, xywh: b.xywh })),
})
const dealDetails = page('600', 'Deal Details', [], { moduleID: '101', visible: false })

const draftOn = (
  p,
  { modules = [deal, bare], pages = [p, dealDetails], answers, layout } = {},
) => ({
  ...seedDraft({ page: p, layouts: [layout || layoutOf(p)], modules, pages }),
  ...(answers ? { answers } : {}),
})

const step = (spec, n, d) => buildStep(spec)(n, { draft: d, set: () => {}, t })

// A compose API over one page and its primary layout, recording every call,
// with page uploads answered by `upload`.
const fakeAPI = ({ p, layout }) => {
  const state = { page: JSON.parse(JSON.stringify(p)), layout: JSON.parse(JSON.stringify(layout)) }
  let next = 7000
  return {
    state,
    baseURL: 'http://api.test',
    pageUploadEndpoint: ({ namespaceID, pageID }) =>
      `/namespace/${namespaceID}/page/${pageID}/attachment`,
    accessTokenFn: () => 'tok',
    pageRead: vi.fn(async () => JSON.parse(JSON.stringify(state.page))),
    pageList: vi.fn(async () => ({ set: [state.page, dealDetails] })),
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
  }
}

const ctx = api => ({ project, composeAPI: api, t })

describe('File', () => {
  const doc = new File(['%PDF-1.4'], 'contract.pdf', { type: 'application/pdf', lastModified: 1 })
  const png = new File(['png'], 'meter.png', { type: 'image/png', lastModified: 2 })
  const empty = () => page('500', 'Docs')

  // Answers each upload with the next attachment ID, recording the files sent.
  const uploads = () => {
    const sent = []
    let id = 4000
    const fetch = vi.fn(async (url, { body, headers }) => {
      sent.push({ url, name: body.get('upload').name, auth: headers.Authorization })
      return {
        ok: true,
        text: async () => JSON.stringify({ response: { attachmentID: String(id++) } }),
      }
    })
    vi.stubGlobal('fetch', fetch)
    return { sent, fetch }
  }
  afterEach(() => vi.unstubAllGlobals())

  it('is held at step 2 until a file is picked; the step picks and drops files', () => {
    const d = draftOn(empty(), { answers: {} })
    const r = resolve(d, file, t)
    expect(gateOf(r)).toBe('project.console.companion.blocks.kinds.File.deps.files.gate')
    const set = vi.fn()
    const needs = buildStep(file)(2, { draft: d, set, t })
    expect(needs.kind).toBe('files')
    expect(needs.gate).toBe(true)
    expect(needs.props.rows).toEqual([])
    needs.on.add([doc, png, doc])
    const files = set.mock.calls[0][0].answers.files
    expect(files.map(f => [f.name, f.type, f.file])).toEqual([
      ['contract.pdf', 'application/pdf', doc],
      ['meter.png', 'image/png', png],
    ])
    const two = draftOn(empty(), { answers: { files } })
    const picked = step(file, 2, two)
    expect(picked.gate).toBe(false)
    expect(picked.props.rows.map(x => [x.name, x.image, x.uploaded])).toEqual([
      ['contract.pdf', false, false],
      ['meter.png', true, false],
    ])
    picked.on.remove(files[0].key)
  })

  it('a gallery of images and file names, downloadable; every option written', () => {
    const files = withFiles([], [png]).map(f => ({ ...f, attachmentID: '41' }))
    const r = resolve(draftOn(empty(), { answers: { files } }), file, t)
    expect(r.a.mode).toBe('grid')
    expect(r.options).toEqual({
      mode: 'gallery',
      attachments: ['41'],
      hideFileName: false,
      height: '',
      width: '',
      maxHeight: '',
      maxWidth: '',
      borderRadius: '',
      margin: 'auto',
      backgroundColor: '#FFFFFF00',
      magnifyOption: '',
      clickToView: true,
      enableDownload: true,
      refreshRate: 0,
      showRefresh: false,
    })
    expect(blockIssues('File', r.options)).toEqual([])
    expect(r.title).toBe('project.console.companion.blocks.kinds.File.defaultTitle')
  })

  it('lists documents by default; names off hides them, downloads off disables them', () => {
    const files = withFiles([], [doc, png])
    const r = resolve(
      draftOn(empty(), { answers: { files, names: false, download: false } }),
      file,
      t,
    )
    expect(r.a.mode).toBe('list')
    expect(r.options.mode).toBe('list')
    expect(r.options.hideFileName).toBe(true)
    expect(r.options.enableDownload).toBe(false)
    const asImages = resolve(draftOn(empty(), { answers: { files, intents: ['image'] } }), file, t)
    expect(asImages.options.mode).toBe('gallery')
  })

  it('uploads each file to the page, then adds the block listing them, then places it', async () => {
    const { sent } = uploads()
    const p = empty()
    const api = fakeAPI({ p, layout: layoutOf(p, []) })
    const d = draftOn(p, { answers: { files: withFiles([], [doc, png]), title: 'Papers' } })
    const result = await runSteps(blockFlow(file).applySteps(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(result.applied.map(s => s.type)).toEqual(['attachment', 'attachment', 'block', 'layout'])
    expect(sent).toEqual([
      {
        url: 'http://api.test/namespace/900/page/500/attachment',
        name: 'contract.pdf',
        auth: 'Bearer tok',
      },
      {
        url: 'http://api.test/namespace/900/page/500/attachment',
        name: 'meter.png',
        auth: 'Bearer tok',
      },
    ])
    const block = api.state.page.blocks[0]
    expect([block.kind, block.title, block.options.attachments]).toEqual([
      'File',
      'Papers',
      ['4000', '4001'],
    ])
    expect(api.state.layout.blocks).toEqual([{ blockID: '7000', xywh: [0, 0, 24, 20] }])
  })

  it('a retry uploads only what did not go through, and adds the block once', async () => {
    const { sent, fetch } = uploads()
    const real = fetch.getMockImplementation()
    let full = true
    fetch.mockImplementation(async (url, init) => {
      if (init.body.get('upload').name !== 'meter.png' || !full) return real(url, init)
      full = false
      return { ok: true, text: async () => 'Error: disk full\nresource: compose' }
    })
    const p = empty()
    const api = fakeAPI({ p, layout: layoutOf(p, []) })
    const flow = blockFlow(file)
    const d = draftOn(p, { answers: { files: withFiles([], [doc, png]) } })
    const first = await runSteps(flow.applySteps(d, ctx(api)))
    expect(first.ok).toBe(false)
    expect(first.failed.label).toContain('meter.png')
    expect(first.error.message).toBe('disk full')
    const rebased = flow.rebase(d, ctx(api), first)
    expect(rebased.answers.files.map(f => f.attachmentID)).toEqual(['4000', undefined])
    expect(step(file, 2, rebased).props.rows.map(x => x.uploaded)).toEqual([true, false])
    const second = await runSteps(flow.applySteps(rebased, ctx(api)))
    expect(second.ok).toBe(true)
    expect(second.applied.map(s => s.type)).toEqual(['attachment', 'block', 'layout'])
    expect(sent.map(x => x.name)).toEqual(['contract.pdf', 'meter.png'])
    expect(api.state.page.blocks).toHaveLength(1)
    expect(api.state.page.blocks[0].options.attachments).toEqual(['4000', '4001'])
  })

  it('refuses an upload answered without an attachment', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => ({ ok: true, text: async () => JSON.stringify({ response: {} }) })),
    )
    const p = empty()
    const api = fakeAPI({ p, layout: layoutOf(p, []) })
    const d = draftOn(p, { answers: { files: withFiles([], [doc]) } })
    const result = await runSteps(blockFlow(file).applySteps(d, ctx(api)))
    expect(result.ok).toBe(false)
    expect(result.error.message).toBe(
      'project.console.companion.blocks.kinds.File.deps.files.noAttachment{"name":"contract.pdf"}',
    )
    expect(api.pageUpdate).not.toHaveBeenCalled()
  })
})

describe('RecordOrganizer', () => {
  const board = () =>
    page('500', 'Pipeline', [
      { blockID: '11', kind: 'Content', title: 'Read me', xywh: [0, 0, 48, 10], options: {} },
    ])

  it('reads the values of Select fields, as objects or as strings', () => {
    const d = draftOn(board())
    const fields = d.modules.find(m => m.moduleID === '101').fields
    expect(fields.find(f => f.name === 'Stage').values).toEqual([
      { value: 'new', text: 'New' },
      { value: 'won', text: 'Won' },
      { value: 'lost', text: 'Lost' },
    ])
    expect(fields.find(f => f.name === 'Tier').values).toEqual([
      { value: 'A', text: 'A' },
      { value: 'B', text: 'B' },
    ])
  })

  it('picks a module with a Select field that has values; gates when none has', () => {
    const r = resolve(draftOn(board()), recordOrganizer, t)
    expect(r.module.name).toBe('Deal')
    const mods = recordOrganizer.fields(r).find(f => f.key === 'moduleID').options
    expect(mods.map(m => [m.value, !!m.disabled])).toEqual([
      ['101', false],
      ['202', true],
    ])
    const none = resolve(draftOn(board(), { modules: [bare] }), recordOrganizer, t)
    expect(gateOf(none)).toBe(
      'project.console.companion.blocks.kinds.RecordOrganizer.deps.modules.gate',
    )
  })

  it('makes a column of every value, a third of the screen each, all over one module', () => {
    const r = resolve(draftOn(board()), recordOrganizer, t)
    expect(r.parts.map(p => [p.title, p.w, p.options.group])).toEqual([
      ['New', 16, 'new'],
      ['Won', 16, 'won'],
      ['Lost', 16, 'lost'],
    ])
    expect(r.parts[0].options).toEqual({
      moduleID: '101',
      labelField: 'Name',
      descriptionField: 'Owner',
      filter: '',
      positionField: 'Rank',
      groupField: 'Stage',
      group: 'new',
      refreshRate: 0,
      showRefresh: false,
      magnifyOption: '',
      displayOption: 'sameTab',
      addRecordDisplayOption: '',
    })
    for (const p of r.parts) expect(blockIssues('RecordOrganizer', p.options)).toEqual([])
    expect(gateOf(r)).toBe('')
  })

  it('takes the values picked, in the field order; another field keeps its own pick', () => {
    const key = groupsKey({ name: 'Stage' })
    const r = resolve(draftOn(board(), { answers: { [key]: ['lost', 'new'] } }), recordOrganizer, t)
    expect(r.parts.map(p => [p.title, p.w])).toEqual([
      ['New', 24],
      ['Lost', 24],
    ])
    const tier = resolve(
      draftOn(board(), { answers: { [key]: ['lost'], groupField: 'Tier' } }),
      recordOrganizer,
      t,
    )
    expect(tier.parts.map(p => p.options.group)).toEqual(['A', 'B'])
    const none = resolve(draftOn(board(), { answers: { [key]: [] } }), recordOrganizer, t)
    expect(gateOf(none, 3)).toBe(
      'project.console.companion.blocks.kinds.RecordOrganizer.problems.groups',
    )
  })

  it('sizes columns to share the screen, never under 12, wrapping past four', () => {
    expect([1, 2, 3, 4, 5, 9].map(columnWidth)).toEqual([48, 24, 16, 12, 12, 12])
    expect(
      placeParts(
        [],
        [12, 12, 12, 12, 12].map(w => [w, 30]),
        false,
      ),
    ).toEqual([
      [0, 0, 12, 30],
      [12, 0, 12, 30],
      [24, 0, 12, 30],
      [36, 0, 12, 30],
      [0, 30, 12, 30],
    ])
  })

  it('offers text fields for the label, and maps the switches onto the second line and the order', () => {
    const r = resolve(
      draftOn(board(), { answers: { desc: false, drag: false } }),
      recordOrganizer,
      t,
    )
    expect(recordOrganizer.fields(r).find(f => f.key === 'labelField').options).toEqual([
      { value: 'Name', label: 'Name' },
    ])
    expect(step(recordOrganizer, 3, draftOn(board())).props.fields.map(f => f.key)).toEqual([
      'moduleID',
      'groupField',
      'groups-Stage',
      'labelField',
      'h',
    ])
    expect([r.parts[0].options.descriptionField, r.parts[0].options.positionField]).toEqual([
      '',
      '',
    ])
  })

  it('refuses keeping an order in a module with no number field, and a label from none', () => {
    const r = resolve(
      draftOn(board(), { modules: [plain], answers: { drag: true } }),
      recordOrganizer,
      t,
    )
    expect(r.a.desc).toBe(false)
    expect(r.problems.map(p => [p.key, p.step])).toEqual([
      ['labelField', 3],
      ['positionField', 4],
    ])
  })

  it('draws the columns side by side in the preview and names them in the review', () => {
    const r = resolve(draftOn(board()), recordOrganizer, t)
    const v = gridVisual(r)
    expect(v.props.highlight).toEqual(['new', 'new-2', 'new-3'])
    expect(v.props.placed.slice(1).map(c => [c.title, c.x, c.y, c.w, c.h])).toEqual([
      ['New', 0, 10, 16, 30],
      ['Won', 16, 10, 16, 30],
      ['Lost', 32, 10, 16, 30],
    ])
    expect(reviewRows(r).find(x => x.key === 'what').value).toBe(
      'project.console.companion.blocks.kinds.RecordOrganizer.what{"count":3,"w":16,"h":30}',
    )
  })

  it('adds every column in one page update and places them in one layout update', async () => {
    const p = board()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    const d = draftOn(p, { answers: { stage: { detailPage: false } } })
    const result = await runSteps(blockFlow(recordOrganizer).applySteps(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(result.applied.map(s => s.type)).toEqual(['block', 'layout'])
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.pageLayoutUpdate).toHaveBeenCalledTimes(1)
    const sent = api.pageUpdate.mock.calls[0][0].blocks
    expect(sent.map(b => [b.blockID, b.kind, b.title, b.options?.group])).toEqual([
      ['11', 'Content', 'Read me', undefined],
      ['0', 'RecordOrganizer', 'New', 'new'],
      ['0', 'RecordOrganizer', 'Won', 'won'],
      ['0', 'RecordOrganizer', 'Lost', 'lost'],
    ])
    expect(result.applied[0].value).toEqual({ pageID: '500', blockIDs: ['7000', '7001', '7002'] })
    expect(api.state.layout.blocks).toEqual([
      { blockID: '11', xywh: [0, 0, 48, 10] },
      { blockID: '7000', xywh: [0, 10, 16, 30] },
      { blockID: '7001', xywh: [16, 10, 16, 30] },
      { blockID: '7002', xywh: [32, 10, 16, 30] },
    ])
  })

  it('makes the record page for the cards first when there is none', async () => {
    const p = board()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    api.pageList.mockResolvedValue({ set: [p] })
    const d = draftOn(p, { pages: [p] })
    const r = resolve(d, recordOrganizer, t)
    expect(r.deps.find(x => x.key === 'detailPage').staged).toBe(true)
    const result = await runSteps(blockFlow(recordOrganizer).applySteps(d, ctx(api)))
    expect(result.applied.map(s => s.type)).toEqual(['page', 'block', 'layout'])
    expect(api.pageCreate.mock.calls[0][0].moduleID).toBe('101')
  })

  it('a retry after the layout failed places the columns it added, adding none twice', async () => {
    const p = board()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    api.pageLayoutUpdate.mockRejectedValueOnce(new Error('offline'))
    const flow = blockFlow(recordOrganizer)
    const d = draftOn(p)
    const first = await runSteps(flow.applySteps(d, ctx(api)))
    expect(first.failed.type).toBe('layout')
    const rebased = flow.rebase(d, ctx(api), first)
    expect(rebased.made).toEqual({ blockIDs: ['7000', '7001', '7002'] })
    const reopened = seedDraft(
      {
        page: api.state.page,
        layouts: [api.state.layout],
        modules: [deal],
        pages: [p, dealDetails],
      },
      rebased,
    )
    expect(reopened.made).toEqual({ blockIDs: ['7000', '7001', '7002'] })
    const second = await runSteps(flow.applySteps(reopened, ctx(api)))
    expect(second.ok).toBe(true)
    expect(second.applied[0].value.found).toBe(true)
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.state.page.blocks.filter(b => b.kind === 'RecordOrganizer')).toHaveLength(3)
    expect(api.state.layout.blocks.map(b => b.blockID)).toEqual(['11', '7000', '7001', '7002'])
  })

  it('a retry after the answer was lost finds the columns by their titles', async () => {
    const p = board()
    const api = fakeAPI({ p, layout: layoutOf(p) })
    const real = api.pageUpdate.getMockImplementation()
    api.pageUpdate.mockImplementationOnce(async payload => {
      await real(payload)
      throw new Error('gateway timeout')
    })
    const flow = blockFlow(recordOrganizer)
    const d = draftOn(p)
    const first = await runSteps(flow.applySteps(d, ctx(api)))
    expect(first.failed.type).toBe('block')
    const second = await runSteps(flow.applySteps(flow.rebase(d, ctx(api), first), ctx(api)))
    expect(second.ok).toBe(true)
    expect(second.applied[0].value).toEqual({
      pageID: '500',
      blockIDs: ['7000', '7001', '7002'],
      found: true,
    })
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.pageLayoutUpdate).toHaveBeenCalledTimes(1)
  })
})

describe('Tabs', () => {
  const crowded = () =>
    page('600', 'Deal Details', [
      { blockID: '21', kind: 'Record', title: 'Deal', xywh: [0, 0, 48, 30], options: {}, meta: {} },
      {
        blockID: '22',
        kind: 'RecordList',
        title: '',
        xywh: [0, 30, 24, 30],
        options: { moduleID: '101' },
      },
      { blockID: '23', kind: 'Comment', title: 'Notes', xywh: [24, 30, 24, 30], options: {} },
      { blockID: '24', kind: 'Content', title: 'Unplaced', xywh: [0, 0, 1, 1], options: {} },
    ])
  const placedOnly = p =>
    layoutOf(
      p,
      p.blocks.filter(b => b.blockID !== '24').map(b => ({ blockID: b.blockID, xywh: b.xywh })),
    )
  const on = (p, answers = {}) => draftOn(p, { layout: placedOnly(p), answers })

  it('is held at step 2 with fewer than two placed blocks to put in tabs', () => {
    const one = page('700', 'Lonely', [
      { blockID: '31', kind: 'Content', title: 'Hi', xywh: [0, 0, 24, 20], options: {} },
    ])
    const r = resolve(draftOn(one), tabs, t)
    expect(gateOf(r)).toBe(
      'project.console.companion.blocks.kinds.Tabs.deps.tabbable.gate{"page":"Lonely"}',
    )
    expect(step(tabs, 2, draftOn(one)).gate).toBe(true)
  })

  it('wraps the first three placed blocks, titled as they are; each block in one tab only', () => {
    const r = resolve(on(crowded()), tabs, t)
    expect(r.options.tabs).toEqual([
      { blockID: '21', title: 'Deal', lazy: true },
      { blockID: '22', title: 'RecordList', lazy: true },
      { blockID: '23', title: 'Notes', lazy: true },
    ])
    expect(r.hides).toEqual(['21', '22', '23'])
    expect(blockIssues('Tabs', r.options)).toEqual([])
    const fields = tabs.fields(r)
    const tab2 = fields.find(f => f.key === 'tab1')
    expect(tab2.options.map(o => [o.value, !!o.disabled])).toEqual([
      ['21', true],
      ['22', false],
      ['23', true],
    ])
    expect(fields.find(f => f.key === 'count').options.map(o => !!o.disabled)).toEqual([
      false,
      false,
      true,
    ])
  })

  it('takes the blocks and titles picked; a block picked twice stays in its first tab', () => {
    const r = resolve(
      on(crowded(), {
        count: 2,
        tab0: '23',
        tab1: '23',
        title0: 'History',
        lazy: false,
        top: false,
      }),
      tabs,
      t,
    )
    expect(r.options).toEqual({
      tabs: [
        { blockID: '23', title: 'History', lazy: false },
        { blockID: '21', title: 'Deal', lazy: false },
      ],
      style: {
        appearance: 'tabs',
        alignment: 'center',
        justify: 'justify',
        orientation: 'vertical',
        position: 'start',
      },
      magnifyOption: '',
    })
  })

  it('leaves out Tabs blocks and the blocks other tabs hold', () => {
    const p = crowded()
    p.blocks.push({
      blockID: '25',
      kind: 'Tabs',
      title: '',
      xywh: [0, 60, 48, 20],
      options: { tabs: [{ blockID: '21', title: 'Deal' }] },
    })
    const r = resolve(on(p), tabs, t)
    expect(r.options.tabs.map(x => x.blockID)).toEqual(['22', '23'])
  })

  it('adds the Tabs block and hides the wrapped blocks in one page update, places it in one layout update', async () => {
    const p = crowded()
    const api = fakeAPI({ p, layout: placedOnly(p) })
    const d = on(p, { count: 2 })
    const result = await runSteps(blockFlow(tabs).applySteps(d, ctx(api)))
    expect(result.ok).toBe(true)
    expect(api.pageUpdate).toHaveBeenCalledTimes(1)
    expect(api.pageLayoutUpdate).toHaveBeenCalledTimes(1)
    const sent = api.pageUpdate.mock.calls[0][0].blocks
    expect(sent.map(b => [b.blockID, b.kind, b.meta?.hidden])).toEqual([
      ['21', 'Record', true],
      ['22', 'RecordList', true],
      ['23', 'Comment', undefined],
      ['24', 'Content', undefined],
      ['0', 'Tabs', undefined],
    ])
    expect(sent[4].options.tabs.map(x => x.blockID)).toEqual(['21', '22'])
    expect(api.state.layout.blocks).toEqual([
      { blockID: '21', xywh: [0, 0, 48, 30] },
      { blockID: '22', xywh: [0, 30, 24, 30] },
      { blockID: '23', xywh: [24, 30, 24, 30] },
      { blockID: '7000', xywh: [0, 60, 48, 30] },
    ])
  })

  it('places it under the blocks that stay visible; the preview leaves the wrapped ones out', async () => {
    const p = crowded()
    const api = fakeAPI({ p, layout: placedOnly(p) })
    const d = on(p)
    const v = gridVisual(resolve(d, tabs, t))
    expect(v.props.placed.map(c => [c.blockID, c.y, c.w])).toEqual([['new', 0, 48]])
    await runSteps(blockFlow(tabs).applySteps(d, ctx(api)))
    expect(api.state.layout.blocks.at(-1)).toEqual({ blockID: '7000', xywh: [0, 0, 48, 30] })
  })
})
