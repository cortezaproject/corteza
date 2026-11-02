// Build › External Forms: a project version's forms built outside @Human, the
// way the register and its pane read, check and write them. The four go-live
// requirements mirror the server's ProjectExternalForm.Requirements.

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

export const MAINTAINERS = ['ai', 'person', 'org']

export const REQUIREMENTS = ['auth', 'sec', 'code', 'maint']

const idOf = v => (v && String(v) !== '0' ? String(v) : '')

export const toExternalForm = raw => {
  const m = raw.meta || {}
  const mt = m.maintainer || {}
  const src = m.source || {}
  return {
    id: String(raw.projectExternalFormID),
    projectID: String(raw.projectID),
    name: raw.name || '',
    url: raw.url || '',
    access: raw.access || 'public',
    clientID: idOf(raw.clientID),
    description: m.description || '',
    controls: [...(m.controls || [])],
    maintainer: {
      type: mt.type || '',
      userID: idOf(mt.userID),
      name: mt.name || '',
      contact: mt.contact || '',
    },
    source: {
      version: src.version || '',
      repo: src.repo || '',
      ref: src.ref || '',
      note: src.note || '',
    },
    requirements: (raw.requirements || []).map(r => ({
      key: r.key,
      met: !!r.met,
      reason: r.reason || '',
      missing: [...(r.missing || [])],
    })),
    canUpdate: !!raw.canUpdate,
    canDelete: !!raw.canDelete,
    updatedAt: raw.updatedAt || null,
  }
}

// The controls a form of `access` is required to have.
export const requiredControls = access =>
  CONTROLS.filter(c => c.when === 'all' || c.when === access).map(c => c.key)

// The four go-live requirements of a form as the pane holds it, given the
// project's auth clients ({ id, grant }).
export const requirementsOf = (form, clients) => {
  const client = form.clientID ? (clients || []).find(c => c.id === form.clientID) : null
  const auth = { key: 'auth', met: true, reason: '', missing: [] }
  if (!client) Object.assign(auth, { met: false, reason: 'missing' })
  else if (form.access === 'signin' && client.grant !== 'authorization_code') {
    Object.assign(auth, { met: false, reason: 'machine' })
  }

  const missing = requiredControls(form.access).filter(k => !form.controls.includes(k))
  const sec = { key: 'sec', met: !missing.length, reason: '', missing }

  const src = form.source
  const code = {
    key: 'code',
    met: !!(src.version.trim() && src.repo.trim() && src.ref.trim()),
    reason: '',
    missing: [],
  }

  const mt = form.maintainer
  const maint = {
    key: 'maint',
    met: mt.type === 'person' ? !!mt.userID : !!(mt.type && mt.name.trim()),
    reason: '',
    missing: [],
  }

  return [auth, sec, code, maint]
}

export const openRequirements = reqs => (reqs || []).filter(r => !r.met).length

// The form a form opens with in the pane; a new one is public.
export const toForm = f => ({
  name: f?.name || '',
  url: f?.url || '',
  description: f?.description || '',
  access: f?.access || 'public',
  clientID: f?.clientID || '',
  controls: [...(f?.controls || [])],
  maintainer: {
    type: f?.maintainer.type || '',
    userID: f?.maintainer.userID || '',
    name: f?.maintainer.name || '',
    contact: f?.maintainer.contact || '',
  },
  source: {
    version: f?.source.version || '',
    repo: f?.source.repo || '',
    ref: f?.source.ref || '',
    note: f?.source.note || '',
  },
})

const sameSet = (a, b) => a.length === b.length && [...a].sort().join() === [...b].sort().join()

const changedIn = (a, b) => Object.keys(b).some(k => String(a[k]).trim() !== String(b[k]).trim())

// Whether the form says anything the saved one does not.
export const formChanged = (form, saved) =>
  ['name', 'url', 'description', 'access', 'clientID'].some(
    k => form[k].trim() !== saved[k].trim(),
  ) ||
  !sameSet(form.controls, saved.controls) ||
  changedIn(form.maintainer, saved.maintainer) ||
  changedIn(form.source, saved.source)

const isWebURL = raw => {
  try {
    const u = new URL(raw)
    return u.protocol === 'http:' || u.protocol === 'https:'
  } catch {
    return false
  }
}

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
  const mt = form.maintainer
  const person = mt.type === 'person'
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
    maintainerType: mt.type,
    maintainerUserID: person ? mt.userID || '0' : '0',
    maintainerName: person ? '' : mt.name.trim(),
    maintainerContact: mt.contact.trim(),
    sourceVersion: form.source.version.trim(),
    sourceRepo: form.source.repo.trim(),
    sourceRef: form.source.ref.trim(),
    sourceNote: form.source.note.trim(),
  }
}

// How many forms meet each requirement, and all four.
export const requirementCounts = forms => {
  const out = { all: 0, ...Object.fromEntries(REQUIREMENTS.map(k => [k, 0])) }
  for (const f of forms || []) {
    for (const r of f.requirements) if (r.met) out[r.key]++
    if (f.requirements.length && !openRequirements(f.requirements)) out.all++
  }
  return out
}

// A form's readiness: ready when every requirement is met, open otherwise.
export const readinessOf = f => (openRequirements(f.requirements) ? 'open' : 'ready')
