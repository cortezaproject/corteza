import { ref } from 'vue'

// Autosave for one open register record. `snapshot()` reads what a save
// would write as a comparable string, or null while the record cannot be
// saved; `save()` writes the current record and must build its request
// before its first await. One save runs at a time: edits that land while it
// runs are saved once more after it returns, and a request whose snapshot
// matches the last saved one writes nothing. `status` is idle, saving,
// saved or error.
export function useAutosave({ snapshot, save, onError = () => {} }) {
  const status = ref('idle')
  const savedAt = ref(null)
  const error = ref(null)

  let saved = null
  let running = null

  const changed = () => {
    const snap = snapshot()
    return snap != null && snap !== saved
  }

  const succeed = snap => {
    saved = snap
    savedAt.value = new Date()
    error.value = null
    status.value = 'saved'
  }

  const fail = err => {
    error.value = err
    status.value = 'error'
    onError(err)
  }

  const start = work => {
    running = work().finally(() => {
      running = null
    })
    return running
  }

  const saveOnce = async () => {
    const snap = snapshot()
    if (snap == null || snap === saved) return true
    status.value = 'saving'
    try {
      await save()
      succeed(snap)
      return true
    } catch (err) {
      fail(err)
      return false
    }
  }

  // After the running save: one more when something changed meanwhile, none
  // when it failed. Every request queued behind one save shares the next.
  const kick = () => {
    if (running) return running.then(ok => (ok ? kick() : false))
    return changed() ? start(saveOnce) : true
  }

  // Saves the record if it changed; resolves false when the save failed.
  // Deferred a microtask so a v-model update and a change listener on the
  // same event both land first.
  const request = () => Promise.resolve().then(kick)

  // Writes every pending edit; false when a write failed.
  const flush = async () => {
    const ok = await request()
    return ok && changed() ? flush() : ok
  }

  // Runs one other write of the record in the queue's turn, as a save of its
  // current state, then saves whatever changed while it ran.
  const exclusive = async task => {
    while (running) await running.catch(() => {})
    const snap = snapshot()
    const ok = await start(async () => {
      status.value = 'saving'
      try {
        await task()
        succeed(snap)
        return true
      } catch (err) {
        fail(err)
        return false
      }
    })
    if (ok && changed()) await request()
    return ok
  }

  // The record as opened: its snapshot counts as saved, the status resets.
  const reset = (snap = snapshot()) => {
    saved = snap
    status.value = 'idle'
    savedAt.value = null
    error.value = null
  }

  return { status, savedAt, error, request, flush, exclusive, reset, changed, retry: request }
}

// A route guard that writes pending edits before `leaving(to, from)` takes
// the record away. A failed write holds the navigation once, so the error
// shows; leaving again goes.
export function autosaveGuard(autosave, leaving = () => true) {
  let held = false
  return async (to, from) => {
    if (!leaving(to, from)) return true
    const ok = await autosave.flush()
    if (ok || held) {
      held = false
      return true
    }
    held = true
    return false
  }
}
