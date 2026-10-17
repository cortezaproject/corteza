<template>
  <div class="relative" v-if="agentStore.availableAgents.length > 0">
    <Button
      v-tooltip.bottom="tooltipText"
      icon="pi pi-sparkles"
      severity="secondary"
      variant="text"
      rounded
      @click="rightSidebarStore.toggle('agent')"
    />
  </div>
</template>

<script setup lang="ts">
import { inject, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { sidebarAgents } from './sidebarAgents'

const { t } = useI18n()
const tooltipText = computed(() => t('agent.sidebar.title'))

const agentStore = useAgentChatStore()
const rightSidebarStore = useRightSidebarStore()
const $SystemAPI = inject<any>('$SystemAPI')
const $Auth = inject<any>('$Auth')

onMounted(async () => {
  if (agentStore.availableAgents.length > 0) return // Already loaded

  try {
    const res = await $SystemAPI.agentList({ limit: 0 })
    const allAgents = res.set || []
    agentStore.setAvailableAgents(sidebarAgents(allAgents, $Auth.user?.roles || []))
  } catch {
    // silent
  }
})
</script>
