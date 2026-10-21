// Govern › AI Systems: mapping between an API row and the record the register
// edits, and between an AI system's entries and the project's resource graph.
// Labels resolve under `project.console.aiSystems`.
import { hasRecorded } from './aiDocumentation'

// The resource kinds an AI system can be built from, in the order the picker
// groups them: the graph's node kind, the resource type an entry names and
// the hue its group and nodes take. A knowledge base is an entry kind the
// server accepts, but it is never picked: the card derives the knowledge
// bases from the modules the system includes.
export const ENTRY_KINDS = [
  { kind: 'module', type: 'corteza::compose:module', hue: 'indigo', icon: 'pi-database' },
  { kind: 'page', type: 'corteza::compose:page', hue: 'blue', icon: 'pi-window-maximize' },
  { kind: 'chart', type: 'corteza::compose:chart', hue: 'teal', icon: 'pi-chart-bar' },
  {
    kind: 'automation',
    type: 'corteza::automation:ng-automation',
    hue: 'orange',
    icon: 'pi-bolt',
  },
  { kind: 'workflow', type: 'corteza::automation:workflow', hue: 'amber', icon: 'pi-sitemap' },
  { kind: 'agent', type: 'corteza::system:agent', hue: 'violet', icon: 'pi-sparkles' },
  { kind: 'chatbot', type: 'corteza::system:chatbot', hue: 'red', icon: 'pi-comments' },
  {
    kind: 'connection',
    type: 'corteza::system:configured-connection',
    hue: 'emerald',
    icon: 'pi-link',
  },
  {
    kind: 'knowledge-base',
    type: 'corteza::system:knowledge-base',
    hue: 'slate',
    icon: 'pi-book',
    listed: true,
  },
]

// The register each kind of component is kept in, by REGISTER_SECTIONS key;
// a kind not named is read with the project.
export const ENTRY_REGISTERS = {
  automation: 'automations',
  workflow: 'automations',
  agent: 'agents',
  chatbot: 'chatbots',
  connection: 'connections',
  'knowledge-base': 'knowledgeBases',
}

const BY_KIND = Object.fromEntries(ENTRY_KINDS.map(k => [k.kind, k]))
const BY_TYPE = Object.fromEntries(ENTRY_KINDS.map(k => [k.type, k]))

export const isEntryKind = kind => !!BY_KIND[kind]

// Kinds picked from the graph, rather than listed apart.
export const isPickedKind = kind => !!BY_KIND[kind] && !BY_KIND[kind].listed

// The entry naming a graph node: "<resource type>/<id>".
export const entryRef = node => `${BY_KIND[node.kind].type}/${node.id}`

// The graph kind and id an entry names, or null for a kind a system cannot
// hold. Older entries spell a compose resource with its namespace
// ("<type>/<namespaceID>/<id>"); the id is the last segment.
export const parseEntry = ref => {
  const at = String(ref || '').indexOf('/')
  if (at < 0) return null
  const k = BY_TYPE[ref.slice(0, at)]
  const id = ref.slice(ref.lastIndexOf('/') + 1)
  return k && /^[1-9]\d*$/.test(id) ? { kind: k.kind, id } : null
}

// "<kind>:<id>", the key a graph node and the entry naming it share.
export const nodeKey = ({ kind, id }) => `${kind}:${id}`

// The keys of the graph nodes an AI system's entries name.
export const entryKeys = entries => new Set(entries.map(parseEntry).filter(Boolean).map(nodeKey))

export const blankAiSystem = () => ({
  id: '',
  handle: '',
  name: '',
  description: '',
  intendedPurpose: '',
  expectedEndUsers: '',
  riskClass: '',
  classification: {},
  oversight: {},
  transparency: {},
  entries: [],
  createdAt: '',
  updatedAt: '',
})

