import { renderChatMarkdown } from '@planetcrust/human-js'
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

// Names as one list in the reader's language ("Ana, Maja and Luka"); joined
// with commas where the browser cannot.
export function listNames(names: string[], locale?: string): string {
  try {
    return new Intl.ListFormat(locale || undefined, { type: 'conjunction' }).format(names)
  } catch {
    return names.join(', ')
  }
}

// The name the room itself holds for a person whose account is deleted or
// suspended, whom the list of people no longer has.
export function inactiveName(room: any, userID: string): string {
  const m = (room?.members || []).find((x: any) => String(x.userID) === String(userID))
  return m?.inactive ? String(m.name || '') : ''
}

// The reader's own name, from the people read, else from their account.
export function ownName(me: string, findUser: FindUser, account?: any): string {
  return userDisplayName(findUser(me)) || userDisplayName(account) || ''
}

// What a conversation is called: a room by its name, a private conversation
// by the people in it other than the reader. The reader's conversation with
// only themselves is `alone`.
export function roomTitle(
  room: any,
  me: string,
  findUser: FindUser,
  alone = '',
  locale?: string,
): string {
  if (!room) return ''
  if (!isDirect(room)) return room.name || ''
  const names = otherMemberIDs(room, me)
    .map(id => userDisplayName(findUser(id)) || inactiveName(room, id))
    .filter(Boolean)
  return names.length ? listNames(names, locale) : alone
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

// What a file is, as a short tag: its extension, its type's own short name,
// or `unknown` (the reader's word for a file).
export function fileType(name: string, mimetype = '', unknown = ''): string {
  const ext = /\.([a-z0-9]{1,5})$/i.exec(String(name || ''))?.[1]
  if (ext) return ext.toUpperCase()
  const sub = String(mimetype)
    .split('/')[1]
    ?.split(/[;+.-]/)[0]
  return sub && sub.length <= 5 && sub !== 'octet' ? sub.toUpperCase() : unknown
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
    /<\/(p|div|li|h\d|blockquote|pre)>|<br\s*\/?>/gi,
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

// What was typed in the box as the rich text a message is stored as: the
// chat set of Markdown (renderChatMarkdown), each web address a link and each
// picked "@Name" still in the text a mention, both outside code only.
export function textToHTML(text: string, mentions: MentionPick[] = []): string {
  const source = text.trim()
  if (!source) return ''
  // a picked name stands in as a private-use token, so Markdown cannot split it
  const picks = mentions.filter(m => m.label && source.includes(`@${m.label}`))
  const token = (i: number) => `\uE000${i}\uE001`
  let marked = source
  picks.forEach((p, i) => (marked = marked.split(`@${p.label}`).join(token(i))))
  const unmark = (s: string) =>
    s.replace(/\uE000(\d+)\uE001/g, (_, i) => `@${picks[Number(i)].label}`)

  const doc = new DOMParser().parseFromString(renderChatMarkdown(marked), 'text/html')
  const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT)
  const texts: Text[] = []
  for (let n = walker.nextNode(); n; n = walker.nextNode()) texts.push(n as Text)
  for (const node of texts) {
    const parent = node.parentElement
    const value = node.nodeValue || ''
    // the line breaks the renderer writes between tags
    if (!value.trim() && parent && !parent.closest('pre, p, li')) {
      node.remove()
      continue
    }
    if (node.previousSibling?.nodeName === 'BR' && value.startsWith('\n')) {
      node.nodeValue = value.slice(1)
    }
    if (parent?.closest('code, a')) {
      node.nodeValue = unmark(node.nodeValue || '')
      continue
    }
    const plain = unmark(node.nodeValue || '')
    const escaped = escapeHTML(plain)
    const html = linkMentions(linkifyEscaped(escaped), picks)
    if (html === escaped) {
      node.nodeValue = plain
      continue
    }
    const tpl = doc.createElement('template')
    tpl.innerHTML = html
    node.replaceWith(tpl.content)
  }
  return doc.body.innerHTML
}

// A message's rich text back as the Markdown typed for it, for the edit box:
// renders to the same rich text through textToHTML. Text that Markdown would
// read as markup is escaped where it would; mention chips are their "@Name".
export function htmlToMarkdown(html: string): string {
  if (!html) return ''
  const doc = new DOMParser().parseFromString(html, 'text/html')
  return blocks(doc.body)
    .join('\n\n')
    .replace(/\n{3,}/g, '\n\n')
    .trim()
}

const BLOCK = new Set(['P', 'PRE', 'BLOCKQUOTE', 'UL', 'OL', 'DIV'])

// The Markdown blocks a node's children make, inline runs gathered into one.
function blocks(node: Node): string[] {
  const out: string[] = []
  let run: Node[] = []
  const flush = () => {
    const text = inline(run).trim()
    if (text) out.push(text)
    run = []
  }
  for (const child of node.childNodes) {
    if (child.nodeType === 1 && BLOCK.has(child.nodeName)) {
      flush()
      const b = block(child as Element)
      if (b) out.push(b)
    } else {
      run.push(child)
    }
  }
  flush()
  return out
}

function block(el: Element): string {
  switch (el.nodeName) {
    case 'PRE': {
      const code = el.querySelector('code')
      const lang = /language-([\w+#-]+)/.exec(code?.className || '')?.[1] || ''
      const text = (code || el).textContent || ''
      const body = text.replace(/\n$/, '')
      const ticks = '`'.repeat(Math.max(3, longestRun(body, '`') + 1))
      return `${ticks}${lang}\n${body}\n${ticks}`
    }
    case 'BLOCKQUOTE':
      return blocks(el)
        .join('\n\n')
        .split('\n')
        .map(l => (l ? `> ${l}` : '>'))
        .join('\n')
    case 'UL':
    case 'OL': {
      const ordered = el.nodeName === 'OL'
      let n = Number(el.getAttribute('start') || 1)
      const items = [...el.children].filter(c => c.nodeName === 'LI')
      return items
        .map(li => {
          const marker = ordered ? `${n++}. ` : '- '
          const pad = ' '.repeat(marker.length)
          const body = blocks(li).join('\n')
          return body
            .split('\n')
            .map((l, i) => (i ? (l ? pad + l : '') : marker + l))
            .join('\n')
        })
        .join('\n')
    }
    default:
      return inline([...el.childNodes])
  }
}

function inline(nodes: Node[]): string {
  let out = ''
  for (const node of nodes) {
    if (node.nodeType === 3) {
      out += escapeMarkdown(node.nodeValue || '')
      continue
    }
    if (node.nodeType !== 1) continue
    const el = node as Element
    const inner = () => inline([...el.childNodes])
    switch (el.nodeName) {
      case 'BR':
        out += '\n'
        break
      case 'STRONG':
      case 'B':
        out += `**${inner()}**`
        break
      case 'EM':
      case 'I':
        out += `_${inner()}_`
        break
      case 'S':
      case 'DEL':
        out += `~~${inner()}~~`
        break
      case 'CODE': {
        const text = el.textContent || ''
        const ticks = '`'.repeat(longestRun(text, '`') + 1)
        const pad = text.startsWith('`') || text.endsWith('`') ? ' ' : ''
        out += `${ticks}${pad}${text}${pad}${ticks}`
        break
      }
      case 'A': {
        const href = el.getAttribute('href') || ''
        const text = el.textContent || ''
        out += !href || text === href ? text : `[${inner()}](${href})`
        break
      }
      case 'SPAN':
        out += el.matches('[data-type="mention"]')
          ? `@${el.getAttribute('data-label') || (el.textContent || '').replace(/^@/, '')}`
          : inner()
        break
      default:
        out += inner()
    }
  }
  return out
}

function longestRun(text: string, ch: string): number {
  let best = 0
  let run = 0
  for (const c of text) {
    run = c === ch ? run + 1 : 0
    best = Math.max(best, run)
  }
  return best
}

// Plain text as Markdown that renders back to it: a backslash before what
// would otherwise start emphasis, code, a link, strikethrough or, at a line's
// start, a quote or list.
function escapeMarkdown(text: string): string {
  return text
    .replace(/\\(?=[!-/:-@[-`{-~])/g, '\\\\')
    .replace(/`/g, '\\`')
    .replace(/~~/g, '\\~\\~')
    .replace(/\*/g, (m, i: number, s: string) =>
      /\s/.test(s[i - 1] || ' ') && /\s/.test(s[i + 1] || ' ') ? m : '\\*',
    )
    .replace(/_/g, (m, i: number, s: string) =>
      /[\p{L}\p{N}]/u.test(s[i - 1] || '') && /[\p{L}\p{N}]/u.test(s[i + 1] || '') ? m : '\\_',
    )
    .replace(/\[(?=[^\]]*\]\()/g, '\\[')
    .replace(/<(?=[a-z][\w+.-]*:)/gi, '\\<')
    .replace(/&(?=#?\w+;)/g, '\\&')
    .replace(/^(\s*)([>+*-])(?=\s|$)/gm, '$1\\$2')
    .replace(/^(\s*)(\d+)([.)])(?=\s|$)/gm, '$1$2\\$3')
}

// Whether a message calls on the reader: it names them, or everyone, or
// replies to their message, and someone else wrote it.
export function mentionsReader(message: any, me: string): boolean {
  if (!me || String(message?.createdBy) === me || message?.deletedAt) return false
  const ids = mentionIDs(String(message?.body || ''))
  if (ids.includes(me) || ids.includes(EVERYONE)) return true
  // a reply to the reader's own message, not to an assistant's answer
  const q = message?.quote
  return !!q && !q.assistant && String(q.createdBy) === me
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

// Where each other person's read receipt sits: the newest of messages (oldest
// first) at or before how far they have read, keyed by its messageID, each
// list in the order the room lists its members. Nobody for the reader, a
// person no longer active, one who has read nothing, or one whose place is
// older than the first message held; a message still being sent holds none.
export function readReceipts(room: any, messages: any[], me: string): Record<string, string[]> {
  const out: Record<string, string[]> = {}
  if (!room?.readReceipts) return out
  const sent = messages.filter(m => !m.pending && !m.failed && m.seq > 0)
  if (!sent.length) return out
  for (const m of room.members || []) {
    const userID = String(m.userID)
    const seq = Number(m.lastReadSeq) || 0
    if (userID === me || m.inactive || seq < sent[0].seq) continue
    let at = sent[0]
    for (const s of sent) {
      if (s.seq > seq) break
      at = s
    }
    ;(out[String(at.messageID)] ||= []).push(userID)
  }
  return out
}

// When each person in a room last moved their read receipt, by userID; none
// for a person whose time the room does not carry.
export function readTimes(room: any): Record<string, string> {
  const out: Record<string, string> = {}
  for (const m of room?.members || []) if (m.lastReadAt) out[String(m.userID)] = m.lastReadAt
  return out
}

// What a reply's quote says of the message it answers: its text, an
// assistant's Markdown as plain text, or its files when it has no text,
// cut at a word to about max characters. Nothing for a deleted one.
export function quoteExcerpt(
  quote: any,
  filesLabel?: (_count: number) => string,
  max = 140,
): string {
  if (!quote || quote.deleted) return ''
  const plain = messageText({ body: quote.body })
  const raw = quote.assistant
    ? plain.replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1').replace(/[#*_`>~|]/g, '')
    : plain
  const text = raw.replace(/\s+/g, ' ').trim()
  const files = Number(quote.attachments) || 0
  if (!text) return files ? `📎 ${filesLabel ? filesLabel(files) : files}` : ''
  if (text.length <= max) return text
  const cut = text.slice(0, max)
  const space = cut.lastIndexOf(' ')
  return `${(space > max * 0.6 ? cut.slice(0, space) : cut).trimEnd()}…`
}
