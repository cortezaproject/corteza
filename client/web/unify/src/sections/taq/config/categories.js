import { CONCERN_HUES } from '@planetcrust/human-vue/src/utils/hues'
import { RESOURCE_KINDS } from '@planetcrust/human-vue/src/utils/resourceKinds'

// The step and trigger categories of the TAQ builder under the console's
// concern headings. Headings, and the categories under each, are listed by
// how often a TAQ reaches for them, most used first; a category not listed
// here follows the listed ones, alphabetically. Every category under
// a heading is drawn in that concern's hue; its glyph is its resource kind's
// where it has one, so a category looks as it does in the admin drawer. A
// category the server adds later sits under Automation, and a connector's
// (a category whose steps carry a brand or image icon) under Providers.

const kindIcon = type => RESOURCE_KINDS[type].icon.replace(/^pi pi-/, '')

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
  { key: 'housekeeping', concern: 'housekeeping', categories: ['logging'] },
]

// Each category's glyph, a PrimeIcons name.
export const CATEGORY_ICONS = {
  records: kindIcon('compose:record'),
  attachments: kindIcon('system:attachment'),
  branches: 'directions-alt',
  loops: 'refresh',
  workflows: kindIcon('automation:workflow'),
  script: 'code',
  system: 'cog',
  general: 'bolt',
  agents: kindIcon('system:agent'),
  chatbot: kindIcon('system:chatbot'),
  users: kindIcon('system:user'),
  roles: kindIcon('system:role'),
  email: kindIcon('console:email'),
  notifications: kindIcon('system:notification'),
  reminders: kindIcon('system:reminder'),
  templates: kindIcon('system:template'),
  http: 'globe',
  logging: 'list',
}

export const FALLBACK_HEADING = 'automation'
export const CONNECTOR_HEADING = 'providers'

// A category's id from its label, as the picker keys it.
export function categoryId(label) {
  return (label || '')
    .toLowerCase()
    .replace(/\s+/g, '-')
    .replace(/[^\w-]/g, '')
}

const HEADING_OF = Object.fromEntries(HEADINGS.flatMap(h => h.categories.map(c => [c, h.key])))

const isImage = icon => !!icon && icon.type !== 'name'

// The heading a category sits under. `connector` marks a category whose steps
// carry a logo rather than a named icon.
export function headingOf(label, { connector = false } = {}) {
  const id = categoryId(label)
  if (HEADING_OF[id]) return HEADING_OF[id]
  return connector ? CONNECTOR_HEADING : FALLBACK_HEADING
}

export function hueOfHeading(key) {
  const heading = HEADINGS.find(h => h.key === key)
  return CONCERN_HUES[heading?.concern] || CONCERN_HUES[FALLBACK_HEADING]
}

// The tile a category is drawn with: its heading, that heading's hue, and its
// glyph — a connector's own logo (`logo`, an IconDef) where it has one.
export function categoryTile(label, logo) {
  const id = categoryId(label)
  const connector = isImage(logo)
  const heading = headingOf(label, { connector })
  const name = CATEGORY_ICONS[id]
  return {
    heading,
    hue: hueOfHeading(heading),
    icon: name
      ? { type: 'name', value: name }
      : connector
        ? logo
        : { type: 'name', value: 'folder' },
  }
}

// The hue of a catalog step or trigger, by its first group.
export function hueOfGroup(groups, { connector = false } = {}) {
  return hueOfHeading(headingOf(groups?.[0], { connector }))
}

// The hue of a step on the canvas: its catalog function's category's. A step
// the catalog does not hold is drawn as Automation.
export function stepHue(ref, functions) {
  const fn = functions?.find(f => f.ref === ref)
  return hueOfGroup(fn?.groups, { connector: isImage(fn?.groupIcon) || isImage(fn?.meta?.icon) })
}

// The hue of a trigger on the canvas: its catalog trigger's category's,
// matched on event and resource.
export function triggerHue(eventType, resourceType, triggers) {
  const tr =
    triggers?.find(t => t.eventType === eventType && t.resourceType === resourceType) ||
    triggers?.find(t => t.eventType === eventType)
  return hueOfGroup(tr?.groups, { connector: isImage(tr?.groupIcon) || isImage(tr?.meta?.icon) })
}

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
