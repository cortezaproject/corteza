import { isUrgent } from './yourWork'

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
// tools are the assistant's tools the preset is answered with, each one in
// the tool reference (askPresets.test.js holds them to it).
const PROJECT = ['system/', 'project.create']
const AUTOMATE = [
  ['automation/', 'ng-automation.create'],
  ['automation/', 'workflow.create'],
]

export const ASK_PRESETS = [
  {
    key: 'whatCanIDo',
    kind: 'system:agent',
    concern: 'ai',
    group: 'around',
    tools: ['system_skill_lookup'],
  },
  {
    key: 'attention',
    kind: 'system:notification',
    group: 'around',
    tools: [
      'system_project_request_lookup',
      'system_project_approval_lookup',
      'system_reminder_lookup',
    ],
  },
  {
    key: 'myWork',
    kind: 'system:project-request',
    group: 'around',
    app: 'desk',
    tools: ['system_project_request_lookup'],
  },
  {
    key: 'changedThisWeek',
    kind: 'system:project',
    group: 'around',
    app: 'project',
    tools: ['system_project_lookup', 'system_project_event_lookup'],
  },
  {
    key: 'readyToPublish',
    kind: 'system:project',
    group: 'around',
    app: 'project',
    tools: ['system_project_lookup', 'system_project_status', 'system_project_gate_lookup'],
  },
  {
    key: 'newProject',
    kind: 'system:project',
    group: 'build',
    can: [PROJECT],
    tools: ['system_project_create'],
  },
  {
    key: 'dataModel',
    kind: 'compose:module',
    group: 'build',
    can: [PROJECT],
    tools: ['system_project_module_create'],
  },
  {
    key: 'requestsPage',
    kind: 'compose:page',
    group: 'build',
    can: [PROJECT],
    tools: ['system_project_module_lookup', 'system_project_page_create'],
  },
  {
    key: 'chatbot',
    kind: 'system:chatbot',
    concern: 'ai',
    group: 'build',
    can: [['system/', 'chatbot.create']],
    tools: ['system_agent_create', 'system_chatbot_create'],
  },
  {
    key: 'automationFailed',
    kind: 'automation:session',
    concern: 'automation',
    group: 'automate',
    can: AUTOMATE,
    tools: ['automation_taq_executions', 'automation_taq_execution_trace'],
  },
  {
    key: 'setupEmail',
    kind: 'console:email',
    concern: 'interface',
    group: 'setup',
    step: 'email',
    tools: ['system_email_server_lookup', 'system_skill_lookup'],
  },
  {
    key: 'signupWho',
    kind: 'system:user',
    concern: 'access',
    group: 'setup',
    step: 'signup',
    tools: ['system_signup_lookup', 'system_signup_update'],
  },
  {
    key: 'addColleague',
    kind: 'system:user',
    concern: 'access',
    group: 'setup',
    can: [['system/', 'user.create']],
    tools: ['system_user_create', 'system_role_member_add'],
  },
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

// Suggestions from what waits on the person, most pressing first: the most
// urgent request by its reference, what waits for their approval, and what is
// about to breach when more than one is. requests are workRequests rows.
export function liveSuggestions({ requests = [], approvals = 0 } = {}) {
  const urgent = requests.filter(isUrgent)
  const out = []
  if (urgent[0]) {
    out.push({
      key: 'summariseRequest',
      kind: 'system:project-request',
      params: { ref: urgent[0].request.ref },
      tools: ['system_project_request_lookup'],
    })
  }
  if (approvals) {
    out.push({
      key: 'waitingApproval',
      kind: 'system:project',
      tools: ['system_project_approval_lookup'],
    })
  }
  if (urgent.length > 1) {
    out.push({
      key: 'aboutToBreach',
      kind: 'system:project-request',
      tools: ['system_project_request_lookup'],
    })
  }
  return out
}
