import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import TopbarTile from './TopbarTile.vue'
import { readTitleText } from '@/utils/documentTitle'

describe('TopbarTile', () => {
  it('draws the icon on a solid tile in its hue', () => {
    const w = mount(TopbarTile, { props: { icon: 'pi pi-bell', hue: 'teal' } })
    const tile = w.find('[data-topbar-part="tile"]')
    expect(tile.classes()).toContain('bg-teal-600')
    expect(tile.find('i').classes()).toContain('pi-bell')
  })

  it('draws an icon with no hue bare, with no tile behind it', () => {
    const tile = mount(TopbarTile, { props: { icon: 'pi pi-bell' } }).find(
      '[data-topbar-part="tile"]',
    )
    expect(tile.classes().some(c => c.startsWith('bg-'))).toBe(false)
    expect(tile.find('i').classes()).toContain('pi-bell')
  })

  it('draws an image in place of the icon', () => {
    const w = mount(TopbarTile, { props: { image: 'https://x.test/a.png', hue: 'blue' } })
    expect(w.find('[data-topbar-part="tile"] img').attributes('src')).toBe('https://x.test/a.png')
  })

  it('draws nothing without an icon or an image', () => {
    expect(
      mount(TopbarTile, { props: { hue: 'blue' } })
        .find('[data-topbar-part="tile"]')
        .exists(),
    ).toBe(false)
  })

  it('stays out of the tab title', () => {
    const w = mount({
      components: { TopbarTile },
      template: '<div><TopbarTile icon="pi pi-table" hue="blue" /><span>Accounts</span></div>',
    })
    expect(readTitleText(w.element)).toBe('Accounts')
  })
})
