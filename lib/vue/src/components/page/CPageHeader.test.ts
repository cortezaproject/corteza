import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CPageHeader from './CPageHeader.vue'
import { PAGE_HUE } from '../../composables/usePageHue'
import { HUES } from '../../utils/hues'

const tileOf = (props: Record<string, string | boolean>) =>
  mount(CPageHeader, { props: { title: 'List', ...props } }).find('[data-page-part="icon"]')

describe('CPageHeader', () => {
  it('heads the screen with the title and description, the tile beside them', () => {
    const w = mount(CPageHeader, {
      props: {
        title: 'Users',
        description: 'Every account that can sign in.',
        icon: 'pi pi-users',
      },
      slots: { actions: '<button>New</button>' },
    })
    const head = w.find('[data-page-part="head"]')
    expect(head.classes()).toContain('items-start')
    expect(w.find('[data-page-part="title"]').text()).toBe('Users')
    const text = w.find('[data-page-part="title"]').element.parentElement!.classList
    // Centred on the tile's 40px, never on a row the wrapped actions make taller
    expect([...text]).toEqual(expect.arrayContaining(['min-h-10', 'justify-center']))
    expect(text).not.toContain('self-center')
    expect(w.find('[data-page-part="description"]').text()).toBe('Every account that can sign in.')
    expect(w.find('[data-page-part="actions"] button').text()).toBe('New')
  })

  it("draws a resource's kind glyph in its kind's hue, a bare icon neutral, or none", () => {
    const t = tileOf({ resource: 'corteza::automation:workflow' })
    expect(t.classes()).toContain(HUES.orange.solid.split(' ')[0])
    expect(t.find('i').classes()).toContain('pi-sitemap')
    expect(tileOf({ icon: 'pi pi-envelope' }).classes()).toContain('bg-emphasis')
    expect(tileOf({}).exists()).toBe(false)
    expect(tileOf({ resource: 'compose:widget' }).exists()).toBe(false)
  })

  it('draws the glyph alone when bare, whatever hue the kind has', () => {
    const t = tileOf({ icon: 'pi pi-building', resource: 'compose:module', bare: true })
    expect(t.find('i').classes()).toContain('pi-building')
    expect(t.classes()).toContain('text-color')
    expect(t.classes().some(c => /^bg-\w+-\d+$/.test(c))).toBe(false)
  })

  it('tints the tile in its hue', () => {
    expect(tileOf({ icon: 'pi pi-file', hue: 'blue' }).attributes('data-icon-tile')).toBeDefined()
  })

  it("fills a tile with no kind in the screen's hue; its own hue and its kind's win", () => {
    const withScreenHue = (props: Record<string, string>) =>
      mount(CPageHeader, {
        props: { title: 'Overview', icon: 'pi pi-chart-pie', ...props },
        global: { provide: { [PAGE_HUE as symbol]: 'fuchsia' } },
      }).find('[data-page-part="icon"]')
    expect(withScreenHue({}).classes()).toContain(HUES.fuchsia.solid.split(' ')[0])
    expect(withScreenHue({ hue: 'teal' }).classes()).toContain(HUES.teal.solid.split(' ')[0])
    expect(withScreenHue({ resource: 'compose:module' }).classes()).toContain(
      HUES.indigo.solid.split(' ')[0],
    )
  })

  it('pads its head as a section card does, 16px across and 12px down', () => {
    const head = mount(CPageHeader, { props: { title: 'T' } }).find('[data-page-part="head"]')
    expect(head.classes()).toEqual(expect.arrayContaining(['px-4', 'py-3']))
    expect(head.classes().some(c => c.startsWith('lg:p'))).toBe(false)
  })

  it('stacks the toolbar under the head, and holds it alone without a title', () => {
    const titled = mount(CPageHeader, { props: { title: 'T' }, slots: { toolbar: '<input />' } })
    expect(titled.find('[data-page-part="head"]').classes()).not.toContain('border-b')
    expect(titled.find('[data-page-part="toolbar"] input').exists()).toBe(true)
    const bare = mount(CPageHeader, { slots: { toolbar: '<input />' } })
    expect(bare.find('[data-page-part="head"]').exists()).toBe(false)
    expect(bare.find('[data-page-part="toolbar"] input').exists()).toBe(true)
  })

  it('puts a back arrow before the tile only when given a label, and emits back', async () => {
    const tooltip = {}
    expect(
      mount(CPageHeader, { props: { title: 'T' }, global: { directives: { tooltip } } })
        .find('[data-page-part="back"]')
        .exists(),
    ).toBe(false)
    const w = mount(CPageHeader, {
      props: { title: 'Customer', icon: 'pi pi-box', back: 'All modules', backTestId: 'dl-back' },
      global: { directives: { tooltip } },
    })
    const back = w.get('[data-page-part="back"]')
    expect(back.attributes('aria-label')).toBe('All modules')
    expect(back.attributes('data-test-id')).toBe('dl-back')
    expect(back.element.nextElementSibling?.getAttribute('data-page-part')).toBe('icon')
    await back.trigger('click')
    expect(w.emitted('back')).toHaveLength(1)
  })
})
