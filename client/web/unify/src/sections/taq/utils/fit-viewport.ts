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
// A TAQ opens at no more than 100%, so its steps read at the picker's size;
// the fit button may zoom a small flow in to fill the canvas.
export const FIT_OPEN_MAX_ZOOM = 1
export const FIT_MAX_ZOOM = 1.5

// The viewport that fits `bounds` (the flow, in flow coordinates) into the part
// of the canvas `area` leaves uncovered, padded, never past `maxZoom` nor
// below FIT_MIN_ZOOM; a flow too large even then starts at the area's top left.
export function fitViewport(bounds: Rect, area: FitArea, maxZoom = FIT_MAX_ZOOM) {
  const width = area.width - area.right - 2 * FIT_PAD
  const height = area.height - area.top - 2 * FIT_PAD
  const zoom = Math.min(
    maxZoom,
    Math.max(FIT_MIN_ZOOM, Math.min(width / bounds.width, height / bounds.height)),
  )
  return {
    x: FIT_PAD + Math.max(0, (width - bounds.width * zoom) / 2) - bounds.x * zoom,
    y: area.top + FIT_PAD + Math.max(0, (height - bounds.height * zoom) / 2) - bounds.y * zoom,
    zoom,
  }
}

// The flow's bounds with the Add trigger card the rightmost trigger carries
// beside it (`trigger`: that trigger's position and width), when it shows.
export function withAddTrigger(bounds: Rect, trigger?: { x: number; width: number }): Rect {
  if (!trigger) return bounds
  const right = trigger.x + trigger.width + ADD_TRIGGER_GAP + NODE_DIMENSIONS.WIDTH
  return { ...bounds, width: Math.max(bounds.x + bounds.width, right) - bounds.x }
}
