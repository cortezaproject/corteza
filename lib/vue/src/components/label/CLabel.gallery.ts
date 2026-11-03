import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CLabel from './CLabel.vue'

const row = (...children: ReturnType<typeof h>[]) =>
  h('div', { class: 'flex flex-wrap items-center gap-2' }, children)

export default {
  name: 'CLabel',
  family: 'label',
  summary:
    'A label a resource carries: a rounded pill tinted in the label hue, with its icon and name.',
  variants: [
    {
      name: 'Hues and icons',
      render: () =>
        row(
          h(CLabel, { name: 'High priority', color: 'red', icon: 'pi pi-flag' }),
          h(CLabel, { name: 'Customer-facing', color: 'blue', icon: 'pi pi-users' }),
          h(CLabel, { name: 'GDPR', color: 'violet', icon: 'pi pi-shield' }),
          h(CLabel, { name: 'Experimental', color: 'amber', icon: 'pi pi-bolt' }),
          h(CLabel, { name: 'Finance', color: 'green', icon: 'pi pi-wallet' }),
          h(CLabel, { name: 'tier' }),
        ),
    },
    {
      name: 'Small, removable',
      render: () =>
        row(
          h(CLabel, { name: 'Onboarding', color: 'teal', icon: 'pi pi-sparkles', small: true }),
          h(CLabel, { name: 'GDPR', color: 'violet', icon: 'pi pi-shield', removable: true }),
        ),
    },
  ],
} satisfies GalleryEntry
