// Below this width a navigation row stays on one line and folds what does not
// fit under More; at and above it the row wraps.
export const SMALL_SCREEN_QUERY = '(max-width: 767.98px)'

// The items that stay in a one-line row of `room` pixels: the current one, then
// as many of the rest, in order, as fit beside it. Null when not even one fits.
export function itemsThatFit(widths, room, current = -1, gap = 0) {
  const shown = current >= 0 ? [current] : []
  let used = current >= 0 ? widths[current] : 0

  for (let index = 0; index < widths.length; index++) {
    if (index === current) continue

    const next = used + (shown.length ? gap : 0) + widths[index]
    if (next > room) break

    shown.push(index)
    used = next
  }

  if (!shown.length || used > room) return null
  return shown.sort((a, b) => a - b)
}
