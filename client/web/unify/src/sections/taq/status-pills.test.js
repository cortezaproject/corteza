import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join, relative } from 'node:path'

// A state a TAQ or a run is in reads as a rounded CPill; the section has no
// PrimeVue Tag, whose square default reads as a type.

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

describe('TAQ status pills', () => {
  it('shows statuses as pills on the list, the run banner and the trace panel', () => {
    const withPill = sources.filter(s => s.text.includes('<CPill')).map(s => s.path)
    expect(withPill).toEqual(
      expect.arrayContaining([
        'views/List.vue',
        'views/Builder.vue',
        'components/builder/TracePanel.vue',
      ]),
    )
  })

  it('uses no Tag', () => {
    expect(sources.filter(s => /<Tag[\s>/]/.test(s.text)).map(s => s.path)).toEqual([])
  })
})
