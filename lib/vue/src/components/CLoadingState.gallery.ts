import { h } from 'vue'
import type { GalleryEntry } from './gallery'
import CLoadingState from './CLoadingState.vue'

export default {
  name: 'CLoadingState',
  family: 'components',
  summary: 'While a pane, list or block loads: a centred spinner, with a label when it helps.',
  variants: [
    { name: 'Default', render: () => h(CLoadingState) },
    { name: 'With a label', render: () => h(CLoadingState, { label: 'Loading modules…' }) },
    { name: 'Small', render: () => h(CLoadingState, { size: 'sm' }) },
  ],
} satisfies GalleryEntry
