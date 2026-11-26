// A screen's file is fetched when the screen is first opened, under a name
// that changes with every build. A tab opened before a deploy asks for a file
// the server no longer has; reloading the page picks up the new build.

const RELOADED_AT = 'chunkReload.at'

// Two failures this close together are not a deploy: the file is missing from
// the build that is live, and reloading again would loop.
const QUIET_MS = 10000

const CHUNK_ERRORS = [
  /Failed to fetch dynamically imported module/i,
  /error loading dynamically imported module/i,
  /Importing a module script failed/i,
  /Unable to preload CSS/i,
]

export function isChunkError(err) {
  const message = String(err?.message || err || '')
  return CHUNK_ERRORS.some(pattern => pattern.test(message))
}

// Returns reload(target): leaves for target (or reloads where it is) unless it
// did so a moment ago, and says whether it left.
export function makeChunkReload({ storage, now = Date.now, leave }) {
  return function reload(target = '') {
    try {
      const last = Number(storage.getItem(RELOADED_AT)) || 0
      if (now() - last < QUIET_MS) return false
      storage.setItem(RELOADED_AT, String(now()))
    } catch {
      // nowhere to remember the reload, so nothing stops a loop
      return false
    }

    leave(target)
    return true
  }
}

// Wires the reload to both ways a missing file shows: a navigation that
// fails, which knows where it was going, and any other lazy import (a
// dialog, a block), which vite reports on window.
export function installChunkReload(router, { win = window } = {}) {
  const reload = makeChunkReload({
    storage: win.sessionStorage,
    leave: target => (target ? win.location.assign(target) : win.location.reload()),
  })

  router.onError((err, to) => {
    if (isChunkError(err)) reload(to?.fullPath ? router.resolve(to.fullPath).href : '')
  })

  // After the router's turn: a failed navigation reports here first, and it
  // is the router that knows the screen being opened.
  win.addEventListener('vite:preloadError', () => {
    win.setTimeout(() => reload(), 50)
  })

  return reload
}
