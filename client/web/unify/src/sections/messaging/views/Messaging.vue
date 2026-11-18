<template>
  <!-- The conversation across the whole page, on its own background; its
       header (the room and its people) is the topbar's title, and the way to
       its details sits among the topbar's tools, or in that header while the
       topbar leaves its tools out. -->
  <div class="flex h-full min-h-0 flex-col px-2" data-test-id="messaging">
    <CMessagingThread :roomID="chat.activeRoomID" header-to="#topbar-title" :tools-to="toolsTo" />
  </div>
</template>

<script setup>
import { CMessagingThread, topbarToolsShown, useChatStore } from '@planetcrust/human-vue'
import { computed, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'

const chat = useChatStore()
const route = useRoute()
const router = useRouter()

const toolsTo = computed(() => (topbarToolsShown.value ? '#topbar-tools' : ''))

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
