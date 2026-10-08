import { describe, expect, it } from 'vitest'
import { itemIsOpen } from './sectionBodies'

describe('itemIsOpen', () => {
  it('is true for a record, a page or a framework in the query', () => {
    expect(itemIsOpen({ record: '12' })).toBe(true)
    expect(itemIsOpen({ record: 'new' })).toBe(true)
    expect(itemIsOpen({ page: '3' })).toBe(true)
    expect(itemIsOpen({ frameworkRecord: 'uk-gdpr' })).toBe(true)
  })

  it('is false for the overview, whatever else the query holds', () => {
    expect(itemIsOpen({})).toBe(false)
    expect(itemIsOpen(undefined)).toBe(false)
    expect(itemIsOpen({ framework: 'uk-gdpr', sub: 'x', record: '' })).toBe(false)
  })
})
