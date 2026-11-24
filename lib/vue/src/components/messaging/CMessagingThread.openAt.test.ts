import { afterEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, h, nextTick, reactive } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'
import { createI18n } from 'vue-i18n'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const i18n = () =>
  createI18n({ legacy: false, locale: 'en', missingWarn: false, fallbackWarn: false })

const message = (seq: number) => ({
  messageID: String(200 + seq),
  roomID: '11',
  seq,
  body: `<p>message ${seq}</p>`,
  createdBy: '3',
  createdAt: new Date().toISOString(),
})

// Private 11 holds four messages over two pages: 3 and 4 the latest, 1 and 2
// the page before.
const api = () => ({
  baseURL: '',
  chatRead: vi.fn(async () => ({})),
  chatMessageList: vi.fn(async ({ pageCursor }: any) =>
    pageCursor
      ? { set: [message(1), message(2)], filter: {} }
      : { set: [message(3), message(4)], filter: { nextPage: 'older' } },
  ),
})

const scrolled = vi.fn()
Element.prototype.scrollIntoView = scrolled
// jsdom has no CSS.escape; the IDs here need none
globalThis.CSS ??= { escape: (s: string) => s } as any

let host: any
function thread(given: Record<string, unknown>) {
  const props = reactive({ ...given })
  const $SystemAPI = api()
  const opened = vi.fn()
  const Host = defineComponent({
    setup: () => () =>
      h(WithConversations, { active: true }, () =>
        h(CMessagingThread, { ...props, 'onOpened-at': opened }),
      ),
  })
  host = mount(Host, {
    attachTo: document.body,
    global: { plugins: [createPinia(), i18n()], provide: { $SystemAPI } },
  })
  return { w: host, $SystemAPI, opened, props }
}

const settle = async () => {
  for (let i = 0; i < 4; i++) {
    await flushPromises()
    await nextTick()
  }
}

const flashed = (w: any) =>
  w.findAll('.is-flashed').map((r: any) => r.attributes('data-message-id'))

afterEach(() => {
  host?.unmount()
  scrolled.mockClear()
})

describe('CMessagingThread opened at a message', () => {
  // TL;DR: a thread asked to open at a message on an older page reads back
  // to it, centres it and lights it up, then says it has been shown.
  // Example: private 11 opened at 201 reads the page before its latest.
  it('reads back to the message, centres it and lights it up', async () => {
    const { w, $SystemAPI, opened } = thread({ roomID: '11', openAt: '201' })
    await settle()
    expect($SystemAPI.chatMessageList).toHaveBeenCalledTimes(2)
    expect($SystemAPI.chatMessageList).toHaveBeenLastCalledWith(
      expect.objectContaining({ roomID: '11', pageCursor: 'older' }),
    )
    expect(flashed(w)).toEqual(['201'])
    expect(scrolled).toHaveBeenCalledWith({ block: 'center', behavior: 'auto' })
    expect(opened).toHaveBeenCalledWith('201')
  })

  it('opens at the newest message, lighting nothing, when none is asked for', async () => {
    const { w, $SystemAPI, opened } = thread({ roomID: '11' })
    await settle()
    expect($SystemAPI.chatMessageList).toHaveBeenCalledTimes(1)
    expect(flashed(w)).toEqual([])
    expect(opened).not.toHaveBeenCalled()
  })

  // Example: 299 is in no page the room has; the thread stays at its newest
  // and still says it is done, so the address forgets it.
  it('stays at the newest message when the one asked for cannot be found', async () => {
    const { w, opened } = thread({ roomID: '11', openAt: '299' })
    await settle()
    expect(flashed(w)).toEqual([])
    expect(opened).toHaveBeenCalledWith('299')
  })

  it('goes to a message asked for while its room is already open', async () => {
    const { w, $SystemAPI, opened, props } = thread({ roomID: '10' })
    await settle()
    expect(flashed(w)).toEqual([])
    props.openAt = '101'
    await settle()
    expect($SystemAPI.chatMessageList).not.toHaveBeenCalled()
    expect(flashed(w)).toEqual(['101'])
    expect(opened).toHaveBeenCalledWith('101')
  })
})
