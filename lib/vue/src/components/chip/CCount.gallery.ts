import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CCount from './CCount.vue'

export default {
  name: 'CCount',
  family: 'chip',
  summary: 'How many of something, beside a label, tab or nav entry.',
  variants: [
    {
      name: 'Beside a label',
      render: () =>
        h('div', { class: 'flex flex-col gap-2 text-sm' }, [
          h('span', { class: 'flex items-center gap-2' }, ['Modules', h(CCount, { value: 12 })]),
          h('span', { class: 'flex items-center gap-2' }, [
            'Open issues',
            h(CCount, { value: 3, tone: 'negative' }),
          ]),
        ]),
    },
  ],
} satisfies GalleryEntry
