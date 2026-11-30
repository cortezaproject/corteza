import { roomTitle } from '@planetcrust/human-vue'

// What Admin › Messaging shows of a managed room or private conversation.

export const QUIET_DAYS = 90

// When a conversation was last written to, or made.
export const lastActive = r => r.lastMessageAt || r.createdAt

// The one state a row shows: deleted, no owner who can sign in, nothing
// posted for QUIET_DAYS, or active.
export function statusOf(r, now = Date.now()) {
  if (r.deletedAt) return 'deleted'
  if (!r.owned) return 'noOwner'
  const at = Date.parse(lastActive(r) || '')
  if (at && now - at > QUIET_DAYS * 864e5) return 'quiet'
  return 'active'
}

export const STATUS_TONES = {
  active: 'positive',
  noOwner: 'attention',
  quiet: 'neutral',
  deleted: 'negative',
}

export const isPrivate = r => r?.kind === 'direct'

// A room by its name, a private conversation by all its people.
export const conversationTitle = (r, findUser, locale, fallback = '') =>
  roomTitle(r, '', findUser, fallback, locale) || fallback

// The people of the conversations, each once.
export const peopleOf = rooms => [
  ...new Set(rooms.flatMap(r => (r.members || []).map(m => String(m.userID)))),
]

// The kind of a file, by its type and media type: a key under
// system.messaging.files.kinds.
const KINDS = {
  pdf: ['PDF'],
  spreadsheet: ['XLS', 'XLSX', 'XLSM', 'CSV', 'ODS', 'NUMBE'],
  document: ['DOC', 'DOCX', 'ODT', 'RTF', 'PAGES'],
  presentation: ['PPT', 'PPTX', 'ODP', 'KEY'],
  archive: ['ZIP', 'RAR', '7Z', 'TAR', 'GZ', 'TGZ', 'BZ2', 'XZ'],
  text: ['TXT', 'MD', 'LOG'],
}
export function fileKind(type = '', mimetype = '') {
  const upper = String(type).toUpperCase()
  const found = Object.entries(KINDS).find(([, types]) => types.includes(upper))
  if (found) return found[0]
  const top = String(mimetype).split('/')[0]
  if (top === 'image') return upper ? 'image' : 'anyImage'
  if (top === 'video' || top === 'audio') return top
  if (top === 'text') return 'text'
  return 'other'
}
