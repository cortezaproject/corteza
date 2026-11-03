import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CLabelList from './CLabelList.vue'

export default {
  name: 'CLabelList',
  family: 'label',
  summary:
    'The catalogue labels a resource carries, as small pills; keys the catalogue does not hold are not shown. Reads the catalogue through $SystemAPI, so it is empty here.',
  variants: [
    {
      name: 'A row name with its labels',
      render: () =>
        h('span', { class: 'flex flex-wrap items-center gap-2' }, [
          'Candidate screener',
          h(CLabelList, { labels: { gdpr: '', 'human/connection-id': '7' } }),
        ]),
    },
  ],
} satisfies GalleryEntry
