import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CUserAvatar from './CUserAvatar.vue'

const ada = { userID: '1', name: 'Ada Lovelace', email: 'ada@example.com' }

export default {
  name: 'CUserAvatar',
  family: 'avatar',
  summary: 'A person: initials or picture, optionally with their name.',
  variants: [
    {
      name: 'Sizes and name',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-4' }, [
          h(CUserAvatar, { user: ada }),
          h(CUserAvatar, { user: ada, size: 'lg' }),
          h(CUserAvatar, { user: ada, withName: true }),
        ]),
    },
  ],
} satisfies GalleryEntry
