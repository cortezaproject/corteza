import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CPageHeader from './CPageHeader.vue'

const tileOf = (props: Record<string, string>) =>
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

  it("draws a resource's kind glyph on a neutral tile, or none without one", () => {
    const t = tileOf({ resource: 'corteza::automation:workflow' })
    expect(t.classes()).toEqual(expect.arrayContaining(['bg-emphasis', 'text-muted-color']))
    expect(t.find('i').classes()).toContain('pi-sitemap')
    expect(tileOf({ icon: 'pi pi-envelope' }).classes()).toContain('bg-emphasis')
    expect(tileOf({}).exists()).toBe(false)
    expect(tileOf({ resource: 'compose:widget' }).exists()).toBe(false)
  })

  it('tints the tile in its hue', () => {
    expect(tileOf({ icon: 'pi pi-file', hue: 'blue' }).attributes('data-icon-tile')).toBeDefined()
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
