// Govern › Data Governance › Knowledge bases: vocabulary and the mapping
// between an API row and the flat entry the register edits. Keys are
// persisted; labels resolve under `project.console.knowledgeRegister`. A
// stored value outside these lists is kept and shown as written.

export const KR_STATUSES = ['draft', 'approved', 'archived', 'deprecated']

export const KR_USES = ['informational', 'decision-support', 'automated-decision']

export const KR_ANSWERS = ['yes', 'no']

export const KR_CATEGORIES = ['high', 'limited', 'prohibited', 'minimal', 'not-applicable']

export const KR_COUNTRIES = [
  'Ireland',
  'United Kingdom',
  'Germany',
  'France',
  'Netherlands',
  'Spain',
  'United States',
]

export const KR_LANGUAGES = [
  'English',
  'Irish',
  'German',
  'French',
  'Dutch',
  'Spanish',
  'Multilingual',
]

export const REVIEW_TYPES = [
  'content-accuracy',
  'bias-fairness',
  'data-protection',
  'security',
  'regulatory-conformity',
  'performance',
]

export const REVIEW_FREQUENCIES = ['monthly', 'quarterly', 'six-monthly', 'annually', 'on-change']

export const REVIEW_STATUSES = ['open', 'in-progress', 'blocked', 'complete']

export const REVIEW_REVISIONS = ['v1.0', 'v1.1', 'v2.0', 'unversioned']

// Colour of a lifecycle status, as a StatusPill tone.
export const STATUS_TONE = {
  draft: 'draft',
  approved: 'live',
  archived: 'archive',
  deprecated: 'high',
}

export const REVIEW_STATUS_TONE = {
  open: 'governance',
  'in-progress': 'draft',
  blocked: 'high',
  complete: 'live',
}

// `list` plus `value` when a record holds something outside it.
export const withValue = (list, value) => (value && !list.includes(value) ? [...list, value] : list)

const id = v => (v && v !== '0' ? String(v) : '')

export const newReviewId = () => `rev-${Math.random().toString(36).slice(2, 8)}`

export const blankReview = () => ({
  id: newReviewId(),
  title: '',
  type: REVIEW_TYPES[0],
  frequency: REVIEW_FREQUENCIES[1],
  scope: '',
  reviewerID: '',
  status: 'open',
  due: null,
  approverID: '',
  revision: REVIEW_REVISIONS[0],
  backlog: [],
})

export const blankEntry = () => ({
  id: null,
  name: '',
  status: 'draft',
  intendedUse: KR_USES[0],
  knowledgeBaseID: '',
  ownerID: '',
  moduleIDs: [],
  docTypes: '',
  thirdParty: '',
  thirdPartyCategory: '',
  provenance: '',
  createdOn: null,
  updatedOn: null,
  importDates: [],
  country: '',
  businessUnit: '',
  legalDomain: '',
  languages: [],
  notes: '',
  reviews: [],
  createdAt: null,
  updatedAt: null,
  updatedBy: '',
})

const reviewFromApi = r => ({
  id: r.id || newReviewId(),
  title: r.title || '',
  type: r.type || '',
  frequency: r.frequency || '',
  scope: r.scope || '',
  reviewerID: id(r.reviewerID),
  status: r.status || 'open',
  due: r.due || null,
  approverID: id(r.approverID),
  revision: r.revision || '',
  backlog: [...(r.backlog || [])],
})

export const knowledgeRegisterFromApi = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectKnowledgeRegisterID),
    name: raw.name || '',
    status: raw.status || 'draft',
    intendedUse: raw.intendedUse || '',
    knowledgeBaseID: id(raw.knowledgeBaseID),
    ownerID: id(raw.ownerID),
    moduleIDs: (m.moduleIDs || []).map(String),
    docTypes: m.docTypes || '',
    thirdParty: m.thirdParty || '',
    thirdPartyCategory: m.thirdPartyCategory || '',
    provenance: m.provenance || '',
    createdOn: m.createdOn || null,
    updatedOn: m.updatedOn || null,
    importDates: [...(m.importDates || [])],
    country: m.country || '',
    businessUnit: m.businessUnit || '',
    legalDomain: m.legalDomain || '',
    languages: [...(m.languages || [])],
    notes: m.notes || '',
    reviews: (m.reviews || []).map(reviewFromApi),
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
    updatedBy: id(raw.updatedBy),
  }
}

// The request body of a create or update: every field, so an emptied one
// clears on the server, which stores the meta wholesale.
export const knowledgeRegisterPayload = e => ({
  name: e.name.trim(),
  status: e.status,
  intendedUse: e.intendedUse,
  knowledgeBaseID: e.knowledgeBaseID || '0',
  ownerID: e.ownerID || '0',
  moduleIDs: e.moduleIDs,
  docTypes: e.docTypes,
  thirdParty: e.thirdParty,
  thirdPartyCategory: e.thirdParty === 'yes' ? e.thirdPartyCategory : '',
  provenance: e.provenance,
  createdOn: e.createdOn || null,
  updatedOn: e.updatedOn || null,
  importDates: e.importDates.filter(Boolean),
  country: e.country,
  businessUnit: e.businessUnit,
  legalDomain: e.legalDomain,
  languages: e.languages,
  notes: e.notes,
  reviews: e.reviews.map(r => ({
    ...r,
    reviewerID: r.reviewerID || '',
    approverID: r.approverID || '',
    due: r.due || null,
  })),
  updatedAt: e.updatedAt,
})

export const knowledgeRegisterMatches = (e, filter = {}, query = '') => {
  if (filter.status && e.status !== filter.status) return false
  if (filter.intendedUse && e.intendedUse !== filter.intendedUse) return false
  const q = String(query || '')
    .trim()
    .toLowerCase()
  if (!q) return true
  return [e.name, e.docTypes, e.provenance, e.businessUnit, e.notes].some(v =>
    String(v || '')
      .toLowerCase()
      .includes(q),
  )
}

// The project's answer to "Knowledge bases in this project?": yes, no or
// empty while unanswered.
export const knowledgeBasesAnswer = project => project?.config?.dataGovernance?.knowledgeBases || ''
