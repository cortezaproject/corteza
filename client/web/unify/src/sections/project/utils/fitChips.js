// How many chips of the given widths fit on one line `avail` wide, `gap`
// apart: all of them when they fit, otherwise as many as leave room for a
// trailing "+N more" chip `more` wide, and never fewer than one.
export function fitChips(widths, { gap = 0, more = 0, avail = 0 } = {}) {
  const n = widths.length
  const span = k => widths.slice(0, k).reduce((sum, w) => sum + w, 0) + gap * Math.max(0, k - 1)
  const room = avail + 0.5

  if (span(n) <= room) return n

  let k = 0
  while (k < n - 1 && span(k + 1) + gap + more <= room) k++
  return Math.max(1, k)
}
