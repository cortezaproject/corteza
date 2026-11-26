import { describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { useNotificationsStore } from '../../stores/useNotificationsStore'
import Notifications from './Notifications.vue'
import CSegmented from '../input/CSegmented.vue'
import CInputChoices from '../input/CInputChoices.vue'

const open = vi.fn()
vi.mock('../../composables/useOpenNotification', () => ({ useOpenNotification: () => open }))

const set = [
  { notificationID: '1', kind: 'simple', source: 'mention', config: { simple: { title: 'A' } } },
  { notificationID: '2', kind: 'simple', source: 'request', config: { simple: { title: 'B' } } },
]

function mountDrawer() {
  const pinia = createPinia()
  const notificationList = vi.fn(async () => ({ set, filter: {} }))
  const w = mount(Notifications, {
    global: {
      plugins: [pinia],
      provide: { $SystemAPI: { notificationList }, $toast: {} },
      stubs: { CDesktopNotificationsPrompt: true, Popover: { template: '<div><slot /></div>' } },
      directives: { tooltip: {} },
    },
  })
  return { w, pinia, notificationList }
}

const titles = (w: ReturnType<typeof mountDrawer>['w']) =>
  w.findAll('[data-notification-title]').map(t => t.text())

describe('Notifications', () => {
  it('asks for unread first, and for all once All is picked', async () => {
    const { w, notificationList } = mountDrawer()
    await flushPromises()
    expect(notificationList).toHaveBeenLastCalledWith(expect.objectContaining({ read: 0 }))

    w.findComponent(CSegmented).vm.$emit('update:modelValue', 'all')
    await flushPromises()
    expect(notificationList).toHaveBeenLastCalledWith(expect.objectContaining({ read: 1 }))
  })

  it('narrows the list by source, leaves the bell its count, and resets from the chip', async () => {
    const { w, pinia, notificationList } = mountDrawer()
    await flushPromises()
    expect(titles(w)).toEqual(['A', 'B'])

    w.findComponent(CInputChoices).vm.$emit('update:modelValue', ['mention'])
    await flushPromises()
    expect(notificationList).toHaveBeenCalledTimes(1)
    expect(titles(w)).toEqual(['A'])
    expect(useNotificationsStore(pinia).badgeCount).toBe(2)
    expect(w.find('[data-test-id="notifications-chip-source"]').text()).toContain(
      'notifications.source.mention',
    )

    await w.find('[data-test-id="notifications-reset"]').trigger('click')
    await flushPromises()
    expect(titles(w)).toEqual(['A', 'B'])
    expect(w.find('[data-test-id="notifications-chips"]').exists()).toBe(false)
  })

  it('closes the drawer as it opens what a notification points at', async () => {
    const { w, pinia } = mountDrawer()
    const sidebar = useRightSidebarStore(pinia)
    sidebar.open('notifications')
    await flushPromises()

    w.findComponent({ name: 'NotificationList' }).vm.$emit('open', { notificationID: '1' })
    expect(open).toHaveBeenCalledWith({ notificationID: '1' })
    expect(sidebar.isOpen('notifications')).toBe(false)
  })
})
