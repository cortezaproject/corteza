import { useSaveConflict } from '@planetcrust/human-vue'
import { ref, unref } from 'vue'

// Saving a register's open item over someone else's save, for registers that
// save by hand: `save(form)` writes it with the stamp the item was loaded
// with (its updatedAt, or createdAt until the first update) and resolves true
// once stored, false when the server found it stale and the conflict dialog
// opened. `overwrite` writes the same form without the stamp, `reload` reads
// the item again and sets `reloadedAt`, for the pane to put the stored item
// in its form. Anything but a stale answer is thrown from `save` as before;
// `onError` takes overwrite's and reload's.
export function useEditConflict({ item, write, reload, onError = () => {} }) {
  const reloadedAt = ref(null)
  let form = null

  const conflict = useSaveConflict({
    stamp: () => unref(item)?.updatedAt || unref(item)?.createdAt,
    save: updatedAt => write(form, updatedAt),
    reload: async () => {
      await reload()
      reloadedAt.value = new Date()
    },
  })

  const save = async next => {
    form = next
    await conflict.run()
    return !conflict.open.value
  }

  const overwrite = async () => {
    try {
      await conflict.overwrite()
      return true
    } catch (err) {
      onError(err)
      return false
    }
  }

  return {
    open: conflict.open,
    info: conflict.conflict,
    busy: conflict.busy,
    keepEditing: conflict.keepEditing,
    save,
    overwrite,
    reload: () => conflict.reload().catch(onError),
    reloadedAt,
  }
}
