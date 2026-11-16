import { h, ref } from 'vue'
import type { GalleryEntry } from '../gallery'
import CItemTileInput from './CItemTileInput.vue'

// The picker holding its own pick, as an editor would.
const Picking = (
  initial: { icon?: string; color?: string },
  extra: Record<string, unknown> = {},
) => ({
  setup() {
    const icon = ref(initial.icon || '')
    const color = ref(initial.color || '')
    return () =>
      h(CItemTileInput, {
        icon: icon.value,
        color: color.value,
        'onUpdate:icon': (v: string) => (icon.value = v || ''),
        'onUpdate:color': (v: string) => (color.value = v || ''),
        ...extra,
      })
  },
})

export default {
  name: 'CItemTileInput',
  family: 'input',
  summary:
    "The one picker for a resource's tile: an icon from the shared list and a palette colour, both optional.",
  variants: [
    { name: 'Nothing picked', render: () => h(Picking({})) },
    {
      name: 'An icon in a colour',
      render: () => h(Picking({ icon: 'pi pi-briefcase', color: 'emerald' })),
    },
    {
      name: 'What none draws, named by the host',
      render: () =>
        h(
          Picking(
            {},
            { noneIconLabel: "No icon, the room's initials", noneColorLabel: 'No colour' },
          ),
        ),
    },
    { name: 'Read-only', render: () => h(Picking({ icon: 'pi pi-bell' }, { disabled: true })) },
  ],
} satisfies GalleryEntry
