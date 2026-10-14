import { computed, ref, unref, watch } from 'vue'
import { useUnsavedGuard } from './useUnsavedGuard'

// Saving for one item open in a project pane, on Save only. `draft` is the
// edited item, `snapshot(item)` what a save compares (null while it cannot be
// saved), `write(item)` the request that stores it and resolves to the saved
// item. After a write the server's `meta` fields (id, timestamps, …) are
// copied onto the draft; `onCreated` runs once a new item has its id.
// `dirty` is a change since it was opened or last saved, and leaving with one
// asks first. `status` is idle, saving, saved or error.
export function useRecordSave({
  draft,
  editable = true,
  snapshot,
  write,
  meta = [],
  onCreated,
  onError = () => {},
}) {
  const status = ref('idle')
  const savedAt = ref(null)
  const error = ref(null)
  const saved = ref(null)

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
    const record = draft.value
    status.value = 'saving'
    try {
      const result = await task(record)
      if (draft.value === record) for (const key of meta) record[key] = result[key]
      succeed()
      return result
    } catch (err) {
      return fail(err)
    }
  }

  // Writes the item when it changed; resolves false when the write failed.
  const save = async () => {
    if (!dirty.value) return true
    const record = draft.value
    const created = !record.id
    const result = await run(write)
    if (result && created && draft.value === record) onCreated?.(result)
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

  return { status, savedAt, error, dirty, save, run, reset, retry: save }
}
