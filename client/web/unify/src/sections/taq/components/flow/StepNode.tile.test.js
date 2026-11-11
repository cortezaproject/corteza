import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// A step on the canvas is a tile in its category's hue: soft at rest, solid
// while the step is selected.

vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: k => k }) }))
vi.mock('@vue-flow/core', () => ({ Handle: { template: '<i />' }, Position: { Top: 'top' } }))

import StepNode from './StepNode.vue'

const functions = [{ ref: 'composeRecordsCreate', groups: ['Records'] }]

function mountNode(selected) {
  return mount(StepNode, {
    props: {
      id: 'step_1',
      selected,
      functions,
      data: {
        label: 'Create Record',
        nodeType: 'composeRecordsCreate',
        icon: { type: 'name', value: 'plus' },
      },
    },
    global: {
      mocks: { $t: k => k },
      stubs: {
        Card: { template: '<div><slot name="content" /></div>' },
        Button: true,
        Menu: true,
        IssueBadge: true,
        StepPreviewPopover: true,
      },
    },
  })
}

const tile = w => w.find('[data-node-part="icon"]')

describe('StepNode tile', () => {
  it('rests soft in its category hue', () => {
    const t = tile(mountNode(false))
    expect(t.attributes('data-taq-tile')).toBe('soft')
    expect(t.classes()).toContain('bg-indigo-100')
    expect(t.find('i').classes()).toContain('pi-plus')
  })

  it('fills solid while selected', () => {
    const t = tile(mountNode(true))
    expect(t.attributes('data-taq-tile')).toBe('solid')
    expect(t.classes()).toContain('bg-indigo-600')
  })
})
