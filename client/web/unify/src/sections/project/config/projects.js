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

// The project and console register card grids: cards at least this wide, and
// at most this many to a row, stretching to fill it.
export const CARD_MIN_WIDTH = 380
export const CARD_COLUMNS = 4

// The header cells of every console list, styled like the resource lists':
// pass as a DataTable's `pt`.
export const LIST_PT = {
  column: {
    headerCell: {
      class:
        'bg-emphasis text-muted-color font-semibold uppercase text-sm tracking-wide whitespace-nowrap',
    },
  },
}

// When a project last changed: the latest of its own row and of the last
// action recorded on it.
export const lastChangeOf = (project, lastAction = '') =>
  [lastAction, project?.updatedAt, project?.createdAt]
    .filter(Boolean)
    .reduce((a, b) => (!a || new Date(b) > new Date(a) ? b : a), '')
