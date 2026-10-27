import { h } from 'vue'
import type { GalleryEntry } from './gallery'
import CEmptyState from './CEmptyState.vue'

export default {
  name: 'CEmptyState',
  family: 'components',
  summary: 'Shown in place of a list or table that has nothing in it.',
  variants: [
    {
      name: 'Message',
      render: () => h(CEmptyState, null, () => 'No policies on this version.'),
    },
  ],
} satisfies GalleryEntry
