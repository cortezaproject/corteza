// Spreading a force layout so a diagram's nodes do not cover each other.
//
// A force simulation places node centres; it knows nothing of a tile's size or
// of the name drawn beside it, so a busy hub ends with names over tiles. This
// scales the centres to the drawing area, then pushes apart every pair of
// boxes (tile and name) that still overlap, along the axis that needs the
// smaller move.

// The width a name takes beside its tile, at the diagram's label size.
export const labelWidth = (name, max = 150) => Math.min(max, String(name || '').length * 7)

// `nodes` are { key, x, y, w, h }: the force position and the box the node
// draws, its tile centred on (x, y) and its name to the right. Returns
// { [key]: [x, y] } inside `width` × `height`, grown where overlaps needed it.
export function spread(nodes, width, height, { tile = 38, gap = 8, rounds = 400 } = {}) {
  if (!nodes.length) return {}

  const xs = nodes.map(n => n.x)
  const ys = nodes.map(n => n.y)
  const [minX, maxX, minY, maxY] = [
    Math.min(...xs),
    Math.max(...xs),
    Math.min(...ys),
    Math.max(...ys),
  ]
  const scale = (v, lo, hi, size) => (hi > lo ? ((v - lo) / (hi - lo)) * size : size / 2)

  const boxes = nodes.map(n => ({
    key: n.key,
    x: scale(n.x, minX, maxX, width),
    y: scale(n.y, minY, maxY, height),
    w: n.w,
    h: n.h,
  }))

  const left = b => b.x - tile / 2
  const top = b => b.y - b.h / 2

  for (let round = 0; round < rounds; round++) {
    let moved = false
    for (let i = 0; i < boxes.length; i++) {
      for (let j = i + 1; j < boxes.length; j++) {
        const a = boxes[i]
        const b = boxes[j]
        const dx = Math.min(left(a) + a.w, left(b) + b.w) - Math.max(left(a), left(b)) + gap
        const dy = Math.min(top(a) + a.h, top(b) + b.h) - Math.max(top(a), top(b)) + gap
        if (dx <= 0 || dy <= 0) continue
        moved = true
        if (dy <= dx) {
          const dir = a.y <= b.y ? 1 : -1
          a.y -= (dir * dy) / 2
          b.y += (dir * dy) / 2
        } else {
          const dir = a.x <= b.x ? 1 : -1
          a.x -= (dir * dx) / 2
          b.x += (dir * dx) / 2
        }
      }
    }
    if (!moved) break
  }

  return Object.fromEntries(boxes.map(b => [b.key, [b.x, b.y]]))
}
