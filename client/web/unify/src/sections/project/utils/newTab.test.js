import { afterEach, describe, expect, it, vi } from 'vitest'
import { openInNewTab } from './newTab'

describe('openInNewTab', () => {
  afterEach(() => vi.restoreAllMocks())

  it('opens the tab before waiting, then points it at the address', async () => {
    const tab = { location: { href: '' }, close: vi.fn() }
    const open = vi.spyOn(window, 'open').mockReturnValue(tab)
    let resolve
    const done = openInNewTab(() => new Promise(r => (resolve = r)))
    expect(open).toHaveBeenCalledTimes(1)
    resolve('/agentic/agents/7')
    await done
    expect(tab.location.href).toBe('/agentic/agents/7')
    expect(tab.close).not.toHaveBeenCalled()
  })

  it('closes the tab and rethrows when the address fails', async () => {
    const tab = { location: { href: '' }, close: vi.fn() }
    vi.spyOn(window, 'open').mockReturnValue(tab)
    await expect(openInNewTab(() => Promise.reject(new Error('no')))).rejects.toThrow('no')
    expect(tab.close).toHaveBeenCalled()
  })
})
