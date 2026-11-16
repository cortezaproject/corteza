// What the built-in applications are for, for an install whose applications
// were provisioned without a description. A description set on the
// application always wins.

const BUILTIN = new Set([
  'project',
  'compose',
  'agentic',
  'chatbot',
  'taq',
  'workflow',
  'desk',
  'compliance',
  'assistant',
  'messaging',
  'one',
  'admin',
])

// The built-in an application opens, by its URL ('desk/', '/desk' → 'desk');
// '' for anything else.
export function builtinKey(app) {
  const key = String(app?.unify?.url || '')
    .trim()
    .toLowerCase()
    .replace(/^\/+|\/+$/g, '')
  return BUILTIN.has(key) ? key : ''
}

// t is vue-i18n's; a built-in without its own description takes the shipped one.
export function appDescription(app, t) {
  const own = (app?.meta?.description || '').trim()
  if (own) return own
  const key = builtinKey(app)
  return key ? t(`home.apps.builtin.${key}`) : ''
}
