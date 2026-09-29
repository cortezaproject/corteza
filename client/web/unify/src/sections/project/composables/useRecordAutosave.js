import { onBeforeUnmount, unref } from 'vue'
import { onBeforeRouteLeave, onBeforeRouteUpdate } from 'vue-router'
import { autosaveGuard, useAutosave } from './useAutosave'

// Autosave wired to a register's open record. `draft` is the edited record,
// `snapshot(record)` what a save compares (null while it cannot be saved),
// `write(record)` the request that stores it and resolves to the saved
// record. After a write the server's `meta` fields (id, timestamps, …) are
// copied onto the draft, so the next write carries the latest `updatedAt`;
// the edited fields are left as the person has them. `onCreated` runs once
// a new record has its id. Pending edits are written before the route takes
// the record away.
export function useRecordAutosave({ draft, editable, snapshot, write, meta, onCreated, onError }) {
  // Set while a leave waits on the writes; a record created meanwhile does
  // not move the route back onto itself.
  let departing = false

  const merge = (record, saved) => {
    if (draft.value !== record) return
    for (const key of meta) record[key] = saved[key]
  }

  const autosave = useAutosave({
    snapshot: () => (unref(editable) && draft.value ? snapshot(draft.value) : null),
    save: async () => {
      const record = draft.value
      const created = !record.id
      const saved = await write(record)
      merge(record, saved)
      if (created && !departing && draft.value === record) onCreated?.(saved)
    },
    onError,
  })

  // Another write of the open record (`task(record)` resolves to the saved
  // one), in the queue's turn.
  const run = task =>
    autosave.exclusive(async () => {
      const record = draft.value
      merge(record, await task(record))
    })

  const recordOf = route => String(route.query.record || '')

  const leaving = (to, from) =>
    to.path !== from.path || recordOf(to) !== String(draft.value?.id || recordOf(from))

  const flushOnLeave = autosaveGuard(autosave, (to, from) => (departing = leaving(to, from)))
  const guard = async (to, from) => {
    try {
      return await flushOnLeave(to, from)
    } finally {
      departing = false
    }
  }
  onBeforeRouteUpdate(guard)
  onBeforeRouteLeave(guard)
  onBeforeUnmount(() => autosave.request())

  return { ...autosave, commit: () => autosave.request(), run }
}
