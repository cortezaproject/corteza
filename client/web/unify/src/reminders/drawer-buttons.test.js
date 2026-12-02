import { describe, it, expect } from 'vitest'
import { readdirSync, readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

// The reminders drawer draws its buttons square, as the shell's other drawers
// do (lib/vue's drawer-buttons test).

const DIR = dirname(fileURLToPath(import.meta.url))

const roundedButtons = text =>
  [...text.matchAll(/<Button\b(?:[^>"']|"[^"]*"|'[^']*')*>/g)]
    .map(m => m[0])
    .filter(tag => /\s(:?rounded)[\s=/>]/.test(tag))

describe('reminders drawer buttons', () => {
  it('draws no rounded Button', () => {
    const found = readdirSync(DIR)
      .filter(f => f.endsWith('.vue'))
      .flatMap(f =>
        roundedButtons(readFileSync(join(DIR, f), 'utf8')).map(tag => `${f}: ${tag.slice(0, 80)}`),
      )
    expect(found).toEqual([])
  })
})
