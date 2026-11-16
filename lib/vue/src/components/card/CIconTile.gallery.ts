import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CIconTile from './CIconTile.vue'

export default {
  name: 'CIconTile',
  family: 'card',
  summary: 'The icon tile that names a thing in its hue, beside a heading, row or menu entry.',
  variants: [
    {
      name: 'Solid and soft, two sizes',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-3' }, [
          h(CIconTile, { icon: 'pi pi-database', hue: 'indigo' }),
          h(CIconTile, { icon: 'pi pi-bolt', hue: 'orange', tile: 'soft' }),
          h(CIconTile, { icon: 'pi pi-users', hue: 'green', size: 'sm' }),
          h(CIconTile, { icon: 'pi pi-link', hue: 'blue', tile: 'soft', size: 'sm' }),
        ]),
    },
    {
      name: 'Bare, for a thing that picked no colour',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-3' }, [
          h(CIconTile, { icon: 'pi pi-database', tile: 'bare' }),
          h(CIconTile, { icon: 'pi pi-users', tile: 'bare', size: 'sm' }),
        ]),
    },
  ],
} satisfies GalleryEntry
