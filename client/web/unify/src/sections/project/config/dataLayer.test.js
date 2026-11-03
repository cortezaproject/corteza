import { compose, handleFrom } from '@planetcrust/human-js'
import yaml from 'js-yaml'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import {
  allowsMulti,
  FIELD_KINDS,
  fieldExcerpt,
  fieldNameFor,
  guessKind,
  isRelation,
  kindCount,
  kindIcon,
  kindLabelKey,
  moduleHandleFor,
  moduleIdentity,
  namedFields,
  optionLabel,
  selectOptions,
  optionValueFor,
  withSelectOptions,
  DEFAULT_KINDS,
  defaultOf,
  defaultValueFor,
  defaultLabel,
  calculatedOf,
  MODULE_ICONS,
  withModuleUi,
  DEFAULT_MODULE_ICON,
  moduleSnapshot,
  newModulePayload,
  nextModuleNumber,
  relabelledFieldName,
  relationCount,
  relationTargets,
  sortModules,
  userFields,
  withKind,
  withSelectValues,
} from './dataLayer'

const field = (label, kind = 'String', extra = {}) => ({
  name: handleFrom(label),
  label,
  kind,
  ...extra,
})

const student = {
  name: 'Student',
  fields: [
    field('First Name'),
    field('Last Name'),
    field('Date of Birth', 'DateTime'),
    field('Current interests', 'String', { isMulti: true }),
    field('Active', 'Bool'),
    field('Full Name'),
    field('Counsellor', 'Record', { options: { moduleID: '42' } }),
    field('Mentor', 'Record', { options: { moduleID: '0' } }),
    { name: 'createdAt', label: 'Created at', kind: 'DateTime', isSystem: true },
  ],
}

describe('field kinds', () => {
  it('lists the eleven kinds, the design five first', () => {
    expect(FIELD_KINDS).toHaveLength(11)
    expect(FIELD_KINDS.slice(0, 5)).toEqual(['String', 'Number', 'DateTime', 'Bool', 'Record'])
  })

  it('gives every kind its own icon and a label key', () => {
    const icons = FIELD_KINDS.map(kindIcon)
    expect(new Set(icons).size).toBe(FIELD_KINDS.length)
    expect(icons.every(i => i.startsWith('pi pi-'))).toBe(true)
    expect(kindLabelKey('Bool')).toBe('project.console.dataLayer.kinds.Bool')
    expect(kindLabelKey('Hologram')).toBe('')
    expect(kindIcon('Hologram')).toBe('pi pi-question-circle')
  })

  it('labels every kind, the design five as the design names them', () => {
    const repo = join(__dirname, '..', '..', '..', '..', '..', '..', '..')
    const locale = yaml.load(
      readFileSync(join(repo, 'locale/en/human-webapp/project.yaml'), 'utf8'),
    )
    const lookup = key =>
      key
        .split('.')
        .slice(1)
        .reduce((node, k) => node?.[k], locale)
    expect(FIELD_KINDS.filter(k => !lookup(kindLabelKey(k)))).toEqual([])
    expect(
      ['String', 'Number', 'DateTime', 'Bool', 'Record'].map(k => lookup(kindLabelKey(k))),
    ).toEqual(['Text', 'Number', 'Date and Time', 'Checkbox (Y/N)', 'Relation'])
  })

  it('allows Multiple on every kind but Bool', () => {
    expect(FIELD_KINDS.filter(k => !allowsMulti(k))).toEqual(['Bool'])
    expect(allowsMulti('Hologram')).toBe(false)
  })
})

