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

// The words of a name, split at spaces and punctuation ("test.bar@x" reads
// as test, bar, x).
const nameWords = name =>
  String(name || '')
    .split(/[^\p{L}\p{N}]+/u)
    .filter(Boolean)

// Ways to shorten a name to two letters, the usual one first.
const initialsOptions = name => {
  const w = nameWords(name)
  if (!w.length) return ['?']
  const [first, second] = w
  const last = w[w.length - 1]
  return [
    second ? first[0] + second[0] : first.slice(0, 2),
    first[0] + last[0],
    first.slice(0, 2),
    ...(second ? [first[0] + second.slice(0, 2)] : []),
  ].map(x => x.toUpperCase())
}

// How many avatars a card shows before it counts the rest.
export const AVATARS_SHOWN = 3

// The people a card shows as avatars, each with initials no other shown
// avatar has where the names allow it, and how many more there are.
export const avatarStack = (members, max = AVATARS_SHOWN) => {
  const used = new Set()
  const shown = (members || []).slice(0, max).map(m => {
    const options = initialsOptions(m.name)
    const initials = options.find(o => !used.has(o)) || options[0]
    used.add(initials)
    return { ...m, initials }
  })
  return { shown, more: Math.max((members || []).length - max, 0) }
}

// When a project last changed: the latest of its own row and of the last
// action recorded on it.
export const lastChangeOf = (project, lastAction = '') =>
  [lastAction, project?.updatedAt, project?.createdAt]
    .filter(Boolean)
    .reduce((a, b) => (!a || new Date(b) > new Date(a) ? b : a), '')
