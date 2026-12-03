import { describe, expect, it } from 'vitest'
import { tilesPerRow, tilesWidth } from './metricTiles'

describe('tilesWidth', () => {
  // TL;DR: the frame is one row of tiles wide, never wider than the reply;
  // one tile keeps room for the title; five or six tiles make two even rows.
  it('is as wide as one row of tiles', () => {
    expect(tilesWidth(2)).toEqual({ width: '26rem', maxWidth: '100%' })
    expect(tilesWidth(1).width).toBe('16rem')
    expect([1, 2, 3, 4, 5, 6].map(tilesPerRow)).toEqual([1, 2, 3, 4, 3, 3])
  })
})
