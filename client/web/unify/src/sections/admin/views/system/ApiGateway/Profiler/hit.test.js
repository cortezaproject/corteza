import { describe, expect, it } from 'vitest'
import { curlCommand, normalizeHit, statusTone } from './hit'

const b64 = s => btoa(String.fromCharCode(...new TextEncoder().encode(s)))

// A hit shaped as GET /system/apigw/profiler/hit/{hitID} returns it.
const apiHit = extra => ({
  ID: 'abc',
  http_status_code: '201',
  time_start: '2026-11-04T15:44:16.518+01:00',
  time_finish: '2026-11-04T15:44:16.519+01:00',
  time_duration: 0.005,
  route: '42',
  body: b64('{"orderID":"A-1001","note":"crème"}'),
  request: {
    Method: 'POST',
    URL: { Path: '/orders' },
    RequestURI: '/api/gateway/orders?src=shop',
    RemoteAddr: '[::1]:55214',
    Header: {
      'X-Order-Source': ['webshop'],
      Accept: ['text/html', 'application/json'],
      Authorization: ['[masked]'],
      'Content-Length': ['40'],
    },
  },
  ...extra,
})

describe('normalizeHit', () => {
  it('names a profiler hit the way the views read it', () => {
    const hit = normalizeHit(apiHit())

    expect(hit).toMatchObject({
      hitID: 'abc',
      status: 201,
      ts: '2026-11-04T15:44:16.518+01:00',
      finishedAt: '2026-11-04T15:44:16.519+01:00',
      durationMs: 0.005,
      routeID: '42',
      method: 'POST',
      path: '/orders',
      url: '/api/gateway/orders?src=shop',
      remoteAddress: '[::1]:55214',
    })
  })

  it('lists headers by name, with several values joined', () => {
    expect(normalizeHit(apiHit()).headers).toEqual([
      { name: 'Accept', value: 'text/html, application/json' },
      { name: 'Authorization', value: '[masked]' },
      { name: 'Content-Length', value: '40' },
      { name: 'X-Order-Source', value: 'webshop' },
    ])
  })

  it('decodes the body as UTF-8 and pretty-prints JSON', () => {
    const hit = normalizeHit(apiHit())

    expect(hit.bodyIsJSON).toBe(true)
    expect(hit.bodyText).toBe('{\n  "orderID": "A-1001",\n  "note": "crème"\n}')
    expect(hit.bodyRaw).toBe('{"orderID":"A-1001","note":"crème"}')
    expect(hit.bodySize).toBe(36)
  })

  it('shows a body that is not JSON as recorded', () => {
    const hit = normalizeHit(apiHit({ body: b64('a=1&b=2') }))

    expect(hit.bodyIsJSON).toBe(false)
    expect(hit.bodyText).toBe('a=1&b=2')
  })

  it('has no body, route or headers when the hit recorded none', () => {
    const hit = normalizeHit(apiHit({ body: null, route: '0', request: {} }))

    expect(hit.bodySize).toBe(0)
    expect(hit.bodyText).toBe('')
    expect(hit.routeID).toBe('')
    expect(hit.headers).toEqual([])
  })
})

describe('statusTone', () => {
  it('reads the status class', () => {
    expect([200, 301, 404, 502, 0].map(statusTone)).toEqual([
      'positive',
      'info',
      'negative',
      'attention',
      'neutral',
    ])
  })
})

describe('curlCommand', () => {
  it('replays the request without masked or computed headers', () => {
    const cmd = curlCommand(normalizeHit(apiHit()), 'http://localhost:1743')

    expect(cmd).toBe(
      [
        `curl -X POST 'http://localhost:1743/api/gateway/orders?src=shop'`,
        `-H 'Accept: text/html, application/json'`,
        `-H 'X-Order-Source: webshop'`,
        `--data-raw '{"orderID":"A-1001","note":"crème"}'`,
      ].join(' \\\n  '),
    )
  })

  it("quotes a single quote the shell's way", () => {
    const cmd = curlCommand(normalizeHit(apiHit({ body: b64(`it's`) })), 'http://h')

    expect(cmd).toContain(`--data-raw 'it'\\''s'`)
  })
})
