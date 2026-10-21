import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { OPERATIONS, readableStage, STAGES, withSubs } from '../config/stages'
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

  // Build's steps sit under headings, each counting its steps, and number
  // straight through them; the rail between steps breaks at a heading.
  it('heads Build steps by group, numbered straight through', () => {
    const wrapper = mountNav()
    const heads = wrapper.findAll('[data-test-id^="nav-group-"]')
    expect(heads.map(h => h.attributes('data-test-id'))).toEqual([
      'nav-group-backend',
      'nav-group-interface',
      'nav-group-guides',
    ])
    expect(heads.map(h => h.find('span').text())).toEqual(['7', '6', '1'])
    expect(heads[0].text()).toContain('project.console.groups.backend')

    const rows = wrapper.findAll('[data-test-id^="section-"][data-state]')
    expect(rows.map(r => r.attributes('data-test-id').replace('section-', ''))).toEqual([
      'dataLayer',
      'connections',
      'automations',
      'agents',
      'roles',
      'permissions',
      'users',
      'pages',
      'customApp',
      'chatbots',
      'externalForms',
      'pwa',
      'other',
      'guide',
    ])
    expect(rows[13].text()).toContain('14')

    const list = wrapper.get('[data-test-id="nav-fold-list"]').element
    const rails = [...list.querySelectorAll('div.border-l-2')]
    expect(rails).toHaveLength(14 - 3)
  })

  // A role that reads none of a group's sections sees no heading for it.
  it('drops a group whose sections the roles hide', () => {
    const stage = readableStage(
      OPERATIONS,
      area => !area.startsWith('manage.') || area === 'manage.tasks',
    )
    const wrapper = mountNav({ stage, current: 'tasks' })
    expect(
      wrapper.findAll('button[data-test-id^="section-"]').map(r => r.attributes('data-test-id')),
    ).toEqual(['section-tasks'])
    expect(wrapper.text()).toContain('project.console.groups.categories')
    expect(wrapper.text()).not.toContain('project.console.groups.insights')
  })

  it('names the web app, custom app and chatbots by their menu labels', () => {
    const wrapper = mountNav()
    expect(wrapper.get('[data-test-id="section-pages"]').text()).toContain(
      'project.console.navLabels.pages',
    )
    expect(wrapper.get('[data-test-id="section-dataLayer"]').text()).toContain(
      'project.console.sections.dataLayer',
    )
  })
})
