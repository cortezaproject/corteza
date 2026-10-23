import { roleCan } from './projectRoles'

// Manage › Approvals: which gate requests a person is shown under each scope,
// and the filters over them. Items are the server's approval items: a request
// with its `state`, version and the roles that sign its gate.

export const SCOPES = ['all', 'sent', 'mine', 'wait']

export const WINDOWS = { week: 7, month: 30, quarter: 90 }

const DAY = 864e5

// The roles `userID` holds, and whether they are an organisation owner (who
// holds every role).
export const rolesHeldBy = (roles, userID) => {
  const id = String(userID)
  const held = (roles || []).filter(r => (r.userIDs || []).map(String).includes(id))
  return {
    owner: held.some(r => r.role === 'organisation-owner'),
    roles: held.map(r => r.role),
  }
}

// The roles `userID` holds that approve: those with Grant approval on any
// stage, and Organisation Owner.
export const approverRolesOf = (roles, userID) => {
  const id = String(userID)
  return (roles || [])
    .filter(r => (r.userIDs || []).map(String).includes(id))
    .filter(r => r.role === 'organisation-owner' || roleCan(r, 'grant', ''))
    .map(r => r.role)
}

const signedRoles = item => (item.signatures || []).map(s => s.role)

const holds = (me, role) => me.owner || me.roles.includes(role)

export const sentBy = (item, userID) => String(item.requestedBy) === String(userID)

export const forRoles = (item, me) => (item.signatories || []).some(r => holds(me, r))

// Whether the request waits on this person: open, not theirs, and a named
// role they hold has not signed it yet.
export const waitsOn = (item, userID, me) =>
  item.state === 'open' &&
  !sentBy(item, userID) &&
  (item.signatories || []).some(r => !signedRoles(item).includes(r) && holds(me, r))

export const inScope = (item, scope, userID, me) => {
  if (scope === 'sent') return sentBy(item, userID)
  if (scope === 'mine') return forRoles(item, me)
  if (scope === 'wait') return waitsOn(item, userID, me)
  return true
}

export const scopeCounts = (items, userID, me) =>
  Object.fromEntries(
    SCOPES.map(s => [s, (items || []).filter(i => inScope(i, s, userID, me)).length]),
  )

// Whether an item passes the set filters: gate, version, state and how
// recently it was raised.
export const passes = (item, filter, now = Date.now()) => {
  if (filter.gate && item.gate !== filter.gate) return false
  if (filter.version && String(item.versionID) !== String(filter.version)) return false
  if (filter.status && item.state !== filter.status) return false
  if (filter.window) {
    const at = item.requestedAt ? new Date(item.requestedAt).getTime() : 0
    if (!(at > 0) || now - at > WINDOWS[filter.window] * DAY) return false
  }
  return true
}
