import { describe, it, expect } from 'vitest'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import { sources } from '../test/dialogFooters'
import { check } from '../test/ratchet'
import { UI_RULES } from '../test/uiRules'
import allow from './ui-ratchet.allow.json'

// The UI ratchet over lib/vue. Offences recorded in ui-ratchet.allow.json are
// tolerated and may only go down; the rules live in test/uiRules.ts.

const SRC = join(dirname(fileURLToPath(import.meta.url)), '..')
const all = sources(SRC, ['.vue', '.ts', '.js'])
const vue = all.filter(s => s.name.endsWith('.vue'))

describe('UI ratchet in lib/vue', () => {
  it('scans the library', () => {
    expect(vue.length).toBeGreaterThan(100)
  })

  for (const rule of UI_RULES) {
    it(`${rule.id}: no new ${rule.what}, and the allowlist only shrinks`, () => {
      expect(check(all, rule, allow)).toEqual({ added: [], stale: [] })
    })
  }
})
