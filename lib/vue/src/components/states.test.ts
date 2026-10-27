import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import CEmptyState from './CEmptyState.vue'
import CErrorState from './CErrorState.vue'
import CLoadingState from './CLoadingState.vue'

describe('CEmptyState', () => {
  it('boxes the message by default and draws no icon', () => {
    const w = mount(CEmptyState, { slots: { default: () => 'Nothing yet' } })
    expect(w.find('[data-empty-part="message"]').text()).toBe('Nothing yet')
    expect(w.classes()).toEqual(expect.arrayContaining(['border', 'bg-emphasis']))
    expect(w.find('i').exists()).toBe(false)
  })

  it('drops the box when bare, and shows the detail and action it is given', () => {
    const w = mount(CEmptyState, {
      props: { bare: true },
      slots: { default: () => 'None', detail: () => 'Why', action: () => 'Add one' },
    })
    expect(w.classes()).not.toContain('border')
    expect(w.find('[data-empty-part="detail"]').text()).toBe('Why')
    expect(w.find('[data-empty-part="action"]').text()).toBe('Add one')
  })

  it('lays the small size out on one line', () => {
    const w = mount(CEmptyState, { props: { size: 'sm' }, slots: { default: () => 'None' } })
    expect(w.attributes('data-empty-size')).toBe('sm')
    expect(w.classes()).not.toContain('flex-col')
  })
})

describe('CLoadingState', () => {
  it('is a busy status region, labelled when given a label', () => {
    const w = mount(CLoadingState, { props: { label: 'Loading modules' } })
    expect(w.attributes('role')).toBe('status')
    expect(w.attributes('aria-busy')).toBe('true')
    expect(w.attributes('aria-label')).toBe('Loading modules')
    expect(w.text()).toContain('Loading modules')
  })

  it('fills its parent only when asked', () => {
    expect(mount(CLoadingState).classes()).not.toContain('h-full')
    expect(mount(CLoadingState, { props: { fill: true } }).classes()).toContain('h-full')
  })
})

describe('CErrorState', () => {
  it('is an alert with the message and detail', () => {
    const w = mount(CErrorState, { props: { message: 'Could not load', detail: 'Gone' } })
    expect(w.attributes('role')).toBe('alert')
    expect(w.text()).toContain('Could not load')
    expect(w.find('[data-error-part="detail"]').text()).toBe('Gone')
  })

  it('offers Try again only with retry, and emits retry on click', async () => {
    expect(mount(CErrorState).find('[data-test-id="error-retry"]').exists()).toBe(false)
    const w = mount(CErrorState, { props: { retry: true } })
    await w.find('[data-test-id="error-retry"]').trigger('click')
    expect(w.emitted('retry')).toHaveLength(1)
  })
})
