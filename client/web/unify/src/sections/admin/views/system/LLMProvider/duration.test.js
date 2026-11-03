import { describe, expect, it } from 'vitest'
import { isPositiveDuration } from './duration'

describe('isPositiveDuration', () => {
  it.each(['90s', '5m', '1m30s', '1.5h', ' 2m ', '500ms'])('accepts %s', v => {
    expect(isPositiveDuration(v)).toBe(true)
  })

  it.each(['', '30', 'abc', '5 m', '0s', '0m0s', '-1m', '5min'])('refuses %s', v => {
    expect(isPositiveDuration(v)).toBe(false)
  })
})
