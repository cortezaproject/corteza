import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { resultNote, resolve, reviewRows, seedDraft } from './engine'
import { BLOCK_FLOWS, SPECS } from './index'

// Every step of every block flow, in every situation the specs branch on,
// read through the English bundle: a key the copy lacks fails here, not as a
// raw key on screen.

const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..', '..', '..')
const bundle = name =>
  yaml.load(readFileSync(join(repo, `locale/en/human-webapp/${name}.yaml`), 'utf8'))
const bundles = { project: bundle('project'), block: bundle('block') }

const t = (key, params = {}, count) => {
  const [root, ...path] = key.split('.')
  const raw = path.reduce((node, k) => node?.[k], bundles[root])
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
const student = (revisions = false) => ({
  moduleID: '101',
  name: 'Student',
  createdAt: '2026-01-01T00:00:00Z',
  config: { recordRevisions: { enabled: revisions } },
  fields: [
    { name: 'Name', label: 'Name', kind: 'String' },
    { name: 'Score', label: 'Score', kind: 'Number' },
    { name: 'Site', label: 'Site', kind: 'Url' },
    { name: 'Starts', label: 'Starts', kind: 'DateTime' },
    { name: 'Where', label: 'Where', kind: 'Geometry' },
    { name: 'Status', label: 'Status', kind: 'Select' },
  ],
})
const course = {
  moduleID: '202',
  name: 'Course',
  createdAt: '2026-01-02T00:00:00Z',
  fields: [
    { name: 'Title', label: 'Title', kind: 'String' },
    { name: 'Student', label: 'Student', kind: 'Record', options: { moduleID: '101' } },
    { name: 'Files', label: 'Files', kind: 'File' },
  ],
}
const counter = {
  moduleID: '303',
  name: 'Counter',
  createdAt: '2026-01-03T00:00:00Z',
  fields: [{ name: 'N', label: 'N', kind: 'Number' }],
}

// What the second batch reads besides modules and pages: some of it ready,
// some of it not, so both kinds of choice are drawn.
const live = {
  agents: [
    { agentID: '1', name: 'Helper', missing: [] },
    { agentID: '2', name: 'Sleepy', missing: ['inactive'] },
    { agentID: '3', name: 'Bare', missing: ['provider', 'model'] },
  ],
  targets: [
    {
      value: '41:m',
      automationID: '41',
      triggerHandle: 'm',
      resourceType: 'compose',
      name: 'Close',
      enabled: true,
    },
    {
      value: '42:m',
      automationID: '42',
      triggerHandle: 'm',
      resourceType: 'compose',
      name: 'Void',
      enabled: false,
    },
  ],
  charts: [{ chartID: '77', name: 'Students by status', moduleID: '101' }],
  chatbots: [
    { chatbotID: '61', name: 'Front desk', enabled: true },
    { chatbotID: '62', name: 'Night', enabled: false },
  ],
  projectName: 'School',
}
// Nothing the second batch can pick: what is there cannot be used.
const unready = {
  agents: [live.agents[1]],
  targets: [live.targets[1]],
  charts: [],
  chatbots: [],
  projectName: '',
}
const base = { namespaceID: NS, selfID: '0', moduleID: '0', visible: true }
const listPage = {
  ...base,
  pageID: '500',
  title: 'Students',
  blocks: [{ blockID: '11', kind: 'RecordList', title: 'All', options: { moduleID: '101' } }],
}
const recordPage = { ...base, pageID: '600', title: 'Student Details', moduleID: '101', blocks: [] }
const childPage = { ...base, pageID: '650', selfID: '500', title: 'Timetable', blocks: [] }
const layout = p => [
  { pageLayoutID: `9${p.pageID}`, pageID: p.pageID, handle: 'primary', blocks: [] },
]

// A module whose Select field has more values than fit side by side, and
// one whose only field is the Select.
const stages = {
  moduleID: '404',
  name: 'Deal',
  createdAt: '2026-01-04T00:00:00Z',
  fields: [
    { name: 'Name', label: 'Name', kind: 'String' },
    { name: 'Rank', label: 'Rank', kind: 'Number' },
    {
      name: 'Stage',
      label: 'Stage',
      kind: 'Select',
      options: { options: ['a', 'b', 'c', 'd', 'e'] },
    },
  ],
}
const onlySelect = {
  moduleID: '505',
  name: 'Bucket',
  createdAt: '2026-01-05T00:00:00Z',
  fields: [{ name: 'Kind', label: 'Kind', kind: 'Select', options: { options: ['x'] } }],
}
const crowded = {
  ...base,
  pageID: '800',
  title: 'Crowded',
  blocks: [
    { blockID: '31', kind: 'Content', title: 'Intro', options: {} },
    { blockID: '32', kind: 'RecordList', title: '', options: {} },
    { blockID: '33', kind: 'Comment', title: 'Notes', options: {} },
  ],
}
const crowdedLayout = [
  {
    pageLayoutID: '9800',
    pageID: '800',
    handle: 'primary',
    blocks: [
      { blockID: '31', xywh: [0, 0, 48, 10] },
      { blockID: '32', xywh: [0, 10, 24, 30] },
      { blockID: '33', xywh: [24, 10, 24, 30] },
    ],
  },
]
const picked = [
  { key: 'a', name: 'meter.png', size: 1200, type: 'image/png' },
  { key: 'b', name: 'contract.pdf', size: 2500000, type: 'application/pdf', attachmentID: '9' },
]

const situations = {
  'a list page': { page: listPage, modules: [student(), course, counter], answers: {}, live },
  'a record page': { page: recordPage, modules: [student(), course, counter], answers: {}, live },
  'no modules at all': { page: listPage, modules: [], answers: {} },
  'nothing ready to pick': {
    page: listPage,
    modules: [counter],
    answers: { stage: { chart: false } },
    live: unready,
  },
  'a new chart, set up with it': {
    page: listPage,
    modules: [student(), course],
    answers: { chartID: 'new' },
    live: { ...live, charts: [] },
  },
  'every switch on': {
    page: recordPage,
    modules: [student(), course],
    live,
    answers: {
      intents: [
        'explain',
        'fromRecord',
        'total',
        'threshold',
        'readOnly',
        'register',
        'who',
        'draft',
        'destructive',
        'load',
        'drill',
        'review',
        'decision',
        'coverage',
        'group',
        'external',
      ],
      danger: true,
      sealed: true,
      livefilter: true,
      attach: true,
      newest: true,
      marker: true,
      polygon: true,
      dropdown: true,
      items: 'picked',
      pageIDs: ['500'],
      linkUrl: 'https://example.org',
      titleField: 'Name',
      fromfield: true,
      importexport: true,
      compare: true,
      preload: true,
      op: 'avg',
      mode: 'subset',
      fields: ['Name'],
      displayedFields: ['Score'],
      src: 'https://example.org',
      body: 'One\nTwo',
    },
  },
  'a crowded page, a board and files': {
    page: crowded,
    layouts: crowdedLayout,
    modules: [stages],
    answers: { files: picked, tab0: '33', tab1: '33', count: 4, title0: 'History' },
  },
  'a board that cannot keep its order, files that are not images': {
    page: crowded,
    layouts: crowdedLayout,
    modules: [onlySelect],
    answers: {
      files: [picked[1]],
      mode: 'grid',
      desc: true,
      drag: true,
      'groups-Kind': [],
      top: false,
      lazy: false,
    },
  },
  'answers that do not work': {
    page: recordPage,
    modules: [student(true), course],
    live,
    answers: {
      agentID: '2',
      target: '42:m',
      chatbotID: 'gone',
      marker: false,
      polygon: false,
      attach: true,
      items: 'picked',
      intents: ['external'],
      linkUrl: 'nope',
      moduleID: '202',
      op: 'sum',
      label: '',
      max: 'x',
      warn: 'y',
      src: 'nope',
      fromfield: true,
      mode: 'subset',
      stage: { detailPage: false, revisions: false },
    },
  },
}

describe('the block flows read every word from the English bundle', () => {
  for (const [name, s] of Object.entries(situations))
    for (const flow of BLOCK_FLOWS)
      it(`${flow.blockKind}, on ${name}`, () => {
        const draft = {
          ...seedDraft({
            page: s.page,
            layouts: s.layouts || layout(s.page),
            modules: s.modules,
            pages: [listPage, recordPage, childPage],
            live: s.live || {},
          }),
          answers: s.answers,
        }
        for (const step of flow.steps) {
          expect(() => t(step.label)).not.toThrow()
          expect(() => t(step.subtitle)).not.toThrow()
        }
        expect(() => t(flow.applyLabel)).not.toThrow()
        for (let n = 1; n <= 5; n++) {
          const built = flow.build(n, { draft, set: () => {}, t })
          expect(built.title).not.toMatch(/project\.console/)
          expect(built.why.plain[0]).toBeTruthy()
          expect(built.why.technical[0]).toBeTruthy()
        }
        const spec = SPECS.find(x => x.kind === flow.blockKind)
        const r = resolve(draft, spec, t)
        expect(reviewRows(r).every(row => row.value)).toBe(true)
        expect(resultNote(spec, draft, t)).toMatch(new RegExp(`^${flow.blockKind} added to `))
      })
})
