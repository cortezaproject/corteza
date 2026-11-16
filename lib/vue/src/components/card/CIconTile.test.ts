import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CIconTile from './CIconTile.vue'

const tile = (size?: 'xs' | 'sm' | 'md') =>
  mount(CIconTile, { props: { icon: 'pi pi-folder', hue: 'blue', ...(size ? { size } : {}) } })

describe('CIconTile', () => {
  it('sizes the tile, the xs one to sit inline with a line of text', () => {
    expect(tile().classes()).toEqual(expect.arrayContaining(['w-10', 'h-10', 'rounded-lg']))
    expect(tile('sm').classes()).toEqual(expect.arrayContaining(['w-8', 'h-8', 'rounded-lg']))
    const xs = tile('xs').classes()
    expect(xs).toEqual(expect.arrayContaining(['w-5', 'h-5', 'rounded-md']))
    expect(xs).not.toContain('rounded-lg')
  })

  it('shrinks only the xs glyph, below the icon font own 1rem', () => {
    expect(tile('xs').find('i').classes()).toContain('text-[0.6rem]')
    expect(tile('md').find('i').classes()).toEqual(['pi', 'pi-folder'])
  })

  it('draws a bare tile as the glyph alone, in no hue, lifted or not', () => {
    for (const lift of [false, true]) {
      const bare = mount(CIconTile, {
        props: { icon: 'pi pi-folder', hue: 'blue', tile: 'bare', lift },
      })
      expect(bare.classes().some(c => c.startsWith('bg-'))).toBe(false)
      expect(bare.classes()).toContain('text-color')
      expect(bare.find('i').classes()).toContain('pi-folder')
    }
  })

  // A soft tile is a tint one step stronger than a background wash, its glyph
  // in the hue; a solid one is filled with a white glyph.
  it('draws a soft tile as its hue tint, a solid one filled', () => {
    const soft = mount(CIconTile, { props: { icon: 'pi pi-folder', hue: 'blue', tile: 'soft' } })
    expect(soft.classes()).toEqual(expect.arrayContaining(['bg-blue-100', 'text-blue-700']))
    expect(soft.classes()).not.toContain('bg-blue-50')
    expect(tile().classes()).toEqual(expect.arrayContaining(['bg-blue-600', 'text-white']))
  })

  it('draws a lift tile soft, filling it while its group is hovered', () => {
    const lift = mount(CIconTile, { props: { icon: 'pi pi-folder', hue: 'blue', lift: true } })
    expect(lift.classes()).toEqual(
      expect.arrayContaining([
        'bg-blue-100',
        'text-blue-700',
        'group-hover:bg-blue-600',
        'group-hover:text-white',
        'transition-colors',
      ]),
    )
    expect(lift.classes()).not.toContain('bg-blue-600')
  })
})
