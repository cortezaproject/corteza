<template>
  <!-- The conversation across the whole page, on its own background; its
       header (the room, its people and ⓘ for its details) is the topbar's
       title. -->
  <div class="flex h-full min-h-0 flex-col" data-test-id="messaging">
    <CMessagingThread
      v-if="mayRead"
      :roomID="chat.activeRoomID"
      :open-at="openAt"
      header-to="#topbar-title"
      @opened-at="dropOpenAt"
    />
  </div>
</template>

<script setup>
import { CMessagingThread, useChatStore, useRBACStore } from '@planetcrust/human-vue'
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MESSAGES_READ } from '../access'

const chat = useChatStore()
const rbac = useRBACStore()
const route = useRoute()
const router = useRouter()

// Once the person's permissions are read, one who may not read messages is
// sent Home with what was refused, the way the section gate does.
const mayRead = computed(() => rbac.loaded && rbac.can('system/', MESSAGES_READ))
watch(
  () => rbac.loaded && !mayRead.value,
  denied => denied && router.replace({ name: 'home', query: { denied: 'messaging' } }),
  { immediate: true },
)

// The address names the conversation: opening /messaging/<id> shows it, and
// picking another one moves the address along. Arriving at /messaging with
// nothing shown starts on the conversation the store names, once the rooms
// have landed; a conversation closed later leaves the page empty.
let arriving = true
watch(
  () => [String(route.params.roomID || ''), chat.loaded],
  ([roomID, loaded]) => {
    if (roomID) {
      arriving = false
      chat.activeRoomID = roomID
    } else if (arriving && loaded) {
      arriving = false
      chat.openStart()
    }
  },
  { immediate: true },
)

watch(
  () => chat.activeRoomID,
  roomID => {
    if (roomID === String(route.params.roomID || '')) return
    router.replace({ name: 'messaging', params: roomID ? { roomID } : {} })
  },
  { immediate: true },
)

// /messaging/<id>?message=<id> (a mention's bell or email) opens the
// conversation at that message; once shown, the address forgets it.
const openAt = computed(() =>
  route.params.roomID && route.query.message ? String(route.query.message) : '',
)

function dropOpenAt(messageID) {
  if (String(route.query.message || '') !== messageID) return
  const query = { ...route.query }
  delete query.message
  router.replace({ name: 'messaging', params: route.params, query })
}
</script>
