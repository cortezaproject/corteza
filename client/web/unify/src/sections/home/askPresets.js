// What the Ask box under the greeting suggests: presets in groups, each shown
// only to someone who can act on it, three of them on the box at random and
// every one in the menu beside them.
//
// can: (resource, operation) => bool; openSteps: keys of the setup steps
// (band.js) still open for this person.

export const ASK_PRESETS = [
  { key: 'whatCanIDo', group: 'around' },
  { key: 'attention', group: 'around' },
  { key: 'changedThisWeek', group: 'around' },
  { key: 'newProject', group: 'build', can: ['system/', 'project.create'] },
  { key: 'dataModel', group: 'build', can: ['system/', 'project.create'] },
  { key: 'requestsPage', group: 'build', can: ['system/', 'project.create'] },
  { key: 'weeklySummary', group: 'automate', can: ['automation/', 'workflow.create'] },
  { key: 'notifyOwner', group: 'automate', can: ['automation/', 'workflow.create'] },
  { key: 'setupEmail', group: 'setup', step: 'email' },
  { key: 'signupWho', group: 'setup', step: 'signup' },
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
