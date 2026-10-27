// A monitoring rule's actions: the Manage requests it files each time it
// fires, each a template with who it is assigned to and who is told. Labels
// resolve under `project.console.monitoringRules.actions`.
import { filledFields } from './requests'

// The request types an action can file.
export const ACTION_TYPES = ['incident', 'feature_request', 'privacy_request', 'task', 'review']

// The project roles whose holders an action can tell.
export const NOTIFY_ROLES = [
  'project-owner',
  'builder',
  'governance-owner',
  'executive-authority',
  'data-protection-officer',
]

let seq = 0

// An ID of an action's own, stable within its rule.
export const newActionID = () => `a${Date.now().toString(36)}${(seq++).toString(36)}`

export const blankAction = (type, title = '') => ({
  id: newActionID(),
  type,
  title,
  description: '',
  priority: 'medium',
  fields: {},
  assigneeID: '',
  notifyUserIDs: [],
  notifyRoles: [],
  message: '',
})

const strings = v => (Array.isArray(v) ? v.map(String) : [])

export const actionFromApi = raw => ({
  id: raw.id || '',
  type: raw.type || 'incident',
  title: raw.title || '',
  description: raw.description || '',
  priority: raw.priority || 'medium',
  fields: { ...(raw.fields || {}) },
  assigneeID: raw.assigneeID || '',
  notifyUserIDs: strings(raw.notifyUserIDs),
  notifyRoles: strings(raw.notifyRoles),
  message: raw.message || '',
})

// What a save sends of an action, trimmed the way the server keeps it.
export const actionPayload = a => ({
  id: a.id,
  type: a.type,
  title: a.title.trim(),
  description: a.description.trim(),
  priority: a.priority,
  fields: filledFields(a.fields),
  assigneeID: a.assigneeID,
  notifyUserIDs: [...a.notifyUserIDs],
  notifyRoles: [...a.notifyRoles],
  message: a.message.trim(),
})

// A copy of an action under an ID of its own.
export const duplicateAction = a => ({
  ...actionFromApi(actionPayload(a)),
  id: newActionID(),
})

// How many people and roles an action tells.
export const recipientCount = a => a.notifyUserIDs.length + a.notifyRoles.length
