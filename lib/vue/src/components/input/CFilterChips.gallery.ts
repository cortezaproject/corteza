import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CFilterChips from './CFilterChips.vue'

// Pill filters that keep their own value, so they can be tried.
const Live = defineComponent({
  props: {
    options: { type: Array, required: true },
    start: { type: [String, Array], default: '' },
    multiple: Boolean,
  },
  setup(props) {
    const value = ref(props.start as string | string[])
    return () =>
      h(CFilterChips, {
        options: props.options as never,
        modelValue: value.value,
        multiple: props.multiple,
        'onUpdate:modelValue': (v: string | string[]) => (value.value = v),
      })
  },
})

const CHAPTERS = [
  { key: '', label: 'All' },
  { key: 'dignity', label: 'Dignity', count: 4 },
  { key: 'freedoms', label: 'Freedoms', count: 12 },
  { key: 'equality', label: 'Equality', count: 7 },
  { key: 'justice', label: 'Justice and fair trial', count: 3 },
]

const STATES = [
  { key: 'open', label: 'Open', dot: 'bg-blue-500' },
  { key: 'review', label: 'In review', dot: 'bg-amber-500' },
  { key: 'closed', label: 'Closed', dot: 'bg-green-500', icon: 'pi pi-check' },
]

export default {
  name: 'CFilterChips',
  family: 'input',
  summary:
    'Pill filters over a set of options, the chosen ones filled: one key with an "all" pill, or any number of keys.',
  variants: [
    {
      name: 'One at a time, with counts',
      render: () => h(Live, { options: CHAPTERS, start: 'freedoms' }),
    },
    {
      name: 'Any number, with dots and icons',
      render: () => h(Live, { options: STATES, start: ['open', 'review'], multiple: true }),
    },
  ],
} satisfies GalleryEntry
