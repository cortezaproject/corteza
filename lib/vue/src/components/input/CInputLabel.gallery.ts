import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputLabel from './CInputLabel.vue'

const Live = defineComponent({
  props: { disabled: Boolean },
  setup(props) {
    const labels = ref<Record<string, unknown>>({ 'human/connection-id': '7' })
    return () =>
      h('div', { class: 'flex flex-col gap-2 max-w-xl' }, [
        h(CInputLabel, {
          modelValue: labels.value,
          disabled: props.disabled,
          'onUpdate:modelValue': (v: Record<string, unknown>) => (labels.value = v),
        }),
        h('code', { class: 'text-xs' }, JSON.stringify(labels.value)),
      ])
  },
})

export default {
  name: 'CInputLabel',
  family: 'input',
  summary:
    "A resource's labels as pills, with Add label to pick or create one from the catalogue; keys outside the catalogue are kept as they are. Reads the catalogue through $SystemAPI, so it is empty here.",
  variants: [
    { name: 'Editable', render: () => h(Live) },
    { name: 'Read-only', render: () => h(Live, { disabled: true }) },
  ],
} satisfies GalleryEntry
