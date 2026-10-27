import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CStepNumber from './CStepNumber.vue'

const step = (n: number, state: string, title: string) =>
  h('div', { class: 'flex items-center gap-2 text-sm font-semibold' }, [
    h(CStepNumber, { n, state }),
    title,
  ])

export default {
  name: 'CStepNumber',
  family: 'chip',
  summary: 'The number of a step in a sequence: to do, current, or done as a tick.',
  variants: [
    {
      name: 'States',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          step(1, 'done', 'Describe the system'),
          step(2, 'current', 'Classify the risk'),
          step(3, 'todo', 'Sign off'),
        ]),
    },
  ],
} satisfies GalleryEntry
