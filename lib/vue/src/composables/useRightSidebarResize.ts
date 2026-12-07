import { getCurrentScope, onScopeDispose, ref, type Ref } from 'vue'
import { usePageDirection } from '../plugins/page-direction'

const MIN_WIDTH = 280
const MAX_WIDTH = 800

// Where the topbar drawers' width is kept in this browser.
export const DRAWER_WIDTH_KEY = 'rightSidebar.width'

const clamp = (w: number) => Math.max(MIN_WIDTH, Math.min(MAX_WIDTH, w))

function storedWidth(): number | null {
  try {
    const w = Number(localStorage.getItem(DRAWER_WIDTH_KEY))
    return w ? clamp(w) : null
  } catch {
    return null
  }
}

// The one width the topbar drawers share, read once.
let shared: Ref<number> | null = null

/** A sidebar on the page's end side, resized by dragging its start edge: it
 *  grows by as far as the pointer moves towards the page, so the edge stays
 *  under the pointer. Started without a pointer event, it is as wide as the
 *  pointer is from the page's end edge. While dragging, nothing on the page
 *  can be selected. `shared` gives the topbar drawers one width, kept in this
 *  browser as it is dragged. */
export function useRightSidebarResize(defaultWidth = 440, opts: { shared?: boolean } = {}) {
  const direction = usePageDirection()
  if (opts.shared && !shared) shared = ref(storedWidth() ?? defaultWidth)
  const drawerWidth = opts.shared ? shared! : ref(defaultWidth)
  const isResizingDrawer = ref(false)
  // Where the drag started: the pointer and the width it grabbed.
  let grab: { x: number; width: number } | null = null

  function startDrawerResize(e?: MouseEvent) {
    e?.preventDefault()
    grab = e ? { x: e.clientX, width: drawerWidth.value } : null
    isResizingDrawer.value = true
    document.body.style.userSelect = 'none'
    document.body.style.cursor = 'ew-resize'
    document.addEventListener('mousemove', resizeDrawer)
    document.addEventListener('mouseup', stopDrawerResize)
  }

  function resizeDrawer(e: MouseEvent) {
    if (!isResizingDrawer.value) return
    e.preventDefault()
    const rtl = direction.value === 'rtl'
    const newWidth = grab
      ? grab.width + (rtl ? e.clientX - grab.x : grab.x - e.clientX)
      : rtl
        ? e.clientX
        : window.innerWidth - e.clientX
    drawerWidth.value = clamp(newWidth)
  }

  function stopDrawerResize() {
    if (!isResizingDrawer.value) return
    isResizingDrawer.value = false
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
    document.removeEventListener('mousemove', resizeDrawer)
    document.removeEventListener('mouseup', stopDrawerResize)
    if (!opts.shared) return
    try {
      localStorage.setItem(DRAWER_WIDTH_KEY, String(Math.round(drawerWidth.value)))
    } catch {
      // storage refused: the width lasts until the page is reloaded
    }
  }

  if (getCurrentScope()) onScopeDispose(stopDrawerResize)

  return {
    drawerWidth,
    isResizingDrawer,
    startDrawerResize,
  }
}
