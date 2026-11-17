import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CEditorSection from './CEditorSection.vue'
import CEditorSections from './CEditorSections.vue'

// An editor section reads the stack it sits in, so each variant renders one
// inside CEditorSections.
const stack = (...sections: ReturnType<typeof h>[]) =>
  h(CEditorSections, { minSections: 99 }, () => sections)

export default {
  name: 'CEditorSection',
  family: 'editor',
  summary: 'One titled card of an editor, with icon, description and actions.',
  variants: [
    {
      name: 'With icon and description',
      render: () =>
        stack(
          h(
            CEditorSection,
            {
              id: 'gallery-basic',
              title: 'Basic information',
              description: 'The name, handle and group this resource belongs to.',
              icon: 'pi pi-info-circle',
            },
            () => h('p', { class: 'text-sm text-muted-color' }, 'Section body'),
          ),
        ),
    },
  ],
} satisfies GalleryEntry
