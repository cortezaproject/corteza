import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'

// A panel's cards take one column, as wide as an admin editor's cards at the
// same width; no panel or tab caps its own.

const HERE = dirname(fileURLToPath(import.meta.url))
const COMPONENTS = join(HERE, '..')
const EDITOR_SECTIONS = join(
  HERE,
  '../../../../../../../../lib/vue/src/components/editor/CEditorSections.vue',
)

// Full-bleed workspaces under a PanelHeader, not a column of cards.
const WORKSPACES = ['pages/PageBuilder.vue']

const vueFiles = dir =>
  readdirSync(dir, { withFileTypes: true }).flatMap(e =>
    e.isDirectory()
      ? vueFiles(join(dir, e.name))
      : e.name.endsWith('.vue')
        ? [join(dir, e.name)]
        : [],
  )

const sources = vueFiles(COMPONENTS).map(path => ({
  name: relative(COMPONENTS, path),
  text: readFileSync(path, 'utf8'),
}))

describe('PanelBody', () => {
  it('holds the body of every panel under a PanelHeader', () => {
    const panels = sources.filter(
      s => s.text.includes('<PanelHeader') && !WORKSPACES.includes(s.name),
    )
    expect(panels.length).toBeGreaterThan(10)
    expect(panels.filter(s => !s.text.includes('<PanelBody')).map(s => s.name)).toEqual([])
  })

  it('leaves no card in a panel with a width cap of its own', () => {
    const capped = sources.flatMap(s =>
      [...s.text.matchAll(/class="([^"]*)"/g)]
        .map(m => m[1])
        .filter(c => /\brounded-xl\b/.test(c) && /\b(max-w-[3-7]xl|xl:w-2\/3)\b/.test(c))
        .map(c => `${s.name}: ${c}`),
    )
    expect(capped).toEqual([])
  })

  it('sizes its column with the card column rule of CEditorSections', () => {
    const own = readFileSync(join(HERE, 'PanelBody.vue'), 'utf8')
    const editor = readFileSync(EDITOR_SECTIONS, 'utf8')
    for (const rule of [
      'min(1392px, 100%)',
      '@container (min-width: 1549px)',
      'min(1296px, 100% - 525px)',
    ]) {
      expect(own).toContain(rule)
      expect(editor).toContain(rule)
    }
  })
})
