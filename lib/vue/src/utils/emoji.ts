// Emoji in plain text: the ":word" being typed, the emoji it may stand for,
// putting one into the text, and whether a text is nothing but emoji; and the
// emoji list itself, loaded on demand.

// An emoji as the lists offer it: the character and the names it goes by.
export interface EmojiEntry {
  emoji: string
  name: string
  shortcodes: string[]
  tags: string[]
}

// What a list shows for one emoji: the character and the shortcode matched.
export interface EmojiPick {
  emoji: string
  shortcode: string
}

// The ":word" right before caret, at the start of the text or after a space
// or an opening bracket or quote, two to thirty characters long; null when
// there is none.
export function emojiQueryAt(text: string, caret: number) {
  const m = /(?:^|[\s(["']):([\p{L}\p{N}_+-]{2,30})$/u.exec(text.slice(0, caret))
  return m ? { start: caret - m[1].length - 1, query: m[1] } : null
}

// Up to limit emoji for query: shortcodes that start with it first, then
// shortcodes with a word that starts with it, then names, then tags.
export function matchEmoji(list: EmojiEntry[], query: string, limit = 8): EmojiPick[] {
  const q = query.toLowerCase()
  const tiers: EmojiPick[][] = [[], [], [], []]
  for (const e of list) {
    if (!e.emoji) continue
    const codes = e.shortcodes || []
    const starts = codes.find(c => c.toLowerCase().startsWith(q))
    if (starts) {
      tiers[0].push({ emoji: e.emoji, shortcode: starts })
      continue
    }
    const word = codes.find(c =>
      c
        .toLowerCase()
        .split(/[_-]+/)
        .some(w => w.startsWith(q)),
    )
    const shortcode = codes[0] || e.name
    if (word) tiers[1].push({ emoji: e.emoji, shortcode: word })
    else if ((e.name || '').toLowerCase().startsWith(q))
      tiers[2].push({ emoji: e.emoji, shortcode })
    else if ((e.tags || []).some(t => t.toLowerCase().startsWith(q)))
      tiers[3].push({ emoji: e.emoji, shortcode })
  }
  return tiers.flat().slice(0, limit)
}

// The text with what lies from start to end replaced by emoji, a space after
// it unless one follows, and where the caret goes.
export function insertEmoji(text: string, start: number, end: number, emoji: string, space = true) {
  const after = text.slice(end)
  const put = emoji + (space && !after.startsWith(' ') ? ' ' : '')
  return { text: text.slice(0, start) + put + after, caret: start + put.length }
}

const PICTOGRAPH = /\p{Extended_Pictographic}|\p{Regional_Indicator}|⃣/u
const LETTER = /\p{L}/u

// Whether text is one to max emoji and nothing else but spaces; a skin tone,
// a flag or a family counts as one.
export function isEmojiOnly(text: string, max = 3): boolean {
  const bare = text.replace(/\s+/g, '')
  if (!bare) return false
  const segments = graphemes(bare)
  if (segments.length > max) return false
  return segments.every(g => PICTOGRAPH.test(g) && !LETTER.test(g))
}

function graphemes(s: string): string[] {
  const Seg = (Intl as any).Segmenter
  if (Seg)
    return Array.from(
      new Seg(undefined, { granularity: 'grapheme' }).segment(s),
      (x: any) => x.segment,
    )
  return Array.from(s)
}

let emojiList: Promise<EmojiEntry[]> | undefined

// tiptap's emoji list (half a megabyte), loaded on the first call and kept; a
// failed load is retried on the next.
export function loadEmojiData(): Promise<EmojiEntry[]> {
  emojiList ??= import('@tiptap/extension-emoji')
    .then(m => m.emojis as unknown as EmojiEntry[])
    .catch(e => {
      emojiList = undefined
      throw e
    })
  return emojiList
}
