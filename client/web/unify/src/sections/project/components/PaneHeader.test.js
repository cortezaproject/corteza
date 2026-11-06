import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import PaneHeader from './PaneHeader.vue'

const mountHeader = props =>
  mount(PaneHeader, {
    props: { title: 'Publish', icon: 'pi pi-send', ...props },
    global: { mocks: { $t: k => k }, stubs: { ReadOnlyPill: true } },
  })

const titleOf = wrapper =>
  wrapper.findAll('span').find(s => s.text() === 'Publish' && !s.find('span').exists())

// Below lg a section menu row names the section, so the title is kept for
// screen readers only; a page with no menu shows it at every size.
describe('PaneHeader', () => {
  it('hides the title below lg when a menu row names the section', () => {
    expect(titleOf(mountHeader()).classes()).toContain('sr-only')
  })

  it('shows the title and tile at every size when named', () => {
    const wrapper = mountHeader({ named: true })
    expect(titleOf(wrapper).classes()).not.toContain('sr-only')
    expect(wrapper.find('.hidden.lg\\:block').exists()).toBe(false)
  })
})
