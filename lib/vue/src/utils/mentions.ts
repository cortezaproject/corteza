import { initialsOf, userAvatarColors, userAvatarSrc, userDisplayName } from './avatars'

// What a mention chip shows in front of the name: a picture, initials in
// their colours, or an icon (`icon`, its classes) on a tile (`tone`, its
// classes); `square` for a room's tile rather than a person's round face.
export interface MentionAvatar {
  src?: string
  initials: string
  color?: string
  bgColor?: string
  icon?: string
  tone?: string
  square?: boolean
}

type AvatarUser = Parameters<typeof userAvatarSrc>[1] & { name?: string; handle?: string }

// A colour goes into inline style, so only a hex literal is taken; icon and
// tone are class lists.
const HEX = /^#[0-9a-f]{3,8}$/i
const CLASSES = /^[\w\s:/.\-[\]!%#]*$/

export function mentionAvatarOf(baseURL: string, user: AvatarUser): MentionAvatar {
  return {
    src: userAvatarSrc(baseURL, user),
    initials: initialsOf(userDisplayName(user)),
    ...userAvatarColors(user),
  }
}

const MENTION = 'span[data-type="mention"][data-id]'

// The user IDs the mention chips in `html` name, each once.
export function mentionIDs(html: string): string[] {
  if (!html || !html.includes('data-type="mention"')) return []
  const doc = new DOMParser().parseFromString(html, 'text/html')
  return [
    ...new Set([...doc.querySelectorAll(MENTION)].map(el => el.getAttribute('data-id') || '')),
  ].filter(Boolean)
}

// Draws each mention as its avatar and the name, for display only: the
// stored chip is the span the server allow-lists, "@Name", and this changes a
// copy of it. The name is the chip's label as picked, else its text without
// the "@". `personOf` answers null for one it cannot picture, whose chip stays
// as it is. Only values built here go in — the DOM escapes the initials and
// the name, a colour must be a hex literal, icon and tone class lists, and the
// picture is the system API's URL or the assistant's logo.
export function decorateMentions(
  html: string,
  personOf: (userID: string) => MentionAvatar | null | undefined,
): string {
  if (!html || !html.includes('data-type="mention"')) return html
  const doc = new DOMParser().parseFromString(html, 'text/html')
  for (const span of doc.querySelectorAll(MENTION)) {
    const person = personOf(span.getAttribute('data-id') || '')
    if (!person) continue
    let avatar: HTMLElement
    if (person.src) {
      const img = doc.createElement('img')
      img.setAttribute('src', person.src)
      img.setAttribute('alt', '')
      avatar = img
    } else {
      avatar = doc.createElement('span')
      if (person.icon && CLASSES.test(person.icon)) {
        const glyph = doc.createElement('i')
        glyph.className = person.icon
        avatar.append(glyph)
      } else {
        avatar.textContent = person.initials
      }
      if (person.color && HEX.test(person.color)) avatar.style.color = person.color
      if (person.bgColor && HEX.test(person.bgColor)) avatar.style.backgroundColor = person.bgColor
    }
    avatar.className = 'mention-avatar'
    if (person.square) avatar.classList.add('is-square')
    if (person.tone && CLASSES.test(person.tone))
      avatar.classList.add(...person.tone.split(/\s+/).filter(Boolean))
    avatar.setAttribute('aria-hidden', 'true')
    const name = span.getAttribute('data-label') || (span.textContent || '').replace(/^@/, '')
    span.textContent = name
    span.prepend(avatar)
  }
  return doc.body.innerHTML
}

// Someone a plain-text message box can mention: a person, or everyone the
// message reaches (`EVERYONE`, written @room).
export interface MentionPick {
  userID: string
  label: string
}

export const EVERYONE = '0'

// The assistant, written @Human: a chip the server answers with an agent.
export const ASSISTANT = 'human'

// The pick that writes @Human: a chip puts the @ before its label.
export const ASSISTANT_PICK: MentionPick = { userID: ASSISTANT, label: '@Human'.slice(1) }

// How a mention is written: "@" and the name, the name's own "@" when it
// starts with one.
export const mentionText = (label: string) => (label.startsWith('@') ? label : `@${label}`)

// The "@word" typed up to the caret, if the caret ends one: where its "@"
// is and the letters after it.
export function mentionQueryAt(text: string, caret: number) {
  const m = /(?:^|[\s(["'])@([\p{L}\p{N}._-]{0,30})$/u.exec(text.slice(0, caret))
  return m ? { start: caret - m[1].length - 1, query: m[1] } : null
}

// The text with the "@word" from start to caret replaced by the label's
// mention text and a space, and where the caret goes after it.
export function insertMention(text: string, start: number, caret: number, label: string) {
  const after = text.slice(caret)
  const put = `${mentionText(label)}${after.startsWith(' ') ? '' : ' '}`
  return { text: text.slice(0, start) + put + after, caret: start + put.length }
}

// The candidates a word of whose label or handle starts with query, in the
// order given.
export function matchMentions<T extends { label: string; handle?: string }>(
  candidates: T[],
  query: string,
  limit = 8,
): T[] {
  const q = query.toLocaleLowerCase()
  const starts = (s = '') =>
    s.toLocaleLowerCase().startsWith(q) ||
    s
      .toLocaleLowerCase()
      .split(/[\s._-]+/)
      .some(w => w.startsWith(q))
  return candidates.filter(c => !q || starts(c.label) || starts(c.handle)).slice(0, limit)
}

const escapeAttr = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const escapeText = (s: string) =>
  s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
const escapeRegExp = (s: string) => s.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

// The chip a mention is stored as: the span the server allow-lists.
export function mentionChip(pick: MentionPick): string {
  return `<span data-type="mention" class="mention" data-id="${escapeAttr(pick.userID)}" data-label="${escapeAttr(pick.label)}" data-mention-suggestion-char="@">${escapeText(mentionText(pick.label))}</span>`
}

// HTML-escaped text with each picked mention text in it made a chip; the
// longest label wins where one starts another, and a label must end at a
// word's end. A pick whose text was changed is plain text again.
export function linkMentions(escaped: string, picks: MentionPick[]): string {
  const byLabel = new Map<string, MentionPick>()
  for (const p of picks) {
    if (p.label && (/^\d+$/.test(p.userID) || p.userID === ASSISTANT)) {
      byLabel.set(escapeText(mentionText(p.label)), p)
    }
  }
  if (!byLabel.size) return escaped
  const labels = [...byLabel.keys()].sort((a, b) => b.length - a.length).map(escapeRegExp)
  const re = new RegExp(`(${labels.join('|')})(?![\\p{L}\\p{N}_])`, 'gu')
  return escaped.replace(re, (_, label) => mentionChip(byLabel.get(label)!))
}

// The mentions in rich text, each once, as picks for a plain-text box.
export function mentionPicks(html: string): MentionPick[] {
  if (!html || !html.includes('data-type="mention"')) return []
  const doc = new DOMParser().parseFromString(html, 'text/html')
  const out = new Map<string, MentionPick>()
  for (const span of doc.querySelectorAll(MENTION)) {
    const userID = span.getAttribute('data-id') || ''
    const label = span.getAttribute('data-label') || (span.textContent || '').replace(/^@/, '')
    if (userID && label && !out.has(userID)) out.set(userID, { userID, label })
  }
  return [...out.values()]
}
