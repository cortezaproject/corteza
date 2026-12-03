import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CLinkChip from './CLinkChip.vue'

const active = { backgroundColor: '#e3f4ee', textColor: '#2f8f72' }

export default {
  name: 'CLinkChip',
  family: 'chip',
  summary:
    'Something in @Human as a reply links to it: its kind, its name and its status; a link only where the reader may open it.',
  variants: [
    {
      name: 'Full',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-2' }, [
          h(CLinkChip, {
            kind: 'compose:record',
            label: 'Northwind Freight',
            url: '#',
            status: 'Active',
            statusStyle: active,
          }),
          h(CLinkChip, { kind: 'compose:record', label: 'Sava Health' }),
          h(CLinkChip, { kind: 'system:user', label: 'Maja Novak', url: '#' }),
          h(CLinkChip, { kind: 'system:user', label: 'Person', readable: false }),
        ]),
    },
    {
      name: 'Compact, in a table cell',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-3' }, [
          h(CLinkChip, {
            kind: 'compose:record',
            label: 'Northwind Freight',
            url: '#',
            status: 'Active',
            statusStyle: active,
            compact: true,
          }),
          h(CLinkChip, { kind: 'system:user', label: 'Luka Kos', compact: true }),
          h(CLinkChip, { kind: 'compose:record', label: 'Record', readable: false, compact: true }),
        ]),
    },
  ],
} satisfies GalleryEntry
