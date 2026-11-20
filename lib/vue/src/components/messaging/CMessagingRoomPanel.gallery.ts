import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CMessagingRoomPanel from './CMessagingRoomPanel.vue'
import { WithConversations } from './galleryFixture'

// At the width it has beside a conversation.
const panel = (props: Record<string, unknown>) => () =>
  h(WithConversations, () =>
    h('div', { class: 'flex h-[28rem] w-[440px] flex-col border border-surface rounded-border' }, [
      h(CMessagingRoomPanel, props),
    ]),
  )

export default {
  name: 'CMessagingRoomPanel',
  family: 'messaging',
  summary:
    "A conversation's details as a panel: what it is, a row for its people, its assistant and a room's name and icon, each opening in the panel, and leaving.",
  variants: [
    {
      name: 'A room, beside its conversation',
      render: panel({ roomID: '10', title: 'Service desk' }),
    },
    {
      name: 'A private conversation, in a drawer',
      render: panel({ roomID: '11', title: 'Luka Novak', swap: true }),
    },
  ],
} satisfies GalleryEntry
