import { expect } from 'chai'
import { Module } from './module'
import { fieldPathFilterOperators, fieldPaths, isFieldPath, resolveFieldPath } from './field-path'

const accounts = new Module({
  moduleID: '100',
  name: 'Accounts',
  fields: [
    { name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    { name: 'industry', kind: 'Select', label: 'Industry', canReadRecordValue: true },
    { name: 'tags', kind: 'String', isMulti: true, canReadRecordValue: true },
    { name: 'active', kind: 'Bool', canReadRecordValue: true },
    { name: 'secret', kind: 'String', canReadRecordValue: false },
    { name: 'parent', kind: 'Record', options: { moduleID: '100' }, canReadRecordValue: true },
    { name: 'files', kind: 'File', canReadRecordValue: true },
  ],
} as never)

const contacts = new Module({
  moduleID: '200',
  name: 'Contacts',
  fields: [
    { name: 'name', kind: 'String', canReadRecordValue: true },
    { name: 'account', kind: 'Record', options: { moduleID: '100' }, canReadRecordValue: true },
    {
      name: 'related',
      kind: 'Record',
      isMulti: true,
      options: { moduleID: '100' },
      canReadRecordValue: true,
    },
    { name: 'owner', kind: 'User', canReadRecordValue: true },
    { name: 'hidden', kind: 'Record', options: { moduleID: '100' }, canReadRecordValue: false },
    { name: 'dangling', kind: 'Record', options: { moduleID: '999' }, canReadRecordValue: true },
    { name: 'nowhere', kind: 'Record', canReadRecordValue: true },
  ],
} as never)

const find = (id: string) => ({ '100': accounts, '200': contacts })[id]

describe('field paths', () => {
  describe('isFieldPath', () => {
    it('takes one dot between two names', () => {
      expect(isFieldPath('account.industry')).to.equal(true)
      expect(isFieldPath('account')).to.equal(false)
      expect(isFieldPath('a.b.c')).to.equal(false)
      expect(isFieldPath('.b')).to.equal(false)
      expect(isFieldPath(undefined)).to.equal(false)
    })
  })

  describe('resolveFieldPath', () => {
    it('resolves a field of the referenced module', () => {
      const p = resolveFieldPath(contacts, 'account.industry', find)
      expect(p?.source.name).to.equal('account')
      expect(p?.target.name).to.equal('industry')
      expect(p?.target.kind).to.equal('Select')
      expect(p?.targetModule?.moduleID).to.equal('100')
      expect(p?.isMulti).to.equal(false)
      expect(p?.viewField).to.equal(p?.target)
    })

    it('is multi through a multi-value reference, with a multi view field of the same kind', () => {
      const p = resolveFieldPath(contacts, 'related.name', find)
      expect(p?.isMulti).to.equal(true)
      expect(p?.target.isMulti).to.equal(false)
      expect(p?.viewField.isMulti).to.equal(true)
      expect(p?.viewField.kind).to.equal('String')
      expect(p?.viewField.name).to.equal('name')
    })

    it('is multi when the target field is', () => {
      expect(resolveFieldPath(contacts, 'account.tags', find)?.isMulti).to.equal(true)
    })

    it('resolves user properties through a User field and the system user fields', () => {
      const email = resolveFieldPath(contacts, 'owner.email', find)
      expect(email?.target.kind).to.equal('Email')
      expect(email?.targetModule).to.equal(undefined)

      for (const src of ['ownedBy', 'createdBy', 'updatedBy']) {
        const p = resolveFieldPath(contacts, `${src}.name`, find)
        expect(p?.source.isSystem, src).to.equal(true)
        expect(p?.target.kind).to.equal('String')
      }
      expect(resolveFieldPath(contacts, 'ownedBy.handle', find)?.target.name).to.equal('handle')
    })

    it('drops what cannot be resolved', () => {
      for (const name of [
        'account.nope',
        'account.secret',
        'hidden.name',
        'dangling.name',
        'nowhere.name',
        'name.length',
        'owner.password',
        'deletedBy.name',
        'createdAt.name',
        'missing.name',
        'account',
      ]) {
        expect(resolveFieldPath(contacts, name, find), name).to.equal(undefined)
      }
    })
  })

  describe('fieldPaths', () => {
    it('lists the targets of every reference, readable ones only', () => {
      const names = fieldPaths(contacts, find).map(p => p.name)
      expect(names).to.include.members([
        'account.name',
        'account.industry',
        'account.parent',
        'related.name',
        'owner.name',
        'owner.email',
        'owner.handle',
        'ownedBy.email',
        'createdBy.handle',
        'updatedBy.name',
      ])
      expect(names).to.not.include('account.secret')
      expect(names.some(n => n.startsWith('hidden.'))).to.equal(false)
      expect(names.some(n => n.startsWith('deletedBy.'))).to.equal(false)
      expect(names.indexOf('account.name')).to.be.lessThan(names.indexOf('ownedBy.name'))
    })
  })

  describe('fieldPathFilterOperators', () => {
    const ops = (name: string) => fieldPathFilterOperators(resolveFieldPath(contacts, name, find))

    it('offers equals and LIKE on text targets, equals on the rest it can compare', () => {
      expect(ops('account.name')).to.deep.equal(['=', 'LIKE'])
      expect(ops('related.name')).to.deep.equal(['=', 'LIKE'])
      expect(ops('account.industry')).to.deep.equal(['='])
      expect(ops('account.parent')).to.deep.equal(['='])
    })

    it('offers nothing where the server cannot compare', () => {
      expect(ops('account.tags')).to.deep.equal([])
      expect(ops('account.active')).to.deep.equal([])
      expect(ops('account.files')).to.deep.equal([])
      expect(fieldPathFilterOperators(undefined)).to.deep.equal([])
    })

    it('offers equals on a user email or handle only', () => {
      expect(ops('owner.email')).to.deep.equal(['='])
      expect(ops('ownedBy.handle')).to.deep.equal(['='])
      expect(ops('owner.name')).to.deep.equal([])
    })
  })
})
