import { describe, expect, it } from 'vitest'
import { compose } from '@planetcrust/human-js'
import { moduleSnapshot, withKind } from './dataLayer'
import {
  addRule,
  fieldRules,
  isCompleteRule,
  otherFieldsFor,
  presetsFor,
  removeRule,
  renameInRules,
  ruleCount,
  rulesOf,
  ruleListsOf,
  setUniqueMode,
  uniqueMode,
  validatorTest,
} from './dataLayerRules'

const moduleWith = (fields, config = {}) => new compose.Module({ name: 'Student', fields, config })

const student = () =>
  moduleWith([
    {
      name: 'Name',
      kind: 'String',
      isRequired: true,
      expressions: {
        sanitizers: ['trim(value)', 'toUpper(trim(value))'],
        formatters: ['toLower(value)'],
      },
    },
    {
      name: 'Score',
      kind: 'Number',
      expressions: {
        validators: [
          { test: 'values.Score < 0 || values.Score > 5', error: 'Score is 0 to 5' },
          { test: 'value == "x"', error: 'No x' },
        ],
      },
    },
    { name: 'Starts', kind: 'DateTime' },
    { name: 'Ends', kind: 'DateTime' },
    { name: 'Done', kind: 'Bool' },
  ])

describe('rulesOf', () => {
  it('reads a known expression as its preset and anything else as custom', () => {
    const san = rulesOf(student(), 'sanitization')
    expect(san.map(r => [r.field.name, r.preset, r.expr])).toEqual([
      ['Name', 'trim', 'trim(value)'],
      ['Name', '', 'toUpper(trim(value))'],
    ])
  })

  it('reads a validator preset with its parameters', () => {
    const [range, custom] = rulesOf(student(), 'validation').filter(r => r.field.name === 'Score')
    expect(range).toMatchObject({
      preset: 'range',
      params: { min: 0, max: 5 },
      error: 'Score is 0 to 5',
    })
    expect(custom).toMatchObject({ preset: '', expr: 'value == "x"', error: 'No x' })
  })

  it('leads a required field with its required rule and counts it', () => {
    const val = rulesOf(student(), 'validation')
    expect(val[0]).toMatchObject({ preset: 'required', required: true })
    expect(val[0].field.name).toBe('Name')
    expect(ruleCount(student(), 'validation')).toBe(3)
    expect(ruleCount(student(), 'formatting')).toBe(1)
  })

  // A preset recognised for another field's name would let the card claim a
  // check on the wrong field.
  it('does not read another field reference as a preset of this one', () => {
    const m = moduleWith([
      {
        name: 'A',
        kind: 'Number',
        expressions: { validators: [{ test: 'values.B <= 0', error: 'e' }] },
      },
    ])
    expect(rulesOf(m, 'validation')[0].preset).toBe('')
  })
})

describe('validator presets', () => {
  const f = { name: 'Score', kind: 'Number' }

  it('round-trips each preset through its test', () => {
    const m = student()
    const cases = [
      ['locked', {}],
      ['positive', {}],
      ['range', { min: 1, max: 10 }],
    ]
    for (const [preset, params] of cases) {
      const field = m.fields.find(x => x.name === 'Score')
      field.expressions = { validators: [{ test: validatorTest(preset, f, params), error: 'e' }] }
      expect(rulesOf(m, 'validation').find(r => r.field === field)).toMatchObject({
        preset,
        params,
      })
    }
    const ends = m.fields.find(x => x.name === 'Ends')
    ends.expressions = {
      validators: [{ test: validatorTest('after', ends, { other: 'Starts' }), error: 'e' }],
    }
    expect(rulesOf(m, 'validation').find(r => r.field === ends)).toMatchObject({
      preset: 'after',
      params: { other: 'Starts' },
    })
  })

  it('offers the presets that suit the kind', () => {
    expect(presetsFor('validation', f)).toEqual(['locked', 'positive', 'range', 'onlyIf'])
    expect(presetsFor('validation', { kind: 'DateTime' })).toEqual(['locked', 'after', 'onlyIf'])
    expect(presetsFor('sanitization', { kind: 'Number' })).toEqual([])
    expect(presetsFor('formatting', { kind: 'String' })).toEqual(['upper', 'lower', 'trim'])
  })

  it('points After at the other date fields and Only if at the checkboxes', () => {
    const m = student()
    const ends = m.fields.find(x => x.name === 'Ends')
    expect(otherFieldsFor('after', ends, m).map(x => x.name)).toEqual(['Starts'])
    expect(otherFieldsFor('onlyIf', ends, m).map(x => x.name)).toEqual(['Done'])
  })
})

