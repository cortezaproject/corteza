// Build › External Forms: a project version's forms built outside @Human, the
// way the register and its pane read, check and write them. The four go-live
// requirements mirror the server's ProjectExternalForm.Requirements.
import {
  authRequirement,
  codeRequirement,
  idOf,
  isWebURL,
  maintainerAndSourcePayload,
  maintainerOrSourceChanged,
  maintRequirement,
  requiredOf,
  sameSet,
  toMaintainer,
  toRequirements,
  toSource,
} from './external'

export {
  MAINTAINERS,
  openRequirements,
  readinessOf,
  REQUIREMENTS,
  requirementCounts,
} from './external'

export const ACCESS = ['public', 'signin']

// The security controls, in the order they are listed, each with the access it
// is required for: every form, or only public or only sign-in ones.
export const CONTROLS = [
  { key: 'https', when: 'all' },
  { key: 'validate', when: 'all' },
  { key: 'nostore', when: 'all' },
  { key: 'csp', when: 'all' },
  { key: 'bot', when: 'public' },
  { key: 'rate', when: 'public' },
  { key: 'scope', when: 'public' },
  { key: 'session', when: 'signin' },
]

export const toExternalForm = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectExternalFormID),
    projectID: String(raw.projectID),
    name: raw.name || '',
    url: raw.url || '',
    access: raw.access || 'public',
    clientID: idOf(raw.clientID),
    description: m.description || '',
    controls: [...(m.controls || [])],
    maintainer: toMaintainer(m.maintainer),
    source: toSource(m.source),
    requirements: toRequirements(raw.requirements),
    canUpdate: !!raw.canUpdate,
    canDelete: !!raw.canDelete,
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
  }
}

// The controls a form of `access` is required to have.
export const requiredControls = access => requiredOf(CONTROLS, access)

// The four go-live requirements of a form as the pane holds it, given the
// project's auth clients ({ id, grant }). A sign-in form needs a client
// people sign in through.
export const requirementsOf = (form, clients) => {
  const client = form.clientID ? (clients || []).find(c => c.id === form.clientID) : null
  const missing = requiredControls(form.access).filter(k => !form.controls.includes(k))
  return [
    authRequirement(client, form.access === 'signin'),
    { key: 'sec', met: !missing.length, missing },
    codeRequirement(form.source),
    maintRequirement(form.maintainer),
  ]
}

// The form a form opens with in the pane; a new one is public.
export const toForm = f => ({
  name: f?.name || '',
  url: f?.url || '',
  description: f?.description || '',
  access: f?.access || 'public',
  clientID: f?.clientID || '',
  controls: [...(f?.controls || [])],
  maintainer: toMaintainer(f?.maintainer),
  source: toSource(f?.source),
})

// Whether the form says anything the saved one does not.
export const formChanged = (form, saved) =>
  ['name', 'url', 'description', 'access', 'clientID'].some(
    k => form[k].trim() !== saved[k].trim(),
  ) ||
  !sameSet(form.controls, saved.controls) ||
  maintainerOrSourceChanged(form, saved)

// What keeps a form from being saved: no name, or a URL that is not a web
// address.
export const formProblems = form => {
  const out = []
  if (!form.name.trim()) out.push('name')
  if (form.url.trim() && !isWebURL(form.url.trim())) out.push('url')
  return out
}

// The create or update request for a form on project version `projectID`.
// Controls a form's access does not list are not sent.
export const externalFormPayload = (form, { projectID, externalForm } = {}) => {
  const listed = requiredControls(form.access)
  return {
    projectID: String(projectID),
    ...(externalForm
      ? {
          projectExternalFormID: externalForm.id,
          updatedAt: externalForm.updatedAt || undefined,
        }
      : {}),
    name: form.name.trim(),
    url: form.url.trim(),
    description: form.description.trim(),
    access: form.access,
    clientID: form.clientID || '0',
    controls: form.controls.filter(k => listed.includes(k)),
    ...maintainerAndSourcePayload(form),
  }
}
