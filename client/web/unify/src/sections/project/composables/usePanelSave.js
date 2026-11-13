import { computed, ref, unref, watch } from 'vue'
import { isStaleError } from '@planetcrust/human-vue'
import { useUnsavedGuard } from './useUnsavedGuard'

// Saving for one item open in a project pane, on Save only. `draft` is the
// edited item, `snapshot(item)` what a save compares (null while it cannot be
// saved), `write(item)` the request that stores it and resolves to the saved
// item. After a write the server's `meta` fields (id, timestamps, …) are
// copied onto the draft and `onSaved(stored)` runs before the draft counts as
// saved; `onCreated` runs once a new item has its id.
// `dirty` is a change since it was opened or last saved, and leaving with one
// asks first. `status` is idle, saving, saved or error. A write the server
// refuses as stale (someone saved the item since it was opened) is not an
// error but a `conflict` for the pane's dialog: `keepEditing` closes it,
// `overwrite` runs `write(item, { overwrite: true })`, `reload` runs the
// pane's `reload` (the stored item again) and forgets the change.
// `markSaved` says saved for a part of the item stored on its own (its people,
// a message), unless the draft holds changes still to save.
export function usePanelSave({
  draft,
  editable = true,
  snapshot,
  write,
  meta = [],
  onSaved,
  onCreated,
  onError = () => {},
  reload: reloadItem,
}) {
  const status = ref('idle')
  const savedAt = ref(null)
  const error = ref(null)
  const saved = ref(null)
  const conflict = ref(null)

  const current = () => (unref(editable) && draft.value ? snapshot(draft.value) : null)

  const dirty = computed(() => {
    const snap = current()
    return snap != null && snap !== saved.value
  })

  const succeed = () => {
    saved.value = current()
    savedAt.value = new Date()
    error.value = null
    status.value = 'saved'
  }

  const markSaved = () => {
    if (dirty.value || status.value === 'saving') return
    savedAt.value = new Date()
    error.value = null
    status.value = 'saved'
  }

  const fail = err => {
    error.value = err
    status.value = 'error'
    onError(err)
    return false
  }

  // Runs one write of the open item (`task(item)` resolves to the saved one);
  // false when it failed.
  const run = async task => {
    if (status.value === 'saving') return false
    const item = draft.value
    status.value = 'saving'
    try {
      const result = await task(item)
      if (draft.value === item) {
        for (const key of meta) item[key] = result[key]
        onSaved?.(result)
      }
      succeed()
      return result
    } catch (err) {
      if (isStaleError(err)) {
        conflict.value = {}
        status.value = 'idle'
        return false
      }
      return fail(err)
    }
  }

  const keepEditing = () => {
    conflict.value = null
  }

  // The same write without the stamp: the open item replaces theirs.
  const overwrite = async () => {
    conflict.value = null
    return !!(await run(item => write(item, { overwrite: true })))
  }

  // Their version replaces the open item; the pane's own loader does it.
  const reload = async () => {
    await reloadItem?.()
    conflict.value = null
  }

  // Writes the item when it changed; resolves false when the write failed.
  const save = async () => {
    if (!dirty.value) return true
    const item = draft.value
    const created = !item.id
    const result = await run(write)
    if (result && created && draft.value === item) onCreated?.(result)
    return !!result
  }

  // The item as opened: its snapshot counts as saved, the status resets.
  const reset = () => {
    saved.value = current()
    status.value = 'idle'
    savedAt.value = null
    error.value = null
  }

  // An item opened before the right to edit it was known counts as saved
  // once that right arrives: nothing could be changed in between.
  watch(
    () => unref(editable),
    on => {
      if (on && saved.value == null && status.value === 'idle') saved.value = current()
    },
  )

  useUnsavedGuard(dirty)

  return {
    status,
    savedAt,
    error,
    dirty,
    conflict,
    save,
    run,
    markSaved,
    reset,
    retry: save,
    keepEditing,
    overwrite,
    reload,
  }
}
