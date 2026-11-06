import { describe, expect, it } from 'vitest'
import { greetingName } from './greeting'

describe('greetingName', () => {
  it('is the full name, titles included', () => {
    expect(greetingName({ name: 'dipl. ing.  Jože Fortun ' })).toBe('dipl. ing. Jože Fortun')
    expect(greetingName({ name: 'Dev Agent', email: 'agent@local.dev' })).toBe('Dev Agent')
  })

  it('falls back to the handle, then the email, then nothing', () => {
    expect(greetingName({ handle: 'jfortun', email: 'j@x.dev' })).toBe('jfortun')
    expect(greetingName({ email: 'j@x.dev' })).toBe('j@x.dev')
    expect(greetingName({})).toBe('')
    expect(greetingName(undefined)).toBe('')
  })
})
