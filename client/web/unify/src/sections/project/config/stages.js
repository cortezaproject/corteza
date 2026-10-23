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

// A section holding one kind of resource, in that kind's icon and hue.
const kindSection = (key, type, group) => {
  const { icon, hue } = resourceKind(type)
  return section(key, icon.replace(/^pi /, ''), hue, group)
}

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

// `s` named in the section menu by its own label, not its section label.
const navLabel = s => ({ ...s, navLabelKey: `project.console.navLabels.${s.key}` })

// Build's steps, under headings: what the application holds and does, the
// interfaces its end-users get, and its guides.
const BUILD_GROUPS = [
  { key: 'backend', labelKey: 'project.console.groups.backend' },
  { key: 'interface', labelKey: 'project.console.groups.interface' },
  { key: 'guides', labelKey: 'project.console.groups.guides' },
]

// Manage is the service desk: its work views, then the categories requests
// are filed under; one without a body shows its placeholder. A work view (`view`) lists across categories, so it is no
// area of the role matrix and is read whenever a category is. Operations shows
// the same list.
const MANAGE_GROUPS = [
  { key: 'work', labelKey: 'project.console.groups.work' },
  { key: 'categories', labelKey: 'project.console.groups.categories' },
]

const deskView = (key, icon, hue) => ({ ...section(key, icon, hue, 'work'), view: true })

const MANAGE_SECTIONS = [
  deskView('my', 'pi-inbox', 'slate'),
  deskView('watching', 'pi-eye', 'teal'),
  deskView('triage', 'pi-sparkles', 'purple'),
  deskView('nearBreach', 'pi-stopwatch', 'amber'),
  deskView('major', 'pi-megaphone', 'red'),
  deskView('board', 'pi-objects-column', 'blue'),
  deskView('overview', 'pi-gauge', 'teal'),
  section('approvals', 'pi-check-circle', 'green', 'categories'),
  section('incidents', 'pi-exclamation-triangle', 'red', 'categories'),
  section('features', 'pi-lightbulb', 'blue', 'categories'),
  section('privacy', 'pi-shield', 'purple', 'categories'),
  section('tasks', 'pi-check-square', 'green', 'categories'),
  section('reviews', 'pi-refresh', 'orange', 'categories'),
  section('backlog', 'pi-th-large', 'amber', 'categories'),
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
      kindSection('aiProviders', 'system:llm-provider'),
      section('infraProviders', 'pi-server', 'orange'),
      kindSection('clients', 'system:auth-client'),
      section('cdn', 'pi-globe', 'teal'),
      kindSection('connections', 'system:connection'),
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
      kindSection('policies', 'system:project-policy'),
      kindSection('sensitiveData', 'system:project-sensitive-data'),
      kindSection('riskScenarios', 'system:project-fria-scenario'),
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
      navLabel(kindSection('pages', 'compose:page', 'interface')),
      kindSection('customApp', 'system:application', 'interface'),
      kindSection('chatbots', 'system:chatbot', 'interface'),
      section('externalForms', 'pi-list', 'orange', 'interface'),
      section('pwa', 'pi-mobile', 'blue', 'interface'),
      section('other', 'pi-ellipsis-h', 'gray', 'interface'),
      section('guide', 'pi-book', 'gray', 'guides'),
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
      kindSection('knowledgeBases', 'system:knowledge-base'),
      kindSection('aiSystems', 'system:project-ai-system'),
      kindSection('riskScenarios', 'system:project-fria-scenario'),
      kindSection('runtimeEnforcement', 'system:project-runtime-enforcement'),
      kindSection('monitoringRules', 'system:project-monitoring-rule'),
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

// The matrix area a stage's section is read through, "<stage>.<section>";
// Operations shows Manage's sections.
export const sectionAreaOf = (stage, section) =>
  `${stage?.key === OPERATIONS.key ? 'manage' : stage?.key}.${section?.key}`

// Whether `reads`, asked by area, allows `section` of `stage`; Publish and the
// change log are not in the matrix and are always read, a work view whenever
// one of its stage's sections is.
export const readsSectionOf = (stage, section, reads) =>
  stage === PUBLISH ||
  stage === CHANGELOG ||
  (section?.view
    ? stage.sections.some(s => !s.view && reads(sectionAreaOf(stage, s)))
    : reads(sectionAreaOf(stage, section)))

// `stage` with only the sections `reads` allows; Publish and the change log
// keep theirs.
export const readableStage = (stage, reads) =>
  !stage || stage === PUBLISH || stage === CHANGELOG
    ? stage
    : { ...stage, sections: stage.sections.filter(s => readsSectionOf(stage, s, reads)) }

// Sections that moved, by the one that now holds what they did.
const RETIRED = { govern: { dataGovernance: 'knowledgeBases' } }

// The section an unknown `key` of `stage` lands on: its heir when it moved,
// else the stage's first.
export const landingSection = (stage, key) =>
  RETIRED[stage?.key]?.[key] || stage?.sections[0]?.key || ''

// The sub-item of `section` named `key`, else its first; null when it has none.
export const subOf = (section, key) =>
  section?.subs?.length ? section.subs.find(s => s.key === key) || section.subs[0] : null