describe('module facts', () => {
  it('leaves system fields out', () => {
    expect(userFields(student).map(f => f.name)).not.toContain('createdAt')
    expect(userFields({})).toEqual([])
  })

  it('counts distinct kinds and targeted Record fields', () => {
    expect(kindCount(student)).toBe(4)
    expect(relationCount(student)).toBe(1)
    expect(isRelation(student.fields[6])).toBe(true)
    expect(isRelation(student.fields[7])).toBe(false)
    expect(relationCount({ fields: [] })).toBe(0)
  })

  it('excerpts the first five labels, with an ellipsis when there are more', () => {
    expect(fieldExcerpt(student)).toBe(
      'First Name, Last Name, Date of Birth, Current interests, Active, …',
    )
    expect(fieldExcerpt({ fields: student.fields.slice(0, 2) })).toBe('First Name, Last Name')
    expect(fieldExcerpt({ fields: [{ name: 'Code', kind: 'String' }] })).toBe('Code')
    expect(fieldExcerpt({ fields: [] })).toBe('')
  })

  it('sorts modules by creation, ties by ID', () => {
    const sorted = sortModules([
      { name: 'Students', moduleID: '516089987721592833', createdAt: '2026-09-02T00:00:00Z' },
      { name: 'Early', moduleID: '9', createdAt: '2026-09-01T00:00:00Z' },
      { name: 'Module 2', moduleID: '516089987722444801', createdAt: '2026-09-02T00:00:00Z' },
      { name: 'Short', moduleID: '99', createdAt: '2026-09-02T00:00:00Z' },
    ])
    expect(sorted.map(m => m.name)).toEqual(['Early', 'Short', 'Students', 'Module 2'])
  })
})

describe('identifiers', () => {
  it('keys a new field uniquely within its module', () => {
    const m = { fields: [{ name: 'new_field' }, { name: 'New_Field_2' }] }
    expect(fieldNameFor('New field', m)).toBe('new_field_3')
    expect(fieldNameFor('Date of birth', m)).toBe('date_of_birth')
    expect(fieldNameFor('Čas prihoda', m)).toBe('cas_prihoda')
    expect(fieldNameFor('1st contact', m)).toBe('field_1st_contact')
    expect(fieldNameFor('?', m)).toBe('field')
  })

  it('never keys a field with a reserved name', () => {
    expect(fieldNameFor('ID', { fields: [] })).toBe('id_2')
    expect(fieldNameFor('in', { fields: [] })).toBe('in_2')
    expect(fieldNameFor('Meta', { fields: [] })).toBe('meta_2')
    expect(fieldNameFor('Count', { fields: [] })).toBe('count_2')
    expect(fieldNameFor('Nil', { fields: [] })).toBe('nil_2')
    expect(fieldNameFor('Created at', { fields: [] })).toBe('created_at')
  })

  it('derives a module handle unique within the namespace', () => {
    expect(moduleHandleFor('Module 1', [{ handle: 'module_1' }])).toBe('module_1_2')
    expect(moduleHandleFor('Student', [{ handle: 'module_1' }, { handle: '' }])).toBe('student')
    expect(moduleHandleFor('—', [])).toBe('module')
  })

  it('picks the smallest unused module number', () => {
    const nameOf = n => `Module ${n}`
    expect(nextModuleNumber([], nameOf)).toBe(1)
    expect(nextModuleNumber([{ name: 'Module 1' }, { name: 'Module 3' }], nameOf)).toBe(2)
    expect(nextModuleNumber([{ name: 'Module 1' }, { name: 'Module 2' }], nameOf)).toBe(3)
  })
})

