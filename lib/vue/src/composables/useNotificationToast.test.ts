import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { defineComponent } from 'vue'

const openNotification = vi.hoisted(() => vi.fn())
vi.mock('./useOpenNotification', () => ({ useOpenNotification: () => openNotification }))

import { useNotificationsStore } from '../stores/useNotificationsStore'
import { useRightSidebarStore } from '../stores/useRightSidebarStore'
import { useToastStackStore } from '../stores/useToastStackStore'
import { NOTIFICATION_TOAST_LIFE, useNotificationToast } from './useNotificationToast'

const markRead = vi.fn().mockResolvedValue({})

function setup() {
  const pinia = createPinia()
  setActivePinia(pinia)
  let api: ReturnType<typeof useNotificationToast>
  mount(
    defineComponent({
      setup() {
        api = useNotificationToast()
        return () => null
      },
    }),
    { global: { plugins: [pinia], provide: { $SystemAPI: { notificationMarkAsRead: markRead } } } },
  )
  return { show: api!.show, stack: useToastStackStore(), notifications: useNotificationsStore() }
}

const arriving = (over: Record<string, any> = {}) => ({
  notificationID: '7',
  kind: 'record',
  config: {
    record: { title: 'Maja assigned you INC-0001', description: 'Live Beta', recordID: '1' },
  },
  ...over,
})

beforeEach(() => {
  localStorage.clear()
  vi.useFakeTimers()
  vi.spyOn(document, 'hasFocus').mockReturnValue(true)
  openNotification.mockReset()
  markRead.mockClear()
})

afterEach(() => {
  vi.useRealTimers()
  vi.restoreAllMocks()
})

describe('useNotificationToast', () => {
  it('pops an arriving notification as a card with Open, timed', () => {
    const { show, stack } = setup()
    show(arriving())

    expect(stack.items).toHaveLength(1)
    expect(stack.items[0]).toMatchObject({
      id: 'notification:7',
      kind: 'notification',
      title: 'Maja assigned you INC-0001',
      detail: 'Live Beta',
      life: NOTIFICATION_TOAST_LIFE,
    })
    vi.advanceTimersByTime(NOTIFICATION_TOAST_LIFE)
    expect(stack.items).toHaveLength(0)
  })

  it('stays quiet while muted', () => {
    const { show, stack, notifications } = setup()
    notifications.toggleMuted()
    show(arriving())
    expect(stack.items).toHaveLength(0)
  })

  it('leaves it to the OS while this tab has no focus', () => {
    vi.spyOn(document, 'hasFocus').mockReturnValue(false)
    const { show, stack } = setup()
    show(arriving())
    expect(stack.items).toHaveLength(0)
  })

  it('opens it and marks it read from Open', async () => {
    const { show, stack, notifications } = setup()
    notifications.handleRealtime({ '@type': 'notification', '@value': arriving() })
    show(arriving())

    await stack.items[0].action!.run()

    expect(markRead).toHaveBeenCalled()
    expect(openNotification).toHaveBeenCalledWith(expect.objectContaining({ kind: 'record' }))
  })

  it('opens the notifications panel, still unread, for one with nothing to open', async () => {
    const { show, stack, notifications } = setup()
    const simple = arriving({
      kind: 'simple',
      config: { simple: { title: 'Hello', description: '' } },
    })
    notifications.handleRealtime({ '@type': 'notification', '@value': simple })
    show(simple)

    await stack.items[0].action!.run()

    expect(markRead).not.toHaveBeenCalled()
    expect(openNotification).not.toHaveBeenCalled()
    expect(useRightSidebarStore().activePanel).toBe('notifications')
  })
})
