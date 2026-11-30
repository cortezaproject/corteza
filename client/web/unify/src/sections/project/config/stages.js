// The six stages of a project, in order, each with its section list. Source of
// truth for the stage bar and the section nav. `nav` picks how a stage's
// sections are listed: `steps` (numbered, in order, under the stage's
// `groups` headings when it has them) or `groups` (grouped, with counts).
// `hue` names a palette entry; label keys resolve under `project.console`. A section with `subs` lists them under itself while it
// is the current one; the first is shown when none is picked.
import { CONCERN_HUES, resourceKind } from '@planetcrust/human-vue'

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

// A section holding one kind of resource, in that kind's icon and hue
// (resourceKinds), under any heading.
const kindSection = (key, type, group) => {
  const { icon, hue } = resourceKind(type)
  return { ...section(key, icon.replace(/^pi /, ''), hue, group), kind: type }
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
// given `type`, drawn there in that kind's icon.
const navLabel = (s, type) => ({
  ...s,
  navLabelKey: `project.console.navLabels.${s.key}`,
  ...(type ? { navIcon: resourceKind(type).icon } : {}),
})

// A stage heading and the concern it is about; a section under it that holds
// no kind of resource is drawn in that concern's hue (CONCERN_HUES).
const heading = (key, concern) => ({ key, labelKey: `project.console.groups.${key}`, concern })

// A stage's steps under its headings, from [heading key, sections] pairs.
const headed = (groups, lists) =>
  lists.flatMap(([key, sections]) => {
    const hue = CONCERN_HUES[groups.find(g => g.key === key).concern]
    return sections.map(s => ({ ...s, group: key, hue: s.kind ? s.hue : hue }))
  })

const SETUP_GROUPS = [
  heading('overview', 'housekeeping'),
  heading('access', 'access'),
  heading('ai', 'ai'),
  heading('providers', 'providers'),
  heading('housekeeping', 'housekeeping'),
]

const CONTEXT_GROUPS = [
  heading('rules', 'rules'),
  heading('privacy', 'privacy'),
  heading('risk', 'risk'),
]

const BUILD_GROUPS = [
  heading('data', 'data'),
  heading('automation', 'automation'),
  heading('ai', 'ai'),
  heading('access', 'access'),
  heading('interface', 'interface'),
  heading('guides', 'housekeeping'),
]

const GOVERN_GROUPS = [
  heading('privacy', 'privacy'),
  heading('ai', 'ai'),
  heading('riskControls', 'risk'),
]

const COMPLY_GROUPS = [heading('frameworks', 'rules')]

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
    ['complaints', 'pi-comments'],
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
  deskView('my', 'pi-star', 'slate'),
  deskView('watching', 'pi-eye', 'teal'),
  // What awaits triage is a state, so its count is in the view's hue.
  { ...deskView('triage', 'pi-sparkles', 'purple'), countTone: 'purple' },
  deskView('nearBreach', 'pi-stopwatch', 'amber'),
  deskView('major', 'pi-megaphone', 'red'),
  deskView('board', 'pi-clone', 'blue'),
  // Shown to whoever may change the desk settings.
  { ...deskView('overview', 'pi-chart-pie', 'teal'), deskOnly: true, settingsOnly: true },
  // Gate requests are signed, not tested, so they are worked only in the
  // Service Desk; the project's roles still say who reads them.
  { ...category('approvals', 'pi-check-circle', 'green'), deskOnly: true },
  category('incidents', 'pi-exclamation-triangle', 'red'),
  category('features', 'pi-lightbulb', 'blue'),
  category('privacy', 'pi-shield', CONCERN_HUES.privacy),
  category('tasks', 'pi-check-square', 'green'),
  category('reviews', 'pi-refresh', 'orange'),
  category('backlog', 'pi-list', 'amber'),
  { ...deskView('deskSettings', 'pi-cog', 'slate', 'settings'), deskOnly: true },
  kindSection('eventLog', 'console:action-log', 'log'),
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
    icon: 'pi pi-sliders-v',
    hue: 'green',
    nav: 'steps',
    groups: SETUP_GROUPS,
    sections: headed(SETUP_GROUPS, [
      ['overview', [kindSection('summary', 'system:project')]],
      [
        'access',
        [
          section('members', 'pi-address-book'),
          kindSection('gates', 'console:gate'),
          kindSection('auth', 'system:auth'),
          section('encryption', 'pi-lock'),
        ],
      ],
      ['ai', [kindSection('aiProviders', 'system:llm-provider')]],
      [
        'providers',
        [
          kindSection('infraProviders', 'console:infra-provider'),
          kindSection('cdn', 'system:project-cdn'),
          kindSection('connections', 'system:connection'),
        ],
      ],
      [
        'housekeeping',
        [
          kindSection('labels', 'system:label-definition'),
          kindSection('history', 'console:mcp-history'),
        ],
      ],
    ]),
  },
  {
    key: 'context',
    labelKey: 'project.console.stages.context',
    icon: 'pi pi-file',
    hue: 'blue',
    nav: 'steps',
    groups: CONTEXT_GROUPS,
    sections: headed(CONTEXT_GROUPS, [
      ['rules', [kindSection('policies', 'system:project-policy')]],
      [
        'privacy',
        [
          kindSection('sensitiveData', 'system:project-sensitive-data'),
          kindSection('privacyNotice', 'system:project-privacy-notice'),
        ],
      ],
      ['risk', [kindSection('riskScenarios', 'system:project-fria-scenario')]],
    ]),
  },
  {
    key: 'build',
    labelKey: 'project.console.stages.build',
    icon: 'pi pi-wrench',
    hue: 'teal',
    nav: 'steps',
    groups: BUILD_GROUPS,
    sections: headed(BUILD_GROUPS, [
      [
        'data',
        [
          kindSection('dataLayer', 'compose:module'),
          kindSection('connections', 'system:connection'),
        ],
      ],
      ['automation', [kindSection('automations', 'automation:ng-automation')]],
      ['ai', [kindSection('agents', 'system:agent')]],
      [
        'access',
        [
          kindSection('roles', 'system:role'),
          kindSection('permissions', 'console:permissions'),
          kindSection('users', 'system:user'),
          kindSection('userGroups', 'system:user-group'),
          kindSection('clients', 'system:auth-client'),
        ],
      ],
      [
        'interface',
        [
          navLabel(kindSection('pages', 'compose:page'), 'compose:namespace'),
          kindSection('customApp', 'system:application'),
          kindSection('chatbots', 'system:chatbot'),
          kindSection('externalForms', 'system:project-external-form'),
          kindSection('pwa', 'system:project-pwa'),
        ],
      ],
      ['guides', [unbuilt(section('guide', 'pi-question-circle'))]],
    ]),
  },
  {
    key: 'govern',
    labelKey: 'project.console.stages.govern',
    icon: 'pi pi-verified',
    hue: 'indigo',
    nav: 'steps',
    groups: GOVERN_GROUPS,
    sections: headed(GOVERN_GROUPS, [
      [
        'privacy',
        [
          kindSection('sensitiveData', 'system:project-sensitive-data'),
          kindSection('dpia', 'system:project-dpia'),
          kindSection('privacyNotice', 'system:project-privacy-notice'),
        ],
      ],
      [
        'ai',
        [
          kindSection('knowledgeBases', 'system:knowledge-base'),
          kindSection('aiSystems', 'system:project-ai-system'),
        ],
      ],
      [
        'riskControls',
        [
          kindSection('riskScenarios', 'system:project-fria-scenario'),
          kindSection('runtimeEnforcement', 'system:project-runtime-enforcement'),
          kindSection('monitoringRules', 'system:project-monitoring-rule'),
          unbuilt(section('residualRisk', 'pi-calculator')),
        ],
      ],
    ]),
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
    groups: COMPLY_GROUPS,
    sections: headed(COMPLY_GROUPS, [
      [
        'frameworks',
        [
          section('euAiAct', 'pi-building-columns'),
          section('iso42001', 'pi-verified'),
          section('gdpr', 'pi-shield'),
          section('nistAiRmf', 'pi-compass'),
        ],
      ],
    ]),
  },
]

