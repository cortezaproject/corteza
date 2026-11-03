import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputDuration from './CInputDuration.vue'

// A duration input that keeps its own value and shows what it stores.
const Live = defineComponent({
  props: {
    start: { type: String, default: '' },
    presets: { type: Array, default: () => [] },
    emptyLabel: { type: String, default: undefined },
    disabled: Boolean,
  },
  setup(props) {
    const value = ref(props.start)
    return () =>
      h('div', { class: 'flex flex-col gap-2' }, [
        h(CInputDuration, {
          modelValue: value.value,
          presets: props.presets as string[],
          emptyLabel: props.emptyLabel,
          disabled: props.disabled,
          'onUpdate:modelValue': (v: string) => (value.value = v),
        }),
        h('code', { class: 'text-xs' }, JSON.stringify(value.value)),
      ])
  },
})

const TIMEOUTS = ['30s', '1m', '2m', '5m', '15m']

export default {
  name: 'CInputDuration',
  family: 'input',
  summary:
    'A length of time picked from the field’s common values, or typed as an amount and a unit; stores a Go duration.',
  variants: [
    {
      name: 'Preset, with a default',
      render: () => h(Live, { start: '2m', presets: TIMEOUTS, emptyLabel: 'Default (10 minutes)' }),
    },
    {
      name: 'Custom value',
      render: () => h(Live, { start: '90s', presets: TIMEOUTS, emptyLabel: 'No limit' }),
    },
    {
      name: 'Required, days',
      render: () => h(Live, { start: '', presets: ['1h', '8h', '24h', '168h'] }),
    },
    {
      name: 'Unreadable stored value',
      render: () => h(Live, { start: '30', presets: TIMEOUTS, emptyLabel: 'No limit' }),
    },
    {
      name: 'Disabled',
      render: () => h(Live, { start: '5m', presets: TIMEOUTS, disabled: true }),
    },
  ],
} satisfies GalleryEntry
