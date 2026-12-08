import { computed, getCurrentScope, onScopeDispose, ref, type Ref } from 'vue'
import { usePageDirection } from '../plugins/page-direction'

const MIN_WIDTH = 280
// The gap `.right-sidebar` keeps from each edge of the window (0.75rem).
const MARGIN = 12
// The width kept for a sidebar dragged as far as it goes.
const FULL = Infinity

// Where the topbar drawers' width is kept in this browser.
export const DRAWER_WIDTH_KEY = 'rightSidebar.width'

function storedWidth(): number | null {
  try {
    const w = Number(localStorage.getItem(DRAWER_WIDTH_KEY))
    return w ? Math.max(MIN_WIDTH, w) : null
  } catch {
    return null
  }
}

// The one width the topbar drawers share, read once.
let shared: Ref<number> | null = null

/** The width the section navigation takes while it is docked open beside the
 *  page, 0 while it is closed or floats over the page; set by `CSidebar`. A
 *  right sidebar never reaches under it. */
export const dockedNavWidth = ref(0)

/** A sidebar on the page's end side, resized by dragging its start edge: it
 *  grows by as far as the pointer moves towards the page, so the edge stays
 *  under the pointer, up to the window less its margins and the docked
 *  navigation (`dockedNavWidth`). Started without
 *  a pointer event, it is as wide as the pointer is from the page's end edge.
 *  While dragging, nothing on the page can be selected. `shared` gives the
 *  topbar drawers one width, kept in this browser as it is dragged. `beside`
 *  is the room a panel open against the drawer's start edge takes: the drawer
 *  gives it up while the panel is open and has its width back once it closes. */
export function useRightSidebarResize(
  defaultWidth = 440,
  opts: { shared?: boolean; beside?: () => number } = {},
) {
  const direction = usePageDirection()
  if (opts.shared && !shared) shared = ref(storedWidth() ?? defaultWidth)
  const width = opts.shared ? shared! : ref(defaultWidth)

  const viewport = ref(typeof window === 'undefined' ? Infinity : window.innerWidth)
  const onWindowResize = () => (viewport.value = window.innerWidth)
  if (typeof window !== 'undefined') window.addEventListener('resize', onWindowResize)

  const maxWidth = () =>
    Math.max(
      MIN_WIDTH,
      viewport.value - 2 * MARGIN - dockedNavWidth.value - Math.max(0, opts.beside?.() ?? 0),
    )

  // The width drawn: the one kept, within what the window leaves.
  const drawerWidth = computed(() => Math.min(width.value, maxWidth()))
  const isResizingDrawer = ref(false)
  // Where the drag started: the pointer and the width it grabbed.
  let grab: { x: number; width: number } | null = null

  function startDrawerResize(e?: MouseEvent) {
    e?.preventDefault()
    viewport.value = window.innerWidth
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
    // Dragged as far as it goes, it fills whatever room there is from then on.
    width.value = newWidth >= maxWidth() ? FULL : Math.max(MIN_WIDTH, newWidth)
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
      localStorage.setItem(DRAWER_WIDTH_KEY, String(Math.round(width.value)))
    } catch {
      // storage refused: the width lasts until the page is reloaded
    }
  }

  if (getCurrentScope())
    onScopeDispose(() => {
      stopDrawerResize()
      if (typeof window !== 'undefined') window.removeEventListener('resize', onWindowResize)
    })

  return {
    drawerWidth,
    isResizingDrawer,
    startDrawerResize,
  }
}