// Reached from the stage bar's trailing button, outside the six-step sequence.
export const PUBLISH = {
  key: 'publish',
  labelKey: 'project.console.publish',
  icon: 'pi pi-send',
  hue: 'blue',
  nav: 'steps',
  sections: [section('publish', 'pi-send', 'blue')],
}

export const CHANGELOG = {
  key: 'changelog',
  labelKey: 'project.console.changelog',
  icon: 'pi pi-calendar-clock',
  hue: 'slate',
  nav: 'steps',
  sections: [section('changelog', 'pi-calendar-clock', 'slate')],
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

// A stage's Sign-off: the stage's own approval gate and the gates on its
// sections, under its own heading after the stage's sections. It is a view
// over the stage, read whenever one of its sections is, and listed while the
// stage carries a gate.
export const SIGNOFF = {
  ...section('signoff', 'pi-check-circle', 'emerald', 'signoff'),
  view: true,
}

const SIGNOFF_GROUP = { key: 'signoff', labelKey: 'project.console.groups.signoff' }

const isStage = stage => !!stage && STAGES.some(s => s.key === stage.key)

// `stage` with its Sign-off listed after its sections when `gated` and it
// shows any section.
export const withSignoff = (stage, gated) =>
  gated && isStage(stage) && stage.sections.length
    ? {
        ...stage,
        groups: [...(stage.groups || []), SIGNOFF_GROUP],
        sections: [...stage.sections, SIGNOFF],
      }
    : stage

// Whether `stage` is a page of one section, shown without a section menu.
export const soloStage = stage => stage?.sections?.length === 1

export const stageByKey = key =>
  STAGES.find(s => s.key === key) || OUTSIDE.find(s => s.key === key) || null

// The section of `stage` a route names by `key`: a page of one section is its
// only one, named by no key; any other stage's by its key, its Sign-off
// included whether or not the nav lists it yet.
export const sectionOf = (stage, key) =>
  soloStage(stage)
    ? key
      ? null
      : stage.sections[0]
    : stage?.sections.find(s => s.key === key) ||
      (key === SIGNOFF.key && isStage(stage) ? SIGNOFF : null)

// The route's section param for section `key` of the stage keyed `stageKey`;
// a page of one section takes none.
export const sectionParam = (stageKey, key) =>
  soloStage(stageByKey(stageKey)) ? undefined : key || undefined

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

// What a section's pane header shows, as its menu row names it: a category of
// queues as the queue open (`sub`, else its first), any other section by its
// menu icon and label.
export const paneLook = (section, sub) => {
  const queue = MANAGE_GROUPS.some(g => g.queues && g.key === section?.group)
    ? subOf(section, sub)
    : null
  if (queue) return { icon: queue.icon, labelKey: queue.labelKey, leadKey: queue.leadKey }
  return {
    icon: section?.navIcon || section?.icon || '',
    labelKey: section?.navLabelKey || section?.labelKey || '',
    leadKey: section?.leadKey || '',
  }
}
