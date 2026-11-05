import { describe, expect, it } from 'vitest'
import { itemNavGroups, itemRow, itemTile } from './itemNav'

const KIND = 'pi pi-sparkles'

describe('itemTile', () => {
  it('draws the kind icon for an item without one', () => {
    expect(itemTile(undefined, KIND)).toEqual({ icon: KIND })
    expect(itemTile('', KIND)).toEqual({ icon: KIND })
    expect(itemTile({ type: 'name', value: '' }, KIND)).toEqual({ icon: KIND })
  })

  it('draws a preset by its class and a TAQ named icon by its PrimeIcons name', () => {
    expect(itemTile('pi pi-bell', KIND)).toEqual({ icon: 'pi pi-bell' })
    expect(itemTile({ type: 'name', value: 'pi pi-bell' }, KIND)).toEqual({ icon: 'pi pi-bell' })
    expect(itemTile({ type: 'name', value: 'bolt' }, KIND)).toEqual({ icon: 'pi pi-bolt' })
  })

  it('draws a logo or an uploaded image over the kind icon', () => {
    expect(itemTile({ type: 'brand', value: 'Google-Sheets' }, KIND)).toEqual({
      icon: KIND,
      image: 'https://cdn.simpleicons.org/google-sheets',
    })
    expect(itemTile({ type: 'url', value: 'https://x.test/a.png' }, KIND)).toEqual({
      icon: KIND,
      image: 'https://x.test/a.png',
    })
  })
})

describe('itemRow', () => {
  it('tints a row only with a colour the palette has', () => {
    const row = c => itemRow({ key: '1', label: 'A', color: c, kindIcon: KIND }).hue
    expect(row('orange')).toBe('orange')
    expect(row('chartreuse')).toBeUndefined()
    expect(row('')).toBeUndefined()
  })

  it('carries the handle for search and the labels under the name', () => {
    const r = itemRow({
      key: '1',
      label: 'Triage',
      search: 'triage_bot',
      icon: 'pi pi-inbox',
      kindIcon: KIND,
      labels: { tier: 'gold' },
      projectID: '7',
      to: { name: 'x' },
    })
    expect(r).toMatchObject({
      key: '1',
      label: 'Triage',
      search: 'triage_bot',
      icon: 'pi pi-inbox',
      labels: { tier: 'gold' },
      projectID: '7',
      to: { name: 'x' },
    })
  })
})

describe('itemNavGroups', () => {
  it('heads the items with the kind and their count, sorted by label, after the screens', () => {
    const screens = [{ key: 'all', label: 'All agents', icon: 'pi pi-list' }]
    const items = ['b', 'C', 'a'].map(l => ({ key: l, label: l, icon: KIND }))
    const [first, second] = itemNavGroups({ screens, heading: 'Agents', hue: 'violet', items })
    expect(first).toMatchObject({ key: 'screens', hue: 'gray', items: screens })
    expect(first.label).toBeUndefined()
    expect(second).toMatchObject({ label: 'Agents', hue: 'violet', count: 3 })
    expect(second.items.map(i => i.label)).toEqual(['a', 'b', 'C'])
  })
})
