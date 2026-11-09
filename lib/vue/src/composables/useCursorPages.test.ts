import { describe, expect, it, vi } from 'vitest'
import { useCursorPages } from './useCursorPages'

// Rows 25 down to 1, newest first, read as "the rows below this one".
const ALL = Array.from({ length: 25 }, (_, i) => ({ id: String(25 - i) }))

function source() {
  const fetch = vi.fn(async (cursor: string, limit: number) => {
    const start = cursor ? ALL.findIndex(r => r.id === cursor) + 1 : 0
    return ALL.slice(start, start + limit)
  })
  const pages = useCursorPages({ fetch, cursorOf: r => r.id, limit: 10 })
  const ids = () => pages.rows.value.map(r => r.id)
  return { fetch, pages, ids }
}

describe('useCursorPages', () => {
  it('reads the first page from the top', async () => {
    const { pages, ids, fetch } = source()
    await pages.first()
    expect(fetch).toHaveBeenLastCalledWith('', 10)
    expect(ids()[0]).toBe('25')
    expect(pages.page.value).toBe(1)
    expect(pages.pagination.value).toEqual({ page: 1, limit: 10, prevPage: '', nextPage: 'next' })
  })

  it('pages forward on the last row and back to the cursor it came from', async () => {
    const { pages, ids, fetch } = source()
    await pages.first()
    await pages.next()
    expect(fetch).toHaveBeenLastCalledWith('16', 10)
    expect(ids()[0]).toBe('15')
    await pages.next()
    expect(ids()).toEqual(['5', '4', '3', '2', '1'])
    expect(pages.hasNext.value).toBe(false)
    await pages.prev()
    expect(fetch).toHaveBeenLastCalledWith('16', 10)
    expect(ids()[0]).toBe('15')
    expect(pages.page.value).toBe(2)
    await pages.prev()
    expect(ids()[0]).toBe('25')
    expect(pages.hasPrev.value).toBe(false)
  })

  it('stays on a full last page when the next one comes back empty', async () => {
    const fetch = vi.fn(async (cursor: string) => (cursor ? [] : ALL.slice(0, 10)))
    const pages = useCursorPages({ fetch, cursorOf: r => r.id, limit: 10 })
    await pages.first()
    await pages.next()
    expect(pages.rows.value[0].id).toBe('25')
    expect(pages.page.value).toBe(1)
    expect(pages.hasNext.value).toBe(false)
  })

  it('goes back to the first page on a new page size', async () => {
    const { pages, ids, fetch } = source()
    await pages.first()
    await pages.next()
    await pages.onPageChange({ page: 1, limit: 20 })
    expect(fetch).toHaveBeenLastCalledWith('', 20)
    expect(ids()).toHaveLength(20)
    expect(pages.page.value).toBe(1)
  })

  it('follows CResourceList page changes', async () => {
    const { pages, ids } = source()
    await pages.first()
    await pages.onPageChange({ page: 2 })
    expect(ids()[0]).toBe('15')
    await pages.onPageChange({ page: 3 })
    await pages.onPageChange({ page: 1 })
    expect(ids()[0]).toBe('25')
  })

  it('drops a response a later read has overtaken', async () => {
    let release: (v: { id: string }[]) => void = () => {}
    const fetch = vi
      .fn()
      .mockImplementationOnce(() => new Promise(r => (release = r)))
      .mockImplementationOnce(async () => [{ id: 'fresh' }])
    const pages = useCursorPages({ fetch, cursorOf: (r: { id: string }) => r.id, limit: 10 })
    const stale = pages.first()
    await pages.first()
    release([{ id: 'stale' }])
    await stale
    expect(pages.rows.value.map(r => r.id)).toEqual(['fresh'])
  })
})

describe('useCursorPages failures', () => {
  it('keeps the page shown and says the read failed', async () => {
    const fetch = vi
      .fn()
      .mockResolvedValueOnce(ALL.slice(0, 10))
      .mockRejectedValueOnce(new Error('down'))
    const pages = useCursorPages({ fetch, cursorOf: (r: { id: string }) => r.id, limit: 10 })
    await pages.first()
    await pages.next()
    expect(pages.failed.value).toBe(true)
    expect(pages.rows.value[0].id).toBe('25')
    expect(pages.page.value).toBe(1)
  })
})
