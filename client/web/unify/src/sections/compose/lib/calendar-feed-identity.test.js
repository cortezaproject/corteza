import { describe, it, expect } from 'vitest'
import { feedIdentity, sourceOffer } from './calendar-feed-identity'

const record = (options = {}) => ({
  resource: 'compose:record',
  options: { moduleID: '301', color: '#E56B5B', ...options },
})
const reminder = (options = {}) => ({
  resource: 'system:reminder',
  options: { color: '#10B981', ...options },
})
const module = meta => ({ moduleID: '301', meta })
const custom = 'rgba(229,107,91,1)'

describe('calendar feed identity', () => {
  it("draws a module's own icon and colour when the feed follows it", () => {
    const m = module({ icon: 'pi pi-users', color: 'blue' })
    expect(sourceOffer(record(), m)).toBe('full')
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: 'pi pi-users',
      hue: 'blue',
      color: 'var(--p-blue-500)',
    })
  })

  it("draws an icon-only module's icon in the feed's colour", () => {
    const m = module({ icon: 'pi pi-flag' })
    expect(sourceOffer(record(), m)).toBe('icon')
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: 'pi pi-flag',
      hue: 'indigo',
      color: custom,
    })
  })

  it('offers nothing to follow for a module with neither, and draws the custom colour', () => {
    const m = module({})
    expect(sourceOffer(record(), m)).toBe('')
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: '',
      hue: '',
      color: custom,
    })
  })

  it('ignores an icon or colour outside the console lists', () => {
    expect(sourceOffer(record(), module({ icon: 'fa fa-cat', color: '#ff0000' }))).toBe('')
  })

  it("draws a reminder feed in the reminder's own icon and colour", () => {
    expect(sourceOffer(reminder(), null)).toBe('full')
    expect(feedIdentity(reminder({ colorSource: 'module' }), null)).toEqual({
      icon: 'pi pi-clock',
      hue: 'amber',
      color: 'var(--p-amber-500)',
    })
  })

  it('draws a custom-colour feed in its colour with no icon, whatever the module has', () => {
    const m = module({ icon: 'pi pi-users', color: 'blue' })
    const plain = { icon: '', hue: '', color: custom }
    expect(feedIdentity(record({ colorSource: 'custom' }), m)).toEqual(plain)
    expect(feedIdentity(record(), m)).toEqual(plain)
  })
})
