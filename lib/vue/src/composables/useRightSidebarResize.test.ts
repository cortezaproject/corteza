import { afterEach, describe, expect, it } from 'vitest'
import { effectScope } from 'vue'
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

  it('selects no text while dragging and restores selection after', () => {
    const r = useRightSidebarResize()
    const down = new MouseEvent('mousedown', { cancelable: true })
    r.startDrawerResize(down)
    expect(down.defaultPrevented).toBe(true)
    expect(document.body.style.userSelect).toBe('none')
    const move = new MouseEvent('mousemove', { cancelable: true, clientX: 500 })
    document.dispatchEvent(move)
    expect(move.defaultPrevented).toBe(true)
    document.dispatchEvent(new MouseEvent('mouseup'))
    expect(document.body.style.userSelect).toBe('')
  })

  it('restores selection when the sidebar goes away mid-drag', () => {
    const scope = effectScope()
    const r = scope.run(() => useRightSidebarResize())!
    r.startDrawerResize(new MouseEvent('mousedown', { cancelable: true }))
    scope.stop()
    expect(document.body.style.userSelect).toBe('')
    expect(r.isResizingDrawer.value).toBe(false)
  })
})
