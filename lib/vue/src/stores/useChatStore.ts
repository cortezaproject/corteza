import { defineStore } from 'pinia'
import { computed, inject, ref, watch as watchValue } from 'vue'
import type { LinkPreview } from '../utils/links'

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

// The most links the server names in one call.
const LINK_BATCH = 50

// Where the conversation a person last had open is kept in this browser,
// followed by their user ID.
export const LAST_ROOM_KEY = 'messaging.lastRoom.'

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

// A message on screen that the server does not hold: still being sent, or
// failed to send.
const unsent = (m: any) => !!(m?.pending || m?.failed)

// The messages of both lists, each once, oldest first; one in both is taken
// from add. A message still being sent, or that failed to send, stays last.
export function mergeMessages(have: any[], add: any[]): any[] {
  const byID = new Map<string, any>()
  for (const m of [...have, ...add]) {
    if (m?.messageID) byID.set(String(m.messageID), m)
  }
  const all = [...byID.values()]
  const sent = all.filter(m => !unsent(m)).sort((a, b) => a.seq - b.seq)
  return [...sent, ...all.filter(unsent)]
}

// have with the messages of add it does not hold yet; one it holds stays as
// it is.
function addMessages(have: any[], add: any[]): any[] {
  const held = new Set(have.map(m => String(m.messageID)))
  const fresh = add.filter(m => m?.messageID && !held.has(String(m.messageID)))
  return fresh.length ? mergeMessages(have, fresh) : have
}

// When a message was last edited, as a time; 0 for never.
const editedAt = (m: any) => Date.parse(m?.updatedAt || '') || 0

// The highest seq among messages the server holds; 0 for none.
const newestSeq = (messages: any[]) =>
  messages.reduce((n, m) => (!unsent(m) && m.seq > n ? m.seq : n), 0)

// The kinds of error that say a room is not there for the person: gone, or
// they are no longer in it.
const ROOM_GONE = ['notFound', 'notAMember']

// The stable name of an API error ("notFound"), however it reached the caller.
const errorType = (e: any): string =>
  String(e?.type || e?.response?.data?.error?.meta?.type || e?.meta?.type || '')

// A message's emoji with userID's emoji put on (on) or taken off. An emoji
// keeps its place; a new one goes last, and one nobody holds any more goes.
// A message as a reply quotes it: who wrote it and what it says now, nothing
// once it was deleted.
export function quoteOf(m: any) {
  const deleted = !!m?.deletedAt
  return {
    messageID: String(m?.messageID || ''),
    createdBy: String(m?.createdBy || ''),
    body: deleted ? '' : String(m?.body || ''),
    deleted,
    attachments: deleted ? 0 : m?.meta?.attachments?.length || 0,
    assistant: m?.meta?.assistant?.name || '',
    assistantFace: faceOf(m?.meta?.assistant),
  }
}

// The face an assistant's answer was drawn with; none on a person's message.
function faceOf(a: any) {
  if (!a || !(a.system || a.icon || a.color)) return undefined
  return { system: a.system || '', icon: a.icon || '', color: a.color || '' }
}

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

// The type a file sent in a room is held as in the browser: a picture as
// itself, a PDF as a PDF for the browser's own viewer, everything else as
// bytes to save, so nothing sent runs on the page.
export function safeFileType(att: any, preview = false): string {
  if (isPDF(att)) return 'application/pdf'
  if (!att?.preview) return 'application/octet-stream'
  if (preview) return att.mimetype === 'image/gif' ? 'image/gif' : 'image/jpeg'
  return String(att.mimetype || 'application/octet-stream')
}

