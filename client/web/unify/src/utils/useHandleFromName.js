import { watch } from 'vue'
import { handleFrom } from '@planetcrust/human-js'

const read = (item, path) =>
  path.split('.').reduce((o, key) => (o == null ? undefined : o[key]), item)

function write(item, path, value) {
  const keys = path.split('.')
  const last = keys.pop()
  const holder = keys.reduce((o, key) => (o[key] ??= {}), item)
  holder[last] = value
}

// On a create form, fills the handle from the name as the name is typed:
// "Travel requests" gives `travel_requests`. It stops for good once the handle
// holds anything it did not put there — typed by hand, or there from the
// start, as on a copy — and never runs while `creating` is false. `name` and
// `handle` are paths into the item ('meta.name').
export function useHandleFromName(item, { name = 'name', handle = 'handle', creating }) {
  let filled = ''

  watch(
    () => read(item(), name),
    typed => {
      const it = item()
      if (!it || !creating()) return
      if ((read(it, handle) || '') !== filled) return

      filled = handleFrom(typed)
      write(it, handle, filled)
    },
  )
}
