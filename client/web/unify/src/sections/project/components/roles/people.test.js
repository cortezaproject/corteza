import { describe, expect, it } from 'vitest'
import { pickedPerson } from './people'

describe('pickedPerson', () => {
  it('keeps the ID as a string, the best name and the email', () => {
    expect(pickedPerson({ userID: 7, name: 'Kai Tan', email: 'kai@x.test' })).toEqual({
      id: '7',
      name: 'Kai Tan',
      email: 'kai@x.test',
    })
    expect(pickedPerson({ userID: '8', username: 'kai' }).name).toBe('kai')
    expect(pickedPerson({ userID: '9', email: 'k@x.test' }).name).toBe('k@x.test')
    expect(pickedPerson({ userID: '10' }).name).toBe('10')
  })

  it('picks nobody for an empty pick or a suspended account', () => {
    expect(pickedPerson(null)).toBeNull()
    expect(pickedPerson({ userID: '7', suspendedAt: '2026-01-01T00:00:00Z' })).toBeNull()
  })
})
