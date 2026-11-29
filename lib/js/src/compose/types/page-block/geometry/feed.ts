import { Apply, NoID } from '../../../../cast'
import { IsOf } from '../../../../guards'

interface FeedOptions {
  color: string
  prefilter: string
  moduleID: string
  // Polygon fill; an empty colour fills with the line colour.
  fillColor: string
  fillOpacity: number
}

export type FeedInput = Partial<Feed> | Feed

/** How a feed's points are joined: not at all, as a line, or as an outline. */
export type FeedShape = 'none' | 'line' | 'polygon'

export type MarkerShape = 'pin' | 'circle' | 'square' | 'triangle' | 'star'

export const feedShapes: ReadonlyArray<FeedShape> = Object.freeze(['none', 'line', 'polygon'])

export const markerShapes: ReadonlyArray<MarkerShape> = Object.freeze([
  'pin',
  'circle',
  'square',
  'triangle',
  'star',
])

const defOptions = {
  moduleID: NoID,
  color: '#E56B5B',
  prefilter: '',
  fillColor: '',
  fillOpacity: 0.2,
}

/**
 * Feed class represents an event feed for the given calendar
 */
export default class Feed {
  public resource = 'compose:record'
  public titleField = ''
  public geometryField = ''
  public displayMarker = true
  // Kept in step with `shape` for readers of blocks saved before it existed.
  public displayPolygon = false
  public markerShape: MarkerShape = 'pin'
  public shape: FeedShape = 'none'
  public dashed = false
  // The field a line's points are ordered by; empty keeps the records' order.
  public sortField = ''
  public options: FeedOptions = { ...defOptions }

  constructor(i?: FeedInput) {
    this.apply(i)
  }

  apply(i?: FeedInput): void {
    if (!i) return

    if (IsOf<Feed>(i, 'resource')) {
      Apply(this, i, String, 'resource', 'titleField', 'geometryField', 'sortField')
      Apply(this, i, Boolean, 'displayMarker', 'displayPolygon', 'dashed')

      if (markerShapes.includes(i.markerShape as MarkerShape)) {
        this.markerShape = i.markerShape as MarkerShape
      }

      if (feedShapes.includes(i.shape as FeedShape)) {
        this.shape = i.shape as FeedShape
      } else if (i.displayPolygon !== undefined) {
        this.shape = i.displayPolygon ? 'polygon' : 'none'
      }
      this.displayPolygon = this.shape === 'polygon'

      if (i.options) {
        this.options = { ...this.options, ...i.options }
      }
      const opacity = Number(this.options.fillOpacity)
      this.options.fillOpacity = Number.isFinite(opacity)
        ? Math.min(1, Math.max(0, opacity))
        : defOptions.fillOpacity
    }
  }

  isValid(): boolean {
    return this.options.moduleID !== NoID && !!this.geometryField
  }
}
