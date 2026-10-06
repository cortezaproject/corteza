// node --test dev/agent/stub.test.mjs
import { test } from 'node:test'
import assert from 'node:assert/strict'
import { failing, installStub, matcher, reshape, validate } from './stub.mjs'

const api = path => `http://localhost:1043/api${path}`

test('a path pattern matches that API path exactly', () => {
  const m = matcher('/system/users/')
  assert.equal(m.method, null)
  assert.ok(m.test(api('/system/users/')))
  assert.ok(m.test(api('/system/users/?limit=50')))
  assert.ok(!m.test(api('/system/users/123')))
  assert.ok(!m.test(api('/system/users')))
})

test('a method prefix and * segments', () => {
  const m = matcher('get /compose/namespace/*/module/')
  assert.equal(m.method, 'GET')
  assert.ok(m.test(api('/compose/namespace/42/module/')))
  assert.ok(!m.test(api('/compose/namespace/42/7/module/')))
})

test('a RegExp is tested against the whole URL', () => {
  const m = matcher(/oauth2\/info$/)
  assert.ok(m.test('http://localhost:1043/auth/oauth2/info'))
})

test('a pattern that is not a path is refused', () => {
  assert.throws(() => matcher('system/users/'), /API path/)
})

test('a stub takes exactly one outcome, or a delay alone', () => {
  assert.equal(validate({ delay: 100 }), null)
  assert.equal(validate({ empty: true, delay: 100 }), 'empty')
  assert.throws(() => validate({}), /needs delay/)
  assert.throws(() => validate({ empty: true, error: 'x' }), /one of/)
  assert.throws(() => validate({ status: 200 }), /HTTP error code/)
})

test('failing is the outcomes that make the request fail', () => {
  assert.ok(failing({ error: 'x' }) && failing({ status: 503 }) && failing({ abort: true }))
  assert.ok(!failing({ empty: true }) && !failing({ delay: 10 }))
})

test('empty clears the set and the total, and keeps the rest', () => {
  const body = { response: { filter: { total: 6, limit: 50 }, set: [{ id: 1 }] } }
  assert.deepEqual(JSON.parse(reshape(JSON.stringify(body), { empty: true })), {
    response: { filter: { total: 0, limit: 50 }, set: [] },
  })
  assert.throws(() => reshape('{"response":{}}', { empty: true }), /no response.set/)
})

test('body replaces or transforms the response', () => {
  assert.equal(reshape('{"a":1}', { body: { b: 2 } }), '{"b":2}')
  assert.equal(reshape('{"a":1}', { body: d => ({ a: d.a + 1 }) }), '{"a":2}')
})

// A stand-in for a playwright page: records the route and plays requests
// through its handler, answering with what the handler did.
function fakePage() {
  const page = { predicate: null, handler: null, unrouted: false }
  page.route = async (p, h) => Object.assign(page, { predicate: p, handler: h })
  page.unroute = async () => (page.unrouted = true)
  page.send = async ({
    url = api('/system/users/'),
    method = 'GET',
    type = 'xhr',
    real = '{}',
  } = {}) => {
    if (!page.predicate(new URL(url))) return { did: 'unrouted' }
    let out
    await page.handler({
      request: () => ({ resourceType: () => type, method: () => method }),
      fallback: async () => (out = { did: 'fallback' }),
      abort: async () => (out = { did: 'abort' }),
      fetch: async () => ({ text: async () => real }),
      fulfill: async o => (out = { did: 'fulfill', ...o }),
    })
    return out
  }
  return page
}

test('installStub answers only the XHR calls it matches', async () => {
  const page = fakePage()
  const fired = []
  const h = await installStub(
    page,
    'GET /system/users/',
    { error: 'boom' },
    { onFire: r => fired.push(r) },
  )

  const hit = await page.send()
  assert.equal(hit.did, 'fulfill')
  assert.equal(hit.status, 200)
  assert.deepEqual(JSON.parse(hit.body), { error: { message: 'boom' } })

  assert.equal((await page.send({ method: 'POST' })).did, 'fallback')
  assert.equal((await page.send({ type: 'document' })).did, 'fallback')
  assert.equal((await page.send({ url: api('/system/roles/') })).did, 'unrouted')
  assert.equal(h.calls, 1)
  assert.equal(fired.length, 1)

  await h.remove()
  assert.ok(page.unrouted)
})

test('installStub status, abort, empty and times', async () => {
  const status = fakePage()
  await installStub(status, '/system/users/', { status: 503 })
  assert.equal((await status.send()).status, 503)

  const abort = fakePage()
  await installStub(abort, '/system/users/', { abort: true })
  assert.equal((await abort.send()).did, 'abort')

  const empty = fakePage()
  await installStub(empty, '/system/users/', { empty: true, times: 1 })
  const first = await empty.send({ real: '{"response":{"set":[1,2]}}' })
  assert.deepEqual(JSON.parse(first.body).response.set, [])
  assert.equal((await empty.send()).did, 'fallback')
})
