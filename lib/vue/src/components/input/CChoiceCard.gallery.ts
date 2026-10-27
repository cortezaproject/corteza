import { defineComponent, h, ref } from 'vue'
import Button from 'primevue/button'
import type { GalleryEntry } from '../gallery'
import CChoiceCard from './CChoiceCard.vue'

const PROVIDERS = [
  { id: 'hetzner', name: 'Hetzner — Helsinki', hint: 'Runs production' },
  { id: 'ovh', name: 'OVHcloud — Roubaix', hint: 'Not used in production' },
]

// Cards that save on each tick, with an action at their end.
const Ticks = defineComponent(() => {
  const on = ref<Record<string, boolean>>({ hetzner: true })
  return () =>
    h(
      'div',
      { class: 'flex flex-col gap-2' },
      PROVIDERS.map(p =>
        h(
          CChoiceCard,
          {
            label: p.name,
            hint: p.hint,
            modelValue: !!on.value[p.id],
            'onUpdate:modelValue': (v: unknown) => (on.value = { ...on.value, [p.id]: !!v }),
          },
          { end: () => h(Button, { label: 'Remove', size: 'small', text: true }) },
        ),
      ),
    )
})

const Pick = defineComponent(() => {
  const v = ref('hetzner')
  return () =>
    h('div', { class: 'flex flex-col gap-2' }, [
      ...PROVIDERS.map(p =>
        h(CChoiceCard, {
          type: 'radio',
          name: 'gallery-default',
          value: p.id,
          label: p.name,
          hint: p.hint,
          modelValue: v.value,
          'onUpdate:modelValue': (x: unknown) => (v.value = String(x)),
        }),
      ),
      h(CChoiceCard, {
        type: 'radio',
        name: 'gallery-default',
        value: 'none',
        label: 'Scaleway',
        hint: 'Not available in this region',
        disabled: true,
        modelValue: v.value,
      }),
    ])
})

export default {
  name: 'CChoiceCard',
  family: 'input',
  summary:
    'One choice as a bordered card: checkbox or radio, name, a line under it, chosen in the primary colour. A list picking from one set is CInputChoices with cards.',
  variants: [
    { name: 'Ticks with an action', render: () => h(Ticks) },
    { name: 'Pick one, one disabled', render: () => h(Pick) },
  ],
} satisfies GalleryEntry
