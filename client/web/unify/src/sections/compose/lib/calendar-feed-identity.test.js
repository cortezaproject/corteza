import { describe, it, expect } from 'vitest'
import { canFollowSource, feedIdentity } from './calendar-feed-identity'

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
    expect(canFollowSource(record(), m)).toBe(true)
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: 'pi pi-users',
      hue: 'blue',
      color: 'var(--p-blue-500)',
    })
  })

  it('draws an icon-only module in the module kind colour, as the sidebar does', () => {
    const m = module({ icon: 'pi pi-flag' })
    expect(canFollowSource(record(), m)).toBe(true)
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: 'pi pi-flag',
      hue: 'indigo',
      color: 'var(--p-indigo-500)',
    })
  })

  it('draws a colour-only module in its colour, with no icon', () => {
    const m = module({ color: 'teal' })
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: '',
      hue: '',
      color: 'var(--p-teal-500)',
    })
  })

  it('offers nothing to follow for a module with neither, and draws the custom colour', () => {
    const m = module({})
    expect(canFollowSource(record(), m)).toBe(false)
    expect(feedIdentity(record({ colorSource: 'module' }), m)).toEqual({
      icon: '',
      hue: '',
      color: custom,
    })
  })

  it('ignores an icon or colour outside the console lists', () => {
    expect(canFollowSource(record(), module({ icon: 'fa fa-cat', color: '#ff0000' }))).toBe(false)
  })

  it("draws a reminder feed in the reminder's own icon and colour", () => {
    expect(canFollowSource(reminder(), null)).toBe(true)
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
