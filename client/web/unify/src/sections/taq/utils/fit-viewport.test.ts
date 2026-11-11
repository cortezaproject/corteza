import { describe, it, expect } from 'vitest'
import { FIT_OPEN_MAX_ZOOM, FIT_PAD, fitViewport, withAddTrigger } from './fit-viewport'

// Fitting places the flow in the canvas left uncovered by the top-left cards
// and the open side panels.

const screen = (
  b: { x: number; y: number; width: number; height: number },
  v: ReturnType<typeof fitViewport>,
) => ({
  left: v.x + b.x * v.zoom,
  top: v.y + b.y * v.zoom,
  right: v.x + (b.x + b.width) * v.zoom,
  bottom: v.y + (b.y + b.height) * v.zoom,
})

describe('fitViewport', () => {
  const flow = { x: -200, y: 50, width: 1200, height: 900 }

  it('keeps the flow below the cards and left of the side panel', () => {
    const area = { width: 1140, height: 784, top: 160, right: 450 }
    const s = screen(flow, fitViewport(flow, area))
    expect(s.top).toBeGreaterThanOrEqual(area.top + FIT_PAD - 0.01)
    expect(s.right).toBeLessThanOrEqual(area.width - area.right - FIT_PAD + 0.01)
    expect(s.left).toBeGreaterThanOrEqual(FIT_PAD - 0.01)
    expect(s.bottom).toBeLessThanOrEqual(area.height - FIT_PAD + 0.01)
  })

  it('zooms a small flow in to fill the free area, up to 150%, centred', () => {
    const small = { x: 0, y: 0, width: 300, height: 200 }
    const area = { width: 1000, height: 800, top: 200, right: 400 }
    const v = fitViewport(small, area)
    expect(v.zoom).toBe(1.5)
    const s = screen(small, v)
    expect((s.left + s.right) / 2).toBeCloseTo((1000 - 400) / 2)
    expect((s.top + s.bottom) / 2).toBeCloseTo(200 + (800 - 200) / 2)
  })

  it('opens a small flow at no more than 100%', () => {
    const tiny = { x: 0, y: 0, width: 100, height: 50 }
    const area = { width: 1000, height: 800, top: 0, right: 0 }
    expect(fitViewport(tiny, area).zoom).toBe(1.5)
    expect(fitViewport(tiny, area, FIT_OPEN_MAX_ZOOM).zoom).toBe(1)
  })

  it('zooms out below 50% for a flow that needs it, but not past 20%', () => {
    const area = { width: 1000, height: 800, top: 0, right: 0 }
    expect(fitViewport({ x: 0, y: 0, width: 3000, height: 500 }, area).zoom).toBeCloseTo(
      (1000 - 2 * FIT_PAD) / 3000,
    )
    expect(fitViewport({ x: 0, y: 0, width: 50000, height: 500 }, area).zoom).toBe(0.2)
  })

  it('counts the Add trigger card beside the rightmost trigger', () => {
    const flow = { x: 0, y: 0, width: 300, height: 400 }
    // trigger at x 0, 300 wide: the card spans 348 to 648
    expect(withAddTrigger(flow, { x: 0, width: 300 })).toEqual({ ...flow, width: 648 })
    expect(withAddTrigger(flow, undefined)).toBe(flow)
    const wide = { x: 0, y: 0, width: 2000, height: 400 }
    expect(withAddTrigger(wide, { x: 0, width: 300 }).width).toBe(2000)
  })
})
