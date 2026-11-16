import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CPanel from './CPanel.vue'

describe('CPanel', () => {
  it('heads its body with the title and description, labelled by the title', () => {
    const w = mount(CPanel, {
      props: { title: 'Policy content', description: 'What it says' },
      slots: { default: '<p>body</p>', actions: '<button>Upload</button>' },
    })
    const title = w.find('[data-section-part="title"]')
    expect(title.text()).toBe('Policy content')
    expect(w.attributes('aria-labelledby')).toBe(title.attributes('id'))
    expect(w.find('[data-section-part="description"]').text()).toBe('What it says')
    expect(w.find('[data-section-part="header"] button').text()).toBe('Upload')
    expect(w.find('[data-section-part="body"]').classes()).toContain('p-4')
  })

  it('drops its actions under a title left less than 12rem, still on the right', () => {
    const w = mount(CPanel, {
      props: { title: 'T' },
      slots: { actions: '<span>Below the recommended baseline</span>' },
    })
    expect(w.find('[data-section-part="header"]').classes()).toContain('flex-wrap')
    expect(w.find('[data-section-part="title"]').element.parentElement!.className).toMatch(
      /\bflex-1\b.*\bbasis-48\b/,
    )
    expect(w.find('[data-section-part="actions"]').classes()).toContain('ms-auto')
  })

  it('is just the card without a title', () => {
    const w = mount(CPanel, { slots: { default: '<p>fields</p>' } })
    expect(w.find('header').exists()).toBe(false)
    expect(w.attributes('aria-labelledby')).toBeUndefined()
    expect(w.find('[data-section-part="body"]').text()).toBe('fields')
  })

  it('runs a flush body edge to edge, rounded where the header is not', () => {
    const bare = mount(CPanel, { props: { flush: true }, slots: { default: '<table />' } })
    const body = bare.find('[data-section-part="body"]')
    expect(body.classes()).not.toContain('p-4')
    expect(body.classes()).toContain('rounded-xl')
    const titled = mount(CPanel, { props: { flush: true, title: 'T' } })
    expect(titled.find('[data-section-part="body"]').classes()).toContain('rounded-b-xl')
  })

  it('marks its icon and title current, and keeps a given heading id', () => {
    const w = mount(CPanel, {
      props: { title: 'T', icon: 'pi pi-user', current: true, headingId: 'sec-a-title' },
    })
    expect(w.find('[data-section-part="icon"]').classes()).toContain('bg-primary')
    expect(w.find('[data-section-part="title"]').classes()).toContain('text-primary')
    expect(w.attributes('aria-labelledby')).toBe('sec-a-title')
  })

  it('tints the icon tile in its hue unless current', () => {
    const tinted = mount(CPanel, { props: { title: 'T', icon: 'pi pi-user', hue: 'violet' } })
    expect(tinted.find('[data-section-part="icon"]').attributes('data-icon-tile')).toBeDefined()
    const current = mount(CPanel, {
      props: { title: 'T', icon: 'pi pi-user', hue: 'violet', current: true },
    })
    expect(current.find('[data-section-part="icon"]').classes()).toContain('bg-primary')
  })

  it('fills its container as a column when asked', () => {
    const w = mount(CPanel, { props: { flush: true, fill: true }, slots: { default: '<table />' } })
    expect(w.classes()).toEqual(expect.arrayContaining(['flex', 'flex-col', 'min-h-0']))
    expect(w.find('[data-section-part="body"]').classes()).toEqual(
      expect.arrayContaining(['flex-1', 'min-h-0', 'flex-col']),
    )
  })
})
