import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CTableSkeleton from './CTableSkeleton.vue'

const header = (labels: string[]) =>
  h(
    'thead',
    h(
      'tr',
      labels.map(l => h('th', { class: 'text-start p-3 text-sm' }, l)),
    ),
  )

export default {
  name: 'CTableSkeleton',
  family: 'resource-table',
  summary: 'Placeholder rows for a loading table, one bar under each of its columns.',
  variants: [
    {
      name: 'Under a header',
      render: () =>
        h('table', { class: 'w-full' }, [
          header(['Policy', 'Category', 'Updated']),
          h('tbody', h('tr', h('td', { colspan: 3 }, h(CTableSkeleton, { delay: 0 })))),
        ]),
    },
  ],
} satisfies GalleryEntry
