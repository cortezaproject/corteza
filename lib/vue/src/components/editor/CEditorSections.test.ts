import { describe, it, expect, vi } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import CEditorSection from './CEditorSection.vue'
import CEditorSectionAnchor from './CEditorSectionAnchor.vue'
import CEditorSections from './CEditorSections.vue'

const rect = (top: number, height = 100) =>
  ({ top, bottom: top + height, left: 0, right: 0, width: 0, height, x: 0, y: top }) as DOMRect

// A scrolling container around the stack, with one section per title.
const Harness = defineComponent({
  props: {
    titles: { type: Array as () => string[], required: true },
    pinned: { type: Boolean, default: false },
  },
  setup(props) {
    return () =>
      h('div', { style: 'overflow-y: auto', 'data-test-id': 'scroller' }, [
        h(CEditorSections, { pinnedHeaders: props.pinned }, () =>
          props.titles.map(t =>
            h(CEditorSection, { key: t, id: t, title: t, icon: `pi pi-${t}` }, () => `${t} body`),
          ),
        ),
      ])
  },
})

const mountStack = async (titles: string[], pinned = false) => {
  const w = mount(Harness, { props: { titles, pinned }, attachTo: document.body })
  await nextTick()
  await nextTick()
  return w
}

const rail = (w: ReturnType<typeof mount>) => w.find('[data-editor-sections-rail]')
const items = (w: ReturnType<typeof mount>) =>
  w.findAll('[data-editor-sections-item]').map(b => b.attributes('data-editor-sections-item'))
const current = (w: ReturnType<typeof mount>) =>
  w.find('[data-editor-sections-item][aria-current="true"]').attributes('data-editor-sections-item')

// Places each section's top at the given offset from the top of an 800px tall
// scroller, 100px tall unless given as [top, height].
const layout = (w: ReturnType<typeof mount>, tops: Record<string, number | [number, number]>) => {
  w.find('[data-test-id="scroller"]').element.getBoundingClientRect = () => rect(0, 800)
  for (const [id, at] of Object.entries(tops)) {
    const [top, height] = typeof at === 'number' ? [at, 100] : at
    w.find(`[data-editor-section="${id}"]`).element.getBoundingClientRect = () => rect(top, height)
  }
}

const scroll = async (w: ReturnType<typeof mount>) => {
  await w.find('[data-test-id="scroller"]').trigger('scroll')
  await nextTick()
}

describe('CEditorSection', () => {
  it('renders the header parts and the body', () => {
    const w = mount(CEditorSection, {
      props: { id: 'info', title: 'Info', description: 'Name and email', icon: 'pi pi-user' },
      slots: { default: () => 'fields', actions: () => h('button', 'Add') },
    })
    expect(w.attributes('id')).toBe('section-info')
    expect(w.attributes('aria-labelledby')).toBe('section-info-title')
    expect(w.find('[data-section-part="title"]').attributes('id')).toBe('section-info-title')
    expect(w.find('[data-section-part="title"]').text()).toBe('Info')
    expect(w.find('[data-section-part="description"]').text()).toBe('Name and email')
    expect(w.find('[data-section-part="icon"] i').classes()).toEqual(['pi', 'pi-user'])
    // The tile is the console's header tile: the size the project headers use.
    expect(w.find('[data-section-part="icon"]').classes()).toEqual(
      expect.arrayContaining(['w-10', 'h-10', 'text-lg']),
    )
    expect(w.find('header').classes()).toContain('items-start')
    expect(w.find('[data-section-part="title"]').element.parentElement?.classList).toContain(
      'self-center',
    )
    expect(w.find('[data-section-part="actions"]').text()).toBe('Add')
    expect(w.find('[data-section-part="body"]').text()).toBe('fields')
  })

  it('pads the body unless flush', () => {
    const padded = mount(CEditorSection, { props: { id: 'a', title: 'A' } })
    expect(padded.find('[data-section-part="body"]').classes()).toContain('p-4')
    const flush = mount(CEditorSection, { props: { id: 'b', title: 'B', flush: true } })
    expect(flush.find('[data-section-part="body"]').classes()).not.toContain('p-4')
  })

  it("takes its icon from a resource's kind, on a neutral tile", () => {
    const w = mount(CEditorSection, { props: { id: 'r', title: 'Roles', resource: 'system:role' } })
    const tile = w.find('[data-section-part="icon"]')
    expect(tile.find('i').classes()).toContain('pi-id-card')
    expect(tile.classes()).toEqual(expect.arrayContaining(['bg-emphasis', 'text-muted-color']))
  })

  it('leaves out the parts it is given nothing for', () => {
    const w = mount(CEditorSection, { props: { id: 'bare', title: 'Bare' } })
    for (const part of ['icon', 'description', 'actions']) {
      expect(w.find(`[data-section-part="${part}"]`).exists(), part).toBe(false)
    }
  })
})

