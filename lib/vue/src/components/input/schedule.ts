// A schedule as the server reads it: a five-field cron expression (minute,
// hour, day of month, month, day of week) in the server's time zone. The
// builder covers the common shapes; anything else stays an expression.

export type ScheduleMode = 'minutes' | 'hours' | 'daily' | 'weekly' | 'monthly'

export const SCHEDULE_MODES: ScheduleMode[] = ['minutes', 'hours', 'daily', 'weekly', 'monthly']

export interface Schedule {
  mode: ScheduleMode
  // Every this many minutes, hours or days.
  every: number
  hour: number
  minute: number
  // Days of the week, 0 = Sunday.
  days: number[]
  // Day of the month.
  day: number
}

export const DEFAULT_SCHEDULE: Schedule = {
  mode: 'daily',
  every: 1,
  hour: 6,
  minute: 0,
  days: [1, 2, 3, 4, 5],
  day: 1,
}

const int = (s: string, min: number, max: number): number | null => {
  if (!/^\d+$/.test(s)) return null
  const n = Number(s)
  return n >= min && n <= max ? n : null
}

// step reads "*" as 1 and "*/N" as N.
const step = (s: string, max: number): number | null => {
  if (s === '*') return 1
  const m = /^\*\/(\d+)$/.exec(s)
  return m ? int(m[1], 1, max) : null
}

// weekdays reads a day-of-week field of numbers and ranges ("1-5", "1,3,5").
function weekdays(s: string): number[] | null {
  const out = new Set<number>()
  for (const part of s.split(',')) {
    const range = /^(\d)-(\d)$/.exec(part)
    if (range) {
      const [a, b] = [int(range[1], 0, 7), int(range[2], 0, 7)]
      if (a === null || b === null || a > b) return null
      for (let d = a; d <= b; d++) out.add(d % 7)
      continue
    }
    const d = int(part, 0, 7)
    if (d === null) return null
    out.add(d % 7)
  }
  return [...out].sort((a, b) => a - b)
}

// parseSchedule is the builder's reading of an expression, or null when the
// builder cannot show it and it stays an expression.
export function parseSchedule(expr: string | null | undefined): Schedule | null {
  const f = (expr || '').trim().split(/\s+/)
  if (f.length !== 5) return null
  const [mi, ho, dom, mon, dow] = f
  if (mon !== '*') return null
  const base = { ...DEFAULT_SCHEDULE }

  if (ho === '*' && dom === '*' && dow === '*') {
    const every = step(mi, 59)
    if (every !== null) return { ...base, mode: 'minutes', every }
  }

  const minute = int(mi, 0, 59)
  if (minute === null) return null

  if (dom === '*' && dow === '*') {
    const every = step(ho, 23)
    if (every !== null) return { ...base, mode: 'hours', every, minute }
  }

  const hour = int(ho, 0, 23)
  if (hour === null) return null

  if (dow === '*') {
    const every = step(dom, 31)
    if (every !== null) return { ...base, mode: 'daily', every, hour, minute }
    const day = int(dom, 1, 31)
    return day === null ? null : { ...base, mode: 'monthly', day, hour, minute }
  }

  if (dom !== '*') return null
  const days = weekdays(dow)
  return days && days.length ? { ...base, mode: 'weekly', days, hour, minute } : null
}

// dowField writes days of the week, a run of three or more as a range.
function dowField(days: number[]): string {
  const sorted = [...new Set(days)].sort((a, b) => a - b)
  const parts: string[] = []
  for (let i = 0; i < sorted.length; ) {
    let j = i
    while (j + 1 < sorted.length && sorted[j + 1] === sorted[j] + 1) j++
    parts.push(j - i >= 2 ? `${sorted[i]}-${sorted[j]}` : sorted.slice(i, j + 1).join(','))
    i = j + 1
  }
  return parts.join(',')
}

const every = (n: number) => (n > 1 ? `*/${n}` : '*')

// buildSchedule writes a schedule as a cron expression.
export function buildSchedule(s: Schedule): string {
  switch (s.mode) {
    case 'minutes':
      return `${every(s.every)} * * * *`
    case 'hours':
      return `${s.minute} ${every(s.every)} * * *`
    case 'daily':
      return `${s.minute} ${s.hour} ${every(s.every)} * *`
    case 'weekly':
      return `${s.minute} ${s.hour} * * ${dowField(s.days.length ? s.days : [1])}`
    case 'monthly':
      return `${s.minute} ${s.hour} ${s.day} * *`
  }
}

// cronShape is whether the server would take expr: five fields, or a
// predefined one such as "@daily", and a description can be read from it.
export function cronShape(expr: string): boolean {
  const f = expr.trim().split(/\s+/)
  return (f.length === 1 && f[0].startsWith('@')) || f.length === 5
}
