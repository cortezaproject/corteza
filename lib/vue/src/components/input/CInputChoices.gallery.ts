import { defineComponent, h, reactive, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CInputChoices from './CInputChoices.vue'

const GRANT = [
  {
    label: 'Authenticate users',
    value: 'authorization_code',
    hint: 'People sign in through the browser.',
  },
  {
    label: 'Authenticate machines',
    value: 'client_credentials',
    hint: 'A service signs in with a secret.',
  },
]

const Radio = defineComponent(() => {
  const v = ref('authorization_code')
  return () =>
    h(CInputChoices, {
      label: 'Grant type',
      options: GRANT,
      modelValue: v.value,
      'onUpdate:modelValue': (x: unknown) => (v.value = String(x)),
    })
})

const Cards = defineComponent(() => {
  const v = ref('authorization_code')
  return () =>
    h(CInputChoices, {
      label: 'Sign in with',
      cards: true,
      options: GRANT,
      modelValue: v.value,
      'onUpdate:modelValue': (x: unknown) => (v.value = String(x)),
    })
})

const Multiple = defineComponent(() => {
  const v = ref<unknown>(['month', 'week'])
  return () =>
    h(CInputChoices, {
      label: 'Views',
      multiple: true,
      layout: 'row',
      options: ['month', 'week', 'day', 'list'],
      modelValue: v.value,
      'onUpdate:modelValue': (x: unknown) => (v.value = x),
    })
})

const Flags = defineComponent(() => {
  const options = reactive({ showValue: true, showProgress: true, animated: false })
  return () =>
    h(CInputChoices, {
      label: 'Show',
      flags: true,
      options: [
        { label: 'Value', value: 'showValue' },
        { label: 'Progress', value: 'showProgress' },
        { label: 'Animated', value: 'animated' },
      ],
      modelValue: options,
    })
})

export default {
  name: 'CInputChoices',
  family: 'input',
  summary:
    'Several options of one thing under one label: a radio list to pick one, a checkbox group to pick many, or flags of one object.',
  variants: [
    { name: 'Pick one', render: () => h(Radio) },
    { name: 'Pick one, as cards', render: () => h(Cards) },
    { name: 'Pick many, in a row', render: () => h(Multiple) },
    { name: 'Flags of one object', render: () => h(Flags) },
  ],
} satisfies GalleryEntry
