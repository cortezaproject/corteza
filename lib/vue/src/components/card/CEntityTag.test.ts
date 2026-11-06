import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import CEntityTag from './CEntityTag.vue'

const tag = (props: Record<string, string> = {}) =>
  mount(CEntityTag, {
    props: { name: 'Support Desk', icon: 'pi pi-comments', hue: 'teal', ...props },
  })

describe('CEntityTag', () => {
  it('names the thing beside an xs tile in its icon and hue', () => {
    const w = tag()
    expect(w.text()).toBe('Support Desk')
    const tile = w.get('[data-icon-tile]')
    expect(tile.classes()).toEqual(expect.arrayContaining(['w-5', 'h-5', 'bg-teal-600']))
    expect(tile.find('i').classes()).toContain('pi-comments')
    expect(w.find('[data-entity-tag-detail]').exists()).toBe(false)
  })

  it('follows the name with its detail, muted', () => {
    const detail = tag({ detail: 'v2' }).get('[data-entity-tag-detail]')
    expect(detail.text()).toBe('· v2')
    expect(detail.classes()).toContain('text-muted-color')
  })
})
