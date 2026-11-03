import { describe, expect, it } from 'vitest'
import { SECTION_TYPES } from './requests'
import { itemIsOpen, leavesItem, sectionIsChainWide } from './sectionBodies'

describe('itemIsOpen', () => {
  it('is true for a record, a page, a framework or a notice view in the query', () => {
    expect(itemIsOpen({ panel: '12' })).toBe(true)
    expect(itemIsOpen({ panel: 'new' })).toBe(true)
    expect(itemIsOpen({ page: '3' })).toBe(true)
    expect(itemIsOpen({ frameworkPanel: 'uk-gdpr' })).toBe(true)
    expect(itemIsOpen({ notice: 'history' })).toBe(true)
  })

  it('is false for the overview, whatever else the query holds', () => {
    expect(itemIsOpen({})).toBe(false)
    expect(itemIsOpen(undefined)).toBe(false)
    expect(itemIsOpen({ framework: 'uk-gdpr', sub: 'x', panel: '' })).toBe(false)
  })
})

describe('leavesItem', () => {
  const at = (path, query = {}) => ({ path, query })

  it('leaves for another path or another item', () => {
    expect(leavesItem(at('/p/1/build/users'), at('/p/1/build/roles', { panel: '5' }))).toBe(true)
    expect(leavesItem(at('/a', { panel: '6' }), at('/a', { panel: '5' }))).toBe(true)
    expect(leavesItem(at('/a'), at('/a', { panel: '5' }))).toBe(true)
    expect(leavesItem(at('/a'), at('/a', { frameworkPanel: 'new' }))).toBe(true)
  })

  it('stays for the same item, or a new one taking its id', () => {
    expect(leavesItem(at('/a', { panel: '5', tab: 'x' }), at('/a', { panel: '5' }))).toBe(false)
    expect(leavesItem(at('/a', { panel: '9' }), at('/a', { panel: 'new' }))).toBe(false)
    expect(
      leavesItem(at('/a', { frameworkPanel: 'gdpr' }), at('/a', { frameworkPanel: 'new' })),
    ).toBe(false)
  })
})

describe('sectionIsChainWide', () => {
  it('holds for My work, Watching and every Manage request category', () => {
    for (const section of ['my', 'watching', ...Object.keys(SECTION_TYPES)])
      expect(sectionIsChainWide('manage', section), section).toBe(true)
    expect(Object.keys(SECTION_TYPES)).toEqual(
      expect.arrayContaining(['privacy', 'reviews', 'backlog']),
    )
  })

  it('holds for the privacy notice in Policies and Risk and in Govern', () => {
    expect(sectionIsChainWide('context', 'privacyNotice')).toBe(true)
    expect(sectionIsChainWide('govern', 'privacyNotice')).toBe(true)
  })

  it('does not hold for a section of the version', () => {
    expect(sectionIsChainWide('manage', 'approvals')).toBe(false)
    expect(sectionIsChainWide('govern', 'monitoringRules')).toBe(false)
  })
})
