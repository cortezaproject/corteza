import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CEntityTag from './CEntityTag.vue'

export default {
  name: 'CEntityTag',
  family: 'card',
  summary: 'A thing referred to inline: its icon tile in its hue, its name and an optional detail.',
  variants: [
    {
      name: 'With and without a detail',
      render: () =>
        h('div', { class: 'flex flex-col items-start gap-3' }, [
          h(CEntityTag, { icon: 'pi pi-comments', hue: 'teal', name: 'Support Desk' }),
          h(CEntityTag, {
            icon: 'pi pi-briefcase',
            hue: 'indigo',
            name: 'Talent Screening Assistant',
            detail: 'v2',
          }),
        ]),
    },
  ],
} satisfies GalleryEntry
