import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CFieldMessage from './CFieldMessage.vue'

export default {
  name: 'CFieldMessage',
  family: 'input',
  summary: 'One line under a control about its value: refused, careful, a hint, or fine.',
  variants: [
    {
      name: 'Tones',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          h(CFieldMessage, null, () => 'Slug may only use letters, digits and dashes'),
          h(CFieldMessage, { tone: 'attention' }, () => 'This button runs nothing yet'),
          h(CFieldMessage, { tone: 'info' }, () => 'Pick the button that assigns the selection'),
          h(CFieldMessage, { tone: 'positive' }, () => 'The chart options are valid'),
        ]),
    },
  ],
} satisfies GalleryEntry
