import { describe, it, expect } from 'vitest'
import { h } from 'vue'
import { mount } from '@vue/test-utils'
import CCard from './CCard.vue'

const part = (w: ReturnType<typeof mount>, name: string) => w.find(`[data-card-part="${name}"]`)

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

  it('lets the footer slot replace the whole footer line', () => {
    const w = mount(CCard, {
      props: { meta: 'not shown', clickable: true },
      slots: { footer: () => h('div', { 'data-test-id': 'holders' }, 'Kai Tan') },
    })
    expect(part(w, 'footer').text()).toBe('Kai Tan')
    expect(part(w, 'chevron').exists()).toBe(false)
  })

  it('clamps the title and the body as asked', () => {
    const one = mount(CCard, { props: { title: 't' }, slots: { default: () => 'b' } })
    expect(part(one, 'title').classes()).toContain('truncate')
    expect(part(one, 'body').classes()).toContain('line-clamp-3')

    const two = mount(CCard, {
      props: { title: 't', titleLines: 2, lines: 5 },
      slots: { default: () => 'b' },
    })
    expect(part(two, 'title').classes()).toContain('line-clamp-2')
    expect(part(two, 'body').classes()).toContain('line-clamp-5')

    const whole = mount(CCard, { props: { lines: 0 }, slots: { default: () => 'b' } })
    expect(
      part(whole, 'body')
        .classes()
        .some(c => c.startsWith('line-clamp')),
    ).toBe(false)
  })

  it('tints the tile with the named hue, solid or soft', () => {
    const solid = mount(CCard, { props: { icon: 'pi pi-database', hue: 'indigo' } })
    expect(part(solid, 'tile').classes()).toEqual(
      expect.arrayContaining(['bg-indigo-600', 'text-white']),
    )

    const soft = mount(CCard, { props: { icon: 'pi pi-lock', hue: 'teal', tile: 'soft' } })
    expect(part(soft, 'tile').classes()).toEqual(
      expect.arrayContaining(['bg-teal-50', 'text-teal-600']),
    )

    const unknown = mount(CCard, { props: { icon: 'pi pi-lock', hue: 'chartreuse' } })
    expect(part(unknown, 'tile').classes()).toContain('bg-gray-500')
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

    it('is a focusable div with the button role, and the actions replace the chevron', () => {
      const w = mountWithActions()
      expect(w.element.tagName).toBe('DIV')
      expect(w.attributes('role')).toBe('button')
      expect(w.attributes('tabindex')).toBe('0')
      expect(part(w, 'actions').find('[data-test-id="edit"]').exists()).toBe(true)
      expect(part(w, 'chevron').exists()).toBe(false)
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

  it('marks the active card', () => {
    const w = mount(CCard, { props: { title: 't', active: true } })
    expect(w.attributes('aria-current')).toBe('true')
    expect(w.classes()).toContain('border-primary')
    const idle = mount(CCard, { props: { title: 't' } })
    expect(idle.attributes('aria-current')).toBeUndefined()
    expect(idle.classes()).toContain('border-surface')
  })
})
