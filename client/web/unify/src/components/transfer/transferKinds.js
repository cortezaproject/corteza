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
  taq: 'automation:ng-automation',
  automation: 'automation:ng-automation',
  role: 'system:role',
  application: 'system:application',
  template: 'system:template',
  project: 'system:project',
  settings: 'system:settings',
  user: 'system:user',
  'user-group': 'system:user-group',
  connection: 'system:connection',
  'configured-connection': 'system:configured-connection',
  'dal-connection': 'system:dal-connection',
  'llm-provider': 'system:llm-provider',
  agent: 'system:agent',
  chatbot: 'system:chatbot',
  'knowledge-base': 'system:knowledge-base',
  'auth-client': 'system:auth-client',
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

// The selector an export takes for one resource: a namespace, a workflow, a
// TAQ, a role or a template by its handle (or ID), an application by its
// name, a module, page or chart by its namespace's and its own.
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

// Whether a module, page or chart may go into an export: its namespace lets the
// caller export that kind and the item lets the caller export it, and the
// namespace is not a project's
const mayExportIn = (toggle, own) => (namespace, item) =>
  !!namespace?.[toggle] && !!item?.[own] && !inProject(namespace.projectID)

export const mayExportModule = mayExportIn('canExportModules', 'canExportModule')
export const mayExportPage = mayExportIn('canExportPages', 'canExportPage')
export const mayExportChart = mayExportIn('canExportCharts', 'canExportChart')

// Whether a workflow may go into an export: the caller may export it, and it
// is not a project's, for the same reason
export const mayExportWorkflow = workflow =>
  !!workflow?.canExportWorkflow && !inProject(workflow.projectID)

// Whether a TAQ may go into an export: a saved one outside a project, chosen
// by its handle, that the caller may export
export const mayExportTAQ = taq =>
  !!taq?.automationID && !!taq.handle && !!taq.canExportNgAutomation && !inProject(taq.projectID)

// The roles every instance defines for itself; they never travel
const BUILTIN_ROLES = ['super-admin', 'authenticated', 'anonymous']

// Whether a role is one the platform defines on every instance
export const builtinRole = role =>
  !!role?.isSystem ||
  !!role?.isBypass ||
  BUILTIN_ROLES.includes(String(role?.handle || '').toLowerCase())

// Whether a role may go into an export: a saved one outside a project, with a
// handle, not built in, that the caller may export
export const mayExportRole = role =>
  !!role?.roleID &&
  !!role.handle &&
  !!role.canExportRole &&
  !inProject(role.projectID) &&
  !builtinRole(role)

// Whether an application may go into an export: a saved one outside a
// project, chosen by its name, that the caller may export
export const mayExportApplication = application =>
  !!application?.applicationID &&
  !!String(application.name || '').trim() &&
  !!application.canExportApplication &&
  !inProject(application.projectID)

// Whether a template may go into an export: a saved one outside a project
// that the caller may export
export const mayExportTemplate = template =>
  !!template?.templateID && !!template.canExportTemplate && !inProject(template.projectID)

// The selectors of the listed resources an export may take, each by its kind's
// rule: a TAQ, role, application, template or namespace of a list, or the
// modules, pages or charts of a namespace's list
export function listedSelectors(kind, items = [], namespace) {
  const list = items || []
  switch (kind) {
    case 'taq':
      return list.filter(mayExportTAQ).map(resourceSelector.taq)
    case 'role':
      return list.filter(mayExportRole).map(resourceSelector.role)
    case 'application':
      return list.filter(mayExportApplication).map(resourceSelector.application)
    case 'template':
      return list.filter(mayExportTemplate).map(resourceSelector.template)
    case 'namespace':
      return list
        .filter(mayExportNamespace)
        .map(n => exportSelector('namespace', n.slug || n.namespaceID))
    case 'module':
      return inNamespace(
        'module',
        list.filter(m => mayExportModule(namespace, m)),
        namespace,
        m => m.handle || m.moduleID,
      )
    case 'page':
      return inNamespace(
        'page',
        list.filter(p => mayExportPage(namespace, p)),
        namespace,
        p => p.handle || p.pageID,
      )
    case 'chart':
      return inNamespace(
        'chart',
        list.filter(c => mayExportChart(namespace, c)),
        namespace,
        c => c.handle || c.chartID,
      )
    default:
      return []
  }
}

// The selectors of a namespace's modules, pages or charts, each by its handle or ID
const inNamespace = (kind, items, namespace, handle) =>
  items.map(i => exportSelector(kind, handle(i), namespace.slug || namespace.namespaceID))

// The selector of a role, an application, a template or a TAQ as its list or
// editor holds it
export const resourceSelector = {
  role: r => exportSelector('role', r.handle),
  application: a => exportSelector('application', a.name),
  template: t => exportSelector('template', t.handle || t.templateID),
  taq: a => exportSelector('taq', a.handle),
}

// The order rows are listed in: a namespace, then what it holds, then
// workflows and TAQs, then roles, applications and templates, then the rest
// in the order TRANSFER_KINDS names them; an unknown kind comes last. Rows of
// one kind go by name.
const KIND_ORDER = Object.keys(TRANSFER_KINDS)
const rank = kind => {
  const at = KIND_ORDER.indexOf(kind)
  return at < 0 ? KIND_ORDER.length : at
}

export const compareTransferItems = (a, b) =>
  rank(a.kind) - rank(b.kind) ||
  String(a.name || a.handle || '').localeCompare(String(b.name || b.handle || ''))

export const sortTransferItems = (items = []) => [...(items || [])].sort(compareTransferItems)
