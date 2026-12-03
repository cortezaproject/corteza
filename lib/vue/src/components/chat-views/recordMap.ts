// What the record map draws out of a lookup: a pin for each location its
// records hold, coloured by their status.

import {
  type Page,
  type Row,
  type ViewField,
  columnsOf,
  optionText,
  statusField,
  titleField,
} from './recordLookup'

export type LatLng = [number, number]

export type Pin = {
  recordID: string
  value: LatLng
  title: string
  color: string
}

export type LegendEntry = { label: string; color: string }

export type RecordMap = {
  pins: Pin[]
  legend: LegendEntry[]
  // Records holding no location in any Geometry field.
  unplaced: number
}

// A record without a status field is a pin in the map's own colour; a status
// whose option sets no colour is grey, as its pill is neutral.
export const PIN_COLOR = '#E56B5B'
export const PIN_COLOR_NEUTRAL = '#a1a1aa'

// A Geometry value as stored: {"coordinates":[lat,lng]}, as text or parsed.
export function parsePoint(raw: unknown): LatLng | undefined {
  let v = raw
  if (typeof v === 'string') {
    try {
      v = JSON.parse(v)
    } catch {
      return undefined
    }
  }
  const c = (v as { coordinates?: unknown } | null)?.coordinates
  if (!Array.isArray(c) || c.length !== 2) return undefined
  const [lat, lng] = c.map(Number)
  if (!Number.isFinite(lat) || !Number.isFinite(lng)) return undefined
  if (Math.abs(lat) > 90 || Math.abs(lng) > 180) return undefined
  return [lat, lng]
}

// A Geometry value as words: its latitude and longitude, or the value itself
// when it holds no point.
export function pointText(raw: unknown): string {
  const p = parsePoint(raw)
  return p ? `${p[0]}, ${p[1]}` : String(raw ?? '')
}

export function isGeometry(f: ViewField) {
  return f.kind === 'Geometry'
}

// Every point a record holds, across its Geometry fields and their values.
export function pointsOf(row: Row, fields: ViewField[]): LatLng[] {
  return fields
    .filter(isGeometry)
    .flatMap(f => [row.values[f.name]].flat())
    .map(parsePoint)
    .filter((p): p is LatLng => !!p)
}

type OptionStyle = { backgroundColor?: string; textColor?: string }

// The colour a status option is drawn in: its background, or its text where
// the background is a pale tint behind it.
export function optionPinColor(field: ViewField, value: string): string | undefined {
  const opts = Array.isArray(field.options) ? field.options : []
  const opt = (opts as ({ value?: string; style?: OptionStyle } | string)[]).find(
    o => typeof o !== 'string' && o.value === value,
  ) as { style?: OptionStyle } | undefined
  const { backgroundColor = '', textColor = '' } = opt?.style ?? {}
  if (backgroundColor && !(textColor && isPale(backgroundColor))) return backgroundColor
  return textColor || undefined
}

function isPale(color: string) {
  const m = /^#?([0-9a-f]{6}|[0-9a-f]{3})$/i.exec(color.trim())
  if (!m) return false
  const hex = m[1].length === 3 ? [...m[1]].map(c => c + c).join('') : m[1]
  const [r, g, b] = [0, 2, 4].map(i => parseInt(hex.slice(i, i + 2), 16) / 255)
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 0.75
}

function statusOf(row: Row, fields: ViewField[]) {
  const f = statusField(fields, row)
  const value = f ? String([row.values[f.name]].flat()[0] ?? '') : ''
  return f && value
    ? {
        text: optionText(f, value),
        color: optionPinColor(f, value) || PIN_COLOR_NEUTRAL,
      }
    : undefined
}

// The pins of a lookup, the legend of the statuses they are coloured by, and
// how many records have no location.
export function recordMapOf(page: Page): RecordMap {
  const fields = columnsOf(page)
  const pins: Pin[] = []
  const legend = new Map<string, string>()
  let unplaced = 0

  for (const row of page.rows) {
    const points = pointsOf(row, fields)
    if (!points.length) {
      unplaced++
      continue
    }

    const tf = titleField(fields, row)
    const name =
      (tf && String([row.values[tf.name]].flat()[0] ?? '')) || page.view?.module.name || ''
    const status = statusOf(row, fields)
    if (status && !legend.has(status.text)) legend.set(status.text, status.color)

    for (const value of points) {
      pins.push({
        recordID: row.recordID,
        value,
        title: status ? `${name} · ${status.text}` : name,
        color: status?.color ?? PIN_COLOR,
      })
    }
  }

  return {
    pins,
    legend: [...legend].map(([label, color]) => ({ label, color })),
    unplaced,
  }
}

// The box the pins span, [[south, west], [north, east]].
export function boundsOf(pins: Pin[]): [LatLng, LatLng] | undefined {
  if (!pins.length) return undefined
  const lats = pins.map(p => p.value[0])
  const lngs = pins.map(p => p.value[1])
  return [
    [Math.min(...lats), Math.min(...lngs)],
    [Math.max(...lats), Math.max(...lngs)],
  ]
}
