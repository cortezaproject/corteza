import { isHue, resourceKind } from '@planetcrust/human-vue'

// Build › Auth clients: a project's OAuth2 clients, the way the register and
// its pane read and write them.

export const GRANTS = ['authorization_code', 'client_credentials']

// A grant's type chip: a redirect back to the app, or server to server.
export const GRANT_ICONS = {
  authorization_code: 'pi pi-external-link',
  client_credentials: 'pi pi-arrows-h',
}
export const grantIcon = grant => GRANT_ICONS[grant] || 'pi pi-question-circle'

// A client's tile: its own icon and colour, else the auth client kind's; gray
// while it is switched off.
export const clientTile = c => {
  const kind = resourceKind('system:auth-client')
  return {
    icon: c.icon || kind.icon,
    hue: !c.enabled ? 'gray' : isHue(c.color) ? c.color : kind.hue,
  }
}

export const DEFAULT_SCOPE = 'profile api'

const ids = list => (Array.isArray(list) ? list.map(String).filter(id => id && id !== '0') : [])

const idOf = v => (v && String(v) !== '0' ? String(v) : '')

// Redirect URIs are stored as one space-separated string.
export const splitURIs = raw =>
  String(raw || '')
    .split(/\s+/)
    .map(s => s.trim())
    .filter(Boolean)

export const toAuthClient = raw => {
  const sec = raw.security || {}
  return {
    id: String(raw.authClientID),
    handle: raw.handle || '',
    name: raw.meta?.name || raw.handle || String(raw.authClientID),
    description: raw.meta?.description || '',
    icon: raw.meta?.icon || '',
    color: raw.meta?.color || '',
    grant: raw.validGrant || '',
    redirectURIs: splitURIs(raw.redirectURI),
    scope: raw.scope || '',
    enabled: !!raw.enabled,
    trusted: !!raw.trusted,
    validFrom: raw.validFrom || null,
    expiresAt: raw.expiresAt || null,
    permittedRoles: ids(sec.permittedRoles),
    prohibitedRoles: ids(sec.prohibitedRoles),
    forcedRoles: ids(sec.forcedRoles),
    userGroup: idOf(sec.userGroup),
    impersonateUser: idOf(sec.impersonateUser),
    labels: { ...(raw.labels || {}) },
    canUpdate: !!raw.canUpdateAuthClient,
    canDelete: !!raw.canDeleteAuthClient,
    updatedAt: raw.updatedAt || null,
    createdAt: raw.createdAt || null,
  }
}

// What a client reads as, now: off, not yet valid, past its expiry, or live.
export const clientStatus = (c, now = new Date()) => {
  if (!c.enabled) return 'disabled'
  if (c.validFrom && new Date(c.validFrom) > now) return 'scheduled'
  if (c.expiresAt && new Date(c.expiresAt) <= now) return 'expired'
  return 'enabled'
}

// The form a client opens with in the pane; a new one signs people in and
// picks no tile of its own.
export const toForm = c => ({
  name: c?.name || '',
  handle: c?.handle || '',
  description: c?.description || '',
  icon: c?.icon || '',
  color: c?.color || '',
  grant: c?.grant || 'authorization_code',
  redirectURIs: (c?.redirectURIs || []).join('\n'),
  scope: c ? c.scope : DEFAULT_SCOPE,
  enabled: c ? c.enabled : true,
  trusted: c ? c.trusted : false,
  validFrom: c?.validFrom ? new Date(c.validFrom) : null,
  expiresAt: c?.expiresAt ? new Date(c.expiresAt) : null,
  permittedRoles: [...(c?.permittedRoles || [])],
  prohibitedRoles: [...(c?.prohibitedRoles || [])],
  forcedRoles: [...(c?.forcedRoles || [])],
  // '0' is the platform's default sign-up group.
  userGroup: c?.userGroup || '0',
  impersonateUser: c?.impersonateUser || '',
  labels: { ...(c?.labels || {}) },
})

const time = d => (d ? new Date(d).getTime() : 0)

// What a save compares: text trimmed, lists and labels as sorted sets, dates
// as instants.
export const authClientSnapshot = form =>
  JSON.stringify(
    Object.keys(form)
      .sort()
      .map(k => {
        const v = form[k]
        if (k === 'labels') return Object.keys(v || {}).sort()
        if (Array.isArray(v)) return [...v].sort()
        if (k === 'validFrom' || k === 'expiresAt') return time(v)
        if (typeof v === 'string') return v.trim()
        return v
      }),
  )

// A client needs a name, and what its grant signs in with: a redirect URI to
// send people back to, or the user a server-to-server client acts as.
export const formProblems = form => {
  const out = []
  if (!form.name.trim()) out.push('name')
  if (form.grant === 'authorization_code' && !splitURIs(form.redirectURIs).length) {
    out.push('redirectURIs')
  }
  if (form.grant === 'client_credentials' && !form.impersonateUser) out.push('impersonateUser')
  if (form.validFrom && form.expiresAt && time(form.expiresAt) <= time(form.validFrom)) {
    out.push('expiresAt')
  }
  return out
}

const iso = d => (d ? new Date(d).toISOString() : undefined)

// The create or update request for a form; the project is the version shown,
// which the server puts on its chain.
export const authClientPayload = (form, { projectID, client } = {}) => {
  const server = form.grant === 'client_credentials'
  return {
    ...(client
      ? { clientID: client.id, updatedAt: client.updatedAt || undefined }
      : { projectID: String(projectID) }),
    handle: form.handle.trim(),
    meta: {
      name: form.name.trim(),
      description: form.description.trim(),
      icon: form.icon || undefined,
      color: form.color || undefined,
    },
    validGrant: form.grant,
    redirectURI: server ? '' : splitURIs(form.redirectURIs).join(' '),
    scope: form.scope.trim(),
    enabled: !!form.enabled,
    trusted: !!form.trusted,
    validFrom: iso(form.validFrom),
    expiresAt: iso(form.expiresAt),
    labels: { ...(form.labels || {}) },
    security: {
      permittedRoles: [...form.permittedRoles],
      prohibitedRoles: [...form.prohibitedRoles],
      forcedRoles: [...form.forcedRoles],
      userGroup: form.userGroup || '0',
      impersonateUser: server ? form.impersonateUser || '0' : '0',
    },
  }
}

// The people a server-to-server client may act as: the project's end-users
// and its members, each once, by name.
export const actingUsers = (endUsers, members) => {
  const seen = new Map()
  for (const u of [...(endUsers || []), ...(members || [])]) {
    if (u?.id && !seen.has(u.id))
      seen.set(u.id, { id: u.id, name: u.name || u.id, email: u.email || '' })
  }
  return [...seen.values()].sort((a, b) => a.name.localeCompare(b.name))
}
