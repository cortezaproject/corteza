import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import TopbarTile from './TopbarTile.vue'

describe('TopbarTile', () => {
  it('draws the icon on a solid tile in its hue', () => {
    const w = mount(TopbarTile, { props: { icon: 'pi pi-bell', hue: 'teal' } })
    const tile = w.find('[data-topbar-part="tile"]')
    expect(tile.classes()).toContain('bg-teal-600')
    expect(tile.find('i').classes()).toContain('pi-bell')
  })

  it('draws an image in place of the icon', () => {
    const w = mount(TopbarTile, { props: { image: 'https://x.test/a.png', hue: 'blue' } })
    expect(w.find('[data-topbar-part="tile"] img').attributes('src')).toBe('https://x.test/a.png')
  })

  it('draws the first letter of the name without an icon or an image', () => {
    const w = mount(TopbarTile, { props: { hue: 'orange', label: 'nightly sync' } })
    expect(w.find('[data-topbar-part="tile"]').classes()).toContain('bg-orange-500')
    expect(w.find('[data-topbar-part="letter"]').text()).toBe('N')
  })

  it('draws no letter over an icon', () => {
    const w = mount(TopbarTile, { props: { icon: 'pi pi-bell', label: 'Bell' } })
    expect(w.find('[data-topbar-part="letter"]').exists()).toBe(false)
  })

  it('draws nothing without an icon, an image or a name', () => {
    expect(
      mount(TopbarTile, { props: { hue: 'blue' } })
        .find('[data-topbar-part="tile"]')
        .exists(),
    ).toBe(false)
  })
})
