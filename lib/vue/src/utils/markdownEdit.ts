// Edits a Markdown text box makes for its toolbar: each takes the text and
// the selection and returns the new text with the selection to restore, so
// what is stored stays the Markdown a person could have typed.

export type MarkdownEdit = { text: string; start: number; end: number }

// wrapSelection puts marker on both sides of the selection, or takes it off
// when the selection is already wrapped; with nothing selected it inserts
// placeholder between the markers and selects it.
export function wrapSelection(
  text: string,
  start: number,
  end: number,
  marker: string,
  placeholder: string,
): MarkdownEdit {
  const before = text.slice(0, start)
  const picked = text.slice(start, end)
  const after = text.slice(end)
  const m = marker.length

  if (before.endsWith(marker) && after.startsWith(marker)) {
    return { text: before.slice(0, -m) + picked + after.slice(m), start: start - m, end: end - m }
  }
  if (picked.length > 2 * m && picked.startsWith(marker) && picked.endsWith(marker)) {
    const inner = picked.slice(m, -m)
    return { text: before + inner + after, start, end: start + inner.length }
  }

  const inner = picked || placeholder
  return {
    text: before + marker + inner + marker + after,
    start: start + m,
    end: start + m + inner.length,
  }
}

// lineBounds widens a selection to the whole lines it touches.
function lineBounds(text: string, start: number, end: number): [number, number] {
  const from = text.lastIndexOf('\n', start - 1) + 1
  const nl = text.indexOf('\n', end > start && text[end - 1] === '\n' ? end - 1 : end)
  return [from, nl === -1 ? text.length : nl]
}

// prefixLines starts every line the selection touches with prefix(i), i
// counting the non-empty lines from 0, or takes the prefixes off when every
// one of those lines already carries one (own recognises it). Adding replaces
// whatever replaces matches, so turning bullets into numbered items does not
// stack the two.
export function prefixLines(
  text: string,
  start: number,
  end: number,
  prefix: (i: number) => string,
  own: RegExp,
  replaces: RegExp = own,
): MarkdownEdit {
  const [from, to] = lineBounds(text, start, end)
  const lines = text.slice(from, to).split('\n')
  const filled = lines.filter(l => l.trim() !== '')
  const remove = filled.length > 0 && filled.every(l => own.test(l))

  let i = 0
  const changed = lines.map(l => {
    if (l.trim() === '' && lines.length > 1) return l
    if (remove) return l.replace(own, '')
    return prefix(i++) + l.replace(replaces, '')
  })
  const block = changed.join('\n')
  return {
    text: text.slice(0, from) + block + text.slice(to),
    start: from,
    end: from + block.length,
  }
}

// insertLink turns the selection into a link's text, or inserts label as the
// text when nothing is selected, and selects the URL to type over.
export function insertLink(
  text: string,
  start: number,
  end: number,
  label: string,
  url = 'https://',
): MarkdownEdit {
  const shown = text.slice(start, end) || label
  const link = `[${shown}](${url})`
  const urlStart = start + shown.length + 3
  return {
    text: text.slice(0, start) + link + text.slice(end),
    start: urlStart,
    end: urlStart + url.length,
  }
}
