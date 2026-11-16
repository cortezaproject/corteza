import { afterEach, describe, expect, it } from 'vitest'
import { applyPageDirection } from '../plugins/page-direction'
import { useRightSidebarResize } from './useRightSidebarResize'

// The sidebar sits on the page's end side, so dragging its handle sets its
// width to the pointer's distance from that edge.

const drag = (clientX: number) => {
  const r = useRightSidebarResize()
  r.startDrawerResize()
  document.dispatchEvent(new MouseEvent('mousemove', { clientX }))
  document.dispatchEvent(new MouseEvent('mouseup'))
  return r.drawerWidth.value
}

afterEach(() => applyPageDirection('ltr'))

describe('useRightSidebarResize', () => {
  it('measures from the right edge left to right', () => {
    applyPageDirection('ltr')
    expect(drag(window.innerWidth - 500)).toBe(500)
  })

  it('measures from the left edge right to left', () => {
    applyPageDirection('rtl')
    expect(drag(500)).toBe(500)
  })

  it('keeps the width between 280 and 800', () => {
    applyPageDirection('rtl')
    expect(drag(100)).toBe(280)
    expect(drag(window.innerWidth)).toBe(800)
  })
})
