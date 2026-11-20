import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'

// The page draws the conversation with its header, ⓘ included, as the
// topbar's title.

const shell = vi.hoisted(() => ({ chat: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { reactive: vueReactive } = await import('vue')
  shell.chat = vueReactive({ activeRoomID: '10' })
  return {
    CMessagingThread: {
      name: 'CMessagingThread',
      props: ['roomID', 'headerTo', 'toolsTo'],
      template: '<div data-test-id="thread" />',
    },
    useChatStore: () => shell.chat,
  }
})
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { roomID: '10' } }),
  useRouter: () => ({ replace: vi.fn() }),
}))

import Messaging from './Messaging.vue'

describe('Messaging page', () => {
  // TL;DR: the conversation's header, the way to its details with it, is the
  // topbar's title; nothing goes among the topbar's tools.
  it("draws the conversation's header, ⓘ with it, as the topbar's title", () => {
    const w = mount(Messaging)
    const thread = w.findComponent({ name: 'CMessagingThread' })
    expect(thread.props('roomID')).toBe('10')
    expect(thread.props('headerTo')).toBe('#topbar-title')
    expect(thread.props('toolsTo')).toBeUndefined()
  })
})
