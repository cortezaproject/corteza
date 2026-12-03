// How wide headline figures are drawn: each tile between tileMin and tileMax,
// at most a few to a row, and the frame around them no wider than its tiles.

export const tileMinRem = 9

// A group's tile holds labels beside values, so it keeps more room.
export const groupTileMinRem = 11
export const tileMaxRem = 13

// The most tiles side by side: all of them up to four, else rows of even
// length (five or six as two rows of three).
export function tilesPerRow(count: number) {
  return count <= 4 ? Math.max(count, 1) : Math.ceil(count / 2)
}

// The narrowest frame, wide enough for a view's title and kind on one line.
export const frameMinRem = 16

// The frame's width: one full row of tiles, never wider than the reply.
export function tilesWidth(count: number) {
  const rem = Math.max(tilesPerRow(count) * tileMaxRem, frameMinRem)
  return { width: `${rem}rem`, maxWidth: '100%' }
}

// The tile grid's columns: as many as tilesPerRow while each keeps its
// least width, fewer in a narrow chat.
export function tileColumns(count: number, grouped = false) {
  const n = tilesPerRow(count)
  const min = grouped ? groupTileMinRem : tileMinRem
  return `repeat(auto-fit, minmax(max(${min}rem, calc(100% / ${n} - 1px)), 1fr))`
}
