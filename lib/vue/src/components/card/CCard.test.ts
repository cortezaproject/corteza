import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CCard from './CCard.vue'

const HEADER = ['tile', 'title', 'subtitle']
const part = (w: ReturnType<typeof mount>, name: string) =>
  w.find(HEADER.includes(name) ? `[data-entity-part="${name}"]` : `[data-card-part="${name}"]`)

describe('CCard', () => {
  it('renders the fixed parts from props', () => {
    const w = mount(CCard, {
      props: {
        title: 'Privacy policy',
        subtitle: 'Data · Rev 0.2',
        icon: 'pi pi-file',
        meta: 'Updated today',
      },
    })
    expect(part(w, 'title').text()).toBe('Privacy policy')
    expect(part(w, 'subtitle').text()).toBe('Data · Rev 0.2')
    expect(part(w, 'tile').find('i').classes()).toEqual(['pi', 'pi-file'])
    expect(part(w, 'footer').text()).toBe('Updated today')
  })

  it('leaves out the parts it is given nothing for', () => {
    const w = mount(CCard, { props: { title: 'Bare' } })
    for (const name of ['tile', 'subtitle', 'body', 'chips', 'footer', 'chevron']) {
      expect(part(w, name).exists(), name).toBe(false)
    }
  })

  it('places each slot in its part', () => {
    const w = mount(CCard, {
      props: { title: 'ignored when the slot is given' },
      slots: {
        icon: () => h('b', { 'data-test-id': 'custom-icon' }),
        title: () => h('span', { 'data-test-id': 'name' }, 'Slot title'),
        subtitle: () => 'Slot subtitle',
        aside: () => h('span', { 'data-test-id': 'aside' }, '3 fields'),
        default: () => 'Body excerpt',
        chips: () => h('span', { 'data-test-id': 'chip' }, 'chip'),
        meta: () => 'Slot meta',
        'footer-end': () => h('span', { 'data-test-id': 'end' }, 'Active'),
      },
    })
    expect(part(w, 'tile').find('[data-test-id="custom-icon"]').exists()).toBe(true)
    expect(part(w, 'title').text()).toBe('Slot title')
    expect(part(w, 'subtitle').text()).toBe('Slot subtitle')
    expect(w.find('[data-test-id="aside"]').text()).toBe('3 fields')
    expect(part(w, 'body').text()).toBe('Body excerpt')
    expect(part(w, 'chips').find('[data-test-id="chip"]').exists()).toBe(true)
    expect(part(w, 'footer').text()).toBe('Slot metaActive')
  })

  // Every clickable card says so the same way, whatever its footer holds.
  it('lets the footer slot replace the footer line, still ending in the chevron', () => {
    const w = mount(CCard, {
      props: { meta: 'not shown', clickable: true },
      slots: { footer: () => h('div', { 'data-test-id': 'holders' }, 'Kai Tan') },
    })
    expect(part(w, 'footer').text()).toBe('Kai Tan')
    expect(part(w, 'footer').element.lastElementChild?.getAttribute('data-card-part')).toBe(
      'chevron',
    )
  })

  it('wraps the title, body and meta rather than cutting them', () => {
    const w = mount(CCard, {
      props: { title: 't', meta: 'm' },
      slots: { default: () => 'b' },
    })
    for (const name of ['title', 'body']) {
      const classes = part(w, name).classes()
      // A text role carries whitespace-normal and break-words.
      const roles = ['text-item-title', 'text-body', 'text-description', 'text-caption']
      expect(classes.some(c => c === 'break-words' || roles.includes(c))).toBe(true)
      expect(classes.some(c => c === 'truncate' || c.startsWith('line-clamp'))).toBe(false)
    }
    expect(w.html()).not.toContain('truncate')
  })

  it('tints the tile with the named hue, soft unless asked for solid', () => {
    const soft = mount(CCard, { props: { icon: 'pi pi-lock', hue: 'teal' } })
    expect(part(soft, 'tile').classes()).toEqual(
      expect.arrayContaining(['bg-teal-100', 'text-teal-700']),
    )
    expect(part(soft, 'tile').classes()).not.toContain('bg-teal-600')

    const solid = mount(CCard, { props: { icon: 'pi pi-database', hue: 'indigo', tile: 'solid' } })
    expect(part(solid, 'tile').classes()).toEqual(
      expect.arrayContaining(['bg-indigo-600', 'text-white']),
    )

    const unknown = mount(CCard, { props: { icon: 'pi pi-lock', hue: 'chartreuse' } })
    expect(part(unknown, 'tile').classes()).toContain('bg-gray-200')
  })

  // A list's cards rest in the tint, as the menu's idle rows do; hovering
  // one that opens fills its tile, and the active one is filled.
  it('fills the tile of a clickable card on hover, and of the active card', () => {
    const idle = mount(CCard, { props: { icon: 'pi pi-bolt', hue: 'red' } })
    expect(idle.classes()).not.toContain('group')
    expect(part(idle, 'tile').classes()).not.toContain('group-hover:bg-red-500')

    const open = mount(CCard, { props: { icon: 'pi pi-bolt', hue: 'red', clickable: true } })
    expect(open.classes()).toContain('group')
    expect(part(open, 'tile').classes()).toEqual(
      expect.arrayContaining([
        'bg-red-100',
        'group-hover:bg-red-500',
        'group-hover:text-white',
        'transition-colors',
      ]),
    )

    const active = mount(CCard, {
      props: { icon: 'pi pi-bolt', hue: 'red', clickable: true, active: true },
    })
    expect(part(active, 'tile').classes()).toEqual(
      expect.arrayContaining(['bg-red-500', 'text-white']),
    )
    expect(part(active, 'tile').classes()).not.toContain('bg-red-100')
  })

  it('passes attributes such as data-test-id to the root', () => {
    const w = mount(CCard, { props: { title: 't' }, attrs: { 'data-test-id': 'policy-card-7' } })
    expect(w.attributes('data-test-id')).toBe('policy-card-7')
  })

  describe('not clickable', () => {
    it('is an article with no button semantics, chevron or click', async () => {
      const w = mount(CCard, { props: { title: 't', meta: 'm' } })
      expect(w.element.tagName).toBe('ARTICLE')
      expect(w.attributes('role')).toBeUndefined()
      expect(w.attributes('tabindex')).toBeUndefined()
      expect(part(w, 'chevron').exists()).toBe(false)
      await w.trigger('click')
      await w.trigger('keydown', { key: 'Enter' })
      expect(w.emitted('click')).toBeUndefined()
    })
  })

  describe('clickable', () => {
    it('is a native button with a chevron in its footer', async () => {
      const w = mount(CCard, { props: { title: 't', clickable: true } })
      expect(w.element.tagName).toBe('BUTTON')
      // a plain element, not the globally registered PrimeVue Button
      expect(w.attributes('data-pc-name')).toBeUndefined()
      expect(w.attributes('type')).toBe('button')
      expect(w.attributes('role')).toBeUndefined()
      expect(part(w, 'chevron').exists()).toBe(true)
      await w.trigger('click')
      expect(w.emitted('click')).toHaveLength(1)
    })

    it('leaves Enter and Space to the browser, so a key press opens it once', async () => {
      const w = mount(CCard, { props: { title: 't', clickable: true } })
      await w.trigger('keydown', { key: 'Enter' })
      await w.trigger('keydown', { key: ' ' })
      expect(w.emitted('click')).toBeUndefined()
    })
  })

  describe('clickable with actions', () => {
    const mountWithActions = () =>
      mount(CCard, {
        props: { title: 't', meta: 'm', clickable: true },
        slots: {
          actions: () => h('button', { type: 'button', 'data-test-id': 'edit' }, 'Edit'),
        },
        attachTo: document.body,
      })

    it('is a focusable div with the button role, ending its footer with the chevron after the actions', () => {
      const w = mountWithActions()
      expect(w.element.tagName).toBe('DIV')
      expect(w.attributes('role')).toBe('button')
      expect(w.attributes('tabindex')).toBe('0')
      expect(part(w, 'actions').find('[data-test-id="edit"]').exists()).toBe(true)
      const footer = part(w, 'footer').element
      expect(footer.lastElementChild?.getAttribute('data-card-part')).toBe('chevron')
      w.unmount()
    })

    it('opens on a click, on Enter and on Space, and Space does not scroll the page', async () => {
      const w = mountWithActions()
      await w.trigger('click')
      const enter = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true })
      const space = new KeyboardEvent('keydown', { key: ' ', bubbles: true, cancelable: true })
      w.element.dispatchEvent(enter)
      w.element.dispatchEvent(space)
      expect(w.emitted('click')).toHaveLength(3)
      expect(space.defaultPrevented).toBe(true)
      w.unmount()
    })

    it('ignores other keys', async () => {
      const w = mountWithActions()
      await w.trigger('keydown', { key: 'a' })
      await w.trigger('keydown', { key: 'Tab' })
      expect(w.emitted('click')).toBeUndefined()
      w.unmount()
    })

    it('keeps clicks and keys on an action from opening the card', async () => {
      const w = mountWithActions()
      const edit = w.find('[data-test-id="edit"]')
      await edit.trigger('click')
      await edit.trigger('keydown', { key: 'Enter' })
      expect(w.emitted('click')).toBeUndefined()
      w.unmount()
    })
  })

  it('puts a row of buttons above the footer as a div card whose button clicks stay its own', async () => {
    const w = mount(CCard, {
      props: { title: 'Sales', clickable: true },
      slots: { buttons: () => h('button', { 'data-test-id': 'more' }, '⋮') },
      attachTo: document.body,
    })
    expect(w.element.tagName).toBe('DIV')
    expect(w.attributes('role')).toBe('button')
    const more = part(w, 'buttons').find('[data-test-id="more"]')
    await more.trigger('click')
    await more.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('click')).toBeUndefined()
    await w.trigger('click')
    expect(w.emitted('click')).toHaveLength(1)
    w.unmount()
  })

  it('puts a menu at the top right as a div card whose menu clicks stay its own', async () => {
    const w = mount(CCard, {
      props: { title: 'Sales', clickable: true },
      slots: {
        menu: () => h('button', { 'data-test-id': 'menu' }, '⋮'),
      },
      attachTo: document.body,
    })
    expect(w.element.tagName).toBe('DIV')
    expect(w.attributes('role')).toBe('button')
    expect(w.find('[data-card-part="corner"]').exists()).toBe(false)
    expect(part(w, 'menu').classes()).not.toContain('opacity-0')
    const menu = part(w, 'menu').find('[data-test-id="menu"]')
    await menu.trigger('click')
    await menu.trigger('keydown', { key: 'Enter' })
    expect(w.emitted('click')).toBeUndefined()
    await w.trigger('click')
    expect(w.emitted('click')).toHaveLength(1)
    w.unmount()
  })

  it('shares the top right between the status at rest and the menu on hover or focus', async () => {
    const w = mount(CCard, {
      props: { title: 'Sales', clickable: true },
      slots: {
        aside: () => h('span', { 'data-test-id': 'pill' }, 'Draft'),
        menu: () => h('button', { 'data-test-id': 'menu' }, '⋮'),
      },
      attachTo: document.body,
    })
    expect(w.classes()).toContain('group/card')
    const corner = w.find('[data-card-part="corner"]')
    expect(corner.element.parentElement?.lastElementChild).toBe(corner.element)
    const [aside, menuPart] = corner.element.children
    expect(aside.getAttribute('data-card-part')).toBe('aside')
    expect(menuPart.getAttribute('data-card-part')).toBe('menu')
    // One grid cell for both, so the corner is as wide as the wider of them.
    for (const el of [aside, menuPart]) {
      expect(el.classList).toContain('col-start-1')
      expect(el.classList).toContain('row-start-1')
      expect(el.classList).toContain('[@media(hover:none)]:!opacity-100')
    }
    expect(aside.classList).not.toContain('opacity-0')
    for (const state of [
      'group-hover/card',
      'group-focus-within/card',
      'group-has-[[aria-expanded=true]]/card',
    ]) {
      expect(aside.classList).toContain(`${state}:opacity-0`)
      expect(menuPart.classList).toContain(`${state}:opacity-100`)
      // The leaving part goes first, the arriving one waits for it.
      expect(aside.classList).toContain(`${state}:delay-0`)
      expect(menuPart.classList).toContain(`${state}:delay-[110ms]`)
    }
    expect(aside.classList).toContain('delay-[120ms]')
    expect(menuPart.classList).not.toContain('delay-[120ms]')
    expect(menuPart.classList).toContain('opacity-0')
    await part(w, 'menu').find('[data-test-id="menu"]').trigger('click')
    expect(w.emitted('click')).toBeUndefined()
    w.unmount()
  })

  it('marks the active card', () => {
    const w = mount(CCard, { props: { title: 't', active: true } })
    expect(w.attributes('aria-current')).toBe('true')
    expect(w.classes()).toContain('border-primary')
    const idle = mount(CCard, { props: { title: 't' } })
    expect(idle.attributes('aria-current')).toBeUndefined()
    expect(idle.classes()).toContain('border-surface')
  })
  it('draws the item menu from `items`, sharing the corner with the aside', () => {
    const w = mount(CCard, {
      props: {
        title: 'Bulk deletion',
        clickable: true,
        items: [{ key: 'delete', label: 'Delete', danger: true }],
        menuTestId: 'rule-menu-5',
      },
      slots: { aside: () => h('span', 'Active') },
    })
    expect(part(w, 'corner').exists()).toBe(true)
    const button = w.find('[data-card-part="menu"] [data-test-id="rule-menu-5"]')
    expect(button.exists()).toBe(true)
    expect(button.attributes('aria-label')).toBe('Bulk deletion')
    expect(w.element.tagName).toBe('DIV')
  })

  it('draws no menu for an empty `items`', () => {
    const w = mount(CCard, { props: { title: 'Bare', clickable: true, items: [] } })
    expect(part(w, 'menu').exists()).toBe(false)
    expect(w.element.tagName).toBe('BUTTON')
  })
})
