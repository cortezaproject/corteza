<template>
  <div class="relative">
    <Button
      v-tooltip.bottom="t('messaging.title')"
      :icon="RESOURCE_KINDS['system:chat-room'].icon"
      :severity="chat.unread > 0 ? undefined : 'secondary'"
      variant="text"
      rounded
      :aria-label="t('messaging.title')"
      :class="rightSidebarStore.isOpen('messaging') && openTint('system:chat-room')"
      data-testid="messaging-button"
      @click="rightSidebarStore.toggle('messaging')"
    />
    <Badge
      v-if="chat.unread > 0"
      :value="chat.unread > 99 ? '99+' : chat.unread"
      class="!absolute !-top-1 !-end-1 !pointer-events-none"
      severity="danger"
      size="small"
      data-testid="messaging-unread"
    />
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { useChatStore } from '../../stores/useChatStore'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { RESOURCE_KINDS, openTint } from '../../utils/resourceKinds'

// The topbar's way into the messaging drawer, with how many messages the
// person has not read yet across their conversations.
defineOptions({ name: 'CMessagingSidebarButton' })

const { t } = useI18n()
const chat = useChatStore()
const rightSidebarStore = useRightSidebarStore()
</script>
