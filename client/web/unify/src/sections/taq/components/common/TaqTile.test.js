import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import TaqTile from './TaqTile.vue'
import { hue, hueForName } from '@planetcrust/human-vue/src/utils/hues'

// A connector's tile: its logo, or its initial on its name's hue when it has
// none or the logo fails to load, with a step's glyph as a badge.

const send = { type: 'name', value: 'send' }

describe('TaqTile — connectors', () => {
  it('shows the logo with the step glyph as a badge in the hue', () => {
    const w = mount(TaqTile, {
      props: {
        icon: send,
        hue: 'slate',
        connector: { name: 'Gmail', logo: { type: 'brand', value: 'gmail' } },
      },
    })
    expect(w.attributes('data-taq-tile')).toBe('logo')
    expect(w.find('img').attributes('src')).toContain('gmail')
    expect(w.find('[data-taq-badge]').classes()).toContain('bg-slate-800')
    expect(w.find('[data-taq-badge] i').classes()).toContain('pi-send')
    // The icon font sets its own size, so the glyph is sized on the icon to fit the badge.
    expect(w.find('[data-taq-badge] i').classes()).toContain('!text-[0.625rem]')
  })

  it('falls back to the initial on the name hue, without a logo or when it fails', async () => {
    const bare = mount(TaqTile, {
      props: { icon: send, connector: { name: 'acme', logo: { type: 'name', value: 'link' } } },
    })
    expect(bare.attributes('data-taq-tile')).toBe('initial')
    expect(bare.find('[data-taq-initial]').text()).toBe('A')
    expect(bare.find('[data-icon-tile]').classes()).toEqual(
      expect.arrayContaining(hue(hueForName('acme')).solid.split(' ')),
    )
    expect(bare.find('[data-taq-badge]').exists()).toBe(true)

    const broken = mount(TaqTile, {
      props: { connector: { name: 'Gmail', logo: { type: 'brand', value: 'gmail' } } },
    })
    await broken.find('img').trigger('error')
    expect(broken.attributes('data-taq-tile')).toBe('initial')
  })

  it('has no badge on an xs tile or a category tile', () => {
    const logo = { type: 'brand', value: 'gmail' }
    expect(
      mount(TaqTile, { props: { icon: send, size: 'xs', connector: { name: 'Gmail', logo } } })
        .find('[data-taq-badge]')
        .exists(),
    ).toBe(false)
    expect(
      mount(TaqTile, { props: { connector: { name: 'Gmail', logo } } })
        .find('[data-taq-badge]')
        .exists(),
    ).toBe(false)
  })
})
