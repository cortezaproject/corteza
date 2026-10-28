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

const STATUS_TONE = {
  draft: 'draft',
  active: 'live',
  published: 'live',
  suspended: 'suspended',
}

const STATUS_KEYS = ['draft', 'active', 'published', 'archived', 'deprecated', 'suspended']

// A project's status for its pill: the label key (an unknown status reads as
// archived) and the tone; a live one also names its version.
export const projectStatus = project => ({
  key: STATUS_KEYS.includes(project?.status) ? project.status : 'archived',
  tone: STATUS_TONE[project?.status] || 'archive',
})

// The project and console register card grids: cards at least this wide, and
// at most this many to a row, stretching to fill it.
export const CARD_MIN_WIDTH = 380
export const CARD_COLUMNS = 4

// The header cells of every console list, styled like the resource lists',
// and rows that fade in as they arrive: pass as a DataTable's `pt`.
export const LIST_PT = {
  bodyRow: { class: 'motion-safe:animate-fadein' },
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
