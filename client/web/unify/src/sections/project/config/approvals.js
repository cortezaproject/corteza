import { roleCan } from './projectRoles'
import { dayOf } from './registerFilters'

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

// Whether an item passes the set filters: gate, version, state, how recently
// it was raised, and the days it was sent between (`from` and `to`, as
// YYYY-MM-DD, both inclusive).
export const passes = (item, filter, now = Date.now()) => {
  if (filter.gate && item.gate !== filter.gate) return false
  if (filter.version && String(item.versionID) !== String(filter.version)) return false
  if (filter.status && item.state !== filter.status) return false
  const at = item.requestedAt ? new Date(item.requestedAt).getTime() : 0
  if (filter.window && (!(at > 0) || now - at > WINDOWS[filter.window] * DAY)) return false
  if (filter.from && !(at > 0 && dayOf(at) >= filter.from)) return false
  if (filter.to && !(at > 0 && dayOf(at) <= filter.to)) return false
  return true
}

// Where each named role stands on a request: `signed` (with its signature),
// `sentBack` by one of its holders, `unsigned` once the request no longer
// stands, else `awaiting` its holders — `nobody` when none hold it. An
// organisation owner holds every role, and whoever sent the request answers
// none of it. `holders` maps a role to the IDs of the users holding it.
export const roleLines = (item, holders) =>
  (item.signatories || []).map(role => {
    const ids = [...(holders(role) || []), ...(holders('organisation-owner') || [])]
      .map(String)
      .filter((id, i, all) => all.indexOf(id) === i && id !== String(item.requestedBy))
    const signature = (item.signatures || []).find(s => s.role === role)
    if (signature) return { role, state: 'signed', ids, signature }
    if (item.state === 'sent-back' && ids.includes(String(item.sentBackBy)))
      return { role, state: 'sentBack', ids }
    if (item.state !== 'open') return { role, state: 'unsigned', ids }
    return { role, state: ids.length ? 'awaiting' : 'nobody', ids }
  })

// A request's change type: normal, or an emergency decided to a shorter
// target. A request raised before change types is normal.
export const CHANGE_TYPES = ['normal', 'emergency']
export const changeTypeOf = item => (item?.changeType === 'emergency' ? 'emergency' : 'normal')

const MINUTE = 6e4

// Where a request's decision stands against its target: `ok` or `near` (the
// warning share of the target used) with the minutes left, `breached` with
// the minutes over, then once signed or sent back `met` with the minutes it
// took or `late` with the minutes over. None for a request without a target,
// or one that lapsed or closed undecided.
export const decisionClock = (item, now = Date.now(), warn = 0.75) => {
  if (!item?.decideBy || !item?.requestedAt) return null
  const start = Date.parse(item.requestedAt)
  const due = Date.parse(item.decideBy)
  const target = Math.round((due - start) / MINUTE)
  const state = item.state || item.status
  const stop = state === 'signed' ? item.signedAt : state === 'sent-back' ? item.sentBackAt : ''
  if (stop) {
    const at = Date.parse(stop)
    return at <= due
      ? { state: 'met', minutes: Math.round((at - start) / MINUTE), target }
      : { state: 'late', minutes: Math.round((at - due) / MINUTE), target }
  }
  if (state !== 'open') return null
  if (now > due) return { state: 'breached', minutes: Math.round((now - due) / MINUTE), target }
  const used = (now - start) / (due - start)
  return { state: used >= warn ? 'near' : 'ok', minutes: Math.round((due - now) / MINUTE), target }
}
