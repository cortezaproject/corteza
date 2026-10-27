import { describe, it, expect } from 'vitest'
import { fileURLToPath } from 'node:url'
import { dirname } from 'node:path'
import { sources } from '../../../../lib/vue/src/test/dialogFooters'
import { check } from '../../../../lib/vue/src/test/ratchet'
import { UI_RULES } from '../../../../lib/vue/src/test/uiRules'
import allow from './ui-ratchet.allow.json'

// The UI ratchet over the webapp. Offences recorded in ui-ratchet.allow.json
// are tolerated and may only go down; the rules live in lib/vue's
// test/uiRules.ts.

const SRC = dirname(fileURLToPath(import.meta.url))
const vue = sources(SRC, ['.vue'])

describe('UI ratchet in the webapp', () => {
  it('scans the whole webapp', () => {
    expect(vue.length).toBeGreaterThan(400)
  })

  for (const rule of UI_RULES) {
    it(`${rule.id}: no new ${rule.what}, and the allowlist only shrinks`, () => {
      expect(check(vue, rule, allow)).toEqual({ added: [], stale: [] })
    })
  }
})
