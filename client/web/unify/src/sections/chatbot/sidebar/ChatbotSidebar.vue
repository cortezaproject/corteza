<template>
  <div class="flex flex-col h-full px-3 pb-4">
    <CGroupedNav
      class="flex-1"
      :groups="groups"
      :current="current"
      :search-placeholder="t('chatbot.list.searchPlaceholder')"
      :no-results-label="t('sidebar.noResults')"
    />
  </div>
</template>

<script setup>
import { components, resourceKind, useChatbotStore } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()

const sessionKind = resourceKind('system:chatbot-session')
const chatbotKind = resourceKind('system:chatbot')
const chatbotStore = useChatbotStore()

// The shell does global setup only; the section loads the list its nav renders.
onMounted(() => {
  if (!chatbotStore.list.length) {
    chatbotStore.fetchList()
  }
})

const groups = computed(() =>
  itemNavGroups({
    screens: [
      {
        key: 'all',
        label: t('navigation.all.chatbots'),
        icon: chatbotKind.icon,
        hue: chatbotKind.hue,
        to: { name: 'chatbot' },
      },
      {
        key: 'sessions',
        label: t('navigation.sessions'),
        icon: sessionKind.icon,
        hue: sessionKind.hue,
        to: { name: 'chatbot.sessions' },
      },
    ],
    heading: t('navigation.chatbots'),
    hue: chatbotKind.hue,
    items: chatbotStore.list.map(c =>
      itemRow({
        key: c.chatbotID,
        label: c.name || c.handle || t('chatbot.list.unnamed'),
        search: c.handle,
        icon: c.icon,
        color: c.color,
        to: { name: 'chatbot.edit', params: { chatbotID: c.chatbotID } },
      }),
    ),
  }),
)

const current = computed(() => {
  if (route.name === 'chatbot.sessions') return 'sessions'
  return route.params.chatbotID ? String(route.params.chatbotID) : ''
})
</script>
