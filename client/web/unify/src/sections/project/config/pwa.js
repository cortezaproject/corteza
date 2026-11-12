// Build › Progressive web apps: a project version's PWAs built outside @Human,
// the way the register and its pane read, check and write them. The four
// go-live requirements mirror the server's ProjectPwa.Requirements.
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

export { openRequirements, readinessOf, REQUIREMENTS, requirementCounts } from './external'

export const ACCESS = ['signin', 'public']

// The security controls, in the order they are listed, each with the access it
// is required for: every PWA, or only sign-in or only public ones.
export const CONTROLS = [
  { key: 'https', when: 'all' },
  { key: 'csp', when: 'all' },
  { key: 'tokens', when: 'all' },
  { key: 'swscope', when: 'all' },
  { key: 'cachepd', when: 'all' },
  { key: 'wipe', when: 'signin' },
  { key: 'session', when: 'signin' },
  { key: 'rate', when: 'public' },
  { key: 'scope', when: 'public' },
]

// Where a store keeps data on the device, and how it can be encrypted.
export const STORE_KINDS = ['indexeddb', 'cache', 'local', 'opfs']
export const ENCRYPTIONS = ['session', 'device', 'none']

const toStores = raw =>
  (raw || []).map(s => ({
    name: s.name || '',
    kind: s.kind || 'indexeddb',
    encryption: s.encryption || 'none',
  }))

export const toPwa = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectPwaID),
    projectID: String(raw.projectID),
    name: raw.name || '',
    url: raw.url || '',
    access: raw.access || 'signin',
    clientID: idOf(raw.clientID),
    description: m.description || '',
    controls: [...(m.controls || [])],
    stores: toStores(m.stores),
    maintainer: toMaintainer(m.maintainer),
    source: toSource(m.source),
    requirements: toRequirements(raw.requirements),
    canUpdate: !!raw.canUpdate,
    canDelete: !!raw.canDelete,
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
  }
}

// The controls a PWA of `access` is required to have.
export const requiredControls = access => requiredOf(CONTROLS, access)

// A store kept unencrypted.
export const isPlain = s => s.encryption !== 'session' && s.encryption !== 'device'

// The four go-live requirements of a PWA as the pane holds it, given the
// project's auth clients ({ id, grant }). A PWA signs its users in, so only a
// client people sign in through will do; secure by design is every store
// declared and encrypted and every control its access needs in place.
export const requirementsOf = (form, clients) => {
  const client = form.clientID ? (clients || []).find(c => c.id === form.clientID) : null
  const missing = requiredControls(form.access).filter(k => !form.controls.includes(k))
  const plain = form.stores.filter(isPlain).map(s => s.name.trim())
  const noStores = !form.stores.length
  return [
    authRequirement(client, true),
    { key: 'sec', met: !missing.length && !plain.length && !noStores, missing, plain, noStores },
    codeRequirement(form.source),
    maintRequirement(form.maintainer),
  ]
}

// The form a PWA opens with in the pane; a new one needs sign-in.
export const toForm = w => ({
  name: w?.name || '',
  url: w?.url || '',
  description: w?.description || '',
  access: w?.access || 'signin',
  clientID: w?.clientID || '',
  controls: [...(w?.controls || [])],
  stores: (w?.stores || []).map(s => ({ ...s })),
  maintainer: toMaintainer(w?.maintainer),
  source: toSource(w?.source),
})

export const blankStore = () => ({ name: '', kind: 'indexeddb', encryption: 'session' })

const storesKey = ss => JSON.stringify(ss.map(s => [s.name.trim(), s.kind, s.encryption]))

// Whether the form says anything the saved one does not.
export const formChanged = (form, saved) =>
  ['name', 'url', 'description', 'access', 'clientID'].some(
    k => form[k].trim() !== saved[k].trim(),
  ) ||
  !sameSet(form.controls, saved.controls) ||
  storesKey(form.stores) !== storesKey(saved.stores) ||
  maintainerOrSourceChanged(form, saved)

// What keeps a PWA from being saved: no name, a start URL that is not a web
// address, or a store with no name.
export const formProblems = form => {
  const out = []
  if (!form.name.trim()) out.push('name')
  if (form.url.trim() && !isWebURL(form.url.trim())) out.push('url')
  if (form.stores.some(s => !s.name.trim())) out.push('stores')
  return out
}

// The create or update request for a PWA on project version `projectID`.
// Controls its access does not list are not sent.
export const pwaPayload = (form, { projectID, pwa } = {}) => {
  const listed = requiredControls(form.access)
  return {
    projectID: String(projectID),
    ...(pwa ? { projectPwaID: pwa.id, updatedAt: pwa.updatedAt || undefined } : {}),
    name: form.name.trim(),
    url: form.url.trim(),
    description: form.description.trim(),
    access: form.access,
    clientID: form.clientID || '0',
    controls: form.controls.filter(k => listed.includes(k)),
    stores: form.stores.map(s => ({ name: s.name.trim(), kind: s.kind, encryption: s.encryption })),
    ...maintainerAndSourcePayload(form),
  }
}
