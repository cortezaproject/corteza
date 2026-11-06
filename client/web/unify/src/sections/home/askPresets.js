// What the Ask box under the greeting suggests: presets in groups, each shown
// only to someone who can act on it, three of them on the box at random and
// every one in the menu beside them.
//
// kind is the resource kind a preset is about (resourceKind), for its icon.
// can: (resource, operation) => bool; openSteps: keys of the setup steps
// (band.js) still open for this person.

export const ASK_PRESETS = [
  { key: 'whatCanIDo', kind: 'system:agent', group: 'around' },
  { key: 'attention', kind: 'system:notification', group: 'around' },
  { key: 'changedThisWeek', kind: 'system:project', group: 'around' },
  { key: 'newProject', kind: 'system:project', group: 'build', can: ['system/', 'project.create'] },
  { key: 'dataModel', kind: 'compose:module', group: 'build', can: ['system/', 'project.create'] },
  { key: 'requestsPage', kind: 'compose:page', group: 'build', can: ['system/', 'project.create'] },
  {
    key: 'weeklySummary',
    kind: 'automation:workflow',
    group: 'automate',
    can: ['automation/', 'workflow.create'],
  },
  {
    key: 'notifyOwner',
    kind: 'automation:workflow',
    group: 'automate',
    can: ['automation/', 'workflow.create'],
  },
  { key: 'setupEmail', kind: 'console:email', group: 'setup', step: 'email' },
  { key: 'signupWho', kind: 'system:user', group: 'setup', step: 'signup' },
]

export const ASK_GROUPS = ['around', 'build', 'automate', 'setup']

export function askPresets({ can, openSteps = [] }) {
  return ASK_PRESETS.filter(p => !p.can || can(...p.can)).filter(
    p => !p.step || openSteps.includes(p.step),
  )
}

// `count` presets in a random order that rank (key => number) fixes, so the
// pick holds while the page is open and changes on the next visit.
export function pickSuggestions(presets, rank, count = 3) {
  return [...presets].sort((a, b) => rank(a.key) - rank(b.key)).slice(0, count)
}
