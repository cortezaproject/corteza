import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CCard from './CCard.vue'
import CPill from '../chip/CPill.vue'

export default {
  name: 'CCard',
  family: 'card',
  summary: 'One item in a grid: icon tile, title, subtitle, body and chips.',
  variants: [
    {
      name: 'Solid tile, clickable',
      render: () =>
        h(
          CCard,
          {
            title: 'Acceptable use of AI',
            subtitle: 'Use & conduct · Rev 0.1',
            icon: 'pi pi-file',
            hue: 'blue',
            clickable: true,
            class: 'max-w-md',
          },
          {
            default: () => 'Who may use AI tools at work, and for what.',
            chips: () => h(CPill, { tone: 'green' }, () => 'Active'),
          },
        ),
    },
    {
      name: 'Soft tile with meta',
      render: () =>
        h(CCard, {
          title: 'Customer data',
          subtitle: 'Sensitive data',
          icon: 'pi pi-eye-slash',
          hue: 'teal',
          tile: 'soft',
          meta: 'Updated today',
          class: 'max-w-md',
        }),
    },
  ],
} satisfies GalleryEntry