// A file the server found to be a PDF, which the browser can show itself.
export const isPDF = (att: any) => att?.mimetype === 'application/pdf'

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

  // Per room, realtime messages the thread could not take when they came:
  // before its first page landed, or the person's own while one of theirs was
  // being sent here. They are merged once the thread can take them.
  const early: Record<string, any[]> = {}

  // Rooms whose latest page is to be read again once the load under way ends.
  const rereads = new Set<string>()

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

  // How many conversations, muted ones aside, hold unread messages or were
  // marked unread; each counts once, whatever it holds.
  const unreadRooms = computed(
    () => rooms.value.filter(r => r.notify !== 'muted' && (r.unread > 0 || r.markedUnread)).length,
  )

  // A page of a conversation's details somebody outside it asked for: its
  // people, or leaving it. The conversation's screen opens it and clears this.
  const detailsAsked = ref<{ roomID: string; page: string } | null>(null)
  function askDetails(roomID: string, page: string) {
    activeRoomID.value = roomID
    detailsAsked.value = { roomID, page }
  }

  const findRoom = (roomID: string) => rooms.value.find(r => String(r.roomID) === String(roomID))

  const activeRoom = computed(() => (activeRoomID.value ? findRoom(activeRoomID.value) : undefined))

  const lastRoomKey = () => (me() ? LAST_ROOM_KEY + me() : '')

  watchValue(activeRoomID, roomID => {
    const key = lastRoomKey()
    if (!roomID || !key) return
    try {
      localStorage.setItem(key, roomID)
    } catch {
      // storage refused: nothing is remembered
    }
  })

  // The conversation to start on: the one last open, while it is still one of
  // the person's, else the one most recently written in.
  function startRoomID(): string {
    let last = ''
    try {
      const key = lastRoomKey()
      if (key) last = localStorage.getItem(key) || ''
    } catch {
      // storage refused: nothing is remembered
    }
    if (last && findRoom(last)) return last
    return String(sortedRooms.value[0]?.roomID || '')
  }

  // Shows the conversation to start on, when none is shown.
  function openStart() {
    if (!activeRoomID.value) activeRoomID.value = startRoomID()
  }

  function putRoom(room: any) {
    if (!room?.roomID) return
    const i = rooms.value.findIndex(r => String(r.roomID) === String(room.roomID))
    if (i >= 0) rooms.value.splice(i, 1, room)
    else rooms.value.push(room)
  }

  function dropRoom(roomID: string) {
    rooms.value = rooms.value.filter(r => String(r.roomID) !== String(roomID))
    delete threads.value[roomID]
    delete early[roomID]
    rereads.delete(roomID)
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
  // A page that does not reach back to the newest message held (more than a
  // page came meanwhile) replaces what is held, its cursor with it, so paging
  // back reads what came between; only the person's unsent messages stay.
  async function loadLatest(roomID: string) {
    const th = thread(roomID)
    if (th.loading) return
    th.loading = true
    th.failed = false
    try {
      const { set = [], filter = {} } = await $SystemAPI.chatMessageList({ roomID, limit: PAGE })
      const newest = newestSeq(th.messages)
      const oldest = set.reduce((n: number, m: any) => Math.min(n, m.seq), Infinity)
      const apart = th.loaded && newest > 0 && set.length > 0 && oldest > newest + 1
      if (apart) th.messages = mergeMessages(th.messages.filter(unsent), set)
      else th.messages = mergeMessages(th.messages, set)
      if (!th.loaded || apart) th.cursor = filter.nextPage || ''
      th.loaded = true
      takeEarly(roomID)
    } catch (e) {
      th.failed = true
      throw e
    } finally {
      th.loading = false
      rereadQueued(roomID)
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
      rereadQueued(roomID)
    }
  }

  // Reads older pages until messageID is held, at most pages of them; whether
  // it is held.
  async function loadUntil(roomID: string, messageID: string, pages = 10): Promise<boolean> {
    const held = () => thread(roomID).messages.some(m => String(m.messageID) === String(messageID))
    for (let i = 0; !held() && i < pages; i++) {
      if (!(await loadOlder(roomID))) break
    }
    return held()
  }

  // Reads a room's latest page again: now, or once the load under way ends.
  function reread(roomID: string) {
    if (threads.value[roomID]?.loading) {
      rereads.add(roomID)
      return
    }
    loadLatest(roomID).catch(() => {})
  }

  function rereadQueued(roomID: string) {
    if (!rereads.delete(roomID) || !threads.value[roomID]) return
    loadLatest(roomID).catch(() => {})
  }

  // Merges the messages held back for a room once its thread can take them:
  // its first page is in, and none of the person's is being sent.
  function takeEarly(roomID: string) {
    const th = threads.value[roomID]
    if (!early[roomID] || !th?.loaded || th.messages.some(m => m.pending)) return
    const held = early[roomID]
    delete early[roomID]
    th.messages = addMessages(th.messages, held)
  }

  // Posts a message, shown at once and settled when the server answers. It
  // carries the files named, uploaded to the room beforehand (upload), and
  // replies to replyTo, a message held, when given.
  async function post(roomID: string, body: string, attachments: any[] = [], replyTo = '') {
    const text = body.trim()
    if (!text && !attachments.length) return
    attachments.forEach(a => a?.localURL && localURLs.add(String(a.localURL)))
    const th = thread(roomID)
    const pendingID = `pending-${++pendingSeq}`
    const answered = replyTo
      ? th.messages.find(m => String(m.messageID) === String(replyTo))
      : undefined
    const quote = answered ? quoteOf(answered) : undefined
    const meta: any = attachments.length ? { attachments } : {}
    if (replyTo) meta.replyTo = String(replyTo)
    th.messages = [
      ...th.messages,
      {
        messageID: pendingID,
        roomID,
        body: text,
        meta,
        quote,
        createdBy: me(),
        createdAt: new Date().toISOString(),
        pending: true,
      },
    ]
    try {
      const sent = await $SystemAPI.chatMessageCreate({
        roomID,
        body: text,
        attachmentID: attachments.map(a => String(a.attachmentID)),
        ...(replyTo ? { replyTo: String(replyTo) } : {}),
      })
      th.messages = mergeMessages(
        th.messages.filter(m => m.messageID !== pendingID),
        [quote ? { ...sent, quote } : sent],
      )
      noteMessage(roomID, sent)
    } catch (e) {
      th.messages = th.messages.map(m =>
        m.messageID === pendingID ? { ...m, pending: false, failed: true } : m,
      )
      throw e
    } finally {
      takeEarly(roomID)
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
      !held?.deletedAt && (message.deletedAt || editedAt(message) >= editedAt(held))

    const th = threads.value[roomID]
    if (th) {
      const i = th.messages.findIndex(m => String(m.messageID) === id)
      if (i >= 0 && fresher(th.messages[i])) {
        // an edit leaves the emoji where they are; a delete takes them away
        const reactions = message.deletedAt
          ? []
          : (message.reactions ?? th.messages[i].reactions ?? [])
        const quote = message.quote ?? th.messages[i].quote
        th.messages.splice(i, 1, { ...message, reactions, quote })
      }
      // the replies to it quote it as it now is
      if (th.messages.some(m => m.quote && String(m.quote.messageID) === id)) {
        th.messages = th.messages.map(m =>
          m.quote && String(m.quote.messageID) === id ? { ...m, quote: quoteOf(message) } : m,
        )
      }
    }
    const room = findRoom(roomID)
    if (room && String(room.lastMessageID) === id && fresher(room.lastMessage)) {
      room.lastMessage = message
    }
  }

  // Replaces what a message the person wrote says; a message with files may
  // be left with no text.
  async function editMessage(roomID: string, messageID: string, body: string) {
    const text = body.trim()
    const held = threads.value[roomID]?.messages.find(
      m => String(m.messageID) === String(messageID),
    )
    if (!text && !held?.meta?.attachments?.length) return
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

  // Uploads a file for the person's next message in a room; it is theirs
  // alone until sent. progress hears the share sent so far, 0 to 1.
  async function upload(roomID: string, file: File, progress?: (_share: number) => void) {
    const fd = new FormData()
    fd.append('upload', file)
    // multipart, so the client's default application/json is cleared and
    // axios sets the boundary
    const { data } = await $SystemAPI
      .api()
      .post($SystemAPI.chatAttachmentUploadEndpoint({ roomID }), fd, {
        headers: { 'Content-Type': undefined },
        onUploadProgress: (e: any) => progress?.(e.total ? e.loaded / e.total : 0),
      })
    if (data?.error) throw new Error(data.error.message || String(data.error))
    const att = data?.response || data
    if (!att?.attachmentID) throw new Error('no attachment id')
    return att
  }

  // Takes back a file uploaded and not sent.
  async function discardUpload(roomID: string, attachmentID: string) {
    await $SystemAPI.chatAttachmentDiscard({ roomID, attachmentID })
  }

  // Files fetched with the person's sign-in, held as object URLs: a link
  // copied from the page opens nothing anywhere else.
  const fileURLs = new Map<string, Promise<string>>()

  async function fetchFile(roomID: string, att: any, preview: boolean, download = false) {
    const endpoint = preview
      ? $SystemAPI.chatAttachmentPreviewEndpoint({ roomID, attachmentID: att.attachmentID })
      : $SystemAPI.chatAttachmentOriginalEndpoint({ roomID, attachmentID: att.attachmentID })
    const { data } = await $SystemAPI.api().get(endpoint, {
      responseType: 'blob',
      params: download ? { download: true } : undefined,
    })
    // a refusal comes back as JSON, not the file
    if (!(data instanceof Blob) || data.type.includes('json')) throw new Error('file not served')
    return new Blob([data], { type: safeFileType(att, preview && !download) })
  }

  // An object URL for a room's file or its preview, fetched once.
  function fileURL(roomID: string, att: any, preview = false): Promise<string> {
    const key = `${roomID}:${att?.attachmentID}:${preview ? 'preview' : 'original'}`
    let url = fileURLs.get(key)
    if (!url) {
      url = fetchFile(roomID, att, preview).then(blob => URL.createObjectURL(blob))
      url.catch(() => fileURLs.delete(key))
      fileURLs.set(key, url)
    }
    return url
  }

  // Saves a room's file on the person's device under its own name.
  async function downloadFile(roomID: string, att: any) {
    const href = URL.createObjectURL(await fetchFile(roomID, att, false, true))
    const a = document.createElement('a')
    a.href = href
    a.download = att.name || 'file'
    document.body.appendChild(a)
    a.click()
    a.remove()
    setTimeout(() => URL.revokeObjectURL(href), 10000)
  }

  // Pictures sent from this device, shown from it (`localURL`) after sending.
  const localURLs = new Set<string>()

  function dropFileURLs() {
    for (const url of fileURLs.values()) {
      url.then(u => URL.revokeObjectURL(u)).catch(() => {})
    }
    fileURLs.clear()
    localURLs.forEach(u => URL.revokeObjectURL(u))
    localURLs.clear()
  }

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
      room.answersUnread = 0
    }
  }

  // Moves how far someone else in a room has read, and when, forward only,
  // while the room shows read receipts.
  function moveReader(room: any, userID: string, seq: number, at?: string) {
    if (!room.readReceipts || !seq) return
    const member = (room.members || []).find((m: any) => String(m.userID) === userID)
    if (!member || seq <= (member.lastReadSeq || 0)) return
    member.lastReadSeq = seq
    member.lastReadAt = at || new Date().toISOString()
  }

  // Records that the person has read a room to its end.
  async function markRead(roomID: string) {
    const room = findRoom(roomID)
    if (!room || !room.lastSeq) return
    // one marked unread is read by being opened again
    if (!room.markedUnread && !room.answersUnread && (room.lastReadSeq || 0) >= room.lastSeq) return
    const seq = room.lastSeq
    room.lastReadSeq = seq
    room.unread = 0
    room.markedUnread = false
    room.answersUnread = 0
    try {
      await $SystemAPI.chatRead({ roomID, seq })
    } catch {
      // the next room list says what is unread
    }
  }

  const watching = (roomID: string) =>
    (onScreen[roomID] || 0) > 0 &&
    (typeof document === 'undefined' || document.visibilityState === 'visible')

  // The rooms on screen, read when the tab becomes visible; listened for
  // while any room is.
  function onVisibility() {
    Object.keys(onScreen).forEach(id => {
      if (watching(id)) markRead(id)
    })
  }

  let hearingVisibility = false

  function hearVisibility(on: boolean) {
    if (typeof document === 'undefined' || on === hearingVisibility) return
    hearingVisibility = on
    if (on) document.addEventListener('visibilitychange', onVisibility)
    else document.removeEventListener('visibilitychange', onVisibility)
  }

  // A screen showing a room says so while it does; returns the call that
  // takes it back. The room is read now when the tab is visible, else once
  // it becomes so.
  function watch(roomID: string): () => void {
    onScreen[roomID] = (onScreen[roomID] || 0) + 1
    hearVisibility(true)
    if (watching(roomID)) markRead(roomID)
    let done = false
    return () => {
      if (done) return
      done = true
      onScreen[roomID] = Math.max(0, (onScreen[roomID] || 0) - 1)
      if (!Object.values(onScreen).some(n => n > 0)) hearVisibility(false)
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

  // Sets which assistant answers @Human in a room ('' for the instance's)
  // and how many earlier messages it is given (null for the instance's).
  async function setRoomAssistant(roomID: string, agentID: string, contextMessages: number | null) {
    putRoom(
      await $SystemAPI.chatRoomAssistant({
        roomID,
        agentID: agentID || '0',
        ownContext: contextMessages !== null,
        contextMessages: contextMessages ?? 0,
      }),
    )
  }

  // The person's own choice for a room: how loudly it reaches them ('all',
  // 'mentions' or 'muted') and whether its unread bells are also emailed.
  async function setNotifications(roomID: string, level: string, email: boolean) {
    putRoom(await $SystemAPI.chatNotifications({ roomID, level, email }))
  }

  // Shows a room as unread to the person until they open it again.
  async function markUnread(roomID: string) {
    putRoom(await $SystemAPI.chatMarkUnread({ roomID }))
  }

  // Takes a private conversation out of the person's list until someone
  // writes in it or they start it again.
  async function closeRoom(roomID: string) {
    await $SystemAPI.chatClose({ roomID })
    dropRoom(roomID)
  }

  async function addMember(roomID: string, userID: string) {
    putRoom(await $SystemAPI.chatMemberAdd({ roomID, userID }))
  }

  // Makes a person in a room an owner, a moderator or a member.
  async function setMemberRole(roomID: string, userID: string, role: string) {
    putRoom(await $SystemAPI.chatMemberRole({ roomID, userID, role }))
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
  // the server says it is gone, the person is no longer in it or closed it.
  // Any other failure keeps the room as it is.
  async function refreshRoom(roomID: string) {
    try {
      const room = await $SystemAPI.chatRoomRead({ roomID })
      if (room?.closed) {
        dropRoom(roomID)
        return
      }
      putRoom(room)
      // an answer that landed in a room on screen is read as it lands
      if (watching(roomID)) markRead(roomID)
    } catch (e) {
      if (ROOM_GONE.includes(errorType(e))) dropRoom(roomID)
    }
  }

  // Catches up after the connection came back: events sent meanwhile are gone.
  async function resync() {
    if (!loaded.value) return
    await loadRooms()
    await Promise.allSettled(
      Object.keys(threads.value)
        .filter(id => threads.value[id].loaded && findRoom(id))
        .map(id => (threads.value[id].loading ? reread(id) : loadLatest(id))),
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
      const reader = v.userID ? String(v.userID) : me()
      if (reader !== me()) {
        moveReader(room, reader, seq, v.lastReadAt)
        return true
      }
      if (seq > (room.lastReadSeq || 0)) {
        room.lastReadSeq = seq
        room.answersUnread = 0
        room.unread = Math.max(0, (room.lastSeq || 0) - seq)
      }
      return true
    }

    // A message the thread does not hold is taken whatever its seq; only the
    // room's markers keep from moving back (noteMessage).
    const message = v.quote ? { ...v.message, quote: v.quote } : v.message
    if (!message?.messageID) return true

    const th = threads.value[roomID]
    const mine = String(message.createdBy) === me()
    if (th && !th.loaded) {
      // its first page is on the way
      ;(early[roomID] ||= []).push(message)
    } else if (th) {
      const newest = Math.max(newestSeq(th.messages), newestSeq(early[roomID] || []))
      const gap = newest > 0 && message.seq > newest + 1
      // While one of the person's is being sent here, theirs wait for it to
      // settle: post() puts its echo in place, one from elsewhere follows.
      if (mine && th.messages.some(m => m.pending)) (early[roomID] ||= []).push(message)
      else th.messages = addMessages(th.messages, [message])
      if (gap) reread(roomID)
    }

    noteMessage(roomID, message)
    if (!mine) moveReader(room, String(message.createdBy), message.seq, message.createdAt)
    if (!mine) {
      if (watching(roomID)) markRead(roomID)
      else
        room.unread =
          Math.max(0, room.lastSeq - (room.lastReadSeq || 0)) + (room.answersUnread || 0)
    }
    return true
  }

  // --- Links ---
  // Each link into @Human a message holds, as the server named it for this
  // reader, asked once a session and in batches.
  const links = ref<Record<string, LinkPreview>>({})
  const linksAsked = new Set<string>()
  const linksQueued = new Set<string>()
  let linksTimer: ReturnType<typeof setTimeout> | null = null

  function nameLinks(hrefs: string[]) {
    for (const href of hrefs) {
      if (!href || linksAsked.has(href)) continue
      linksAsked.add(href)
      linksQueued.add(href)
    }
    if (linksQueued.size && !linksTimer) linksTimer = setTimeout(askLinks, 0)
  }

  async function askLinks() {
    linksTimer = null
    const batch = [...linksQueued].slice(0, LINK_BATCH)
    batch.forEach(href => linksQueued.delete(href))
    if (linksQueued.size) linksTimer = setTimeout(askLinks, 0)
    try {
      const { set = [] } = await $SystemAPI.chatLinks({ links: batch })
      const named = { ...links.value }
      for (const p of set) if (p?.url) named[p.url] = p
      links.value = named
    } catch {
      batch.forEach(href => linksAsked.delete(href))
    }
  }

  function linkPreview(href: string): LinkPreview | undefined {
    return links.value[href]
  }

  function reset() {
    dropFileURLs()
    for (const id of Object.keys(early)) delete early[id]
    rereads.clear()
    links.value = {}
    linksAsked.clear()
    linksQueued.clear()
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
    startRoomID,
    openStart,
    activeRoom,
    unreadRooms,
    findRoom,
    loadRooms,
    thread,
    loadLatest,
    loadOlder,
    loadUntil,
    post,
    discard,
    upload,
    discardUpload,
    fileURL,
    downloadFile,
    editMessage,
    deleteMessage,
    react,
    unreact,
    markRead,
    watch,
    createRoom,
    updateRoom,
    setRoomAssistant,
    setNotifications,
    markUnread,
    closeRoom,
    detailsAsked,
    askDetails,
    addMember,
    removeMember,
    setMemberRole,
    resync,
    handleRealtime,
    links,
    nameLinks,
    linkPreview,
    reset,
  }
})
