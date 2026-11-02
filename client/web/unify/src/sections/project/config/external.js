// What External Forms and Progressive web apps share: software built outside
// @Human with a maintainer, a source and four go-live requirements, the way
// their registers and panes read, check and write them. Mirrors the server's
// types/project_external.go.

export const MAINTAINERS = ['ai', 'person', 'org']

export const REQUIREMENTS = ['auth', 'sec', 'code', 'maint']

export const idOf = v => (v && String(v) !== '0' ? String(v) : '')

// A control list's keys `access` requires; each control is { key, when }.
export const requiredOf = (controls, access) =>
  controls.filter(c => c.when === 'all' || c.when === access).map(c => c.key)

export const toMaintainer = raw => ({
  type: raw?.type || '',
  userID: idOf(raw?.userID),
  name: raw?.name || '',
  contact: raw?.contact || '',
})

export const toSource = raw => ({
  version: raw?.version || '',
  repo: raw?.repo || '',
  ref: raw?.ref || '',
  note: raw?.note || '',
})

export const toRequirements = raw =>
  (raw || []).map(r => ({
    key: r.key,
    met: !!r.met,
    reason: r.reason || '',
    missing: [...(r.missing || [])],
    plain: [...(r.plain || [])],
    noStores: !!r.noStores,
  }))

// The auth requirement: a client, one people sign in through when needed.
export const authRequirement = (client, needsSignIn) => {
  if (!client) return { key: 'auth', met: false, reason: 'missing' }
  if (needsSignIn && client.grant !== 'authorization_code') {
    return { key: 'auth', met: false, reason: 'machine' }
  }
  return { key: 'auth', met: true, reason: '' }
}

export const codeRequirement = src => ({
  key: 'code',
  met: !!(src.version.trim() && src.repo.trim() && src.ref.trim()),
})

export const maintRequirement = mt => ({
  key: 'maint',
  met: mt.type === 'person' ? !!mt.userID : !!(mt.type && mt.name.trim()),
})

export const openRequirements = reqs => (reqs || []).filter(r => !r.met).length

// How many items meet each requirement, and all four.
export const requirementCounts = items => {
  const out = { all: 0, ...Object.fromEntries(REQUIREMENTS.map(k => [k, 0])) }
  for (const f of items || []) {
    for (const r of f.requirements) if (r.met) out[r.key]++
    if (f.requirements.length && !openRequirements(f.requirements)) out.all++
  }
  return out
}

// An item's readiness: ready when every requirement is met, open otherwise.
export const readinessOf = f => (openRequirements(f.requirements) ? 'open' : 'ready')

const changedIn = (a, b) => Object.keys(b).some(k => String(a[k]).trim() !== String(b[k]).trim())

export const sameSet = (a, b) =>
  a.length === b.length && [...a].sort().join() === [...b].sort().join()

// Whether the maintainer or the source in the pane differ from the saved ones.
export const maintainerOrSourceChanged = (form, saved) =>
  changedIn(form.maintainer, saved.maintainer) || changedIn(form.source, saved.source)

export const isWebURL = raw => {
  try {
    const u = new URL(raw)
    return u.protocol === 'http:' || u.protocol === 'https:'
  } catch {
    return false
  }
}

// The maintainer and source fields of a create or update request.
export const maintainerAndSourcePayload = form => {
  const mt = form.maintainer
  const person = mt.type === 'person'
  return {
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

// The line under the source or maintainer requirement in a pane; `nameOf`
// names a member by user ID.
export const sharedGateText = (t, r, form, nameOf) => {
  const G = `project.console.external.gate.${r.key}`
  if (r.key === 'code') {
    return r.met ? t(`${G}.met`, { version: form.source.version.trim() }) : t(`${G}.open`)
  }
  const mt = form.maintainer
  const name = mt.type === 'person' ? nameOf(mt.userID) : mt.name.trim()
  return r.met ? t(`${G}.met.${mt.type}`, { name }) : t(`${G}.open`)
}
