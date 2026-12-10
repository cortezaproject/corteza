import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest'
import { createApp, nextTick } from 'vue'
import { createPinia, setActivePinia } from 'pinia'
import {
  LAST_ROOM_KEY,
  mergeMessages,
  quoteOf,
  safeFileType,
  useChatStore,
  withReaction,
} from './useChatStore'

const ME = '1'
const OTHER = '2'

function storeWith(api: Record<string, any>) {
  const pinia = createPinia()
  const app = createApp({})
  app.provide('$SystemAPI', api)
  app.provide('$Auth', { user: { userID: ME } })
  app.use(pinia)
  setActivePinia(pinia)
  return app.runWithContext(() => useChatStore())
}

const room = (over: Record<string, any> = {}) => ({
  roomID: '10',
  kind: 'room',
  name: 'Launch',
  lastSeq: 2,
  lastReadSeq: 2,
  lastMessageID: '102',
  unread: 0,
  createdAt: '2026-11-16T10:00:00Z',
  ...over,
})

const message = (seq: number, createdBy = OTHER, over: Record<string, any> = {}) => ({
  messageID: String(100 + seq),
  roomID: '10',
  seq,
  body: `<p>message ${seq}</p>`,
  createdBy,
  createdAt: '2026-11-16T10:00:00Z',
  ...over,
})

const arrived = (m: any) => ({ '@type': 'chatMessage', '@value': { roomID: m.roomID, message: m } })

// A store with one room, its latest page loaded.
async function loaded(api: Record<string, any> = {}, rooms = [room()]) {
  const store = storeWith({
    chatRoomList: vi.fn(async () => ({ set: rooms })),
    chatMessageList: vi.fn(async () => ({
      set: [message(1), message(2)],
      filter: { nextPage: 'older' },
    })),
    chatRead: vi.fn(async () => ({})),
    ...api,
  })
  await store.loadRooms()
  await store.loadLatest('10')
  return store
}

// An error as the API client rejects with it: the server's meta type as `type`.
const apiError = (type: string) => Object.assign(new Error(type), { type })

describe('mergeMessages', () => {
  it('keeps each message once, oldest first, with one being sent last', () => {
    const pending = { messageID: 'pending-1', pending: true, body: 'x' }
    const merged = mergeMessages([message(2), pending], [message(1), message(2), message(3)])
    expect(merged.map(m => m.messageID)).toEqual(['101', '102', '103', 'pending-1'])
  })

  // TL;DR: a message that failed to send has no seq and stays last.
  // Example: an older page merging under 51–53 and a failed one leaves 1–3,
  // 51–53, then the failed one.
  it('keeps a message that failed to send last when an older page merges', () => {
    const failed = { messageID: 'pending-1', body: 'x', failed: true, pending: false }
    const merged = mergeMessages(
      [message(51), message(52), message(53), failed],
      [message(1), message(2), message(3)],
    )
    expect(merged.map(m => m.seq ?? m.messageID)).toEqual([1, 2, 3, 51, 52, 53, 'pending-1'])
  })
})

