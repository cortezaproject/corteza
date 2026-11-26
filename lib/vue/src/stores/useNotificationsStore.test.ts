import { describe, it, expect, beforeEach, vi } from 'vitest'
import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { useNotificationsStore } from './useNotificationsStore'

function mountStore($SystemAPI: Record<string, unknown> = {}) {
  const pinia = createPinia()
  mount(
    defineComponent({
      setup() {
        useNotificationsStore()
        return () => null
      },
    }),
    { global: { plugins: [pinia], provide: { $SystemAPI } } },
  )
  return useNotificationsStore(pinia)
}

beforeEach(() => {
  localStorage.clear()
})

describe('useNotificationsStore badgeCount', () => {
  it('counts the unread notifications, and none while muted', () => {
    const store = mountStore()
    store.handleRealtime({ '@type': 'notification', '@value': { notificationID: '1' } })
    store.handleRealtime({ '@type': 'notification', '@value': { notificationID: '2' } })

    expect(store.badgeCount).toBe(2)

    store.toggleMuted()

    expect(store.badgeCount).toBe(0)
    expect(store.unreadCount).toBe(2)
  })
})

describe('useNotificationsStore places', () => {
  it('names each project a notification belongs to once, and leaves the unreadable unnamed', async () => {
    const projectRead = vi.fn(async ({ projectID }: { projectID: string }) => {
      if (projectID === '8') throw new Error('not allowed')
      return { projectID, handle: 'support_desk', meta: { short: 'Support Desk' } }
    })
    const store = mountStore({ projectRead })
    store.handleRealtime({
      '@type': 'notification',
      '@value': { notificationID: '1', projectID: '9' },
    })
    store.handleRealtime({
      '@type': 'notification',
      '@value': { notificationID: '2', projectID: '9' },
    })
    store.handleRealtime({
      '@type': 'notification',
      '@value': { notificationID: '3', projectID: '8' },
    })
    store.handleRealtime({ '@type': 'notification', '@value': { notificationID: '4' } })
    await flushPromises()

    expect(projectRead).toHaveBeenCalledTimes(2)
    expect(store.places).toEqual({ '9': 'Support Desk', '8': '' })
  })
})
