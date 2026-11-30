import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CMessagingRoomTile from './CMessagingRoomTile.vue'
import { WithConversations } from './galleryFixture'

const tiles = (rooms: any[], size?: 'sm' | 'lg' | 'xl') =>
  h(WithConversations, () =>
    h(
      'div',
      { class: 'flex items-center gap-3' },
      rooms.map(room => h(CMessagingRoomTile, { room, size })),
    ),
  )

const ROOMS = [
  { kind: 'room', name: 'Service desk', meta: { icon: 'pi pi-headphones', color: 'teal' } },
  { kind: 'room', name: 'Launch plan', meta: {} },
  { kind: 'direct', members: [{ userID: '1' }, { userID: '2' }] },
  { kind: 'direct', members: [{ userID: '1' }, { userID: '2' }, { userID: '3' }] },
]

export default {
  name: 'CMessagingRoomTile',
  family: 'messaging',
  summary:
    "What stands for a conversation: a room's icon in its colour or its name's initials on a square, a private conversation's people round.",
  variants: [
    { name: 'Small, in a list', render: () => tiles(ROOMS) },
    { name: 'Large, over a conversation', render: () => tiles(ROOMS, 'lg') },
  ],
} satisfies GalleryEntry
