import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CSegmented from './CSegmented.vue'

// A segmented switch that keeps its own value, so it can be tried.
const Live = defineComponent({
  props: {
    options: { type: Array, required: true },
    start: { type: [String, Number, Boolean], default: '' },
    fluid: Boolean,
    disabled: Boolean,
  },
  setup(props) {
    const value = ref<unknown>(props.start)
    return () =>
      h(CSegmented, {
        options: props.options as Record<string, unknown>[],
        modelValue: value.value,
        fluid: props.fluid,
        disabled: props.disabled,
        'onUpdate:modelValue': (v: unknown) => (value.value = v),
      })
  },
})

const VIEWS = [
  { label: 'Cards', value: 'cards', icon: 'pi pi-th-large' },
  { label: 'List', value: 'list', icon: 'pi pi-list' },
]

const SCOPES = [
  { label: 'All', value: '', count: 24 },
  { label: 'Waiting on me', value: 'mine', count: 3 },
  { label: 'Decided', value: 'decided', count: 21 },
]

const MATCHING = [
  { label: 'Every request that matches the rule', value: 'all' },
  { label: 'Only requests from people outside the organisation', value: 'external' },
  { label: 'None, kept as a draft', value: 'none', disabled: true },
]

export default {
  name: 'CSegmented',
  family: 'input',
  summary:
    'A segmented switch: one value out of a short row of options, such as a view or a scope, the chosen one a raised tab.',
  variants: [
    { name: 'View switch with icons', render: () => h(Live, { options: VIEWS, start: 'cards' }) },
    { name: 'With counts', render: () => h(Live, { options: SCOPES, start: 'mine' }) },
    {
      name: 'Fluid, long labels wrap',
      render: () =>
        h('div', { class: 'max-w-md' }, [
          h(Live, { options: MATCHING, start: 'all', fluid: true }),
        ]),
    },
    {
      name: 'Disabled',
      render: () => h(Live, { options: VIEWS, start: 'list', disabled: true }),
    },
  ],
} satisfies GalleryEntry
