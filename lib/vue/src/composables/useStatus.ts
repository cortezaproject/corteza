import { onBeforeUnmount, toValue, watch, type MaybeRefOrGetter } from 'vue'
import { useStatusStore, type PersonStatus } from '../stores/useStatusStore'

let seq = 0

/**
 * Asks about the people a component shows a status for while it is mounted,
 * and answers each one's status: online, away, or '' for offline or not
 * ours to know.
 *
 *   const statusOf = useStatus(() => members.value.map(m => m.userID))
 *   <CUserAvatar :userID="id" :status="statusOf(id)" />
 */
export function useStatus(ids: MaybeRefOrGetter<string[]>): (id: string) => PersonStatus | '' {
  const store = useStatusStore()
  const key = `status-${++seq}`

  watch(
    () => toValue(ids).map(String),
    list => store.register(key, list),
    { immediate: true },
  )
  onBeforeUnmount(() => store.unregister(key))

  return (id: string) => store.statusOf(id)
}