describe('useChatStore', () => {
  it('lists rooms most recently written first and counts the ones with unread messages', async () => {
    const store = await loaded({}, [
      room({ unread: 2 }),
      room({ roomID: '11', lastMessageID: '205', unread: 3 }),
      room({ roomID: '12', lastMessageID: '', unread: 0, createdAt: '2026-11-16T11:00:00Z' }),
    ])
    expect(store.sortedRooms.map(r => r.roomID)).toEqual(['11', '10', '12'])
    expect(store.unreadRooms).toBe(2)
  })

  // TL;DR: a muted room stays out of the count, and the person's choice for
  // a room is saved through the API.
  // Example: rooms with 2 and 3 unread, the second muted, count 1; muting the
  // first sends level "muted" with email on and leaves 0.
  it('leaves muted rooms out of what is unread and saves the choice', async () => {
    const chatNotifications = vi.fn(async (a: any) =>
      room({ unread: 2, notify: a.level, email: a.email }),
    )
    const store = await loaded({ chatNotifications }, [
      room({ unread: 2 }),
      room({ roomID: '11', lastMessageID: '205', unread: 3, notify: 'muted' }),
    ])
    expect(store.unreadRooms).toBe(1)

    await store.setNotifications('10', 'muted', true)
    expect(chatNotifications).toHaveBeenCalledWith({ roomID: '10', level: 'muted', email: true })
    expect(store.findRoom('10')?.notify).toBe('muted')
    expect(store.unreadRooms).toBe(0)
  })

  // TL;DR: a room marked unread counts once and is read by being opened
  // again.
  // Example: a read room marked unread makes the total 1; marking it read
  // sends its last seq and the total is 0.
  it('counts a room marked unread once until it is opened again', async () => {
    const chatMarkUnread = vi.fn(async () =>
      room({ lastSeq: 2, lastReadSeq: 2, markedUnread: true }),
    )
    const chatRead = vi.fn(async () => ({}))
    const store = await loaded({ chatMarkUnread, chatRead }, [room({ lastSeq: 2, lastReadSeq: 2 })])
    expect(store.unreadRooms).toBe(0)

    await store.markUnread('10')
    expect(store.unreadRooms).toBe(1)
    await store.markRead('10')
    expect(chatRead).toHaveBeenCalledWith({ roomID: '10', seq: 2 })
    expect(store.unreadRooms).toBe(0)
  })

  it('pages back through older messages until there are none', async () => {
    const chatMessageList = vi
      .fn()
      .mockResolvedValueOnce({ set: [message(3), message(4)], filter: { nextPage: 'older' } })
      .mockResolvedValueOnce({ set: [message(1), message(2)], filter: {} })
    const store = await loaded({ chatMessageList }, [room({ lastSeq: 4, lastReadSeq: 4 })])
    expect(store.thread('10').cursor).toBe('older')

    expect(await store.loadOlder('10')).toBe(true)
    expect(chatMessageList).toHaveBeenLastCalledWith({
      roomID: '10',
      limit: 50,
      pageCursor: 'older',
    })
    expect(store.thread('10').messages.map(m => m.seq)).toEqual([1, 2, 3, 4])
    expect(store.thread('10').cursor).toBe('')
    expect(await store.loadOlder('10')).toBe(false)
  })

  it('shows a posted message at once and settles it on the answer', async () => {
    let answer: (_m: any) => void = () => {}
    const chatMessageCreate = vi.fn(() => new Promise(resolve => (answer = resolve)))
    const store = await loaded({ chatMessageCreate })

    const posting = store.post('10', '  <p>hello</p>  ')
    const sending = store.thread('10').messages.at(-1)
    expect(sending).toMatchObject({ body: '<p>hello</p>', pending: true, createdBy: ME })

    // The server's own echo of it arrives first and is not shown twice.
    const sent = message(3, ME, { body: '<p>hello</p>' })
    store.handleRealtime(arrived(sent))
    answer(sent)
    await posting

    const shown = store.thread('10').messages
    expect(shown.map(m => m.messageID)).toEqual(['101', '102', '103'])
    expect(shown.some(m => m.pending)).toBe(false)
    expect(store.findRoom('10')).toMatchObject({ lastSeq: 3, lastReadSeq: 3, unread: 0 })
    expect(store.findRoom('10').lastMessage).toEqual(sent)
  })

  it('keeps a message that failed to send, marked, until it is discarded', async () => {
    const store = await loaded({
      chatMessageCreate: vi.fn(async () => {
        throw new Error('offline')
      }),
    })
    await expect(store.post('10', 'hello')).rejects.toThrow('offline')
    const failed = store.thread('10').messages.at(-1)
    expect(failed).toMatchObject({ failed: true, pending: false })

    store.discard('10', failed.messageID)
    expect(store.thread('10').messages).toHaveLength(2)
  })

  it('posts nothing for a blank message', async () => {
    const chatMessageCreate = vi.fn()
    const store = await loaded({ chatMessageCreate })
    await store.post('10', '   ')
    expect(chatMessageCreate).not.toHaveBeenCalled()
  })

  it("counts another person's message as unread while no screen shows the room", async () => {
    const chatRead = vi.fn(async () => ({}))
    const store = await loaded({ chatRead })
    expect(store.handleRealtime({ '@type': 'other' })).toBe(false)

    expect(store.handleRealtime(arrived(message(3)))).toBe(true)
    expect(store.thread('10').messages.at(-1).messageID).toBe('103')
    expect(store.findRoom('10')).toMatchObject({ lastSeq: 3, unread: 1 })
    expect(store.unreadRooms).toBe(1)
    expect(chatRead).not.toHaveBeenCalled()

    // The same message told twice counts once.
    store.handleRealtime(arrived(message(3)))
    expect(store.findRoom('10')?.unread).toBe(1)

    // A second message is one more in the room, and still one room.
    store.handleRealtime(arrived(message(4)))
    expect(store.findRoom('10')?.unread).toBe(2)
    expect(store.unreadRooms).toBe(1)
  })

  it('reads a message as it arrives in a room a screen shows', async () => {
    const chatRead = vi.fn(async () => ({}))
    const store = await loaded({ chatRead })
    const release = store.watch('10')

    store.handleRealtime(arrived(message(3)))
    expect(chatRead).toHaveBeenCalledWith({ roomID: '10', seq: 3 })
    expect(store.unreadRooms).toBe(0)

    release()
    store.handleRealtime(arrived(message(4)))
    expect(chatRead).toHaveBeenCalledTimes(1)
    expect(store.unreadRooms).toBe(1)
  })

  // TL;DR: an @Human answer lands in place, with no new seq; the server
  // counts it in answersUnread and has the room read again. On screen it is
  // read at once; away it shows as unread until the room is read.
  // Example: Launch read to 2, the answer on 2 lands: watched, chatRead is
  // sent and nothing shows; away, the room shows 1 until it is opened.
  it('reads an answer that lands in a room on screen, and counts it in one that is not', async () => {
    const landed = room({ unread: 1, answersUnread: 1 })
    const chatRead = vi.fn(async () => ({}))
    const chatRoomRead = vi.fn(async () => ({ ...landed }))
    const store = await loaded({ chatRead, chatRoomRead })

    const release = store.watch('10')
    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '10' } })
    await vi.waitFor(() => expect(chatRead).toHaveBeenCalledWith({ roomID: '10', seq: 2 }))
    expect(store.findRoom('10').unread).toBe(0)
    expect(store.findRoom('10').answersUnread).toBe(0)
    release()

    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '10' } })
    await vi.waitFor(() => expect(chatRoomRead).toHaveBeenCalledTimes(2))
    await new Promise(r => setTimeout(r, 0))
    expect(chatRead).toHaveBeenCalledTimes(1)
    expect(store.findRoom('10').unread).toBe(1)

    // a message after it adds to the answer, not over it
    store.handleRealtime(arrived(message(3)))
    expect(store.findRoom('10').unread).toBe(2)

    store.watch('10')
    expect(chatRead).toHaveBeenLastCalledWith({ roomID: '10', seq: 3 })
    expect(store.findRoom('10').unread).toBe(0)
  })

  describe('while the tab is hidden', () => {
    let state: DocumentVisibilityState = 'visible'
    const setVisibility = (next: DocumentVisibilityState) => {
      state = next
      document.dispatchEvent(new Event('visibilitychange'))
    }
    beforeEach(() => {
      state = 'visible'
      Object.defineProperty(document, 'visibilityState', {
        configurable: true,
        get: () => state,
      })
    })
    afterEach(() => {
      delete (document as any).visibilityState
    })

    it('does not read a room opened in a background tab until the tab shows', async () => {
      const chatRead = vi.fn(async () => ({}))
      const store = await loaded({ chatRead }, [room({ lastSeq: 3, lastReadSeq: 2, unread: 1 })])
      state = 'hidden'

      const release = store.watch('10')
      expect(chatRead).not.toHaveBeenCalled()
      expect(store.unreadRooms).toBe(1)

      setVisibility('visible')
      expect(chatRead).toHaveBeenCalledWith({ roomID: '10', seq: 3 })
      expect(store.unreadRooms).toBe(0)
      release()
    })

    it('reads a room opened in a visible tab at once', async () => {
      const chatRead = vi.fn(async () => ({}))
      const store = await loaded({ chatRead }, [room({ lastSeq: 3, lastReadSeq: 2, unread: 1 })])
      store.watch('10')
      expect(chatRead).toHaveBeenCalledWith({ roomID: '10', seq: 3 })
    })

    it('stops listening for the tab once no room is on screen', async () => {
      const chatRead = vi.fn(async () => ({}))
      const add = vi.spyOn(document, 'addEventListener')
      const remove = vi.spyOn(document, 'removeEventListener')
      const store = await loaded({ chatRead }, [room({ lastSeq: 3, lastReadSeq: 2, unread: 1 })])
      state = 'hidden'

      const one = store.watch('10')
      const two = store.watch('10')
      expect(add.mock.calls.filter(c => c[0] === 'visibilitychange')).toHaveLength(1)
      one()
      expect(remove.mock.calls.filter(c => c[0] === 'visibilitychange')).toHaveLength(0)
      two()
      expect(remove.mock.calls.filter(c => c[0] === 'visibilitychange')).toHaveLength(1)

      setVisibility('visible')
      expect(chatRead).not.toHaveBeenCalled()
      add.mockRestore()
      remove.mockRestore()
    })
  })

  it('reads the latest page again when a message was missed', async () => {
    const chatMessageList = vi.fn(async () => ({
      set: [message(1), message(2)],
      filter: {},
    }))
    const store = await loaded({ chatMessageList })
    chatMessageList.mockClear()

    store.handleRealtime(arrived(message(5)))
    expect(chatMessageList).toHaveBeenCalledWith({ roomID: '10', limit: 50 })
  })

  // TL;DR: a message the thread does not hold is shown whatever its seq; the
  // room's markers alone never move back.
  // Example: the person's 4 is answered before the other person's 3 arrives;
  // the thread shows 1–5 and the room stays at 5.
  it("shows another person's message that arrives after the person's own later one", async () => {
    let answer: (_m: any) => void = () => {}
    const store = await loaded({
      chatMessageCreate: vi.fn(() => new Promise(resolve => (answer = resolve))),
    })
    const posting = store.post('10', '<p>mine</p>')
    answer(message(4, ME))
    await posting

    store.handleRealtime(arrived(message(3)))
    expect(store.findRoom('10')).toMatchObject({ lastSeq: 4, lastMessageID: '104' })
    store.handleRealtime(arrived(message(4, ME)))
    store.handleRealtime(arrived(message(5)))
    expect(store.thread('10').messages.map(m => m.seq)).toEqual([1, 2, 3, 4, 5])
    expect(store.findRoom('10')).toMatchObject({ lastSeq: 5, lastMessageID: '105' })
  })

  // TL;DR: the person's message sent from another device while one is being
  // sent here is shown; only the echo of the one sent here is not doubled.
  it("shows the person's message from elsewhere while one of theirs is being sent here", async () => {
    let answer: (_m: any) => void = () => {}
    const store = await loaded({
      chatMessageCreate: vi.fn(() => new Promise(resolve => (answer = resolve))),
    })
    const posting = store.post('10', '<p>here</p>')
    store.handleRealtime(arrived(message(3, ME)))
    answer(message(4, ME))
    await posting
    store.handleRealtime(arrived(message(4, ME)))
    expect(store.thread('10').messages.map(m => m.messageID)).toEqual(['101', '102', '103', '104'])
  })

  // TL;DR: a message that arrives while the room's first page is on the way
  // is kept and merged when the page lands.
  it('keeps a message that arrives before the first page lands', async () => {
    let land: (_v: any) => void = () => {}
    const store = storeWith({
      chatRoomList: vi.fn(async () => ({ set: [room()] })),
      chatMessageList: vi.fn(() => new Promise(resolve => (land = resolve))),
      chatRead: vi.fn(async () => ({})),
    })
    await store.loadRooms()
    const loading = store.loadLatest('10')
    store.handleRealtime(arrived(message(3)))
    land({ set: [message(1), message(2)], filter: {} })
    await loading
    expect(store.thread('10').messages.map(m => m.seq)).toEqual([1, 2, 3])
    expect(store.findRoom('10')).toMatchObject({ lastSeq: 3, unread: 1 })
  })

  // TL;DR: a missed message noticed while an older page loads is read again
  // once that load ends.
  it('reads the latest page again after an older page that was loading when a gap showed', async () => {
    let land: (_v: any) => void = () => {}
    const chatMessageList = vi.fn(async (q: any) => {
      if (q.pageCursor) return new Promise(resolve => (land = resolve))
      return { set: [message(1), message(2)], filter: { nextPage: 'older' } }
    })
    const store = await loaded({ chatMessageList })
    const older = store.loadOlder('10')
    chatMessageList.mockImplementationOnce(async () => ({
      set: [message(2), message(3), message(4)],
      filter: { nextPage: 'older' },
    }))

    store.handleRealtime(arrived(message(4)))
    expect(chatMessageList).toHaveBeenCalledTimes(2)
    land({ set: [], filter: {} })
    await older
    await vi.waitFor(() => expect(chatMessageList).toHaveBeenCalledTimes(3))
    await vi.waitFor(() =>
      expect(store.thread('10').messages.map(m => m.seq)).toEqual([1, 2, 3, 4]),
    )
    expect(chatMessageList).toHaveBeenLastCalledWith({ roomID: '10', limit: 50 })
  })

  it('follows a read mark made on another screen', async () => {
    const store = await loaded({}, [room({ lastSeq: 5, lastReadSeq: 2, unread: 3 })])
    store.handleRealtime({ '@type': 'chatRead', '@value': { roomID: '10', lastReadSeq: 4 } })
    expect(store.findRoom('10')).toMatchObject({ lastReadSeq: 4, unread: 1 })

    // A mark behind the one held changes nothing.
    store.handleRealtime({ '@type': 'chatRead', '@value': { roomID: '10', lastReadSeq: 3 } })
    expect(store.findRoom('10').unread).toBe(1)
  })

  it("moves another person's receipt as they read and as they write", async () => {
    const members = [
      { userID: ME, lastReadSeq: 2 },
      { userID: OTHER, lastReadSeq: 1 },
    ]
    const store = await loaded({}, [room({ readReceipts: true, members })])
    const theirs = () => store.findRoom('10').members.find((m: any) => m.userID === OTHER)

    store.handleRealtime({
      '@type': 'chatRead',
      '@value': { roomID: '10', userID: OTHER, lastReadSeq: 2, lastReadAt: '2026-11-21T10:52:00Z' },
    })
    expect(theirs().lastReadSeq).toBe(2)
    expect(theirs().lastReadAt).toBe('2026-11-21T10:52:00Z')
    expect(store.findRoom('10')).toMatchObject({ lastReadSeq: 2, unread: 0 })

    // never back
    store.handleRealtime({
      '@type': 'chatRead',
      '@value': { roomID: '10', userID: OTHER, lastReadSeq: 1, lastReadAt: '2026-11-21T11:00:00Z' },
    })
    expect(theirs().lastReadSeq).toBe(2)
    expect(theirs().lastReadAt).toBe('2026-11-21T10:52:00Z')

    // whoever writes a message has read up to it
    const written = message(3)
    store.handleRealtime(arrived(written))
    expect(theirs().lastReadSeq).toBe(3)
    expect(theirs().lastReadAt).toBe(written.createdAt || expect.any(String))
  })

  it('moves nobody while the room hides read receipts', async () => {
    const members = [
      { userID: ME, lastReadSeq: 2 },
      { userID: OTHER, lastReadSeq: 0 },
    ]
    const store = await loaded({}, [room({ readReceipts: false, members })])
    store.handleRealtime(arrived(message(3)))
    expect(store.findRoom('10').members[1].lastReadSeq).toBe(0)
  })

  it('takes in a room the person was added to, and lets go of one they left', async () => {
    const chatRoomRead = vi
      .fn()
      .mockResolvedValueOnce(room({ roomID: '11', name: 'Hiring' }))
      .mockRejectedValueOnce(apiError('notAMember'))
    const store = await loaded({ chatRoomRead })
    store.activeRoomID = '11'

    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '11' } })
    await vi.waitFor(() => expect(store.findRoom('11')?.name).toBe('Hiring'))

    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '11' } })
    await vi.waitFor(() => expect(store.findRoom('11')).toBeUndefined())
    expect(store.activeRoomID).toBe('')
  })

  it('lets go of a room the server no longer finds', async () => {
    const chatRoomRead = vi.fn(async () => {
      throw apiError('notFound')
    })
    const store = await loaded({ chatRoomRead })
    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '10' } })
    await vi.waitFor(() => expect(store.findRoom('10')).toBeUndefined())
    expect(store.threads['10']).toBeUndefined()
  })

  // TL;DR: only "gone" or "not a member" lets a room go; a network or server
  // failure re-reading it keeps it, its messages and its place as the active one.
  it('keeps a room it failed to read again for any other reason', async () => {
    const chatRoomRead = vi
      .fn()
      .mockRejectedValueOnce(new Error('Network Error'))
      .mockRejectedValueOnce(apiError('internal'))
    const store = await loaded({ chatRoomRead })
    store.activeRoomID = '10'

    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '10' } })
    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '10' } })
    await vi.waitFor(() => expect(chatRoomRead).toHaveBeenCalledTimes(2))
    await new Promise(r => setTimeout(r, 0))
    expect(store.findRoom('10')).toBeDefined()
    expect(store.activeRoomID).toBe('10')
    expect(store.thread('10').messages.map(m => m.seq)).toEqual([1, 2])
  })

  // TL;DR: a role given is the room as the server returns it.
  // Example: making person 2 a moderator stores the room with them as one.
  it('gives a person a role and keeps the room the server returns', async () => {
    const chatMemberRole = vi.fn(async ({ roomID, userID, role }: any) => ({
      roomID,
      kind: 'room',
      name: 'Desk',
      members: [
        { roomID, userID: ME, role: 'owner' },
        { roomID, userID, role },
      ],
    }))
    const store = await loaded({ chatMemberRole })
    await store.setMemberRole('10', '2', 'moderator')
    expect(chatMemberRole).toHaveBeenCalledWith({ roomID: '10', userID: '2', role: 'moderator' })
    expect(store.findRoom('10')?.members?.find((m: any) => m.userID === '2')?.role).toBe(
      'moderator',
    )
  })

  it('drops a room the person leaves', async () => {
    const chatMemberRemove = vi.fn(async () => ({}))
    const store = await loaded({ chatMemberRemove })
    store.activeRoomID = '10'
    await store.removeMember('10', ME)
    expect(chatMemberRemove).toHaveBeenCalledWith({ roomID: '10', userID: ME })
    expect(store.rooms).toEqual([])
    expect(store.activeRoomID).toBe('')
  })

  it('drops a private conversation the person closes', async () => {
    const chatClose = vi.fn(async () => ({}))
    const store = await loaded({ chatClose }, [room({ kind: 'direct', name: '' })])
    store.activeRoomID = '10'
    await store.closeRoom('10')
    expect(chatClose).toHaveBeenCalledWith({ roomID: '10' })
    expect(store.rooms).toEqual([])
    expect(store.activeRoomID).toBe('')
  })

  it('drops a conversation closed on another screen, and takes it back once it reopens', async () => {
    const chatRoomRead = vi.fn(async () => room({ kind: 'direct', name: '', closed: true }))
    const store = await loaded({ chatRoomRead }, [room({ kind: 'direct', name: '' })])
    store.handleRealtime({ '@type': 'chatRoom', '@value': { roomID: '10' } })
    await vi.waitFor(() => expect(store.rooms).toEqual([]))

    chatRoomRead.mockResolvedValueOnce(room({ kind: 'direct', name: '', lastSeq: 3 }))
    store.handleRealtime(arrived(message(3)))
    await vi.waitFor(() => expect(store.findRoom('10')?.lastSeq).toBe(3))
  })

  it('catches up on rooms and open conversations when the connection returns', async () => {
    const chatRoomList = vi.fn(async () => ({ set: [room()] }))
    const chatMessageList = vi.fn(async () => ({ set: [message(1), message(2)], filter: {} }))
    const store = await loaded({ chatRoomList, chatMessageList })
    chatRoomList.mockResolvedValueOnce({
      set: [room({ lastSeq: 3, lastMessageID: '103', unread: 1 })],
    })
    chatMessageList.mockResolvedValueOnce({ set: [message(2), message(3)], filter: {} })

    await store.resync()
    expect(store.unreadRooms).toBe(1)
    expect(store.thread('10').messages.map(m => m.messageID)).toEqual(['101', '102', '103'])
  })

  // TL;DR: when more than a page came while away, the thread starts again
  // from the latest page and its cursor, so paging back reads what came
  // between; a message of the person's that failed to send stays.
  // Example: 51–100 held, 171–220 latest; paging back asks for the page
  // before 171 and gets 121–170.
  it('starts over from the latest page when it does not reach what is held', async () => {
    const page = (from: number) => Array.from({ length: 50 }, (_, i) => message(from + i))
    const chatMessageList = vi
      .fn()
      .mockResolvedValueOnce({ set: page(51), filter: { nextPage: 'before-51' } })
      .mockResolvedValueOnce({ set: page(171), filter: { nextPage: 'before-171' } })
      .mockResolvedValueOnce({ set: page(121), filter: { nextPage: 'before-121' } })
    const store = await loaded({ chatMessageList }, [room({ lastSeq: 100, lastReadSeq: 100 })])
    const failed = { messageID: 'pending-9', body: 'x', failed: true, pending: false }
    store.thread('10').messages.push(failed)

    await store.resync()
    const th = store.thread('10')
    expect(th.messages.map(m => m.seq)).toEqual([...page(171).map(m => m.seq), undefined])
    expect(th.messages.at(-1)).toMatchObject({ messageID: 'pending-9', failed: true })
    expect(th.cursor).toBe('before-171')

    await store.loadOlder('10')
    expect(chatMessageList).toHaveBeenLastCalledWith({
      roomID: '10',
      limit: 50,
      pageCursor: 'before-171',
    })
    const seqs = th.messages.filter(m => m.seq).map(m => m.seq)
    expect(seqs).toEqual(Array.from({ length: 100 }, (_, i) => 121 + i))
  })

  it('does not catch up before the rooms were ever read', async () => {
    const chatRoomList = vi.fn(async () => ({ set: [] }))
    const store = storeWith({ chatRoomList })
    await store.resync()
    expect(chatRoomList).not.toHaveBeenCalled()
  })

  describe('replies', () => {
    it('posts a reply with what it answers quoted at once and after', async () => {
      const chatMessageCreate = vi.fn(async () => message(3, ME, { meta: { replyTo: '101' } }))
      const store = await loaded({ chatMessageCreate })
      const sending = store.post('10', ' <p>Read it</p> ', [], '101')
      const pending = store.thread('10').messages.at(-1)
      expect(pending.quote).toMatchObject({
        messageID: '101',
        createdBy: OTHER,
        body: '<p>message 1</p>',
      })
      await sending
      expect(chatMessageCreate).toHaveBeenCalledWith({
        roomID: '10',
        body: '<p>Read it</p>',
        attachmentID: [],
        replyTo: '101',
      })
      expect(store.thread('10').messages.at(-1)).toMatchObject({
        messageID: '103',
        quote: { messageID: '101' },
      })
    })

    it('takes a quote that arrives with a message', async () => {
      const store = await loaded()
      store.handleRealtime({
        '@type': 'chatMessage',
        '@value': { roomID: '10', message: message(3), quote: { messageID: '101', body: 'x' } },
      })
      expect(store.thread('10').messages.at(-1).quote).toEqual({ messageID: '101', body: 'x' })
    })

    it('quotes the original as it is now, edited or deleted', async () => {
      const store = await loaded()
      store.handleRealtime({
        '@type': 'chatMessage',
        '@value': { roomID: '10', message: message(3), quote: quoteOf(message(1)) },
      })
      const change = (m: any) =>
        store.handleRealtime({
          '@type': 'chatMessageChanged',
          '@value': { roomID: '10', message: m },
        })
      change(message(1, OTHER, { body: '<p>v2</p>', updatedAt: '2026-11-16T10:05:00Z' }))
      expect(store.thread('10').messages.at(-1).quote.body).toBe('<p>v2</p>')
      change(message(1, OTHER, { body: '', deletedAt: '2026-11-16T10:06:00Z' }))
      expect(store.thread('10').messages.at(-1).quote).toMatchObject({ deleted: true, body: '' })

      // an edit of the reply itself keeps its quote
      change(message(3, OTHER, { body: '<p>edited</p>', updatedAt: '2026-11-16T10:07:00Z' }))
      expect(store.thread('10').messages.at(-1).quote.deleted).toBe(true)
    })

    it('pages back until the original is held, and no further', async () => {
      const chatMessageList = vi
        .fn()
        .mockResolvedValueOnce({ set: [message(1), message(2)], filter: { nextPage: 'older' } })
        .mockResolvedValueOnce({
          set: [message(0, OTHER, { messageID: '90' })],
          filter: { nextPage: 'older2' },
        })
        .mockResolvedValueOnce({
          set: [message(0, OTHER, { messageID: '80' })],
          filter: { nextPage: 'older3' },
        })
      const store = await loaded({ chatMessageList })
      expect(await store.loadUntil('10', '90')).toBe(true)
      expect(chatMessageList).toHaveBeenCalledTimes(2)
      expect(await store.loadUntil('10', '90')).toBe(true)
      expect(chatMessageList).toHaveBeenCalledTimes(2)
    })
  })

  describe('editing and deleting', () => {
    const changed = (m: any) => ({
      '@type': 'chatMessageChanged',
      '@value': { roomID: m.roomID, message: m },
    })
    const edited = message(2, ME, { body: '<p>fixed</p>', updatedAt: '2026-11-16T10:05:00Z' })
    const deleted = message(2, ME, { body: '', deletedAt: '2026-11-16T10:06:00Z' })

    it("edits a message in its place and as the room's last", async () => {
      const chatMessageUpdate = vi.fn(async () => edited)
      const store = await loaded({ chatMessageUpdate })
      store.findRoom('10').lastMessage = message(2, ME)

      await store.editMessage('10', '102', '  <p>fixed</p> ')
      expect(chatMessageUpdate).toHaveBeenCalledWith({
        roomID: '10',
        messageID: '102',
        body: '<p>fixed</p>',
      })
      expect(store.thread('10').messages.map(m => m.body)).toEqual([
        '<p>message 1</p>',
        '<p>fixed</p>',
      ])
      expect(store.findRoom('10').lastMessage).toEqual(edited)
    })

    it('sends no edit that leaves a message blank', async () => {
      const chatMessageUpdate = vi.fn()
      const store = await loaded({ chatMessageUpdate })
      await store.editMessage('10', '102', '   ')
      expect(chatMessageUpdate).not.toHaveBeenCalled()
    })

    it('keeps a deleted message in its place, without its text', async () => {
      const chatMessageDelete = vi.fn(async () => deleted)
      const store = await loaded({ chatMessageDelete })
      await store.deleteMessage('10', '102')
      expect(chatMessageDelete).toHaveBeenCalledWith({ roomID: '10', messageID: '102' })
      const shown = store.thread('10').messages
      expect(shown).toHaveLength(2)
      expect(shown[1]).toMatchObject({ messageID: '102', body: '', deletedAt: deleted.deletedAt })
    })

    it("shows another person's edit and delete as they happen, counting nothing unread", async () => {
      const store = await loaded({}, [room({ lastMessage: message(2) })])
      const theirs = message(2, OTHER, {
        body: '<p>theirs, fixed</p>',
        updatedAt: '2026-11-16T10:05:00Z',
      })

      expect(store.handleRealtime(changed(theirs))).toBe(true)
      expect(store.thread('10').messages[1].body).toBe('<p>theirs, fixed</p>')
      expect(store.findRoom('10').lastMessage).toEqual(theirs)
      expect(store.unreadRooms).toBe(0)

      const gone = message(2, OTHER, { body: '', deletedAt: '2026-11-16T10:06:00Z' })
      store.handleRealtime(changed(gone))
      expect(store.thread('10').messages[1].deletedAt).toBe(gone.deletedAt)
      expect(store.findRoom('10').lastMessage).toEqual(gone)
      expect(store.findRoom('10')).toMatchObject({ lastSeq: 2, unread: 0 })
    })

    it('never brings a deleted message back, nor an older edit over a newer one', async () => {
      const store = await loaded()
      store.handleRealtime(changed(edited))
      store.handleRealtime(
        changed(message(2, ME, { body: '<p>older</p>', updatedAt: '2026-11-16T10:01:00Z' })),
      )
      expect(store.thread('10').messages[1].body).toBe('<p>fixed</p>')

      store.handleRealtime(changed(deleted))
      store.handleRealtime(changed(edited))
      expect(store.thread('10').messages[1]).toMatchObject({
        body: '',
        deletedAt: deleted.deletedAt,
      })
    })

    it('takes a later edit whose time is written with more digits', async () => {
      const store = await loaded()
      store.handleRealtime(
        changed(message(2, ME, { body: '<p>first</p>', updatedAt: '2026-11-16T10:05:05.12Z' })),
      )
      store.handleRealtime(
        changed(message(2, ME, { body: '<p>second</p>', updatedAt: '2026-11-16T10:05:05.123Z' })),
      )
      expect(store.thread('10').messages[1].body).toBe('<p>second</p>')
    })

    it('changes nothing for a message the screen does not hold', async () => {
      const store = await loaded()
      store.handleRealtime(changed(message(9, OTHER, { body: '<p>far back</p>', updatedAt: 'x' })))
      expect(store.thread('10').messages.map(m => m.messageID)).toEqual(['101', '102'])
    })
  })

  describe('reactions', () => {
    const reacted = (messageID: string, reactions: any[]) => ({
      '@type': 'chatReactions',
      '@value': { roomID: '10', messageID, reactions },
    })
    const held = (store: any, messageID: string) =>
      store.threads['10'].messages.find((m: any) => m.messageID === messageID)

    it("puts an emoji on at once and takes the server's answer", async () => {
      let settle: (v: any) => void = () => {}
      const chatReactionAdd = vi.fn(() => new Promise(r => (settle = r)))
      const store = await loaded({ chatReactionAdd })

      const going = store.react('10', '102', '🎉')
      expect(held(store, '102').reactions).toEqual([{ emoji: '🎉', userIDs: [ME] }])
      expect(chatReactionAdd).toHaveBeenCalledWith({ roomID: '10', messageID: '102', emoji: '🎉' })

      settle([{ emoji: '🎉', userIDs: [OTHER, ME] }])
      await going
      expect(held(store, '102').reactions).toEqual([{ emoji: '🎉', userIDs: [OTHER, ME] }])
    })

    it('undoes a reaction the server refuses', async () => {
      const store = await loaded({
        chatReactionRemove: vi.fn(async () => {
          throw new Error('refused')
        }),
      })
      store.threads['10'].messages[1].reactions = [{ emoji: '👍', userIDs: [ME, OTHER] }]

      await expect(store.unreact('10', '102', '👍')).rejects.toThrow('refused')
      expect(held(store, '102').reactions).toEqual([{ emoji: '👍', userIDs: [ME, OTHER] }])
    })

    it("shows another person's reaction as it happens, counting nothing unread", async () => {
      const store = await loaded()
      const before = { ...store.findRoom('10') }

      expect(store.handleRealtime(reacted('101', [{ emoji: '👀', userIDs: [OTHER] }]))).toBe(true)
      expect(held(store, '101').reactions).toEqual([{ emoji: '👀', userIDs: [OTHER] }])
      expect(store.findRoom('10')).toEqual(before)
      expect(store.unreadRooms).toBe(0)
    })

    it('keeps the emoji through an edit and drops them with a delete', async () => {
      const store = await loaded()
      store.handleRealtime(reacted('102', [{ emoji: '👍', userIDs: [OTHER] }]))

      store.handleRealtime({
        '@type': 'chatMessageChanged',
        '@value': {
          roomID: '10',
          message: message(2, OTHER, { body: '<p>new</p>', updatedAt: '2026-11-16T11:00:00Z' }),
        },
      })
      expect(held(store, '102').reactions).toEqual([{ emoji: '👍', userIDs: [OTHER] }])

      store.handleRealtime({
        '@type': 'chatMessageChanged',
        '@value': {
          roomID: '10',
          message: message(2, OTHER, { body: '', deletedAt: '2026-11-16T12:00:00Z' }),
        },
      })
      expect(held(store, '102').reactions).toEqual([])
      store.handleRealtime(reacted('102', [{ emoji: '👍', userIDs: [OTHER] }]))
      expect(held(store, '102').reactions).toEqual([])
    })

    it('reacts to nothing that is pending, failed, deleted or not held', async () => {
      const chatReactionAdd = vi.fn(async () => [])
      const store = await loaded({ chatReactionAdd })
      store.threads['10'].messages.push({ messageID: 'pending-1', pending: true })
      store.threads['10'].messages[0].deletedAt = '2026-11-16T12:00:00Z'

      await store.react('10', 'pending-1', '👍')
      await store.react('10', '101', '👍')
      await store.react('10', '999', '👍')
      await store.react('11', '102', '👍')
      expect(chatReactionAdd).not.toHaveBeenCalled()
    })
  })

  describe('withReaction', () => {
    it('adds a person to an emoji once, and a new emoji last', () => {
      const g = [{ emoji: '👍', userIDs: ['2'] }]
      expect(withReaction(g, '👍', '1', true)).toEqual([{ emoji: '👍', userIDs: ['2', '1'] }])
      expect(withReaction(g, '👍', '2', true)).toEqual(g)
      expect(withReaction(g, '🎉', '1', true)).toEqual([...g, { emoji: '🎉', userIDs: ['1'] }])
      expect(g).toEqual([{ emoji: '👍', userIDs: ['2'] }])
    })

    it('takes a person off, and the emoji with its last person', () => {
      const g = [
        { emoji: '👍', userIDs: ['1', '2'] },
        { emoji: '🎉', userIDs: ['1'] },
      ]
      expect(withReaction(g, '👍', '1', false)).toEqual([
        { emoji: '👍', userIDs: ['2'] },
        { emoji: '🎉', userIDs: ['1'] },
      ])
      expect(withReaction(g, '🎉', '1', false)).toEqual([{ emoji: '👍', userIDs: ['1', '2'] }])
      expect(withReaction(g, '👀', '1', false)).toEqual(g)
    })
  })

  it('creates a room with its tile, and never gives one to a private conversation', async () => {
    const chatRoomCreate = vi.fn(async (a: any) => room({ roomID: '11', ...a }))
    const store = await loaded({ chatRoomCreate })
    await store.createRoom('room', 'Launch', ['2'], 'pi pi-bell', 'amber')
    expect(chatRoomCreate).toHaveBeenLastCalledWith({
      kind: 'room',
      name: 'Launch',
      userID: ['2'],
      icon: 'pi pi-bell',
      color: 'amber',
    })
    await store.createRoom('direct', '', ['2'], 'pi pi-bell', 'amber')
    expect(chatRoomCreate).toHaveBeenLastCalledWith({ kind: 'direct', name: '', userID: ['2'] })
  })

  it("sets a room's name and tile together, and takes the room's new view", async () => {
    const chatRoomUpdate = vi.fn(async () =>
      room({ name: 'Launch!', meta: { icon: 'pi pi-bell' } }),
    )
    const store = await loaded({ chatRoomUpdate })
    await store.updateRoom('10', 'Launch!', 'pi pi-bell', '')
    expect(chatRoomUpdate).toHaveBeenCalledWith({
      roomID: '10',
      name: 'Launch!',
      icon: 'pi pi-bell',
      color: '',
    })
    expect(store.findRoom('10').meta.icon).toBe('pi pi-bell')
  })

  describe('files', () => {
    const pdf = { attachmentID: '501', name: 'offer.pdf', size: 20, mimetype: 'application/pdf' }
    const png = {
      attachmentID: '502',
      name: 'b.png',
      size: 20,
      mimetype: 'image/png',
      preview: true,
    }

    it('sends a message with its files, and a files-only message', async () => {
      const chatMessageCreate = vi.fn(async (a: any) =>
        message(3, ME, { body: a.body, meta: { attachments: [pdf] } }),
      )
      const store = await loaded({ chatMessageCreate })
      await store.post('10', '', [pdf])
      expect(chatMessageCreate).toHaveBeenCalledWith({
        roomID: '10',
        body: '',
        attachmentID: ['501'],
      })
      expect(store.threads['10'].messages.at(-1).meta.attachments[0].name).toBe('offer.pdf')
    })

    it('uploads a file as multipart to the room, and hears its progress', async () => {
      const post = vi.fn(async (_url: string, _fd: any, cfg: any) => {
        cfg.onUploadProgress({ loaded: 5, total: 10 })
        return { data: { response: pdf } }
      })
      const store = await loaded({
        api: () => ({ post }),
        chatAttachmentUploadEndpoint: ({ roomID }: any) => `/chat/rooms/${roomID}/attachments`,
      })
      const heard: number[] = []
      const att = await store.upload('10', new File(['x'], 'offer.pdf'), s => heard.push(s))
      expect(att.attachmentID).toBe('501')
      expect(post.mock.calls[0][0]).toBe('/chat/rooms/10/attachments')
      expect(post.mock.calls[0][1]).toBeInstanceOf(FormData)
      expect(post.mock.calls[0][2].headers['Content-Type']).toBeUndefined()
      expect(heard).toEqual([0.5])
    })

    it('fetches a file with the sign-in once and holds it as an object URL', async () => {
      const get = vi.fn(async () => ({ data: new Blob(['png'], { type: 'image/png' }) }))
      const createObjectURL = vi.fn(() => 'blob:local/1')
      vi.stubGlobal('URL', Object.assign(URL, { createObjectURL }))
      const store = await loaded({
        api: () => ({ get }),
        chatAttachmentPreviewEndpoint: ({ roomID, attachmentID }: any) =>
          `/chat/rooms/${roomID}/attachments/${attachmentID}/preview`,
      })
      expect(await store.fileURL('10', png, true)).toBe('blob:local/1')
      expect(await store.fileURL('10', png, true)).toBe('blob:local/1')
      expect(get).toHaveBeenCalledTimes(1)
      expect(get.mock.calls[0][0]).toBe('/chat/rooms/10/attachments/502/preview')
      expect((get.mock.calls[0] as any)[1].responseType).toBe('blob')
      vi.unstubAllGlobals()
    })

    it('lets go of every object URL on reset, the pictures sent from this device included', async () => {
      const get = vi.fn(async () => ({ data: new Blob(['png'], { type: 'image/png' }) }))
      const createObjectURL = vi.fn(() => 'blob:local/1')
      const revokeObjectURL = vi.fn()
      const held = { createObjectURL: URL.createObjectURL, revokeObjectURL: URL.revokeObjectURL }
      Object.assign(URL, { createObjectURL, revokeObjectURL })
      const store = await loaded({
        api: () => ({ get }),
        chatAttachmentPreviewEndpoint: () => '/p',
        chatMessageCreate: vi.fn(async () => message(3, ME, { meta: { attachments: [png] } })),
      })
      await store.fileURL('10', png, true)
      await store.post('10', '', [{ ...png, localURL: 'blob:local/sent' }])

      store.reset()
      await Promise.resolve()
      await Promise.resolve()
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:local/1')
      expect(revokeObjectURL).toHaveBeenCalledWith('blob:local/sent')
      expect(store.rooms).toEqual([])
      Object.assign(URL, held)
    })

    it('fetches again after a refusal, which comes back as JSON', async () => {
      const get = vi
        .fn()
        .mockResolvedValueOnce({ data: new Blob(['{"error":{}}'], { type: 'application/json' }) })
        .mockResolvedValueOnce({ data: new Blob(['png'], { type: 'image/png' }) })
      const store = await loaded({
        api: () => ({ get }),
        chatAttachmentPreviewEndpoint: () => '/p',
      })
      await expect(store.fileURL('10', png, true)).rejects.toThrow()
      await store.fileURL('10', png, true)
      expect(get).toHaveBeenCalledTimes(2)
    })

    it('holds pictures and PDFs as themselves; everything else as bytes to save', () => {
      expect(safeFileType(png)).toBe('image/png')
      expect(safeFileType(png, true)).toBe('image/jpeg')
      expect(safeFileType({ ...png, mimetype: 'image/gif' }, true)).toBe('image/gif')
      expect(safeFileType({ name: 'x.html', mimetype: 'text/html' })).toBe(
        'application/octet-stream',
      )
      expect(safeFileType({ name: 'x.svg', mimetype: 'image/svg+xml' })).toBe(
        'application/octet-stream',
      )
      expect(safeFileType({ name: 'x.pdf', mimetype: 'application/pdf' })).toBe('application/pdf')
    })
  })
})

