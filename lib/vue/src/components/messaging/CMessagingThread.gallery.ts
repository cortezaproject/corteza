import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CMessagingThread from './CMessagingThread.vue'
import { WithConversations } from './galleryFixture'

const frame = (active: boolean, roomID: string) =>
  h('div', { class: 'flex h-96 w-[440px] flex-col border border-surface' }, [
    h(WithConversations, { active }, () => h(CMessagingThread, { roomID, showListToggle: true })),
  ])

export default {
  name: 'CMessagingThread',
  family: 'messaging',
  summary:
    'One conversation: its header, its messages as flat rows under day lines, and the box to write in.',
  variants: [
    { name: 'A room with messages', render: () => frame(true, '10') },
    { name: 'Nothing picked', render: () => frame(false, '') },
  ],
} satisfies GalleryEntry
