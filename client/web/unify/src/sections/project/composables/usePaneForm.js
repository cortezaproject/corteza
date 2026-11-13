import { computed, reactive, watch } from 'vue'
import { usePanelSave } from './usePanelSave'

// A pane's form over one stored item (none while adding one), saved by
// `usePanelSave`. `item()` is the stored item, `toForm(item)` its form,
// `snapshot(form)` what a save compares, `write(form, { overwrite })` the
// request that stores it and resolves to the stored item. The form follows
// the stored item when another one opens (`key()`, a string or an ID,
// changes; by default the item's `id(item)`), after a save and after a reload.
// An item that a save stored under a new ID (a new one, or a new draft) keeps
// the form as typed unless `refillCreated`. `save` writes a new item even
// unchanged; `onCreated(item)` runs once it is stored.
export function usePaneForm({
  item,
  id = x => x?.id,
  key = () => id(item()),
  toForm,
  snapshot,
  write,
  reload,
  editable = true,
  onCreated,
  refillCreated = false,
  onError,
}) {
  const form = reactive(toForm(item()))
  const fill = () => Object.assign(form, toForm(item()))
  // The ID of the item the last save stored.
  let written = null
  const stored = async (f, opts) => {
    const result = (await write(f, opts)) || {}
    written = id(result) || null
    return result
  }

  const saving = usePanelSave({
    draft: computed(() => form),
    editable,
    snapshot,
    write: stored,
    onSaved: () => item() && fill(),
    onError,
    reload: async () => {
      await reload?.()
      fill()
      saving.reset()
    },
  })
  saving.reset()

  watch(key, () => {
    const now = id(item())
    const justWritten = written && now === written
    written = null
    if (justWritten && !refillCreated) return
    fill()
    saving.reset()
  })

  const save = async () => {
    if (item()) return saving.save()
    const result = await saving.run(stored)
    if (!result) return false
    onCreated?.(result)
    return true
  }

  return { form, saving, save, dirty: saving.dirty }
}

// The stamp a write sends so the server can refuse it when someone saved the
// item since it was opened: its last update, or its creation until then.
// None when overwriting.
export const stampOf = (item, { overwrite } = {}) =>
  overwrite ? null : item?.updatedAt || item?.createdAt || null
