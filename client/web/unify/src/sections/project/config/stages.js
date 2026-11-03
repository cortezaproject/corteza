// The six stages of a project, in order, each with its section list. Source of
// truth for the stage bar and the section nav. `nav` picks how a stage's
// sections are listed: `steps` (numbered, in order, under the stage's
// `groups` headings when it has them) or `groups` (grouped, with counts). `hue` names a palette entry; label keys resolve under
// `project.console`. A section with `subs` lists them under itself while it
// is the current one; the first is shown when none is picked.
import { resourceKind } from '@planetcrust/human-vue'

const section = (key, icon, hue, group) => ({
  key,
  labelKey: `project.console.sections.${key}`,
  leadKey: `project.console.leads.${key}`,
  icon: `pi ${icon}`,
  hue,
  ...(group ? { group } : {}),
})

// A section that is not built yet: the nav marks it, and it opens its
// placeholder. Set by hand.
const unbuilt = s => ({ ...s, unbuilt: true })

// A section holding one kind of resource, in that kind's icon and hue.
const kindSection = (key, type, group) => {
  const { icon, hue } = resourceKind(type)
  return section(key, icon.replace(/^pi /, ''), hue, group)
}

const sub = (section, key, icon) => ({
  key,
  labelKey: `project.console.subs.${section}.${key}`,
  leadKey: `project.console.subLeads.${section}.${key}`,
  icon: `pi ${icon}`,
})

// `s` with sub-items, each [key, icon].
export const withSubs = (s, subs) => ({
  ...s,
  subs: subs.map(([key, icon]) => sub(s.key, key, icon)),
})

// `s` named in the section menu by its own label, not its section label, and
// given `type`, drawn there in that kind's icon and hue.
const navLabel = (s, type) => {
  const look = type ? resourceKind(type) : null
  return {
    ...s,
    navLabelKey: `project.console.navLabels.${s.key}`,
    ...(look ? { navIcon: look.icon, navHue: look.hue } : {}),
  }
}

// Build's steps, under headings: what the application holds and does, the
// interfaces its end-users get, and its guides.
const BUILD_GROUPS = [
  { key: 'backend', labelKey: 'project.console.groups.backend' },
  { key: 'interface', labelKey: 'project.console.groups.interface' },
  { key: 'guides', labelKey: 'project.console.groups.guides' },
]

// Manage and the Service Desk share one sidebar: the work views, then each
// category as a heading over the design's queues, then the desk's settings,
// then the event log, each under its own heading.
// A work view (`view`) lists across categories, so it is no area of the role
// matrix and is read whenever a category is. Requests carry no queue yet, so
// each of a category's queues lists the whole category; the first is shown
// when none is picked.
const MANAGE_GROUPS = [
  { key: 'work', labelKey: 'project.console.groups.work' },
  { key: 'categories', queues: true },
  { key: 'settings', labelKey: 'project.console.groups.settings' },
  { key: 'log', labelKey: 'project.console.groups.log' },
]

const deskView = (key, icon, hue, group = 'work') => ({
  ...section(key, icon, hue, group),
  view: true,
})

// The design's queues under each category, each [key, icon].
export const QUEUES = {
  approvals: [['gateApprovals', 'pi-check-circle']],
  incidents: [
    ['firstLine', 'pi-headphones'],
    ['aiBehaviour', 'pi-sparkles'],
    ['problems', 'pi-search'],
  ],
  features: [['featureRequests', 'pi-lightbulb']],
  privacy: [
    ['subjectAccess', 'pi-user'],
    ['erasure', 'pi-eraser'],
    ['breach', 'pi-exclamation-circle'],
  ],
  tasks: [['operationalTasks', 'pi-check-square']],
  reviews: [
    ['oversightReviews', 'pi-eye'],
    ['postIncidentReviews', 'pi-history'],
  ],
  backlog: [
    ['correctiveActions', 'pi-wrench'],
    ['fixes', 'pi-code'],
    ['workItems', 'pi-list'],
  ],
}

