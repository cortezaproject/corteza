import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// The register item open in a section's panel, carried in the `panel` query
// param so it survives a reload and can be linked to. `new` is a blank one.
export function useOpenPanel() {
  const route = useRoute()
  const router = useRouter()

  const openId = computed(() => (route.query.panel ? String(route.query.panel) : null))

  const withRecord = id => {
    const { panel: _panel, ...query } = route.query
    return id ? { ...query, panel: id } : query
  }

  const open = id => router.push({ query: withRecord(id) })
  const replace = id => router.replace({ query: withRecord(id) })
  const close = () => router.push({ query: withRecord(null) })

  return { openId, open, replace, close }
}
