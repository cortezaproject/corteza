import { describe, expect, it } from 'vitest'
import { blockIssues, buildStep, gateOf, resolve, seedDraft } from './engine'
import content, { contentBody } from './kinds/content'
import iframe, { isWebAddress } from './kinds/iframe'
import metric from './kinds/metric'
import progress, { warnDefault } from './kinds/progress'
import record, { fitHeight } from './kinds/record'
import recordList from './kinds/recordList'
import recordRevisions from './kinds/recordRevisions'

// What each kind's adapter writes for a set of answers, and what it refuses.

const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)

const NS = '900'
const mod = (moduleID, name, fields, revisions = false) => ({
  moduleID,
  name,
  createdAt: `2026-01-0${moduleID.length}T00:00:00Z`,
  config: { recordRevisions: { enabled: revisions } },
  fields,
})
const student = mod('101', 'Student', [
  { name: 'Name', label: 'Name', kind: 'String' },
  { name: 'Site', label: 'Web site', kind: 'Url' },
  { name: 'Score', label: 'Score', kind: 'Number' },
  { name: 'Fee', label: 'Fee', kind: 'Number' },
  { name: 'Born', label: 'Born', kind: 'DateTime' },
])
const course = mod('2020', 'Course', [{ name: 'Title', label: 'Title', kind: 'String' }])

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
const standalone = page('700', 'Overview')
const recordPage = page('600', 'Student Details', { moduleID: '101', visible: false })

const draft = (p, answers = {}, modules = [student, course]) => ({
  ...seedDraft({ page: p, layouts: [], modules, pages: [standalone, recordPage] }),
  answers,
})
const R = (spec, p, answers, modules) => resolve(draft(p, answers, modules), spec, t)

// Options that Human's own block class accepts as they are.
const valid = (spec, options) => expect(blockIssues(spec.kind, options)).toEqual([])

describe('Content', () => {
  it('writes the lines as a list, or as paragraphs, escaped', () => {
    expect(contentBody('One\n\n  Two <b> & "x" ', true)).toBe(
      '<ul><li>One</li><li>Two &lt;b&gt; &amp; &quot;x&quot;</li></ul>',
    )
    expect(contentBody('One\nTwo', false)).toBe('<p>One</p><p>Two</p>')
    expect(contentBody('  \n ', true)).toBe('')
  })

  it('maps title and body; gates on an empty body', () => {
    const r = R(content, standalone, { title: 'Billing', body: 'Paid monthly' })
    expect(r.title).toBe('Billing')
    expect(r.options).toEqual({ body: '<ul><li>Paid monthly</li></ul>' })
    valid(content, r.options)
    expect(r.problems).toEqual([])
    const empty = R(content, standalone, { body: '' })
    expect(empty.problems.map(p => [p.key, p.step])).toEqual([['body', 3]])
    expect(gateOf(empty)).toBe('project.console.companion.blocks.kinds.Content.problems.body')
  })

  it('a dividing heading starts as paragraphs; top is on until switched off', () => {
    const r = R(content, standalone, { intents: ['divide'], body: 'Part two' })
    expect(r.options.body).toBe('<p>Part two</p>')
    expect(r.top).toBe(true)
    expect(R(content, standalone, { body: 'x', top: false }).top).toBe(false)
  })
})

