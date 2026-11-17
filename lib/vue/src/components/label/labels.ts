import { HUE_NAMES, type HueName } from '../../utils/hues'
import { RESOURCE_KINDS } from '../../utils/resourceKinds'

// The hues a label can be drawn in: the palette page and project icons are
// drawn in, in the order the colour picker shows them. The server holds the
// same list (system/types/label_definition.go).
export const LABEL_HUES: HueName[] = HUE_NAMES

// A label that picked no colour or icon wears the label kind's.
export const LABEL_HUE_DEFAULT: HueName = RESOURCE_KINDS['system:label-definition'].hue
export const LABEL_ICON_DEFAULT = RESOURCE_KINDS['system:label-definition'].icon

// The PrimeIcons a label can wear.
export const LABEL_ICONS = [
  'pi pi-tag',
  'pi pi-flag',
  'pi pi-star',
  'pi pi-bolt',
  'pi pi-shield',
  'pi pi-lock',
  'pi pi-users',
  'pi pi-user',
  'pi pi-briefcase',
  'pi pi-building',
  'pi pi-wallet',
  'pi pi-dollar',
  'pi pi-euro',
  'pi pi-chart-line',
  'pi pi-chart-bar',
  'pi pi-calendar',
  'pi pi-clock',
  'pi pi-bell',
  'pi pi-exclamation-triangle',
  'pi pi-exclamation-circle',
  'pi pi-info-circle',
  'pi pi-check-circle',
  'pi pi-ban',
  'pi pi-heart',
  'pi pi-thumbs-up',
  'pi pi-bookmark',
  'pi pi-book',
  'pi pi-file',
  'pi pi-folder',
  'pi pi-inbox',
  'pi pi-envelope',
  'pi pi-comments',
  'pi pi-megaphone',
  'pi pi-globe',
  'pi pi-map-marker',
  'pi pi-home',
  'pi pi-cog',
  'pi pi-wrench',
  'pi pi-code',
  'pi pi-database',
  'pi pi-server',
  'pi pi-cloud',
  'pi pi-key',
  'pi pi-eye',
  'pi pi-sparkles',
  'pi pi-lightbulb',
  'pi pi-graduation-cap',
  'pi pi-gift',
  'pi pi-shopping-cart',
  'pi pi-truck',
  'pi pi-hammer',
  'pi pi-sitemap',
  'pi pi-verified',
  'pi pi-trophy',
  'pi pi-wave-pulse',
  'pi pi-microchip-ai',
]

export interface LabelDefinition {
  labelDefinitionID: string
  projectID?: string
  key: string
  name: string
  color: string
  icon: string
  description?: string
  canUpdate?: boolean
  canDelete?: boolean
}

// What a resource carries: label keys with their values, or the keys alone (a
// single key, as a list filter restored from the URL holds it).
export type LabelSet = Record<string, unknown> | string[] | string | null | undefined

export const labelKeys = (labels: LabelSet): string[] => {
  if (!labels) return []
  if (typeof labels === 'string') return [labels]
  return Array.isArray(labels) ? labels : Object.keys(labels)
}

// The list `labels` parameter that keeps resources carrying every key.
export const labelFilterParam = (keys?: string[] | string | null): string[] =>
  labelKeys(keys).map(k => `${k}=`)
