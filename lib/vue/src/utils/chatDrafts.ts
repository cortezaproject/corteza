import type { MentionPick } from './mentions'

// What was typed in a chat box and not sent, kept in this browser per key: its
// text and the people picked from the @ list in it.
export interface ChatDraft {
  text: string
  picks: MentionPick[]
}

// The prefix every draft is kept under; the rest of the key is the caller's,
// naming the person and the conversation.
export const DRAFT_PREFIX = 'chat.draft.'

export function readDraft(key: string): ChatDraft | null {
  if (!key) return null
  try {
    const raw = localStorage.getItem(DRAFT_PREFIX + key)
    if (!raw) return null
    const d = JSON.parse(raw)
    if (typeof d?.text !== 'string' || !d.text) return null
    return { text: d.text, picks: Array.isArray(d.picks) ? d.picks : [] }
  } catch {
    return null
  }
}

// Keeps a draft, or lets it go once its text is empty.
export function writeDraft(key: string, draft: ChatDraft) {
  if (!key) return
  try {
    if (!draft.text.trim()) localStorage.removeItem(DRAFT_PREFIX + key)
    else localStorage.setItem(DRAFT_PREFIX + key, JSON.stringify(draft))
  } catch {
    // storage refused: the draft lives as long as the box
  }
}

// Lets every draft in this browser go; signing out calls it.
export function forgetDrafts() {
  try {
    const keys: string[] = []
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i)
      if (k?.startsWith(DRAFT_PREFIX)) keys.push(k)
    }
    keys.forEach(k => localStorage.removeItem(k))
  } catch {
    // storage refused: nothing was kept
  }
}

// Whether the device points with a mouse or a trackpad, where a chat box may
// take focus as it opens; on a touch screen focus would raise the keyboard.
export function finePointer(): boolean {
  try {
    return !!window.matchMedia?.('(pointer: fine)').matches
  } catch {
    return false
  }
}
