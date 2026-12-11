import { mentionText, type MentionPick } from '../../../utils/mentions'

// One paragraph's content for text as a message box holds it: each picked
// "@Name" a mention chip (the longest name first, only at a word's end), each
// line break a hard break, the rest text.
export function textToNodes(text: string, picks: MentionPick[]): any[] {
  const byText = new Map<string, MentionPick>()
  for (const p of picks) if (p.label) byText.set(mentionText(p.label), p)
  const names = [...byText.keys()]
    .sort((a, b) => b.length - a.length)
    .map(n => n.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'))
  const re = names.length ? new RegExp(`(${names.join('|')})(?![\\p{L}\\p{N}_])`, 'gu') : null

  const out: any[] = []
  const pushText = (s: string) => {
    s.split('\n').forEach((part, i) => {
      if (i) out.push({ type: 'hardBreak' })
      if (part) out.push({ type: 'text', text: part })
    })
  }
  let at = 0
  if (re) {
    for (const m of text.matchAll(re)) {
      const pick = byText.get(m[1])!
      pushText(text.slice(at, m.index))
      out.push({
        type: 'mention',
        attrs: { id: pick.userID, label: pick.label, mentionSuggestionChar: '@' },
      })
      at = (m.index ?? 0) + m[1].length
    }
  }
  pushText(text.slice(at))
  return out
}
