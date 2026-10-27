import { h, resolveComponent } from 'vue'
import type { GalleryEntry } from '../gallery'
import CFormSection from './CFormSection.vue'
import CFormGroup from './CFormGroup.vue'

const field = (label: string, id: string) =>
  h(CFormGroup, { label, inputId: id }, () => h(resolveComponent('InputText'), { id, fluid: true }))

export default {
  name: 'CFormSection',
  family: 'input',
  summary: 'A titled group of controls; siblings are divided by a hairline.',
  variants: [
    {
      name: 'Two sections',
      render: () =>
        h('div', { class: 'flex flex-col gap-4' }, [
          h(CFormSection, { title: 'General settings' }, () => field('Title', 's-title')),
          h(
            CFormSection,
            { title: 'Fields', description: 'If none are selected, the defaults are shown.' },
            () => field('Search', 's-search'),
          ),
        ]),
    },
    {
      name: 'Collapsible',
      render: () =>
        h(CFormSection, { title: 'Advanced', collapsible: true, collapsed: true }, () =>
          field('Timeout', 's-timeout'),
        ),
    },
    {
      name: 'Two columns',
      render: () =>
        h(CFormSection, { title: 'Password constraints', columns: 2 }, () => [
          field('Minimum length', 's-min'),
          field('Minimum number of digits', 's-digits'),
          field('Upper-case characters', 's-upper'),
          field('Lower-case characters', 's-lower'),
        ]),
    },
  ],
} satisfies GalleryEntry
