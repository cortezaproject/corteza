import { Apply, NoID } from '../../../../cast'
import { IsOf } from '../../../../guards'

interface FeedOptions {
  color: string
  prefilter: string
  moduleID: string
  // Polygon fill, its alpha included; empty fills with the line colour, faintly.
  fillColor: string
}

export type FeedInput = Partial<Feed> | Feed

/** How a feed's points are joined: not at all, as a line, or as a closed polygon. */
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
}

/**
 * Feed class represents an event feed for the given calendar
 */
export default class Feed {
  public resource = 'compose:record'
  public titleField = ''
  // The hover label of the feed's line or polygon; empty uses the module's name.
  public label = ''
  public geometryField = ''
  public displayMarker = true
  public markerShape: MarkerShape = 'pin'
  public shape: FeedShape = 'none'
  public dashed = false
  // The field a line's or polygon's points are ordered by; empty keeps the records' order.
  public sortField = ''
  public options: FeedOptions = { ...defOptions }

  constructor(i?: FeedInput) {
    this.apply(i)
  }

  apply(i?: FeedInput): void {
    if (!i) return

    if (IsOf<Feed>(i, 'resource')) {
      Apply(this, i, String, 'resource', 'titleField', 'label', 'geometryField', 'sortField')
      Apply(this, i, Boolean, 'displayMarker', 'dashed')

      if (markerShapes.includes(i.markerShape as MarkerShape)) {
        this.markerShape = i.markerShape as MarkerShape
      }

      if (feedShapes.includes(i.shape as FeedShape)) {
        this.shape = i.shape as FeedShape
      }

      if (i.options) {
        this.options = { ...this.options, ...i.options }
      }
    }
  }

  isValid(): boolean {
    return this.options.moduleID !== NoID && !!this.geometryField
  }
}
