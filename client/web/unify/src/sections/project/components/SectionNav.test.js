import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { STAGES, withSubs } from '../config/stages'
import SectionNav from './SectionNav.vue'

// Build, with sub-items given to Automations so the fold row has some to show.
const BUILD = (build => ({
  ...build,
  sections: build.sections.map(s =>
    s.key === 'automations'
      ? withSubs(s, [
          ['taq', 'pi-share-alt'],
          ['workflow', 'pi-sitemap'],
        ])
      : s,
  ),
}))(STAGES.find(s => s.key === 'build'))

const mountNav = props =>
  mount(SectionNav, {
    props: { stage: BUILD, current: 'dataLayer', ...props },
    global: { mocks: { $t: k => k } },
  })

const list = wrapper => wrapper.get('[data-test-id="nav-fold-list"]')

// Below lg the list folds behind a row naming the current section (and its
// sub-item); the row opens it, and picking a section or sub-item folds it.
describe('SectionNav', () => {
  it('names the current section and sub-item on the fold row', () => {
    const toggle = mountNav({ current: 'automations', currentSub: 'workflow' }).get(
      '[data-test-id="nav-fold-toggle"]',
    )
    expect(toggle.text()).toContain('project.console.sections.automations')
    expect(toggle.text()).toContain('project.console.subs.automations.workflow')
    expect(
      mountNav({ current: 'automations' }).get('[data-test-id="nav-fold-toggle"]').text(),
    ).toContain('project.console.subs.automations.taq')
  })

  it('opens on the fold row and folds again once a section is picked', async () => {
    const wrapper = mountNav()
    const toggle = wrapper.get('[data-test-id="nav-fold-toggle"]')
    expect(list(wrapper).classes()).toContain('hidden')
    expect(toggle.attributes('aria-expanded')).toBe('false')

    await toggle.trigger('click')
    expect(list(wrapper).classes()).not.toContain('hidden')
    expect(toggle.attributes('aria-expanded')).toBe('true')

    await wrapper.get('[data-test-id="section-agents"]').trigger('click')
    expect(wrapper.emitted('select')).toEqual([['agents']])
    expect(list(wrapper).classes()).toContain('hidden')
  })

  it('folds again once a sub-item is picked', async () => {
    const wrapper = mountNav({ current: 'automations' })
    await wrapper.get('[data-test-id="nav-fold-toggle"]').trigger('click')
    await wrapper.get('[data-test-id="section-sub-workflow"]').trigger('click')
    expect(wrapper.emitted('select-sub')).toEqual([['workflow']])
    expect(list(wrapper).classes()).toContain('hidden')
  })

  // The fold is a below-lg affair: at lg the list shows whatever the row says.
  it('keeps the list shown from lg up', () => {
    expect(list(mountNav()).classes()).toContain('lg:block')
  })
})
