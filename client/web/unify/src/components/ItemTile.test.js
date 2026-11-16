import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ItemTile from './ItemTile.vue'

const tileOf = props => mount(ItemTile, { props }).find('[data-test-id="item-tile"]')
const filled = w => w.classes().some(c => c.startsWith('bg-'))

describe('ItemTile', () => {
  it('draws the icon on a tile of the colour picked', () => {
    const w = tileOf({ icon: 'pi pi-book', color: 'teal', kind: 'compose:module' })
    expect(w.classes()).toContain('bg-teal-100')
    expect(w.find('i').classes()).toContain('pi-book')
  })

  it("draws an icon picked without a colour bare, not in its kind's colour", () => {
    const w = tileOf({ icon: 'pi pi-book', kind: 'compose:module' })
    expect(filled(w)).toBe(false)
    expect(w.find('i').classes()).toContain('pi-book')
  })

  it("gives that icon its kind's colour only when asked to", () => {
    const w = tileOf({ icon: 'pi pi-book', kind: 'compose:module', kindFallback: true })
    expect(w.classes()).toContain('bg-indigo-100')
  })

  it('draws nothing for a resource that picked no icon', () => {
    expect(tileOf({ kind: 'compose:module', color: 'teal' }).exists()).toBe(false)
  })
})
