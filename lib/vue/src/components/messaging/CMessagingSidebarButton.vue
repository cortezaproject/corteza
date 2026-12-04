<template>
  <div class="relative">
    <Button
      v-tooltip.bottom="t('messaging.title')"
      :icon="RESOURCE_KINDS['system:chat-room'].icon"
      :severity="chat.unreadRooms > 0 ? undefined : 'secondary'"
      variant="text"
      rounded
      :aria-label="label"
      :class="rightSidebarStore.isOpen('messaging') && openTint('system:chat-room')"
      data-testid="messaging-button"
      @click="rightSidebarStore.toggle('messaging')"
    />
    <Badge
      v-if="chat.unreadRooms > 0"
      :value="chat.unreadRooms > 9 ? '9+' : chat.unreadRooms"
      class="!absolute !-top-1 !-end-1 !pointer-events-none"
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

// The topbar's way into the messaging drawer, with how many of the person's
// conversations hold messages they have not read yet.
defineOptions({ name: 'CMessagingSidebarButton' })

const { t } = useI18n()
const chat = useChatStore()
const rightSidebarStore = useRightSidebarStore()

// The button's spoken name, with how many conversations hold unread messages
// while some do; the badge shows it to the eye, the tooltip only names it.
const label = computed(() => t('messaging.button', { count: chat.unreadRooms }, chat.unreadRooms))
</script>
