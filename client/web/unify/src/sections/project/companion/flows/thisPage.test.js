import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../shell'
import { blockFlowFor } from './blocks'
import { designTarget } from './pages'
import flow, {
  buildStep,
  offeredKinds,
  resolve,
  resultNote,
  reviewRows,
  seedDraft,
  togglePick,
  withAdded,
} from './thisPage'

// Flow 6.2 read through the English bundle, so the assertions read as the
// companion does.
const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..', '..')
const bundle = yaml.load(readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'))
const t = (key, params = {}, count) => {
  const raw = key
    .split('.')
    .slice(1)
    .reduce((node, k) => node?.[k], bundle)
  if (typeof raw !== 'string') throw new Error(`missing ${key}`)
  let text = raw
  if (raw.includes(' | ')) {
    const forms = raw.split(' | ')
    const n = count ?? params.count
    text = forms.length === 3 ? forms[Math.min(n, 2)] : forms[n === 1 ? 0 : 1]
  }
  return text.replace(/\{'@'\}/g, '@').replace(/\{(\w+)\}/g, (_, k) => {
    if (!(k in params)) throw new Error(`${key}: no {${k}}`)
    return String(params[k])
  })
}

const NS = '900'
const project = { projectID: '11', rootProjectID: '10', config: { namespaceID: NS } }
const student = { moduleID: '101', name: 'Student', createdAt: '2026-01-01T00:00:00Z' }

const block = (blockID, kind, title = '', options = {}) => ({ blockID, kind, title, options })
const page = (pageID, title, extra = {}) => ({
  pageID,
  namespaceID: NS,
  title,
  selfID: '0',
  moduleID: '0',
  weight: Number(pageID),
  visible: true,
  blocks: [],
  ...extra,
})
const layout = (pageID, placed) => ({
  pageLayoutID: `9${pageID}`,
  pageID,
  handle: 'primary',
  blocks: placed.map(([blockID, xywh]) => ({ blockID, xywh })),
})

// A list page as 6.1 makes it, its hidden record page, and a dashboard.
const listPage = page('201', 'Student', {
  blocks: [block('1', 'RecordList', 'All Student', { moduleID: '101' })],
})
const recordPage = page('202', 'Student Details', {
  selfID: '201',
  moduleID: '101',
  visible: false,
  blocks: [block('2', 'Record', 'Student')],
})
const dashboard = page('203', 'Overview', {
  blocks: [block('3', 'Metric', 'Summary'), block('4', 'Content', 'Hello')],
})
const live = () => ({
  pages: [listPage, recordPage, dashboard],
  layouts: [
    layout('201', [['1', [0, 0, 48, 30]]]),
    layout('202', [['2', [0, 0, 48, 30]]]),
    layout('203', [
      ['3', [0, 0, 48, 20]],
      ['4', [0, 20, 24, 20]],
    ]),
  ],
  modules: [student],
})

const draftOn = pageID => seedDraft(live(), { pageID })
const build = (n, draft, extra = {}) => buildStep(n, { draft, set: () => {}, t, ...extra })
const cards = built => built.props.cards.map(c => [c.key, c.on, c.tag, c.locked])

describe('flow 6.2 — the page and its suggestions', () => {
  it('opens on the page asked for, else the one designed last, else the first', () => {
    expect(seedDraft(live(), { pageID: '203' }).pageID).toBe('203')
    expect(seedDraft(live(), {}, { pageID: '202' }).pageID).toBe('202')
    expect(seedDraft(live(), { pageID: '999' }).pageID).toBe('201')
    expect(seedDraft({ pages: [], layouts: [], modules: [] }).pageID).toBe('')
    const fresh = seedDraft(live(), { pageID: '201' }, { pageID: '201', picks: ['Chart'] })
    expect(fresh.picks).toBeNull()
    expect(fresh.added).toEqual([])
  })

  it('shows every page in tree order, the hidden ones reached from elsewhere', () => {
    const built = build(1, draftOn('201'))
    expect(built.title).toBe('Which screen are you designing?')
    expect(built.props.cards.map(c => [c.label, c.on, c.tag, c.note])).toEqual([
      ['Student', true, '', 'A screen people find things on · about Student · 1 part on it so far'],
      [
        'Student Details',
        false,
        'Reached from elsewhere',
        'Opens when someone picks a row on Student · about Student · 1 part on it so far',
      ],
      ['Overview', false, '', 'A screen of its own · 2 parts on it so far'],
    ])
  })

  it('suggests by page kind, picking the first three not already on it', () => {
    expect(resolve(draftOn('201')).picks).toEqual(['Metric', 'Chart', 'Navigation'])
    expect(resolve(draftOn('202')).picks).toEqual(['Comment', 'RecordRevisions', 'Automation'])
    expect(resolve(draftOn('203')).picks).toEqual(['Chart', 'Navigation', 'Progress'])
  })

  it('lists suggestions first, tagged, the rest in palette order', () => {
    expect(offeredKinds('list').slice(0, 5)).toEqual([
      'RecordList',
      'Metric',
      'Chart',
      'Navigation',
      'AgentChat',
    ])
    expect(offeredKinds('list')).toHaveLength(18)
    const built = build(2, draftOn('201'))
    expect(built.title).toBe('What goes on Student?')
    expect(cards(built).slice(0, 5)).toEqual([
      ['RecordList', false, 'Already on it', false],
      ['Metric', true, 'I’d start here', false],
      ['Chart', true, 'I’d start here', false],
      ['Navigation', true, 'I’d start here', false],
      ['AgentChat', false, '', false],
    ])
  })

  it('offers record-page blocks only on a record page', () => {
    const onList = cards(build(2, draftOn('201')))
    expect(onList.find(c => c[0] === 'Record')).toEqual(['Record', false, '', true])
    expect(onList.find(c => c[0] === 'RecordRevisions')[3]).toBe(true)
    const onRecord = cards(build(2, draftOn('202')))
    expect(onRecord.find(c => c[0] === 'Record')).toEqual(['Record', false, 'Already on it', false])
    expect(build(2, draftOn('202')).blurb).toMatch(/^This screen is about one Student at a time/)
  })

  it('changes the picks from the defaults, and refuses to go on with none', () => {
    let draft = draftOn('201')
    draft = { ...draft, ...togglePick(draft, 'Navigation') }
    draft = { ...draft, ...togglePick(draft, 'RecordList') }
    expect(resolve(draft).picks).toEqual(['RecordList', 'Metric', 'Chart'])
    for (const k of ['RecordList', 'Metric', 'Chart']) draft = { ...draft, ...togglePick(draft, k) }
    const built = build(2, draft)
    expect(built.gate).toBe(true)
    expect(built.gateNote).toBe('Pick at least one block type for this page.')
  })

  it('a new page starts the picks over', () => {
    const set = vi.fn()
    const draft = { ...draftOn('201'), picks: ['Chart'] }
    build(1, draft, { set }).on.toggle('203')
    expect(set).toHaveBeenCalledWith({ pageID: '203', picks: null })
  })
})

// A block companion's apply result as the shell returns it.
const applied = (kind, value) => ({
  ok: true,
  applied: [
    { type: 'block', key: 'block', value: { pageID: '201', ...value } },
    { type: 'layout', key: 'layout', value: {} },
  ],
})

// The list page as stored once Metric and Chart blocks were added.
const reader = vi.fn(async () => ({
  page: {
    ...listPage,
    blocks: [
      ...listPage.blocks,
      block('11', 'Metric', 'Total Student'),
      block('12', 'Chart', 'Student by Status'),
    ],
  },
  layouts: [
    layout('201', [
      ['1', [0, 0, 48, 30]],
      ['11', [0, 30, 12, 20]],
      ['12', [12, 30, 24, 30]],
    ]),
  ],
}))

const back = (kind, value) => ({ flow: blockFlowFor(kind), result: applied(kind, value) })

// RecordList, Metric and Chart picked on the list page; Metric and Chart set up.
const twoAdded = async () => {
  let draft = draftOn('201')
  draft = { ...draft, ...togglePick(draft, 'Navigation') }
  draft = { ...draft, ...togglePick(draft, 'RecordList') }
  draft = await withAdded(draft, back('Metric', { blockID: '11' }), reader)
  return withAdded(draft, back('Chart', { blockID: '12' }), reader)
}

describe('flow 6.2 — setting each one up', () => {
  it('shows each pick not set up, with a Set it up that launches its companion here', () => {
    const launch = vi.fn()
    const built = build(3, draftOn('201'), { launch })
    expect(built.kind).toBe('checks')
    expect(built.props.rows.map(r => [r.key, r.value, r.ok, r.toggle])).toEqual([
      ['Metric', 'Not set up', false, 'Set it up'],
      ['Chart', 'Not set up', false, 'Set it up'],
      ['Navigation', 'Not set up', false, 'Set it up'],
    ])
    expect(built.props.rows[0].note).toMatch(
      /Opens the Metric Companion — five steps, 12 columns wide to start with\.$/,
    )
    built.on.toggle('Chart')
    expect(launch).toHaveBeenCalledWith(blockFlowFor('Chart').key, { pageID: '201' })
  })

  it('remembers what a block companion added, with the titles stored, and keeps the picks', async () => {
    const draft = await twoAdded()
    expect(reader).toHaveBeenCalledWith('201')
    expect(draft.added).toEqual([
      { pageID: '201', kind: 'Metric', blockIDs: ['11'], titles: ['Total Student'] },
      { pageID: '201', kind: 'Chart', blockIDs: ['12'], titles: ['Student by Status'] },
    ])
    expect(resolve(draft).picks).toEqual(['RecordList', 'Metric', 'Chart'])
    const launch = vi.fn()
    const built = build(3, draft, { launch })
    expect(built.props.rows.map(r => [r.key, r.value, r.ok, r.tag, r.toggle])).toEqual([
      ['RecordList', 'Not set up', false, '', 'Set it up'],
      ['Metric', 'Metric — “Total Student”', true, 'Added', ''],
      ['Chart', 'Chart — “Student by Status”', true, 'Added', ''],
    ])
    built.on.toggle('Metric')
    expect(launch).not.toHaveBeenCalled()
    expect(built.visual.props.placed.map(b => b.blockID)).toEqual(['1', '11', '12'])
    expect(built.visual.props.highlight).toEqual(['11', '12'])
    expect(built.visual.props.chip).toBe('3 parts · 60 rows deep')
  })

  it('takes nothing from a flow that is not a block companion, or that added nothing', async () => {
    const draft = draftOn('201')
    expect(await withAdded(draft, { flow: { key: '6.1' }, result: { ok: true } }, reader)).toBe(
      draft,
    )
    expect(
      await withAdded(
        draft,
        { flow: blockFlowFor('Metric'), result: { ok: true, applied: [] } },
        reader,
      ),
    ).toBe(draft)
  })

  it('still remembers the block when the page cannot be read again', async () => {
    const draft = await withAdded(draftOn('201'), back('Metric', { blockID: '11' }), async () => {
      throw new Error('offline')
    })
    expect(draft.added).toEqual([{ pageID: '201', kind: 'Metric', blockIDs: ['11'], titles: [] }])
    expect(resolve(draft).added).toHaveLength(1)
  })

  it('names an untitled metric by its label', async () => {
    const read = async () => ({
      page: {
        ...listPage,
        blocks: [
          ...listPage.blocks,
          block('11', 'Metric', '', { metrics: [{ label: 'Open leave' }] }),
        ],
      },
      layouts: [layout('201', [['11', [0, 0, 12, 20]]])],
    })
    const draft = await withAdded(draftOn('201'), back('Metric', { blockID: '11' }), read)
    expect(draft.added[0].titles).toEqual(['Open leave'])
    expect(build(4, draft).props.rows.find(r => r.key === 'added').value).toBe(
      'Metric — “Open leave”',
    )
  })

  it('remembers every part of a kind added as several blocks', async () => {
    const draft = await withAdded(
      draftOn('201'),
      back('Metric', { blockIDs: ['11', '12'] }),
      reader,
    )
    expect(draft.added[0].titles).toEqual(['Total Student', 'Student by Status'])
  })
})

describe('flow 6.2 — review and drawing', () => {
  it('refuses to draw until a block was added in this run', () => {
    const built = build(4, draftOn('201'))
    expect(built.gate).toBe(true)
    expect(built.gateNote).toBe(
      'Set up at least one of them first — a block only goes on the page through its own Companion.',
    )
    expect(
      Object.fromEntries(reviewRows(t, resolve(draftOn('201'))).map(r => [r.key, r.value])),
    ).toMatchObject({ added: 'None yet' })
  })

  it('reviews what was added and what is not placed', async () => {
    const draft = await twoAdded()
    const built = build(4, draft)
    expect(built.title).toBe('Ready to draw Student')
    expect(built.gate).toBe(false)
    expect(built.props.rows.map(r => [r.key, r.value, r.step])).toEqual([
      ['page', 'Student · A screen people find things on', 1],
      ['about', 'Student', 1],
      ['chosen', 'RecordList · Metric · Chart', 2],
      ['added', 'Metric — “Total Student” · Chart — “Student by Status”', 3],
      ['left', 'RecordList: Not placed — set it up first', 3],
      ['depth', '60 rows', 3],
    ])
  })

  it('writes nothing on drawing, and says what was really added', async () => {
    const draft = await twoAdded()
    expect(await runSteps(flow.applySteps(draft, { project, t }))).toEqual({
      ok: true,
      applied: [],
    })
    expect(resultNote(draft, t)).toBe(
      'Student now has 2 new parts on it: Metric — “Total Student”, Chart — “Student by Status”. Not placed, because they were not set up: RecordList.',
    )
    const one = await withAdded(draftOn('201'), back('Metric', { blockID: '11' }), reader)
    expect(flow.result(one, { t })).toBe(
      'Student now has 1 new part on it: Metric — “Total Student”. Not placed, because they were not set up: Chart, Navigation.',
    )
  })

  it('shows the page drawn in the builder', () => {
    const showPage = vi.fn()
    flow.afterApply({ ok: true }, { showPage }, { pageID: '201' })
    expect(showPage).toHaveBeenCalledWith('201')
  })

  it('names the stage, the steps and the button from the bundle', () => {
    expect(t(flow.labelKey)).toBe('Page')
    expect(flow.steps.map(s => [t(s.label), t(s.subtitle)])).toEqual([
      ['The page', 'Which one you are designing'],
      ['Block types', 'What goes on it'],
      ['Set each one up', 'Its own Companion'],
      ['Review', 'Draw the page'],
    ])
    expect(t(flow.applyLabel)).toBe('Draw the screen')
    for (const pageID of ['201', '202', '203'])
      for (let n = 1; n <= 4; n++) {
        const built = build(n, draftOn(pageID))
        expect(built.why.plain.every(Boolean) && built.why.technical[0]).toBeTruthy()
      }
  })

  it('is offered on a draft with a namespace', () => {
    expect(flow.available({ project, editable: true })).toBe(true)
    expect(flow.available({ project, editable: false })).toBe(false)
    expect(flow.available({ project: { config: {} }, editable: true })).toBe(false)
  })
})

describe('flow 6.1 — the page to design next', () => {
  it('is the landing page, else the first page made', () => {
    expect(
      designTarget([
        { type: 'list', value: { pageID: '5' } },
        { type: 'reorder', value: { order: ['7', '5'], landingID: '7' } },
      ]),
    ).toBe('7')
    expect(
      designTarget([
        { type: 'list', value: { pageID: '5' } },
        { type: 'reorder', value: { order: ['5'], landingID: '' } },
      ]),
    ).toBe('5')
    expect(designTarget([{ type: 'reorder', value: { order: [] } }])).toBe('')
    expect(designTarget()).toBe('')
  })
})