describe('CEditorSections', () => {
  it('lists every section in document order once there are two', async () => {
    const w = await mountStack(['info', 'security'])
    expect(rail(w).exists()).toBe(true)
    expect(items(w)).toEqual(['info', 'security'])
  })

  it('fills a resting rail tile in the primary colour while its row is hovered', async () => {
    const w = await mountStack(['info', 'security'])
    const lift = ['group-hover:bg-primary', 'group-hover:text-primary-contrast']
    for (const id of ['info', 'security']) {
      const row = w.find(`[data-editor-sections-item="${id}"]`)
      const tile = row.find('span')
      expect(row.classes()).toContain('group')
      if (row.attributes('aria-current')) expect(tile.classes()).toContain('bg-primary')
      else expect(tile.classes()).toEqual(expect.arrayContaining(['bg-emphasis', ...lift]))
    }
  })

  it('shows no rail for a single section and keeps the list column', async () => {
    const w = await mountStack(['info'])
    expect(rail(w).exists()).toBe(false)
    expect(w.find('[data-editor-sections-content]').classes()).toContain('c-editor-sections__cards')
  })

  it('puts the cards between the rail and a balancing column', async () => {
    const w = await mountStack(['info', 'security'])
    expect(rail(w).classes()).toContain('c-editor-sections__rail')
    expect(w.find('[data-editor-sections-balance]').classes()).toContain(
      'c-editor-sections__balance',
    )
    expect(w.find('[data-editor-sections-content]').classes()).toContain('c-editor-sections__cards')
  })

  it("caps the rail at its scroller's visible height so a long rail scrolls", async () => {
    const watched: { cb: () => void; els: Element[] }[] = []
    vi.stubGlobal(
      'ResizeObserver',
      class {
        entry: { cb: () => void; els: Element[] }
        constructor(cb: () => void) {
          this.entry = { cb, els: [] }
          watched.push(this.entry)
        }
        observe(el: Element) {
          this.entry.els.push(el)
        }
        unobserve() {}
        disconnect() {}
      },
    )
    try {
      const w = await mountStack(['info', 'security'])
      const scroller = w.find('[data-test-id="scroller"]').element
      expect(rail(w).classes()).toContain('c-editor-sections__rail--paged')
      Object.defineProperty(scroller, 'clientHeight', { configurable: true, value: 640 })
      const observing = watched.find(o => o.els.includes(scroller))
      expect(observing).toBeTruthy()
      observing!.cb()
      const root = w.find('[data-editor-sections]').element as HTMLElement
      expect(root.style.getPropertyValue('--editor-sections-viewport')).toBe('640px')
    } finally {
      vi.unstubAllGlobals()
    }
  })

  it('marks the rail entry of a section that needs attention, and no other', async () => {
    const w = mount(
      defineComponent({
        setup: () => () =>
          h('div', { style: 'overflow-y: auto' }, [
            h(CEditorSections, null, () => [
              h(CEditorSection, { id: 'a', title: 'a' }, () => 'a'),
              h(CEditorSection, { id: 'b', title: 'b', attention: true }, () => 'b'),
            ]),
          ]),
      }),
      { attachTo: document.body },
    )
    await nextTick()
    await nextTick()
    const marked = w
      .findAll('[data-editor-sections-item]')
      .filter(b => b.find('[data-editor-sections-attention]').exists())
      .map(b => b.attributes('data-editor-sections-item'))
    expect(marked).toEqual(['b'])
    w.unmount()
  })

  it('drops a section from the rail when it unmounts', async () => {
    const w = await mountStack(['info', 'security', 'roles', 'avatar'])
    await w.setProps({ titles: ['info', 'roles', 'avatar'] })
    await nextTick()
    expect(items(w)).toEqual(['info', 'roles', 'avatar'])
  })

  it('scrolls to a section picked in the rail and marks it', async () => {
    const w = await mountStack(['info', 'security', 'roles'])
    const el = w.find('[data-editor-section="roles"]').element
    el.scrollIntoView = vi.fn()
    await w.find('[data-editor-sections-item="roles"]').trigger('click')
    expect(el.scrollIntoView).toHaveBeenCalledWith({ behavior: 'smooth', block: 'start' })
    expect(current(w)).toBe('roles')
  })

  it('marks the last section whose top has passed the scroller top', async () => {
    const w = await mountStack(['info', 'security', 'roles'])
    layout(w, { info: -400, security: 40, roles: 600 })
    await scroll(w)
    expect(current(w)).toBe('security')

    layout(w, { info: -900, security: -500, roles: 20 })
    await scroll(w)
    expect(current(w)).toBe('roles')
  })

  it('hands over to the next section once a header scrolls out of view', async () => {
    const w = await mountStack(['info', 'security', 'roles'])
    // A tall info card: its header scrolled out, its body still fills the top.
    layout(w, { info: [-100, 584], security: 500, roles: 900 })
    await scroll(w)
    expect(current(w)).toBe('security')

    // No header in view: the card filling it stays current.
    layout(w, { info: [-60, 904], security: 860, roles: 1200 })
    await scroll(w)
    expect(current(w)).toBe('info')
  })

  it('with pinned headers marks the section spanning the top, not the next header', async () => {
    const w = await mountStack(['info', 'security', 'roles'], true)
    // Info's last rows still fill the top under its pinned header.
    layout(w, { info: [-300, 380], security: 100, roles: 600 })
    await scroll(w)
    expect(current(w)).toBe('info')

    // Info has scrolled wholly past: security spans the top.
    layout(w, { info: [-400, 380], security: -20, roles: 500 })
    await scroll(w)
    expect(current(w)).toBe('security')
  })

  it('keeps the first card still showing marked at the scroll end', async () => {
    const w = await mountStack(['info', 'security', 'roles'])
    const scroller = w.find('[data-test-id="scroller"]').element
    Object.defineProperties(scroller, {
      scrollHeight: { value: 1500, configurable: true },
      clientHeight: { value: 500, configurable: true },
      scrollTop: { value: 1000, configurable: true },
    })
    layout(w, { info: -900, security: 20, roles: 200 })
    await scroll(w)
    expect(current(w)).toBe('security')
  })

  it('marks the icon of the card the rail marks current', async () => {
    const w = await mountStack(['info', 'security', 'roles'])
    const marked = () =>
      w
        .findAll('[data-section-part="icon"][data-current]')
        .map(i => i.element.closest('[data-editor-section]')?.getAttribute('data-editor-section'))

    layout(w, { info: -400, security: 40, roles: 600 })
    await scroll(w)
    expect(marked()).toEqual(['security'])
    expect(w.find('#section-security [data-section-part="icon"]').classes()).toContain('bg-primary')
    expect(w.find('#section-security [data-section-part="title"]').classes()).toContain(
      'text-primary',
    )
    expect(w.find('#section-info [data-section-part="title"]').classes()).toContain('text-color')
    expect(w.find('[data-editor-sections-item="security"] span:last-child').classes()).toContain(
      'text-primary',
    )
    expect(w.find('[data-editor-sections-item="info"] span:last-child').classes()).not.toContain(
      'text-primary',
    )

    layout(w, { info: -900, security: -500, roles: 20 })
    await scroll(w)
    expect(marked()).toEqual(['roles'])
  })

  it('marks no card icon while no rail shows', async () => {
    const w = await mountStack(['info'])
    expect(w.find('[data-section-part="icon"]').attributes('data-current')).toBeUndefined()
  })

  it('keeps a picked section marked until the reader scrolls by hand', async () => {
    const w = await mountStack(['info', 'security', 'roles'])
    w.find('[data-editor-section="security"]').element.scrollIntoView = vi.fn()
    await w.find('[data-editor-sections-item="security"]').trigger('click')

    // Mid smooth-scroll the first section is still at the top.
    layout(w, { info: 0, security: 300, roles: 800 })
    await scroll(w)
    expect(current(w)).toBe('security')

    await w.find('[data-test-id="scroller"]').trigger('wheel')
    await scroll(w)
    expect(current(w)).toBe('info')
  })

  it('follows a scroller inside the content holding anchor blocks', async () => {
    // The page does not scroll; a grid inside the stack does.
    const Grid = defineComponent({
      setup() {
        return () =>
          h(CEditorSections, null, () =>
            h('div', { style: 'overflow-y: auto', 'data-test-id': 'grid' }, [
              ...['system', 'user', 'role'].map(t =>
                h(CEditorSectionAnchor, { key: t, id: t, title: t }, () => `${t} rows`),
              ),
            ]),
          )
      },
    })
    const w = mount(Grid, { attachTo: document.body })
    await nextTick()
    await nextTick()
    expect(items(w)).toEqual(['system', 'user', 'role'])

    const grid = w.find('[data-test-id="grid"]')
    // The grid starts 200px down the page; user is 30px into it.
    grid.element.getBoundingClientRect = () => rect(200, 800)
    const tops: Record<string, number> = { system: -700, user: 230, role: 600 }
    for (const [id, top] of Object.entries(tops)) {
      w.find(`[data-editor-section="${id}"]`).element.getBoundingClientRect = () => rect(top)
    }
    await grid.trigger('scroll')
    await nextTick()
    expect(current(w)).toBe('user')
  })

  it('heads anchor blocks in the rail with the group each names', async () => {
    const blocks: [string, string][] = [
      ['system', 'Platform'],
      ['user', 'Access'],
      ['role', 'Access'],
    ]
    const Anchors = defineComponent({
      setup() {
        return () =>
          h(CEditorSections, null, () =>
            blocks.map(([id, group]) =>
              h(CEditorSectionAnchor, { key: id, id, title: id, group, icon: `pi pi-${id}` }),
            ),
          )
      },
    })
    const w = mount(Anchors, { attachTo: document.body })
    await nextTick()
    await nextTick()
    expect(w.findAll('[data-editor-sections-group]').map(g => g.text())).toEqual([
      'Platform',
      'Access',
    ])
    expect(w.find('[data-editor-sections-item="role"] i').classes()).toContain('pi-role')
  })

  it('tells an anchor block whether it is current', async () => {
    const Anchors = defineComponent({
      setup() {
        return () =>
          h('div', { style: 'overflow-y: auto', 'data-test-id': 'scroller' }, [
            h(CEditorSections, null, () =>
              ['system', 'user'].map(t =>
                h(
                  CEditorSectionAnchor,
                  { key: t, id: t, title: t },
                  {
                    default: ({ current }: { current: boolean }) =>
                      h('span', { 'data-on': current || undefined }, t),
                  },
                ),
              ),
            ),
          ])
      },
    })
    const w = mount(Anchors, { attachTo: document.body })
    await nextTick()
    await nextTick()
    layout(w, { system: -400, user: 40 })
    await scroll(w)
    expect(w.findAll('[data-on]').map(s => s.text())).toEqual(['user'])
  })

  it('heads the cards with a sticky toolbar, level with the rail', async () => {
    const WithToolbar = defineComponent({
      setup() {
        return () =>
          h(CEditorSections, null, {
            toolbar: () => h('button', { 'data-test-id': 'save' }, 'Save'),
            default: () =>
              ['info', 'roles', 'avatar'].map(t =>
                h(CEditorSection, { key: t, id: t, title: t }, () => t),
              ),
          })
      },
    })
    const w = mount(WithToolbar, { attachTo: document.body })
    await nextTick()
    await nextTick()

    const toolbar = w.find('[data-editor-sections-toolbar]')
    const scroller = w.find('[data-editor-sections-scroller]')
    const content = w.find('[data-editor-sections-content]')
    expect(toolbar.find('[data-test-id="save"]').exists()).toBe(true)
    expect(content.element.firstElementChild).toBe(toolbar.element)
    expect(toolbar.classes()).toEqual(expect.arrayContaining(['sticky', 'top-0', 'body-bg']))
    expect(rail(w).classes()).toEqual(expect.arrayContaining(['sticky', 'top-0']))
    expect(scroller.findAll('[data-editor-section]')).toHaveLength(3)
    expect(items(w)).toEqual(['info', 'roles', 'avatar'])
  })

  it('lands and marks cards below the toolbar, however tall it grows', async () => {
    const observed: ResizeObserverCallback[] = []
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(cb: ResizeObserverCallback) {
          observed.push(cb)
        }
        observe() {}
        disconnect() {}
      },
    )
    const WithToolbar = defineComponent({
      setup() {
        return () =>
          h('div', { style: 'overflow-y: auto', 'data-test-id': 'scroller' }, [
            h(CEditorSections, null, {
              toolbar: () => h('button', 'Save'),
              default: () =>
                ['info', 'roles', 'avatar'].map(t =>
                  h(CEditorSection, { key: t, id: t, title: t }, () => t),
                ),
            }),
          ])
      },
    })
    const w = mount(WithToolbar, { attachTo: document.body })
    await nextTick()
    await nextTick()

    const toolbar = w.find('[data-editor-sections-toolbar]').element as HTMLElement
    Object.defineProperty(toolbar, 'offsetHeight', { configurable: true, value: 108 })
    observed.forEach(cb => cb([], {} as ResizeObserver))
    const root = w.find('[data-editor-sections]').element as HTMLElement
    expect(root.style.getPropertyValue('--editor-sections-toolbar')).toBe('108px')

    // roles' header sits under the 108px toolbar: avatar, below it, is current.
    layout(w, { info: -400, roles: 40, avatar: 300 })
    await scroll(w)
    expect(current(w)).toBe('avatar')
    vi.unstubAllGlobals()
  })

  it('renders no toolbar or scroller of its own without a toolbar', async () => {
    const w = await mountStack(['info', 'roles', 'avatar'])
    expect(w.find('[data-editor-sections-toolbar]').exists()).toBe(false)
    expect(w.find('[data-editor-sections-scroller]').exists()).toBe(false)
  })

  it('fills its parent and scrolls rail and cards together with fill and no toolbar', async () => {
    const Filled = defineComponent({
      setup() {
        return () =>
          h(CEditorSections, { fill: true }, () =>
            ['info', 'roles'].map(t => h(CEditorSection, { key: t, id: t, title: t }, () => t)),
          )
      },
    })
    const w = mount(Filled, { attachTo: document.body })
    await nextTick()
    await nextTick()

    expect(w.find('[data-editor-sections]').classes()).toContain('h-full')
    expect(w.find('[data-editor-sections-toolbar]').exists()).toBe(false)
    expect(w.find('[data-editor-sections-scroller]').findAll('[data-editor-section]')).toHaveLength(
      2,
    )
    const scroller = w.find('[data-editor-sections-scroller]')
    expect(scroller.find('[data-editor-sections-rail]').exists()).toBe(true)
    expect(rail(w).classes()).toEqual(expect.arrayContaining(['sticky', 'top-0']))
  })
})

