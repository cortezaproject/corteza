import { compose, NoID } from '@planetcrust/human-js'
import { describe, expect, it, vi } from 'vitest'
import { runSteps } from '../shell'
import flow, {
  addModule,
  addRow,
  applySteps,
  buildStep,
  createPlan,
  editRow,
  landingOf,
  rebaseDraft,
  relationLines,
  removeRow,
  resultNote,
  seedDraft,
  toggleModule,
  touchedModules,
} from './dataLayer'

// Echoes the key and its parameters, so assertions read what was asked for.
const t = (key, params) => (params ? `${key}${JSON.stringify(params)}` : key)

const NS = '900'

const module = (moduleID, name, fields = [], extra = {}) =>
  new compose.Module({
    namespaceID: NS,
    moduleID,
    name,
    handle: name.replace(/\W/g, ''),
    createdAt: `2026-01-0${moduleID.length}T00:00:00Z`,
    fields: fields.map(f => compose.ModuleFieldMaker(f)),
    ...extra,
  })

const student = () =>
  module('101', 'Student', [
    { fieldID: '1', name: 'FullName', label: 'Full name', kind: 'String' },
    { fieldID: '2', name: 'Born', label: 'Born', kind: 'String' },
  ])

const apply = (draft, patch) => ({ ...draft, ...patch })

// A draft with existing Student and the new modules named, all ticked.
const draftWith = (names, live = [student()]) =>
  names.reduce((d, name) => apply(d, addModule(d, name)), seedDraft(live))

const keyOf = (draft, name) => draft.modules.find(e => e.name === name).key

// A namespace in memory behind the compose calls the flow makes.
const fakeAPI = (initial = []) => {
  const store = new Map(initial.map(m => [m.moduleID, m]))
  let next = 500
  let fieldID = 50
  const keep = m => {
    const saved = new compose.Module({
      ...m,
      fields: m.fields.map(f => ({
        ...f,
        fieldID: f.fieldID && f.fieldID !== NoID ? f.fieldID : String(fieldID++),
      })),
    })
    store.set(saved.moduleID, saved)
    return saved
  }
  return {
    store,
    moduleCreate: vi.fn(async m =>
      keep(
        new compose.Module({
          ...m,
          moduleID: String(next++),
          createdAt: new Date(Date.UTC(2026, 1, 1, 0, 0, next)),
        }),
      ),
    ),
    moduleUpdate: vi.fn(async m => keep(m)),
    moduleRead: vi.fn(async ({ moduleID }) => store.get(moduleID)),
  }
}

const ctxFor = composeAPI => ({ project: { config: { namespaceID: NS } }, composeAPI, t })

