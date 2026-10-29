import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputToggleCard from './CInputToggleCard.vue'

// A toggle card that keeps its own value, so the switch can be tried.
const Live = defineComponent({
  props: { label: String, description: String, start: Boolean },
  setup(props) {
    const on = ref(props.start)
    return () =>
      h(CInputToggleCard, {
        label: props.label,
        description: props.description,
        modelValue: on.value,
        'onUpdate:modelValue': (v: boolean) => (on.value = v),
      })
  },
})

export default {
  name: 'CInputToggleCard',
  family: 'input',
  summary:
    'A setting that changes behaviour: a card with its description, or one row the height of an input without one.',
  variants: [
    {
      name: 'Row and card beside a field',
      render: () =>
        h('div', { class: 'grid grid-cols-1 md:grid-cols-2 gap-4' }, [
          h(Live, { label: 'Signup enabled', start: true }),
          h(Live, { label: 'Password reset enabled' }),
          h(Live, { label: 'Profile avatar enabled', start: true }),
          h(Live, {
            label: 'Split-credentials check',
            description: 'Ask for the email first and the password on a second screen.',
          }),
        ]),
    },
    {
      name: 'On and off',
      render: () =>
        h('div', { class: 'grid grid-cols-1 md:grid-cols-2 gap-4' }, [
          h(Live, {
            label: 'Enabled',
            description: 'When off, the client cannot sign anyone in.',
            start: true,
          }),
          h(Live, { label: 'Trusted', description: 'Users skip the authorization step.' }),
        ]),
    },
    {
      name: 'Disabled, with warning',
      render: () =>
        h(CInputToggleCard, {
          label: 'Split credentials',
          description: 'Ask for the email first and the password on a second screen.',
          warning: 'Needs an external identity provider.',
          disabled: true,
        }),
    },
  ],
} satisfies GalleryEntry
