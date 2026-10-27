import { describe, it, expect } from 'vitest'
import { fileURLToPath } from 'node:url'
import { dirname } from 'node:path'
import { components } from '@planetcrust/human-vue'
import { sources } from '../../../../lib/vue/src/test/dialogFooters'

// Every name the webapp takes out of lib/vue's `components` is one it exports.
// A missing one is `undefined`, which in a <script setup> shadows a globally
// registered block of the same name and renders nothing.

const SRC = dirname(fileURLToPath(import.meta.url))
const DESTRUCTURE = /const\s*\{([^}]*)\}\s*=\s*components\b/g

describe('lib components the webapp destructures', () => {
  it('are all exported by lib/vue', () => {
    const missing = []
    for (const { name, text } of sources(SRC, ['.vue', '.js', '.ts'])) {
      for (const [, list] of text.matchAll(DESTRUCTURE)) {
        for (const entry of list.split(',')) {
          const key = entry.split(':')[0].trim()
          if (key && !(key in components)) missing.push(`${name}: ${key}`)
        }
      }
    }
    expect(missing).toEqual([])
  })
})