describe('naming links', () => {
  const settle = () =>
    new Promise(resolve => setTimeout(resolve, 0)).then(() => new Promise(r => setTimeout(r, 0)))

  it('asks once per link, 50 at a time, and keeps what the server named', async () => {
    const chatLinks = vi.fn(async ({ links }: any) => ({
      set: links.map((url: string) => ({
        url,
        kind: 'compose:record',
        readable: true,
        label: `name of ${url}`,
      })),
    }))
    const store = storeWith({ chatLinks })
    const hrefs = Array.from(
      { length: 60 },
      (_, i) => `https://h.example/compose/namespace/crm/pages/1/records/${i + 1}`,
    )

    store.nameLinks(hrefs)
    store.nameLinks(hrefs.slice(0, 5))
    await settle()

    expect(chatLinks).toHaveBeenCalledTimes(2)
    expect(chatLinks.mock.calls[0][0].links).toHaveLength(50)
    expect(chatLinks.mock.calls[1][0].links).toHaveLength(10)
    expect(store.linkPreview(hrefs[59])?.label).toBe(`name of ${hrefs[59]}`)

    store.nameLinks(hrefs)
    await settle()
    expect(chatLinks).toHaveBeenCalledTimes(2)
  })

  it('asks again for links a failed call left unnamed', async () => {
    const chatLinks = vi
      .fn()
      .mockRejectedValueOnce(new Error('down'))
      .mockResolvedValue({
        set: [{ url: 'https://h.example/projects/1', kind: 'system:project', readable: false }],
      })
    const store = storeWith({ chatLinks })

    store.nameLinks(['https://h.example/projects/1'])
    await settle()
    expect(store.linkPreview('https://h.example/projects/1')).toBeUndefined()

    store.nameLinks(['https://h.example/projects/1'])
    await settle()
    expect(store.linkPreview('https://h.example/projects/1')?.kind).toBe('system:project')
  })
})

