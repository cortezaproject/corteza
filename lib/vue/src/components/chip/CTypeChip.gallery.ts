import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CTypeChip from './CTypeChip.vue'

export default {
  name: 'CTypeChip',
  family: 'chip',
  summary: 'What kind of thing something is: a field type, a module, a resource. Square.',
  variants: [
    {
      name: 'Icon and label',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-2' }, [
          h(CTypeChip, { icon: 'pi pi-database', label: 'Module' }),
          h(CTypeChip, { icon: 'pi pi-calendar', label: 'Date & time', hue: 'blue' }),
          h(CTypeChip, { icon: 'pi pi-box', label: 'Built in' }),
        ]),
    },
    {
      name: 'Filled, for a link beside plain chips',
      render: () =>
        h('div', { class: 'flex flex-wrap items-center gap-2' }, [
          h(CTypeChip, { icon: 'pi pi-align-left', label: 'Name' }),
          h(CTypeChip, { icon: 'pi pi-link', label: 'Account' }),
          h(CTypeChip, { icon: 'pi pi-link', label: 'Account', hue: 'blue', filled: true }),
        ]),
    },
  ],
} satisfies GalleryEntry
