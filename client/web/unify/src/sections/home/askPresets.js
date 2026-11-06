// What the Ask box under the greeting suggests: presets in groups, each shown
// only to someone who can act on it, three of them on the box at random and
// every one in the menu beside them.
//
// kind is the resource kind a preset is about (resourceKind), for its icon;
// concern is the admin sidebar group that kind sits under, for its tile's
// hue (CONCERN_HUES), and a kind outside that sidebar takes its own hue.
// can: (resource, operation) => bool; openSteps: keys of the setup steps
// (band.js) still open for this person; canOpenApp: (url) => bool.

// can lists the permissions any one of which lets the person act on a
// preset; app names the application (by URL) it needs to be able to open.
const PROJECT = ['system/', 'project.create']
const AUTOMATE = [
  ['automation/', 'ng-automation.create'],
  ['automation/', 'workflow.create'],
]

export const ASK_PRESETS = [
  { key: 'whatCanIDo', kind: 'system:agent', concern: 'ai', group: 'around' },
  { key: 'attention', kind: 'system:notification', group: 'around' },
  { key: 'changedThisWeek', kind: 'system:project', group: 'around', app: 'project' },
  { key: 'newProject', kind: 'system:project', group: 'build', can: [PROJECT] },
  { key: 'dataModel', kind: 'compose:module', group: 'build', can: [PROJECT] },
  { key: 'requestsPage', kind: 'compose:page', group: 'build', can: [PROJECT] },
  {
    key: 'weeklySummary',
    kind: 'automation:ng-automation',
    concern: 'automation',
    group: 'automate',
    can: AUTOMATE,
  },
  {
    key: 'notifyOwner',
    kind: 'automation:ng-automation',
    concern: 'automation',
    group: 'automate',
    can: AUTOMATE,
  },
  { key: 'setupEmail', kind: 'console:email', concern: 'interface', group: 'setup', step: 'email' },
  { key: 'signupWho', kind: 'system:user', concern: 'access', group: 'setup', step: 'signup' },
]

export const ASK_GROUPS = ['around', 'build', 'automate', 'setup']

export function askPresets({ can, openSteps = [], canOpenApp = () => false }) {
  return ASK_PRESETS.filter(p => !p.can || p.can.some(c => can(...c)))
    .filter(p => !p.step || openSteps.includes(p.step))
    .filter(p => !p.app || canOpenApp(p.app))
}

// `count` presets in a random order that rank (key => number) fixes, so the
// pick holds while the page is open and changes on the next visit.
export function pickSuggestions(presets, rank, count = 3) {
  return [...presets].sort((a, b) => rank(a.key) - rank(b.key)).slice(0, count)
}

// The tile hue of a preset: its concern's, else its kind's own.
export const presetHue = (p, { concernHues, kindOf }) =>
  p.concern ? concernHues[p.concern] : kindOf(p.kind)?.hue
