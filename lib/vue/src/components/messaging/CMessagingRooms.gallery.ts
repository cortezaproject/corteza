import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CMessagingRooms from './CMessagingRooms.vue'
import { WithConversations } from './galleryFixture'

export default {
  name: 'CMessagingRooms',
  family: 'messaging',
  summary:
    "The person's rooms and private conversations, newest first, with the last message and the unread count of each (the messaging drawer's list, the Messaging sidebar).",
  variants: [
    {
      name: 'A room and a private conversation',
      render: () =>
        h('div', { class: 'h-80 w-72 border border-surface' }, [
          h(WithConversations, () => h(CMessagingRooms)),
        ]),
    },
    {
      name: 'Folding away',
      render: () =>
        h('div', { class: 'h-80 w-72 border border-surface' }, [
          h(WithConversations, () => h(CMessagingRooms, { collapseIcon: 'pi pi-chevron-right' })),
        ]),
    },
  ],
} satisfies GalleryEntry
