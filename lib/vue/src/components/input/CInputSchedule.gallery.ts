import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputSchedule from './CInputSchedule.vue'

// A schedule input that keeps its own value and shows the cron it stores.
const Live = defineComponent({
  props: { start: { type: String, default: '' }, disabled: Boolean },
  setup(props) {
    const value = ref(props.start)
    return () =>
      h('div', { class: 'flex flex-col gap-2 max-w-xl' }, [
        h(CInputSchedule, {
          modelValue: value.value,
          disabled: props.disabled,
          'onUpdate:modelValue': (v: string) => (value.value = v),
        }),
        h('code', { class: 'text-xs' }, JSON.stringify(value.value)),
      ])
  },
})

export default {
  name: 'CInputSchedule',
  family: 'input',
  summary:
    'A repeating schedule built from a repeat, days and a time, read back in words; stores a five-field cron expression.',
  variants: [
    { name: 'Weekdays at a time', render: () => h(Live, { start: '30 7 * * 1-5' }) },
    { name: 'Every few minutes', render: () => h(Live, { start: '*/15 * * * *' }) },
    { name: 'Monthly', render: () => h(Live, { start: '0 6 1 * *' }) },
    {
      name: 'An expression the builder cannot show',
      render: () => h(Live, { start: '0 0 1 1 *' }),
    },
    { name: 'Disabled', render: () => h(Live, { start: '0 6 * * *', disabled: true }) },
  ],
} satisfies GalleryEntry
