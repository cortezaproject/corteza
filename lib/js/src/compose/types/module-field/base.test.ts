import { expect } from 'chai'
import { ModuleField } from './base'
import { ModuleFieldMaker } from './index'
import { Module } from '../module'
import { ModuleFieldBool } from './bool'
import { ModuleFieldString } from './string'
import { NoID } from '../../../cast'

describe('check module field casting', () => {
  it('simple assignment', () => {
    const f = new ModuleField({
      name: 'fname',
      kind: 'number',
    })

    expect(f.name).to.equal('fname')
  })
})

describe('required capability', () => {
  it('a bool field cannot be marked required', () => {
    const f = new ModuleFieldBool({ name: 'agree' })
    expect(f.cap.required).to.equal(false)
  })

  it('a new bool field drops an incoming required flag', () => {
    const f = new ModuleFieldBool({ name: 'agree', isRequired: true })
    expect(f.isRequired).to.equal(false)
  })

  it('an existing bool field keeps the flag it was saved with', () => {
    const f = new ModuleFieldBool({ fieldID: '12345', name: 'agree', isRequired: true })
    expect(f.fieldID).to.not.equal(NoID)
    expect(f.isRequired).to.equal(true)
  })

  it('other kinds are still requirable', () => {
    const f = new ModuleField({ name: 'title', kind: 'String', isRequired: true })
    expect(f.isRequired).to.equal(true)
  })
})

// Example: an isUnique set through the API was dropped when the module was
// opened, so the next save from the webapp stopped enforcing it.
describe('uniqueness option', () => {
  it('survives casting and a module clone for every kind', () => {
    for (const kind of ['String', 'Number', 'DateTime', 'Email', 'Select']) {
      const f = ModuleFieldMaker({ name: 'code', kind, options: { isUnique: true } })
      expect(f.options.isUnique, kind).to.equal(true)
      const m = new Module({ fields: [f] }).clone()
      expect(m.fields[0].options.isUnique, kind).to.equal(true)
    }
  })

  it('is absent when it was never set', () => {
    expect(ModuleFieldMaker({ name: 'code', kind: 'String' }).options).to.not.have.property(
      'isUnique',
    )
  })
})

describe('field clone', () => {
  it('keeps the kind and its own options', () => {
    const f = new ModuleFieldString({ name: 'notes', options: { multiLine: true } })
    const c = f.clone()
    expect(c).to.be.instanceOf(ModuleFieldString)
    expect((c as ModuleFieldString).options.multiLine).to.equal(true)
  })
})