describe('edits', () => {
  it('builds a new module with one text field named after its label', () => {
    const m = newModulePayload({
      namespaceID: '7',
      name: 'Module 2',
      fieldLabel: 'Name',
      modules: [{ handle: 'module_2' }],
    })
    expect(m.handle).toBe('module_2_2')
    expect(m.fields.map(f => [f.name, f.label, f.kind])).toEqual([['name', 'Name', 'String']])
    expect(m.meta).toBeTruthy()
  })

  it('retypes a field keeping its key, label and id', () => {
    const f = compose.ModuleFieldMaker({
      fieldID: '9',
      name: 'Tags',
      label: 'Tags',
      kind: 'String',
      isMulti: true,
    })
    const n = withKind(f, 'Number')
    expect([n.fieldID, n.name, n.label, n.kind, n.isMulti]).toEqual([
      '9',
      'Tags',
      'Tags',
      'Number',
      true,
    ])
    expect(withKind(f, 'Bool').isMulti).toBe(false)
    expect(withKind(f, 'Record').options.moduleID).toBe('0')
  })

  it('sets select options keeping what is known about kept values', () => {
    const f = compose.ModuleFieldMaker({
      kind: 'Select',
      options: { options: [{ value: 'a', text: 'Alpha', style: {} }] },
    })
    expect(withSelectValues(f, ['a', 'b'])).toMatchObject([
      { value: 'a', text: 'Alpha' },
      { value: 'b', text: 'b' },
    ])
  })

  it('snapshots the edited facts only', () => {
    const a = { name: 'M', fields: [field('A')] }
    const b = { name: 'M', fields: [field('A', 'String', { fieldID: '3', isSystem: false })] }
    expect(moduleSnapshot(a)).toBe(moduleSnapshot(b))
    expect(moduleSnapshot(a)).not.toBe(moduleSnapshot({ name: 'N', fields: a.fields }))
    expect(moduleSnapshot(a)).not.toBe(
      moduleSnapshot({ name: 'M', fields: [field('A', 'Number')] }),
    )
  })

  it('snapshots the labels, whatever order their keys come in', () => {
    const a = { name: 'M', fields: [], labels: { gdpr: '', tier: '' } }
    expect(moduleSnapshot(a)).toBe(moduleSnapshot({ ...a, labels: { tier: '', gdpr: '' } }))
    expect(moduleSnapshot(a)).not.toBe(moduleSnapshot({ ...a, labels: { gdpr: '' } }))
    expect(moduleSnapshot({ ...a, labels: undefined })).toBe(moduleSnapshot({ ...a, labels: {} }))
  })
})

describe('kind guess', () => {
  it('reads a kind from a field name', () => {
    const cases = {
      'Date of birth': 'DateTime',
      'Created at': 'DateTime',
      Deadline: 'DateTime',
      Score: 'Number',
      Age: 'Number',
      Headcount: 'Number',
      'Is enrolled': 'Bool',
      Active: 'Bool',
      'Counselor id': 'Record',
      counselor_ref: 'Record',
      'Full name': 'String',
      Message: 'String',
      Account: 'String',
      '': 'String',
      Email: 'Email',
      'Contact email': 'Email',
      'E-mail address': 'Email',
      Website: 'Url',
      URL: 'Url',
      'Profile link': 'Url',
      Photo: 'File',
      Image: 'File',
      Attachment: 'File',
      'Signed contract document': 'File',
      Approved: 'Bool',
      'Is urgent': 'Bool',
      'Has parking': 'Bool',
      'Approved at': 'DateTime',
      'Annual leave days': 'Number',
      'Days requested': 'Number',
      'Item count': 'Number',
      'Invoice amount': 'Number',
      Total: 'Number',
      'Email sent date': 'DateTime',
      Holidays: 'String',
    }
    for (const [name, kind] of Object.entries(cases))
      expect([name, guessKind(name)]).toEqual([name, kind])
  })
})

describe('field key on relabel', () => {
  const mod = (...fields) => ({ name: 'M', fields })
  const newField = (name, label = 'New field') => ({ name, label, kind: 'String' })

  it('takes its key from the first label a new field is given while the module has no records', () => {
    const a = newField('new_field')
    const m = mod(a, newField('new_field_2'), field('Score'))
    const opts = { hasRecords: false, defaultLabel: 'New field' }
    expect(relabelledFieldName(a, 'Points', m, opts)).toBe('points')
    expect(relabelledFieldName(a, 'Score', m, opts)).toBe('score_2')
    expect(relabelledFieldName(m.fields[1], 'Annual leave days', m, opts)).toBe('annual_leave_days')
    expect(relabelledFieldName(a, 'New field', m, opts)).toBe('new_field')
  })

  it('keeps the key once records hold the field, or once it was named', () => {
    const a = newField('new_field')
    const m = mod(a, field('Score'))
    expect(
      relabelledFieldName(a, 'Points', m, { hasRecords: true, defaultLabel: 'New field' }),
    ).toBe('new_field')
    expect(
      relabelledFieldName(m.fields[1], 'Points', m, {
        hasRecords: false,
        defaultLabel: 'New field',
      }),
    ).toBe('score')
    expect(relabelledFieldName(a, '!!!', m, { hasRecords: false, defaultLabel: 'New field' })).toBe(
      'new_field',
    )
  })
})

