// Manage requests: mapping between an API row and the request a Manage
// section lists and works. Labels resolve under `project.console.requests`.

import { LEVELS, slaFromApi } from './sla'

// The request type each Manage section lists.
export const SECTION_TYPES = {
  incidents: 'incident',
  features: 'feature_request',
  privacy: 'privacy_request',
  tasks: 'task',
  reviews: 'review',
  backlog: 'issue_backlog',
}

// The Manage section a request type is listed in.
export const typeSection = type =>
  Object.keys(SECTION_TYPES).find(k => SECTION_TYPES[k] === type) || ''

// The statuses in the order a request moves through them; the first five are
// open.
export const STATUSES = [
  'new',
  'assigned',
  'in_progress',
  'waiting_customer',
  'waiting_third_party',
  'resolved',
  'closed',
]
export const OPEN_STATUSES = STATUSES.slice(0, 5)

export const PRIORITIES = ['critical', 'high', 'medium', 'low']
export const SOURCES = [
  'desk',
  'portal',
  'api',
  'email',
  'monitoring',
  'automation',
  'agent',
  'import',
]

// The request types a person asks for, which a request logged at the desk
// records who asked and how it came in.
export const INTAKE_TYPES = ['incident', 'feature_request', 'privacy_request']

// The CPill tone of each priority and status.
export const PRIORITY_TONE = {
  critical: 'negative',
  high: 'orange',
  medium: 'attention',
  low: 'neutral',
}
export const STATUS_TONE = {
  new: 'info',
  assigned: 'violet',
  in_progress: 'attention',
  waiting_customer: 'neutral',
  waiting_third_party: 'neutral',
  resolved: 'positive',
  closed: 'neutral',
}