describe('flow 3.1 — seed and edits', () => {
  it('lists existing modules unticked, each field a locked row', () => {
    const draft = seedDraft([student()], {}, '  Advise students  ')
    expect(draft.purpose).toBe('Advise students')
    expect(draft.modules).toHaveLength(1)
    const [e] = draft.modules
    expect(e).toMatchObject({ key: '101', moduleID: '101', name: 'Student', on: false })
    expect(e.rows.map(r => [r.label, r.kind, r.fieldName])).toEqual([
      ['Full name', 'String', 'FullName'],
      ['Born', 'String', 'Born'],
    ])
  })

  it('adds a module of your own ticked, and refuses a blank or offered name', () => {
    const draft = draftWith(['Counselor'])
    expect(draft.modules.map(e => [e.key, e.name, e.on])).toEqual([
      ['101', 'Student', false],
      ['new-1', 'Counselor', true],
    ])
    expect(addModule(draft, '  ')).toEqual({})
    expect(addModule(draft, 'student')).toEqual({})
    expect(addModule(draft, 'COUNSELOR')).toEqual({})
  })

  it('guesses a new field’s kind from its name and refuses a name already there', () => {
    let draft = draftWith(['Counselor'])
    const key = keyOf(draft, 'Counselor')
    draft = apply(draft, addRow(draft, key, 'Date of birth'))
    expect(draft.modules[1].rows[0]).toMatchObject({
      label: 'Date of birth',
      kind: 'DateTime',
      fieldName: '',
    })
    expect(addRow(draft, key, 'date of BIRTH')).toEqual({})
    expect(addRow(draft, key, '')).toEqual({})
  })

  it('drops Multiple and the target with a kind that cannot hold them, and keeps an existing name', () => {
    let draft = draftWith(['Counselor'])
    draft = apply(draft, addRow(draft, 'new-1', 'Students'))
    draft = apply(draft, editRow(draft, 'new-1', 0, { kind: 'Record', target: '101', multi: true }))
    expect(draft.modules[1].rows[0]).toMatchObject({ kind: 'Record', target: '101', multi: true })
    draft = apply(draft, editRow(draft, 'new-1', 0, { kind: 'Bool' }))
    expect(draft.modules[1].rows[0]).toMatchObject({ kind: 'Bool', target: '', multi: false })

    draft = apply(draft, editRow(draft, '101', 0, { label: 'Renamed', kind: 'Email' }))
    expect(draft.modules[0].rows[0]).toMatchObject({ label: 'Full name', kind: 'Email' })
  })

  it('removes a new field only', () => {
    let draft = apply(draftWith([]), toggleModule(draftWith([]), '101'))
    draft = apply(draft, addRow(draft, '101', 'Phone'))
    expect(apply(draft, removeRow(draft, '101', 0)).modules[0].rows).toHaveLength(3)
    expect(apply(draft, removeRow(draft, '101', 2)).modules[0].rows.map(r => r.label)).toEqual([
      'Full name',
      'Born',
    ])
  })
})