export const aiSystemFromApi = raw => ({
  id: String(raw.projectAiSystemID),
  handle: raw.handle || '',
  name: raw.meta?.short || '',
  description: raw.meta?.description || '',
  intendedPurpose: raw.meta?.intendedPurpose || '',
  expectedEndUsers: raw.meta?.expectedEndUsers || '',
  riskClass: raw.riskClass || '',
  classification: raw.meta?.classification || {},
  oversight: raw.meta?.oversight || {},
  transparency: raw.meta?.transparency || {},
  entries: (raw.entries || []).map(e => e.resourceRef),
  createdAt: raw.createdAt || '',
  updatedAt: raw.updatedAt || '',
})

// The request body of a create or update; entries are written on their own.
// The classification answers go only once one is given, so a risk class set
// before the questions existed stays until they are answered; the oversight
// and transparency points go only once one is recorded.
export const aiSystemPayload = s => ({
  handle: s.handle,
  name: s.name.trim(),
  description: s.description,
  intendedPurpose: s.intendedPurpose,
  expectedEndUsers: s.expectedEndUsers,
  riskClass: s.riskClass,
  ...(Object.values(s.classification || {}).some(v => (Array.isArray(v) ? v.length : v))
    ? { classification: s.classification }
    : {}),
  ...(hasRecorded(s.oversight) ? { oversight: s.oversight } : {}),
  ...(hasRecorded(s.transparency) ? { transparency: s.transparency } : {}),
})

// What a save compares: the fields and the entries, in a stable order.
export const aiSystemSnapshot = s =>
  JSON.stringify({ ...aiSystemPayload(s), entries: [...s.entries].sort() })

// The entries to add and to remove to go from `before` to `after`.
export const entryChanges = (before, after) => {
  const was = new Set(before)
  const now = new Set(after)
  return {
    add: [...now].filter(r => !was.has(r)),
    remove: [...was].filter(r => !now.has(r)),
  }
}

// Defined once it states what it is for; a draft until then.
export const aiSystemStage = s => (s.intendedPurpose.trim() ? 'defined' : 'draft')

// Whether one of the system's entries is an agent.
export const hasAgent = s => s.entries.some(r => parseEntry(r)?.kind === 'agent')

export const aiSystemMatches = (s, query) => {
  const q = String(query || '')
    .trim()
    .toLowerCase()
  if (!q) return true
  return [s.name, s.intendedPurpose, s.expectedEndUsers, s.description].some(v =>
    String(v || '')
      .toLowerCase()
      .includes(q),
  )
}

// The graph's nodes of the kinds a system can hold, each with its kind's hue.
export const pickableNodes = graph =>
  (graph?.nodes || [])
    .filter(n => isPickedKind(n.kind) && !n.external)
    .map(n => ({
      id: String(n.id),
      kind: n.kind,
      name: n.name || '',
      hue: BY_KIND[n.kind].hue,
      icon: BY_KIND[n.kind].icon,
    }))

// How many of an AI system's entries name a component the picker offers.
export const componentCount = entries =>
  entries.filter(r => isPickedKind(parseEntry(r)?.kind)).length

// The ids of the modules an AI system's entries name.
const moduleIDs = entries =>
  entries
    .map(parseEntry)
    .filter(e => e?.kind === 'module')
    .map(e => e.id)

// The knowledge register entries built on the modules a system includes:
// each entry whose modules the system holds one of, with the ids of those
// modules. A knowledge base is never picked; including the module is what
// brings it in.
export const knowledgeBasesOf = (entries, knowledgeBases) => {
  const held = new Set(moduleIDs(entries))
  return knowledgeBases
    .map(kb => ({ ...kb, modules: (kb.moduleIDs || []).filter(id => held.has(id)) }))
    .filter(kb => kb.modules.length)
}

// A knowledge base row as the API returns it, with the ids of every module it
// indexes across its namespaces.
// The AI systems built on any of the modules `ids`: those a knowledge base
// held in those modules reaches.
export const systemsUsingModules = (systems, ids) => {
  const held = new Set(ids)
  return systems.filter(s => moduleIDs(s.entries).some(id => held.has(id)))
}

export const knowledgeBaseFromApi = raw => ({
  id: String(raw.knowledgeBaseID),
  name: raw.title || raw.handle || String(raw.knowledgeBaseID),
  moduleIDs: (raw.context?.namespaces || []).flatMap(ns => (ns.moduleIDs || []).map(String)),
})
