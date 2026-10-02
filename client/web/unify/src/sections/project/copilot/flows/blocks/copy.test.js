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
  ],
})
const course = {
  moduleID: '202',
  name: 'Course',
  createdAt: '2026-01-02T00:00:00Z',
  fields: [{ name: 'Title', label: 'Title', kind: 'String' }],
}
const base = { namespaceID: NS, selfID: '0', moduleID: '0', visible: true }
const listPage = {
  ...base,
  pageID: '500',
  title: 'Students',
  blocks: [{ blockID: '11', kind: 'RecordList', title: 'All', options: { moduleID: '101' } }],
}
const recordPage = { ...base, pageID: '600', title: 'Student Details', moduleID: '101', blocks: [] }
const layout = p => [
  { pageLayoutID: `9${p.pageID}`, pageID: p.pageID, handle: 'primary', blocks: [] },
]

const situations = {
  'a list page': { page: listPage, modules: [student(), course], answers: {} },
  'a record page': { page: recordPage, modules: [student(), course], answers: {} },
  'no modules at all': { page: listPage, modules: [], answers: {} },
  'every switch on': {
    page: recordPage,
    modules: [student(), course],
    answers: {
      intents: ['explain', 'fromRecord', 'total', 'threshold', 'readOnly', 'register', 'who'],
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
  'answers that do not work': {
    page: recordPage,
    modules: [student(true), course],
    answers: {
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
            layouts: layout(s.page),
            modules: s.modules,
            pages: [listPage, recordPage],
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
