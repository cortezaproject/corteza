import { describe, expect, it } from 'vitest'
import { tileFlex, tilesPerRow, tilesWidth } from './metricTiles'

describe('tilesWidth', () => {
  // TL;DR: the frame is one row of tiles wide, never wider than the reply;
  // one tile keeps room for the title; five or six tiles make two even rows.
  it('is as wide as one row of tiles', () => {
    expect(tilesWidth(2)).toEqual({ width: '26rem', maxWidth: '100%' })
    expect(tilesWidth(1).width).toBe('16rem')
    expect([1, 2, 3, 4, 5, 6].map(tilesPerRow)).toEqual([1, 2, 3, 4, 3, 3])
  })
})

describe('tileFlex', () => {
  // TL;DR: a tile grows from its share of a row that holds them all at their
  // least width (9rem, a group's 11rem), else from the whole row.
  it('shares a row that holds them all, else takes the whole row', () => {
    expect(tileFlex(3)).toBe('1 1 max(calc(100% / 3 - 1px), min(100%, calc((27rem - 100%) * 999)))')
    expect(tileFlex(5, true)).toBe(
      '1 1 max(calc(100% / 3 - 1px), min(100%, calc((33rem - 100%) * 999)))',
    )
  })
})
