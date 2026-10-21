import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'

// A TAQ button that shows only an icon still has a name a screen reader can
// say: a label, or an aria-label. A tooltip or a title is not enough.

const TAQ = dirname(fileURLToPath(import.meta.url))

const sources = []
const walk = dir => {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name)
    if (statSync(path).isDirectory()) walk(path)
    else if (name.endsWith('.vue'))
      sources.push({ path: relative(TAQ, path), text: readFileSync(path, 'utf8') })
  }
}
walk(TAQ)

const buttons = sources.flatMap(({ path, text }) =>
  [...text.matchAll(/<Button\b([^>]*?)\/?>/gs)].map(m => ({
    at: `${path}:${text.slice(0, m.index).split('\n').length}`,
    attrs: m[1],
  })),
)
const iconOnly = buttons.filter(
  b => /(^|\s):?icon=/.test(b.attrs) && !/(^|\s):?label=/.test(b.attrs),
)

describe('TAQ button names', () => {
  it('finds the icon-only buttons, so the check below means something', () => {
    expect(iconOnly.length).toBeGreaterThan(25)
  })

  it('names every icon-only button', () => {
    expect(iconOnly.filter(b => !/(^|\s):?aria-label=/.test(b.attrs)).map(b => b.at)).toEqual([])
  })
})
