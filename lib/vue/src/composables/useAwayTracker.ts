import { onBeforeUnmount, onMounted, watch } from 'vue'
import { useStatusStore } from '../stores/useStatusStore'

// Input inside this long of the last counted one is not counted again.
const NOTICE_EVERY = 5000

const INPUT = ['pointerdown', 'pointermove', 'keydown', 'wheel', 'touchstart'] as const

/**
 * Tells the status store when this tab's person is away from it: no input
 * for the store's `awayAfter`, which a hidden tab gets none of. Input, or the
 * tab coming back into view, makes them present again. The shell runs it
 * once.
 */
export function useAwayTracker(): void {
  const store = useStatusStore()
  let timer: ReturnType<typeof setTimeout> | undefined
  let noticed = 0

  function arm(): void {
    clearTimeout(timer)
    timer = setTimeout(() => store.setAway(true), store.awayAfter)
  }

  function present(force = false): void {
    const now = Date.now()
    if (!force && now - noticed < NOTICE_EVERY && !store.away) return
    noticed = now
    if (store.away) store.setAway(false)
    arm()
  }

  const onInput = () => present()
  const onVisible = () => {
    if (document.visibilityState === 'visible') present(true)
  }

  watch(() => store.awayAfter, arm)

  onMounted(() => {
    for (const e of INPUT) window.addEventListener(e, onInput, { passive: true, capture: true })
    window.addEventListener('focus', onInput)
    document.addEventListener('visibilitychange', onVisible)
    present(true)
  })

  onBeforeUnmount(() => {
    clearTimeout(timer)
    for (const e of INPUT) window.removeEventListener(e, onInput, { capture: true })
    window.removeEventListener('focus', onInput)
    document.removeEventListener('visibilitychange', onVisible)
  })
}