// By type, the canonical fields it adds to the envelope, in the groups the
// ticket shows them; `options` restrict a field, `kind` says how a free one
// is typed (`text`, `longtext`, `datetime`), and `advanced` groups are folded
// until opened.
export const FIELD_GROUPS = {
  incident: [
    {
      key: 'classification',
      fields: [
        {
          key: 'incident_category',
          options: [
            'availability',
            'data_quality',
            'safety',
            'security',
            'privacy',
            'bias_or_discrimination',
            'oversight',
            'transparency',
          ],
        },
        { key: 'service_or_component', kind: 'text' },
        { key: 'environment', options: ['production', 'staging', 'development'] },
        { key: 'severity', options: ['critical_serious', 'major', 'minor', 'cosmetic'] },
      ],
    },
    {
      key: 'detection',
      advanced: true,
      fields: [
        {
          key: 'detection_method',
          options: ['monitoring_rule', 'user_report', 'agent', 'manual_review', 'third_party'],
        },
        { key: 'detected_at', kind: 'datetime' },
      ],
    },
    {
      key: 'scope',
      advanced: true,
      fields: [
        { key: 'affected_users', kind: 'text' },
        { key: 'affected_data_categories', kind: 'text' },
      ],
    },
  ],
  feature_request: [
    {
      key: 'productContext',
      fields: [
        {
          key: 'category',
          options: [
            'safeguard',
            'oversight_control',
            'logging_and_audit',
            'reporting',
            'data_quality',
            'user_experience',
            'other',
          ],
        },
        {
          key: 'product_area',
          options: [
            'pages',
            'modules',
            'agents',
            'chatbots',
            'automations',
            'reporting',
            'platform',
          ],
        },
        { key: 'component', kind: 'text' },
      ],
    },
    {
      key: 'discovery',
      fields: [
        { key: 'problem_statement', kind: 'longtext' },
        { key: 'desired_outcome', kind: 'longtext' },
      ],
    },
    {
      key: 'demand',
      advanced: true,
      fields: [
        { key: 'affected_user_roles', kind: 'text' },
        {
          key: 'business_value',
          options: [
            'risk_reduction',
            'compliance_obligation',
            'user_experience',
            'revenue_or_retention',
            'efficiency',
          ],
        },
      ],
    },
    {
      key: 'delivery',
      advanced: true,
      fields: [
        { key: 'acceptance_criteria', kind: 'longtext' },
        { key: 'target_release', kind: 'text' },
      ],
    },
    {
      key: 'governance',
      fields: [{ key: 'ai_governance_implications', kind: 'text' }],
    },
  ],
  task: [
    {
      key: 'work',
      fields: [
        {
          key: 'task_type',
          options: [
            'investigation',
            'remediation',
            'verification',
            'documentation',
            'communication',
          ],
        },
        { key: 'objective', kind: 'text' },
        { key: 'instructions', kind: 'longtext' },
      ],
    },
    {
      key: 'planning',
      advanced: true,
      fields: [
        { key: 'start_at', kind: 'datetime' },
        { key: 'estimated_effort', kind: 'text' },
        { key: 'acceptance_criteria', kind: 'longtext' },
      ],
    },
    {
      key: 'governance',
      fields: [{ key: 'approval_required', options: ['not_required', 'required'] }],
    },
  ],
  privacy_request: [
    {
      key: 'privacyClassification',
      fields: [
        {
          key: 'privacy_request_type',
          options: [
            'access',
            'erasure',
            'rectification',
            'restriction',
            'portability',
            'objection',
            'breach_assessment',
            'complaint',
          ],
        },
        { key: 'legal_regime', options: ['gdpr', 'uk_gdpr', 'eprivacy', 'ccpa_cpra', 'other'] },
        { key: 'legal_basis', kind: 'text' },
      ],
    },
    {
      key: 'dataSubject',
      fields: [
        { key: 'data_subject_name', kind: 'text' },
        { key: 'contact_method', kind: 'text' },
      ],
    },
    {
      key: 'verification',
      advanced: true,
      fields: [
        {
          key: 'identity_verification_status',
          options: ['not_started', 'pending_evidence', 'verified', 'failed'],
        },
      ],
    },
    {
      key: 'legalTiming',
      fields: [
        { key: 'received_at', kind: 'datetime' },
        { key: 'statutory_due_at', kind: 'due' },
        { key: 'extension_told_at', kind: 'datetime' },
        { key: 'extension_reasons', kind: 'text', perRequest: true },
      ],
    },
    {
      key: 'inScope',
      advanced: true,
      fields: [{ key: 'data_categories', kind: 'text' }],
    },
  ],
  review: [
    {
      key: 'reviewDefinition',
      fields: [
        {
          key: 'review_type',
          options: [
            're_evaluate',
            'human_oversight',
            'policy',
            'risk_scenario',
            'model_performance',
            'post_incident',
            'fundamental_rights_impact',
            'data_protection_impact',
            'conformity_assessment',
            'periodic_compliance',
          ],
        },
        {
          key: 'review_subject_type',
          options: ['ai_system', 'risk_scenario', 'policy', 'model', 'incident', 'control'],
        },
        {
          key: 'framework',
          options: ['eu_ai_act', 'iso_42001', 'gdpr', 'nist_ai_rmf', 'internal'],
        },
      ],
    },
    {
      key: 'schedule',
      advanced: true,
      fields: [
        { key: 'review_period_start', kind: 'datetime' },
        { key: 'review_period_end', kind: 'datetime' },
        { key: 'recurrence', options: ['one_off', 'monthly', 'quarterly', 'annually'] },
      ],
    },
    {
      key: 'inScope',
      fields: [
        { key: 'review_scope', kind: 'longtext' },
        { key: 'evidence_requirements', kind: 'longtext' },
      ],
    },
  ],
  issue_backlog: [
    {
      key: 'engineering',
      fields: [
        {
          key: 'issue_type',
          options: ['bug', 'change', 'improvement', 'technical_debt', 'spike'],
        },
        { key: 'component', kind: 'text' },
        { key: 'problem_statement', kind: 'longtext' },
        { key: 'proposed_approach', kind: 'longtext' },
      ],
    },
    {
      key: 'planning',
      fields: [
        {
          key: 'backlog_state',
          options: ['triage', 'ready', 'in_sprint', 'blocked', 'done'],
        },
        { key: 'estimate', kind: 'text' },
        { key: 'target_release', kind: 'text' },
      ],
    },
    {
      key: 'quality',
      advanced: true,
      fields: [
        { key: 'severity', options: ['critical', 'high', 'medium', 'low'] },
        { key: 'definition_of_done', kind: 'longtext' },
      ],
    },
  ],
}

// Whether an incident about system asks the EU AI Act Art. 73 question: one
// about a high-risk or prohibited system, or one not linked to a system or
// about one not yet classified, as a serious incident cannot then be ruled
// out.
export const asksArt73 = system =>
  !system || ['', 'high', 'prohibited'].includes(system.riskClass || '')

// The fields a request answers before it is resolved, in the order they are
// asked, system being the AI system it is about: an incident whether personal
// data was affected, when it is a privacy or security incident or names
// affected data, and whether it is a serious incident under EU AI Act Art. 73
// as asksArt73 says; a breach assessment whether it must be notified under
// GDPR Art. 33; a data subject's request how it was answered (GDPR Art.
// 12(4)). None for other requests.
export const regulatoryChecks = (type, fields = {}, system = null) => {
  if (type === 'incident') {
    const out = []
    if (
      ['privacy', 'security'].includes(fields.incident_category) ||
      (fields.affected_data_categories || '').trim()
    )
      out.push('personal_data_affected')
    if (asksArt73(system)) out.push('serious_incident_art73')
    return out
  }
  if (type === 'privacy_request') {
    if (fields.privacy_request_type === 'breach_assessment') return ['authority_notification_art33']
    if (fields.privacy_request_type !== 'complaint') return ['privacy_outcome']
  }
  return []
}

