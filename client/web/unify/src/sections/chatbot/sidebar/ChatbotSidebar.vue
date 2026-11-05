<template>
  <div class="flex flex-col h-full px-2 pb-4">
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
import { CONCERN_HUES, components, resourceKind, useChatbotStore } from '@planetcrust/human-vue'
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { itemNavGroups, itemRow } from '../../../utils/itemNav'

const { CGroupedNav } = components
const { t } = useI18n()
const route = useRoute()

const kind = resourceKind('system:chatbot')
const sessionKind = resourceKind('system:chatbot-session')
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
        icon: 'pi pi-list',
        to: { name: 'chatbot' },
      },
      {
        key: 'sessions',
        label: t('navigation.sessions'),
        icon: sessionKind.icon,
        to: { name: 'chatbot.sessions' },
      },
    ],
    heading: t('navigation.chatbots'),
    hue: CONCERN_HUES.ai,
    items: chatbotStore.list.map(c =>
      itemRow({
        key: c.chatbotID,
        label: c.name || c.handle || t('chatbot.list.unnamed'),
        search: c.handle,
        icon: c.icon,
        color: c.color,
        kindIcon: kind.icon,
        labels: c.labels,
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
