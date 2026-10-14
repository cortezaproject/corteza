import { describe, it, expect } from 'vitest'
import { readFileSync, globSync } from 'node:fs'
import { join, dirname, relative } from 'node:path'
import { fileURLToPath } from 'node:url'

// Controls are grouped with CFormSection, a titled group with a hairline
// between siblings, or CListDetail for a list of item editors. PrimeVue's
// Fieldset draws a box with its title cut into the border, which nests box in
// box inside dialogs and editor sections, so the webapp does not use it.

const here = dirname(fileURLToPath(import.meta.url))
const files = globSync('**/*.vue', { cwd: here }).map(f => join(here, f))

const FIELDSET = /<Fieldset[\s>]/

describe('form grouping', () => {
  it('scans the whole webapp', () => {
    expect(files.length).toBeGreaterThan(400)
  })

  it('uses no PrimeVue Fieldset', () => {
    const offenders = files
      .filter(f => FIELDSET.test(readFileSync(f, 'utf8')))
      .map(f => relative(here, f))
    expect(offenders).toEqual([])
  })
})
