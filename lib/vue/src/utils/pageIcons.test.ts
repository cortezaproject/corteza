import { describe, it, expect } from 'vitest'
import { ITEM_ICONS } from './itemIcons'
import { pageIconImage, pagePreset, presetNavIcon, withPagePreset } from './pageIcons'

const withIcon = (icon: unknown) => ({ config: { navItem: { icon } } }) as any

describe('pagePreset', () => {
  it('reads a library icon and its hue', () => {
    const page = withIcon({ type: 'library', src: 'pi pi-table', style: { hue: 'teal' } })
    expect(pagePreset(page)).toEqual({ icon: 'pi pi-table', hue: 'teal' })
  })

  it('reads an unknown hue as none', () => {
    const page = withIcon({ type: 'library', src: 'pi pi-table', style: { hue: 'navy' } })
    expect(pagePreset(page)).toEqual({ icon: 'pi pi-table', hue: '' })
  })

  it('is null for no icon, an image, or a library icon it cannot draw', () => {
    expect(pagePreset(undefined)).toBeNull()
    expect(pagePreset(withIcon({}))).toBeNull()
    expect(pagePreset(withIcon({ type: 'link', src: 'https://x/y.png' }))).toBeNull()
    expect(pagePreset(withIcon({ type: 'library', src: 'font-awesome://home' }))).toBeNull()
  })
})

describe('pageIconImage', () => {
  it('resolves a link as is and an attachment under the base URL', () => {
    expect(pageIconImage(withIcon({ type: 'link', src: 'https://x/y.png' }), '/api')).toBe(
      'https://x/y.png',
    )
    expect(pageIconImage(withIcon({ type: 'attachment', src: '/att/1' }), '/api')).toBe(
      '/api/att/1',
    )
  })

  it('has no image for a preset, inline svg or no icon', () => {
    expect(pageIconImage(withIcon({ type: 'library', src: 'pi pi-file' }))).toBe('')
    expect(pageIconImage(withIcon({ type: 'inline-svg', src: '<svg/>' }))).toBe('')
    expect(pageIconImage(withIcon(undefined))).toBe('')
  })
})

describe('presetNavIcon', () => {
  it('stores an icon with its hue, and no icon as nothing', () => {
    expect(presetNavIcon({ icon: 'pi pi-file', hue: 'blue' })).toEqual({
      type: 'library',
      src: 'pi pi-file',
      style: { hue: 'blue' },
    })
    expect(presetNavIcon({ icon: 'pi pi-file', hue: '' })).toEqual({
      type: 'library',
      src: 'pi pi-file',
    })
    expect(presetNavIcon({ icon: '', hue: 'blue' })).toEqual({})
  })

  it('round-trips every preset', () => {
    for (const icon of ITEM_ICONS) {
      expect(pagePreset(withIcon(presetNavIcon({ icon, hue: 'red' })))).toEqual({
        icon,
        hue: 'red',
      })
    }
  })
})

describe('withPagePreset', () => {
  const image = { type: 'link', src: 'https://x/y.png' }

  it('sets a preset over an image or no icon, keeping the rest of the config', () => {
    const config = { navItem: { expanded: true, icon: image } }
    expect(withPagePreset(config, { icon: 'pi pi-file', hue: 'teal' })).toEqual({
      navItem: {
        expanded: true,
        icon: { type: 'library', src: 'pi pi-file', style: { hue: 'teal' } },
      },
    })
    expect(withPagePreset({}, { icon: 'pi pi-file', hue: '' })).toEqual({
      navItem: { icon: { type: 'library', src: 'pi pi-file' } },
    })
  })

  it('clears a preset when no icon is picked', () => {
    const config = { navItem: { icon: { type: 'library', src: 'pi pi-file' } } }
    expect(withPagePreset(config, { icon: '', hue: 'teal' })).toEqual({ navItem: { icon: {} } })
  })

  it('leaves an image, or no icon, alone when no icon is picked', () => {
    const config = { navItem: { icon: image } }
    expect(withPagePreset(config, { icon: '' })).toBe(config)
    expect(withPagePreset({}, { icon: '' })).toEqual({})
  })
})
