import { computed } from 'vue'
import { useRBACStore } from '../../composables/useRBAC'

// What the person may start in Messaging: a room, a private conversation, or
// either. Until their permissions are read, both are offered; the server
// refuses what they may not.
export function useMessagingStarts() {
  const rbac = useRBACStore()
  const may = (operation: string) => computed(() => !rbac.loaded || rbac.can('system/', operation))
  const room = may('chat-room.create')
  const direct = may('chat-direct.create')
  return { room, direct, any: computed(() => room.value || direct.value) }
}
