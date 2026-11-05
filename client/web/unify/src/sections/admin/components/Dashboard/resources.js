import { CONCERN_HUES, resourceKind } from '@planetcrust/human-vue'
import { adminNav, routeHue } from '../../sidebar/adminNav'

// The inventory the dashboard shows: one row per resource the stats endpoint
// counts, in display order, with its kind's icon, where a click
// lands and how its statuses stack. A resource the admin drawer does not list
// names the concern its icon is coloured by. Status keys not listed here are still shown, after the listed ones.
export const RESOURCES = [
  {
    key: 'users',
    icon: resourceKind('system:user').icon,
    route: { name: 'system.users' },
    statuses: ['active', 'suspended', 'deleted'],
  },
  {
    key: 'roles',
    icon: resourceKind('system:role').icon,
    route: { name: 'system.roles' },
    statuses: ['active', 'archived', 'deleted'],
  },
  {
    key: 'userGroups',
    icon: resourceKind('system:user-group').icon,
    route: { name: 'system.userGroups' },
    statuses: ['active', 'archived', 'deleted'],
  },
  {
    key: 'projects',
    icon: resourceKind('system:project').icon,
    route: { name: 'project.list' },
    statuses: ['active', 'published', 'draft', 'suspended', 'archived', 'deprecated', 'deleted'],
  },
  {
    key: 'namespaces',
    concern: 'data',
    icon: resourceKind('compose:namespace').icon,
    route: { name: 'namespace.list' },
    statuses: ['active', 'disabled', 'deleted'],
  },
  {
    key: 'modules',
    concern: 'data',
    icon: resourceKind('compose:module').icon,
    route: { name: 'namespace.list' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'workflows',
    icon: resourceKind('automation:workflow').icon,
    route: { name: 'automation.workflows' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'taqs',
    icon: resourceKind('automation:ng-automation').icon,
    route: { name: 'automation.taq' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'agents',
    concern: 'ai',
    icon: resourceKind('system:agent').icon,
    route: { name: 'agentic' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'chatbots',
    concern: 'ai',
    icon: resourceKind('system:chatbot').icon,
    route: { name: 'chatbot' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'llmProviders',
    icon: resourceKind('system:llm-provider').icon,
    route: { name: 'system.llmProviders' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'connections',
    icon: resourceKind('system:connection').icon,
    route: { name: 'system.connections' },
    statuses: ['active', 'draft', 'deleted'],
  },
  {
    key: 'dataSources',
    icon: resourceKind('system:dal-connection').icon,
    route: { name: 'system.dataSources' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'templates',
    icon: resourceKind('system:template').icon,
    route: { name: 'system.templates' },
    statuses: ['active', 'deleted'],
  },
  {
    key: 'applications',
    icon: resourceKind('system:application').icon,
    route: { name: 'system.applications' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
  {
    key: 'authClients',
    icon: resourceKind('system:auth-client').icon,
    route: { name: 'system.authClients' },
    statuses: ['enabled', 'disabled', 'deleted'],
  },
]

// The hue a tile's icon is drawn in: its drawer entry's, else its concern's;
// gray for one with neither, the way the drawer draws what spans every concern.
export const tileHue = r => routeHue(adminNav, r.route.name) || CONCERN_HUES[r.concern] || 'gray'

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
