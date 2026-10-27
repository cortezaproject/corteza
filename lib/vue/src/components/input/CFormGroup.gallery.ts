import { h, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import CFormGroup from './CFormGroup.vue'

const input = (id: string, value = '') =>
  h(resolveComponent('InputText'), { id, modelValue: value, fluid: true })

export default {
  name: 'CFormGroup',
  family: 'input',
  summary: 'A labelled control: label, the control, and an optional description under it.',
  variants: [
    {
      name: 'Label and control',
      render: () =>
        h(CFormGroup, { label: 'Name', inputId: 'g-name' }, () => input('g-name', 'Case')),
    },
    {
      name: 'Required, with description',
      render: () =>
        h(
          CFormGroup,
          {
            label: 'Handle',
            inputId: 'g-handle',
            required: true,
            description: 'Letters, numbers and underscores; used in URLs.',
          },
          () => input('g-handle'),
        ),
    },
  ],
} satisfies GalleryEntry
