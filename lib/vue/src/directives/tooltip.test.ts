import { beforeEach, describe, expect, it, vi } from 'vitest'
import { defineComponent, nextTick } from 'vue'
import { mount } from '@vue/test-utils'
import { Tooltip, applyGutter, clampLeft, withGutter } from './tooltip'

function rect(left: number, width: number) {
  return {
    left,
    width,
    right: left + width,
    top: 0,
    bottom: 0,
    height: 0,
    x: left,
    y: 0,
    toJSON() {},
  }
}

/** A tooltip already aligned by PrimeVue, with its arrow on the target. */
function aligned(position: string, left: number, width: number, arrowLeft: number) {
  const tooltip = document.createElement('div')
  tooltip.setAttribute('data-p-position', position)
  tooltip.style.left = `${left}px`
  tooltip.getBoundingClientRect = () => rect(left, width) as DOMRect
  const arrow = document.createElement('div')
  arrow.style.left = `${arrowLeft}px`
  return {
    tooltip,
    arrow,
    instance: { align: vi.fn(), getTooltipElement: () => tooltip, getArrowElement: () => arrow },
  }
}

describe('clampLeft', () => {
  it('holds the box between the gutters', () => {
    expect(clampLeft(100, 200, 375, 15)).toBe(100)
    expect(clampLeft(0, 200, 375, 15)).toBe(15)
    expect(clampLeft(300, 200, 375, 15)).toBe(160)
  })

  it('pins a box wider than the room to the left gutter', () => {
    expect(clampLeft(0, 400, 375, 15)).toBe(15)
  })
})

describe('applyGutter', () => {
  beforeEach(() => {
    // jsdom lays nothing out: the viewport and the root font size are given, as a phone's.
    Object.defineProperty(document.documentElement, 'clientWidth', {
      value: 375,
      configurable: true,
    })
    document.documentElement.style.fontSize = '15px'
  })

  it('moves a tooltip at the right edge in and the arrow out by the same amount', () => {
    const { tooltip, arrow, instance } = aligned('bottom', 300, 200, 100)
    applyGutter(instance, document.createElement('button'))
    expect(tooltip.style.left).toBe('160px')
    expect(arrow.style.left).toBe('240px')
  })

  it('leaves a tooltip that already sits inside the gutters alone', () => {
    const { tooltip, arrow, instance } = aligned('top', 100, 200, 100)
    applyGutter(instance, document.createElement('button'))
    expect(tooltip.style.left).toBe('100px')
    expect(arrow.style.left).toBe('100px')
  })

  it('leaves left and right placements to PrimeVue', () => {
    const { tooltip, instance } = aligned('left', 300, 200, 0)
    applyGutter(instance, document.createElement('button'))
    expect(tooltip.style.left).toBe('300px')
  })

  it('runs after every align once wrapped', () => {
    const { tooltip, instance } = aligned('bottom', 300, 200, 100)
    const align = instance.align
    withGutter(instance)
    instance.align(document.createElement('button'))
    expect(align).toHaveBeenCalledTimes(1)
    expect(tooltip.style.left).toBe('160px')
  })
})

describe('Tooltip directive', () => {
  it('still shows PrimeVue tooltip text on hover', async () => {
    const Host = defineComponent({
      directives: { tooltip: Tooltip },
      template: `<button v-tooltip.bottom="'Refresh available options'">go</button>`,
    })
    const wrapper = mount(Host, { attachTo: document.body })
    await wrapper.find('button').trigger('mouseenter')
    // PrimeVue shows after a zero-delay timer, not on the event itself
    await new Promise(resolve => setTimeout(resolve, 20))
    await nextTick()
    const tooltip = document.body.querySelector('[role="tooltip"]')
    expect(tooltip?.textContent).toBe('Refresh available options')
    wrapper.unmount()
  })
})
