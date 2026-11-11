import { describe, it, expect } from 'vitest'
import { CONCERN_HUES, HUES, HUE_NAMES, hue, hueForName, isHue, tile } from './hues'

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

  it('fills a tile with its hue, gray for an unknown one', () => {
    expect(tile('teal')).toBe('bg-teal-600 text-white')
    expect(tile('nope')).toBe(HUES.gray.solid)
  })

  it('gives every hue every part', () => {
    for (const name of Object.keys(HUES)) {
      expect(Object.keys(hue(name)).sort(), name).toEqual(
        ['bg', 'border', 'lift', 'pill', 'ring', 'solid', 'stroke', 'text', 'tint'].sort(),
      )
    }
  })

  it('lifts every hue to its solid tile on group hover', () => {
    for (const name of Object.keys(HUES)) {
      const { solid, lift } = hue(name)
      const hovered = solid
        .split(' ')
        .map(c => (c.startsWith('dark:') ? `dark:group-hover:${c.slice(5)}` : `group-hover:${c}`))
      expect(lift.split(' '), name).toEqual(hovered)
    }
  })

  // The pickers offer what the server accepts (server/system/types LabelHues);
  // fuchsia is the console's own.
  it('lists the pickable hues, every palette hue but fuchsia', () => {
    expect(HUE_NAMES).toEqual(Object.keys(HUES).filter(n => n !== 'fuchsia'))
    expect(isHue('fuchsia')).toBe(true)
  })

  // Status colours stay with states, and no two concerns share a hue.
  it('keys each concern to its own palette hue, none of green, amber or red', () => {
    const hues = Object.values(CONCERN_HUES)
    for (const h of hues) expect(HUES).toHaveProperty(h)
    expect(new Set(hues).size).toBe(hues.length)
    expect(hues).not.toEqual(expect.arrayContaining(['green']))
    expect(hues).not.toEqual(expect.arrayContaining(['amber']))
    expect(hues).not.toEqual(expect.arrayContaining(['red']))
  })

  it('fixes a hue to a name, spread over the pickable hues but no state or neutral', () => {
    expect(hueForName('Acme CRM')).toBe(hueForName('Acme CRM'))
    const names = [
      'Acme CRM',
      'Billing API',
      'Zapier',
      'Stripe',
      'Notion',
      'Jira',
      'Slack',
      'HubSpot',
    ]
    const hues = new Set(names.map(hueForName))
    expect(hues.size).toBeGreaterThan(3)
    for (const h of hues) {
      expect(HUE_NAMES).toContain(h)
      expect(['green', 'amber', 'red', 'slate', 'gray']).not.toContain(h)
    }
    expect(HUE_NAMES).toContain(hueForName(''))
  })
})
