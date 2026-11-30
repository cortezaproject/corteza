<template>
  <CPageHeader
    resource="system:chat-room"
    :title="$t('system.messaging.area.title')"
    :description="$t('system.messaging.area.description')"
    data-testid="admin-messaging-header"
  >
    <template #toolbar>
      <MessagingTabs />
    </template>
  </CPageHeader>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import MessagingTabs from './MessagingTabs.vue'

// The card Admin › Messaging opens with on a page that is not a list: its
// title and its tabs.
const { CPageHeader } = components
</script>
