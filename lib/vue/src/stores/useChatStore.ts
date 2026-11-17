import { defineStore } from 'pinia'
import { computed, inject, ref } from 'vue'

// A room's messages as a screen holds them: oldest first, with the cursor to
// the page before them.
interface Thread {
  messages: any[]
  cursor: string
  loading: boolean
  loaded: boolean
  failed: boolean
}

const PAGE = 50

// Message and room IDs are 64-bit numbers sent as strings.
function compareIDs(a: any, b: any): number {
  try {
    const x = BigInt(a || 0)
    const y = BigInt(b || 0)
    return x === y ? 0 : x > y ? 1 : -1
  } catch {
    return 0
  }
}

// The messages of both lists, each once, oldest first. A message still being
// sent stays last.
export function mergeMessages(have: any[], add: any[]): any[] {
  const byID = new Map<string, any>()
  for (const m of [...have, ...add]) {
    if (m?.messageID) byID.set(String(m.messageID), m)
  }
  const sent = [...byID.values()].filter(m => !m.pending).sort((a, b) => a.seq - b.seq)
  const pending = [...byID.values()].filter(m => m.pending)
  return [...sent, ...pending]
}

// A message's emoji with userID's emoji put on (on) or taken off. An emoji
// keeps its place; a new one goes last, and one nobody holds any more goes.
export function withReaction(groups: any[], emoji: string, userID: string, on: boolean): any[] {
  const out = (groups || []).map(g => ({ ...g, userIDs: [...(g.userIDs || [])] }))
  const i = out.findIndex(g => g.emoji === emoji)
  if (on) {
    if (i < 0) out.push({ emoji, userIDs: [userID] })
    else if (!out[i].userIDs.includes(userID)) out[i].userIDs.push(userID)
    return out
  }
  if (i < 0) return out
  out[i].userIDs = out[i].userIDs.filter((id: string) => id !== userID)
  return out[i].userIDs.length ? out : out.filter((_, j) => j !== i)
}

