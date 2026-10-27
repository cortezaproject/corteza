import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CEntityLabel from './CEntityLabel.vue'

export default {
  name: 'CEntityLabel',
  family: 'card',
  summary: 'How a thing is named: an icon tile in its hue, a title and an optional caption.',
  variants: [
    {
      name: 'Solid and soft',
      render: () =>
        h('div', { class: 'flex flex-col gap-4' }, [
          h(CEntityLabel, {
            icon: 'pi pi-database',
            hue: 'blue',
            title: 'Cases',
            subtitle: 'Module · 1,204 records',
          }),
          h(CEntityLabel, {
            icon: 'pi pi-eye-slash',
            hue: 'teal',
            tile: 'soft',
            title: 'Customer data',
            subtitle: 'Sensitive data',
          }),
        ]),
    },
    {
      name: 'Small, in a row',
      render: () =>
        h('div', { class: 'flex flex-col gap-3' }, [
          h(CEntityLabel, {
            size: 'sm',
            icon: 'pi pi-sparkles',
            hue: 'violet',
            title: 'Triage agent',
          }),
          h(CEntityLabel, {
            size: 'sm',
            icon: 'pi pi-bolt',
            hue: 'orange',
            title: 'Escalate overdue cases',
            subtitle: 'Runs every hour',
          }),
        ]),
    },
  ],
} satisfies GalleryEntry
