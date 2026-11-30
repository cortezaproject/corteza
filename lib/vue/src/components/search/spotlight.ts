import type { ResourceKindType } from '../../utils/resourceKinds'

// One thing the spotlight can open. A place is a screen the app names; every
// other kind comes from the server's search or, for records, from discovery.
export interface SpotlightItem {
  kind: string
  name: string
  // a router path, or any router location for a place
  link?: string
  to?: unknown
  // an address outside the app, always opened in a new tab
  href?: string
  // the tile its resource was given: a preset icon in a hue (`color` from the
  // server), or an image; without either a row shows its kind's
  icon?: string
  hue?: string
  color?: string
  image?: string
  // a second line: where a place is, or the text that matched instead of the name
  sub?: string
  // the project a hit belongs to, when the caller reads that project
  project?: string
  // a workflow, TAQ or chatbot that is switched off
  disabled?: boolean
  // extra words a place answers to
  keywords?: string[]
  // what a place is for, its second line when a word other than its name found it
  about?: string
  // a discovery hit, for the record kind
  hit?: unknown
}

export interface SpotlightGroup {
  id: string
  kinds: string[]
}

// The kinds under each filter, in the order the list shows them
export const SPOTLIGHT_GROUPS: SpotlightGroup[] = [
  { id: 'places', kinds: ['place'] },
  { id: 'projects', kinds: ['project', 'policy', 'aiSystem'] },
  { id: 'apps', kinds: ['application', 'namespace', 'page'] },
  { id: 'modules', kinds: ['module'] },
  { id: 'charts', kinds: ['chart'] },
  { id: 'automation', kinds: ['workflow', 'taq', 'agent', 'chatbot'] },
  { id: 'people', kinds: ['user', 'role'] },
  { id: 'desk', kinds: ['request'] },
]

export const SPOTLIGHT_KIND_RESOURCE: Record<string, ResourceKindType> = {
  place: 'console:search',
  application: 'system:application',
  project: 'system:project',
  policy: 'system:project-policy',
  aiSystem: 'system:project-ai-system',
  namespace: 'compose:namespace',
  module: 'compose:module',
  page: 'compose:page',
  chart: 'compose:chart',
  workflow: 'automation:workflow',
  taq: 'automation:ng-automation',
  agent: 'system:agent',
  chatbot: 'system:chatbot',
  user: 'system:user',
  role: 'system:role',
  request: 'system:project-request',
  record: 'compose:record',
}

const fold = (s: string): string => s.toLowerCase().trim()

// How well a name answers a query: 4 the same, 3 starts with it, 2 a word
// starts with it, 1 holds it, 0 no match
export function matchScore(name: string, query: string): number {
  const n = fold(name || '')
  const q = fold(query || '')
  if (!q || !n) return 0
  if (n === q) return 4
  if (n.startsWith(q)) return 3
  const at = n.indexOf(q)
  if (at < 0) return 0
  return /[\s›/·._-]/.test(n[at - 1]) ? 2 : 1
}

// A word of a place's search words or of what it is for starts with the query
const answersTo = (item: SpotlightItem, query: string): boolean =>
  [...(item.keywords || []), item.about || ''].some(text => matchScore(text, query) >= 2)

// The places a query names, best match first: by name, then by a search word
// or what the place is for, which then shows as its second line
export function matchPlaces(places: SpotlightItem[], query: string): SpotlightItem[] {
  return places
    .map((item, at) => {
      const byName = matchScore(item.name, query)
      if (byName > 0) return { item, at, score: byName }
      if (!answersTo(item, query)) return { item, at, score: 0 }
      return { item: item.about ? { ...item, sub: item.about } : item, at, score: 1 }
    })
    .filter(p => p.score > 0)
    .sort((a, b) => b.score - a.score || a.at - b.at)
    .map(p => p.item)
}

export interface NamePart {
  text: string
  match: boolean
}

// A name cut at every place the query occurs, to draw the matches strong
export function highlightParts(name: string, query: string): NamePart[] {
  const q = fold(query || '')
  if (!q) return [{ text: name, match: false }]

  const parts: NamePart[] = []
  const lower = name.toLowerCase()
  let from = 0
  for (let at = lower.indexOf(q); at >= 0; at = lower.indexOf(q, from)) {
    if (at > from) parts.push({ text: name.slice(from, at), match: false })
    parts.push({ text: name.slice(at, at + q.length), match: true })
    from = at + q.length
  }
  if (from < name.length) parts.push({ text: name.slice(from), match: false })
  return parts
}

