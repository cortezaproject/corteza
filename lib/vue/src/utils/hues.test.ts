import { describe, it, expect } from 'vitest'
import { HUES, HUE_NAMES, hue, isHue, tile } from './hues'

describe('hues', () => {
  it('maps a hue name to its class set', () => {
    expect(hue('indigo').solid).toBe('bg-indigo-600 text-white')
    expect(hue('teal').bg).toBe('bg-teal-50 dark:bg-teal-950/40')
    expect(hue('blue').pill).toBe('bg-blue-50 text-blue-700 dark:bg-blue-950/40 dark:text-blue-300')
    expect(hue('blue').border).toBe('border-blue-200 dark:border-blue-800/60')
  })

  it('falls back to gray for an unknown, empty or inherited name', () => {
    expect(hue('chartreuse')).toBe(HUES.gray)
    expect(hue('')).toBe(HUES.gray)
    expect(hue(undefined)).toBe(HUES.gray)
    expect(hue('toString')).toBe(HUES.gray)
    expect(isHue('toString')).toBe(false)
  })

  it('tints a tile softly, and fills the current one', () => {
    expect(tile('teal')).toBe('bg-teal-50 dark:bg-teal-950/40 text-teal-600 dark:text-teal-400')
    expect(tile('teal', true)).toBe('bg-teal-600 text-white')
    expect(tile('nope', true)).toBe(HUES.gray.solid)
  })

  it('lists every hue, each with every part', () => {
    expect(HUE_NAMES).toEqual(Object.keys(HUES))
    for (const name of HUE_NAMES) {
      expect(Object.keys(hue(name)).sort(), name).toEqual(
        ['bg', 'border', 'pill', 'ring', 'solid', 'stroke', 'text'].sort(),
      )
    }
  })
})
