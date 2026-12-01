import { describe, expect, it } from 'vitest'
import { hostRows, storedHosts } from './hosts'

describe('import hosts', () => {
  it('reads a stored http:// host as one allowed plain HTTP, a bare one as HTTPS only', () => {
    expect(
      hostRows(['staging.example.com', 'http://localhost:1043', 'https://prod.example.com/']),
    ).toEqual([
      { host: 'staging.example.com', http: false },
      { host: 'localhost:1043', http: true },
      { host: 'prod.example.com', http: false },
    ])
    expect(hostRows(null)).toEqual([])
  })

  it('stores what the server matches: bare for HTTPS, http:// for plain HTTP, blanks dropped', () => {
    expect(
      storedHosts([
        { host: ' staging.example.com ', http: false },
        { host: 'https://localhost:1043/', http: true },
        { host: '  ', http: true },
      ]),
    ).toEqual(['staging.example.com', 'http://localhost:1043'])
  })
})
