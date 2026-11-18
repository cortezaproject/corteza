import { EVERYONE, linkMentions, mentionIDs, type MentionPick } from '../../utils/mentions'
import { userDisplayName } from '../../utils/avatars'
import { linkifyEscaped } from '../../utils/links'

type FindUser = (_userID: string) => any

// The most other people a private conversation holds, beside the person
// starting it.
export const DIRECT_MAX_OTHERS = 7

export const isDirect = (room: any): boolean => room?.kind === 'direct'

// Everyone in a room but the person looking at it.
export function otherMemberIDs(room: any, me: string): string[] {
  return (room?.members || [])
    .map((m: any) => String(m.userID))
    .filter((id: string) => id && id !== String(me))
}

// What a conversation is called: a room by its name, a private conversation
// by the people in it other than the reader.
export function roomTitle(room: any, me: string, findUser: FindUser, alone = ''): string {
  if (!room) return ''
  if (!isDirect(room)) return room.name || ''
  const names = otherMemberIDs(room, me)
    .map(id => userDisplayName(findUser(id)))
    .filter(Boolean)
  return names.join(', ') || alone
}

// A message as one line of plain text, for the list: its text, or else its
// files ("📎 offer.pdf", or the count filesLabel words).
export function messagePreview(message: any, filesLabel?: (_count: number) => string): string {
  const text = messageText(message).replace(/\s+/g, ' ')
  const files = message?.meta?.attachments || []
  if (text || !files.length) return text
  if (files.length === 1) return `📎 ${files[0].name}`
  return `📎 ${filesLabel ? filesLabel(files.length) : files.length}`
}

// What a file is, as a short tag: its extension, or File.
export function fileType(name: string, mimetype = ''): string {
  const ext = /\.([a-z0-9]{1,5})$/i.exec(String(name || ''))?.[1]
  if (ext) return ext.toUpperCase()
  const sub = String(mimetype)
    .split('/')[1]
    ?.split(/[;+.-]/)[0]
  return sub && sub.length <= 5 && sub !== 'octet' ? sub.toUpperCase() : 'File'
}

// A file's size in the reader's notation: 40 B, 840 kB, 1.2 MB.
export function fileSize(bytes: number, locale = 'en'): string {
  const n = Math.max(0, Number(bytes) || 0)
  if (n < 1e3) return `${new Intl.NumberFormat(locale).format(n)} B`
  const [value, unit] = n >= 1e6 ? [n / 1e6, 'megabyte'] : [n / 1e3, 'kilobyte']
  return new Intl.NumberFormat(locale, {
    style: 'unit',
    unit,
    unitDisplay: 'short',
    maximumFractionDigits: value < 10 ? 1 : 0,
  }).format(value)
}

function messageText(message: any): string {
  const spaced = String(message?.body || '').replace(
    /<\/(p|div|li|h\d|blockquote)>|<br\s*\/?>/gi,
    ' ',
  )
  const text =
    typeof DOMParser === 'undefined'
      ? spaced.replace(/<[^>]*>/g, '')
      : new DOMParser().parseFromString(spaced, 'text/html').body.textContent || ''
  return text.replace(/\s+/g, ' ').trim()
}

const escapeHTML = (text: string) =>
  text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

// What was typed in the box as the rich text a message is stored as: a
// paragraph per blank-line break, a line break per line, each web address a
// link, and each picked "@Name" still in the text a mention.
export function textToHTML(text: string, mentions: MentionPick[] = []): string {
  return text
    .trim()
    .split(/\n{2,}/)
    .map(
      p => `<p>${linkMentions(linkifyEscaped(escapeHTML(p)), mentions).replace(/\n/g, '<br>')}</p>`,
    )
    .join('')
}

// Whether a message calls on the reader: it names them, or everyone, and
// someone else wrote it.
export function mentionsReader(message: any, me: string): boolean {
  if (!me || String(message?.createdBy) === me || message?.deletedAt) return false
  const ids = mentionIDs(String(message?.body || ''))
  return ids.includes(me) || ids.includes(EVERYONE)
}

// A message's rich text back as the plain text typed for it: a blank line
// between paragraphs, a line break per line. Formatting is not kept.
export function htmlToText(html: string): string {
  const marked = String(html || '')
    .replace(/<br\s*\/?>/gi, '\n')
    .replace(/<\/(p|div|li|h\d|blockquote)>/gi, '\n\n')
  const text =
    typeof DOMParser === 'undefined'
      ? marked.replace(/<[^>]*>/g, '')
      : new DOMParser().parseFromString(marked, 'text/html').body.textContent || ''
  return text.replace(/\n{3,}/g, '\n\n').trim()
}

// The day a message was written, as the calendar day of the reader.
export function dayKey(iso?: string): string {
  return iso ? new Date(iso).toDateString() : ''
}

// Today, yesterday, or neither.
export function dayOf(iso?: string, now = new Date()): 'today' | 'yesterday' | 'earlier' {
  const day = dayKey(iso)
  if (!day || day === now.toDateString()) return 'today'
  if (day === new Date(now.getTime() - 86400000).toDateString()) return 'yesterday'
  return 'earlier'
}