describe('relation targets', () => {
  it('names each Record field and the module it points at, skipping unset targets', () => {
    const modules = [{ moduleID: '42', name: 'Counsellor' }]
    expect(relationTargets(student, modules)).toEqual([
      { field: 'Counsellor', target: 'Counsellor' },
    ])
  })

  it('falls back to the target ID when the module is not listed', () => {
    expect(relationTargets(student, [])).toEqual([{ field: 'Counsellor', target: '42' }])
  })
})

describe('module identity', () => {
  const isHue = h => ['teal', 'indigo'].includes(h)

  it('uses the stored icon and hue', () => {
    const m = { moduleID: '1', name: 'Ticket', meta: { ui: { icon: 'pi pi-star', hue: 'teal' } } }
    expect(moduleIdentity(m, isHue)).toEqual({ icon: 'pi pi-star', hue: 'teal' })
  })

  it('ignores a stored icon or hue that is not one', () => {
    const m = { moduleID: '1', name: 'Ticket', meta: { ui: { icon: 'fa fa-star', hue: 'nope' } } }
    const { icon, hue } = moduleIdentity(m, isHue)
    expect(icon).toBe('pi pi-ticket')
    expect(hue).not.toBe('nope')
  })

  it('guesses the icon from the name or handle', () => {
    expect(moduleIdentity({ name: 'Customer' }).icon).toBe('pi pi-user')
    expect(moduleIdentity({ name: 'Ticket message' }).icon).toBe('pi pi-comments')
    expect(moduleIdentity({ name: 'X', handle: 'kb_article' }).icon).toBe('pi pi-book')
    expect(moduleIdentity({ name: 'Widget' }).icon).toBe(DEFAULT_MODULE_ICON)
  })

  it('gives a module the same hue in every version, and spreads hues across modules', () => {
    const hueOf = handle =>
      moduleIdentity({ moduleID: String(Math.random()), handle, name: 'M' }).hue
    expect(hueOf('customer')).toBe(hueOf('customer'))
    const hues = new Set(['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h'].map(hueOf))
    expect(hues.size).toBeGreaterThan(3)
    expect(hues.has('red')).toBe(false)
  })
})

describe('stored module icon and hue', () => {
  it('sets the icon and hue beside what the meta already holds', () => {
    const meta = withModuleUi(
      { description: 'D', ui: { other: 1 } },
      { icon: 'pi pi-box', hue: 'teal' },
    )
    expect(meta).toEqual({ description: 'D', ui: { other: 1, icon: 'pi pi-box', hue: 'teal' } })
  })

  it('clears a value set empty and keeps one left out', () => {
    const meta = withModuleUi({ ui: { icon: 'pi pi-box', hue: 'teal' } }, { icon: '' })
    expect(meta.ui).toEqual({ hue: 'teal' })
  })

  it('offers every guessed icon and the default once', () => {
    expect(MODULE_ICONS[0]).toBe(DEFAULT_MODULE_ICON)
    expect(new Set(MODULE_ICONS).size).toBe(MODULE_ICONS.length)
    expect(MODULE_ICONS).toContain(moduleIdentity({ name: 'Customer' }).icon)
  })

  it('counts a changed icon or hue as an edit to save', () => {
    const m = { name: 'M', meta: {}, fields: [] }
    const before = moduleSnapshot(m)
    expect(moduleSnapshot({ ...m, meta: withModuleUi(m.meta, { hue: 'teal' }) })).not.toBe(before)
    expect(moduleSnapshot({ ...m, meta: withModuleUi(m.meta, { icon: 'pi pi-box' }) })).not.toBe(
      before,
    )
  })
})

