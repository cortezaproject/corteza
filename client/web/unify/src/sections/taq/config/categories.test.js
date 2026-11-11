import { describe, it, expect } from 'vitest'
import { CONCERN_HUES } from '@planetcrust/human-vue/src/utils/hues'
import {
  CATEGORY_ICONS,
  HEADINGS,
  byUsage,
  categoryTile,
  headingOf,
  hueOfGroup,
} from './categories'

// The TAQ builder's categories sit under the console's concern headings, each
// drawn in its concern's hue.

// The groups the construct library sends today (server *_handler.go Groups and
// legacy_triggers.go), plus the picker's own Branches.
const SERVER_GROUPS = [
  'Agents',
  'Attachments',
  'Branches',
  'Chatbot',
  'Email',
  'HTTP',
  'Logging',
  'Loops',
  'Notifications',
  'Records',
  'Reminders',
  'Roles',
  'Script',
  'System',
  'Templates',
  'Users',
  'Workflows',
]

describe('TAQ categories', () => {
  it('draws every heading in its concern hue', () => {
    for (const h of HEADINGS) {
      for (const c of h.categories) {
        expect(categoryTile(c).hue, c).toBe(CONCERN_HUES[h.concern])
      }
    }
  })

  it('places every group the server sends under a heading of its own, with a glyph', () => {
    for (const g of SERVER_GROUPS) {
      const id = g.toLowerCase()
      expect(
        HEADINGS.some(h => h.categories.includes(id)),
        g,
      ).toBe(true)
      expect(CATEGORY_ICONS[id], g).toBeTruthy()
      expect(categoryTile(g).icon.value).not.toBe('folder')
    }
  })

  it('orders a heading by usage, not by name, with unlisted categories last', () => {
    const cats = ['Reminders', 'Templates', 'Email', 'Zapier', 'Notifications'].map(label => ({
      id: label.toLowerCase(),
      label,
    }))
    expect(cats.sort(byUsage('interface')).map(c => c.label)).toEqual([
      'Email',
      'Notifications',
      'Templates',
      'Reminders',
      'Zapier',
    ])
    expect(HEADINGS.map(h => h.key)).toEqual([
      'data',
      'interface',
      'automation',
      'ai',
      'access',
      'providers',
      'housekeeping',
    ])
  })

  it('lists each category under one heading only', () => {
    const all = HEADINGS.flatMap(h => h.categories)
    expect(new Set(all).size).toBe(all.length)
  })

  it('takes resource-kind glyphs, so a category looks as it does in the admin drawer', () => {
    expect(categoryTile('Records').icon).toEqual({ type: 'name', value: 'table' })
    expect(categoryTile('Roles').icon).toEqual({ type: 'name', value: 'id-card' })
    expect(categoryTile('Workflows').icon).toEqual({ type: 'name', value: 'sitemap' })
    expect(categoryTile('Branches').icon.value).not.toBe(categoryTile('Workflows').icon.value)
  })

  it('puts a connector under Providers with its own logo, any other new group under Automation', () => {
    const logo = { type: 'brand', value: 'slack' }
    expect(categoryTile('Slack', logo)).toEqual({
      heading: 'providers',
      hue: CONCERN_HUES.providers,
      icon: logo,
    })
    expect(headingOf('Something new')).toBe('automation')
    expect(categoryTile('Something new').icon).toEqual({ type: 'name', value: 'folder' })
    expect(hueOfGroup(['Records'])).toBe(CONCERN_HUES.data)
    expect(hueOfGroup(undefined)).toBe(CONCERN_HUES.automation)
  })
})
