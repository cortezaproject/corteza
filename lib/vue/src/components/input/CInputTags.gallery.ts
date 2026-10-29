import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputTags from './CInputTags.vue'

// A tag field that keeps its own value, so it can be tried.
const Live = defineComponent({
  props: {
    start: { type: Array, default: () => [] },
    placeholder: { type: String, default: '' },
    disabled: Boolean,
  },
  setup(props) {
    const value = ref([...(props.start as string[])])
    return () =>
      h('div', { class: 'max-w-md' }, [
        h(CInputTags, {
          modelValue: value.value,
          placeholder: props.placeholder,
          disabled: props.disabled,
          'onUpdate:modelValue': (v: string[]) => (value.value = v),
        }),
      ])
  },
})

const CONTROLS = ['Encrypted at rest', 'Access limited to support roles']

export default {
  name: 'CInputTags',
  family: 'input',
  summary:
    'Short free-text values as removable chips in an input field; Enter, comma or leaving the field adds what was typed, once.',
  variants: [
    {
      name: 'With values',
      render: () => h(Live, { start: CONTROLS, placeholder: 'Add a control' }),
    },
    { name: 'Empty', render: () => h(Live, { placeholder: 'Add a country' }) },
    { name: 'Disabled', render: () => h(Live, { start: CONTROLS, disabled: true }) },
  ],
} satisfies GalleryEntry
