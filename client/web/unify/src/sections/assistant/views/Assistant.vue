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
import { computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'

const { t } = useI18n()

// Switched off for the instance, the page sends the person Home; the section
// gate has already refused anyone without the application.
const $Settings = inject('$Settings', null)
if ($Settings?.get('assistant.disabled', false)) {
  useRouter().replace({ name: 'home', query: { denied: 'assistant' } })
}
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
