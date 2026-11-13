import { describe, it, expect, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import NotificationItem from './NotificationItem.vue'

const open = vi.fn()
vi.mock('../../composables/useOpenNotification', () => ({ useOpenNotification: () => open }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (k: string) => k }) }))

function mountItem(notification: Record<string, unknown>) {
  const pinia = createPinia()
  const wrapper = mount(NotificationItem, {
    props: { notification },
    global: { plugins: [pinia], stubs: { Menu: true, Button: true } },
  })
  const sidebar = useRightSidebarStore(pinia)
  sidebar.open('notifications')
  return { wrapper, sidebar }
}

describe('NotificationItem', () => {
  it('closes the drawer as it opens what the notification points at', async () => {
    const n = { kind: 'record', readAt: '2026-11-01', config: { title: 'Mentioned' } }
    const { wrapper, sidebar } = mountItem(n)

    await wrapper.find('.group').trigger('click')

    expect(open).toHaveBeenCalledWith(n)
    expect(sidebar.isOpen('notifications')).toBe(false)
  })

  it('leaves the drawer open for a notification with nothing to open', async () => {
    const { wrapper, sidebar } = mountItem({ kind: 'simple', readAt: '2026-11-01', config: {} })

    await wrapper.find('.group').trigger('click')

    expect(sidebar.isOpen('notifications')).toBe(true)
  })
})
