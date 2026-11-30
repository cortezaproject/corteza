import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { LOGO_AFTER_MS, LOGO_AT_LEAST_MS, useBootSplash } from './bootSplash'

describe('useBootSplash', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('covers the app from the start, without the logo', () => {
    const splash = useBootSplash()
    expect(splash.covering.value).toBe(true)
    expect(splash.logo.value).toBe(false)
  })

  it('uncovers a quick start at once, the logo never shown', () => {
    const splash = useBootSplash()
    vi.advanceTimersByTime(LOGO_AFTER_MS - 1)
    splash.done()
    expect(splash.covering.value).toBe(false)
    vi.advanceTimersByTime(5000)
    expect(splash.logo.value).toBe(false)
  })

  it('shows the logo once the start has taken longer than a quick one', () => {
    const splash = useBootSplash()
    vi.advanceTimersByTime(LOGO_AFTER_MS)
    expect(splash.logo.value).toBe(true)
    expect(splash.covering.value).toBe(true)
  })

  it('keeps a logo just shown on screen for its least time', () => {
    const splash = useBootSplash()
    vi.advanceTimersByTime(LOGO_AFTER_MS + 100)
    splash.done()
    expect(splash.covering.value).toBe(true)
    vi.advanceTimersByTime(LOGO_AT_LEAST_MS - 100 - 1)
    expect(splash.covering.value).toBe(true)
    vi.advanceTimersByTime(1)
    expect(splash.covering.value).toBe(false)
    expect(splash.logo.value).toBe(false)
  })

  it('uncovers a slow start as soon as it is done', () => {
    const splash = useBootSplash()
    vi.advanceTimersByTime(LOGO_AFTER_MS + LOGO_AT_LEAST_MS + 2000)
    expect(splash.covering.value).toBe(true)
    splash.done()
    vi.advanceTimersByTime(0)
    expect(splash.covering.value).toBe(false)
  })

  it('stays uncovered when done is called again', () => {
    const splash = useBootSplash()
    splash.done()
    splash.done()
    vi.advanceTimersByTime(5000)
    expect(splash.covering.value).toBe(false)
    expect(splash.logo.value).toBe(false)
  })
})
