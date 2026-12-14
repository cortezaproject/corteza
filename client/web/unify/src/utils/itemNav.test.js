import { describe, expect, it } from 'vitest'
import {
  cardTile,
  editorTile,
  itemNavGroups,
  itemRow,
  itemTile,
  itemTopbarTile,
  ownOver,
} from './itemNav'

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
  it('carries a brand chip only when given one', () => {
    const brand = { label: 'By @Human', icon: 'pi pi-verified' }
    expect(itemRow({ key: '1', label: 'A', brand }).brand).toEqual(brand)
    expect('brand' in itemRow({ key: '1', label: 'A' })).toBe(false)
  })

  it('tints a row only with a colour the palette has', () => {
    const row = c => itemRow({ key: '1', label: 'A', icon: 'pi pi-inbox', color: c }).hue
    expect(row('orange')).toBe('orange')
    expect(row('chartreuse')).toBeUndefined()
    expect(row('')).toBeUndefined()
  })

  it('draws the icon bare when the item picked no colour', () => {
    const row = c => itemRow({ key: '1', label: 'A', icon: 'pi pi-inbox', color: c }).bare
    expect(row('orange')).toBe(false)
    expect(row('')).toBe(true)
    expect(row('chartreuse')).toBe(true)
  })

  it('carries the handle for search and no labels', () => {
    const r = itemRow({
      key: '1',
      label: 'Triage',
      search: 'triage_bot',
      icon: 'pi pi-inbox',
      labels: { tier: 'gold' },
      to: { name: 'x' },
    })
    expect(r).toMatchObject({
      key: '1',
      label: 'Triage',
      search: 'triage_bot',
      icon: 'pi pi-inbox',
      to: { name: 'x' },
    })
    expect(r).not.toHaveProperty('labels')
  })

  it('has no tile for an item that picked no icon, and its logo alone for one with a logo', () => {
    const tile = icon => {
      const { icon: i, image } = itemRow({ key: '1', label: 'A', icon, color: 'teal' })
      return { icon: i, image }
    }
    expect(tile(undefined)).toEqual({ icon: '', image: undefined })
    expect(tile({ type: 'name', value: '' })).toEqual({ icon: '', image: undefined })
    expect(tile({ type: 'url', value: 'https://x.test/a.png' })).toEqual({
      icon: '',
      image: 'https://x.test/a.png',
    })
  })
})

describe('editorTile', () => {
  it('draws the own icon on its colour, alone without one, and nothing without an icon', () => {
    expect(editorTile({ icon: 'pi pi-bell', color: 'teal', kind: 'compose:module' })).toMatchObject(
      {
        icon: 'pi pi-bell',
        hue: 'teal',
        bare: false,
      },
    )
    expect(editorTile({ icon: 'pi pi-bell', color: '', kind: 'compose:module' })).toEqual({
      image: '',
      icon: 'pi pi-bell',
      hue: '',
      bare: true,
    })
    expect(editorTile({ icon: '', color: 'teal', kind: 'compose:module' }).icon).toBe('')
  })
})

describe('itemTopbarTile', () => {
  it("draws the item's own icon in its own colour, bare without one, and none without an icon", () => {
    expect(itemTopbarTile({ icon: 'pi pi-bell', color: 'teal' })).toEqual({
      image: '',
      icon: 'pi pi-bell',
      hue: 'teal',
    })
    expect(itemTopbarTile({ icon: 'pi pi-bell' }).hue).toBe('')
    expect(itemTopbarTile({ icon: undefined }).icon).toBe('')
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

describe('cardTile', () => {
  it('draws its own icon and colour', () => {
    expect(cardTile({ icon: 'pi pi-bolt', color: 'rose', kind: 'system:agent' })).toEqual({
      image: '',
      icon: 'pi pi-bolt',
      hue: 'rose',
    })
  })

  it("falls back to its kind's icon and hue", () => {
    expect(cardTile({ kind: 'system:chatbot' })).toEqual({
      image: '',
      icon: 'pi pi-comments',
      hue: 'blue',
    })
  })

  it('turns gray while inactive, keeping its own icon', () => {
    expect(
      cardTile({ icon: 'pi pi-bolt', color: 'rose', kind: 'system:agent', active: false }),
    ).toEqual({ image: '', icon: 'pi pi-bolt', hue: 'gray' })
  })

  it("draws a TAQ's logo over its kind's icon", () => {
    const tile = cardTile({
      icon: { type: 'url', value: 'https://x/y.png' },
      kind: 'automation:ng-automation',
    })
    expect(tile.image).toBe('https://x/y.png')
  })
})

describe('ownOver', () => {
  const fallback = { icon: 'pi pi-file', hue: 'gray' }
  it('takes what the item picked and keeps the rest as the register draws it', () => {
    expect(ownOver({ icon: 'pi pi-shield', color: 'teal' }, fallback)).toEqual({
      icon: 'pi pi-shield',
      hue: 'teal',
    })
    expect(ownOver({ icon: 'pi pi-shield' }, fallback)).toEqual({
      icon: 'pi pi-shield',
      hue: 'gray',
    })
    expect(ownOver({ color: 'not-a-hue' }, fallback)).toEqual(fallback)
    expect(ownOver(undefined, fallback)).toEqual(fallback)
  })
})