describe('IFrame', () => {
  it('takes only an http(s) address', () => {
    expect(isWebAddress('https://example.org/embed')).toBe(true)
    expect(isWebAddress('http://intranet.local')).toBe(true)
    expect(isWebAddress('javascript:alert(1)')).toBe(false)
    expect(isWebAddress('example.org')).toBe(false)
    expect(isWebAddress('ftp://example.org')).toBe(false)
  })

  it('maps the address, the title and the refresh switch', () => {
    const r = R(iframe, standalone, { src: ' https://example.org/embed ', title: 'Tool' })
    expect(r.title).toBe('Tool')
    expect(r.options).toEqual({
      src: 'https://example.org/embed',
      srcField: '',
      refreshRate: 0,
      showRefresh: true,
    })
    valid(iframe, r.options)
  })

  it('gates on no address, and on one that is not a web address', () => {
    expect(R(iframe, standalone, {}).problems.map(p => p.key)).toEqual(['src'])
    const bad = R(iframe, standalone, { src: 'example.org' })
    expect(bad.problems[0].text).toBe(
      'project.console.companion.blocks.kinds.IFrame.problems.address',
    )
  })

  it('on a record page, reads the address from a URL or text field picked', () => {
    const r = R(iframe, recordPage, { fromfield: true, srcField: 'Site' })
    expect(r.problems).toEqual([])
    expect(r.options).toMatchObject({ src: '', srcField: 'Site' })
    valid(iframe, r.options)
    const s = buildStep(iframe)(4, {
      draft: draft(recordPage, { fromfield: true }),
      set: () => {},
      t,
    })
    const input = s.props.switches.find(w => w.key === 'fromfield').input
    expect(input.options.map(o => o.value)).toEqual(['Name', 'Site'])
    const none = R(iframe, recordPage, { fromfield: true })
    expect(none.problems.map(p => [p.key, p.step])).toEqual([['srcField', 4]])
    const notAField = R(iframe, recordPage, { fromfield: true, srcField: 'Score' })
    expect(notAField.problems.map(p => p.key)).toEqual(['srcField'])
  })

  it('never writes a field elsewhere than a record page', () => {
    const r = R(iframe, standalone, { fromfield: true, srcField: 'Site', src: 'https://a.b' })
    expect(r.options.srcField).toBe('')
  })
})

describe('Metric', () => {
  it('counts a module by default, the tile labelled after it', () => {
    const r = R(metric, standalone, {})
    expect(r.title).toBe('')
    expect(r.options).toEqual({
      metrics: [
        {
          label: 'project.console.companion.blocks.kinds.Metric.defaultLabel{"module":"Student"}',
          moduleID: '101',
          metricField: 'count',
          operation: '',
          filter: '',
          comparison: { enabled: false, type: 'period', period: 'month', customFilter: '' },
        },
      ],
      refreshRate: 0,
      showRefresh: false,
    })
    valid(metric, r.options)
  })

  it('a sum names the number field and the operation; compare switches the comparison on', () => {
    const r = R(metric, standalone, { label: 'Fees', op: 'sum', field: 'Fee', compare: true })
    expect(r.options.metrics[0]).toMatchObject({
      label: 'Fees',
      metricField: 'Fee',
      operation: 'sum',
      comparison: { enabled: true },
    })
    expect(r.problems).toEqual([])
    const first = R(metric, standalone, { intents: ['total'] })
    expect(first.options.metrics[0]).toMatchObject({ metricField: 'Score', operation: 'sum' })
  })

  it('offers only number fields, and gates a sum over a module without one', () => {
    const s = buildStep(metric)(3, { draft: draft(standalone, { op: 'avg' }), set: () => {}, t })
    expect(s.props.fields.map(f => f.key)).toEqual(['moduleID', 'label', 'op', 'field', 'w', 'h'])
    expect(s.props.fields.find(f => f.key === 'field').options.map(o => o.value)).toEqual([
      'Score',
      'Fee',
    ])
    const none = R(metric, standalone, { moduleID: '2020', op: 'max' })
    expect(none.problems.map(p => p.text)).toEqual([
      'project.console.companion.blocks.kinds.Metric.problems.noNumbers{"module":"Course"}',
    ])
    expect(R(metric, standalone, { op: 'sum', field: 'Name' }).problems.map(p => p.key)).toEqual([
      'field',
    ])
  })

  it('gates on an empty label', () => {
    expect(R(metric, standalone, { label: '  ' }).problems.map(p => p.key)).toEqual(['label'])
  })

  it('gates with a pointer to the Data Layer when there is no module to count', () => {
    const r = R(metric, standalone, {}, [])
    expect(r.blocked.map(d => d.key)).toEqual(['modules'])
    expect(gateOf(r)).toBe('project.console.companion.blocks.deps.modules.gate')
    const s = buildStep(metric)(2, { draft: draft(standalone, {}, []), set: () => {}, t })
    expect(s.gate).toBe(true)
    expect(s.props.rows[0].toggle).toBe('')
  })
})

