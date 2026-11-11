export interface Rect {
  x: number
  y: number
  width: number
  height: number
}

export interface FitArea {
  width: number
  height: number
  // what covers the canvas from its top and from its right, in pixels
  top: number
  right: number
}

import { ADD_TRIGGER_GAP, NODE_DIMENSIONS } from './flow-constants'

export const FIT_PAD = 32
export const FIT_MIN_ZOOM = 0.2
export const FIT_MAX_ZOOM = 1.5

// The viewport that fits `bounds` (the flow, in flow coordinates) into the part
// of the canvas `area` leaves uncovered, padded, never past FIT_MAX_ZOOM nor
// below FIT_MIN_ZOOM; a flow too large even then starts at the area's top left.
export function fitViewport(bounds: Rect, area: FitArea) {
  const width = area.width - area.right - 2 * FIT_PAD
  const height = area.height - area.top - 2 * FIT_PAD
  const zoom = Math.min(
    FIT_MAX_ZOOM,
    Math.max(FIT_MIN_ZOOM, Math.min(width / bounds.width, height / bounds.height)),
  )
  return {
    x: FIT_PAD + Math.max(0, (width - bounds.width * zoom) / 2) - bounds.x * zoom,
    y: area.top + FIT_PAD + Math.max(0, (height - bounds.height * zoom) / 2) - bounds.y * zoom,
    zoom,
  }
}

// The flow's bounds widened to keep the Add trigger card the rightmost
// trigger carries beside it (`trigger`: that trigger's position and width) in
// view: by its overhang on the right and as much on the left, so the flow
// itself stays centred.
export function withAddTrigger(bounds: Rect, trigger?: { x: number; width: number }): Rect {
  if (!trigger) return bounds
  const right = trigger.x + trigger.width + ADD_TRIGGER_GAP + NODE_DIMENSIONS.WIDTH
  const overhang = Math.max(0, right - (bounds.x + bounds.width))
  return { ...bounds, x: bounds.x - overhang, width: bounds.width + 2 * overhang }
}