describe('editing rules', () => {
  it('adds and removes by position', () => {
    const m = student()
    const name = m.fields[0]
    addRule(name, 'formatting', 'toUpper(value)')
    expect(name.expressions.formatters).toEqual(['toLower(value)', 'toUpper(value)'])
    removeRule(name, 'formatting', 0)
    expect(name.expressions.formatters).toEqual(['toUpper(value)'])
  })

  it('refuses a blank expression or a validator without a message', () => {
    expect(isCompleteRule('sanitization', '  ')).toBe(false)
    expect(isCompleteRule('validation', { test: 'value == ""', error: '' })).toBe(false)
    expect(isCompleteRule('validation', { test: 'value == ""', error: 'Needed' })).toBe(true)
  })

  it('changes the snapshot, so the module saves', () => {
    const m = student()
    const before = moduleSnapshot(m)
    addRule(m.fields[0], 'sanitization', 'toLower(value)')
    expect(moduleSnapshot(m)).not.toBe(before)
  })

  it('keeps rules and uniqueness across a kind change', () => {
    const name = student().fields[0]
    name.options.isUnique = true
    const next = withKind(name, 'Email')
    expect(next.expressions.sanitizers).toEqual(['trim(value)', 'toUpper(trim(value))'])
    expect(next.options.isUnique).toBe(true)
  })

  it('points presets and uniqueness at a renamed field, leaving custom rules', () => {
    const m = student()
    setUniqueMode(m, m.fields[2], 'ignore-case')
    const ends = m.fields[3]
    ends.expressions = {
      validators: [
        { test: 'values.Ends <= values.Starts', error: 'e' },
        { test: 'values.Starts == ""', error: 'c' },
      ],
    }
    m.fields[2].name = 'Begins'
    renameInRules(m, 'Starts', 'Begins')
    expect(ends.expressions.validators.map(v => v.test)).toEqual([
      'values.Ends <= values.Begins',
      'values.Starts == ""',
    ])
    expect(m.config.recordDeDup.rules[0].constraints[0].attribute).toBe('Begins')
  })
})

describe('uniqueness', () => {
  it('stores Exact as isUnique and the other modes as a strict one-field rule', () => {
    const m = student()
    const name = m.fields[0]
    setUniqueMode(m, name, 'exact')
    expect(name.options.isUnique).toBe(true)
    expect(m.config.recordDeDup.rules).toEqual([])
    expect(uniqueMode(m, name)).toBe('exact')

    setUniqueMode(m, name, 'sounds-like')
    expect(name.options.isUnique).toBe(false)
    expect(m.config.recordDeDup.rules).toEqual([
      {
        name: '',
        strict: true,
        errorMessage: '',
        constraints: [{ attribute: 'Name', modifier: 'sounds-like', multiValue: 'equal' }],
      },
    ])
    expect(uniqueMode(m, name)).toBe('sounds-like')

    setUniqueMode(m, name, '')
    expect(uniqueMode(m, name)).toBe('')
    expect(m.config.recordDeDup.rules).toEqual([])
  })

  it('leaves rules over several fields, or warning-only ones, alone', () => {
    const multi = { strict: true, constraints: [{ attribute: 'Name' }, { attribute: 'Score' }] }
    const warn = { strict: false, constraints: [{ attribute: 'Name', modifier: 'ignore-case' }] }
    const m = moduleWith([{ name: 'Name', kind: 'String' }], {
      recordDeDup: { rules: [multi, warn] },
    })
    expect(uniqueMode(m, m.fields[0])).toBe('')
    setUniqueMode(m, m.fields[0], 'fuzzy-match')
    expect(m.config.recordDeDup.rules.slice(0, 2)).toEqual([multi, warn])
    expect(m.config.recordDeDup.rules).toHaveLength(3)
  })

  it('reads a case-sensitive rule written elsewhere as Exact', () => {
    const rule = { strict: true, constraints: [{ attribute: 'Name', modifier: 'case-sensitive' }] }
    const m = moduleWith([{ name: 'Name', kind: 'String' }], { recordDeDup: { rules: [rule] } })
    expect(uniqueMode(m, m.fields[0])).toBe('exact')
  })
})

describe("one field's rules", () => {
  const field = () => ({
    name: 'code',
    kind: 'String',
    isRequired: true,
    expressions: {
      sanitizers: ['trim(value)', 'value + "!"'],
      validators: [{ test: 'value == "x"', error: 'No x' }],
    },
  })

  it('reads presets and custom rules of one step', () => {
    expect(fieldRules(field(), 'sanitization').map(r => r.preset || 'custom')).toEqual([
      'trim',
      'custom',
    ])
  })

  it('leads validation with Required, unless asked not to', () => {
    expect(fieldRules(field(), 'validation').map(r => r.preset || 'custom')).toEqual([
      'required',
      'custom',
    ])
    expect(fieldRules(field(), 'validation', { required: false })).toHaveLength(1)
  })

  it('copies the rule lists, so editing the copy leaves the field alone', () => {
    const f = field()
    const lists = ruleListsOf(f)
    expect(lists).toEqual({
      sanitizers: ['trim(value)', 'value + "!"'],
      validators: [{ test: 'value == "x"', error: 'No x' }],
      formatters: [],
    })
    lists.validators[0].error = 'changed'
    addRule({ expressions: lists }, 'sanitization', 'toUpper(value)')
    expect(f.expressions.validators[0].error).toBe('No x')
    expect(f.expressions.sanitizers).toHaveLength(2)
  })
})
