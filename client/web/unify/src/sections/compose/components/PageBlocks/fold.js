// Folding a page block down to its header, on a page grid.
//
// A folded block keeps its place and gives up the rows under its header. A
// block below it moves up by what the blocks above it in its columns gave up —
// never more than the least of them, so the gaps the author left stay and
// nothing overlaps. A block with nothing above it in any of its columns stays.

// The grid's row height and the room each item loses to margin and border,
// in pixels; see Grid.vue's gridstack options.
const CELL_HEIGHT = 10
const ITEM_INSET = 2 * 6 + 2 * 2

/**
 * The rows a block folded to a header of the given height takes.
 */
export function foldedRows(headerPx) {
  return Math.max(1, Math.ceil((headerPx + ITEM_INSET) / CELL_HEIGHT))
}

/**
 * Where each item of a multi-column grid sits with some of them folded.
 *
 * @param {Array<{id: string, x: number, y: number, w: number, h: number}>} items
 *   the layout with nothing folded
 * @param {Map<string, number>} folded rows each folded item keeps, by id
 * @returns {Map<string, {x: number, y: number, w: number, h: number}>}
 */
export function foldLayout(items, folded) {
  // Per column: the bottom of the last item placed in it, unfolded and folded.
  const bottom = new Map()
  const foldedBottom = new Map()
  const out = new Map()

  const sorted = [...items].sort((a, b) => a.y - b.y || a.x - b.x)
  for (const it of sorted) {
    let shift = Infinity
    for (let c = it.x; c < it.x + it.w; c++) {
      if (bottom.has(c)) shift = Math.min(shift, bottom.get(c) - foldedBottom.get(c))
    }
    if (shift === Infinity) shift = 0

    const y = it.y - shift
    const h = folded.has(it.id) ? Math.min(folded.get(it.id), it.h) : it.h
    out.set(it.id, { x: it.x, y, w: it.w, h })

    for (let c = it.x; c < it.x + it.w; c++) {
      bottom.set(c, it.y + it.h)
      foldedBottom.set(c, y + h)
    }
  }

  return out
}

// The viewer's own choice per block, kept in this browser. A block ID is only
// unique within its page, so the key carries both. Storage can be missing or
// refuse (private windows); the block then starts as authored.
const storageKey = (pageID, blockID) => `compose.page.${pageID}.block.${blockID}.collapsed`

export function readFolded(pageID, blockID) {
  try {
    const v = window.localStorage.getItem(storageKey(pageID, blockID))
    return v === null ? undefined : v === '1'
  } catch {
    return undefined
  }
}

export function writeFolded(pageID, blockID, collapsed) {
  try {
    window.localStorage.setItem(storageKey(pageID, blockID), collapsed ? '1' : '0')
  } catch {
    // the choice lasts only as long as the page
  }
}
