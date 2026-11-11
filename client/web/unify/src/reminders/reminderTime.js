const MINUTE = 6e4
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

// The quick times the reminder form offers, from now.
export const QUICK_TIMES = [
  { key: 'min30', ms: 30 * MINUTE },
  { key: 'hour1', ms: HOUR },
  { key: 'hour3', ms: 3 * HOUR },
  { key: 'day1', ms: DAY },
  { key: 'week1', ms: 7 * DAY },
]

// The times a reminder can be snoozed for, and the one a single click takes.
export const SNOOZE_TIMES = [
  { key: 'min5', ms: 5 * MINUTE },
  { key: 'min15', ms: 15 * MINUTE },
  { key: 'hour1', ms: HOUR },
  { key: 'day1', ms: DAY },
]
export const SNOOZE_DEFAULT = 15 * MINUTE

const sameDay = (a, b) =>
  a.getFullYear() === b.getFullYear() &&
  a.getMonth() === b.getMonth() &&
  a.getDate() === b.getDate()

const midnight = d => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime()

// "in 2 hours", "3 minutes ago" within today; "tomorrow", "in 3 days",
// "next week" by calendar day otherwise. Measured from `now`.
function relative(at, now, locale) {
  const d = new Date(at)
  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
  if (!sameDay(d, now)) {
    const days = Math.round((midnight(d) - midnight(now)) / DAY)
    return Math.abs(days) >= 7 ? rtf.format(Math.round(days / 7), 'week') : rtf.format(days, 'day')
  }
  const diff = d.getTime() - now.getTime()
  if (Math.abs(diff) >= HOUR) return rtf.format(Math.round(diff / HOUR), 'hour')
  return rtf.format(Math.round(diff / MINUTE), 'minute')
}

const capital = s => (s ? s[0].toLocaleUpperCase() + s.slice(1) : s)

// "2:39 PM" for a time today, "Thu, Nov 12, 9:00 AM" for any other day.
export function exactTime(at, now = new Date(), locale) {
  const d = new Date(at)
  if (!(d.getTime() > 0)) return ''
  if (sameDay(d, now)) return d.toLocaleTimeString(locale, { hour: 'numeric', minute: '2-digit' })
  return d.toLocaleString(locale, {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  })
}

// When a reminder fires, relative then exact: "Due 3 minutes ago · 2:39 PM",
// "In 2 hours · 4:42 PM", or "Done 5 minutes ago" once done. `due` is true for
// an open reminder whose time has come.
export function reminderTime(reminder, t, now = new Date(), locale) {
  if (reminder?.dismissedAt) {
    return {
      text: t('reminder.time.done', { when: relative(reminder.dismissedAt, now, locale) }),
      due: false,
    }
  }
  if (!reminder?.remindAt) return { text: t('reminder.time.none'), due: false }

  const at = new Date(reminder.remindAt)
  const exact = exactTime(at, now, locale)
  if (at <= now) {
    return {
      text: `${t('reminder.time.due', { when: relative(reminder.remindAt, now, locale) })} · ${exact}`,
      due: true,
    }
  }
  return { text: `${capital(relative(reminder.remindAt, now, locale))} · ${exact}`, due: false }
}
