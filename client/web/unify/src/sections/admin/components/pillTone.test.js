import { describe, expect, it } from 'vitest'
import { pillTone } from './pillTone'

describe('pillTone', () => {
  it('keeps each severity in its colour, slate for anything else', () => {
    expect(pillTone('success')).toBe('green')
    expect(pillTone('danger')).toBe('red')
    expect(pillTone('warn')).toBe('amber')
    expect(pillTone('info')).toBe('blue')
    expect(pillTone('nope')).toBe('slate')
  })
})
