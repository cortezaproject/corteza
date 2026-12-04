<template>
  <div class="relative" v-if="agentStore.availableAgents.length > 0">
    <Button
      v-tooltip.bottom="tooltipText"
      :aria-label="label"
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
    <!-- How many conversations hold a reply not yet looked at -->
    <Badge
      v-if="agentStore.unseenCount > 0"
      :value="agentStore.unseenCount > 9 ? '9+' : agentStore.unseenCount"
      class="!absolute !-top-1 !-end-1 !pointer-events-none"
      size="small"
      aria-hidden="true"
      data-testid="agent-unseen"
    />
  </div>
</template>

<script setup lang="ts">
import { inject, onMounted, computed } from 'vue'
import Badge from 'primevue/badge'
import { useI18n } from 'vue-i18n'
import { useAgentChatStore } from '../../stores/useAgentChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { openTint } from '../../utils/resourceKinds'
import { loadSidebarAgents } from './sidebarAgents'

const { t } = useI18n()
// The tooltip names the button, or says a run is going; the spoken name
// carries the count of unseen replies, which the badge shows to the eye.
const tooltipText = computed(() =>
  agentStore.anyRunning ? t('agent.sidebar.workingTooltip') : t('agent.sidebar.title'),
)
const label = computed(() =>
  t('agent.sidebar.button', { count: agentStore.unseenCount }, agentStore.unseenCount),
)

const agentStore = useAgentChatStore()
const rightSidebarStore = useRightSidebarStore()
const $SystemAPI = inject<any>('$SystemAPI')
const $Auth = inject<any>('$Auth')

onMounted(async () => {
  if (agentStore.availableAgents.length > 0) return // Already loaded

  try {
    agentStore.setAvailableAgents(await loadSidebarAgents($SystemAPI, $Auth.user))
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
