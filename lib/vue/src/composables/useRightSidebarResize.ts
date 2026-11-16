import { ref } from 'vue'
import { usePageDirection } from '../plugins/page-direction'

/** A sidebar on the page's end side, as wide as the pointer is from that edge. */
export function useRightSidebarResize(defaultWidth = 440) {
  const direction = usePageDirection()
  const drawerWidth = ref(defaultWidth)
  const isResizingDrawer = ref(false)

  function startDrawerResize() {
    isResizingDrawer.value = true
    document.addEventListener('mousemove', resizeDrawer)
    document.addEventListener('mouseup', stopDrawerResize)
  }

  function resizeDrawer(e: MouseEvent) {
    if (!isResizingDrawer.value) return
    const newWidth = direction.value === 'rtl' ? e.clientX : window.innerWidth - e.clientX
    drawerWidth.value = Math.max(280, Math.min(800, newWidth))
  }

  function stopDrawerResize() {
    isResizingDrawer.value = false
    document.removeEventListener('mousemove', resizeDrawer)
    document.removeEventListener('mouseup', stopDrawerResize)
  }

  return {
    drawerWidth,
    isResizingDrawer,
    startDrawerResize,
  }
}