const category = (key, icon, hue) => withSubs(section(key, icon, hue, 'categories'), QUEUES[key])

const MANAGE_SECTIONS = [
  deskView('my', 'pi-inbox', 'slate'),
  deskView('watching', 'pi-eye', 'teal'),
  unbuilt(deskView('triage', 'pi-sparkles', 'purple')),
  deskView('nearBreach', 'pi-stopwatch', 'amber'),
  deskView('major', 'pi-megaphone', 'red'),
  deskView('board', 'pi-objects-column', 'blue'),
  // Shown to whoever may change the desk settings.
  { ...deskView('overview', 'pi-gauge', 'teal'), deskOnly: true, settingsOnly: true },
  // Gate requests are signed, not tested, so they are worked only in the
  // Service Desk; the project's roles still say who reads them.
  { ...category('approvals', 'pi-check-circle', 'green'), deskOnly: true },
  category('incidents', 'pi-exclamation-triangle', 'red'),
  category('features', 'pi-lightbulb', 'blue'),
  category('privacy', 'pi-shield', 'purple'),
  category('tasks', 'pi-check-square', 'green'),
  category('reviews', 'pi-refresh', 'orange'),
  category('backlog', 'pi-list', 'amber'),
  { ...deskView('deskSettings', 'pi-cog', 'slate', 'settings'), deskOnly: true },
  section('eventLog', 'pi-history', 'slate', 'log'),
]

// A queue's key as a request stores it: 'firstLine' is 'first_line'.
export const queueValue = key => key.replace(/[A-Z]/g, c => `_${c.toLowerCase()}`)

