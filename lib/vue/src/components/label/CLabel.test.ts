import { describe, it, expect } from 'vitest'
import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { mount } from '@vue/test-utils'
import CLabel from './CLabel.vue'
import { LABEL_HUES } from './labels'
import { HUE_NAMES } from '../../utils/hues'

describe('label hues', () => {
  it('are the icon palette, in its order, on the server too', () => {
    expect(LABEL_HUES).toEqual(HUE_NAMES)
    const go = readFileSync(
      resolve(__dirname, '../../../../../server/system/types/label_definition.go'),
      'utf8',
    )
    const block = go.match(/var LabelHues = \[\]string\{([^}]*)\}/)?.[1] ?? ''
    expect([...block.matchAll(/"([a-z]+)"/g)].map(m => m[1])).toEqual(HUE_NAMES)
  })
})

describe('CLabel', () => {
  it('draws its name and icon on a rounded pill tinted in its hue', () => {
    const w = mount(CLabel, { props: { name: 'High priority', color: 'red', icon: 'pi pi-flag' } })
    expect(w.text()).toBe('High priority')
    expect(w.attributes('data-hue')).toBe('red')
    expect(w.classes()).toEqual(
      expect.arrayContaining(['rounded-full', 'bg-red-50', 'text-red-700', 'ring-red-200']),
    )
    expect(w.find('i').classes()).toEqual(expect.arrayContaining(['pi', 'pi-flag']))
  })

  it('falls back to grey for a hue outside the palette', () => {
    const w = mount(CLabel, { props: { name: 'Brand', color: '#8a3ffc' } })
    expect(w.attributes('data-hue')).toBe('gray')
  })

  it('wraps a long name rather than cutting it', () => {
    const w = mount(CLabel, { props: { name: 'A very long label name' } })
    expect(w.get('span > span').classes()).toEqual(
      expect.arrayContaining(['whitespace-normal', 'break-words']),
    )
    expect(w.html()).not.toContain('truncate')
  })

  it('offers a remove button only when removable', async () => {
    expect(
      mount(CLabel, { props: { name: 'GDPR' } })
        .find('[data-label-remove]')
        .exists(),
    ).toBe(false)
    const w = mount(CLabel, { props: { name: 'GDPR', removable: true } })
    await w.get('[data-label-remove]').trigger('click')
    expect(w.emitted('remove')).toHaveLength(1)
  })
})

describe('labelFilterParam', () => {
  it('asks for resources carrying every key, from a list or one restored key', async () => {
    const { labelFilterParam } = await import('./labels')
    expect(labelFilterParam(['gdpr', 'tier'])).toEqual(['gdpr=', 'tier='])
    expect(labelFilterParam('gdpr')).toEqual(['gdpr='])
    expect(labelFilterParam(undefined)).toEqual([])
  })
})