describe('Progress', () => {
  it('counts the module against a fixed ceiling, warning at 80% of it', () => {
    expect(warnDefault(100)).toBe(80)
    expect(warnDefault(250)).toBe(200)
    const r = R(progress, standalone, { max: '250' })
    expect(r.title).toBe(
      'project.console.companion.blocks.kinds.Progress.defaultTitle{"module":"Student"}',
    )
    expect(r.options).toEqual({
      value: { default: 0, moduleID: '101', filter: '', field: 'count', operation: '' },
      minValue: { default: 0, moduleID: '', filter: '', field: '', operation: '' },
      maxValue: { default: 250, moduleID: '', filter: '', field: '', operation: '' },
      display: {
        showValue: true,
        showRelative: true,
        showProgress: false,
        variant: 'success',
        thresholds: [{ value: 200, variant: 'warning' }],
      },
      refreshRate: 0,
      showRefresh: false,
    })
    valid(progress, r.options)
  })

  it('takes the warning typed, and none with the switch off', () => {
    expect(R(progress, standalone, { warn: '42' }).options.display.thresholds).toEqual([
      { value: 42, variant: 'warning' },
    ])
    const off = R(progress, standalone, { threshold: false, relative: false })
    expect(off.options.display).toMatchObject({ thresholds: [], showRelative: false })
  })

  it('gates a ceiling that is not a positive number, and a warning that is not a number', () => {
    expect(R(progress, standalone, { max: 'lots' }).problems.map(p => [p.key, p.step])).toEqual([
      ['max', 3],
    ])
    expect(R(progress, standalone, { max: '0' }).problems.map(p => p.key)).toEqual(['max'])
    expect(R(progress, standalone, { warn: 'soon' }).problems.map(p => [p.key, p.step])).toEqual([
      ['warn', 4],
    ])
  })
})

describe('RecordList', () => {
  it('maps module, rows per page and the switches', () => {
    const r = R(recordList, standalone, { perPage: '25', importexport: true, open: false })
    expect(r.title).toBe(
      'project.console.companion.blocks.kinds.RecordList.defaultTitle{"module":"Student"}',
    )
    expect(r.options).toEqual({
      moduleID: '101',
      fields: [],
      perPage: 25,
      hideAddButton: false,
      hideImportButton: false,
      allowExport: true,
      enableRecordPageNavigation: false,
    })
    valid(recordList, r.options)
  })

  it('a read-only register starts with new records and import/export off', () => {
    expect(R(recordList, standalone, { intents: ['register'] }).options).toMatchObject({
      hideAddButton: true,
      hideImportButton: true,
      allowExport: false,
      enableRecordPageNavigation: true,
      perPage: 10,
    })
  })
})

describe('RecordList on a record page', () => {
  const visit = mod('3030', 'Visit', [
    { name: 'When', label: 'When', kind: 'DateTime' },
    { name: 'Student', label: 'Student', kind: 'Record', options: { moduleID: '101' } },
  ])
  const modules = [student, course, visit]

  it('lists only the records of the page’s record when the module points back at it', () => {
    const r = R(recordList, recordPage, { moduleID: '3030' }, modules)
    expect(r.a.related).toBe(true)
    expect(r.options).toMatchObject({ moduleID: '3030', refField: 'Student' })
    valid(recordList, r.options)
    const s = buildStep(recordList)(4, {
      draft: draft(recordPage, { moduleID: '3030' }, modules),
      set: () => {},
      t,
    })
    expect(s.props.switches.find(w => w.key === 'related').label).toBe(
      'project.console.companion.blocks.kinds.RecordList.switches.related.label{"page":"Student","module":"Visit"}',
    )
  })

  it('lists every record when switched off, or when nothing points back', () => {
    const off = R(recordList, recordPage, { moduleID: '3030', related: false }, modules)
    expect(off.options.refField).toBeUndefined()
    const course = R(recordList, recordPage, { moduleID: '2020' }, modules)
    expect(course.options.refField).toBeUndefined()
    const s = buildStep(recordList)(4, {
      draft: draft(recordPage, { moduleID: '2020' }, modules),
      set: () => {},
      t,
    })
    expect(s.props.switches.map(w => w.key)).not.toContain('related')
    const list = R(recordList, standalone, { moduleID: '3030' }, modules)
    expect(list.options.refField).toBeUndefined()
  })
})

