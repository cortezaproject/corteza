import { ref } from 'vue'

// How long a start-up may take before the logo is shown over it, and how long
// a logo that was shown stays, so it is read and never a flicker.
export const LOGO_AFTER_MS = 400
export const LOGO_AT_LEAST_MS = 500

// The cover over the app while it starts: `covering` from the first moment
// until `done()` is called, `logo` only once the start-up has outlasted
// `logoAfter`. A logo on screen keeps the cover up for `logoAtLeast`.
export function useBootSplash({ logoAfter = LOGO_AFTER_MS, logoAtLeast = LOGO_AT_LEAST_MS } = {}) {
  const covering = ref(true)
  const logo = ref(false)
  let logoSince = 0

  let waiting = setTimeout(() => {
    logo.value = true
    logoSince = Date.now()
  }, logoAfter)

  function uncover() {
    covering.value = false
    logo.value = false
  }

  function done() {
    clearTimeout(waiting)
    if (!covering.value) return
    if (!logo.value) return uncover()
    waiting = setTimeout(uncover, Math.max(0, logoAtLeast - (Date.now() - logoSince)))
  }

  return { covering, logo, done }
}
