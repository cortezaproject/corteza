import { hue } from '@planetcrust/human-vue'

// Icons a project can carry, and the tile it shows on the landing, the
// topbar and the sidebar.
export const PROJECT_ICONS = [
  'pi pi-folder',
  'pi pi-bell',
  'pi pi-box',
  'pi pi-truck',
  'pi pi-building-columns',
  'pi pi-heart',
  'pi pi-users',
  'pi pi-briefcase',
  'pi pi-shield',
  'pi pi-chart-line',
  'pi pi-calendar',
  'pi pi-book',
  'pi pi-home',
  'pi pi-globe',
  'pi pi-comments',
  'pi pi-sparkles',
]

export const DEFAULT_PROJECT_ICON = 'pi pi-folder'
export const DEFAULT_PROJECT_COLOR = 'blue'

export const projectIcon = project => project?.meta?.icon || DEFAULT_PROJECT_ICON

export const projectColor = project => project?.meta?.color || DEFAULT_PROJECT_COLOR

export const projectTile = project => hue(projectColor(project)).solid
