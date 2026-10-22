const UNITS = [
  ['year', 365 * 864e5],
  ['month', 30 * 864e5],
  ['week', 7 * 864e5],
  ['day', 864e5],
  ['hour', 36e5],
  ['minute', 6e4],
]

// "2 hours ago" for an ISO timestamp, in the browser's locale. Unset and
// zero-valued timestamps read as nothing.
export const relativeTime = (iso, locale) => {
  const at = iso ? new Date(iso).getTime() : NaN
  if (!(at > 0)) return ''
  const diff = at - Date.now()
  const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' })
  for (const [unit, ms] of UNITS) {
    if (Math.abs(diff) >= ms) return rtf.format(Math.round(diff / ms), unit)
  }
  return rtf.format(0, 'minute')
}

// "28 Sep 2026, 16:40" for an ISO timestamp; unset reads as nothing.
export const formatDate = (iso, locale) => {
  const at = iso ? new Date(iso) : null
  if (!at || !(at.getTime() > 0)) return ''
  return at.toLocaleString(locale, {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

// "28 Sep 2026" for an ISO timestamp; unset reads as nothing.
export const formatDay = (iso, locale) => {
  const at = iso ? new Date(iso) : null
  if (!at || !(at.getTime() > 0)) return ''
  return at.toLocaleDateString(locale, { day: '2-digit', month: 'short', year: 'numeric' })
}

// "28 Sep 2026, 16:40:05" for an ISO timestamp; unset reads as nothing.
export const formatStamp = (iso, locale) => {
  const at = iso ? new Date(iso) : null
  if (!at || !(at.getTime() > 0)) return ''
  return at.toLocaleString(locale, {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

// "16:40:05" for an ISO timestamp; unset reads as nothing.
export const formatClock = (iso, locale) => {
  const at = iso ? new Date(iso) : null
  if (!at || !(at.getTime() > 0)) return ''
  return at.toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit', second: '2-digit' })
}
