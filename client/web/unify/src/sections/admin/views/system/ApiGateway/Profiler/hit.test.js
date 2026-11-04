import { describe, expect, it } from 'vitest'
import { normalizeHit } from './hit'

describe('normalizeHit', () => {
  it('names a profiler hit the way the views read it', () => {
    const hit = normalizeHit({
      ID: 'abc',
      http_status_code: '404',
      time_start: '2026-11-04T12:23:04+01:00',
      route: '42',
    })

    expect(hit).toMatchObject({
      hitID: 'abc',
      status: 404,
      ts: '2026-11-04T12:23:04+01:00',
      route: '42',
    })
  })
})
