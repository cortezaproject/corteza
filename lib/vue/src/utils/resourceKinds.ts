import { hue } from './hues'
import type { HueName } from './hues'

// The icon and hue of each kind of resource, wherever the console shows one —
// a nav entry, a list heading, a register card, a type chip, an event log
// group. Keyed by RBAC type without its "corteza::" prefix; a console
// destination that lists no resource (settings, permissions, a component's
// group) is keyed "console:<name>". One glyph names one thing; hues repeat.
// An instance's own icon or colour (a module's, a project's, an
// application's logo) takes precedence over these.

export interface ResourceKind {
  icon: string
  hue: HueName
}

const kind = (icon: string, hue: HueName): ResourceKind => ({ icon: `pi ${icon}`, hue })

export const RESOURCE_KINDS = {
  'compose:namespace': kind('pi-box', 'indigo'),
  'compose:module': kind('pi-database', 'indigo'),
  'compose:record': kind('pi-table', 'indigo'),
  'compose:page': kind('pi-th-large', 'blue'),
  'compose:page-layout': kind('pi-objects-column', 'blue'),
  'compose:chart': kind('pi-chart-bar', 'teal'),
  'system:report': kind('pi-chart-line', 'teal'),

  'automation:ng-automation': kind('pi-bolt', 'orange'),
  'automation:workflow': kind('pi-sitemap', 'teal'),
  'automation:session': kind('pi-play', 'orange'),
  'automation:trigger': kind('pi-flag', 'orange'),
  'corredor:script': kind('pi-file-edit', 'amber'),

  'system:agent': kind('pi-sparkles', 'violet'),
  'system:llm-provider': kind('pi-microchip-ai', 'violet'),
  'system:project-ai-system': kind('pi-microchip', 'violet'),
  'system:knowledge-base': kind('pi-book', 'violet'),
  'system:project-knowledge-register': kind('pi-bookmark', 'violet'),
  'system:ai-conversation': kind('pi-comment', 'violet'),
  'system:chatbot': kind('pi-comments', 'red'),
  'system:chatbot-session': kind('pi-history', 'red'),
  'system:application': kind('pi-window-maximize', 'teal'),

  'system:user': kind('pi-user', 'emerald'),
  'system:auth': kind('pi-sign-in', 'emerald'),
  'system:user-group': kind('pi-users', 'emerald'),
  'system:role': kind('pi-id-card', 'purple'),
  'system:auth-client': kind('pi-key', 'blue'),
  'system:connection': kind('pi-link', 'emerald'),
  'system:dal-connection': kind('pi-server', 'indigo'),
  'system:template': kind('pi-file', 'amber'),

  'system:project': kind('pi-folder', 'blue'),
  'system:project-policy': kind('pi-file-check', 'blue'),
  'system:project-sensitive-data': kind('pi-eye-slash', 'teal'),
  'system:project-dpia': kind('pi-clipboard', 'teal'),
  'system:project-fria-scenario': kind('pi-exclamation-triangle', 'red'),
  'system:project-risk-framework': kind('pi-list-check', 'rose'),
  'system:project-runtime-enforcement': kind('pi-ban', 'rose'),
  'system:project-monitoring-rule': kind('pi-wave-pulse', 'blue'),
  'system:project-request': kind('pi-ticket', 'amber'),
  'system:project-privacy-notice': kind('pi-megaphone', 'teal'),

  'system:queue': kind('pi-inbox', 'orange'),
  'system:notification': kind('pi-bell', 'amber'),
  'system:reminder': kind('pi-clock', 'amber'),
  'system:attachment': kind('pi-paperclip', 'gray'),
  'system:resource-translation': kind('pi-language', 'gray'),
  'system:apigw-route': kind('pi-directions', 'indigo'),
  'federation:node': kind('pi-share-alt', 'teal'),

  'console:dashboard': kind('pi-home', 'blue'),
  'console:system': kind('pi-cog', 'rose'),
  'console:compose': kind('pi-pen-to-square', 'indigo'),
  'console:automation': kind('pi-sync', 'orange'),
  'console:federation': kind('pi-globe', 'teal'),
  'console:ui': kind('pi-desktop', 'green'),
  'console:theming': kind('pi-palette', 'green'),
  'console:navigation': kind('pi-bars', 'green'),
  'console:location': kind('pi-map-marker', 'green'),
  'console:settings': kind('pi-wrench', 'rose'),
  'console:permissions': kind('pi-lock', 'purple'),
  'console:action-log': kind('pi-list', 'blue'),
  'console:mcp-history': kind('pi-arrow-right-arrow-left', 'violet'),
  'console:email': kind('pi-envelope', 'amber'),
  'console:labels': kind('pi-tags', 'blue'),
  'console:code-snippets': kind('pi-code', 'teal'),
  'console:profiler': kind('pi-gauge', 'indigo'),
  'console:search': kind('pi-search', 'slate'),
} satisfies Record<string, ResourceKind>

export type ResourceKindType = keyof typeof RESOURCE_KINDS

// Types shown as the kind they belong to.
const ALIASES: Record<string, ResourceKindType> = {
  'system:configured-connection': 'system:connection',
  'system:apigw-filter': 'system:apigw-route',
  'system:project-ai-system-entry': 'system:project-ai-system',
  'system:auth-session': 'system:auth',
  'system:auth-oa2token': 'system:auth',
  'system:auth-confirmed-client': 'system:auth',
  'system:credential': 'system:auth',
  'compose:module-field': 'compose:module',
  'compose:record-revision': 'compose:record',
  'compose:attachment': 'system:attachment',
  'system:role-member': 'system:role',
  'system:queue-message': 'system:queue',
  'system:dal-schema-alteration': 'system:dal-connection',
  'system:dal-sensitivity-level': 'system:dal-connection',
  'system:settings': 'console:settings',
  'system:project-backlog-item': 'system:project',
  'system:project-feature': 'system:project',
  'system:project-incident': 'system:project',
  'system:project-member': 'system:project',
  'system:project-privacy': 'system:project',
  'system:project-review': 'system:project',
  'system:project-task': 'system:project',
}

const own = (o: object, k: string) => Object.prototype.hasOwnProperty.call(o, k)

// The kind of "corteza::compose:module/1/2", "corteza::compose:module" or
// "compose:module"; undefined for a type the table does not hold.
export function resourceKind(type?: string | null): ResourceKind | undefined {
  const key = String(type || '')
    .split('/')[0]
    .replace(/^corteza::/, '')
  if (own(ALIASES, key)) return RESOURCE_KINDS[ALIASES[key]]
  return own(RESOURCE_KINDS, key) ? RESOURCE_KINDS[key as ResourceKindType] : undefined
}

// The tint a topbar button takes while what it opens is open: the soft tile
// of that kind.
export const openTint = (type: ResourceKindType): string => hue(RESOURCE_KINDS[type].hue).tint
