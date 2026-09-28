import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'

// The register record open in a section, carried in the `record` query
// param so it survives a reload and can be linked to. `new` is a blank one.
export function useOpenRecord() {
  const route = useRoute()
  const router = useRouter()

  const openId = computed(() => (route.query.record ? String(route.query.record) : null))

  const withRecord = id => {
    const { record: _record, ...query } = route.query
    return id ? { ...query, record: id } : query
  }

  const open = id => router.push({ query: withRecord(id) })
  const replace = id => router.replace({ query: withRecord(id) })
  const close = () => router.push({ query: withRecord(null) })

  return { openId, open, replace, close }
}
