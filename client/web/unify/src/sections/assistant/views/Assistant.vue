<template>
  <div
    class="flex h-full min-h-0 flex-col bg-[var(--p-content-background)]"
    data-test-id="assistant"
  >
    <CAgentChat
      class="assistant-chat"
      :translations="translations"
      list-placement="none"
      :auto-resume="resume"
    />
  </div>
</template>

<script setup>
import { CAgentChat, makeAgentChatTranslations } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const translations = computed(() => makeAgentChatTranslations(t, 'agent.sidebar.'))

// Opened on its own, the page picks up the latest conversation; opened from
// Home with a question asked or a conversation chosen, it shows that one.
const resume = window.history.state?.resume !== false
</script>

<style scoped>
/* On a wide page the messages and the composer keep a readable column,
   centred under the header. */
.assistant-chat :deep(.overflow-y-auto),
.assistant-chat :deep(.shrink-0.pb-3) {
  padding-inline: max(1rem, calc((100% - 860px) / 2));
}
</style>
