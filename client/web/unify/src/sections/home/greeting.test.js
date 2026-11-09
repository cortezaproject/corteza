import { describe, expect, it } from 'vitest'
import { firstName, greetingName } from './greeting'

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

describe('firstName', () => {
  it('is the first word after any titles', () => {
    expect(firstName('dipl. inž. rač. in inf. Jože')).toBe('Jože')
    expect(firstName('Dr. Ana Horvat')).toBe('Ana')
    expect(firstName('Maja Kovač')).toBe('Maja')
  })

  it('keeps a name that is only titles or a single word, and nothing as nothing', () => {
    expect(firstName('jfortun')).toBe('jfortun')
    expect(firstName('Prof.')).toBe('Prof.')
    expect(firstName('')).toBe('')
    expect(firstName(undefined)).toBe('')
  })
})
