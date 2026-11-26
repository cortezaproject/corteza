import { describe, expect, it } from 'vitest'
import { notificationDay, notificationWhen } from './notificationTime'

const now = new Date(2026, 10, 26, 15, 0, 0).getTime()
const at = (d: number, h: number, m = 0) => new Date(2026, 10, d, h, m).toISOString()

describe('notificationWhen', () => {
  it('says how long ago today, Yesterday the day before, and the date before that', () => {
    expect(notificationWhen(at(26, 14, 59), now)).toBe('1 minute ago')
    expect(notificationWhen(new Date(now - 20_000), now)).toBe('Now')
    expect(notificationWhen(at(26, 14, 56), now)).toBe('4 minutes ago')
    expect(notificationWhen(at(26, 12, 30), now)).toBe('2 hours ago')
    expect(notificationWhen(at(25, 9), now)).toBe('Yesterday')
    expect(notificationWhen(at(24, 9), now)).toBe('Nov 24')
    expect(notificationWhen(at(3, 9), now)).toBe('Nov 3')
    expect(notificationWhen(new Date(2025, 0, 2), now)).toBe('Jan 2, 2025')
    expect(notificationWhen(undefined, now)).toBe('')
  })
})

describe('notificationDay', () => {
  it('puts a notification under Today, Yesterday or Earlier', () => {
    expect(notificationDay(at(26, 0, 1), now)).toBe('today')
    expect(notificationDay(at(25, 23, 59), now)).toBe('yesterday')
    expect(notificationDay(at(25, 0, 0), now)).toBe('yesterday')
    expect(notificationDay(at(24, 23, 59), now)).toBe('earlier')
    expect(notificationDay(undefined, now)).toBe('earlier')
  })
})
