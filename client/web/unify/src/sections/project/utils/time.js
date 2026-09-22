const UNITS = [
  ['year', 365 * 864e5],
  ['month', 30 * 864e5],
  ['week', 7 * 864e5],
  ['day', 864e5],
  ['hour', 36e5],
  ['minute', 6e4],
]

// "2 hours ago" for an ISO timestamp, in the browser's locale.
export const relativeTime = (iso, locale) => {
  const diff = new Date(iso).getTime() - Date.now()
  if (!Number.isFinite(diff)) return ''
  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
  for (const [unit, ms] of UNITS) {
    if (Math.abs(diff) >= ms) return rtf.format(Math.round(diff / ms), unit)
  }
  return rtf.format(0, 'minute')
}
