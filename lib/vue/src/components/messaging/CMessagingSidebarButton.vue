<template>
  <div class="relative">
    <Button
      v-tooltip.bottom="label"
      :icon="RESOURCE_KINDS['system:chat-room'].icon"
      :severity="chat.unread > 0 ? undefined : 'secondary'"
      variant="text"
      rounded
      :aria-label="label"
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
      aria-hidden="true"
      data-testid="messaging-unread"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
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

// The button's name, with the unread count while there is one; the badge
// repeats it for the eye.
const label = computed(() => t('messaging.button', { count: chat.unread }, chat.unread))
</script>
