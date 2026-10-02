// The six stages of a project, in order, each with its section list. Source of
// truth for the stage bar and the section nav. `nav` picks how a stage's
// sections are listed: `steps` (numbered, in order) or `groups` (grouped, with
// counts). `hue` names a palette entry; label keys resolve under
// `project.console`. A section with `subs` lists them under itself while it
// is the current one; the first is shown when none is picked.

const section = (key, icon, hue, group) => ({
  key,
  labelKey: `project.console.sections.${key}`,
  leadKey: `project.console.leads.${key}`,
  icon: `pi ${icon}`,
  hue,
  ...(group ? { group } : {}),
})

const sub = (section, key, icon) => ({
  key,
  labelKey: `project.console.subs.${section}.${key}`,
  icon: `pi ${icon}`,
})

// `s` with sub-items, each [key, icon].
export const withSubs = (s, subs) => ({
  ...s,
  subs: subs.map(([key, icon]) => sub(s.key, key, icon)),
})

// Manage's sections, grouped: the monitors, the work categories and the
// insights drawn from them. Operations shows the same list.
const MANAGE_GROUPS = [
  { key: 'monitor' },
  { key: 'categories', labelKey: 'project.console.groups.categories' },
  { key: 'reporting', labelKey: 'project.console.groups.insights' },
]

const MANAGE_SECTIONS = [
  section('overview', 'pi-cloud', 'green', 'monitor'),
  section('board', 'pi-th-large', 'indigo', 'monitor'),
  section('activity', 'pi-history', 'purple', 'monitor'),
  section('incidents', 'pi-exclamation-triangle', 'red', 'categories'),
  section('features', 'pi-sparkles', 'blue', 'categories'),
  section('privacy', 'pi-shield', 'purple', 'categories'),
  section('tasks', 'pi-check-square', 'green', 'categories'),
  section('reviews', 'pi-refresh', 'orange', 'categories'),
  section('reports', 'pi-chart-bar', 'blue', 'reporting'),
  section('backlog', 'pi-th-large', 'amber', 'reporting'),
]

export const STAGES = [
  {
    key: 'setup',
    labelKey: 'project.console.stages.setup',
    icon: 'pi pi-shield',
    hue: 'green',
    nav: 'steps',
    sections: [
      section('members', 'pi-id-card', 'purple'),
      section('gates', 'pi-check-circle', 'green'),
      section('auth', 'pi-key', 'blue'),
      section('encryption', 'pi-lock', 'teal'),
      section('aiProviders', 'pi-sparkles', 'indigo'),
      section('infraProviders', 'pi-server', 'orange'),
      section('clients', 'pi-briefcase', 'blue'),
      section('cdn', 'pi-globe', 'teal'),
      section('connections', 'pi-link', 'emerald'),
      section('history', 'pi-history', 'gray'),
    ],
  },
  {
    key: 'context',
    labelKey: 'project.console.stages.context',
    icon: 'pi pi-file',
    hue: 'blue',
    nav: 'steps',
    sections: [
      section('policies', 'pi-file', 'blue'),
      section('sensitiveData', 'pi-eye-slash', 'teal'),
      section('riskScenarios', 'pi-exclamation-triangle', 'red'),
    ],
  },
  {
    key: 'build',
    labelKey: 'project.console.stages.build',
    icon: 'pi pi-wrench',
    hue: 'teal',
    nav: 'steps',
    sections: [
      section('dataLayer', 'pi-database', 'indigo'),
      section('connections', 'pi-link', 'teal'),
      withSubs(section('automations', 'pi-bolt', 'orange'), [
        ['taq', 'pi-list-check'],
        ['workflow', 'pi-sitemap'],
      ]),
      section('agents', 'pi-sparkles', 'violet'),
      section('chatbots', 'pi-comments', 'red'),
      section('pages', 'pi-th-large', 'blue'),
      section('roles', 'pi-id-card', 'purple'),
      section('permissions', 'pi-lock', 'slate'),
      section('users', 'pi-user', 'emerald'),
      section('customApp', 'pi-window-maximize', 'teal'),
      section('guide', 'pi-book', 'gray'),
    ],
  },
  {
    key: 'govern',
    labelKey: 'project.console.stages.govern',
    icon: 'pi pi-verified',
    hue: 'indigo',
    nav: 'steps',
    sections: [
      section('foundation', 'pi-clone', 'indigo'),
      section('dataGovernance', 'pi-eye-slash', 'teal'),
      section('dpia', 'pi-clipboard', 'teal'),
      section('aiSystems', 'pi-microchip', 'violet'),
      section('riskScenarios', 'pi-exclamation-triangle', 'red'),
      section('runtimeEnforcement', 'pi-ban', 'rose'),
      section('monitoringRules', 'pi-wave-pulse', 'blue'),
      section('residualRisk', 'pi-calculator', 'amber'),
    ],
  },
  {
    key: 'manage',
    labelKey: 'project.console.stages.manage',
    icon: 'pi pi-chart-line',
    hue: 'emerald',
    nav: 'groups',
    groups: MANAGE_GROUPS,
    sections: MANAGE_SECTIONS,
  },
  {
    key: 'comply',
    labelKey: 'project.console.stages.comply',
    icon: 'pi pi-list-check',
    hue: 'rose',
    nav: 'steps',
    sections: [
      section('euAiAct', 'pi-building-columns', 'blue'),
      section('iso42001', 'pi-verified', 'teal'),
      section('uk', 'pi-building', 'rose'),
      section('gdpr', 'pi-shield', 'purple'),
    ],
  },
]

// Reached from the stage bar's trailing button, outside the six-step sequence.
export const PUBLISH = {
  key: 'publish',
  labelKey: 'project.console.publish',
  icon: 'pi pi-send',
  hue: 'blue',
  nav: 'steps',
  sections: [
    section('publish', 'pi-send', 'blue'),
    section('environments', 'pi-clone', 'indigo'),
    section('rollback', 'pi-undo', 'slate'),
  ],
}

export const CHANGELOG = {
  key: 'changelog',
  labelKey: 'project.console.changelog',
  icon: 'pi pi-history',
  hue: 'slate',
  nav: 'steps',
  sections: [section('changelog', 'pi-history', 'slate')],
}

// The operations view of the live version, or of the draft while nothing is
// live: Manage's sections with no stage bar.
export const OPERATIONS = {
  key: 'operations',
  labelKey: 'project.console.topbar.operations',
  icon: 'pi pi-gauge',
  hue: 'emerald',
  nav: 'groups',
  groups: MANAGE_GROUPS,
  sections: MANAGE_SECTIONS,
}

const OUTSIDE = [PUBLISH, CHANGELOG, OPERATIONS]

export const stageByKey = key =>
  STAGES.find(s => s.key === key) || OUTSIDE.find(s => s.key === key) || null

export const stageIndex = key => STAGES.findIndex(s => s.key === key)

// The sub-item of `section` named `key`, else its first; null when it has none.
export const subOf = (section, key) =>
  section?.subs?.length ? section.subs.find(s => s.key === key) || section.subs[0] : null
