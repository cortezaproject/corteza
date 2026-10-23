import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CResourceListHeading from './CResourceListHeading.vue'

const tileOf = (props: Record<string, string>) =>
  mount(CResourceListHeading, { props: { title: 'List', ...props } }).find(
    '[data-list-part="icon"]',
  )

describe('CResourceListHeading', () => {
  it("fills a resource's tile with its kind's hue, with its kind's icon", () => {
    const t = tileOf({ resource: 'corteza::automation:workflow' })
    expect(t.classes()).toEqual(expect.arrayContaining(['bg-teal-600', 'text-white']))
    expect(t.find('i').classes()).toContain('pi-sitemap')
  })

  it('puts a bare icon on a neutral tile, and shows none without one', () => {
    const t = tileOf({ icon: 'pi pi-envelope' })
    expect(t.classes()).toEqual(expect.arrayContaining(['bg-emphasis', 'text-muted-color']))
    expect(tileOf({}).exists()).toBe(false)
    expect(tileOf({ resource: 'compose:widget' }).exists()).toBe(false)
  })
})
