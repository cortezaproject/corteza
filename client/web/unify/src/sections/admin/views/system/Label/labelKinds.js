// The kinds of resource a label can sit on, as the label table names them:
// the RBAC type a CTypeChip draws, the general.label key that names the kind,
// and the list a label opens filtered to it, where that list filters by label.
export const LABEL_KINDS = {
  'compose:namespace': { resource: 'compose:namespace', name: 'namespace' },
  'compose:module': { resource: 'compose:module', name: 'module' },
  'compose:page': { resource: 'compose:page', name: 'page' },
  'compose:chart': { resource: 'compose:chart', name: 'chart' },
  agent: {
    resource: 'system:agent',
    name: 'agent',
    list: key => ({ name: 'agentic', query: { labels: key } }),
  },
  chatbot: { resource: 'system:chatbot', name: 'chatbot' },
  knowledgeBase: { resource: 'system:knowledge-base', name: 'knowledge-base' },
  application: { resource: 'system:application', name: 'application' },
  authClient: { resource: 'system:auth-client', name: 'auth-client' },
  role: { resource: 'system:role', name: 'role' },
  userGroup: { resource: 'system:user-group', name: 'user-group' },
  template: { resource: 'system:template', name: 'template' },
  user: { resource: 'system:user', name: 'user' },
  connection: { resource: 'system:connection', name: 'connection' },
  configuredConnection: { resource: 'system:configured-connection', name: 'configured-connection' },
  workflow: { resource: 'automation:workflow', name: 'workflow' },
  executable: { resource: 'automation:ng-automation', name: 'taq' },
}

// The resources carrying a label, one row per kind, most used first.
export function usageRows(kinds = {}) {
  return Object.entries(kinds)
    .map(([kind, count]) => ({ kind, count, ...(LABEL_KINDS[kind] || { name: '' }) }))
    .sort((a, b) => b.count - a.count || a.kind.localeCompare(b.kind))
}
