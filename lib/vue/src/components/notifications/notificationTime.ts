// When a notification arrived, said the short way: "Now", "4 minutes ago",
// "2 hours ago" today, "Yesterday", a weekday within the week, else the date.
// The day it falls in heads its part of the list.

export type NotificationDay = 'today' | 'yesterday' | 'earlier'

const MINUTE = 60_000
const HOUR = 60 * MINUTE

const startOfDay = (t: number) => {
  const d = new Date(t)
  d.setHours(0, 0, 0, 0)
  return d.getTime()
}

const toTime = (value?: string | number | Date) =>
  value === undefined || value === null || value === '' ? NaN : new Date(value).getTime()

const capital = (s: string) => s.charAt(0).toLocaleUpperCase() + s.slice(1)

export function notificationDay(
  value: string | number | Date | undefined,
  now: number,
): NotificationDay {
  const t = toTime(value)
  if (Number.isNaN(t)) return 'earlier'
  const today = startOfDay(now)
  if (t >= today) return 'today'
  if (t >= today - 24 * HOUR) return 'yesterday'
  return 'earlier'
}

export function notificationWhen(
  value: string | number | Date | undefined,
  now: number,
  locale = 'en',
): string {
  const t = toTime(value)
  if (Number.isNaN(t)) return ''
  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
  const ago = Math.max(0, now - t)
  const day = notificationDay(t, now)

  if (ago < MINUTE) return capital(rtf.format(0, 'second'))
  if (day === 'today') {
    return ago < HOUR
      ? rtf.format(-Math.floor(ago / MINUTE), 'minute')
      : rtf.format(-Math.floor(ago / HOUR), 'hour')
  }
  if (day === 'yesterday') return capital(rtf.format(-1, 'day'))
  if (ago < 7 * 24 * HOUR) return new Date(t).toLocaleDateString(locale, { weekday: 'short' })
  const sameYear = new Date(t).getFullYear() === new Date(now).getFullYear()
  return new Date(t).toLocaleDateString(locale, {
    month: 'short',
    day: 'numeric',
    ...(sameYear ? {} : { year: 'numeric' }),
  })
}

// The full date and time, for a tooltip.
export function notificationStamp(
  value: string | number | Date | undefined,
  locale = 'en',
): string {
  const t = toTime(value)
  return Number.isNaN(t) ? '' : new Date(t).toLocaleString(locale)
}
