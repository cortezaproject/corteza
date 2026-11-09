// The name Home greets a person by: their full name as their profile holds it,
// titles included, else their handle or email; '' when they have none.
export function greetingName(user) {
  return String(user?.name || user?.handle || user?.email || '')
    .trim()
    .replace(/\s+/g, ' ')
}

// The name a sentence calls the person by: the first word after any titles
// (words ending in a full stop, as in "dr." or "dipl. inž."), else the first
// word; '' when there is none.
export function firstName(name) {
  const words = String(name || '')
    .trim()
    .split(/\s+/)
    .filter(Boolean)
  const lastTitle = words.findLastIndex(w => w.endsWith('.'))
  return words[lastTitle + 1] || words[0] || ''
}
