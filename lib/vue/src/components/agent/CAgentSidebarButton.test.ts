import { describe, it, expect } from 'vitest'
import { nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import CAgentSidebarButton from './CAgentSidebarButton.vue'

const i18n = () =>
  createI18n({
    legacy: false,
    locale: 'en',
    missingWarn: false,
    fallbackWarn: false,
    messages: {
      en: {
        agent: {
          sidebar: {
            title: 'Assistant',
            button: 'Assistant | Assistant, {count} new reply | Assistant, {count} new replies',
            workingTooltip: 'Assistant — working on your request',
          },
        },
      },
    },
  })

function mountButton() {
  const pinia = createPinia()
  const w = mount(CAgentSidebarButton, {
    global: {
      plugins: [pinia, i18n()],
      provide: { $SystemAPI: {}, $Auth: { user: {} } },
      directives: {
        tooltip: {
          mounted: (el: HTMLElement, b: any) => (el.dataset.tooltip = b.value),
          updated: (el: HTMLElement, b: any) => (el.dataset.tooltip = b.value),
        },
      },
    },
  })
  const store = useAgentChatStore(pinia)
  store.setAvailableAgents([{ agentID: '1', name: 'Assistant' }] as any)
  return { w, store }
}

describe('CAgentSidebarButton', () => {
  it('badges how many conversations hold an unseen reply, 9+ above nine', async () => {
    const { w, store } = mountButton()
    await nextTick()
    const badge = () => w.find('[data-testid="agent-unseen"]')
    const button = () => w.find('button')
    expect(badge().exists()).toBe(false)
    expect(button().attributes('aria-label')).toBe('Assistant')

    store.unseen = { '7': true, '8': true, '9': true }
    await nextTick()
    expect(badge().text()).toBe('3')
    expect(badge().attributes('aria-hidden')).toBe('true')
    expect(badge().html()).not.toContain('danger')
    expect(button().attributes('aria-label')).toBe('Assistant, 3 new replies')
    // the tooltip only names the button
    expect(button().attributes('data-tooltip')).toBe('Assistant')

    store.unseen = Object.fromEntries(Array.from({ length: 12 }, (_, i) => [String(i), true]))
    await nextTick()
    expect(badge().text()).toBe('9+')
    expect(button().attributes('aria-label')).toBe('Assistant, 12 new replies')

    store.markConversationSeen('0')
    await nextTick()
    expect(button().attributes('aria-label')).toBe('Assistant, 11 new replies')
  })

  it('keeps the count while the drawer is open', async () => {
    const { w, store } = mountButton()
    store.unseen = { '7': true }
    await nextTick()
    await w.find('button').trigger('click')
    await nextTick()
    expect(w.find('[data-testid="agent-unseen"]').text()).toBe('1')
  })
})