export const itemKey = (item: SpotlightItem): string => `${item.kind}:${item.link || item.name}`

export interface SpotlightSection {
  id: string
  items: SpotlightItem[]
}

export interface SpotlightResults {
  sections: SpotlightSection[]
  // how many items each filter holds, `all` included
  counts: Record<string, number>
  // the filters whose count is only what was asked for: more may match
  more: Record<string, boolean>
}

// Whether a kind among kinds came back with as many items as were asked for,
// so that more of it may match than are held. A limit of 0 asks for no count.
export function atLimit(items: SpotlightItem[], kinds: string[], limit: number): boolean {
  if (limit <= 0) return false
  const held: Record<string, number> = {}
  items.forEach(item => {
    held[item.kind] = (held[item.kind] || 0) + 1
  })
  return kinds.some(kind => (held[kind] || 0) >= limit)
}

// A filter's count as it is shown: with a plus when more may match
export const countLabel = (count: number, more: boolean): string =>
  more ? `${count}+` : `${count}`

// Items sorted into the filter groups, the same link kept once and each
// group's best matches first. limit is how many of each kind were asked for.
export function groupResults(items: SpotlightItem[], query: string, limit = 0): SpotlightResults {
  const seen = new Set<string>()
  const unique = items.filter(item => {
    const id = item.link || itemKey(item)
    if (seen.has(id)) return false
    seen.add(id)
    return true
  })

  const counts: Record<string, number> = { all: unique.length }
  const more: Record<string, boolean> = { all: false }
  const sections = SPOTLIGHT_GROUPS.map(group => {
    const all = unique
      .filter(item => group.kinds.includes(item.kind))
      .map((item, at) => ({ item, at, score: matchScore(item.name, query) }))
      .sort((a, b) => b.score - a.score || a.at - b.at)
      .map(scored => scored.item)
    counts[group.id] = all.length
    more[group.id] = group.id !== 'places' && atLimit(items, group.kinds, limit)
    more.all = more.all || more[group.id]
    return { id: group.id, items: all }
  }).filter(section => section.items.length > 0)

  return { sections, counts, more }
}

// What the spotlight keeps of the things a person opened: a short list in the
// browser, under that person's own key
export const RECENT_MAX = 6
const RECENT_KEY = 'spotlight-recent'

export const recentKey = (userID: string): string => `${RECENT_KEY}:${userID}`

export type RecentStore = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

// The list userID left in store; the key every user once shared is removed
export function loadRecent(store: RecentStore | null, userID: string): SpotlightItem[] {
  if (!store) return []
  try {
    store.removeItem(RECENT_KEY)
    if (!userID) return []
    const saved = JSON.parse(store.getItem(recentKey(userID)) || '[]')
    return Array.isArray(saved) ? saved.filter(i => i?.name && i?.link) : []
  } catch {
    return []
  }
}

export function saveRecent(store: RecentStore | null, userID: string, list: SpotlightItem[]): void {
  if (!store || !userID) return
  try {
    if (list.length) store.setItem(recentKey(userID), JSON.stringify(list))
    else store.removeItem(recentKey(userID))
  } catch {
    // the list still holds for this visit
  }
}

// The list with item, opened at link, put first
export function withRecent(
  list: SpotlightItem[],
  item: SpotlightItem,
  link: string,
): SpotlightItem[] {
  const entry: SpotlightItem = {
    kind: item.kind,
    name: item.name,
    link,
    ...(item.href ? { href: item.href } : {}),
    ...(item.project ? { project: item.project } : {}),
    icon: item.icon,
    hue: item.hue || item.color,
    image: item.image,
  }
  return [entry, ...list.filter(i => i.link !== link)].slice(0, RECENT_MAX)
}

// Ctrl+K or ⌘K, whatever Shift and Caps Lock make of the letter
export const isSpotlightShortcut = (e: {
  key?: string
  metaKey?: boolean
  ctrlKey?: boolean
  altKey?: boolean
}): boolean => !!(e.metaKey || e.ctrlKey) && !e.altKey && (e.key || '').toLowerCase() === 'k'

const PAGE_ROWS = 5

// The row a Page key lands on: a page further, stopping at either end
export function pageStep(at: number, count: number, down: boolean): number {
  if (count <= 0) return 0
  return Math.min(count - 1, Math.max(0, at + (down ? PAGE_ROWS : -PAGE_ROWS)))
}
