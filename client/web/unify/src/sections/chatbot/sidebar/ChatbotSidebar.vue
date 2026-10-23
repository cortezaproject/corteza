<template>
  <div class="flex flex-col h-full">
    <CSidebarSearchNav
      class="flex-1 min-h-0"
      :items="navItems"
      id-key="_id"
      parent-key="_parentId"
      label-key="_label"
      icon-key="_icon"
      hue-key="_hue"
      divider-key="_divider"
      route-key="_route"
      match-type="exact"
      :placeholder="t('chatbot.list.searchPlaceholder')"
      :no-results-label="t('sidebar.noResults')"
      expand-all
    />
  </div>
</template>

<script setup>
import { resourceKind, useChatbotStore } from '@planetcrust/human-vue'
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'

const { CSidebarSearchNav } = components
const { t } = useI18n()

const kind = resourceKind('system:chatbot')
const sessionKind = resourceKind('system:chatbot-session')

const $SystemAPI = inject('$SystemAPI')
const chatbotStore = useChatbotStore()

// The shell does global setup only; the section loads the list its nav renders.
onMounted(() => {
  if (!chatbotStore.list.length) {
    chatbotStore.fetchList()
  }
})

const navItems = computed(() => [
  {
    _id: 'chatbots',
    _parentId: '0',
    _label: t('navigation.chatbots'),
    _icon: kind.icon,
    _hue: kind.hue,
    _route: { name: 'chatbot' },
  },
  {
    _id: 'sessions',
    _parentId: '0',
    _label: t('navigation.sessions'),
    _icon: sessionKind.icon,
    _hue: sessionKind.hue,
    _route: { name: 'chatbot.sessions' },
  },
  ...[...chatbotStore.list]
    .sort((a, b) => {
      const labelA = a.name || a.handle || ''
      const labelB = b.name || b.handle || ''
      return labelA.localeCompare(labelB)
    })
    .map(c => ({
      _id: c.chatbotID,
      _parentId: 'chatbots',
      _icon: kind.icon,
      _hue: kind.hue,
      _label: c.name || c.handle || t('chatbot.list.unnamed') || c.chatbotID,
      _search: c.handle || '',
      _route: { name: 'chatbot.edit', params: { chatbotID: c.chatbotID } },
    })),
])
</script>
