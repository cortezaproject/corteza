import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CStepNumber, { type StepState } from './CStepNumber.vue'

const step = (n: number | undefined, state: StepState, title: string, icon?: string) =>
  h('div', { class: 'flex items-center gap-2 text-sm font-semibold' }, [
    h(CStepNumber, { n: n ?? '', state, icon: icon ?? '' }),
    title,
  ])

export default {
  name: 'CStepNumber',
  family: 'chip',
  summary: 'The number of a step in a sequence: to do, current, done as a tick, or done with care.',
  variants: [
    {
      name: 'States',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          step(1, 'done', 'Describe the system'),
          step(2, 'care', 'Bring the data across'),
          step(3, 'current', 'Classify the risk'),
          step(4, 'todo', 'Sign off'),
        ]),
    },
    {
      name: 'With an icon',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          step(undefined, 'current', 'Welcome', 'pi pi-home'),
          step(1, 'todo', 'Connect email'),
        ]),
    },
  ],
} satisfies GalleryEntry
