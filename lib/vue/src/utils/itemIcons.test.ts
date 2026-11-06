import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { DEFAULT_MODULE_ICON, ITEM_ICONS, moduleTile, ownTile } from './itemIcons'
import { HUE_NAMES } from './hues'

// The editors offer these presets and the server's MCP tools refuse anything
// else, so the two lists are one list kept in two languages.
const goFile = join(
  dirname(fileURLToPath(import.meta.url)),
  '../../../../server/system/agentic/iconargs/iconargs.go',
)
const go = readFileSync(goFile, 'utf8')
const goList = (name: string) => {
  const body = go.match(new RegExp(`var ${name} = \\[\\]string\\{([\\s\\S]*?)\\n\\}`))?.[1] || ''
  return [...body.matchAll(/"([^"]+)"/g)].map(m => m[1])
}

describe('item icons', () => {
  it('offers exactly the icons the server accepts', () => {
    expect(goList('Icons')).toEqual(ITEM_ICONS)
  })

  it('offers exactly the colours the server accepts', () => {
    expect(goList('Colors')).toEqual(HUE_NAMES)
  })
})

describe('own tile', () => {
  it('draws its own icon and colour', () => {
    expect(ownTile({ icon: 'pi pi-bolt', color: 'rose' }, 'system:agent')).toEqual({
      icon: 'pi pi-bolt',
      hue: 'rose',
    })
  })

  it("falls back to its kind's icon and hue, and reads an unknown colour as none", () => {
    expect(ownTile({ color: 'navy' }, 'system:agent')).toEqual({
      icon: 'pi pi-sparkles',
      hue: 'violet',
    })
    expect(ownTile(null, 'system:agent')).toEqual({ icon: 'pi pi-sparkles', hue: 'violet' })
  })

  it("reads a module's meta and never guesses from its name", () => {
    expect(moduleTile({ meta: { icon: 'pi pi-ticket', color: 'teal' } })).toEqual({
      icon: 'pi pi-ticket',
      hue: 'teal',
    })
    const contacts = { name: 'Contacts', handle: 'contacts', meta: {} }
    expect(moduleTile(contacts)).toEqual({ icon: DEFAULT_MODULE_ICON, hue: 'indigo' })
    expect(moduleTile({ meta: { ui: { icon: 'pi pi-user', hue: 'teal' } } } as never)).toEqual({
      icon: DEFAULT_MODULE_ICON,
      hue: 'indigo',
    })
  })

  it('creates a module with an icon the shared list offers', () => {
    expect(ITEM_ICONS).toContain(DEFAULT_MODULE_ICON)
  })
})