// A serious incident's Art. 73 cases, by the days its report is due after
// awareness: a widespread infringement or critical infrastructure (Art.
// 73(3)), a death (Art. 73(4)), any other (Art. 73(2)).
export const ART73_CASES = { widespread: 2, death: 10, other: 15 }

// How a data subject's request was answered; anything short of fulfilled
// gives its reasons and tells the person their rights (GDPR Art. 12(4)).
export const PRIVACY_OUTCOMES = ['fulfilled', 'partly_fulfilled', 'refused']

// The follow-up a regulatory answer asks before the request is resolved: a
// serious incident's Art. 73 case. Empty when it asks none.
export const regulatoryFollowUp = (type, fields = {}) =>
  type === 'incident' && fields.serious_incident_art73 === 'yes' ? 'serious_incident_case' : ''

// Whether the request has answered what regulatoryChecks asks before it is
// resolved: a serious incident names its Art. 73 case too, and a request not
// wholly fulfilled its reasons and that the person was told their rights.
export const regulatoryAnswered = (type, fields = {}, system = null) =>
  regulatoryChecks(type, fields, system).every(key => {
    const answer = fields[key]
    if (!answer) return false
    if (key === 'serious_incident_art73' && answer === 'yes') return !!fields.serious_incident_case
    if (key === 'privacy_outcome' && answer !== 'fulfilled')
      return !!(fields.refusal_reasons || '').trim() && fields.rights_told === 'yes'
    return true
  })

// The field that names what kind of request of its type one is.
export const CATEGORY_FIELD = {
  incident: 'incident_category',
  feature_request: 'category',
  task: 'task_type',
  privacy_request: 'privacy_request_type',
  review: 'review_type',
  issue_backlog: 'issue_type',
}

// Whether a template may preset a field: never a moment, a date the clock
// sets or what only one request can say.
const inTemplate = f => !['datetime', 'due'].includes(f.kind) && !f.perRequest

// A type's field groups; for a template, without the fields only a filed
// request can know.
export const fieldGroups = (type, template = false) =>
  (FIELD_GROUPS[type] || [])
    .map(g => (template ? { ...g, fields: g.fields.filter(inTemplate) } : g))
    .filter(g => g.fields.length)

// How many fields the folded groups hold.
export const advancedFieldCount = (type, template = false) =>
  fieldGroups(type, template)
    .filter(g => g.advanced)
    .reduce((n, g) => n + g.fields.length, 0)

export const isOpen = r => OPEN_STATUSES.includes(r.status)
export const isResolved = status => status === 'resolved' || status === 'closed'

const strings = v => (Array.isArray(v) ? v.map(String) : [])
const id = v => (v && v !== '0' ? String(v) : '')

export const blankRequest = (type, revisionID = '') => ({
  id: '',
  ref: '',
  projectID: '',
  test: false,
  type,
  revisionID: String(revisionID || ''),
  versions: [],
  archived: false,
  title: '',
  description: '',
  status: 'new',
  // How many it affects and how soon it must be dealt with; the priority is
  // what the two give through the desk's impact × urgency table.
  impact: 'medium',
  urgency: 'medium',
  priority: 'medium',
  source: 'portal',
  // The intake channel it was received by, and who asked: an end-user of
  // the project, or a name and a way to reach them as typed.
  channel: '',
  requesterID: '',
  requesterName: '',
  requesterContact: '',
  // Left empty, the server routes it when it is raised.
  queue: '',
  assigneeID: '',
  riskScenarioID: '',
  aiSystemID: '',
  ruleID: '',
  firingID: '',
  repeats: 0,
  lastFiredAt: '',
  dueAt: '',
  resolvedAt: '',
  // The service level the server fixed for it (`slaFromApi`), once raised.
  sla: null,
  tags: [],
  fields: {},
  resolution: '',
  canUpdate: true,
  // Filed by a rule, an agent, the API or an automation and not yet
  // confirmed by a person; one raised on the desk is classified as raised.
  untriaged: false,
  // The triage advisor's recommendation (`adviceFromApi`), and why a person
  // triaged it at another priority.
  advice: null,
  triageReason: '',
  createdAt: '',
  updatedAt: '',
  createdBy: '',
})

// The triage advisor's recommendation: queue, impact, urgency, owner, why
// and the priority they gave; or, with `error`, why there is none
// (no_provider, not_permitted, failed, unusable, privacy_off).
export const adviceFromApi = a =>
  a
    ? {
        queue: a.queue || '',
        impact: a.impact || '',
        urgency: a.urgency || '',
        assigneeID: id(a.assigneeID),
        why: a.why || '',
        priority: a.priority || '',
        model: a.model || '',
        at: a.at || '',
        error: a.error || '',
      }
    : null

