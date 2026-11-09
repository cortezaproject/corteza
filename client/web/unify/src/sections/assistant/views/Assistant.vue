<template>
  <!-- The chat on the page's own background, in a readable column; its
       header (the conversation and its agent) is the topbar's title. -->
  <div class="assistant-page flex h-full min-h-0 flex-col px-4" data-test-id="assistant">
    <div class="mx-auto flex min-h-0 w-full max-w-[860px] flex-1 flex-col">
      <CAgentChat
        :translations="translations"
        list-placement="none"
        header-to="#topbar-title"
        :auto-resume="resume"
      />
    </div>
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
/* Replies stand out from the page in the surface colour, as cards do. */
.assistant-page :deep(.chat-reply) {
  background-color: var(--p-content-background);
}
</style>
