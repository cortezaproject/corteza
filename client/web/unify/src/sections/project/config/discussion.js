// The text of a discussion message: its paragraphs and list items as lines,
// mentions as their @label, blank lines between paragraphs.
export const messageText = html => {
  if (!html) return ''
  const doc = new DOMParser().parseFromString(String(html), 'text/html')
  doc.querySelectorAll('br').forEach(br => br.replaceWith('\n'))
  const blocks = [...doc.body.querySelectorAll('p, li, h1, h2, h3, h4, h5, h6, blockquote, pre')]
    .filter(el => !el.parentElement.closest('p, li, blockquote'))
    .map(el => el.textContent.replace(/[ \t]+/g, ' ').trim())
    .filter(Boolean)
  const text = blocks.length ? blocks.join('\n\n') : doc.body.textContent.trim()
  return text.replace(/\n{3,}/g, '\n\n')
}

const TITLE_LENGTH = 120

// The title of a backlog item made from a message: its first line, cut to a
// title's length.
export const backlogTitle = text => {
  const line =
    String(text || '')
      .split('\n')
      .find(l => l.trim()) || ''
  const trimmed = line.trim()
  return trimmed.length <= TITLE_LENGTH
    ? trimmed
    : `${trimmed.slice(0, TITLE_LENGTH - 1).trimEnd()}…`
}

// Whether a message's body mentions userID.
export const mentions = (html, userID) =>
  !!userID && new RegExp(`data-id="${userID}"`).test(String(html || ''))

// Who the composer offers after @: the eligible people whose name holds the
// query, by name, at most `limit`.
export const mentionMatches = (people, query, limit = 8) => {
  const q = String(query || '')
    .trim()
    .toLowerCase()
  return people
    .filter(p => !q || p.label.toLowerCase().includes(q))
    .sort((a, b) => a.label.localeCompare(b.label))
    .slice(0, limit)
}
