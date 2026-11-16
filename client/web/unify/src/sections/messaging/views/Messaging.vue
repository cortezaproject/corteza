<template>
  <!-- The conversation across the whole page, on its own background; its
       header (the room and its people) is the topbar's title, and the way to
       its details sits among the topbar's tools. -->
  <div class="flex h-full min-h-0 flex-col px-2" data-test-id="messaging">
    <CMessagingThread
      :roomID="chat.activeRoomID"
      header-to="#topbar-title"
      tools-to="#topbar-tools"
    />
  </div>
</template>

<script setup>
import { CMessagingThread, useChatStore } from '@planetcrust/human-vue'
import { watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const chat = useChatStore()
const route = useRoute()
const router = useRouter()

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
