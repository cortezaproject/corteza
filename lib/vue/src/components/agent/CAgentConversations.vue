<template>
  <CConversationList
    :items="rows"
    :labels="labels"
    :loading="historyLoading"
    :agents="agentChoices"
    collapse-icon=""
    single-line
    @select="pick"
    @new="startNew"
    @delete="remove"
  />
</template>

<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import CConversationList from './CConversationList.vue'
import { useConversationList } from './conversationList'
import type { AgentChatTranslations } from './translations'

// The person's conversations with the drawer's agents, for a host that shows
// the list beside a chat of its own (`CAgentChat` with listPlacement 'none').
// Picking, starting or deleting one goes through the shared store, so that
// chat follows.
const props = defineProps<{ translations: AgentChatTranslations }>()

const agentStore = useAgentChatStore()
const {
  agentIDs,
  historyLoading,
  loadAllHistory,
  agentChoices,
  labels,
  items,
  pick,
  startNew,
  remove,
} = useConversationList({
  agents: () => agentStore.availableAgents,
  translations: () => props.translations,
})

// Each row is the conversation alone; the open one's agent is in the chat's
// header.
const rows = computed(() => items.value.map(({ agentLabel: _agent, ...row }) => row))

onMounted(() => {
  if (agentIDs.value.length) loadAllHistory()
})
watch(
  () => agentIDs.value.join(),
  ids => {
    if (ids) loadAllHistory()
  },
)
</script>
