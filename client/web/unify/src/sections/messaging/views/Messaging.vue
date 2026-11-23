<template>
  <!-- The conversation across the whole page, on its own background; its
       header (the room, its people and ⓘ for its details) is the topbar's
       title. -->
  <div class="flex h-full min-h-0 flex-col ps-2" data-test-id="messaging">
    <CMessagingThread v-if="mayRead" :roomID="chat.activeRoomID" header-to="#topbar-title" />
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
// picking another one moves the address along.
watch(
  () => String(route.params.roomID || ''),
  roomID => {
    if (roomID) chat.activeRoomID = roomID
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
</script>
