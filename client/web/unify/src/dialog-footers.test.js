import { describe, it, expect } from 'vitest'
import { fileURLToPath } from 'node:url'
import { dirname } from 'node:path'
import {
  sources,
  dialogs,
  footerViolations,
  confirmViolations,
  describeViolation,
} from '../../../../lib/vue/src/test/dialogFooters'

// Every dialog footer in the webapp: small buttons, padding left to the theme,
// confirm prompts small too. The rule and its scanner live in lib/vue.

const SRC = dirname(fileURLToPath(import.meta.url))
const all = sources(SRC, ['.vue', '.js', '.ts'])
const vue = all.filter(s => s.name.endsWith('.vue'))

describe('dialog footers in the webapp', () => {
  it('finds the dialogs and the prompts, so the sweep below means something', () => {
    expect(vue.flatMap(s => dialogs(s.text)).filter(d => d.footer).length).toBeGreaterThan(50)
    const prompts = all.flatMap(s => s.text.match(/\bconfirm\.require\(/g) ?? [])
    expect(prompts.length).toBeGreaterThan(15)
  })

  it('every footer action is a small button and no dialog pads its own footer', () => {
    expect(vue.flatMap(footerViolations).map(describeViolation)).toEqual([])
  })

  it('every confirm prompt asks for small buttons', () => {
    expect(all.flatMap(confirmViolations).map(describeViolation)).toEqual([])
  })
})
