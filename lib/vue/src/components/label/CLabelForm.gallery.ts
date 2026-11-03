import { defineComponent, h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CLabelForm, { type LabelDraft } from './CLabelForm.vue'

const Live = defineComponent({
  setup() {
    const draft = ref<LabelDraft>({ name: 'High priority', color: 'red', icon: 'pi pi-flag' })
    return () =>
      h('div', { class: 'max-w-sm' }, [
        h(CLabelForm, {
          modelValue: draft.value,
          'onUpdate:modelValue': (v: LabelDraft) => (draft.value = v),
        }),
      ])
  },
})

export default {
  name: 'CLabelForm',
  family: 'label',
  summary: "A label's name, colour and icon, with the pill they make. The parent saves it.",
  variants: [
    { name: 'Editing', render: () => h(Live) },
    {
      name: 'Name missing',
      render: () =>
        h('div', { class: 'max-w-sm' }, [
          h(CLabelForm, {
            modelValue: { name: '', color: 'gray', icon: 'pi pi-tag' },
            error: 'Give the label a name.',
          }),
        ]),
    },
  ],
} satisfies GalleryEntry
