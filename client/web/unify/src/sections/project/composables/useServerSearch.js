import { onScopeDispose, ref, watch } from 'vue'

// How long typing has to pause before the search goes to the server.
export const SEARCH_PAUSE = 300

// A search box whose text the server searches: `query` is the box,
// `searched` the trimmed text once typing has paused, and `params()` the
// request's `query` parameter for it (none while blank).
export function useServerSearch(pause = SEARCH_PAUSE) {
  const query = ref('')
  const searched = ref('')
  let timer = null

  watch(query, text => {
    clearTimeout(timer)
    timer = setTimeout(() => (searched.value = text.trim()), pause)
  })
  onScopeDispose(() => clearTimeout(timer))

  const params = () => (searched.value ? { query: searched.value } : {})
  return { query, searched, params }
}
