// Setup › Content Delivery Networks: the external hosts a project version's
// own code may load files from, the way the register and its pane read, check
// and write them. Only an approved one's hosts may be loaded from; cdnjs is
// the platform's default, switched rather than listed.

import { resourceKind } from '@planetcrust/human-vue'

export const STATUSES = ['awaiting', 'approved', 'declined']

// What a CDN is used by, as the kind it is.
const USE_KINDS = {
  application: 'system:application',
  page: 'compose:page',
  template: 'system:template',
}

export const cdnUseIcon = kind => resourceKind(USE_KINDS[kind])?.icon || 'pi pi-question-circle'

export const CDNJS = 'https://cdnjs.cloudflare.com'

const idOf = v => (v && v !== '0' ? String(v) : '')

const toUses = raw =>
  (raw || []).map(u => ({ kind: u.kind || '', id: String(u.id || ''), name: u.name || '' }))

export const toCdn = raw => {
  const m = raw.meta || {}
  return {
    id: String(raw.projectCdnID),
    projectID: String(raw.projectID),
    name: raw.name || '',
    status: raw.status || 'awaiting',
    aiSystemID: idOf(raw.aiSystemID),
    hosts: [...(m.hosts || [])],
    operator: m.operator || '',
    description: m.description || '',
    purpose: m.purpose || '',
    nature: m.nature || '',
    ai: !!m.ai,
    aiWhy: m.aiWhy || '',
    assets: (m.assets || []).map(a => ({
      name: a.name || '',
      version: a.version || '',
      kind: a.kind || '',
      pin: a.pin || '',
    })),
    dataLeaves: m.dataLeaves || '',
    region: m.region || '',
    approverID: idOf(m.approverID),
    decidedAt: m.decidedAt || '',
    declineReason: m.declineReason || '',
    usedBy: toUses(raw.usedBy),
    canUpdate: !!raw.canUpdate,
    canDelete: !!raw.canDelete,
    createdAt: raw.createdAt || null,
    updatedAt: raw.updatedAt || null,
  }
}

// The list's own extras: whether cdnjs is on, and what loads from it.
export const toCdnjs = raw => ({ on: raw?.cdnjs !== false, usedBy: toUses(raw?.cdnjsUsedBy) })

const TEXTS = [
  'name',
  'operator',
  'description',
  'purpose',
  'nature',
  'aiWhy',
  'dataLeaves',
  'region',
  'declineReason',
]

// The form a CDN opens with in the pane; a new one awaits approval.
export const toForm = c => ({
  ...Object.fromEntries(TEXTS.map(k => [k, c?.[k] || ''])),
  status: c?.status || 'awaiting',
  aiSystemID: c?.aiSystemID || '',
  hosts: c?.hosts?.length ? [...c.hosts] : [''],
  ai: !!c?.ai,
  assets: (c?.assets || []).map(a => ({ ...a })),
  approverID: c?.approverID || '',
})

export const blankAsset = () => ({ name: '', version: '', kind: '', pin: '' })

// A host as the server stores it: scheme and host, lower case, no trailing
// slash.
export const normalHost = h => {
  const s = (h || '').trim().replace(/\/+$/, '')
  const m = /^(https?):\/\/([^/?#]+)$/i.exec(s)
  return m ? `${m[1].toLowerCase()}://${m[2].toLowerCase()}` : s
}

// Whether h is an exact https origin: no path, no wildcard.
export const isOrigin = h => /^https:\/\/[a-z0-9.-]+(:[0-9]{1,5})?$/.test(normalHost(h))

const hostsOf = form => form.hosts.map(normalHost).filter(Boolean)

const key = form =>
  JSON.stringify([
    ...TEXTS.map(k => form[k].trim()),
    form.status,
    form.ai ? form.aiSystemID : '',
    hostsOf(form),
    form.ai,
    form.assets.map(a => [a.name.trim(), a.version.trim(), a.kind.trim(), a.pin.trim()]),
    form.status === 'awaiting' ? '' : form.approverID,
  ])

// What a save compares: the form with its text trimmed and hosts normalised.
export const cdnSnapshot = key

// What keeps a CDN from being saved: no name; no host, a host that is not an
// exact https origin, or cdnjs listed; a decision with no approver; a decline
// with no reason; an asset with no name.
export const formProblems = form => {
  const out = []
  const hosts = hostsOf(form)
  if (!form.name.trim()) out.push('name')
  if (!hosts.length) out.push('noHosts')
  if (hosts.some(h => !isOrigin(h))) out.push('hosts')
  if (hosts.includes(CDNJS)) out.push('cdnjs')
  if (form.status !== 'awaiting' && !form.approverID) out.push('approver')
  if (form.status === 'declined' && !form.declineReason.trim()) out.push('declineReason')
  if (form.assets.some(a => !a.name.trim())) out.push('assets')
  return out
}

// The create or update request for a CDN on project version `projectID`.
export const cdnPayload = (form, { projectID, cdn } = {}) => ({
  projectID: String(projectID),
  ...(cdn ? { projectCdnID: cdn.id, updatedAt: cdn.updatedAt || undefined } : {}),
  ...Object.fromEntries(TEXTS.map(k => [k, form[k].trim()])),
  status: form.status,
  hosts: hostsOf(form),
  ai: form.ai,
  aiSystemID: (form.ai && form.aiSystemID) || '0',
  assets: form.assets.map(a => ({
    name: a.name.trim(),
    version: a.version.trim(),
    kind: a.kind.trim(),
    pin: a.pin.trim(),
  })),
  approverID: (form.status !== 'awaiting' && form.approverID) || '0',
  declineReason: form.status === 'declined' ? form.declineReason.trim() : '',
})

// Whether an asset's pin pins it: a hash or a fixed version, not "latest" or
// "not pinned".
export const isPinned = a =>
  !!a.pin.trim() && !/\b(un|not\s)pinn|latest|missing|none\b/i.test(a.pin)
