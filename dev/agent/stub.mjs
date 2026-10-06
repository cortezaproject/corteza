// Request stubs for drive.mjs: put a page into its loading, error or empty
// state without building the data that produces it.
//
//   await page.stub('GET /system/users/', { delay: 3000 })      // loading
//   await page.stub('/system/users/', { error: 'boom' })        // API refusal
//   await page.stub('/system/users/', { status: 503 })          // HTTP failure
//   await page.stub('/system/users/', { abort: true })          // network down
//   await page.stub('/system/users/', { empty: true })          // no rows
//   await page.stub('/system/users/', { body: d => ({ ...d }) }) // reshape
//
// A pattern is an API path, with an optional method in front and `*` for one
// path segment ('/compose/namespace/*/module/'); the /api prefix is implied. A
// RegExp is tested against the whole URL instead. Only the app's own XHR and
// fetch calls are stubbed, never a page navigation.

const OUTCOMES = ['error', 'status', 'abort', 'empty', 'body']

export function matcher(pattern, apiPrefix = '/api') {
  if (pattern instanceof RegExp) return { method: null, test: url => pattern.test(String(url)) }

  const parts = String(pattern).trim().split(/\s+/)
  const [method, path] = parts.length > 1 ? [parts[0].toUpperCase(), parts[1]] : [null, parts[0]]
  if (!path.startsWith('/')) throw new Error(`stub pattern must be an API path, got ${pattern}`)

  const escape = s => s.replace(/[.+?^${}()|[\]\\]/g, '\\$&')
  const re = new RegExp('^' + path.split('*').map(escape).join('[^/]*') + '$')
  return {
    method,
    test: url => {
      let p = new URL(String(url)).pathname
      if (p.startsWith(apiPrefix + '/')) p = p.slice(apiPrefix.length)
      return re.test(p)
    },
  }
}

export function validate(opts) {
  const chosen = OUTCOMES.filter(k => opts[k] !== undefined && opts[k] !== false)
  if (chosen.length > 1)
    throw new Error(`a stub takes one of ${OUTCOMES.join(', ')}, got ${chosen}`)
  if (!chosen.length && !opts.delay)
    throw new Error(`a stub needs delay or one of ${OUTCOMES.join(', ')}`)
  if (opts.status !== undefined && !(Number.isInteger(opts.status) && opts.status >= 400))
    throw new Error(`status must be an HTTP error code, got ${opts.status}`)
  return chosen[0] || null
}

// failing is whether the stub makes the request fail, so the runner expects
// the app to complain about it.
export const failing = opts => Boolean(opts.error || opts.status || opts.abort)

// reshape rewrites a real JSON response for `empty` or `body`.
export function reshape(text, opts) {
  const data = JSON.parse(text)
  if (opts.empty) {
    if (!Array.isArray(data?.response?.set))
      throw new Error('empty: the response carries no response.set list')
    data.response.set = []
    if (data.response.filter && 'total' in data.response.filter) data.response.filter.total = 0
    return JSON.stringify(data)
  }
  return JSON.stringify(typeof opts.body === 'function' ? opts.body(data) : opts.body)
}

// installStub routes one pattern on a playwright page. onFire is called with
// each request it takes over. The handle counts them and removes the stub.
export async function installStub(page, pattern, opts, { apiPrefix, onFire } = {}) {
  validate(opts)
  const m = matcher(pattern, apiPrefix)
  const handle = { calls: 0, remove: () => page.unroute(predicate, handler) }

  const predicate = url => m.test(url)
  const handler = async route => {
    const req = route.request()
    const ours =
      ['xhr', 'fetch'].includes(req.resourceType()) &&
      (!m.method || req.method() === m.method) &&
      !(opts.times && handle.calls >= opts.times)
    if (!ours) return route.fallback()

    handle.calls++
    onFire?.(req, opts)
    if (opts.delay) await new Promise(r => setTimeout(r, opts.delay))

    if (opts.abort) return route.abort('failed')
    if (opts.error)
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ error: { message: opts.error } }),
      })
    if (opts.status)
      return route.fulfill({
        status: opts.status,
        contentType: 'application/json',
        body: JSON.stringify({ error: { message: `stubbed HTTP ${opts.status}` } }),
      })
    if (opts.empty || opts.body !== undefined) {
      const response = await route.fetch()
      return route.fulfill({ response, body: reshape(await response.text(), opts) })
    }
    return route.fallback()
  }

  await page.route(predicate, handler)
  return handle
}
