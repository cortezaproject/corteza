import { describe, it, expect, beforeAll } from 'vitest'
import { mount, flushPromises } from '@vue/test-utils'
import CInputRole from './CInputRole.vue'

beforeAll(() => {
  // PrimeVue overlays bind a matchMedia listener on mount; jsdom has none.
  // @ts-expect-error assigning a stub over a property jsdom does not define
  window.matchMedia = (q: string) => ({
    matches: false,
    media: q,
    onchange: null,
    addEventListener() {},
    removeEventListener() {},
    addListener() {},
    removeListener() {},
    dispatchEvent: () => false,
  })
})

const LISTED = [
  { roleID: 'SA', handle: 'super-admin', name: 'Super administrator', isBypass: true },
  { roleID: 'R1', handle: 'admin', name: 'Administrator' },
]

function mountRole(props: Record<string, unknown> = {}) {
  const api = {
    roleListCancellable: () => ({ response: async () => ({ set: LISTED }), cancel: () => {} }),
    roleRead: async ({ roleID }: { roleID: string }) => LISTED.find(r => r.roleID === roleID),
  }
  const w = mount(CInputRole, { props, global: { provide: { $SystemAPI: api } } })
  return () => (w.vm as unknown as { filteredOptions: Array<{ roleID: string }> }).filteredOptions
}

describe('CInputRole exclusions', () => {
  it('offers a bypass role by default', async () => {
    const options = mountRole()
    await flushPromises()

    expect(options().map(r => r.roleID)).toEqual(['SA', 'R1'])
  })

  it('leaves bypass roles out under excludeBypass', async () => {
    const options = mountRole({ excludeBypass: true })
    await flushPromises()

    expect(options().map(r => r.roleID)).toEqual(['R1'])
  })
})
