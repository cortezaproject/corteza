import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CSavedAt from './CSavedAt.vue'

export default {
  name: 'CSavedAt',
  family: 'editor',
  summary:
    'The time a screen last saved, beside its Save; hidden while there is something unsaved.',
  variants: [
    {
      name: 'Saved',
      render: () => h(CSavedAt, { at: new Date(2026, 11, 4, 14, 32) }),
    },
  ],
} satisfies GalleryEntry
