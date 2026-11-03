import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CEditorAside from './CEditorAside.vue'

const content = () =>
  h(
    'div',
    { class: 'flex-1 bg-surface border border-surface rounded-xl p-4 text-sm text-muted-color' },
    'Chat or preview',
  )

export default {
  name: 'CEditorAside',
  family: 'editor',
  summary:
    "An editor's own column right of its sections, docked on wide screens and a drawer on narrow ones.",
  variants: [
    {
      name: 'Docked',
      render: () =>
        h(
          CEditorAside,
          { docked: true, label: 'Chat', class: 'flex flex-col w-[320px] h-48' },
          content,
        ),
    },
  ],
} satisfies GalleryEntry