describe('CEditorSections views', () => {
  // A stack with one section and a rail view, its open view kept in the harness.
  const Viewed = defineComponent({
    props: {
      titles: { type: Array as () => string[], default: () => ['info'] },
      bare: { type: Boolean, default: false },
    },
    setup(props) {
      const view = ref<string | null>(null)
      return () =>
        h('div', { style: 'overflow-y: auto', 'data-test-id': 'scroller' }, [
          h(
            CEditorSections,
            {
              views: [
                {
                  id: 'inbox',
                  title: 'Inbox',
                  icon: 'pi pi-inbox',
                  description: 'Messages waiting for a reply.',
                  flush: true,
                  bare: props.bare,
                },
              ],
              aside: 390,
              view: view.value,
              'onUpdate:view': (v: string | null) => (view.value = v),
            },
            {
              default: () =>
                props.titles.map(t => h(CEditorSection, { key: t, id: t, title: t }, () => t)),
              'view-inbox': () => h('div', { 'data-test-id': 'inbox' }, 'messages'),
              toolbar: () => h('div', 'actions'),
            },
          ),
        ])
    },
  })

  const mountViewed = async (props: { bare?: boolean } = {}) => {
    const w = mount(Viewed, { props, attachTo: document.body })
    await nextTick()
    await nextTick()
    return w
  }

  const viewItem = (w: ReturnType<typeof mount>) => w.find('[data-editor-sections-view="inbox"]')
  const cards = (w: ReturnType<typeof mount>) =>
    w.find('[data-editor-sections-cards]').element as HTMLElement

  it('shows the rail with its groups for a single section once there are views', async () => {
    const w = await mountViewed()
    expect(rail(w).exists()).toBe(true)
    expect(items(w)).toEqual(['info'])
    expect(w.findAll('[data-editor-sections-group]')).toHaveLength(2)
    expect(w.find('[data-editor-sections-balance]').exists()).toBe(false)
    const root = w.find('[data-editor-sections]').element as HTMLElement
    expect(root.style.getPropertyValue('--editor-sections-aside')).toBe('390px')
  })

  it('heads each run of sections with its group, then Operate', async () => {
    const Grouped = defineComponent({
      setup() {
        const sections = [
          ['a', 'Build'],
          ['b', 'Build'],
          ['c', 'Run'],
        ]
        return () =>
          h('div', { style: 'overflow-y: auto' }, [
            h(
              CEditorSections,
              { views: [{ id: 'inbox', title: 'Inbox' }] },
              {
                default: () =>
                  sections.map(([id, group]) =>
                    h(CEditorSection, { key: id, id, title: id, group }, () => id),
                  ),
              },
            ),
          ])
      },
    })
    const w = mount(Grouped, { attachTo: document.body })
    await nextTick()
    await nextTick()
    const groups = w.findAll('[data-editor-sections-group]')
    expect(groups.map(g => g.text())).toEqual(['Build', 'Run', 'general.editor.operate'])
    expect(groups[0].classes()).not.toContain('c-editor-sections__group--ruled')
    expect(groups[1].classes()).toContain('c-editor-sections__group--ruled')
    // Each heading sits right before the first section of its run.
    expect(groups[1].element.nextElementSibling?.getAttribute('data-editor-sections-item')).toBe(
      'c',
    )
  })

  it("fills a view's resting tile in the primary colour while its row is hovered", async () => {
    const w = await mountViewed()
    const lift = ['group-hover:bg-primary', 'group-hover:text-primary-contrast']
    expect(viewItem(w).classes()).toContain('group')
    expect(viewItem(w).find('span').classes()).toEqual(expect.arrayContaining(lift))

    await viewItem(w).trigger('click')
    await nextTick()
    const tile = viewItem(w).find('span').classes()
    expect(tile).toContain('bg-primary')
    expect(tile).not.toContain('group-hover:bg-primary')
  })

  it('swaps the cards for the view picked in the rail and marks it', async () => {
    const w = await mountViewed()
    expect(w.find('[data-test-id="inbox"]').exists()).toBe(false)

    await viewItem(w).trigger('click')
    await nextTick()

    expect(w.find('[data-test-id="inbox"]').text()).toBe('messages')
    expect(cards(w).style.display).toBe('none')
    expect(viewItem(w).attributes('aria-current')).toBe('page')
    const toolbar = w.find('[data-editor-sections-toolbar]').element as HTMLElement
    expect(toolbar.style.display).toBe('none')
    expect(w.find('[data-editor-sections-item][aria-current]').exists()).toBe(false)
  })

  it('heads the open view the way a section in view is headed', async () => {
    const w = await mountViewed()
    await viewItem(w).trigger('click')
    await nextTick()

    const panel = w.find('[data-editor-sections-view-panel="inbox"]')
    expect(panel.find('[data-section-part="title"]').text()).toBe('Inbox')
    expect(panel.find('[data-section-part="title"]').attributes('data-current')).toBe('true')
    expect(panel.find('[data-section-part="icon"] i').classes()).toContain('pi-inbox')
    expect(panel.find('[data-section-part="description"]').text()).toBe(
      'Messages waiting for a reply.',
    )
    expect(panel.find('[data-section-part="body"]').classes()).not.toContain('p-4')
    expect(panel.find('[data-section-part="body"] [data-test-id="inbox"]').exists()).toBe(true)
  })

  it('leaves a bare view to draw its own cards', async () => {
    const w = await mountViewed({ bare: true })
    await viewItem(w).trigger('click')
    await nextTick()

    const panel = w.find('[data-editor-sections-view-panel="inbox"]')
    expect(panel.find('[data-test-id="inbox"]').text()).toBe('messages')
    expect(panel.find('[data-section-part="title"]').exists()).toBe(false)
    expect(panel.find('[data-section-part="body"]').exists()).toBe(false)
  })

  it('closes the view when a section is picked in the rail', async () => {
    const w = await mountViewed()
    const scrollIntoView = vi.fn()
    w.find('[data-editor-section="info"]').element.scrollIntoView = scrollIntoView

    await viewItem(w).trigger('click')
    await nextTick()
    await w.find('[data-editor-sections-item="info"]').trigger('click')
    await nextTick()
    await nextTick()

    expect(w.find('[data-test-id="inbox"]').exists()).toBe(false)
    expect(cards(w).style.display).toBe('')
    expect(viewItem(w).attributes('aria-current')).toBeUndefined()
    expect(scrollIntoView).toHaveBeenCalled()
    expect(current(w)).toBe('info')
  })

  it('measures the rail, so a narrow stack pins the toolbar under it', async () => {
    const observed: ResizeObserverCallback[] = []
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(cb: ResizeObserverCallback) {
          observed.push(cb)
        }
        observe() {}
        disconnect() {}
      },
    )
    const w = await mountViewed()
    Object.defineProperty(rail(w).element, 'offsetHeight', { configurable: true, value: 57 })
    observed.forEach(cb => cb([], {} as ResizeObserver))
    const root = w.find('[data-editor-sections]').element as HTMLElement
    expect(root.style.getPropertyValue('--editor-sections-rail')).toBe('57px')
    vi.unstubAllGlobals()
  })

  // A one-line strip 300px wide holding 1000px of entries, the picked one at
  // the given offset from the strip's left edge.
  const strip = (w: ReturnType<typeof mount>, id: string, left: number, scrollWidth = 1000) => {
    const el = rail(w).element as HTMLElement
    let scrollLeft = 0
    Object.defineProperty(el, 'scrollWidth', { configurable: true, value: scrollWidth })
    Object.defineProperty(el, 'clientWidth', { configurable: true, value: 300 })
    Object.defineProperty(el, 'scrollLeft', {
      configurable: true,
      get: () => scrollLeft,
      set: v => {
        scrollLeft = v
      },
    })
    el.getBoundingClientRect = () => ({ ...rect(0, 57), left: 0, right: 300, width: 300 })
    const item = w.find(`[data-editor-sections-item="${id}"]`).element as HTMLElement
    item.getBoundingClientRect = () => ({
      ...rect(0, 40),
      left: left - scrollLeft,
      right: left - scrollLeft + 100,
      width: 100,
    })
    w.find(`[data-editor-section="${id}"]`).element.scrollIntoView = vi.fn()
    return () => scrollLeft
  }

  it('scrolls a one-line rail sideways to show the current entry', async () => {
    const w = mount(Viewed, {
      props: { titles: ['info', 'roles', 'avatar'] },
      attachTo: document.body,
    })
    await nextTick()
    await nextTick()
    const scrolled = strip(w, 'avatar', 400)

    await w.find('[data-editor-sections-item="avatar"]').trigger('click')
    await nextTick()
    await nextTick()

    // the entry's right edge, 500px, lands 8px inside the strip's 300px
    expect(scrolled()).toBe(208)
  })

  it('leaves a rail that fits where it is', async () => {
    const w = mount(Viewed, {
      props: { titles: ['info', 'roles', 'avatar'] },
      attachTo: document.body,
    })
    await nextTick()
    await nextTick()
    const scrolled = strip(w, 'avatar', 400, 300)

    await w.find('[data-editor-sections-item="avatar"]').trigger('click')
    await nextTick()
    await nextTick()

    expect(scrolled()).toBe(0)
  })
})
