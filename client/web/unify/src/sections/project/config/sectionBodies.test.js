import { describe, expect, it } from 'vitest'
import { itemIsOpen, leavesItem } from './sectionBodies'

describe('itemIsOpen', () => {
  it('is true for a record, a page, a framework or a notice view in the query', () => {
    expect(itemIsOpen({ record: '12' })).toBe(true)
    expect(itemIsOpen({ record: 'new' })).toBe(true)
    expect(itemIsOpen({ page: '3' })).toBe(true)
    expect(itemIsOpen({ frameworkRecord: 'uk-gdpr' })).toBe(true)
    expect(itemIsOpen({ notice: 'history' })).toBe(true)
  })

  it('is false for the overview, whatever else the query holds', () => {
    expect(itemIsOpen({})).toBe(false)
    expect(itemIsOpen(undefined)).toBe(false)
    expect(itemIsOpen({ framework: 'uk-gdpr', sub: 'x', record: '' })).toBe(false)
  })
})

describe('leavesItem', () => {
  const at = (path, query = {}) => ({ path, query })

  it('leaves for another path or another item', () => {
    expect(leavesItem(at('/p/1/build/users'), at('/p/1/build/roles', { record: '5' }))).toBe(true)
    expect(leavesItem(at('/a', { record: '6' }), at('/a', { record: '5' }))).toBe(true)
    expect(leavesItem(at('/a'), at('/a', { record: '5' }))).toBe(true)
    expect(leavesItem(at('/a'), at('/a', { frameworkRecord: 'new' }))).toBe(true)
  })

  it('stays for the same item, or a new one taking its id', () => {
    expect(leavesItem(at('/a', { record: '5', tab: 'x' }), at('/a', { record: '5' }))).toBe(false)
    expect(leavesItem(at('/a', { record: '9' }), at('/a', { record: 'new' }))).toBe(false)
    expect(
      leavesItem(at('/a', { frameworkRecord: 'gdpr' }), at('/a', { frameworkRecord: 'new' })),
    ).toBe(false)
  })
})
