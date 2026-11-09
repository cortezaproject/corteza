import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import CPagerBar from './CPagerBar.vue'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: { en: { ofTotal: '{from} – {to} of {count}' } },
})

const bar = (props: Record<string, unknown>) =>
  mount(CPagerBar, { props, global: { plugins: [i18n] } })

describe('CPagerBar', () => {
  it('counts a page against the total with showingTotal', () => {
    const wrapper = bar({
      pagination: { page: 2, limit: 20, total: 64, prevPage: '1', nextPage: '3' },
      translations: { showingTotal: 'ofTotal' },
    })

    expect(wrapper.get('[data-testid="pager-count"]').text()).toBe('21 – 40 of 64')
  })

  it('ends the last page at the total', () => {
    const wrapper = bar({
      pagination: { page: 4, limit: 20, total: 64, prevPage: '3', nextPage: '' },
      translations: { showingTotal: 'ofTotal' },
    })

    expect(wrapper.get('[data-testid="pager-count"]').text()).toBe('61 – 64 of 64')
  })

  it('pins itself to the bottom only when sticky', async () => {
    const wrapper = bar({ pagination: { page: 1, limit: 20, total: 64 } })
    expect(wrapper.classes()).not.toContain('sticky')

    await wrapper.setProps({ sticky: true })
    expect(wrapper.classes()).toEqual(expect.arrayContaining(['sticky', 'bottom-0']))
  })
})
