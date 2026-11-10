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
  compliance: 'run',
  assistant: 'run',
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
