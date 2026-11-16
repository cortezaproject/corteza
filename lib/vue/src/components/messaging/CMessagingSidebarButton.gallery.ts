import { defineComponent, h } from 'vue'
import type { GalleryEntry } from '../gallery'
import { useChatStore } from '../../stores/useChatStore'
import CMessagingSidebarButton from './CMessagingSidebarButton.vue'
import { WithConversations } from './galleryFixture'

const NothingUnread = defineComponent(() => {
  useChatStore().rooms = []
  return () => h(CMessagingSidebarButton)
})

export default {
  name: 'CMessagingSidebarButton',
  family: 'messaging',
  summary:
    "The topbar's way into the messaging drawer, badged with how many messages the person has not read.",
  variants: [
    {
      name: 'Unread messages',
      render: () => h(WithConversations, () => h(CMessagingSidebarButton)),
    },
    { name: 'Nothing unread', render: () => h(NothingUnread) },
  ],
} satisfies GalleryEntry
