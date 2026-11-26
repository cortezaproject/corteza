// Reads a date the way moment(input) reads one, without moment: ISO 8601
// (extended and basic, ordinal and week dates, a bare date as local
// midnight), ASP.NET's /Date(ms)/, RFC 2822, and new Date() for anything
// else. A value moment would call invalid comes back as an invalid Date.

const EXTENDED_ISO =
  /^\s*((?:[+-]\d{6}|\d{4})-(?:\d\d-\d\d|W\d\d-\d|W\d\d|\d\d\d|\d\d))(?:(T| )(\d\d(?::\d\d(?::\d\d(?:[.,]\d+)?)?)?)([+-]\d\d(?::?\d\d)?|\s*Z)?)?$/
const BASIC_ISO =
  /^\s*((?:[+-]\d{6}|\d{4})(?:\d\d\d\d|W\d\d\d|W\d\d|\d\d\d|\d\d|))(?:(T| )(\d\d(?:\d\d(?:\d\d(?:[.,]\d+)?)?)?)([+-]\d\d(?::?\d\d)?|\s*Z)?)?$/
const ASP_NET = /^\/?Date\((-?\d+)/i
const RFC_2822 =
  /^(?:(Mon|Tue|Wed|Thu|Fri|Sat|Sun),?\s)?(\d{1,2})\s(Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec)\s(\d{2,4})\s(\d\d):(\d\d)(?::(\d\d))?\s(?:(UT|GMT|[ECMP][SD]T)|([Zz])|([+-]\d{4}))$/

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']
const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
const OBSOLETE_OFFSETS: Record<string, number> = {
  UT: 0,
  GMT: 0,
  EDT: -4 * 60,
  EST: -5 * 60,
  CDT: -5 * 60,
  CST: -6 * 60,
  MDT: -6 * 60,
  MST: -7 * 60,
  PDT: -7 * 60,
  PST: -8 * 60,
}

// Year, month (0-based), day, hour, minute, second, millisecond.
type Parts = [number, number, number, number, number, number, number]

const invalid = (): Date => new Date(NaN)

const isLeapYear = (y: number): boolean => (y % 4 === 0 && y % 100 !== 0) || y % 400 === 0
const daysInYear = (y: number): number => (isLeapYear(y) ? 366 : 365)

function daysInMonth(year: number, month: number): number {
  if (isNaN(year) || isNaN(month)) return NaN
  const m = ((month % 12) + 12) % 12
  year += (month - m) / 12
  return m === 1 ? (isLeapYear(year) ? 29 : 28) : 31 - ((m % 7) % 2)
}

// The Date constructor and Date.UTC read years 0-99 as 1900-1999.
function localDate(y: number, m: number, d: number, h = 0, mi = 0, s = 0, ms = 0): Date {
  if (y < 100 && y >= 0) {
    const date = new Date(y + 400, m, d, h, mi, s, ms)
    if (isFinite(date.getFullYear())) date.setFullYear(y)
    return date
  }
  return new Date(y, m, d, h, mi, s, ms)
}

function utcDate(y: number, m: number, d: number, h = 0, mi = 0, s = 0, ms = 0): Date {
  if (y < 100 && y >= 0) {
    const date = new Date(Date.UTC(y + 400, m, d, h, mi, s, ms))
    if (isFinite(date.getUTCFullYear())) date.setUTCFullYear(y)
    return date
  }
  return new Date(Date.UTC(y, m, d, h, mi, s, ms))
}

function overflows([y, m, d, h, mi, s, ms]: Parts): boolean {
  return (
    m < 0 ||
    m > 11 ||
    d < 1 ||
    d > daysInMonth(y, m) ||
    h < 0 ||
    h > 24 ||
    (h === 24 && (mi !== 0 || s !== 0 || ms !== 0)) ||
    mi < 0 ||
    mi > 59 ||
    s < 0 ||
    s > 59 ||
    ms < 0 ||
    ms > 999
  )
}

// ISO week dates count from the week holding January 4th, Monday first.
function firstWeekOffset(year: number): number {
  const lw = (7 + utcDate(year, 0, 4).getUTCDay() - 1) % 7
  return -lw + 4 - 1
}

const weeksInYear = (year: number): number =>
  (daysInYear(year) - firstWeekOffset(year) + firstWeekOffset(year + 1)) / 7

/**
 * Builds the date from parts the way moment does: an offset in minutes makes
 * the parts that zone's wall time, none makes them local; 24:00 is the start
 * of the next day.
 */
function build(parts: Parts, offset: number | null): Date {
  if (overflows(parts)) return invalid()

  const nextDay = parts[3] === 24
  if (nextDay) parts[3] = 0

  const date = offset === null ? localDate(...parts) : utcDate(...parts)
  if (offset !== null) date.setUTCMinutes(date.getUTCMinutes() - offset)
  if (nextDay) date.setDate(date.getDate() + 1)
  return date
}

const toInt = (s: string): number => {
  const n = +s
  return n !== 0 && isFinite(n) ? (n >= 0 ? Math.floor(n) : Math.ceil(n)) : 0
}

function offsetMinutes(zone: string): number {
  const m = /([+-]|\d\d)/g
  const parts = (zone.match(/Z|[+-]\d\d(?::?\d\d)?/) || [''])[0].match(m) || ['-', 0, 0]
  const minutes = +(parts[1] as string) * 60 + toInt((parts[2] as string) || '0')
  return minutes === 0 ? 0 : parts[0] === '+' ? minutes : -minutes
}

function fromISO(s: string): Date | null {
  const match = EXTENDED_ISO.exec(s) || BASIC_ISO.exec(s)
  if (!match) return null

  const [, datePart, , timePart, zonePart] = match
  const body = datePart.replace(/^[+-]/, '')
  const sign = datePart.startsWith('-') ? -1 : 1
  const yearDigits = /^[+-]/.test(datePart) ? 6 : 4
  const year = sign * toInt(body.slice(0, yearDigits))
  const rest = body.slice(yearDigits).replace(/-/g, '')

  // A month, a week or a year alone takes no time; moment then leaves the
  // string to new Date().
  const isWeek = rest.startsWith('W')
  const allowTime = isWeek ? rest.length > 3 : rest.length === 3 || rest.length === 4
  if (timePart && !allowTime) return null

  let month = 0
  let day = 1

  if (isWeek) {
    // GGGG-[W]WW-E, GGGG-[W]WW and their basic forms.
    const week = toInt(rest.slice(1, 3))
    const wd = rest.length > 3 ? toInt(rest.slice(-1)) : 1
    if (week < 1 || week > weeksInYear(year) || wd < 1 || wd > 7) return invalid()

    let dayOfYear = 1 + 7 * (week - 1) + ((7 + wd - 1) % 7) + firstWeekOffset(year)
    let y = year
    if (dayOfYear <= 0) {
      y = year - 1
      dayOfYear = daysInYear(y) + dayOfYear
    } else if (dayOfYear > daysInYear(year)) {
      dayOfYear = dayOfYear - daysInYear(year)
      y = year + 1
    }
    const d = utcDate(y, 0, dayOfYear)
    return withTime([y, d.getUTCMonth(), d.getUTCDate(), 0, 0, 0, 0], timePart, zonePart)
  }

  if (rest.length === 3) {
    // Ordinal date: YYYY-DDD.
    const dayOfYear = toInt(rest)
    if (dayOfYear === 0 || dayOfYear > daysInYear(year)) return invalid()
    const d = utcDate(year, 0, dayOfYear)
    month = d.getUTCMonth()
    day = d.getUTCDate()
  } else if (rest.length === 4) {
    month = toInt(rest.slice(0, 2)) - 1
    day = toInt(rest.slice(2))
  } else if (rest.length === 2) {
    month = toInt(rest) - 1
  }

  return withTime([year, month, day, 0, 0, 0, 0], timePart, zonePart)
}

function withTime(parts: Parts, timePart: string | undefined, zonePart: string | undefined): Date {
  if (timePart) {
    const [clock, fraction] = timePart.split(/[.,]/)
    const digits = clock.replace(/:/g, '')
    parts[3] = toInt(digits.slice(0, 2))
    if (digits.length >= 4) parts[4] = toInt(digits.slice(2, 4))
    if (digits.length >= 6) parts[5] = toInt(digits.slice(4, 6))
    if (fraction !== undefined) parts[6] = toInt(String(Number('0.' + fraction) * 1000))
  }

  return build(parts, zonePart ? offsetMinutes(zonePart) : null)
}

function fromRFC2822(s: string): Date | null {
  const clean = s
    .replace(/\([^()]*\)|[\n\t]/g, ' ')
    .replace(/(\s\s+)/g, ' ')
    .replace(/^\s\s*/, '')
    .replace(/\s\s*$/, '')
  const m = RFC_2822.exec(clean)
  if (!m) return null

  const yearNum = parseInt(m[4], 10)
  const year = yearNum <= 49 ? 2000 + yearNum : yearNum <= 999 ? 1900 + yearNum : yearNum
  const parts: number[] = [
    year,
    MONTHS.indexOf(m[3]),
    parseInt(m[2], 10),
    parseInt(m[5], 10),
    parseInt(m[6], 10),
  ]
  if (m[7]) parts.push(parseInt(m[7], 10))

  if (m[1] && WEEKDAYS.indexOf(m[1]) !== new Date(parts[0], parts[1], parts[2]).getDay()) {
    return invalid()
  }

  let offset: number
  if (m[8]) offset = OBSOLETE_OFFSETS[m[8]]
  else if (m[9]) offset = 0
  else {
    const hm = parseInt(m[10], 10)
    const mins = hm % 100
    offset = ((hm - mins) / 100) * 60 + mins
  }

  const [y, mo, d, h, mi, sec = 0] = parts
  if (overflows([y, mo, d, h, mi, sec, 0])) return invalid()
  const date = utcDate(y, mo, d, h, mi, sec)
  date.setUTCMinutes(date.getUTCMinutes() - offset)
  return date
}

function fromString(s: string): Date {
  const asp = ASP_NET.exec(s)
  if (asp) return new Date(+asp[1])
  return fromISO(s) || fromRFC2822(s) || new Date(s)
}

// Moment reads an array as [year, month, day, hour, minute, second, ms] and
// an object by unit name; missing year, month and day come from today.
function fromParts(given: Array<number | undefined>): Date {
  const now = new Date()
  const today = [now.getFullYear(), now.getMonth(), now.getDate()]
  const parts = [] as unknown as Parts
  let i = 0
  for (; i < 3 && given[i] == null; i++) parts[i] = today[i]
  for (; i < 7; i++) parts[i] = given[i] == null ? (i === 2 ? 1 : 0) : (given[i] as number)
  return build(parts, null)
}

const UNIT_ALIASES: Record<string, string> = {
  y: 'year',
  year: 'year',
  years: 'year',
  M: 'month',
  month: 'month',
  months: 'month',
  D: 'date',
  date: 'date',
  dates: 'date',
  d: 'day',
  day: 'day',
  days: 'day',
  h: 'hour',
  hour: 'hour',
  hours: 'hour',
  m: 'minute',
  minute: 'minute',
  minutes: 'minute',
  s: 'second',
  second: 'second',
  seconds: 'second',
  ms: 'millisecond',
  millisecond: 'millisecond',
  milliseconds: 'millisecond',
}

function fromObject(o: Record<string, unknown>): Date {
  const u: Record<string, unknown> = {}
  for (const [k, v] of Object.entries(o)) {
    const unit = UNIT_ALIASES[k] || UNIT_ALIASES[k.toLowerCase()]
    if (unit) u[unit] = v
  }
  const read = (v: unknown): number | undefined =>
    v ? parseInt(String(v), 10) : (v as number | undefined)
  const dayOrDate = u.day === undefined ? u.date : u.day
  return fromParts(
    [u.year, u.month, dayOrDate, u.hour, u.minute, u.second, u.millisecond].map(read),
  )
}

interface MomentLike {
  _isAMomentObject: true
  toDate(): Date
}

const isMomentLike = (v: unknown): v is MomentLike =>
  !!v && typeof v === 'object' && (v as MomentLike)._isAMomentObject === true

/**
 * The Date moment(input) would hold for this input.
 */
export function parseDateTime(input: unknown): Date {
  if (input === undefined) return new Date()
  if (input === null || input === '') return invalid()
  if (isMomentLike(input)) return input.toDate()
  if (input instanceof Date || Object.prototype.toString.call(input) === '[object Date]') {
    return new Date((input as Date).valueOf())
  }
  if (typeof input === 'string') return fromString(input)
  if (typeof input === 'number' || input instanceof Number) return new Date(input as number)
  if (Array.isArray(input)) {
    return input.length === 0 ? new Date() : fromParts(input.map(v => parseInt(v, 10)))
  }
  if (typeof input === 'object') {
    return Object.keys(input as object).length === 0
      ? new Date()
      : fromObject(input as Record<string, unknown>)
  }
  return new Date(String(input))
}
