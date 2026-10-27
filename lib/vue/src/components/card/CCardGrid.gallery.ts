import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CCardGrid from './CCardGrid.vue'
import CCard from './CCard.vue'

const card = (title: string, hue: string) =>
  h(CCard, { title, subtitle: 'Policy', icon: 'pi pi-file', hue })

export default {
  name: 'CCardGrid',
  family: 'card',
  summary: 'Lays cards out in as many columns as fit, each at least minWidth wide.',
  variants: [
    {
      name: 'Cards',
      render: () =>
        h(CCardGrid, { minWidth: 240 }, () => [
          card('Human oversight', 'blue'),
          card('Data retention', 'teal'),
          card('Vendor assessment', 'amber'),
        ]),
    },
    {
      name: 'Loading',
      render: () => h(CCardGrid, { minWidth: 240, loading: true, skeletons: 3 }),
    },
    {
      name: 'Empty',
      render: () => h(CCardGrid, { empty: true }, { empty: () => 'Nothing here yet.' }),
    },
  ],
} satisfies GalleryEntry
