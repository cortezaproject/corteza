import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import { ref } from 'vue'
import { PILL_MEANINGS } from '@planetcrust/human-vue/src/components/chip/pillTones'
import { hue } from '@planetcrust/human-vue/src/utils/hues'
import IssueBadge from './IssueBadge.vue'

// A node's issues show as a badge filled in the console's negative hue with a
// white warning glyph.

const mountBadge = issues =>
  mount(IssueBadge, {
    props: { nodeId: 'step_2' },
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
})
