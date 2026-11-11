import { describe, expect, it } from 'vitest'
import { QUICK_TIMES, exactTime, reminderTime } from './reminderTime'

const t = (key, args = {}) =>
  ({
    'reminder.time.due': `Due ${args.when}`,
    'reminder.time.done': `Done ${args.when}`,
    'reminder.time.none': 'No time set',
  })[key]

const NOW = new Date(2026, 10, 11, 14, 42)
const at = minutes => new Date(NOW.getTime() + minutes * 6e4).toISOString()

describe('reminderTime', () => {
  it('reads a reminder whose time has come as due, relative then exact', () => {
    expect(reminderTime({ remindAt: at(-3) }, t, NOW, 'en-US')).toEqual({
      text: 'Due 3 minutes ago · 2:39 PM',
      due: true,
    })
  })

  it('reads a later one as "In …", capitalised, with its day when not today', () => {
    expect(reminderTime({ remindAt: at(120) }, t, NOW, 'en-US')).toEqual({
      text: 'In 2 hours · 4:42 PM',
      due: false,
    })
    expect(reminderTime({ remindAt: at(24 * 60) }, t, NOW, 'en-US').text).toBe(
      'Tomorrow · Thu, Nov 12, 2:42 PM',
    )
    expect(reminderTime({ remindAt: at(23 * 60) }, t, NOW, 'en-US').text).toBe(
      'Tomorrow · Thu, Nov 12, 1:42 PM',
    )
    expect(reminderTime({ remindAt: at(3 * 24 * 60) }, t, NOW, 'en-US').text).toMatch(
      /^In 3 days · /,
    )
    expect(reminderTime({ remindAt: at(7 * 24 * 60) }, t, NOW, 'en-US').text).toMatch(
      /^Next week · /,
    )
  })

  it('reads a done one by when it was done, and one without a time as such', () => {
    expect(reminderTime({ remindAt: at(-60), dismissedAt: at(-5) }, t, NOW, 'en-US')).toEqual({
      text: 'Done 5 minutes ago',
      due: false,
    })
    expect(reminderTime({}, t, NOW, 'en-US').text).toBe('No time set')
  })
})

describe('exactTime', () => {
  it('shows only the time for today', () => {
    expect(exactTime(at(0), NOW, 'en-US')).toBe('2:42 PM')
  })
})

describe('QUICK_TIMES', () => {
  it('offers 30 minutes, 1 hour, 3 hours, 1 day and 1 week', () => {
    expect(QUICK_TIMES.map(q => q.ms / 6e4)).toEqual([30, 60, 180, 1440, 10080])
  })
})
