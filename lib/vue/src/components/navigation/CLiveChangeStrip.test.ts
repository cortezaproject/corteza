import { describe, expect, it, vi } from 'vitest'
import { nextTick } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { createPinia } from 'pinia'
import PrimeVue from 'primevue/config'
import CLiveChangeStrip from './CLiveChangeStrip.vue'
import { usePresenceStore } from '../../stores/usePresenceStore'
import { useUserStore } from '../../stores/useUserStore'

const i18n = createI18n({
  legacy: false,
  locale: 'en',
  messages: {
    en: {
      general: {
        editor: { conflict: { subject: { module: 'module', taq: 'TAQ' } } },
        liveChange: {
          saved: '{who} saved changes to this {subject} just now.',
          deleted: '{who} deleted this {subject} just now.',
          restored: '{who} restored this {subject} just now.',
          agent: 'An agent run by {who} saved changes to this {subject} just now.',
          someone: 'Someone else',
          resource: 'resource',
          body: 'You are looking at the version from before.',
          keep: 'Keep editing',
          reload: 'Reload',
        },
      },
    },
  },
})

function mountStrip() {
  const pinia = createPinia()
  const w = mount(CLiveChangeStrip, {
    global: {
      plugins: [i18n, pinia, PrimeVue],
      provide: {
        $SystemAPI: { baseURL: 'http://api', userList: vi.fn().mockResolvedValue({ set: [] }) },
      },
    },
  })
  const store = usePresenceStore(pinia)
  const users = useUserStore(pinia)
  store.connect(() => true)
  return { w, store, users }
}

const change = (store: ReturnType<typeof usePresenceStore>, value: Record<string, unknown>) =>
  store.handleRealtime({
    '@type': 'resource.changed',
    '@value': { action: 'update', at: '2026-10-20T10:00:00Z', ...value },
  })

describe('CLiveChangeStrip', () => {
  it('shows nothing until somebody else writes an open resource, then says who and what', async () => {
    const { w, store, users } = mountStrip()
    expect(w.find('[data-test-id="live-change-strip"]').exists()).toBe(false)

    users.set.push({ userID: '200', name: 'Bo Kranjc' } as never)
    store.register('screen', ['corteza::compose:module/1/2'], () => {})
    change(store, { resource: 'corteza::compose:module/1/2', actorID: '200' })
    await flushPromises()
    await nextTick()

    expect(w.find('[data-test-id="live-change-body"]').text().replace(/\s+/g, ' ')).toBe(
      'Bo Kranjc saved changes to this module just now. You are looking at the version from before.',
    )
    w.unmount()
  })

  it('names the kind of thing from the resource type, an unknown actor as someone else, and an agent as such', async () => {
    const { w, store } = mountStrip()
    store.register('screen', ['corteza::automation:ng-automation/5'], () => {})
    change(store, { resource: 'corteza::automation:ng-automation/5', actorID: '999', agentID: '7' })
    await flushPromises()
    await nextTick()
    expect(w.find('[data-test-id="live-change-body"]').text()).toContain(
      'An agent run by Someone else saved changes to this TAQ just now.',
    )
    w.unmount()
  })

  it("reload runs the screen's loader and the strip goes; keep editing only closes it", async () => {
    const { w, store } = mountStrip()
    const reload = vi.fn().mockResolvedValue(undefined)
    store.register('screen', ['corteza::compose:module/1/2'], reload)

    change(store, { resource: 'corteza::compose:module/1/2', actorID: '200', action: 'delete' })
    await nextTick()
    expect(w.find('[data-test-id="live-change-body"]').text()).toContain('deleted this module')
    await w.find('[data-test-id="live-change-reload"]').trigger('click')
    await flushPromises()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(w.find('[data-test-id="live-change-strip"]').exists()).toBe(false)

    change(store, { resource: 'corteza::compose:module/1/2', actorID: '200' })
    await nextTick()
    await w.find('[data-test-id="live-change-keep"]').trigger('click')
    await nextTick()
    expect(reload).toHaveBeenCalledTimes(1)
    expect(w.find('[data-test-id="live-change-strip"]').exists()).toBe(false)
    w.unmount()
  })
})
