// node --test dev/agent/shotdiff.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { cluster, compareRGBA } from './shotdiff.mjs'

// A w×h white image, with the given pixels painted black.
function image(w, h, black = []) {
  const px = new Uint8ClampedArray(w * h * 4).fill(255)
  for (const [x, y] of black) px.fill(0, (y * w + x) * 4, (y * w + x) * 4 + 3)
  return px
}

test('identical images change nothing', () => {
  const cmp = compareRGBA(image(64, 64), 64, 64, image(64, 64), 64, 64)
  assert.equal(cmp.changed, 0)
  assert.deepEqual(cluster(cmp.cells, cmp.cols, cmp.rows), [])
})

test('a difference under the threshold is anti-aliasing, not change', () => {
  const b = image(32, 32)
  b[0] = b[1] = b[2] = 240
  assert.equal(compareRGBA(image(32, 32), 32, 32, b, 32, 32).changed, 0)
})

test('one changed pixel marks its cell', () => {
  const cmp = compareRGBA(image(64, 64), 64, 64, image(64, 64, [[40, 5]]), 64, 64)
  assert.equal(cmp.changed, 1)
  assert.deepEqual(cluster(cmp.cells, cmp.cols, cmp.rows), [
    { x: 32, y: 0, w: 16, h: 16, cells: 1 },
  ])
})

test('nearby changes join, distant ones stay apart, largest first', () => {
  const black = [
    [1, 1],
    [33, 1], // two cells on: within the gap of the first
    [200, 200],
  ]
  const cmp = compareRGBA(image(256, 256), 256, 256, image(256, 256, black), 256, 256)
  const boxes = cluster(cmp.cells, cmp.cols, cmp.rows)
  assert.equal(boxes.length, 2)
  assert.deepEqual(boxes[0], { x: 0, y: 0, w: 48, h: 16, cells: 2 })
  assert.deepEqual(boxes[1], { x: 192, y: 192, w: 16, h: 16, cells: 1 })
})

test('a taller after image counts its new rows as changed', () => {
  const cmp = compareRGBA(image(32, 32), 32, 32, image(32, 48), 32, 48)
  assert.equal(cmp.changed, 32 * 16)
  assert.deepEqual(cluster(cmp.cells, cmp.cols, cmp.rows), [
    { x: 0, y: 32, w: 32, h: 16, cells: 2 },
  ])
})

test('changes stacked within the gap join into one box', () => {
  const black = [
    [1, 1],
    [1, 33],
  ]
  const cmp = compareRGBA(image(64, 64), 64, 64, image(64, 64, black), 64, 64)
  assert.deepEqual(cluster(cmp.cells, cmp.cols, cmp.rows), [{ x: 0, y: 0, w: 16, h: 48, cells: 2 }])
})
