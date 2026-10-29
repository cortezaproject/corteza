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

const Buttons = defineComponent(() => {
  const v = ref<unknown>(null)
  return () =>
    h(CInputChoices, {
      label: 'Shared with a third party',
      buttons: true,
      clearable: true,
      options: [
        { label: 'Yes', value: 'yes' },
        { label: 'No', value: 'no' },
      ],
      modelValue: v.value,
      'onUpdate:modelValue': (x: unknown) => (v.value = x),
    })
})

const EXEMPTIONS = [
  {
    label: 'On the supervisory authority’s exemption list',
    value: 'list5',
    hint: 'The authority has published this kind of processing as needing no assessment.',
    icon: 'pi pi-list',
  },
  {
    label: 'Required by law that already assessed it',
    value: 'law',
    hint: 'The legal basis came with its own impact assessment.',
    icon: 'pi pi-book',
  },
  { label: 'None of these', value: 'none', icon: 'pi pi-times' },
]

const ButtonsColumn = defineComponent(() => {
  const v = ref<unknown>('law')
  return () =>
    h(CInputChoices, {
      label: 'Exemption',
      buttons: true,
      layout: 'column',
      options: EXEMPTIONS,
      modelValue: v.value,
      'onUpdate:modelValue': (x: unknown) => (v.value = x),
    })
})

const SEVERITY = [
  { value: 'low', label: 'Low', hint: 'Minor inconvenience; easily remedied.' },
  { value: 'medium', label: 'Medium', hint: 'Moderate impact; remediable.' },
  { value: 'high', label: 'High', hint: 'Significant harm; lasting effects.' },
  { value: 'critical', label: 'Critical', hint: 'Severe or irreversible harm.' },
]

// A short scale read across: four columns, a second press clears.
const ButtonsScale = defineComponent(() => {
  const v = ref<unknown>('high')
  return () =>
    h(CInputChoices, {
      label: 'Potential severity',
      buttons: true,
      clearable: true,
      layout: 'grid',
      columns: 4,
      options: SEVERITY,
      modelValue: v.value,
      'onUpdate:modelValue': (x: unknown) => (v.value = x),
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
    'Several options of one thing under one label: a radio list, cards or answer buttons to pick one, a checkbox group to pick many, or flags of one object.',
  variants: [
    { name: 'Pick one', render: () => h(Radio) },
    { name: 'Pick one, as cards', render: () => h(Cards) },
    { name: 'Answer buttons, unanswered', render: () => h(Buttons) },
    { name: 'Answer buttons in a column, with icons and hints', render: () => h(ButtonsColumn) },
    { name: 'Answer buttons across fixed columns, clearable', render: () => h(ButtonsScale) },
    {
      name: 'Answer buttons, disabled',
      render: () =>
        h(CInputChoices, {
          label: 'Exemption',
          buttons: true,
          disabled: true,
          options: EXEMPTIONS,
          modelValue: 'none',
        }),
    },
    { name: 'Pick many, in a row', render: () => h(Multiple) },
    { name: 'Flags of one object', render: () => h(Flags) },
  ],
} satisfies GalleryEntry
