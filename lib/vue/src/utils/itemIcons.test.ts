import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'
import { ITEM_ICONS } from './itemIcons'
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
