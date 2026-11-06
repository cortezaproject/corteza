// What the home page shows under its greeting, decided from what the person
// may do, where the instance stands and what they have already closed.
//
// The setup steps are the instance's, each shown only to someone allowed to
// do it; an essential one leaves the instance unusable for others while open.

export const SETUP_STEPS = [
  { key: 'aiProvider', can: 'llm-provider.create', essential: true },
  { key: 'email', can: 'settings.manage', essential: true },
  { key: 'signup', can: 'settings.manage', essential: true },
  { key: 'team', can: 'user.create', essential: false },
  { key: 'project', can: 'project.create', essential: false },
]

// instance: { aiProviders, smtp, signupOpen, users, projects } — counts and
// flags, each undefined when it could not be read; onboarding: user.meta.onboarding.
const DONE = {
  aiProvider: i => i.aiProviders > 0,
  email: i => !!i.smtp,
  signup: i => i.signupOpen === false || !!i.signupDecided,
  team: i => i.users > 1,
  project: i => i.projects > 0,
}

// The steps this person may do, each with whether it is done. A step whose
// fact could not be read is left out rather than shown as undone.
export function setupSteps({ can, instance = {}, onboarding = {} }) {
  return SETUP_STEPS.filter(s => can(s.can))
    .filter(s => readable(s.key, instance))
    .map(s => ({ ...s, done: DONE[s.key](instance, onboarding || {}) }))
}

function readable(key, i) {
  return {
    aiProvider: i.aiProviders !== undefined,
    email: i.smtp !== undefined,
    signup: i.signupOpen !== undefined,
    team: i.users !== undefined,
    project: i.projects !== undefined,
  }[key]
}

// The checklist is hidden when it was hidden after it was last brought back.
export function checklistHidden(o = {}) {
  if (!o?.checklistHiddenAt) return false
  return !o.checklistShownAt || new Date(o.checklistHiddenAt) > new Date(o.checklistShownAt)
}

// The band: 'wizard' | 'checklist' | 'needsSetup' | 'welcome' | 'welcomeNoAccess' | 'none'.
//
// Someone who can set the instance up and finds an essential step open gets
// the wizard once; afterwards whatever is open stays as the checklist until
// they hide it, and an essential step still open, or open again later, shows
// as a banner. Everyone else, and an administrator with nothing open, gets
// the welcome once, until they dismiss it.
export function homeBand({ steps, onboarding = {}, hasApps, setupHiddenThisSession = false }) {
  const o = onboarding || {}
  const open = steps.filter(s => !s.done)
  const openEssential = open.filter(s => s.essential)

  if (openEssential.length && !o.wizardClosedAt) return 'wizard'
  if (open.length && o.wizardClosedAt && !checklistHidden(o)) return 'checklist'
  if (openEssential.length && !setupHiddenThisSession) return 'needsSetup'
  if (o.welcomeDismissedAt) return 'none'
  return hasApps ? 'welcome' : 'welcomeNoAccess'
}

// Up to four places to go from the welcome: what is waiting on them, the
// projects and the service desk when they can open those, then the other
// applications in the menu's order, and the assistant when there is one.
export function welcomeStarters({ apps, openable, unread = 0, canAsk = false, max = 4 }) {
  const out = []
  if (unread > 0) out.push({ kind: 'attention', count: unread })

  const usable = apps.filter(openable)
  const key = a =>
    String(a?.unify?.url || '')
      .toLowerCase()
      .replace(/^\/+|\/+$/g, '')
  const first = ['project', 'desk']
  const ranked = [
    ...first.flatMap(k => usable.filter(a => key(a) === k)),
    ...usable.filter(a => !first.includes(key(a))),
  ]

  const room = max - out.length - (canAsk ? 1 : 0)
  ranked.slice(0, Math.max(room, 0)).forEach(app => out.push({ kind: 'app', app }))
  if (canAsk) out.push({ kind: 'ask' })
  return out
}
