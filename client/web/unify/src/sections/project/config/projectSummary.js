import { projectColor, projectIcon } from './projects'

// Setup › Project Summary: the project's own details, its standing under the
// GDPR with its Data Protection Officer, and its written quality management
// system (EU AI Act Art. 17), all in the version's meta.

// The parts a project can play under the GDPR, as the server stores them.
export const GDPR_ROLES = [
  'controller',
  'processor',
  'controller-processor',
  'joint-controller',
  'none',
]

export const DPO_ROLE = 'data-protection-officer'

export const SUMMARY_TABS = ['details', 'privacy', 'qms']

// The members of the chain who hold the Data Protection Officer role.
export const dpoCandidates = members =>
  (members || []).filter(m => (m.roles || []).includes(DPO_ROLE))

// The form a version's Summary is edited in. `template` is the QMS text shown
// while the version has none saved, so the editor opens on it and clean.
export const toSummaryForm = (project, template = '') => {
  const meta = project?.meta || {}
  const privacy = meta.privacy || {}
  return {
    name: meta.short || '',
    description: meta.description || '',
    domain: meta.domain || '',
    icon: projectIcon(project),
    color: projectColor(project),
    labels: { ...(project?.labels || {}) },
    gdprRole: privacy.gdprRole || '',
    dpoUserID: privacy.dpoUserID && privacy.dpoUserID !== '0' ? String(privacy.dpoUserID) : '',
    dpoEmail: privacy.dpoEmail || '',
    dpoPhone: privacy.dpoPhone || '',
    dpoAddress: privacy.dpoAddress || '',
    qms: meta.qms || template,
  }
}

const trim = v => String(v || '').trim()

// What a save sends as the version's meta and labels. The template is stored
// only once someone has changed it: an untouched one leaves the QMS unset.
export const summaryUpdate = (project, form, template = '') => {
  const meta = project?.meta || {}
  const qms = !meta.qms && form.qms === template ? '' : form.qms
  const privacy = {
    gdprRole: form.gdprRole || '',
    dpoUserID: form.dpoUserID || '0',
    dpoEmail: trim(form.dpoEmail),
    dpoPhone: trim(form.dpoPhone),
    dpoAddress: trim(form.dpoAddress),
  }
  return {
    labels: { ...(form.labels || {}) },
    meta: {
      ...meta,
      short: trim(form.name),
      description: trim(form.description),
      domain: trim(form.domain),
      icon: form.icon,
      color: form.color,
      privacy,
      qms,
    },
  }
}

const sameLabels = (a = {}, b = {}) => {
  const ka = Object.keys(a)
  return ka.length === Object.keys(b).length && ka.every(k => a[k] === b[k])
}

// The fields of `form` that differ from `saved`.
export const summaryChanges = (form, saved) =>
  Object.keys(saved).filter(k =>
    k === 'labels' ? !sameLabels(form.labels, saved.labels) : form[k] !== saved[k],
  )

// The form's problems, by field: a project needs a name.
export const summaryProblems = form => (trim(form.name) ? [] : ['name'])
