import { afterEach, describe, expect, it, vi } from 'vitest'

import { listAll } from './listAll'

// An API whose `rowList` hands out `rows` in pages of `size`, as the server does.
function apiOf(rows, size) {
  const rowList = vi.fn(async ({ pageCursor } = {}) => {
    const from = pageCursor ? Number(pageCursor) : 0
    const to = from + size
    return {
      filter: { limit: size, ...(to < rows.length ? { nextPage: String(to) } : {}) },
      set: rows.slice(from, to),
    }
  })
  return { rowList }
}

const rows = n => Array.from({ length: n }, (_, i) => ({ id: i }))

describe('listAll', () => {
  afterEach(() => vi.restoreAllMocks())

  it('asks once, with the parameters as given, when the list fits one page', async () => {
    const api = apiOf(rows(3), 500)
    const params = { projectID: '7', limit: 500 }
    const res = await listAll(api, 'rowList', params)
    expect(res.set).toHaveLength(3)
    expect(api.rowList).toHaveBeenCalledTimes(1)
    expect(api.rowList).toHaveBeenCalledWith(params)
  })

  it('reads every further page and returns the rows in order', async () => {
    const api = apiOf(rows(1201), 500)
    const res = await listAll(api, 'rowList', { projectID: '7', limit: 500 })
    expect(res.set.map(r => r.id)).toEqual(rows(1201).map(r => r.id))
    expect(api.rowList).toHaveBeenCalledTimes(3)
    expect(api.rowList).toHaveBeenLastCalledWith({ projectID: '7', limit: 500, pageCursor: '1000' })
  })

  it('answers in the shape of one call, with the last page’s filter', async () => {
    const res = await listAll(apiOf(rows(5), 2), 'rowList')
    expect(res.filter.nextPage).toBeUndefined()
    expect(res.set).toHaveLength(5)
  })

  it('calls the method on its API, so the client keeps its own state', async () => {
    const api = {
      rowsHeld: rows(2),
      async rowList() {
        return { filter: {}, set: this.rowsHeld }
      },
    }
    expect((await listAll(api, 'rowList')).set).toHaveLength(2)
  })

  it('reads an answer with no rows or no answer at all as an empty list', async () => {
    expect((await listAll({ rowList: async () => undefined }, 'rowList')).set).toEqual([])
    expect((await listAll({ rowList: async () => ({ filter: {} }) }, 'rowList')).set).toEqual([])
  })

  it('stops, and says so, at the most pages it reads', async () => {
    const warn = vi.spyOn(console, 'warn').mockImplementation(() => {})
    const api = apiOf(rows(100), 10)
    const res = await listAll(api, 'rowList', {}, { maxPages: 3 })
    expect(res.set).toHaveLength(30)
    expect(api.rowList).toHaveBeenCalledTimes(3)
    expect(warn).toHaveBeenCalledTimes(1)
  })

  it('stops when the server hands back the cursor it was given', async () => {
    const rowList = vi.fn(async () => ({ filter: { nextPage: 'same' }, set: [{ id: 1 }] }))
    const res = await listAll({ rowList }, 'rowList')
    expect(rowList).toHaveBeenCalledTimes(2)
    expect(res.set).toHaveLength(2)
  })

  it('lets a failed page fail the whole read', async () => {
    const rowList = vi
      .fn()
      .mockResolvedValueOnce({ filter: { nextPage: 'b' }, set: [{ id: 1 }] })
      .mockRejectedValueOnce(new Error('refused'))
    await expect(listAll({ rowList }, 'rowList')).rejects.toThrow('refused')
  })
})

// Every source file of the webapp, as text.
const sources = import.meta.glob(['/src/**/*.{vue,js,ts}', '!/src/**/*.test.*'], {
  query: '?raw',
  import: 'default',
  eager: true,
})

// A list call that names a fixed page of 500 or 1000 rows as its own argument.
const CAPPED = /\.(\w+List)\(\s*\{[^{}]*\blimit: ?(?:500|1000)\b/g

// Lists read one page on purpose, as `file#method`.
const ONE_PAGE = new Set([
  // The project console's user directory: whoever is past its page is fetched by ID.
  '/src/sections/project/stores/console.js#userList',
])

describe('lists read to a fixed page', () => {
  it('go through listAll, so a longer list is not cut without a word', () => {
    const capped = Object.entries(sources).flatMap(([file, text]) =>
      [...text.matchAll(CAPPED)].map(m => `${file}#${m[1]}`).filter(at => !ONE_PAGE.has(at)),
    )
    expect(capped).toEqual([])
  })

  it('still finds a capped call, in the one list read to a single page', () => {
    const text = sources['/src/sections/project/stores/console.js']
    expect([...text.matchAll(CAPPED)].map(m => m[1])).toEqual(['userList'])
  })
})
