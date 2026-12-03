import { CONCERN_HUES, hue } from './hues'
import type { Concern, HueName } from './hues'

// The icon, concern and hue of each kind of resource, wherever the console
// shows one — a nav entry, a page header, a register card, a type chip, a
// spotlight row, an event log group. The one place a kind's look is set:
// nothing else picks a glyph or hue for a kind. Keyed by RBAC type without
// its "corteza::" prefix; a console destination that lists no resource
// (settings, permissions, a component's group) is keyed "console:<name>".
// A kind's hue is its concern's (CONCERN_HUES) unless the entry names one.
// One glyph names one thing; hues repeat. An instance's own icon or colour
// (a module's, a project's, an application's logo) takes precedence.

export interface ResourceKind {
  icon: string
  concern: Concern
  hue: HueName
}

const kind = (icon: string, concern: Concern, own?: HueName): ResourceKind => ({
  icon: `pi ${icon}`,
  concern,
  hue: own ?? CONCERN_HUES[concern],
})

export const RESOURCE_KINDS = {
  'compose:namespace': kind('pi-box', 'interface'),
  'compose:module': kind('pi-database', 'data'),
  'compose:record': kind('pi-table', 'data'),
  'compose:page': kind('pi-file-o', 'interface'),
  'compose:page-layout': kind('pi-objects-column', 'interface'),
  'compose:chart': kind('pi-chart-bar', 'interface', 'teal'),

  'automation:ng-automation': kind('pi-bolt', 'automation'),
  'automation:workflow': kind('pi-sitemap', 'automation'),
  'automation:session': kind('pi-play', 'automation'),
  'automation:trigger': kind('pi-flag', 'automation'),
  'corredor:script': kind('pi-file-edit', 'automation'),
  'system:queue': kind('pi-inbox', 'automation'),

  'system:agent': kind('pi-sparkles', 'ai'),
  'system:llm-provider': kind('pi-microchip-ai', 'ai'),
  'system:project-ai-system': kind('pi-microchip', 'ai'),
  'system:knowledge-base': kind('pi-book', 'ai'),
  'system:project-knowledge-register': kind('pi-bookmark', 'ai'),
  'system:ai-conversation': kind('pi-comment', 'ai'),

  'system:application': kind('pi-th-large', 'interface'),
  'system:template': kind('pi-file', 'interface'),
  'system:notification': kind('pi-bell', 'interface'),
  'system:reminder': kind('pi-clock', 'interface'),
  'system:chat-room': kind('pi-at', 'interface'),
  'system:project-external-form': kind('pi-receipt', 'interface'),
  'system:project-pwa': kind('pi-mobile', 'interface'),
  'system:chatbot': kind('pi-comments', 'interface'),

  'system:user': kind('pi-user', 'access'),
  'system:auth': kind('pi-sign-in', 'access'),
  'system:user-group': kind('pi-users', 'access'),
  'system:role': kind('pi-id-card', 'access'),
  'system:auth-client': kind('pi-key', 'access'),
  'system:tenant': kind('pi-building', 'access'),

  'system:connection': kind('pi-link', 'data'),
  'system:dal-connection': kind('pi-server', 'data'),
  'system:dml-connection': kind('pi-file-import', 'data'),
  'system:attachment': kind('pi-paperclip', 'housekeeping'),
  'system:resource-translation': kind('pi-language', 'housekeeping'),
  'system:chatbot-session': kind('pi-history', 'housekeeping'),

  'system:project': kind('pi-folder', 'rules'),
  'system:project-policy': kind('pi-file-check', 'rules'),
  'system:project-sensitive-data': kind('pi-eye-slash', 'privacy'),
  'system:project-dpia': kind('pi-clipboard', 'privacy'),
  'system:project-privacy-notice': kind('pi-megaphone', 'privacy'),
  'system:project-fria-scenario': kind('pi-exclamation-triangle', 'risk'),
  'system:project-risk-framework': kind('pi-sliders-h', 'risk'),
  'system:project-runtime-enforcement': kind('pi-ban', 'risk'),
  'system:project-monitoring-rule': kind('pi-wave-pulse', 'risk'),
  'system:project-request': kind('pi-ticket', 'housekeeping'),
  'system:project-cdn': kind('pi-cloud-download', 'providers'),
  'system:label-definition': kind('pi-tag', 'housekeeping'),

  'system:apigw-route': kind('pi-directions', 'data'),
  'federation:node': kind('pi-share-alt', 'data'),

  'console:gate': kind('pi-check-circle', 'rules'),
  'console:compliance': kind('pi-list-check', 'rules'),
  'console:infra-provider': kind('pi-cloud', 'providers'),

  'console:dashboard': kind('pi-home', 'housekeeping'),
  'console:system': kind('pi-cog', 'housekeeping'),
  'console:compose': kind('pi-pen-to-square', 'data'),
  'console:files': kind('pi-upload', 'data'),
  'console:projects': kind('pi-folder-open', 'data'),
  'console:automation': kind('pi-sync', 'automation'),
  'console:federation': kind('pi-globe', 'providers'),
  'console:ui': kind('pi-desktop', 'interface'),
  'console:theming': kind('pi-palette', 'interface'),
  'console:navigation': kind('pi-bars', 'interface'),
  'console:location': kind('pi-map-marker', 'interface'),
  'console:settings': kind('pi-wrench', 'housekeeping'),
  'console:permissions': kind('pi-lock', 'access'),
  'console:security': kind('pi-shield', 'access'),
  'console:action-log': kind('pi-list', 'housekeeping'),
  'console:mcp-history': kind('pi-arrow-right-arrow-left', 'ai'),
  'console:email': kind('pi-envelope', 'data'),
  'console:labels': kind('pi-tags', 'data'),
  'console:code-snippets': kind('pi-code', 'interface'),
  'console:profiler': kind('pi-gauge', 'providers'),
  'console:search': kind('pi-search', 'housekeeping'),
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
  'system:chatbot-session-step': 'system:chatbot-session',
  'system:chatbot-session-handoff': 'system:chatbot-session',
  'system:project-submission': 'console:compliance',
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

// Text as a screen prints it: every RBAC key in it without its "corteza::"
// prefix. A key is shown only this way; the full one is for the API.
export const plainKeys = (text?: string | null): string =>
  String(text ?? '').replace(/corteza::/g, '')

// The tint a topbar button takes while what it opens is open: the soft tile
// of that kind.
export const openTint = (type: ResourceKindType): string => hue(RESOURCE_KINDS[type].hue).tint
