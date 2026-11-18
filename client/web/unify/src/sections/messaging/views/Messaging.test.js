import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

// The page draws the conversation with its header as the topbar's title; the
// way to the conversation's details goes among the topbar's tools while the
// bar draws them, and stays in the conversation's own header while it does not.

const shell = vi.hoisted(() => ({ toolsShown: null, chat: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { ref: vueRef, reactive: vueReactive } = await import('vue')
  shell.toolsShown = vueRef(true)
  shell.chat = vueReactive({ activeRoomID: '10' })
  return {
    CMessagingThread: {
      name: 'CMessagingThread',
      props: ['roomID', 'headerTo', 'toolsTo'],
      template: '<div data-test-id="thread" />',
    },
    topbarToolsShown: shell.toolsShown,
    useChatStore: () => shell.chat,
  }
})
vi.mock('vue-router', () => ({
  useRoute: () => ({ params: { roomID: '10' } }),
  useRouter: () => ({ replace: vi.fn() }),
}))

import Messaging from './Messaging.vue'

describe('Messaging page', () => {
  // TL;DR: exactly one way to the details at every width: among the topbar's
  // tools while the bar draws them, else in the conversation's header.
  it("puts the way to the details among the topbar's tools only while the bar draws them", async () => {
    const w = mount(Messaging)
    const thread = () => w.findComponent({ name: 'CMessagingThread' })
    expect(thread().props('toolsTo')).toBe('#topbar-tools')
    expect(thread().props('headerTo')).toBe('#topbar-title')

    shell.toolsShown.value = false
    await nextTick()
    expect(thread().props('toolsTo')).toBe('')

    shell.toolsShown.value = true
    await nextTick()
    expect(thread().props('toolsTo')).toBe('#topbar-tools')
  })
})
