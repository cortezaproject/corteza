import PrimeTooltip from 'primevue/tooltip'
import type { Directive } from 'vue'

/** Space a tooltip keeps from the viewport's left and right edges, in rem. */
export const TOOLTIP_GUTTER_REM = 1

/** The width every tooltip is capped at: 20rem, or the viewport less a gutter each side. */
export const TOOLTIP_MAX_WIDTH = `min(20rem, calc(100vw - ${2 * TOOLTIP_GUTTER_REM}rem))`

/**
 * Where a box `width` wide at `left` lands once held inside the gutters.
 * A box wider than the room between them pins to the left gutter.
 */
export function clampLeft(
  left: number,
  width: number,
  viewportWidth: number,
  gutter: number,
): number {
  const rightmost = viewportWidth - gutter - width
  if (rightmost < gutter) return gutter
  return Math.min(Math.max(left, gutter), rightmost)
}

function gutterPx(): number {
  const rootFontSize = parseFloat(getComputedStyle(document.documentElement).fontSize)
  return TOOLTIP_GUTTER_REM * (rootFontSize || 16)
}

type TooltipInstance = {
  align: (host: HTMLElement) => void
  getTooltipElement: (host: HTMLElement) => HTMLElement | null
  getArrowElement: (host: HTMLElement) => HTMLElement | null
}

/**
 * Moves an aligned tooltip back inside the gutters and keeps its arrow on the
 * target. PrimeVue centres a top or bottom tooltip on its target and stops it
 * at the viewport's edge, not at a gutter; left and right placements already
 * sit beside their target, inside the page.
 */
export function applyGutter(instance: TooltipInstance, host: HTMLElement): void {
  const tooltip = instance.getTooltipElement(host)
  if (!tooltip) return
  const position = tooltip.getAttribute('data-p-position')
  if (position !== 'top' && position !== 'bottom') return

  const rect = tooltip.getBoundingClientRect()
  const dx =
    clampLeft(rect.left, rect.width, document.documentElement.clientWidth, gutterPx()) - rect.left
  if (!dx) return

  tooltip.style.left = `${(parseFloat(tooltip.style.left) || 0) + dx}px`
  const arrow = instance.getArrowElement(host)
  if (arrow) arrow.style.left = `${(parseFloat(arrow.style.left) || 0) - dx}px`
}

/** Wraps a directive instance's `align` so every alignment ends inside the gutters. */
export function withGutter(instance: TooltipInstance): void {
  const align = instance.align
  instance.align = function (this: TooltipInstance, host: HTMLElement) {
    align.call(this, host)
    applyGutter(this, host)
  }
}

/**
 * PrimeVue's tooltip directive, held a gutter away from the viewport's sides.
 * PrimeVue has no hook after alignment, so the directive instance it exposes
 * on the host as `$tooltip` gets its `align` wrapped once, when it is created;
 * the later hooks copy the instance and keep the wrapper.
 */
export const Tooltip: Directive = {
  ...PrimeTooltip,
  created(el, binding, vnode, prevVnode) {
    PrimeTooltip.created?.(el, binding, vnode, prevVnode)
    const instance = (el as HTMLElement & { $tooltip?: TooltipInstance }).$tooltip
    if (instance) withGutter(instance)
  },
}
