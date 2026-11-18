import { isHue } from './hues'
import type { HueName } from './hues'
import { RESOURCE_KINDS } from './resourceKinds'
import type { ResourceKindType } from './resourceKinds'

// The icons any resource can pick for its tile wherever it is shown: one list
// for every icon picker, and the server's tools accept the same (iconargs).
export const ITEM_ICONS = [
  'pi pi-sparkles',
  'pi pi-comments',
  'pi pi-bolt',
  'pi pi-sitemap',
  'pi pi-microchip-ai',
  'pi pi-send',
  'pi pi-at',
  'pi pi-bell',
  'pi pi-envelope',
  'pi pi-inbox',
  'pi pi-users',
  'pi pi-user',
  'pi pi-briefcase',
  'pi pi-shield',
  'pi pi-chart-line',
  'pi pi-calendar',
  'pi pi-clock',
  'pi pi-book',
  'pi pi-globe',
  'pi pi-cog',
  'pi pi-file',
  'pi pi-heart',
  'pi pi-box',
  'pi pi-truck',
  'pi pi-search',
  'pi pi-home',
  'pi pi-folder',
  'pi pi-database',
  'pi pi-table',
  'pi pi-th-large',
  'pi pi-list',
  'pi pi-chart-bar',
  'pi pi-shopping-cart',
  'pi pi-wallet',
  'pi pi-ticket',
  'pi pi-check-square',
  'pi pi-list-check',
  'pi pi-building',
  'pi pi-building-columns',
  'pi pi-map-marker',
  'pi pi-flag',
  'pi pi-lock',
  'pi pi-sun',
  'pi pi-window-maximize',
  'pi pi-sign-in',
  'pi pi-server',
  'pi pi-id-card',
]

// The tile a resource draws wherever it is shown: its own icon and colour,
// else its kind's.
export const ownTile = (
  own: { icon?: string; color?: string } | null | undefined,
  type: ResourceKindType,
): { icon: string; hue: HueName } => {
  const kind = RESOURCE_KINDS[type]
  return { icon: own?.icon || kind.icon, hue: isHue(own?.color) ? own.color : kind.hue }
}

// A module's tile, from the icon and colour in its meta.
export const moduleTile = (module?: { meta?: { icon?: string; color?: string } } | null) =>
  ownTile(module?.meta, 'compose:module')

// The icon a module is created with.
export const DEFAULT_MODULE_ICON = RESOURCE_KINDS['compose:module'].icon
