import { resourceKind } from '@planetcrust/human-vue'

// The resource kind of each short kind an export or import names (a bundle
// manifest, an import plan, an export plan), as the RBAC type resourceKinds.ts
// keys its glyph and hue by.
export const TRANSFER_KINDS = {
  namespace: 'compose:namespace',
  module: 'compose:module',
  'module-field': 'compose:module-field',
  page: 'compose:page',
  'page-layout': 'compose:page-layout',
  chart: 'compose:chart',
  workflow: 'automation:workflow',
  trigger: 'automation:trigger',
  automation: 'automation:ng-automation',
  project: 'system:project',
  settings: 'system:settings',
  role: 'system:role',
  user: 'system:user',
  'user-group': 'system:user-group',
  connection: 'system:connection',
  'dal-connection': 'system:dal-connection',
  'llm-provider': 'system:llm-provider',
  agent: 'system:agent',
  chatbot: 'system:chatbot',
  'knowledge-base': 'system:knowledge-base',
  application: 'system:application',
  'auth-client': 'system:auth-client',
  template: 'system:template',
  report: 'system:report',
  queue: 'system:queue',
}

const LABELS = 'general.transfer.kinds'

// How a row draws a short kind: the RBAC type for CTypeChip's `resource`, the
// kind's hue for its glyph and the kind's name, plural for a count above one.
// A kind the table does not hold is a plain chip named by the kind itself.
export function transferKind(kind, { t, te } = {}, count = 1) {
  const resource = TRANSFER_KINDS[kind] || ''
  const known = resource ? resourceKind(resource) : undefined
  const key = `${LABELS}.${kind}`
  const named = resource && t && (!te || te(key))
  return {
    resource: known ? resource : '',
    hue: known?.hue || '',
    label: named ? t(key, count) : String(kind || ''),
  }
}

// The selector an export takes for one resource: a namespace or a workflow by
// its handle, a module, page or chart by its namespace's and its own.
export function exportSelector(kind, handle, namespace = '') {
  return namespace ? `${kind}:${namespace}/${handle}` : `${kind}:${handle}`
}

// The selector of a row an export plan lists, whose handle already carries
// its namespace.
export const itemSelector = item => `${item.kind}:${item.handle}`

// Whether an ID names a project; a resource outside one carries none or '0'
export const inProject = projectID => !!projectID && String(projectID) !== '0'

// Whether a namespace may go into an export: the caller may export it, and it
// is not a project's, which travels only as the whole project package
export const mayExportNamespace = namespace =>
  !!namespace?.canExportNamespace && !inProject(namespace.projectID)

// Whether a workflow may go into an export: not a project's, for the same reason
export const mayExportWorkflow = workflow => !!workflow && !inProject(workflow.projectID)

// The order rows are listed in: a namespace, then what it holds, then
// automation, then the rest in the order TRANSFER_KINDS names them; an
// unknown kind comes last. Rows of one kind go by name.
const KIND_ORDER = Object.keys(TRANSFER_KINDS)
const rank = kind => {
  const at = KIND_ORDER.indexOf(kind)
  return at < 0 ? KIND_ORDER.length : at
}

export const compareTransferItems = (a, b) =>
  rank(a.kind) - rank(b.kind) ||
  String(a.name || a.handle || '').localeCompare(String(b.name || b.handle || ''))

export const sortTransferItems = (items = []) => [...(items || [])].sort(compareTransferItems)
