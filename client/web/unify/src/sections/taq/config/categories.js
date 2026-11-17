import { CONCERN_HUES } from '@planetcrust/human-vue/src/utils/hues'
import { RESOURCE_KINDS } from '@planetcrust/human-vue/src/utils/resourceKinds'

// The step and trigger categories of the TAQ builder under the console's
// concern headings. Headings, and the categories under each, are listed by
// how often a TAQ reaches for them, most used first; a category not listed
// here follows the listed ones, alphabetically. A category that is a resource
// kind is drawn in that kind's glyph and hue, as everywhere else; any other in
// its heading's concern hue. A category the server adds later sits under
// Automation. A connector's steps
// and triggers (a construct the server sends with a group icon) sit under
// Connectors, one category per connector, apart from any built-in category
// of the same name.

const kindIcon = type => RESOURCE_KINDS[type].icon.replace(/^pi pi-/, '')

// The resource kind a category is, where it is one.
export const CATEGORY_KINDS = {
  records: 'compose:record',
  attachments: 'system:attachment',
  workflows: 'automation:workflow',
  script: 'corredor:script',
  system: 'console:system',
  general: 'automation:ng-automation',
  agents: 'system:agent',
  chatbot: 'system:chatbot',
  users: 'system:user',
  roles: 'system:role',
  email: 'console:email',
  notifications: 'system:notification',
  reminders: 'system:reminder',
  templates: 'system:template',
}

export const HEADINGS = [
  { key: 'data', concern: 'data', categories: ['records', 'attachments'] },
  {
    key: 'interface',
    concern: 'interface',
    categories: ['email', 'notifications', 'templates', 'reminders'],
  },
  {
    key: 'automation',
    concern: 'automation',
    categories: ['branches', 'loops', 'system', 'workflows', 'script', 'general'],
  },
  { key: 'ai', concern: 'ai', categories: ['agents', 'chatbot'] },
  { key: 'access', concern: 'access', categories: ['users', 'roles'] },
  { key: 'providers', concern: 'providers', categories: ['http'] },
  { key: 'connectors', concern: 'providers', categories: [] },
  { key: 'housekeeping', concern: 'housekeeping', categories: ['logging'] },
]

// Each category's glyph, a PrimeIcons name.
export const CATEGORY_ICONS = {
  ...Object.fromEntries(Object.entries(CATEGORY_KINDS).map(([c, type]) => [c, kindIcon(type)])),
  branches: 'directions-alt',
  loops: 'refresh',
  http: 'arrow-up-right',
  logging: 'align-left',
}

export const FALLBACK_HEADING = 'automation'
export const CONNECTOR_HEADING = 'connectors'

// A category's id from its label, as the picker keys it.
export function categoryId(label) {
  return (label || '')
    .toLowerCase()
    .replace(/\s+/g, '-')
    .replace(/[^\w-]/g, '')
}

const HEADING_OF = Object.fromEntries(HEADINGS.flatMap(h => h.categories.map(c => [c, h.key])))

// The connector a catalog step or trigger belongs to — its name and logo —
// or undefined for a built-in one.
export function connectorOf(construct) {
  if (!construct?.groupIcon) return undefined
  return { name: construct.groups?.[0] || '', logo: construct.groupIcon }
}

// The picker's key for a category: a connector's is apart from a built-in
// category of the same name.
export function categoryKey(label, connector = false) {
  return connector ? `connector:${categoryId(label)}` : categoryId(label)
}

// The heading a category sits under.
export function headingOf(label, { connector = false } = {}) {
  if (connector) return CONNECTOR_HEADING
  return HEADING_OF[categoryId(label)] || FALLBACK_HEADING
}

// The hue a category is drawn in: its kind's, else its heading's.
export function hueOfCategory(label, { connector = false } = {}) {
  const type = connector ? undefined : CATEGORY_KINDS[categoryId(label)]
  return type ? RESOURCE_KINDS[type].hue : hueOfHeading(headingOf(label, { connector }))
}

export function hueOfHeading(key) {
  const heading = HEADINGS.find(h => h.key === key)
  return CONCERN_HUES[heading?.concern] || CONCERN_HUES[FALLBACK_HEADING]
}

// The tile a category is drawn with: its heading, that heading's hue, and its
// glyph — or, for a connector's (`groupIcon` set), the connector to draw.
export function categoryTile(label, groupIcon) {
  const connector = groupIcon ? { name: label, logo: groupIcon } : undefined
  const heading = headingOf(label, { connector: !!connector })
  const name = CATEGORY_ICONS[categoryId(label)]
  return {
    heading,
    hue: hueOfCategory(label, { connector: !!connector }),
    icon: connector ? undefined : { type: 'name', value: name || 'folder' },
    connector,
  }
}

// The hue of a catalog step or trigger, by its first group.
export function hueOfGroup(groups, { connector = false } = {}) {
  return hueOfCategory(groups?.[0], { connector })
}

// How a catalog step or trigger is tiled: its category's hue and, for a
// connector's, the connector. One the catalog does not hold is Automation's.
function constructTile(construct) {
  const connector = connectorOf(construct)
  return { hue: hueOfGroup(construct?.groups, { connector: !!connector }), connector }
}

// The tile of a step on the canvas, from its catalog function.
export function stepTile(ref, functions) {
  return constructTile(functions?.find(f => f.ref === ref))
}

// The tile of a trigger on the canvas, from its catalog trigger matched on
// event and resource.
export function triggerTile(eventType, resourceType, triggers) {
  return constructTile(
    triggers?.find(t => t.eventType === eventType && t.resourceType === resourceType) ||
      triggers?.find(t => t.eventType === eventType),
  )
}

export const stepHue = (ref, functions) => stepTile(ref, functions).hue
export const triggerHue = (eventType, resourceType, triggers) =>
  triggerTile(eventType, resourceType, triggers).hue

// Orders the categories under one heading: listed ones by their place in
// HEADINGS, then the rest by label.
export function byUsage(headingKey) {
  const listed = HEADINGS.find(h => h.key === headingKey)?.categories || []
  const rank = c => {
    const i = listed.indexOf(c.id)
    return i < 0 ? listed.length : i
  }
  return (a, b) => rank(a) - rank(b) || a.label.localeCompare(b.label)
}
