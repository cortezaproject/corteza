import { beforeEach, describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'

// The page draws the conversation with its header, ⓘ included, as the
// topbar's title, for whoever may read messages.

const shell = vi.hoisted(() => ({ chat: null, rbac: null, replace: null, route: null }))

vi.mock('@planetcrust/human-vue', async () => {
  const { reactive: vueReactive } = await import('vue')
  shell.chat = vueReactive({ activeRoomID: '10' })
  shell.rbac = vueReactive({ loaded: true, allowed: true })
  return {
    CMessagingThread: {
      name: 'CMessagingThread',
      props: ['roomID', 'headerTo', 'toolsTo', 'openAt'],
      emits: ['opened-at'],
      template: '<div data-test-id="thread" />',
    },
    useChatStore: () => shell.chat,
    useRBACStore: () => ({
      get loaded() {
        return shell.rbac.loaded
      },
      can: (res, op) => res === 'system/' && op === 'messaging-messages.read' && shell.rbac.allowed,
    }),
    useApplicationsStore: () => ({}),
  }
})
vi.mock('vue-router', () => ({
  useRoute: () => shell.route,
  useRouter: () => ({ replace: shell.replace }),
}))

import Messaging from './Messaging.vue'

describe('Messaging page', () => {
  beforeEach(() => {
    shell.replace = vi.fn()
    shell.route = { params: { roomID: '10' }, query: {} }
    shell.rbac.loaded = true
    shell.rbac.allowed = true
  })

  // TL;DR: the conversation's header, the way to its details with it, is the
  // topbar's title; nothing goes among the topbar's tools.
  it("draws the conversation's header, ⓘ with it, as the topbar's title", () => {
    const w = mount(Messaging)
    const thread = w.findComponent({ name: 'CMessagingThread' })
    expect(thread.props('roomID')).toBe('10')
    expect(thread.props('headerTo')).toBe('#topbar-title')
    expect(thread.props('toolsTo')).toBeUndefined()
    expect(shell.replace).not.toHaveBeenCalledWith(expect.objectContaining({ name: 'home' }))
  })

  // TL;DR: someone who may not read messages is sent Home with what was
  // refused, once their permissions are read, and sees no conversation.
  it('sends someone who may not read messages Home, once their permissions are read', async () => {
    shell.rbac.loaded = false
    shell.rbac.allowed = false
    const w = mount(Messaging)
    expect(w.findComponent({ name: 'CMessagingThread' }).exists()).toBe(false)
    expect(shell.replace).not.toHaveBeenCalledWith(expect.objectContaining({ name: 'home' }))

    shell.rbac.loaded = true
    await nextTick()
    expect(shell.replace).toHaveBeenCalledWith({ name: 'home', query: { denied: 'messaging' } })
    expect(w.findComponent({ name: 'CMessagingThread' }).exists()).toBe(false)
  })

  // TL;DR: a mention's link names a message: the conversation opens at it,
  // and once it has been shown the address forgets it.
  // Example: /messaging/10?message=55&tab=x → the thread opens at 55, then
  // the address is /messaging/10?tab=x.
  it('opens the conversation at the message the address names, then forgets it', async () => {
    shell.route = { params: { roomID: '10' }, query: { message: '55', tab: 'x' } }
    const w = mount(Messaging)
    const thread = w.findComponent({ name: 'CMessagingThread' })
    expect(thread.props('openAt')).toBe('55')

    thread.vm.$emit('opened-at', '54')
    expect(shell.replace).not.toHaveBeenCalled()
    thread.vm.$emit('opened-at', '55')
    expect(shell.replace).toHaveBeenCalledWith({
      name: 'messaging',
      params: { roomID: '10' },
      query: { tab: 'x' },
    })
  })

  it('opens at the newest message when the address names none', () => {
    const w = mount(Messaging)
    expect(w.findComponent({ name: 'CMessagingThread' }).props('openAt')).toBe('')
  })
})