describe('the conversation to start on', () => {
  beforeEach(() => localStorage.clear())

  const rooms = () => [
    room({ roomID: '10', name: 'Launch', lastMessageID: '102' }),
    room({ roomID: '11', name: 'Hiring', lastMessageID: '305' }),
    room({ roomID: '12', kind: 'direct', name: '', lastMessageID: '201' }),
  ]

  async function listed() {
    const store = storeWith({ chatRoomList: vi.fn(async () => ({ set: rooms() })) })
    await store.loadRooms()
    return store
  }

  it('is the one most recently written in while nothing is remembered', async () => {
    const store = await listed()
    store.openStart()
    expect(store.activeRoomID).toBe('11')
  })

  it('is the one the person last had open, remembered per person', async () => {
    const store = await listed()
    store.activeRoomID = '12'
    await nextTick()
    expect(localStorage.getItem(LAST_ROOM_KEY + ME)).toBe('12')

    const again = await listed()
    again.openStart()
    expect(again.activeRoomID).toBe('12')
  })

  it('falls back when the remembered one is no longer theirs', async () => {
    localStorage.setItem(LAST_ROOM_KEY + ME, '99')
    const store = await listed()
    store.openStart()
    expect(store.activeRoomID).toBe('11')
  })

  it('leaves a conversation already shown in place', async () => {
    const store = await listed()
    store.activeRoomID = '10'
    store.openStart()
    expect(store.activeRoomID).toBe('10')
  })

  it('stays empty for someone with no conversations', async () => {
    const store = storeWith({ chatRoomList: vi.fn(async () => ({ set: [] })) })
    await store.loadRooms()
    store.openStart()
    expect(store.activeRoomID).toBe('')
  })
})

describe('quoteOf', () => {
  // TL;DR: a quote of an answer carries its agent's face, as the server's does;
  // a person's message has none.
  it("carries an answer's face and none for a person", () => {
    const answer = {
      messageID: '5',
      meta: { assistant: { name: '@Human Assistant', system: 'human_assistant' } },
    }
    expect(quoteOf(answer).assistantFace).toEqual({
      system: 'human_assistant',
      icon: '',
      color: '',
    })
    expect(
      quoteOf({ messageID: '6', createdBy: '2', body: '<p>hi</p>' }).assistantFace,
    ).toBeUndefined()
  })
})
