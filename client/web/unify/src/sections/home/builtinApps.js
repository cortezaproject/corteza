// What the built-in applications are for and where the home page lists them,
// for an install whose applications were provisioned without a group or a
// description. A value set on the application always wins.

export const GROUPS = ['build', 'run', 'administer']

const BUILTIN = {
  project: 'build',
  compose: 'build',
  agentic: 'build',
  chatbot: 'build',
  taq: 'build',
  workflow: 'build',
  desk: 'run',
  one: 'run',
  admin: 'administer',
}

// The built-in an application opens, by its URL ('desk/', '/desk' → 'desk');
// '' for anything else.
export function builtinKey(app) {
  const key = String(app?.unify?.url || '')
    .trim()
    .toLowerCase()
    .replace(/^\/+|\/+$/g, '')
  return Object.prototype.hasOwnProperty.call(BUILTIN, key) ? key : ''
}

export function appGroup(app) {
  const own = app?.unify?.group
  if (GROUPS.includes(own)) return own
  return BUILTIN[builtinKey(app)] || 'build'
}

// t is vue-i18n's; a built-in without its own description takes the shipped one.
export function appDescription(app, t) {
  const own = (app?.meta?.description || '').trim()
  if (own) return own
  const key = builtinKey(app)
  return key ? t(`home.apps.builtin.${key}`) : ''
}

// The resource kind a built-in is drawn as, and the sidebar concern whose hue
// it takes where one fits (the hue the admin sidebar gives that concern).
const BUILTIN_TILES = {
  project: { kind: 'system:project' },
  compose: { kind: 'compose:namespace', concern: 'data' },
  agentic: { kind: 'system:agent', concern: 'ai' },
  chatbot: { kind: 'system:chatbot' },
  taq: { kind: 'automation:ng-automation', concern: 'automation' },
  workflow: { kind: 'automation:workflow', concern: 'automation' },
  desk: { kind: 'system:project-request' },
  one: { kind: 'system:application' },
  admin: { kind: 'console:system' },
}

// An application's icon and hue in the home sidebar: its own icon and colour,
// else a built-in's kind in its concern's hue (the kind's own without one),
// else the application kind's. ownTile and concernHues are human-vue's.
export function appTile(app, { ownTile, concernHues }) {
  if (app?.meta?.icon) return ownTile(app.meta, 'system:application')
  const builtin = BUILTIN_TILES[builtinKey(app)]
  if (!builtin) return ownTile(app?.meta, 'system:application')
  const kind = ownTile(null, builtin.kind)
  return { icon: kind.icon, hue: builtin.concern ? concernHues[builtin.concern] : kind.hue }
}
