// A monitoring rule's actions: the Manage requests it files when it fires,
// each a template with who it is assigned to and who is told. A firing while
// the action's request is open is added to it, unless the action files on
// every firing. Labels resolve under `project.console.monitoringRules.actions`.
import { filledFields } from './requests'

// The request types an action can file.
export const ACTION_TYPES = ['incident', 'feature_request', 'privacy_request', 'task', 'review']

// The units an action's due date is counted in, after filing.
export const DUE_UNITS = ['hours', 'days', 'weeks']
export const DUE_MAX = 999

// How an action's people are told; in-app when none is named.
export const NOTIFY_CHANNELS = ['app', 'email']

// The project roles whose holders an action can tell.
export const NOTIFY_ROLES = [
  'project-owner',
  'builder',
  'governance-owner',
  'executive-authority',
  'data-protection-officer',
]

let seq = 0

// An ID for an action until it is saved; the server gives it its own.
export const newActionID = () => `a${Date.now().toString(36)}${(seq++).toString(36)}`

export const blankAction = (type, title = '') => ({
  id: newActionID(),
  type,
  title,
  description: '',
  priority: 'medium',
  fields: {},
  tags: [],
  dueN: null,
  dueUnit: 'days',
  assigneeID: '',
  notifyUserIDs: [],
  notifyRoles: [],
  notifyBy: ['app'],
  message: '',
  everyFiring: false,
})

const strings = v => (Array.isArray(v) ? v.map(String) : [])

export const actionFromApi = raw => ({
  id: raw.id || '',
  type: raw.type || 'incident',
  title: raw.title || '',
  description: raw.description || '',
  priority: raw.priority || 'medium',
  fields: { ...(raw.fields || {}) },
  tags: strings(raw.tags),
  dueN: raw.dueN || null,
  dueUnit: raw.dueUnit || 'days',
  assigneeID: raw.assigneeID || '',
  notifyUserIDs: strings(raw.notifyUserIDs),
  notifyRoles: strings(raw.notifyRoles),
  notifyBy: strings(raw.notifyBy).length ? strings(raw.notifyBy) : ['app'],
  message: raw.message || '',
  everyFiring: !!raw.everyFiring,
})

// What a save sends of an action, trimmed the way the server keeps it.
export const actionPayload = a => ({
  id: a.id,
  type: a.type,
  title: a.title.trim(),
  description: a.description.trim(),
  priority: a.priority,
  fields: filledFields(a.fields),
  tags: [...new Set(a.tags.map(t => t.trim()).filter(Boolean))],
  dueN: a.dueN || 0,
  dueUnit: a.dueN ? a.dueUnit : '',
  assigneeID: a.assigneeID,
  notifyUserIDs: [...a.notifyUserIDs],
  notifyRoles: [...a.notifyRoles],
  notifyBy: NOTIFY_CHANNELS.filter(c => a.notifyBy.includes(c)),
  message: a.message.trim(),
  everyFiring: !!a.everyFiring,
})

// A copy of an action under an ID of its own.
export const duplicateAction = a => ({
  ...actionFromApi(actionPayload(a)),
  id: newActionID(),
})

// How many people and roles an action tells.
export const recipientCount = a => a.notifyUserIDs.length + a.notifyRoles.length
