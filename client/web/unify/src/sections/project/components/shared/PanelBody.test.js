import { mount } from '@vue/test-utils'
import { h } from 'vue'
import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'
import PanelBody from './PanelBody.vue'

// A panel's main cards take one column, as wide as a list page's container at
// the same width, with its side cards in an aside filling the rest; no panel
// or tab caps its own.

const HERE = dirname(fileURLToPath(import.meta.url))
const COMPONENTS = join(HERE, '..')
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
    const cap = /\b(max-w-[3-7]xl|xl:w-2\/3)\b/
    const capped = sources.flatMap(s => [
      ...[...s.text.matchAll(/class="([^"]*)"/g)]
        .map(m => m[1])
        .filter(c => /\brounded-xl\b/.test(c) && cap.test(c))
        .map(c => `${s.name}: ${c}`),
      ...[...s.text.matchAll(/<CPanel\b[^>]*?\sclass="([^"]*)"/g)]
        .map(m => m[1])
        .filter(c => cap.test(c))
        .map(c => `${s.name}: CPanel ${c}`),
    ])
    expect(capped).toEqual([])
  })

  it('titles a panel card with CPanel, never a row-sized header of its own', () => {
    const own = sources.flatMap(s =>
      [...s.text.matchAll(/<header\b[\s\S]*?<\/header>/g)]
        .filter(m => /\btext-item-title\b/.test(m[0]))
        .map(() => s.name),
    )
    expect(own).toEqual([])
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

  const style = () => readFileSync(join(HERE, 'PanelBody.vue'), 'utf8').split('<style>')[1]
  const rule = (css, sel) =>
    css
      .match(new RegExp(`[{}]\\s*${sel}\\s*\\{([^}]*)\\}`))?.[1]
      .trim()
      .split(/\s*\n\s*/)
  const from = (css, width) => css.slice(css.indexOf(`@container (min-width: ${width})`))

  it('sizes its main column by the list page container, with or without an aside', () => {
    const list = readFileSync(VIEW_CONTAINER, 'utf8')
    expect(list).toContain('max-width: 1392px')
    expect(list).toMatch(/@container \(min-width: 1549px\)[^@]*min\(1296px/)
    const css = style()
    const main = '\\.panel-body__column'
    const beside = '\\.panel-body__row--aside > \\.panel-body__column'
    expect(rule(css, main)).toEqual(['width: min(1392px, 100%);'])
    expect(rule(from(css, '880px'), beside)).toContain('width: min(1392px, 100% - 1rem - 320px);')
    expect(rule(from(css, '1549px'), main)).toEqual(['width: min(1296px, 100%);'])
    expect(rule(from(css, '1549px'), beside)).toEqual(['width: min(1296px, 100% - 1rem - 320px);'])
    expect(css).not.toContain('525px')
  })

  it('lets the aside fill the rest of the body, at least 320px wide', () => {
    const aside = rule(from(style(), '880px'), '\\.panel-body__aside')
    expect(aside).toContain('flex: 1 1 0;')
    expect(aside).toContain('min-width: 320px;')
    expect(style()).not.toContain('max-width')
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
