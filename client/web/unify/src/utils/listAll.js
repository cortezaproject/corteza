// The most pages one list is read to; a list longer than this is cut there.
export const MAX_PAGES = 50

// A whole list from an endpoint that answers one page at a time: calls
// `api[method]` with `params`, then again with each `filter.nextPage` cursor
// until the server names no further page. Resolves in the shape of one call,
// `{ filter, set }`, with every page's rows in `set`.
export async function listAll(api, method, params = {}, { maxPages = MAX_PAGES } = {}) {
  const set = []
  let last = {}
  let pageCursor

  for (let page = 0; page < maxPages; page++) {
    last = (await api[method](pageCursor ? { ...params, pageCursor } : params)) || {}
    set.push(...(last.set || []))

    const next = last.filter?.nextPage
    // A cursor that does not move would ask for the same page for ever.
    if (!next || next === pageCursor) return { ...last, set }
    pageCursor = next
  }

  console.warn(`listAll: ${method} has more than ${maxPages} pages; the rest was not read`)
  return { ...last, set }
}
