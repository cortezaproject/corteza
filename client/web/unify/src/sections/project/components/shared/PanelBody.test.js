import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'
import PanelBody from './PanelBody.vue'

// A panel's main cards take one column, as wide as an admin editor's cards at
// the same width, with its side cards in an aside beside it; no panel or tab
// caps its own.

const HERE = dirname(fileURLToPath(import.meta.url))
const COMPONENTS = join(HERE, '..')
const EDITOR_SECTIONS = join(
  HERE,
  '../../../../../../../../lib/vue/src/components/editor/CEditorSections.vue',
)
const VIEW_CONTAINER = join(
  HERE,
  '../../../../../../../../lib/vue/src/components/CViewContainer.vue',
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

  it('puts every side column of a panel in its aside slot', () => {
    const split = sources.filter(s => s.text.includes('<PanelBody') && s.text.includes('<aside'))
    expect(split.length).toBeGreaterThan(3)
    expect(split.filter(s => !s.text.includes('<template #aside>')).map(s => s.name)).toEqual([])
  })

  it('places the aside after the main column, or before it with asideFirst', () => {
    const order = props => {
      const w = mount(PanelBody, {
        props,
        attrs: { class: 'flex gap-4', role: 'tabpanel' },
        slots: { default: () => h('p', 'main'), aside: () => h('p', 'side') },
      })
      const row = w.find('[data-panel-body-row]')
      expect(w.attributes('role')).toBe('tabpanel')
      expect(w.find('[data-panel-body-main]').classes()).toContain('gap-4')
      expect(row.classes()).toContain('panel-body__row--aside')
      return row.findAll(':scope > div').map(d => d.text())
    }
    expect(order({})).toEqual(['main', 'side'])
    expect(order({ asideFirst: true })).toEqual(['side', 'main'])
  })

  it('renders no aside column and no aside layout without the slot', () => {
    const w = mount(PanelBody, { slots: { default: () => h('p', 'main') } })
    expect(w.find('[data-panel-body-aside]').exists()).toBe(false)
    expect(w.find('[data-panel-body-row]').classes()).not.toContain('panel-body__row--aside')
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

  it('gives a body without an aside the width of a list page container', () => {
    const style = readFileSync(join(HERE, 'PanelBody.vue'), 'utf8').split('<style>')[1]
    const list = readFileSync(VIEW_CONTAINER, 'utf8')
    expect(list).toContain('max-width: 1392px')
    expect(list).toMatch(/@container \(min-width: 1549px\)[^@]*min\(1296px/)
    const wide = style.slice(style.indexOf('@container (min-width: 1549px)'))
    const rule = sel => wide.match(new RegExp(`[{}]\\s*${sel}\\s*\\{([^}]*)\\}`))?.[1].trim()
    expect(style).toMatch(/\.panel-body__column \{\s*width: min\(1392px, 100%\);/)
    expect(rule('\\.panel-body__column')).toBe('width: min(1296px, 100%);')
    expect(rule('\\.panel-body__row--aside > \\.panel-body__column')).toBe(
      'width: min(1296px, 100% - 525px);',
    )
  })

  it('lays its cards flush with the header card, with no page padding', () => {
    expect(mount(PanelBody, { slots: { default: '<div />' } }).classes()).not.toContain('p-5')
  })

  it('lays every pane, list or panel, on a grey body under white header bands, the toolbar in the header card', () => {
    const shell = readFileSync(join(COMPONENTS, '../views/ProjectShell.vue'), 'utf8')
    const body = shell.match(/<div\s[^>]*data-test-id="pane-body"/)?.[0] || ''
    expect(body).toMatch(/class="[^"]*\bbody-bg\b/)
    expect(body).not.toContain('bg-surface')
    const top = shell.slice(shell.indexOf('<PaneHeader'), shell.indexOf('data-test-id="pane-body"'))
    expect(top).toContain('id="pane-toolbar"')
    expect(readFileSync(join(COMPONENTS, 'PaneHeader.vue'), 'utf8')).not.toContain('bg-emphasis')
  })
})
