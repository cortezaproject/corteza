import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CPill from './CPill.vue'

const pill = (props: Record<string, unknown>, text: string) => h(CPill, props, () => text)
const row = (...children: ReturnType<typeof h>[]) =>
  h('div', { class: 'flex flex-wrap items-center gap-2' }, children)

export default {
  name: 'CPill',
  family: 'chip',
  summary:
    'A state something is in. Rounded; tone it by meaning (positive, info, attention, negative, neutral).',
  variants: [
    {
      name: 'Meanings',
      render: () =>
        row(
          pill({ tone: 'positive' }, 'Active'),
          pill({ tone: 'info' }, 'Draft'),
          pill({ tone: 'attention' }, 'Needs review'),
          pill({ tone: 'negative' }, 'Blocked'),
          pill({ tone: 'neutral' }, 'Archived'),
        ),
    },
    {
      name: 'Hues',
      render: () =>
        row(
          pill({}, 'Neutral'),
          pill({ tone: 'green' }, 'Active'),
          pill({ tone: 'blue' }, 'Draft'),
          pill({ tone: 'amber' }, 'Needs review'),
          pill({ tone: 'rose' }, 'Blocked'),
          pill({ tone: 'plain' }, 'Plain'),
        ),
    },
    {
      name: 'Outline, with icon',
      render: () =>
        row(
          pill({ tone: 'red', variant: 'outline', icon: 'pi pi-exclamation-triangle' }, '1 issue'),
          pill({ tone: 'neutral', variant: 'outline', icon: 'pi pi-lock' }, 'Read-only'),
        ),
    },
    {
      name: 'Long label in a narrow column',
      render: () =>
        h('div', { class: 'w-48' }, [
          pill({ tone: 'info' }, 'Supporters, sponsors and donors in the UK and Kenya'),
        ]),
    },
  ],
} satisfies GalleryEntry
