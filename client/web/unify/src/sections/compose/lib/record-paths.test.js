import { describe, it, expect } from 'vitest'
import { compose } from '@planetcrust/human-js'
import {
  MAX_PATH_COLUMNS,
  listColumns,
  pathCells,
  pathLabelTargets,
  pathPickerFields,
} from './record-paths'

const t = (k, a) => (typeof a === 'object' && a.source ? `${a.source} › ${a.target}` : `t:${k}`)

const accounts = new compose.Module({
  moduleID: '100',
  fields: [
    { name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    { name: 'industry', kind: 'Select', label: 'Industry', canReadRecordValue: true },
    { name: 'manager', kind: 'User', label: 'Manager', canReadRecordValue: true },
    { name: 'parent', kind: 'Record', options: { moduleID: '300' }, canReadRecordValue: true },
    { name: 'active', kind: 'Bool', canReadRecordValue: true },
  ],
})

const contacts = new compose.Module({
  moduleID: '200',
  fields: [
    { name: 'name', kind: 'String', label: 'Name', canReadRecordValue: true },
    {
      name: 'account',
      kind: 'Record',
      label: 'Account',
      options: { moduleID: '100' },
      canReadRecordValue: true,
    },
    {
      name: 'related',
      kind: 'Record',
      label: 'Related',
      isMulti: true,
      options: { moduleID: '100' },
      canReadRecordValue: true,
    },
    { name: 'owner', kind: 'User', label: 'Owner', canReadRecordValue: true },
  ],
})

const find = id => ({ 100: accounts, 200: contacts })[id]

describe('lib/record-paths', () => {
  it('keeps the requested order, resolving fields and paths and dropping the rest', () => {
    const cols = listColumns(
      contacts,
      ['account.industry', 'name', 'nope', 'account.nope', 'ownedBy.email', 'createdAt'],
      find,
      t,
    )
    expect(cols.map(c => c.name)).toEqual([
      'account.industry',
      'name',
      'ownedBy.email',
      'createdAt',
    ])
    expect(cols[0]).toMatchObject({ isPath: true, isSortable: false, isRequired: false })
    expect(cols[1].isPath).toBeUndefined()
  })

  it('labels a path by its source and target, translating system fields and user properties', () => {
    const [a, b] = listColumns(contacts, ['account.industry', 'ownedBy.email'], find, t)
    expect(a.label).toBe('Account › Industry')
    expect(b.label).toBe(
      't:field.system.ownedBy › t:block.recordList.lookupColumn.userProperty.email',
    )
  })

  it('stops adding path columns at the expansion limit', () => {
    const names = Array.from({ length: MAX_PATH_COLUMNS + 3 }, () => 'account.name')
    const cols = listColumns(contacts, [...names, 'name'], find, t)
    expect(cols.filter(c => c.isPath)).toHaveLength(MAX_PATH_COLUMNS)
    expect(cols.at(-1).name).toBe('name')
  })

  it('offers every path to the field picker', () => {
    const names = pathPickerFields(contacts, find, t).map(f => f.name)
    expect(names).toContain('account.industry')
    expect(names).toContain('related.name')
    expect(names).toContain('owner.handle')
    expect(names).toContain('updatedBy.name')
  })

  describe('pathCells', () => {
    const [single, multi, bool] = listColumns(
      contacts,
      ['account.industry', 'related.name', 'related.active'],
      find,
      t,
    )
    const record = { recordID: '1', values: { name: 'Ann' } }

    it('is empty without a value', () => {
      expect(pathCells({}, record, single)).toEqual([])
      expect(pathCells({ 1: {} }, record, single)).toEqual([])
    })

    it('draws a single value through the target field under its own name', () => {
      const [cell] = pathCells({ 1: { 'account.industry': ['Tech'] } }, record, single)
      expect(cell.field.name).toBe('industry')
      expect(cell.field.kind).toBe('Select')
      expect(cell.record.values).toEqual({ industry: 'Tech' })
    })

    it('draws several values through one multi-valued viewer', () => {
      const cells = pathCells({ 1: { 'related.name': ['Shop Co', 'Bitworks'] } }, record, multi)
      expect(cells).toHaveLength(1)
      expect(cells[0].field.isMulti).toBe(true)
      expect(cells[0].record.values).toEqual({ name: ['Shop Co', 'Bitworks'] })
    })

    it('draws one viewer per value for a kind that cannot be multi', () => {
      const cells = pathCells({ 1: { 'related.active': ['1', '0'] } }, record, bool)
      expect(cells.map(c => c.record.values.active)).toEqual(['1', '0'])
    })

    it('never touches the record', () => {
      pathCells({ 1: { 'account.industry': ['Tech'] } }, record, single)
      expect(record.values).toEqual({ name: 'Ann' })
    })
  })

  it('collects reference IDs behind the path columns for label resolution', () => {
    const cols = listColumns(
      contacts,
      ['account.parent', 'related.parent', 'account.manager', 'account.name'],
      find,
      t,
    )
    const exp = {
      1: { 'account.parent': ['7'], 'related.parent': ['7', '8'], 'account.manager': ['u1'] },
      2: { 'account.name': ['x'], 'account.manager': ['u2'] },
    }
    expect(pathLabelTargets(exp, cols)).toEqual({
      records: [{ moduleID: '300', recordIDs: ['7', '8'] }],
      users: ['u1', 'u2'],
    })
  })
})
