import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import { resourceKind } from '@planetcrust/human-vue'
import { DESK, readableStage, STAGES, withSubs } from '../config/stages'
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

  // Build's steps sit under headings, in order, with no step numbers and no
  // counts; the rail between steps breaks at a heading.
  it('heads Build steps by group, unnumbered', () => {
    const wrapper = mountNav()
    const heads = wrapper.findAll('[data-test-id^="nav-group-"]')
    const groups = ['data', 'automation', 'ai', 'access', 'interface', 'guides']
    expect(heads.map(h => h.attributes('data-test-id'))).toEqual(groups.map(g => `nav-group-${g}`))
    expect(heads.map(h => h.text())).toEqual(groups.map(g => `project.console.groups.${g}`))

    const rows = wrapper.findAll('[data-test-id^="section-"][data-state]')
    expect(rows.map(r => r.attributes('data-test-id').replace('section-', ''))).toEqual([
      'dataLayer',
      'connections',
      'automations',
      'agents',
      'roles',
      'permissions',
      'users',
      'userGroups',
      'clients',
      'pages',
      'customApp',
      'chatbots',
      'externalForms',
      'pwa',
      'guide',
    ])
    rows.forEach(r => expect(r.text()).not.toMatch(/\d/))

    const list = wrapper.get('[data-test-id="nav-fold-list"]').element
    const rails = [...list.querySelectorAll('div.border-s-2')]
    expect(rails).toHaveLength(15 - 6)
  })

  // A role that reads one category keeps the work views beside it, and the
  // desk's settings; the category is a heading over its queue.
  it('keeps the work views beside the one category the roles leave', () => {
    const stage = readableStage(
      DESK,
      area => !area.startsWith('manage.') || area === 'manage.tasks',
    )
    const wrapper = mountNav({ stage, current: 'tasks', counts: { tasks: 4 } })
    expect(
      wrapper.findAll('button[data-test-id^="section-"]').map(r => r.attributes('data-test-id')),
    ).toEqual([
      'section-my',
      'section-watching',
      'section-triage',
      'section-nearBreach',
      'section-major',
      'section-board',
      'section-overview',
      'section-deskSettings',
    ])
    expect(wrapper.text()).toContain('project.console.groups.work')
    expect(wrapper.get('[data-test-id="nav-category-tasks"]').text()).toContain(
      'project.console.sections.tasks',
    )
    // A category heading names it without a count; its queues carry theirs
    expect(wrapper.find('[data-test-id="section-count-tasks"]').exists()).toBe(false)
    expect(wrapper.get('[data-test-id="nav-category-tasks"]').text()).not.toContain('4')
    const queue = wrapper.get('[data-test-id="queue-operationalTasks"]')
    expect(queue.text()).toContain('project.console.subs.tasks.operationalTasks')
    expect(queue.attributes('aria-current')).toBe('page')
  })

  // Each queue row opens its category on that queue; the current one is the
  // queue named, else the category's first.
  it('opens a category on the queue picked', async () => {
    const wrapper = mountNav({ stage: DESK, current: 'incidents', currentSub: 'problems' })
    const current = wrapper.findAll('[aria-current="page"]').map(r => r.attributes('data-test-id'))
    expect(current).toEqual(['queue-problems'])
    expect(wrapper.findAll('[data-test-id^="queue-"][data-test-id$="Line"]')).toHaveLength(1)

    await wrapper.get('[data-test-id="queue-erasure"]').trigger('click')
    expect(wrapper.emitted('select-queue')).toEqual([['privacy', 'erasure']])

    const first = mountNav({ stage: DESK, current: 'incidents' })
    expect(first.get('[data-test-id="queue-firstLine"]').attributes('aria-current')).toBe('page')
  })

  // A role that reads no category sees no Manage at all, My work included.
  it('drops the work view with the last category', () => {
    const stage = readableStage(DESK, area => !area.startsWith('manage.'))
    expect(stage.sections).toEqual([])
  })

  it('names the pages section by its menu label', () => {
    const wrapper = mountNav()
    expect(wrapper.get('[data-test-id="section-pages"]').text()).toContain(
      'project.console.navLabels.pages',
    )
    expect(wrapper.get('[data-test-id="section-dataLayer"]').text()).toContain(
      'project.console.sections.dataLayer',
    )
  })

  it('draws the pages section in its menu icon', () => {
    const label = key =>
      mountNav({ current: key })
        .get(`[data-test-id="section-${key}"]`)
        .findComponent({ name: 'CEntityLabel' })
    expect(label('pages').props('icon')).toBe('pi pi-box')
    expect(label('dataLayer').props('icon')).toBe('pi pi-database')
    expect(mountNav({ current: 'pages' }).get('[data-test-id="nav-fold-toggle"]').html()).toContain(
      'pi-box',
    )
    expect(BUILD.sections.find(s => s.key === 'pages').icon).toBe(resourceKind('compose:page').icon)
  })

  // Tiles are soft, the current row's solid: in the steps, on the fold row and
  // in the desk's queues.
  it("fills only the current row's tile", () => {
    const tiles = wrapper =>
      Object.fromEntries(
        wrapper
          .findAll('button[data-test-id^="section-"], button[data-test-id^="queue-"]')
          .map(r => [
            r.attributes('data-test-id'),
            r.findComponent({ name: 'CEntityLabel' }).props('tile'),
          ]),
      )
    const build = tiles(mountNav({ current: 'agents' }))
    expect(build['section-agents']).toBe('solid')
    expect(Object.entries(build).filter(([, t]) => t === 'solid')).toHaveLength(1)
    expect(build['section-dataLayer']).toBe('soft')
    const fold = mountNav({ current: 'agents' }).get('[data-test-id="nav-fold-toggle"]')
    expect(fold.findComponent({ name: 'CEntityLabel' }).props('tile')).toBe('solid')

    const desk = tiles(mountNav({ stage: DESK, current: 'incidents', currentSub: 'problems' }))
    expect(desk['queue-problems']).toBe('solid')
    expect(desk['queue-firstLine']).toBe('soft')
    expect(desk['section-my']).toBe('soft')
  })

  // A soft tile fills while its row is hovered; the current one is solid already.
  it('lifts every tile but the current one inside a hover-group row', () => {
    const lifts = wrapper =>
      Object.fromEntries(
        wrapper
          .findAll('button[data-test-id^="section-"], button[data-test-id^="queue-"]')
          .map(r => [
            r.attributes('data-test-id'),
            r.classes('group') && r.findComponent({ name: 'CEntityLabel' }).props('lift'),
          ]),
      )
    const build = lifts(mountNav({ current: 'agents' }))
    expect(build['section-agents']).toBe(false)
    expect(build['section-dataLayer']).toBe(true)

    const desk = lifts(mountNav({ stage: DESK, current: 'incidents', currentSub: 'problems' }))
    expect(desk['queue-problems']).toBe(false)
    expect(desk['queue-firstLine']).toBe(true)
    expect(desk['section-my']).toBe(true)
  })

  // A section not built yet is dimmed and carries an hourglass, in the steps
  // and in the grouped rows; a built one has neither.
  it('marks the sections not built yet', () => {
    const build = mountNav()
    const guide = build.get('[data-test-id="section-guide"]')
    expect(guide.find('[data-test-id="section-unbuilt-guide"]').attributes('aria-label')).toBe(
      'project.console.unbuilt',
    )
    expect(guide.find('.opacity-50').exists()).toBe(true)
    const built = build.get('[data-test-id="section-externalForms"]')
    expect(built.find('[data-test-id^="section-unbuilt-"]').exists()).toBe(false)
    expect(built.find('.opacity-50').exists()).toBe(false)

    const desk = mountNav({ stage: DESK, current: 'my' })
    expect(desk.find('[data-test-id^="section-unbuilt-"]').exists()).toBe(false)
  })

  it('counts what awaits triage in the view’s hue, every other view neutrally', () => {
    const desk = mountNav({ stage: DESK, current: 'my', counts: { triage: 3, my: 2 } })
    expect(desk.get('[data-test-id="section-count-triage"]').attributes('data-tone')).toBe('purple')
    expect(desk.get('[data-test-id="section-count-my"]').attributes('data-tone')).toBe('neutral')
  })

  // A row with a mark ends in it: its icon, tone and name.
  it('ends a marked row in its mark', () => {
    const wrapper = mountNav({
      marks: {
        agents: {
          state: 'awaiting',
          icon: 'pi pi-clock',
          tone: 'text-amber-600',
          label: 'Awaiting',
        },
      },
    })
    const mark = wrapper.get('[data-test-id="section-agents"] [data-test-id="section-mark-agents"]')
    expect(mark.attributes('data-state')).toBe('awaiting')
    expect(mark.attributes('aria-label')).toBe('Awaiting')
    expect(mark.classes()).toEqual(expect.arrayContaining(['pi-clock', 'text-amber-600']))
    expect(wrapper.find('[data-test-id="section-mark-dataLayer"]').exists()).toBe(false)
  })
})