describe('select options by label', () => {
  const tier = compose.ModuleFieldMaker({ name: 'tier', kind: 'Select' })
  tier.options.options = [
    { value: 'standard', text: 'Standard', style: { textColor: '#fff' } },
    { value: 'plus', text: '' },
  ]

  it('reads an option by its label, its value without one', () => {
    expect(optionLabel({ value: 'plus', text: '' })).toBe('plus')
    expect(selectOptions(tier)).toEqual([
      { value: 'standard', text: 'Standard' },
      { value: 'plus', text: 'plus' },
    ])
  })

  it('makes a value from a label, numbered when taken', () => {
    expect(optionValueFor('Very happy')).toBe('very_happy')
    expect(optionValueFor('Čakanje na stranko')).toBe('cakanje_na_stranko')
    expect(optionValueFor('Plus', ['plus'])).toBe('plus2')
    expect(optionValueFor('!!!')).toBe('option')
  })

  it('keeps the style of an option it already had and renames its label', () => {
    const next = withSelectOptions(tier, [
      { value: 'standard', text: 'Basic' },
      { value: 'gold', text: 'Gold' },
    ])
    expect(next[0]).toMatchObject({
      value: 'standard',
      text: 'Basic',
      style: { textColor: '#fff' },
    })
    expect(next[1]).toMatchObject({ value: 'gold', text: 'Gold' })
  })
})

describe('default and calculated values', () => {
  const f = (kind, extra = {}) => ({ kind, name: 'x', options: {}, ...extra })

  it('reads the first stored default, empty without one', () => {
    expect(defaultOf(f('String', { defaultValue: [{ name: '', value: 'hi' }] }))).toBe('hi')
    expect(defaultOf(f('String', { defaultValue: [{ value: '' }] }))).toBe('')
    expect(defaultOf(f('String'))).toBe('')
  })

  it('writes one default or clears it', () => {
    expect(defaultValueFor('open')).toEqual([{ name: '', value: 'open' }])
    expect(defaultValueFor(3)).toEqual([{ name: '', value: '3' }])
    expect(defaultValueFor('')).toEqual([])
  })

  it('reads a default as people do: option label, yes or no, else the value', () => {
    const status = f('Select', {
      options: { options: [{ value: 'new', text: 'New' }] },
      defaultValue: [{ value: 'new' }],
    })
    expect(defaultLabel(status)).toBe('New')
    expect(
      defaultLabel(f('Bool', { defaultValue: [{ value: '1' }] }), y => (y ? 'Yes' : 'No')),
    ).toBe('Yes')
    expect(defaultLabel(f('Number', { defaultValue: [{ value: '5' }] }))).toBe('5')
  })

  it('offers a default only for single typed kinds', () => {
    expect(DEFAULT_KINDS).not.toContain('Record')
    expect(DEFAULT_KINDS).toContain('Select')
  })

  it('reads the calculating expression', () => {
    expect(calculatedOf(f('String', { expressions: { value: 'a + b' } }))).toBe('a + b')
    expect(calculatedOf(f('String'))).toBe('')
  })

  it('counts a changed default, formula, label of an option or required flag as an edit', () => {
    const m = () => ({
      name: 'M',
      meta: {},
      fields: [f('Select', { options: { options: [{ value: 'a', text: 'A' }] } })],
    })
    const before = moduleSnapshot(m())
    const edit = fn => {
      const x = m()
      fn(x.fields[0])
      return moduleSnapshot(x)
    }
    expect(edit(x => (x.defaultValue = [{ value: 'a' }]))).not.toBe(before)
    expect(edit(x => (x.expressions = { value: '1' }))).not.toBe(before)
    expect(edit(x => (x.options.options[0].text = 'B'))).not.toBe(before)
    expect(edit(x => (x.isRequired = true))).not.toBe(before)
  })
})

describe('namedFields', () => {
  it('gives the named fields in the order named, a missing one as itself', () => {
    const module = {
      fields: [
        { name: 'email', label: 'Email', kind: 'Email', isRequired: true },
        { name: 'name', label: 'Full name', kind: 'String' },
      ],
    }
    expect(namedFields(module, ['name', 'gone', 'email'])).toEqual([
      { name: 'name', label: 'Full name', kind: 'String' },
      { name: 'gone', kind: '' },
      { name: 'email', label: 'Email', kind: 'Email', isRequired: true },
    ])
    expect(namedFields(undefined, ['x'])).toEqual([{ name: 'x', kind: '' }])
  })
})
