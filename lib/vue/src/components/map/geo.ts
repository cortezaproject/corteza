/**
 * Coordinate helpers shared by CMap and by anything that stores a map view
 * (the geometry field and page-block configurators).
 *
 * They live outside the SFC because the comparison maths is what keeps a
 * two-way bound map from oscillating, and that is worth testing without a
 * browser or a leaflet instance in the way.
 */

export type LatLng = [number, number]
export type Bounds = [LatLng, LatLng]

/**
 * A coordinate that has been through leaflet comes back derived from the pixel
 * origin, so an echoed value is never bit-identical to the one we sent. 1e-6
 * degrees is ~11cm: below that two coordinates are the same place, and treating
 * them as different is exactly what turns a prop echo into an endless
 * pan → moveend → emit → pan loop.
 */
export const COORD_EPSILON = 1e-6

/** Decimals kept when a coordinate is persisted — matches COORD_EPSILON. */
export const COORD_PRECISION = 6

function isFiniteNumber(v: unknown): v is number {
  return typeof v === 'number' && Number.isFinite(v)
}

export function isLatLng(v: unknown): v is LatLng {
  return Array.isArray(v) && v.length === 2 && isFiniteNumber(v[0]) && isFiniteNumber(v[1])
}

/** [lat, lng] or null — never a partially valid pair. */
export function parseLatLng(v: unknown): LatLng | null {
  return isLatLng(v) ? [v[0], v[1]] : null
}

/**
 * [[swLat, swLng], [neLat, neLng]] or null. Corners are normalised so that a
 * viewport captured while dragging north-west compares equal to the same area
 * captured while dragging south-east.
 */
export function parseBounds(v: unknown): Bounds | null {
  if (!Array.isArray(v) || v.length !== 2) return null
  const a = parseLatLng(v[0])
  const b = parseLatLng(v[1])
  if (!a || !b) return null
  return [
    [Math.min(a[0], b[0]), Math.min(a[1], b[1])],
    [Math.max(a[0], b[0]), Math.max(a[1], b[1])],
  ]
}

/**
 * Both callers use this to decide "has anything actually changed?", so two
 * absent positions count as equal and an absent one never equals a real one.
 */
export function sameLatLng(a: unknown, b: unknown, epsilon: number = COORD_EPSILON): boolean {
  const l = parseLatLng(a)
  const r = parseLatLng(b)
  if (!l || !r) return !l && !r
  return Math.abs(l[0] - r[0]) <= epsilon && Math.abs(l[1] - r[1]) <= epsilon
}

export function sameBounds(a: unknown, b: unknown, epsilon: number = COORD_EPSILON): boolean {
  const l = parseBounds(a)
  const r = parseBounds(b)
  if (!l || !r) return !l && !r
  return sameLatLng(l[0], r[0], epsilon) && sameLatLng(l[1], r[1], epsilon)
}

export function roundCoord(n: number, precision: number = COORD_PRECISION): number {
  const factor = 10 ** precision
  return Math.round(n * factor) / factor
}

/** Persisted coordinates are rounded so a stored view stays human-readable. */
export function roundLatLng(v: unknown, precision: number = COORD_PRECISION): LatLng | null {
  const pair = parseLatLng(v)
  return pair ? [roundCoord(pair[0], precision), roundCoord(pair[1], precision)] : null
}

export function roundBounds(v: unknown, precision: number = COORD_PRECISION): Bounds | null {
  const bounds = parseBounds(v)
  if (!bounds) return null
  return [roundLatLng(bounds[0], precision) as LatLng, roundLatLng(bounds[1], precision) as LatLng]
}

/**
 * The four corners of a bounds box, as a closed ring a polygon layer can draw.
 * Used to show which area a locked view actually covers.
 */
export function boundsRing(v: unknown): LatLng[] | null {
  const bounds = parseBounds(v)
  if (!bounds) return null
  const [[swLat, swLng], [neLat, neLng]] = bounds
  return [
    [swLat, swLng],
    [neLat, swLng],
    [neLat, neLng],
    [swLat, neLng],
  ]
}

const EARTH_RADIUS_M = 6371008.8

/** Great-circle distance between two lat-lngs, in metres. */
export function distanceMeters(a: LatLng, b: LatLng): number {
  const rad = Math.PI / 180
  const dLat = (b[0] - a[0]) * rad
  const dLng = (b[1] - a[1]) * rad
  const h =
    Math.sin(dLat / 2) ** 2 + Math.cos(a[0] * rad) * Math.cos(b[0] * rad) * Math.sin(dLng / 2) ** 2
  return 2 * EARTH_RADIUS_M * Math.asin(Math.min(1, Math.sqrt(h)))
}

/**
 * For each point, the point it shares a spot with: the first earlier point no
 * more than `radius` metres away, or itself. Points are bucketed into cells of
 * `radius` so each is compared only with its neighbours.
 */
export function spotAnchors(points: LatLng[], radius: number): LatLng[] {
  const cellLat = radius / 111320
  const cells = new Map<string, LatLng[]>()

  return points.map(p => {
    const cellLng = cellLat / Math.max(Math.cos((p[0] * Math.PI) / 180), 0.01)
    const row = Math.floor(p[0] / cellLat)
    const col = Math.floor(p[1] / cellLng)

    for (let dr = -1; dr <= 1; dr++) {
      for (let dc = -1; dc <= 1; dc++) {
        for (const anchor of cells.get(`${row + dr}:${col + dc}`) || []) {
          if (distanceMeters(p, anchor) <= radius) return anchor
        }
      }
    }

    const key = `${row}:${col}`
    cells.set(key, [...(cells.get(key) || []), p])
    return p
  })
}
