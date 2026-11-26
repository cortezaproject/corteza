import { ref } from 'vue'
import { readUsers } from '../readByIDs'

// Resolves actor IDs to user names on demand. The admin app has no user
// store, so unknown IDs are read together and kept for the page's lifetime.
export function useActors($SystemAPI) {
  const cache = ref(new Map())

  async function resolve(ids) {
    const missing = [...new Set(ids.filter(id => id && id !== '0' && !cache.value.has(id)))]
    if (!missing.length) return

    const users = await readUsers($SystemAPI, missing)
    const next = new Map(cache.value)
    missing.forEach(id => next.set(id, null))
    users.forEach(u => next.set(String(u.userID), u))
    cache.value = next
  }

  function label(id) {
    if (!id || id === '0') return ''
    const u = cache.value.get(id)
    return u ? u.name || u.handle || u.email || id : id
  }

  return { resolve, label }
}
