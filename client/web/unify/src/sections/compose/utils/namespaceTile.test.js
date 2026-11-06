import { describe, expect, it } from 'vitest'
import { namespaceInitials } from './namespaceTile'

describe('namespaceInitials', () => {
  it('capitalises a short name and takes the first letters of a long one', () => {
    expect(namespaceInitials({ name: 'crm' })).toBe('CRM')
    expect(namespaceInitials({ name: 'Demo Support Assistant' })).toBe('DSA')
    expect(namespaceInitials({ name: 'Contacts', slug: 'c' })).toBe('C')
  })

  it('falls back to the slug, and to the first letters when no word starts with one', () => {
    expect(namespaceInitials({ slug: 'demo' })).toBe('D')
    expect(namespaceInitials({ name: '1234 5678' })).toBe('123')
    expect(namespaceInitials(null)).toBe('')
  })
})
