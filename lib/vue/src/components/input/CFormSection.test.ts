import { describe, it, expect } from 'vitest'
import { defineComponent, h, nextTick, ref } from 'vue'
import { mount } from '@vue/test-utils'
import CFormSection from './CFormSection.vue'

const part = (w: ReturnType<typeof mount>, name: string) => w.find(`[data-section-part="${name}"]`)

describe('CFormSection', () => {
  it('names the section by its title and shows the description and actions', () => {
    const w = mount(CFormSection, {
      props: { title: 'Fields', description: 'Columns shown in the list.' },
      slots: { default: 'body', actions: '<button>Select all</button>' },
    })
    const title = part(w, 'title')
    expect(title.element.tagName).toBe('H3')
    expect(title.text()).toBe('Fields')
    expect(w.find('section').attributes('aria-labelledby')).toBe(title.attributes('id'))
    expect(part(w, 'description').text()).toBe('Columns shown in the list.')
    expect(part(w, 'actions').text()).toBe('Select all')
    expect(part(w, 'body').text()).toBe('body')
    expect(part(w, 'toggle').exists()).toBe(false)
  })

  it('renders no header for an untitled inset', () => {
    const w = mount(CFormSection, { props: { inset: true }, slots: { default: 'settings' } })
    expect(part(w, 'header').exists()).toBe(false)
    expect(w.find('section').attributes('aria-labelledby')).toBeUndefined()
    expect(w.find('section').classes()).toContain('c-form-section--inset')
    expect(part(w, 'body').text()).toBe('settings')
  })

  it('folds its body from a native button that reports its state', async () => {
    const w = mount(CFormSection, {
      props: {
        title: 'Paging',
        description: 'How many records one page shows.',
        collapsible: true,
      },
      slots: { default: 'body', summary: '20 per page' },
    })
    const toggle = part(w, 'toggle')
    expect(toggle.element.tagName).toBe('BUTTON')
    expect(toggle.attributes('type')).toBe('button')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect(toggle.attributes('aria-controls')).toBe(part(w, 'body').attributes('id'))
    expect(part(w, 'description').exists()).toBe(true)
    expect(part(w, 'summary').exists()).toBe(false)

    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('false')
    expect((part(w, 'body').element as HTMLElement).style.display).toBe('none')
    expect(part(w, 'summary').text()).toBe('20 per page')
    expect(part(w, 'description').exists()).toBe(false)
    expect(w.emitted('update:collapsed')).toEqual([[true]])

    await toggle.trigger('click')
    expect(toggle.attributes('aria-expanded')).toBe('true')
    expect((part(w, 'body').element as HTMLElement).style.display).toBe('')
  })

  it('follows v-model:collapsed from the parent', async () => {
    const w = mount(CFormSection, {
      props: { title: 'Prefilter', collapsible: true, collapsed: true },
      slots: { default: 'body' },
    })
    expect(part(w, 'toggle').attributes('aria-expanded')).toBe('false')
    await w.setProps({ collapsed: false })
    expect(part(w, 'toggle').attributes('aria-expanded')).toBe('true')
  })

  it('ignores collapsed unless it is collapsible', () => {
    const w = mount(CFormSection, {
      props: { title: 'General', collapsed: true },
      slots: { default: 'body' },
    })
    expect((part(w, 'body').element as HTMLElement).style.display).toBe('')
  })

  it('draws a hairline only on a section that follows another, never on an inset', async () => {
    const showSecond = ref(true)
    const Harness = defineComponent({
      setup: () => () =>
        h('div', [
          h('p', 'intro'),
          h(CFormSection, { title: 'One', 'data-test': 'one' }, () => 'a'),
          showSecond.value
            ? h(CFormSection, { title: 'Two', 'data-test': 'two' }, () => 'b')
            : null,
          h(CFormSection, { inset: true, 'data-test': 'inset' }, () => 'c'),
        ]),
    })
    const w = mount(Harness, { attachTo: document.body })
    await nextTick()
    const border = (sel: string) =>
      getComputedStyle(w.find(`[data-test="${sel}"]`).element).borderTop

    expect(border('one')).not.toContain('solid')
    expect(border('two')).toContain('solid')
    expect(border('inset')).not.toContain('solid')

    showSecond.value = false
    await nextTick()
    expect(border('one')).not.toContain('solid')
  })
})
