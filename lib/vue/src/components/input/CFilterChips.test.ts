import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CFilterChips from './CFilterChips.vue'

const OPTIONS = [
  { key: '', label: 'All' },
  { key: 'open', label: 'Open', count: 3, dot: 'bg-blue-500' },
  { key: 'closed', label: 'Closed', icon: 'pi pi-check' },
]

describe('CFilterChips', () => {
  it('fills the chosen pill and tests each by its key, the empty one as all', () => {
    const w = mount(CFilterChips, {
      props: { options: OPTIONS, modelValue: 'open', testId: 'state' },
    })
    expect(w.attributes('data-test-id')).toBe('state')
    const pills = w.findAll('button')
    expect(pills.map(p => p.attributes('data-test-id'))).toEqual([
      'state-all',
      'state-open',
      'state-closed',
    ])
    expect(pills.map(p => p.attributes('aria-pressed'))).toEqual(['false', 'true', 'false'])
    expect(pills[1].classes()).toEqual(expect.arrayContaining(['bg-primary', 'rounded-full']))
    expect(pills[1].text()).toContain('3')
    expect(pills[1].find('.bg-blue-500').exists()).toBe(true)
    expect(pills[2].find('i').classes()).toContain('pi-check')
  })

  it('picks one key and keeps it on a second press', async () => {
    const w = mount(CFilterChips, { props: { options: OPTIONS, modelValue: 'open' } })
    const pills = w.findAll('button')
    await pills[1].trigger('click')
    await pills[0].trigger('click')
    expect(w.emitted('update:modelValue')).toEqual([['']])
  })

  it('toggles keys in and out when multiple', async () => {
    const w = mount(CFilterChips, {
      props: { options: OPTIONS, modelValue: ['open'], multiple: true },
    })
    const pills = w.findAll('button')
    expect(pills[1].attributes('aria-pressed')).toBe('true')
    await pills[2].trigger('click')
    await pills[1].trigger('click')
    expect(w.emitted('update:modelValue')).toEqual([[['open', 'closed']], [[]]])
  })
})
