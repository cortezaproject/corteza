import { describe, it, expect } from 'vitest'
import { CONCERN_HUES } from '@planetcrust/human-vue/src/utils/hues'
import { RESOURCE_KINDS } from '@planetcrust/human-vue/src/utils/resourceKinds'
import {
  CATEGORY_ICONS,
  CATEGORY_KINDS,
  HEADINGS,
  byUsage,
  categoryKey,
  categoryTile,
  headingOf,
  hueOfGroup,
  stepTile,
  triggerTile,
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
  it("draws a kind's category in its kind's glyph and hue, any other in its heading's hue", () => {
    for (const h of HEADINGS) {
      for (const c of h.categories) {
        const type = CATEGORY_KINDS[c]
        const want = type ? RESOURCE_KINDS[type].hue : CONCERN_HUES[h.concern]
        expect(categoryTile(c).hue, c).toBe(want)
        if (type) expect(`pi pi-${CATEGORY_ICONS[c]}`, c).toBe(RESOURCE_KINDS[type].icon)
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
      'connectors',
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

  it('puts a connector under Connectors with its logo, any other new group under Automation', () => {
    const logo = { type: 'brand', value: 'gmail' }
    expect(categoryTile('Gmail', logo)).toEqual({
      heading: 'connectors',
      hue: CONCERN_HUES.providers,
      icon: undefined,
      connector: { name: 'Gmail', logo },
    })
    expect(headingOf('Something new')).toBe('automation')
    expect(categoryTile('Something new').icon).toEqual({ type: 'name', value: 'folder' })
    expect(categoryTile('Something new').connector).toBeUndefined()
    expect(hueOfGroup(['Records'])).toBe(CONCERN_HUES.data)
    expect(hueOfGroup(undefined)).toBe(CONCERN_HUES.automation)
  })

  it('keeps a connector apart from a built-in category of the same name', () => {
    const link = { type: 'name', value: 'link' }
    expect(categoryTile('Email', link).heading).toBe('connectors')
    expect(categoryTile('Email').heading).toBe('interface')
    expect(categoryKey('Email', true)).not.toBe(categoryKey('Email'))
  })

  it("tiles a connector's step and trigger with the connector, a built-in one without", () => {
    const gmail = { type: 'brand', value: 'gmail' }
    const functions = [
      { ref: 'conn_1_send', groups: ['Gmail'], groupIcon: gmail },
      { ref: 'emailSend', groups: ['Email'] },
    ]
    expect(stepTile('conn_1_send', functions)).toEqual({
      hue: CONCERN_HUES.providers,
      connector: { name: 'Gmail', logo: gmail },
    })
    expect(stepTile('emailSend', functions)).toEqual({
      hue: CONCERN_HUES.interface,
      connector: undefined,
    })
    expect(stepTile('gone', functions).hue).toBe(CONCERN_HUES.automation)

    const link = { type: 'name', value: 'link' }
    const triggers = [
      { eventType: 'onRow', resourceType: 'conn/2', groups: ['Acme CRM'], groupIcon: link },
    ]
    expect(triggerTile('onRow', 'conn/2', triggers).connector).toEqual({
      name: 'Acme CRM',
      logo: link,
    })
  })
})
