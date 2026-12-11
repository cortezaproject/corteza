import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CKeysText from './CKeysText.vue'

const line = (text: string) => h(CKeysText, { text, class: 'text-xs text-muted-color', mac: false })

export default {
  name: 'CKeysText',
  family: 'keys',
  summary:
    'A sentence that names keys, each combination written in square brackets: "[Enter] to save · [Esc] to cancel".',
  variants: [
    {
      name: 'Hints',
      render: () =>
        h('div', { class: 'flex flex-col gap-2' }, [
          line('[Enter] to save · [Esc] to cancel'),
          line('[Enter] to post · [Shift+Enter] for a new line'),
          line('Found under All: 3. Press [Tab] to change the kind.'),
        ]),
    },
  ],
} satisfies GalleryEntry
