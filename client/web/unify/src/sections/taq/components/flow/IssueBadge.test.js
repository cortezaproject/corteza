import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { PILL_MEANINGS } from '@planetcrust/human-vue/src/components/chip/pillTones'
import { hue } from '@planetcrust/human-vue/src/utils/hues'
import IssueBadge from './IssueBadge.vue'

// A node's issues show as a badge filled in the console's negative hue with a
// white warning glyph.

const mountBadge = (issues, selected = false) =>
  mount(IssueBadge, {
    props: { nodeId: 'step_2', selected },
    global: {
      provide: { 'taq-issues-by-node': ref({ step_2: issues }) },
      mocks: { $t: k => k },
      directives: { tooltip: {} },
    },
  })

describe('IssueBadge', () => {
  it('fills the badge in the negative hue with a white glyph', () => {
    const badge = mountBadge([{ message: 'step 2 needs a value for to' }]).find(
      '[data-test-id="taq-node-issues"]',
    )
    expect(badge.classes()).toEqual(
      expect.arrayContaining(hue(PILL_MEANINGS.negative).solid.split(' ')),
    )
    expect(badge.classes()).toContain('text-white')
    expect(badge.classes()).not.toContain('bg-surface')
  })

  it('shows nothing for a node without issues', () => {
    expect(mountBadge([]).find('[data-test-id="taq-node-issues"]').exists()).toBe(false)
  })

  it('rides the card as it grows on hover and when selected', () => {
    const issues = [{ message: 'step 2 needs a value for to' }]
    const frame = w => w.find('[data-test-id="taq-node-issues"]').element.parentElement.classList
    expect([...frame(mountBadge(issues))]).toEqual(
      expect.arrayContaining(['absolute', 'inset-0', 'peer-hover:scale-[1.02]']),
    )
    expect([...frame(mountBadge(issues))]).not.toContain('scale-[1.02]')
    expect([...frame(mountBadge(issues, true))]).toContain('scale-[1.02]')
  })
})
