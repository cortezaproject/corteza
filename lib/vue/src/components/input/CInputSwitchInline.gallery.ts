import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputSwitchInline from './CInputSwitchInline.vue'

// A switch that keeps its own value, so it can be tried.
const Live = defineComponent({
  props: {
    label: { type: String, required: true },
    start: Boolean,
    disabled: Boolean,
  },
  setup(props) {
    const value = ref(props.start)
    return () =>
      h(CInputSwitchInline, {
        label: props.label,
        modelValue: value.value,
        disabled: props.disabled,
        'onUpdate:modelValue': (v: boolean) => (value.value = v),
      })
  },
})

export default {
  name: 'CInputSwitchInline',
  family: 'input',
  summary: 'An on/off switch with its label beside it, for a layer or filter in a toolbar or row.',
  variants: [
    { name: 'Off', render: () => h(Live, { label: 'End-user roles and end-users' }) },
    { name: 'On', render: () => h(Live, { label: 'End-user roles and end-users', start: true }) },
    {
      name: 'Long label wraps',
      render: () =>
        h('div', { class: 'max-w-48' }, [
          h(Live, { label: 'Show the archived versions of every resource as well' }),
        ]),
    },
    { name: 'Disabled', render: () => h(Live, { label: 'Read-only layer', disabled: true }) },
  ],
} satisfies GalleryEntry