// Messaging between people: the rooms and private conversations the person is
// in, the messages of the ones opened, and what is unread.
export const useChatStore = defineStore('chat', () => {
  const $SystemAPI = inject<any>('$SystemAPI')
  const $Auth = inject<any>('$Auth', null)

  const rooms = ref<any[]>([])
  const loaded = ref(false)
  const loading = ref(false)
  const threads = ref<Record<string, Thread>>({})

  // The conversation the drawer and the page show.
  const activeRoomID = ref('')

  // How many mounted screens show each room; a message landing in one of
  // them is read as it arrives.
  const onScreen: Record<string, number> = {}

  let pendingSeq = 0

  const me = () => String($Auth?.user?.userID || '')

  // Most recently written first; a conversation nobody has written in yet
  // sorts by when it was started.
  const sortedRooms = computed(() =>
    [...rooms.value].sort(
      (a, b) =>
        compareIDs(b.lastMessageID, a.lastMessageID) ||
        String(b.createdAt || '').localeCompare(String(a.createdAt || '')),
    ),
  )

  const unread = computed(() => rooms.value.reduce((n, r) => n + (r.unread || 0), 0))

  const findRoom = (roomID: string) => rooms.value.find(r => String(r.roomID) === String(roomID))

  const activeRoom = computed(() => (activeRoomID.value ? findRoom(activeRoomID.value) : undefined))

  function putRoom(room: any) {
    if (!room?.roomID) return
    const i = rooms.value.findIndex(r => String(r.roomID) === String(room.roomID))
    if (i >= 0) rooms.value.splice(i, 1, room)
    else rooms.value.push(room)
  }

  function dropRoom(roomID: string) {
    rooms.value = rooms.value.filter(r => String(r.roomID) !== String(roomID))
    delete threads.value[roomID]
    if (activeRoomID.value === roomID) activeRoomID.value = ''
  }

  async function loadRooms() {
    loading.value = true
    try {
      const { set = [] } = await $SystemAPI.chatRoomList()
      rooms.value = set
      loaded.value = true
      if (activeRoomID.value && !findRoom(activeRoomID.value)) activeRoomID.value = ''
    } finally {
      loading.value = false
    }
  }

  function thread(roomID: string): Thread {
    if (!threads.value[roomID]) {
      threads.value[roomID] = {
        messages: [],
        cursor: '',
        loading: false,
        loaded: false,
        failed: false,
      }
    }
    return threads.value[roomID]
  }

  // The latest page of a room, merged into what the screen already holds.
  async function loadLatest(roomID: string) {
    const th = thread(roomID)
    if (th.loading) return
    th.loading = true
    th.failed = false
    try {
      const { set = [], filter = {} } = await $SystemAPI.chatMessageList({ roomID, limit: PAGE })
      const first = !th.loaded
      th.messages = mergeMessages(th.messages, set)
      if (first) th.cursor = filter.nextPage || ''
      th.loaded = true
    } catch (e) {
      th.failed = true
      throw e
    } finally {
      th.loading = false
    }
  }

  // The page before the oldest message held; false when there is none.
  async function loadOlder(roomID: string): Promise<boolean> {
    const th = thread(roomID)
    if (th.loading || !th.loaded || !th.cursor) return false
    th.loading = true
    try {
      const { set = [], filter = {} } = await $SystemAPI.chatMessageList({
        roomID,
        limit: PAGE,
        pageCursor: th.cursor,
      })
      th.messages = mergeMessages(th.messages, set)
      th.cursor = filter.nextPage || ''
      return set.length > 0
    } finally {
      th.loading = false
    }
  }

  // Posts a message, shown at once and settled when the server answers.
  async function post(roomID: string, body: string) {
    const text = body.trim()
    if (!text) return
    const th = thread(roomID)
    const pendingID = `pending-${++pendingSeq}`
    th.messages = [
      ...th.messages,
      {
        messageID: pendingID,
        roomID,
        body: text,
        createdBy: me(),
        createdAt: new Date().toISOString(),
        pending: true,
      },
    ]
    try {
      const sent = await $SystemAPI.chatMessageCreate({ roomID, body: text })
      th.messages = mergeMessages(
        th.messages.filter(m => m.messageID !== pendingID),
        [sent],
      )
      noteMessage(roomID, sent)
    } catch (e) {
      th.messages = th.messages.map(m =>
        m.messageID === pendingID ? { ...m, pending: false, failed: true } : m,
      )
      throw e
    }
  }

  // Takes a message that failed to send off the screen.
  function discard(roomID: string, messageID: string) {
    const th = thread(roomID)
    th.messages = th.messages.filter(m => m.messageID !== messageID)
  }

  // Puts a message as it now is, edited or deleted, wherever it is shown. A
  // delete is final, and an older edit never replaces a newer one.
  function putChanged(roomID: string, message: any) {
    if (!message?.messageID) return
    const id = String(message.messageID)
    const fresher = (held: any) =>
      !held?.deletedAt &&
      (message.deletedAt ||
        String(message.updatedAt || '').localeCompare(String(held?.updatedAt || '')) >= 0)

    const th = threads.value[roomID]
    if (th) {
      const i = th.messages.findIndex(m => String(m.messageID) === id)
      if (i >= 0 && fresher(th.messages[i])) {
        // an edit leaves the emoji where they are; a delete takes them away
        const reactions = message.deletedAt
          ? []
          : (message.reactions ?? th.messages[i].reactions ?? [])
        th.messages.splice(i, 1, { ...message, reactions })
      }
    }
    const room = findRoom(roomID)
    if (room && String(room.lastMessageID) === id && fresher(room.lastMessage)) {
      room.lastMessage = message
    }
  }

  // Replaces what a message the person wrote says.
  async function editMessage(roomID: string, messageID: string, body: string) {
    const text = body.trim()
    if (!text) return
    putChanged(roomID, await $SystemAPI.chatMessageUpdate({ roomID, messageID, body: text }))
  }

  // Takes a message the person wrote away; its place stays, without its text.
  async function deleteMessage(roomID: string, messageID: string) {
    putChanged(roomID, await $SystemAPI.chatMessageDelete({ roomID, messageID }))
  }

  // Puts a message's emoji as they now are, if the screen holds the message.
  function putReactions(roomID: string, messageID: string, reactions: any[]) {
    const th = threads.value[roomID]
    const m = th?.messages.find(m => String(m.messageID) === String(messageID))
    if (m && !m.deletedAt) m.reactions = reactions || []
  }

  // Puts the person's emoji on a message (on) or takes it off, shown at once
  // and undone when the server refuses.
  async function setReaction(roomID: string, messageID: string, emoji: string, on: boolean) {
    const th = threads.value[roomID]
    const m = th?.messages.find(m => String(m.messageID) === String(messageID))
    if (!m || m.deletedAt || m.pending || m.failed) return
    const before = m.reactions || []
    m.reactions = withReaction(before, emoji, me(), on)
    try {
      const call = on ? $SystemAPI.chatReactionAdd : $SystemAPI.chatReactionRemove
      const groups = await call.call($SystemAPI, { roomID, messageID, emoji })
      putReactions(roomID, messageID, groups)
    } catch (e) {
      putReactions(roomID, messageID, before)
      throw e
    }
  }

  const react = (roomID: string, messageID: string, emoji: string) =>
    setReaction(roomID, messageID, emoji, true)
  const unreact = (roomID: string, messageID: string, emoji: string) =>
    setReaction(roomID, messageID, emoji, false)

  // Moves a room's last-message markers forward to a message.
  function noteMessage(roomID: string, message: any) {
    const room = findRoom(roomID)
    if (!room || !message?.seq || message.seq <= (room.lastSeq || 0)) return
    room.lastSeq = message.seq
    room.lastMessageID = message.messageID
    room.lastMessageAt = message.createdAt
    room.lastMessage = message
    if (String(message.createdBy) === me()) {
      room.lastReadSeq = message.seq
      room.unread = 0
    }
  }

  // Records that the person has read a room to its end.
  async function markRead(roomID: string) {
    const room = findRoom(roomID)
    if (!room || !room.lastSeq || (room.lastReadSeq || 0) >= room.lastSeq) return
    const seq = room.lastSeq
    room.lastReadSeq = seq
    room.unread = 0
    try {
      await $SystemAPI.chatRead({ roomID, seq })
    } catch {
      // the next room list says what is unread
    }
  }

  const watching = (roomID: string) =>
    (onScreen[roomID] || 0) > 0 &&
    (typeof document === 'undefined' || document.visibilityState === 'visible')

  // A screen showing a room says so while it does; returns the call that
  // takes it back.
  function watch(roomID: string): () => void {
    onScreen[roomID] = (onScreen[roomID] || 0) + 1
    markRead(roomID)
    let done = false
    return () => {
      if (done) return
      done = true
      onScreen[roomID] = Math.max(0, (onScreen[roomID] || 0) - 1)
    }
  }

  // A room may come with its tile's icon and colour; a private conversation
  // takes none.
  async function createRoom(kind: string, name: string, userID: string[], icon = '', color = '') {
    const tile = kind === 'room' ? { icon, color } : {}
    const room = await $SystemAPI.chatRoomCreate({ kind, name, userID, ...tile })
    putRoom(room)
    return room
  }

  // Sets a room's name and its tile; an empty icon or colour takes it away.
  async function updateRoom(roomID: string, name: string, icon = '', color = '') {
    putRoom(await $SystemAPI.chatRoomUpdate({ roomID, name, icon, color }))
  }

  async function addMember(roomID: string, userID: string) {
    putRoom(await $SystemAPI.chatMemberAdd({ roomID, userID }))
  }

  // Takes a person out of a room; taking oneself out is leaving it.
  async function removeMember(roomID: string, userID: string) {
    await $SystemAPI.chatMemberRemove({ roomID, userID })
    if (String(userID) === me()) {
      dropRoom(roomID)
      return
    }
    putRoom(await $SystemAPI.chatRoomRead({ roomID }))
  }

  // A room changed, or who is in it did: read it again, and let it go when
  // the person is no longer in it.
  async function refreshRoom(roomID: string) {
    try {
      putRoom(await $SystemAPI.chatRoomRead({ roomID }))
    } catch {
      dropRoom(roomID)
    }
  }

  // Catches up after the connection came back: events sent meanwhile are gone.
  async function resync() {
    if (!loaded.value) return
    await loadRooms()
    await Promise.allSettled(
      Object.keys(threads.value)
        .filter(id => threads.value[id].loaded && findRoom(id))
        .map(id => loadLatest(id)),
    )
    Object.keys(onScreen).forEach(id => {
      if (watching(id)) markRead(id)
    })
  }

  const realtimeKinds = [
    'chatMessage',
    'chatMessageChanged',
    'chatReactions',
    'chatRoom',
    'chatRead',
  ]

  // handleRealtime takes the server's word on a message, an edit or delete of
  // one, its emoji, a room or a read mark; true when the message was one of
  // them.
  function handleRealtime(msg: any): boolean {
    const kind = msg?.['@type']
    if (!realtimeKinds.includes(kind)) return false
    const v = msg['@value'] || {}
    const roomID = String(v.roomID || '')
    if (!roomID || !loaded.value) return true

    if (kind === 'chatMessageChanged') {
      putChanged(roomID, v.message)
      return true
    }

    if (kind === 'chatReactions') {
      putReactions(roomID, String(v.messageID || ''), v.reactions)
      return true
    }

    if (kind === 'chatRoom') {
      refreshRoom(roomID)
      return true
    }

    const room = findRoom(roomID)
    if (!room) {
      refreshRoom(roomID)
      return true
    }

    if (kind === 'chatRead') {
      const seq = Number(v.lastReadSeq) || 0
      if (seq > (room.lastReadSeq || 0)) {
        room.lastReadSeq = seq
        room.unread = Math.max(0, (room.lastSeq || 0) - seq)
      }
      return true
    }

    const message = v.message
    if (!message?.messageID || message.seq <= (room.lastSeq || 0)) return true

    const th = threads.value[roomID]
    if (th?.loaded) {
      const last = [...th.messages].reverse().find(m => !m.pending && !m.failed)
      const gap = last && message.seq > last.seq + 1
      // The person's own message from this screen is put in place by post().
      const mine = String(message.createdBy) === me()
      const sending = mine && th.messages.some(m => m.pending)
      if (!sending) th.messages = mergeMessages(th.messages, [message])
      if (gap) loadLatest(roomID).catch(() => {})
    }

    noteMessage(roomID, message)
    if (String(message.createdBy) !== me()) {
      if (watching(roomID)) markRead(roomID)
      else room.unread = Math.max(0, room.lastSeq - (room.lastReadSeq || 0))
    }
    return true
  }

  function reset() {
    rooms.value = []
    threads.value = {}
    loaded.value = false
    activeRoomID.value = ''
  }

  return {
    rooms,
    sortedRooms,
    loaded,
    loading,
    threads,
    activeRoomID,
    activeRoom,
    unread,
    findRoom,
    loadRooms,
    thread,
    loadLatest,
    loadOlder,
    post,
    discard,
    editMessage,
    deleteMessage,
    react,
    unreact,
    markRead,
    watch,
    createRoom,
    updateRoom,
    addMember,
    removeMember,
    resync,
    handleRealtime,
    reset,
  }
})
