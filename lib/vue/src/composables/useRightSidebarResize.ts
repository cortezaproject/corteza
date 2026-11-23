import { getCurrentScope, onScopeDispose, ref } from 'vue'
import { usePageDirection } from '../plugins/page-direction'

/** A sidebar on the page's end side, as wide as the pointer is from that edge.
 *  While dragging, nothing on the page can be selected. */
export function useRightSidebarResize(defaultWidth = 440) {
  const direction = usePageDirection()
  const drawerWidth = ref(defaultWidth)
  const isResizingDrawer = ref(false)

  function startDrawerResize(e?: MouseEvent) {
    e?.preventDefault()
    isResizingDrawer.value = true
    document.body.style.userSelect = 'none'
    document.body.style.cursor = 'ew-resize'
    document.addEventListener('mousemove', resizeDrawer)
    document.addEventListener('mouseup', stopDrawerResize)
  }

  function resizeDrawer(e: MouseEvent) {
    if (!isResizingDrawer.value) return
    e.preventDefault()
    const newWidth = direction.value === 'rtl' ? e.clientX : window.innerWidth - e.clientX
    drawerWidth.value = Math.max(280, Math.min(800, newWidth))
  }

  function stopDrawerResize() {
    if (!isResizingDrawer.value) return
    isResizingDrawer.value = false
    document.body.style.userSelect = ''
    document.body.style.cursor = ''
    document.removeEventListener('mousemove', resizeDrawer)
    document.removeEventListener('mouseup', stopDrawerResize)
  }

  if (getCurrentScope()) onScopeDispose(stopDrawerResize)

  return {
    drawerWidth,
    isResizingDrawer,
    startDrawerResize,
  }
}
