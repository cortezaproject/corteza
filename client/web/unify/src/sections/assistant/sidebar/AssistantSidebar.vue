<template>
  <!-- The person's conversations; a pick opens in the page's chat -->
  <div class="flex h-full min-h-0 flex-col" data-test-id="assistant-list">
    <CAgentConversations :translations="translations" />
  </div>
</template>

<script setup>
import { CAgentConversations, makeAgentChatTranslations } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const translations = computed(() => makeAgentChatTranslations(t, 'agent.sidebar.'))
</script>
