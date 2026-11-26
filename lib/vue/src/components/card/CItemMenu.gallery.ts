import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CItemMenu from './CItemMenu.vue'

export default {
  name: 'CItemMenu',
  family: 'card',
  summary:
    "An item's ⋮ menu for a register card's corner or a list row: its actions, then Permissions and Delete.",
  variants: [
    {
      name: 'Actions, Permissions and Delete',
      render: () =>
        h(CItemMenu, {
          label: 'Actions for Bulk ticket deletion',
          testId: 'gallery-item-menu',
          items: [
            { key: 'duplicate', label: 'Duplicate', icon: 'pi pi-copy' },
            { key: 'permissions', label: 'Permissions', icon: 'pi pi-lock' },
            { key: 'delete', label: 'Delete', icon: 'pi pi-trash', danger: true },
          ],
        }),
    },
  ],
} satisfies GalleryEntry
