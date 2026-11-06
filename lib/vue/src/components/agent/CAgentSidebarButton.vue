<template>
  <div class="relative" v-if="agentStore.availableAgents.length > 0">
    <Button
      v-tooltip.bottom="tooltipText"
      icon="pi pi-sparkles"
      severity="secondary"
      variant="text"
      rounded
      :class="rightSidebarStore.isOpen('agent') && openTint('system:agent')"
      @click="rightSidebarStore.toggle('agent')"
    />
    <!-- A run of the person's is going, on this screen or another -->
    <span
      v-if="agentStore.anyRunning"
      class="agent-ring pointer-events-none absolute inset-0 rounded-full"
      data-testid="agent-running"
    />
    <!-- A reply arrived while the drawer was closed -->
    <span
      v-else-if="agentStore.unseenReply"
      class="pointer-events-none absolute top-1 right-1 w-2.5 h-2.5 rounded-full bg-primary border-2 border-[var(--p-content-background)]"
      data-testid="agent-unseen"
    />
  </div>
</template>

<script setup lang="ts">
import { inject, onMounted, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { openTint } from '../../utils/resourceKinds'
import { sidebarAgents } from './sidebarAgents'

const { t } = useI18n()
const tooltipText = computed(() =>
  agentStore.anyRunning ? t('agent.sidebar.workingTooltip') : t('agent.sidebar.title'),
)

const agentStore = useAgentChatStore()
const rightSidebarStore = useRightSidebarStore()
const $SystemAPI = inject<any>('$SystemAPI')
const $Auth = inject<any>('$Auth')

// Opening the drawer is seeing the reply.
watch(
  () => rightSidebarStore.isOpen('agent'),
  open => {
    if (open) agentStore.markSeen()
  },
)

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

<style scoped>
.agent-ring {
  border: 2px solid transparent;
  border-top-color: var(--p-primary-color);
  animation: agent-ring 1s linear infinite;
}
@keyframes agent-ring {
  to {
    transform: rotate(360deg);
  }
}
@media (prefers-reduced-motion: reduce) {
  .agent-ring {
    animation: none;
    border-color: var(--p-primary-color);
  }
}
</style>
