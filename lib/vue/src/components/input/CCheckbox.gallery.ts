import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CCheckbox from './CCheckbox.vue'

// A checkbox that keeps its own value, so it can be ticked.
const Live = defineComponent({
  props: { label: String, hint: String, start: Boolean, disabled: Boolean },
  setup(props) {
    const on = ref(props.start)
    return () =>
      h(CCheckbox, {
        label: props.label,
        hint: props.hint,
        disabled: props.disabled,
        modelValue: on.value,
        'onUpdate:modelValue': (v: unknown) => (on.value = Boolean(v)),
      })
  },
})

export default {
  name: 'CCheckbox',
  family: 'input',
  summary:
    'One option to tick, label at body size. A setting that changes behaviour on its own is a toggle card; several options of one thing are CInputChoices.',
  variants: [
    {
      name: 'Plain, with hint, disabled',
      render: () =>
        h('div', { class: 'flex flex-col gap-3' }, [
          h(Live, { label: 'Allow client access to the user profile', start: true }),
          h(Live, {
            label: 'Sanitize input',
            hint: 'Strips scripts and event handlers from the value.',
          }),
          h(Live, { label: 'Use OIDC', disabled: true }),
        ]),
    },
  ],
} satisfies GalleryEntry
