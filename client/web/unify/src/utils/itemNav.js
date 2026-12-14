import { isHue, resourceKind } from '@planetcrust/human-vue'
import { brandIconUrl } from '@planetcrust/human-js/src/automation/types/icon'

// The navigation of a section that lists one kind of item: the section's own
// screens in a group without a heading, then the items under the kind's name
// with their count, by label. An item's tile is the icon and colour it picked;
// an item that picked none has no tile.
export function itemNavGroups({ screens, heading, hue, items }) {
  const sorted = [...items].sort((a, b) => a.label.localeCompare(b.label))
  return [
    { key: 'screens', hue: 'gray', items: screens },
    { key: 'items', label: heading, hue, count: sorted.length, items: sorted },
  ]
}

// The tile an item draws from its icon: a preset's class as it is, a TAQ's
// named icon by its PrimeIcons name, a logo or uploaded image over the kind's
// icon, and the kind's icon when it has none.
export function itemTile(icon, kindIcon) {
  if (!icon) return { icon: kindIcon }
  if (typeof icon === 'string') return { icon }
  const value = (icon.value || '').trim()
  if (!value) return { icon: kindIcon }
  switch (icon.type) {
    case 'name':
      return { icon: value.includes(' ') ? value : `pi pi-${value}` }
    case 'brand':
      return { icon: kindIcon, image: brandIconUrl(value) }
    case 'url':
    case 'attachment':
      return { icon: kindIcon, image: value }
    default:
      return { icon: kindIcon }
  }
}

// A row of the item group: the icon the item picked, on a tile of the colour
// it picked, bare when it picked none; no tile without an icon.
export function itemRow({ key, label, search, icon, color, to, brand }) {
  return {
    key,
    label,
    search: search || '',
    ...itemTile(icon, ''),
    hue: isHue(color) ? color : undefined,
    bare: !isHue(color),
    to,
    ...(brand ? { brand } : {}),
  }
}

// An item's tile in the topbar: what its drawer row draws, its icon on the
// colour it picked, bare without one.
export function itemTopbarTile({ icon, color }) {
  return { image: '', ...itemTile(icon, ''), hue: isHue(color) ? color : '' }
}

// An item's tile on a register card or row: its own icon and colour, else its
// kind's; gray while it is inactive.
export function cardTile({ icon, color, kind, active = true }) {
  const own = resourceKind(kind)
  return {
    image: '',
    ...itemTile(icon, own.icon),
    hue: !active ? 'gray' : isHue(color) ? color : own.hue,
  }
}

// An item's tile in its editor's header: its own icon on its colour, the icon
// alone (`bare`) when it picked no colour; none when it has picked no icon.
export function editorTile({ icon, color, kind }) {
  if (!icon) return { image: '', icon: '', hue: '', bare: false }
  return isHue(color)
    ? { ...cardTile({ icon, color, kind }), bare: false }
    : { image: '', ...itemTile(icon, ''), hue: '', bare: true }
}

// An item's own icon and colour over the tile its register draws otherwise,
// which says something of its own (its kind, its category); either one the
// item did not pick stays as the register draws it.
export function ownOver({ icon, color } = {}, fallback) {
  return { icon: icon || fallback.icon, hue: isHue(color) ? color : fallback.hue }
}
