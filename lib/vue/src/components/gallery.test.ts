import { describe, it, expect, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'
import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { sources } from '../test/dialogFooters'
import type { GalleryEntry } from './gallery'
import allow from './gallery.allow.json'

// Every exported component has a gallery entry, or is on gallery.allow.json,
// which may only shrink; and every entry's variants render without a warning.

const here = dirname(fileURLToPath(import.meta.url))

const entries = Object.entries(
  import.meta.glob<GalleryEntry>('./**/*.gallery.ts', { eager: true, import: 'default' }),
)

// The public components: exported from a barrel (directly or loaded on
// demand), or registered globally.
const registry = readFileSync(join(here, '../plugins/primevue-components.ts'), 'utf8')
const exported = [
  ...new Set([
    ...sources(here, ['index.ts']).flatMap(s =>
      [
        ...s.text.matchAll(
          /default as (C[A-Z][A-Za-z0-9]+)|export const (C[A-Z][A-Za-z0-9]+) = defineAsyncComponent/g,
        ),
      ].map(m => m[1] || m[2]),
    ),
    ...[...registry.matchAll(/app\.component\('(C[A-Z][A-Za-z0-9]+)'/g)].map(m => m[1]),
  ]),
].sort()

describe('block gallery', () => {
  it('reads the exported components and the entries', () => {
    expect(exported.length).toBeGreaterThan(90)
    expect(entries.length).toBeGreaterThan(5)
  })

  it('names each entry after its file and its folder', () => {
    const wrong = entries
      .filter(([path, e]) => {
        const parts = path.replace('./', '').split('/')
        const family = parts.length > 1 ? parts[0] : 'components'
        return parts.at(-1) !== `${e.name}.gallery.ts` || e.family !== family
      })
      .map(([path]) => path)
    expect(wrong).toEqual([])
  })

  it('gives every exported component an entry, and the allowlist only shrinks', () => {
    const named = new Set(entries.map(([, e]) => e.name))
    const missing = exported.filter(n => !named.has(n) && !allow.includes(n))
    const stale = allow.filter(n => named.has(n) || !exported.includes(n))
    expect({ missing, stale }).toEqual({ missing: [], stale: [] })
  })

  for (const [path, entry] of entries) {
    for (const variant of entry.variants) {
      it(`${entry.name} · ${variant.name} renders without a warning`, () => {
        vi.mocked(console.error).mockClear()
        vi.mocked(console.warn).mockClear()
        const Host = defineComponent({ setup: () => variant.render })
        const wrapper = mount(Host, {
          global: { plugins: [createPinia()], provide: { $SystemAPI: { baseURL: '' } } },
        })
        expect(wrapper.html(), path).not.toBe('')
        expect(console.error).not.toHaveBeenCalled()
        // The test locale is empty on purpose (test/setup.ts), so a missing
        // translation key is the environment, not the block.
        const warnings = vi
          .mocked(console.warn)
          .mock.calls.map(c => String(c[0]))
          .filter(w => !w.startsWith('[intlify] Not found'))
        expect(warnings).toEqual([])
        wrapper.unmount()
      })
    }
  }

  it('keeps the gallery out of the components barrel', () => {
    expect(readFileSync(join(here, 'index.ts'), 'utf8')).not.toMatch(/gallery/)
  })
})
