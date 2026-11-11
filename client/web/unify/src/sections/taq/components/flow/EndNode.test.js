import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import EndNode from './EndNode.vue'

// An End opens its Returns form on click, so it reads as clickable and, while
// open, wears the selected step card's border and lift.

const mountEnd = (selected = false) =>
  mount(EndNode, {
    props: { id: 'end_step_1', selected },
    global: {
      mocks: { $t: k => k },
      stubs: { Handle: true },
    },
  }).find('[data-test-id="taq-end-node"]')

describe('EndNode', () => {
  it('reads as clickable at rest, without the open border', () => {
    const pill = mountEnd()
    expect(pill.classes()).toEqual(
      expect.arrayContaining(['cursor-pointer', 'hover:shadow', 'border', 'border-surface']),
    )
    expect(pill.classes()).not.toContain('!border-primary')
  })

  it('wears the selected step card border and lift while open', () => {
    const pill = mountEnd(true)
    expect(pill.classes()).toEqual(
      expect.arrayContaining(['!border-primary', 'scale-[1.02]', 'shadow']),
    )
    expect(pill.classes()).not.toContain('border-surface')
  })
})
