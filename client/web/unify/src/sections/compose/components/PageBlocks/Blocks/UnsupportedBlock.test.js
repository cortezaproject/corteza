import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

vi.mock('@planetcrust/human-vue', () => ({
  components: { CEmptyState: { name: 'CEmptyState', template: '<div><slot /></div>' } },
}))

vi.mock('vue-i18n', () => ({
  useI18n: () => ({ t: (key, values) => (values ? `${key} ${JSON.stringify(values)}` : key) }),
}))

import UnsupportedBlock from './UnsupportedBlock.vue'

const text = props => mount(UnsupportedBlock, { props }).text()

describe('UnsupportedBlock', () => {
  it('names a kind @Human removed', () => {
    expect(text({ kind: 'SocialFeed' })).toBe('block.unsupported.SocialFeed')
    expect(text({ kind: 'Report' })).toBe('block.unsupported.Report')
  })

  it('names any other kind it has no renderer for', () => {
    expect(text({ kind: 'Foo' })).toBe('block.unsupported.other {"kind":"Foo"}')
  })

  it("shows the caller's text for a block with no kind", () => {
    expect(text({ kind: '', empty: 'No block configured' })).toBe('No block configured')
  })
})