describe('flow 3.1 — plan and apply', () => {
  // Student exists; Counselor and Session are new and point at each other
  // and at Student.
  const linked = () => {
    let d = draftWith(['Counselor', 'Session'])
    d = apply(d, toggleModule(d, '101'))
    d = apply(d, addRow(d, 'new-1', 'Sessions'))
    d = apply(d, editRow(d, 'new-1', 0, { kind: 'Record', target: 'new-2', multi: true }))
    d = apply(d, addRow(d, 'new-2', 'Counselor'))
    d = apply(d, editRow(d, 'new-2', 0, { kind: 'Record', target: 'new-1' }))
    d = apply(d, addRow(d, 'new-2', 'Student'))
    d = apply(d, editRow(d, 'new-2', 1, { kind: 'Record', target: '101' }))
    d = apply(d, editRow(d, '101', 1, { kind: 'DateTime' }))
    d = apply(d, addRow(d, '101', 'Counselor'))
    return apply(d, editRow(d, '101', 2, { kind: 'Record', target: 'new-1' }))
  }

  it('plans unique handles and keys, a first field for an empty module, and relations to new modules for later', () => {
    const live = [student(), module('102', 'Counselor 2')]
    let d = draftWith(['Counselor', 'Counselor-2', 'Empty', 'Empty!'], live)
    d = apply(d, addRow(d, 'new-1', 'Student'))
    d = apply(d, editRow(d, 'new-1', 0, { kind: 'Record', target: '101' }))
    d = apply(d, addRow(d, 'new-1', 'Peer'))
    d = apply(d, editRow(d, 'new-1', 1, { kind: 'Record', target: 'new-2' }))
    d = apply(d, addRow(d, 'new-1', 'Created at'))
    const plan = createPlan(d, { namespaceID: NS, firstField: 'Name' })
    expect(plan.map(c => [c.name, c.payload.handle])).toEqual([
      ['Counselor', 'counselor'],
      ['Counselor-2', 'counselor_2'],
      ['Empty', 'empty'],
      ['Empty!', 'empty_2'],
    ])
    const [counselor, , empty] = plan
    expect(
      counselor.payload.fields.map(f => [f.name, f.label, f.kind, f.options.moduleID || '']),
    ).toEqual([
      ['name', 'Name', 'String', ''],
      ['student', 'Student', 'Record', '101'],
      ['peer', 'Peer', 'Record', NoID],
      ['created_at', 'Created at', 'DateTime', ''],
    ])
    expect(counselor.links).toEqual([{ fieldName: 'peer', target: 'new-2' }])
    expect(empty.payload.fields.map(f => [f.label, f.kind])).toEqual([['Name', 'String']])
  })

  it('gives a new module a Name field first unless one of its fields names it', () => {
    let d = draftWith(['Counselor', 'Room'])
    d = apply(d, addRow(d, 'new-1', 'Notes'))
    d = apply(d, addRow(d, 'new-2', 'Notes'))
    d = apply(d, addRow(d, 'new-2', 'Room title'))
    const [counselor, room] = createPlan(d, { namespaceID: NS, firstField: 'Name' })
    expect(counselor.payload.fields.map(f => [f.name, f.kind])).toEqual([
      ['name', 'String'],
      ['notes', 'String'],
    ])
    expect(room.payload.fields.map(f => f.name)).toEqual(['notes', 'room_title'])
    const rows = buildStep(4, { draft: d, set: () => {}, t }).props.rows
    expect(rows.find(r => r.key === 'fields').value).toBe('Counselor (2) · Room (2)')
  })

  it('shows a relation by the name field of the module it points at', () => {
    let d = draftWith(['Counselor', 'Session'])
    d = apply(d, addRow(d, 'new-2', 'Counselor'))
    d = apply(d, editRow(d, 'new-2', 0, { kind: 'Record', target: 'new-1' }))
    d = apply(d, addRow(d, 'new-2', 'Student'))
    d = apply(d, editRow(d, 'new-2', 1, { kind: 'Record', target: '101' }))
    const [, session] = createPlan(d, { namespaceID: NS, firstField: 'Name' })
    const label = name => session.payload.fields.find(f => f.name === name).options.labelField
    expect(label('counselor')).toBe('name')
    expect(label('student')).toBe('FullName')
  })

  it('keeps the options a choice field is given, and gates the fields step until it has one', async () => {
    let d = draftWith(['Ticket'])
    d = apply(d, addRow(d, 'new-1', 'Priority'))
    d = apply(d, editRow(d, 'new-1', 0, { kind: 'Select' }))
    const gated = buildStep(3, { draft: d, set: () => {}, t })
    expect(gated.gate).toBe(true)
    expect(gated.gateNote).toBe(
      'project.console.companion.dataLayer.fields.optionsGate{"fields":"Priority"}',
    )
    expect(gated.props.rows[0]).toMatchObject({ kind: 'Select', options: [] })
    d = apply(d, editRow(d, 'new-1', 0, { options: ['Low', ' High ', 'Low', ''] }))
    expect(d.modules[1].rows[0].options).toEqual(['Low', 'High'])
    expect(buildStep(3, { draft: d, set: () => {}, t }).gate).toBe(false)
    const [ticket] = createPlan(d, { namespaceID: NS, firstField: 'Name' })
    const priority = ticket.payload.fields.find(f => f.name === 'priority')
    expect(priority.options.options.map(o => [o.value, o.text])).toEqual([
      ['Low', 'Low'],
      ['High', 'High'],
    ])
    d = apply(d, editRow(d, 'new-1', 0, { kind: 'String' }))
    expect(d.modules[1].rows[0].options).toEqual([])
  })

  it('folds a choice field’s options into an existing module', async () => {
    const api = fakeAPI([student()])
    let d = apply(draftWith([]), toggleModule(draftWith([]), '101'))
    d = apply(d, editRow(d, '101', 1, { kind: 'Select', options: ['Spring', 'Autumn'] }))
    expect(touchedModules(d).map(e => e.name)).toEqual(['Student'])
    expect((await runSteps(applySteps(d, ctxFor(api)))).ok).toBe(true)
    const born = api.store.get('101').fields.find(f => f.name === 'Born')
    expect(born.kind).toBe('Select')
    expect(born.options.options.map(o => o.value)).toEqual(['Spring', 'Autumn'])
  })

  it('creates, then points new modules at each other, then folds edits into the existing one', async () => {
    const api = fakeAPI([student()])
    const draft = linked()
    const steps = applySteps(draft, ctxFor(api))
    expect(steps.map(s => [s.type, s.key])).toEqual([
      ['create', 'new-1'],
      ['create', 'new-2'],
      ['link', 'new-1'],
      ['link', 'new-2'],
      ['update', '101'],
    ])
    const result = await runSteps(steps)
    expect(result.ok).toBe(true)

    const byName = name => [...api.store.values()].find(m => m.name === name)
    const target = (m, field) => m.fields.find(f => f.name === field).options.moduleID
    const counselor = byName('Counselor')
    const session = byName('Session')
    expect(target(counselor, 'sessions')).toBe(session.moduleID)
    expect(counselor.fields.find(f => f.name === 'sessions').isMulti).toBe(true)
    expect(target(session, 'counselor')).toBe(counselor.moduleID)
    expect(target(session, 'student')).toBe('101')

    const updated = api.store.get('101')
    expect(updated.fields.map(f => [f.name, f.kind])).toEqual([
      ['FullName', 'String'],
      ['Born', 'DateTime'],
      ['counselor', 'Record'],
    ])
    expect(target(updated, 'counselor')).toBe(counselor.moduleID)
    expect(updated.fields[1].fieldID).toBe('2')
    expect(api.moduleRead).toHaveBeenCalledWith({ namespaceID: NS, moduleID: '101' })
    expect(landingOf(result)).toBe(counselor.moduleID)
  })

  it('never removes an existing field and reads the module fresh before folding', async () => {
    const api = fakeAPI([student()])
    let d = apply(draftWith([]), toggleModule(draftWith([]), '101'))
    d = apply(d, addRow(d, '101', 'Phone'))
    // Somebody added a field since the draft was seeded.
    const fresh = student()
    fresh.fields.push(
      compose.ModuleFieldMaker({ fieldID: '3', name: 'Notes', label: 'Notes', kind: 'String' }),
    )
    api.store.set('101', fresh)
    const result = await runSteps(applySteps(d, ctxFor(api)))
    expect(result.ok).toBe(true)
    expect(api.store.get('101').fields.map(f => f.name)).toEqual([
      'FullName',
      'Born',
      'Notes',
      'phone',
    ])
    expect(landingOf(result)).toBe('101')
  })

  it('leaves a ticked existing module without edits alone', () => {
    const d = apply(draftWith([]), toggleModule(draftWith([]), '101'))
    expect(touchedModules(d)).toEqual([])
    expect(applySteps(d, ctxFor(fakeAPI([student()])))).toEqual([])
  })

  it('after a partial failure, a retry creates nothing twice and adds no field twice', async () => {
    const api = fakeAPI([student()])
    const draft = linked()
    const create = api.moduleCreate.getMockImplementation()
    let calls = 0
    api.moduleCreate.mockImplementation(async m => {
      if (++calls === 2) throw new Error('blocked')
      return create(m)
    })

    const first = await runSteps(applySteps(draft, ctxFor(api)))
    expect(first.ok).toBe(false)
    expect(first.applied.map(s => s.type)).toEqual(['create'])
    expect(first.failed.key).toBe('new-2')

    const rebased = rebaseDraft(draft, first)
    const counselorID = first.applied[0].value.moduleID
    const counselor = rebased.modules.find(e => e.name === 'Counselor')
    expect(counselor).toMatchObject({ key: counselorID, moduleID: counselorID, on: true })
    expect(counselor.rows.map(r => [r.label, r.fieldName, r.target])).toEqual([
      // the first field is labelled by the bundle; this t echoes its key
      ['project.console.dataLayer.firstField', 'project_console_datalayer_firstfield', ''],
      ['Sessions', 'sessions', 'new-2'],
    ])
    // Relations that pointed at the old key follow it.
    const sessionRows = rebased.modules.find(e => e.name === 'Session').rows
    expect(sessionRows[0].target).toBe(counselorID)
    expect(rebased.modules.find(e => e.key === '101').rows[2].target).toBe(counselorID)

    api.moduleCreate.mockImplementation(create)
    const retry = applySteps(rebased, ctxFor(api))
    expect(retry.map(s => [s.type, s.key])).toEqual([
      ['create', 'new-2'],
      ['update', '101'],
      ['update', counselorID],
    ])
    expect((await runSteps(retry)).ok).toBe(true)
    expect([...api.store.values()].filter(m => m.name === 'Counselor')).toHaveLength(1)
    const session = [...api.store.values()].find(m => m.name === 'Session')
    expect(
      api.store.get(counselorID).fields.find(f => f.name === 'sessions').options.moduleID,
    ).toBe(session.moduleID)

    // A second failure after the existing module was updated: its new field
    // is not added again on the next retry.
    const again = rebaseDraft(rebased, {
      applied: [{ type: 'update', key: '101', value: api.store.get('101') }],
    })
    expect(again.modules.find(e => e.key === '101').rows.map(r => r.fieldName)).toEqual([
      'FullName',
      'Born',
      'counselor',
    ])
  })

  it('reopening after a full apply turns the created modules into existing ones', async () => {
    const api = fakeAPI([student()])
    const draft = linked()
    await runSteps(applySteps(draft, ctxFor(api)))
    const reopened = seedDraft([...api.store.values()], draft)
    expect(reopened.modules.every(e => e.moduleID)).toBe(true)
    expect(reopened.modules.filter(e => e.on).map(e => e.name)).toEqual([
      'Student',
      'Counselor',
      'Session',
    ])
    expect(touchedModules(reopened)).toEqual([])
    expect(applySteps(reopened, ctxFor(api))).toEqual([])
  })
})

