import { describe, it, expect } from 'vitest'
import { PAGE_BLOCKS, pageBlock } from './pageBlocks'
import { isHue } from './hues'

describe('pageBlock', () => {
  it('reads a block kind', () => {
    expect(pageBlock('Record')).toEqual({ icon: 'pi pi-objects-column', hue: 'indigo' })
    expect(pageBlock('Tabs')?.icon).toBe('pi pi-credit-card')
  })

  it('knows nothing of an unknown, empty or inherited kind', () => {
    expect(pageBlock('Widget')).toBeUndefined()
    expect(pageBlock('')).toBeUndefined()
    expect(pageBlock(undefined)).toBeUndefined()
    expect(pageBlock('toString')).toBeUndefined()
  })

  it('gives every block kind its own glyph and a palette hue', () => {
    const icons = Object.values(PAGE_BLOCKS).map(b => b.icon)
    expect(new Set(icons).size).toBe(icons.length)
    for (const [kind, b] of Object.entries(PAGE_BLOCKS)) {
      expect(b.icon, kind).toMatch(/^pi pi-[a-z-]+$/)
      expect(isHue(b.hue), kind).toBe(true)
    }
  })
})