describe('Record', () => {
  it('starts tall enough for its fields', () => {
    expect(fitHeight(1)).toBe(20)
    expect(fitHeight(5)).toBe(51)
    expect(fitHeight(40)).toBe(90)
    expect(R(record, recordPage, {}).a.h).toBe(51)
    expect(R(record, recordPage, { mode: 'subset', fields: ['Name', 'Score'] }).a.h).toBe(24)
    expect(R(record, recordPage, { h: 30 }).a.h).toBe(30)
    const s = buildStep(record)(3, { draft: draft(recordPage), set: () => {}, t })
    expect(s.props.fields.find(f => f.key === 'h').options.map(o => o.value)).toEqual([
      20, 30, 40, 51,
    ])
  })

  it('warns, without stopping, when the page already has one for the same module', () => {
    const p = {
      ...recordPage,
      blocks: [{ blockID: '41', kind: 'Record', title: 'Student', options: {} }],
    }
    const s = buildStep(record)(3, { draft: draft(p), set: () => {}, t })
    expect(s.props.notes).toContain(
      'project.console.companion.blocks.duplicate{"kind":"Record","module":"Student"}',
    )
    expect(s.gate).toBe(false)
    const fresh = buildStep(record)(3, { draft: draft(recordPage), set: () => {}, t })
    expect(fresh.props.notes.join(' ')).not.toContain('duplicate')
  })

  it('shows every field of the page module, editable in place by default', () => {
    const r = R(record, recordPage, {})
    expect(r.title).toBe('Student')
    expect(r.options).toEqual({ fields: [], inlineRecordEditEnabled: true })
    valid(record, r.options)
  })

  it('a subset keeps the module order and drops what is no longer a field', () => {
    const r = R(record, recordPage, { mode: 'subset', fields: ['Score', 'Gone', 'Name'] })
    expect(r.options.fields).toEqual([{ name: 'Name' }, { name: 'Score' }])
    expect(R(record, recordPage, { intents: ['readOnly'] }).options.inlineRecordEditEnabled).toBe(
      false,
    )
  })

  it('gates a subset with nothing picked', () => {
    expect(R(record, recordPage, { mode: 'subset' }).problems.map(p => p.key)).toEqual(['fields'])
  })
})

describe('RecordRevisions', () => {
  it('maps the fields tracked, the order and preloading', () => {
    const r = R(recordRevisions, recordPage, { displayedFields: ['Fee', 'Name'] })
    expect(r.options).toEqual({
      displayedFields: ['Name', 'Fee'],
      sortDirection: 'desc',
      preload: false,
      refreshRate: 0,
      showRefresh: false,
    })
    valid(recordRevisions, r.options)
    const old = R(recordRevisions, recordPage, { newest: false, preload: true })
    expect(old.options).toMatchObject({ displayedFields: [], sortDirection: 'asc', preload: true })
  })

  it('offers to switch revisions on, and lists them outstanding when declined', () => {
    const on = R(recordRevisions, recordPage, {})
    expect(on.deps.find(d => d.key === 'revisions')).toMatchObject({
      ok: false,
      canCreate: true,
      staged: true,
    })
    const s = buildStep(recordRevisions)(2, { draft: draft(recordPage), set: () => {}, t })
    const row = s.props.rows.find(x => x.key === 'revisions')
    expect([row.ok, row.toggle]).toEqual([true, 'project.console.companion.blocks.deps.dontCreate'])
    expect(s.gate).toBe(false)
    const kept = R(recordRevisions, recordPage, {}, [mod('101', 'Student', [], true)])
    expect(kept.deps.find(d => d.key === 'revisions')).toMatchObject({ ok: true, canCreate: false })
  })
})
