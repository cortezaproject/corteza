import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CNotice from './CNotice.vue'

describe('CNotice', () => {
  it('centres the icon and message on the action, the icon on the first line', () => {
    const w = mount(CNotice, {
      slots: { default: 'Connected', action: '<button>Refresh</button>' },
    })
    const group = w.get('[data-notice-part="message"]').element.parentElement!
    expect(group.classList).toContain('self-center')
    expect(group.classList).toContain('items-start')
    expect(group.querySelector('i')?.classList).toContain('mt-0.5')
    expect(w.get('[data-notice-part="action"]').classes()).toContain('self-center')
  })
})