// Whether advice is a recommendation to accept rather than a reason for none.
export const adviceUsable = a =>
  !!a && !a.error && !!a.queue && LEVELS.includes(a.impact) && LEVELS.includes(a.urgency)

export const requestFromApi = raw => ({
  id: String(raw.requestID),
  ref: raw.ref || '',
  // The chain's root; a test request is one raised on its draft.
  projectID: id(raw.projectID),
  test: !!raw.test,
  type: raw.type || '',
  revisionID: id(raw.revisionID),
  lastRevisionID: id(raw.lastRevisionID),
  versions: strings(raw.versions),
  archived: !!raw.archived,
  title: raw.title || '',
  description: raw.description || '',
  status: raw.status || 'new',
  impact: raw.meta?.impact || 'medium',
  urgency: raw.meta?.urgency || 'medium',
  priority: raw.priority || 'medium',
  source: raw.source || 'portal',
  channel: raw.channel || '',
  requesterID: id(raw.requesterID),
  requesterName: raw.requesterName || '',
  requesterContact: raw.requesterContact || '',
  queue: raw.queue || '',
  assigneeID: id(raw.assigneeID),
  riskScenarioID: id(raw.riskScenarioID),
  aiSystemID: id(raw.aiSystemID),
  ruleID: id(raw.ruleID),
  firingID: id(raw.firingID),
  // The request a backlog item belongs to, and whether it keeps it from
  // being resolved while open.
  parentID: id(raw.parentID),
  blocksParent: !!raw.meta?.blocksParent,
  repeats: Number(raw.meta?.repeats) || 0,
  lastFiredAt: raw.meta?.lastFiredAt || '',
  dueAt: raw.dueAt || '',
  resolvedAt: raw.resolvedAt || '',
  sla: slaFromApi(raw),
  tags: strings(raw.meta?.tags),
  fields: { ...(raw.meta?.fields || {}) },
  resolution: raw.meta?.resolution || '',
  canUpdate: !!raw.canUpdate,
  untriaged: !!raw.untriaged,
  advice: adviceFromApi(raw.meta?.advice),
  triageReason: raw.meta?.triageReason || '',
  createdAt: raw.createdAt || '',
  updatedAt: raw.updatedAt || '',
  createdBy: id(raw.createdBy),
})

// The fields with a value, keyed in a stable order.
export const filledFields = fields =>
  Object.fromEntries(
    Object.entries(fields || {})
      .map(([k, v]) => [k, String(v ?? '').trim()])
      .filter(([, v]) => v)
      .sort(([a], [b]) => a.localeCompare(b)),
  )

// The request body of a raise or an update. Type, version, source, channel
// and who asked go only on a raise; the server keeps them as raised.
export const requestPayload = r => ({
  ...(r.id
    ? {}
    : {
        type: r.type,
        revisionID: r.revisionID || undefined,
        source: r.source,
        channel: r.channel || undefined,
        requesterID: r.requesterID || undefined,
        requesterName: r.requesterID ? undefined : r.requesterName.trim() || undefined,
        requesterContact: r.requesterID ? undefined : r.requesterContact.trim() || undefined,
      }),
  title: r.title.trim(),
  description: r.description,
  status: r.status,
  impact: r.impact,
  urgency: r.urgency,
  queue: r.queue || undefined,
  assigneeID: r.assigneeID || '0',
  riskScenarioID: r.riskScenarioID || '0',
  aiSystemID: r.aiSystemID || '0',
  dueAt: r.dueAt || undefined,
  tags: [...r.tags],
  fields: filledFields(r.fields),
  resolution: r.resolution,
  triaged: !r.untriaged,
  triageReason: r.triageReason?.trim() || undefined,
})

// What a person changes to triage a request: how it is classified, where it
// is worked, who works it and how far it has got.
const TRIAGING = ['impact', 'urgency', 'queue', 'assigneeID', 'status']

// Whether saving draft over saved takes it out of Triage: a raise or a
// confirm, or a change to how it is classified, routed or worked.
export const triages = (draft, saved) =>
  !draft.untriaged ||
  !saved ||
  TRIAGING.some(k => String(draft[k] || '') !== String(saved[k] || ''))

export const requestSnapshot = r => JSON.stringify(requestPayload(r))

export const requestMatches = (r, query) => {
  const q = String(query || '')
    .trim()
    .toLowerCase()
  if (!q) return true
  return [r.ref, r.title, r.description, ...r.tags].some(v =>
    String(v || '')
      .toLowerCase()
      .includes(q),
  )
}

// Newest first.
export const byNewest = (a, b) => String(b.createdAt).localeCompare(String(a.createdAt))
