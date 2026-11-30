import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CAgentFace from './CAgentFace.vue'

const sizes = (props: Record<string, string>) => () =>
  h(
    'div',
    { class: 'flex items-center gap-3' },
    (['xs', 'sm', 'md'] as const).map(size => h(CAgentFace, { ...props, size })),
  )

export default {
  name: 'CAgentFace',
  family: 'agent',
  summary:
    "The tile that stands for an agent where it speaks: the shipped @Human Assistant's @ logo, another agent's own icon and colour, or the sparkle.",
  variants: [
    { name: 'The shipped assistant', render: sizes({ system: 'human_assistant' }) },
    { name: 'Its own icon and colour', render: sizes({ icon: 'pi pi-briefcase', color: 'teal' }) },
    { name: 'Nothing picked', render: sizes({}) },
  ],
} satisfies GalleryEntry
