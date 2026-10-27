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
const vue = sources(SRC, ['.vue'])

describe('UI ratchet in lib/vue', () => {
  it('scans the library', () => {
    expect(vue.length).toBeGreaterThan(100)
  })

  for (const rule of UI_RULES) {
    it(`${rule.id}: no new ${rule.what}, and the allowlist only shrinks`, () => {
      expect(check(vue, rule, allow)).toEqual({ added: [], stale: [] })
    })
  }
})
