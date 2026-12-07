import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { effectScope } from 'vue'
import { applyPageDirection } from '../plugins/page-direction'
import { DRAWER_WIDTH_KEY, useRightSidebarResize } from './useRightSidebarResize'

// The sidebar sits on the page's end side. Dragging its handle grows it by as
// far as the pointer moves towards the page; started without a pointer event,
// its width is the pointer's distance from that edge.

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

  it('keeps the edge under the pointer, wherever it was grabbed', () => {
    applyPageDirection('ltr')
    const r = useRightSidebarResize(440)
    // grabbed 12px in from where the pointer's distance would put it
    r.startDrawerResize(new MouseEvent('mousedown', { clientX: window.innerWidth - 452 }))
    document.dispatchEvent(new MouseEvent('mousemove', { clientX: window.innerWidth - 552 }))
    document.dispatchEvent(new MouseEvent('mouseup'))
    expect(r.drawerWidth.value).toBe(540)
  })

  it('keeps the edge under the pointer right to left', () => {
    applyPageDirection('rtl')
    const r = useRightSidebarResize(440)
    r.startDrawerResize(new MouseEvent('mousedown', { clientX: 452 }))
    document.dispatchEvent(new MouseEvent('mousemove', { clientX: 552 }))
    document.dispatchEvent(new MouseEvent('mouseup'))
    expect(r.drawerWidth.value).toBe(540)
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

describe('the topbar drawers’ shared width', () => {
  // the shared width is read once per page load; each test loads afresh
  const fresh = async () => {
    vi.resetModules()
    return (await import('./useRightSidebarResize')).useRightSidebarResize
  }
  const dragTo = (r: ReturnType<typeof useRightSidebarResize>, clientX: number) => {
    r.startDrawerResize()
    document.dispatchEvent(new MouseEvent('mousemove', { clientX }))
    document.dispatchEvent(new MouseEvent('mouseup'))
  }

  beforeEach(() => {
    localStorage.clear()
    applyPageDirection('ltr')
  })

  it('is one width for every drawer, kept for the next page load', async () => {
    const use = await fresh()
    const messaging = use(440, { shared: true })
    const assistant = use(440, { shared: true })
    dragTo(messaging, window.innerWidth - 600)
    expect(assistant.drawerWidth.value).toBe(600)
    expect(localStorage.getItem(DRAWER_WIDTH_KEY)).toBe('600')

    const again = await fresh()
    expect(again(440, { shared: true }).drawerWidth.value).toBe(600)
  })

  it('leaves a panel of its own out of it', async () => {
    const use = await fresh()
    const drawer = use(440, { shared: true })
    const editor = use()
    dragTo(editor, window.innerWidth - 700)
    expect(drawer.drawerWidth.value).toBe(440)
    expect(localStorage.getItem(DRAWER_WIDTH_KEY)).toBeNull()
  })

  it('keeps a stored width between 280 and 800', async () => {
    localStorage.setItem(DRAWER_WIDTH_KEY, '5000')
    const use = await fresh()
    expect(use(440, { shared: true }).drawerWidth.value).toBe(800)
  })
})
