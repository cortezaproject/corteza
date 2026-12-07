import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import { LAST_ROOM_KEY, useChatStore } from '../../stores/useChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import CMessagingSidebar from './CMessagingSidebar.vue'

const ME = '1'

const rooms = [
  { roomID: '10', kind: 'room', name: 'Launch', lastMessageID: '102' },
  { roomID: '11', kind: 'room', name: 'Hiring', lastMessageID: '305' },
]

// The drawer, opened, over a room list the API answers with after `delay`.
function opened(width: number, delay = 0, list: any[] = rooms) {
  vi.spyOn(window, 'innerWidth', 'get').mockReturnValue(width)
  const api = {
    chatRoomList: vi.fn(
      () => new Promise(resolve => setTimeout(() => resolve({ set: list }), delay)),
    ),
  }
  const Host = defineComponent({
    setup() {
      useRightSidebarStore().open('messaging')
      return () => h(CMessagingSidebar)
    },
  })
  const w = mount(Host, {
    global: {
      plugins: [
        createPinia(),
        createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false }),
      ],
      provide: { $SystemAPI: api, $Auth: { user: { userID: ME } } },
      stubs: {
        teleport: true,
        CMessagingThread: true,
        CMessagingRooms: true,
        CResizeHandle: true,
      },
    },
  })
  return w
}

const shown = (w: ReturnType<typeof opened>) =>
  w.findComponent({ name: 'CMessagingThread' }).props('roomID')

describe('the drawer opened with nothing shown', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('starts on the conversation most recently written in, once the rooms land', async () => {
    const w = opened(1400, 50)
    expect(shown(w)).toBe('')
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(shown(w)).toBe('11')
  })

  it('starts on the conversation last open', async () => {
    localStorage.setItem(LAST_ROOM_KEY + ME, '10')
    const w = opened(1400)
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(shown(w)).toBe('10')
  })

  it('keeps the list folded on a narrow window once it has started', async () => {
    const w = opened(900, 50)
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(shown(w)).toBe('11')
    expect(w.find('[data-testid="messaging-list-panel"]').exists()).toBe(false)
    // Without its list the drawer keeps all four corners.
    expect(w.find('[data-testid="messaging-sidebar"]').classes()).not.toContain(
      'right-sidebar-joined',
    )
  })

  it('shows nothing for someone with no conversations', async () => {
    const w = opened(1400, 0, [])
    await vi.advanceTimersByTimeAsync(400)
    await flushPromises()
    expect(useChatStore().loaded).toBe(true)
    expect(shown(w)).toBe('')
  })
})

describe('the list beside the drawer', () => {
  beforeEach(() => {
    localStorage.clear()
    vi.useFakeTimers()
  })
  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
  })

  it('is placed once the drawer has slid in, however long the slide takes', async () => {
    // The drawer is still on its way in, 300 px from where it comes to rest.
    const rect = { top: 60, height: 500, left: 1200, right: 1640 }
    vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(
      () =>
        ({ ...rect, bottom: 560, width: 440, x: rect.left, y: 60, toJSON: () => ({}) }) as DOMRect,
    )
    let slid!: () => void
    const slide = { finished: new Promise<void>(resolve => (slid = resolve)) }
    ;(HTMLElement.prototype as any).getAnimations = vi.fn(function (this: HTMLElement) {
      return this.dataset.testid === 'messaging-sidebar' ? [slide] : []
    })
    try {
      const w = opened(1400)
      await vi.advanceTimersByTimeAsync(1000)
      expect(w.find('[data-testid="messaging-list-panel"]').exists()).toBe(false)

      rect.left = 900
      rect.right = 1340
      slid()
      await flushPromises()
      // Flush against the drawer's start edge, one card with it.
      expect(w.find('[data-testid="messaging-list-panel"]').attributes('style')).toContain(
        'left: 620px',
      )
      expect(w.find('[data-testid="messaging-sidebar"]').classes()).toContain(
        'right-sidebar-joined',
      )
    } finally {
      delete (HTMLElement.prototype as any).getAnimations
    }
  })
})
