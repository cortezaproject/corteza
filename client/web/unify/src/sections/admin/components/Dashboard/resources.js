import { resourceKind } from '@planetcrust/human-vue'

// The inventory the dashboard shows: one row per resource the stats endpoint
// counts, in display order, with its kind's icon and hue, where a click
// lands and how its statuses stack. Status keys not listed here are still shown, after the listed ones.
export const RESOURCES = [
  {
    key: 'users',
    ...resourceKind('system:user'),
    route: { name: 'system.users' },
    statuses: ['active', 'suspended', 'deleted'],
  },
  {
    key: 'roles',
    ...resourceKind('system:role'),
    route: { name: 'system.roles' },
    statuses: ['active', 'archived', 'deleted'],
  },
  {
    key: 'userGroups',
    ...resourceKind('system:user-group'),
    route: { name: 'system.userGroups' },
    statuses: ['active', 'archived', 'deleted'],
  },
  {
    key: 'projects',
    ...resourceKind('system:project'),
    route: { name: 'project.list' },
    statuses: ['active', 'published', 'draft', 'suspended', 'archived', 'deprecated', 'deleted'],
  },
  {
    key: 'namespaces',
    ...resourceKind('compose:namespace'),
    route: { name: 'namespace.list' },
    statuses: ['active', 'disabled', 'deleted'],
  },
  {
    key: 'modules',
    ...resourceKind('compose:module'),
    route: { name: 'namespace.list' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'workflows',
    ...resourceKind('automation:workflow'),
    route: { name: 'automation.workflows' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'taqs',
    ...resourceKind('automation:ng-automation'),
    route: { name: 'automation.taq' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'agents',
    ...resourceKind('system:agent'),
    route: { name: 'agentic' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'chatbots',
    ...resourceKind('system:chatbot'),
    route: { name: 'chatbot' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'llmProviders',
    ...resourceKind('system:llm-provider'),
    route: { name: 'system.llmProviders' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'connections',
    ...resourceKind('system:connection'),
    route: { name: 'system.connections' },
    statuses: ['active', 'draft', 'deleted'],
  },
  {
    key: 'dataSources',
    ...resourceKind('system:dal-connection'),
    route: { name: 'system.dataSources' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'templates',
    ...resourceKind('system:template'),
    route: { name: 'system.templates' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'applications',
    ...resourceKind('system:application'),
    route: { name: 'system.applications' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'authClients',
    ...resourceKind('system:auth-client'),
    route: { name: 'system.authClients' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
]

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
