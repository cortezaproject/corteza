// One action in an item's ⋮ menu (CItemMenu, CCard's `items`). Danger items
// (Delete, Uninstall) come last, set apart by a rule; `hint` shows on hover.
export interface ItemMenuItem {
  key: string
  label: string
  icon?: string
  danger?: boolean
  hint?: string
  command?: () => void
}
