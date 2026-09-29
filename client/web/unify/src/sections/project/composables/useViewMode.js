import { ref, unref, watch } from 'vue'

// How a register is shown, cards or a list, remembered per register in this
// browser. Storage that is missing, blocked or holding junk reads as cards.
export const VIEW_MODES = ['cards', 'list']

const STORAGE_KEY = 'project.console.views'

const browserStorage = () => {
  try {
    return window.localStorage
  } catch {
    return null
  }
}

const readAll = storage => {
  try {
    const all = JSON.parse(storage?.getItem(STORAGE_KEY) || '{}')
    return all && typeof all === 'object' ? all : {}
  } catch {
    return {}
  }
}

export const readViewMode = (key, storage = browserStorage()) => {
  const mode = readAll(storage)[key]
  return VIEW_MODES.includes(mode) ? mode : VIEW_MODES[0]
}

export const writeViewMode = (key, mode, storage = browserStorage()) => {
  try {
    storage?.setItem(STORAGE_KEY, JSON.stringify({ ...readAll(storage), [key]: mode }))
  } catch {
    // Not remembered; the choice still holds for this visit.
  }
}

// The view of the register named by `key` (a ref or a string), and a setter
// that remembers it.
export function useViewMode(key, storage = browserStorage()) {
  const mode = ref(readViewMode(unref(key), storage))

  watch(
    () => unref(key),
    k => {
      mode.value = readViewMode(k, storage)
    },
  )

  const setMode = value => {
    if (!VIEW_MODES.includes(value)) return
    mode.value = value
    writeViewMode(unref(key), value, storage)
  }

  return { mode, setMode }
}