describe('flow 3.1 — review, result and steps', () => {
  it('summarises the brief, modules, new modules, fields and relations', () => {
    let d = draftWith(['Counselor'])
    d = apply(d, toggleModule(d, '101'))
    d = apply(d, addRow(d, '101', 'Counselor'))
    d = apply(d, editRow(d, '101', 2, { kind: 'Record', target: 'new-1' }))
    expect(relationLines(d)).toEqual(['Student → Counselor'])
    const rows = buildStep(4, { draft: d, set: () => {}, t }).props.rows
    expect(rows.map(r => [r.key, r.value, r.step])).toEqual([
      ['brief', 'project.console.companion.dataLayer.review.notStated', 1],
      ['modules', 'Student, Counselor', 2],
      ['new', 'Counselor', 2],
      ['fields', 'Student (3) · Counselor (1)', 3],
      ['relations', 'Student → Counselor', 3],
    ])
  })

  it('says none is new when everything picked exists', () => {
    const d = apply(draftWith(['Counselor']), toggleModule(draftWith(['Counselor']), 'new-1'))
    const rows = buildStep(4, { draft: apply(d, toggleModule(d, '101')), set: () => {}, t }).props
      .rows
    expect(rows.find(r => r.key === 'new').value).toBe(
      'project.console.companion.dataLayer.review.noneNew',
    )
    expect(rows.find(r => r.key === 'relations').value).toBe(
      'project.console.companion.dataLayer.review.none',
    )
  })

  it('words the result for created, updated and unchanged', () => {
    const tt = (key, p) =>
      ({
        'project.console.companion.dataLayer.result.created': `${p?.count} created: ${p?.names}`,
        'project.console.companion.dataLayer.result.createdOnly': `${p?.created}.`,
        'project.console.companion.dataLayer.result.createdAndUpdated': `${p?.created} · ${p?.updated} updated.`,
        'project.console.companion.dataLayer.result.updated': `fields updated on ${p?.updated}.`,
        'project.console.companion.dataLayer.result.none': 'No change.',
      })[key]
    let d = draftWith(['Counselor', 'Session'])
    expect(resultNote(tt, d)).toBe('2 created: Counselor, Session.')
    d = apply(d, toggleModule(d, '101'))
    d = apply(d, editRow(d, '101', 1, { kind: 'DateTime' }))
    expect(resultNote(tt, d)).toBe('2 created: Counselor, Session · Student updated.')
    d = apply(d, toggleModule(d, 'new-1'))
    d = apply(d, toggleModule(d, 'new-2'))
    expect(resultNote(tt, d)).toBe('fields updated on Student.')
    d = apply(d, editRow(d, '101', 1, { kind: 'String' }))
    expect(resultNote(tt, d)).toBe('No change.')
    expect(flow.result(d, { t: tt })).toBe('No change.')
  })

  it('gates the modules step until one is ticked, and the fields step on a blank name', () => {
    const empty = seedDraft([student()])
    expect(buildStep(2, { draft: empty, set: () => {}, t }).gate).toBe(true)
    let d = draftWith(['Counselor'])
    expect(buildStep(2, { draft: d, set: () => {}, t }).gate).toBe(false)
    d = apply(d, addRow(d, 'new-1', 'Notes'))
    expect(buildStep(3, { draft: d, set: () => {}, t }).gate).toBe(false)
    d = apply(d, editRow(d, 'new-1', 0, { label: ' ' }))
    expect(buildStep(3, { draft: d, set: () => {}, t }).gate).toBe(true)
  })

  it('pages through the ticked modules and offers every existing and ticked new module as a target', () => {
    let d = draftWith(['Counselor', 'Session'])
    d = apply(d, toggleModule(d, 'new-2'))
    d = apply(d, addRow(d, 'new-1', 'Student id'))
    const set = vi.fn()
    const built = buildStep(3, { draft: d, set, t })
    expect(built.kind).toBe('rows')
    expect(built.props.pager).toMatchObject({ title: 'Counselor', canPrev: false, canNext: false })
    expect(built.props.rows[0]).toMatchObject({ kind: 'Record', removable: true, locked: false })
    expect(built.props.rows[0].targets.map(o => o.label)).toEqual(['Student', 'Counselor'])
    expect(built.props.kinds).toHaveLength(11)
  })

  it('opens the prompt with the purpose chip only when the project has a description', () => {
    const without = buildStep(1, { draft: seedDraft([]), set: () => {}, t })
    expect(without.kind).toBe('prompt')
    expect(without.props.ideas).toEqual([])
    const set = vi.fn()
    const withPurpose = buildStep(1, { draft: seedDraft([], {}, 'Advise students'), set, t })
    expect(withPurpose.props.ideas).toHaveLength(1)
    withPurpose.on.idea('purpose')
    expect(set).toHaveBeenCalledWith({ brief: 'Advise students' })
  })

  it('is offered on a draft version with a namespace', () => {
    const project = { config: { namespaceID: NS } }
    expect(flow.available({ project, editable: true })).toBe(true)
    expect(flow.available({ project, editable: false })).toBe(false)
    expect(flow.available({ project: { config: { namespaceID: NoID } }, editable: true })).toBe(
      false,
    )
  })

  it('opens the first created module, else the first updated, once applied', () => {
    const openPanel = vi.fn()
    flow.afterApply(
      {
        applied: [
          { type: 'update', value: { moduleID: '1' } },
          { type: 'create', value: { moduleID: '2' } },
        ],
      },
      { openPanel },
    )
    expect(openPanel).toHaveBeenCalledWith('2')
    expect(landingOf({ applied: [{ type: 'update', value: { moduleID: '1' } }] })).toBe('1')
    expect(landingOf({ applied: [] })).toBe('')
  })
})
