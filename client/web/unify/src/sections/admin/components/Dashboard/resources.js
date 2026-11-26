import { resourceKind } from '@planetcrust/human-vue'

// The inventory the dashboard shows: one row per resource the stats endpoint
// counts, in display order, with its kind (icon and hue), where a click
// lands and how its statuses stack. Status keys not listed here are still shown, after the listed ones.
export const RESOURCES = [
  {
    key: 'users',
    kind: 'system:user',
    icon: resourceKind('system:user').icon,
    route: { name: 'system.users' },
    statuses: ['active', 'suspended', 'deleted'],
  },
  {
    key: 'roles',
    kind: 'system:role',
    icon: resourceKind('system:role').icon,
    route: { name: 'system.roles' },
    statuses: ['active', 'archived', 'deleted'],
  },
  {
    key: 'userGroups',
    kind: 'system:user-group',
    icon: resourceKind('system:user-group').icon,
    route: { name: 'system.userGroups' },
    statuses: ['active', 'archived', 'deleted'],
  },
  {
    key: 'projects',
    kind: 'system:project',
    icon: resourceKind('system:project').icon,
    route: { name: 'project.list' },
    statuses: ['active', 'published', 'draft', 'suspended', 'archived', 'deprecated', 'deleted'],
  },
  {
    key: 'namespaces',
    kind: 'compose:namespace',
    icon: resourceKind('compose:namespace').icon,
    route: { name: 'namespace.list' },
    statuses: ['active', 'disabled', 'deleted'],
  },
  {
    key: 'modules',
    kind: 'compose:module',
    icon: resourceKind('compose:module').icon,
    route: { name: 'namespace.list' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'workflows',
    kind: 'automation:workflow',
    icon: resourceKind('automation:workflow').icon,
    route: { name: 'automation.workflows' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'taqs',
    kind: 'automation:ng-automation',
    icon: resourceKind('automation:ng-automation').icon,
    route: { name: 'automation.taq' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'agents',
    kind: 'system:agent',
    icon: resourceKind('system:agent').icon,
    route: { name: 'agentic' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'chatbots',
    kind: 'system:chatbot',
    icon: resourceKind('system:chatbot').icon,
    route: { name: 'chatbot' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'llmProviders',
    kind: 'system:llm-provider',
    icon: resourceKind('system:llm-provider').icon,
    route: { name: 'system.llmProviders' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'connections',
    kind: 'system:connection',
    icon: resourceKind('system:connection').icon,
    route: { name: 'system.connections' },
    statuses: ['active', 'draft', 'deleted'],
  },
  {
    key: 'dataSources',
    kind: 'system:dal-connection',
    icon: resourceKind('system:dal-connection').icon,
    route: { name: 'system.dataSources' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'templates',
    kind: 'system:template',
    icon: resourceKind('system:template').icon,
    route: { name: 'system.templates' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'applications',
    kind: 'system:application',
    icon: resourceKind('system:application').icon,
    route: { name: 'system.applications' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'authClients',
    kind: 'system:auth-client',
    icon: resourceKind('system:auth-client').icon,
    route: { name: 'system.authClients' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
]

// The hue a tile's icon is drawn in: its kind's, as everywhere else.
export const tileHue = r => resourceKind(r.kind)?.hue || 'gray'

// The switch above the tiles: the admin drawer's headings, with Projects for
// the one kind none of them holds. A tile sits in its kind's concern's group.
export const GROUPS = ['access', 'ai', 'data', 'automation', 'interfaces', 'projects']
const CONCERN_GROUP = {
  access: 'access',
  ai: 'ai',
  data: 'data',
  automation: 'automation',
  interface: 'interfaces',
  rules: 'projects',
}
export const tileGroup = r => CONCERN_GROUP[resourceKind(r.kind)?.concern] || ''

// The groups some of these tiles fall in, in switch order.
export const groupsOf = tiles => GROUPS.filter(g => tiles.some(t => t.group === g))

// The tiles a group shows; 'all' shows every one.
export const tilesIn = (tiles, group) =>
  group === 'all' ? tiles : tiles.filter(t => t.group === group)

// Statuses that mean "in use": the number a tile leads with.
export const LIVE_STATUSES = ['active', 'enabled', 'published']

// Run outcomes, worst first for the stacked chart; the non-terminal states
// fold into one "running" series.
export const WORKFLOW_OUTCOMES = [
  { key: 'failed', from: ['failed'] },
  { key: 'running', from: ['started', 'prompted', 'suspended'] },
  { key: 'canceled', from: ['canceled'] },
  { key: 'completed', from: ['completed'] },
]

export const TAQ_OUTCOMES = [
  { key: 'failed', from: ['failed'] },
  { key: 'running', from: ['created', 'running', 'paused'] },
  { key: 'canceled', from: ['cancelled'] },
  { key: 'completed', from: ['completed'] },
]

// Statuses a resource may report, ordered so a stacked bar reads live → gone.
export function orderedStatuses(resource, status) {
  const listed = resource.statuses.filter(k => status[k] !== undefined)
  const extra = Object.keys(status)
    .filter(k => !resource.statuses.includes(k))
    .sort()
  return [...listed, ...extra]
}

export function liveCount(status) {
  return LIVE_STATUSES.reduce((sum, k) => sum + (status[k] || 0), 0)
}

// Sums the raw per-status series of a runs section into the display outcomes.
export function foldOutcomes(runs, outcomes, length) {
  const byStatus = {}
  const series = {}
  for (const o of outcomes) {
    byStatus[o.key] = o.from.reduce((sum, k) => sum + (runs?.byStatus?.[k] || 0), 0)
    const s = new Array(length).fill(0)
    for (const k of o.from) {
      const src = runs?.series?.[k] || []
      for (let i = 0; i < length; i++) s[i] += src[i] || 0
    }
    series[o.key] = s
  }
  return { byStatus, series }
}