// The queues a category's requests are worked in, each with its stored value.
export const queuesOf = section =>
  (QUEUES[section] || []).map(([key]) => ({
    key,
    value: queueValue(key),
    labelKey: `project.console.subs.${section}.${key}`,
  }))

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
      kindSection('aiProviders', 'system:llm-provider'),
      section('infraProviders', 'pi-server', 'orange'),
      section('cdn', 'pi-globe', 'teal'),
      section('labels', 'pi-tag', 'violet'),
      kindSection('connections', 'system:connection'),
      unbuilt(section('history', 'pi-history', 'gray')),
    ],
  },
  {
    key: 'context',
    labelKey: 'project.console.stages.context',
    icon: 'pi pi-file',
    hue: 'blue',
    nav: 'steps',
    sections: [
      kindSection('policies', 'system:project-policy'),
      kindSection('sensitiveData', 'system:project-sensitive-data'),
      kindSection('riskScenarios', 'system:project-fria-scenario'),
      kindSection('privacyNotice', 'system:project-privacy-notice'),
    ],
  },
  {
    key: 'build',
    labelKey: 'project.console.stages.build',
    icon: 'pi pi-wrench',
    hue: 'teal',
    nav: 'steps',
    groups: BUILD_GROUPS,
    sections: [
      kindSection('dataLayer', 'compose:module', 'backend'),
      kindSection('connections', 'system:connection', 'backend'),
      kindSection('automations', 'automation:ng-automation', 'backend'),
      kindSection('agents', 'system:agent', 'backend'),
      kindSection('roles', 'system:role', 'backend'),
      section('permissions', 'pi-lock', 'slate', 'backend'),
      kindSection('users', 'system:user', 'backend'),
      kindSection('clients', 'system:auth-client', 'backend'),
      navLabel(kindSection('pages', 'compose:page', 'interface'), 'compose:namespace'),
      kindSection('customApp', 'system:application', 'interface'),
      kindSection('chatbots', 'system:chatbot', 'interface'),
      section('externalForms', 'pi-list', 'orange', 'interface'),
      section('pwa', 'pi-mobile', 'blue', 'interface'),
      unbuilt(section('other', 'pi-ellipsis-h', 'gray', 'interface')),
      unbuilt(section('guide', 'pi-book', 'gray', 'guides')),
    ],
  },
  {
    key: 'govern',
    labelKey: 'project.console.stages.govern',
    icon: 'pi pi-verified',
    hue: 'indigo',
    nav: 'steps',
    sections: [
      kindSection('sensitiveData', 'system:project-sensitive-data'),
      kindSection('dpia', 'system:project-dpia'),
      kindSection('privacyNotice', 'system:project-privacy-notice'),
      kindSection('knowledgeBases', 'system:knowledge-base'),
      kindSection('aiSystems', 'system:project-ai-system'),
      kindSection('riskScenarios', 'system:project-fria-scenario'),
      kindSection('runtimeEnforcement', 'system:project-runtime-enforcement'),
      kindSection('monitoringRules', 'system:project-monitoring-rule'),
      unbuilt(section('residualRisk', 'pi-calculator', 'amber')),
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
      unbuilt(section('euAiAct', 'pi-building-columns', 'blue')),
      unbuilt(section('iso42001', 'pi-verified', 'teal')),
      unbuilt(section('uk', 'pi-building', 'rose')),
      unbuilt(section('gdpr', 'pi-shield', 'purple')),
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
    unbuilt(section('environments', 'pi-clone', 'indigo')),
    unbuilt(section('rollback', 'pi-undo', 'slate')),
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

// The Service Desk: Manage's sidebar over the live requests of every project
// the viewer may see.
export const DESK = {
  key: 'desk',
  labelKey: 'project.console.desk.title',
  icon: 'pi pi-inbox',
  hue: 'emerald',
  nav: 'groups',
  groups: MANAGE_GROUPS,
  sections: MANAGE_SECTIONS,
}

const OUTSIDE = [PUBLISH, CHANGELOG]

export const stageByKey = key =>
  STAGES.find(s => s.key === key) || OUTSIDE.find(s => s.key === key) || null

export const stageIndex = key => STAGES.findIndex(s => s.key === key)

// The matrix area a stage's section is read through, "<stage>.<section>";
// the Service Desk shows Manage's sections.
export const sectionAreaOf = (stage, section) =>
  `${stage?.key === DESK.key ? 'manage' : stage?.key}.${section?.key}`

// Whether `reads`, asked by area, allows `section` of `stage`; Publish and the
// change log are not in the matrix and are always read, a work view whenever
// one of its stage's sections is.
export const readsSectionOf = (stage, section, reads) =>
  stage === PUBLISH ||
  stage === CHANGELOG ||
  (section?.view
    ? stage.sections.some(s => !s.view && reads(sectionAreaOf(stage, s)))
    : reads(sectionAreaOf(stage, section)))

// `stage` with only the sections `reads` allows, those of the Service Desk
// alone kept to it; Publish and the change log keep theirs.
export const readableStage = (stage, reads) =>
  !stage || stage === PUBLISH || stage === CHANGELOG
    ? stage
    : {
        ...stage,
        sections: stage.sections.filter(
          s => (!s.deskOnly || stage === DESK) && readsSectionOf(stage, s, reads),
        ),
      }

// Sections that moved, by the one that now holds what they did.
const RETIRED = { govern: { dataGovernance: 'knowledgeBases' } }

// Sections that moved to another stage, by [stage, section] they are now.
const MOVED = { setup: { clients: ['build', 'clients'] } }

export const movedSection = (stageKey, key) => MOVED[stageKey]?.[key] || null

// The section an unknown `key` of `stage` lands on: its heir when it moved,
// else the stage's first.
export const landingSection = (stage, key) =>
  RETIRED[stage?.key]?.[key] || stage?.sections[0]?.key || ''

// The sub-item of `section` named `key`, else its first; null when it has none.
export const subOf = (section, key) =>
  section?.subs?.length ? section.subs.find(s => s.key === key) || section.subs[0] : null
