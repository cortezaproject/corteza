import { resourceKind } from '@planetcrust/human-vue'
import { ENTRY_KINDS } from './aiSystems'

// The project's resource graph as the dependency map draws it: every node of
// a kind it knows, with its kind's tile, the column it stands in, and what is
// wrong with it; every link with its reasons.

const graphKind = type => {
  const { icon, hue } = resourceKind(type)
  return { hue, icon: icon.replace(/^pi /, '') }
}

const KINDS = Object.fromEntries([
  ...ENTRY_KINDS.map(k => [k.kind, k]),
  ['app', graphKind('system:application')],
  ['role', graphKind('system:role')],
  ['user', graphKind('system:user')],
])

export const GRAPH_KINDS = Object.keys(KINDS)

// The map's columns, left to right: what lies outside, the data, the logic
// and reports on it, what people use, and who uses the project. Links run
// right to left, from what uses to what is used.
export const TIERS = ['connections', 'data', 'logic', 'interfaces', 'access']

// The kinds in each column, in the order they stack.
export const TIER_KINDS = {
  access: ['user', 'role'],
  interfaces: ['page', 'app', 'chatbot'],
  logic: ['chart', 'automation', 'workflow', 'agent'],
  data: ['module'],
  connections: ['connection'],
}

const TIER_OF = Object.fromEntries(
  Object.entries(TIER_KINDS).flatMap(([tier, kinds]) => kinds.map(k => [k, tier])),
)

export const tierOf = kind => TIER_OF[kind] || 'logic'

// End-user roles and end-users: the access layer, drawn only when switched on.
export const isAccessKind = kind => TIER_OF[kind] === 'access'

// Reads `/projects/{id}/graph`: nodes of a known kind, the links between them
// (a link to itself dropped), and each node's broken links (`missing`) and
// links known only at run time (`warnings`).
export const dependencyGraph = graph => {
  const problems = new Map()
  const note = (id, p) => problems.set(id, [...(problems.get(id) || []), p])
  for (const m of graph?.missing || [])
    note(String(m.sourceID), {
      type: 'missing',
      kind: m.kind,
      target: m.targetIdent || (m.targetID && m.targetID !== '0' ? String(m.targetID) : ''),
      reason: m.reason,
    })
  for (const w of graph?.warnings || [])
    note(String(w.sourceID), { type: 'runtime', kind: w.kind || '', reason: w.reason })

  const nodes = (graph?.nodes || [])
    .filter(n => KINDS[n.kind])
    .map(n => ({
      id: String(n.id),
      kind: n.kind,
      name: n.name || '',
      hue: KINDS[n.kind].hue,
      icon: KINDS[n.kind].icon,
      tier: tierOf(n.kind),
      external: !!n.external,
      problems: problems.get(String(n.id)) || [],
    }))
  const ids = new Set(nodes.map(n => n.id))
  const edges = (graph?.edges || [])
    .map(e => ({
      source: String(e.sourceID),
      target: String(e.targetID),
      reasons: e.reasons?.length ? e.reasons : [e.reason].filter(Boolean),
      wildcard: !!e.wildcard,
    }))
    .filter(e => e.source !== e.target && ids.has(e.source) && ids.has(e.target))
  return { nodes, edges }
}

// How many problems the graph's nodes have between them.
export const problemCount = graph =>
  (graph?.nodes || []).reduce((sum, n) => sum + n.problems.length, 0)

// What a node uses (its links out) and what uses it (its links in), each
// entry the node at the other end with the link's reasons, by name.
export const neighbours = (graph, id) => {
  const byId = new Map(graph.nodes.map(n => [n.id, n]))
  const entry = (otherId, e) => ({
    node: byId.get(otherId),
    reasons: e.reasons,
    wildcard: e.wildcard,
  })
  const byName = (a, b) => a.node.name.localeCompare(b.node.name)
  return {
    uses: graph.edges
      .filter(e => e.source === id)
      .map(e => entry(e.target, e))
      .sort(byName),
    usedBy: graph.edges
      .filter(e => e.target === id)
      .map(e => entry(e.source, e))
      .sort(byName),
  }
}

// How many links each node has out (`uses`) and in (`usedBy`), by node id;
// a node without links is absent.
export const linkCounts = edges => {
  const counts = new Map()
  const at = id => counts.get(id) || counts.set(id, { uses: 0, usedBy: 0 }).get(id)
  for (const e of edges) {
    at(e.source).uses++
    at(e.target).usedBy++
  }
  return counts
}

// The graph without the access layer unless `access`.
export const withAccess = (graph, access) => {
  if (access) return graph
  const nodes = graph.nodes.filter(n => !isAccessKind(n.kind))
  const ids = new Set(nodes.map(n => n.id))
  return { nodes, edges: graph.edges.filter(e => ids.has(e.source) && ids.has(e.target)) }
}

// The graph as drawn: without the access layer unless `access`, and with a
// source's wildcard links to two or more nodes of one kind drawn as one link
// to an "all of that kind" node (`all: true`, id "all:<kind>").
export const drawnGraph = (graph, { access = false } = {}) => {
  const { nodes: shown, edges } = withAccess(graph, access)
  const kindOf = new Map(graph.nodes.map(n => [n.id, n.kind]))

  const fans = new Map()
  for (const e of edges) {
    if (!e.wildcard) continue
    const key = `${e.source}|${kindOf.get(e.target)}`
    fans.set(key, [...(fans.get(key) || []), e])
  }

  const nodes = [...shown]
  const out = []
  const allNodes = new Set()
  const collapsed = new Set()
  for (const [key, fan] of fans) {
    if (fan.length < 2) continue
    const [source, kind] = key.split('|')
    const id = `all:${kind}`
    if (!allNodes.has(id)) {
      const like = graph.nodes.find(n => n.kind === kind)
      nodes.push({ ...like, id, name: '', all: true, problems: [], external: false })
      allNodes.add(id)
    }
    fan.forEach(e => collapsed.add(e))
    out.push({ source, target: id, reasons: fan[0].reasons, wildcard: true })
  }
  return { nodes, edges: [...edges.filter(e => !collapsed.has(e)), ...out] }
}

// The kinds a section of the console is about; the map opens with them
// picked out. The access sections also switch the access layer on.
const SECTION_KINDS = {
  dataLayer: ['module'],
  connections: ['connection'],
  automations: ['automation', 'workflow'],
  agents: ['agent'],
  chatbots: ['chatbot'],
  pages: ['page', 'chart'],
  customApp: ['app'],
  roles: ['role'],
  permissions: ['role'],
  users: ['user'],
}

export const sectionKinds = section => SECTION_KINDS[section] || []

export const sectionShowsAccess = section => sectionKinds(section).some(isAccessKind)

// Where a node is edited: a project section, its panel opened where the
// section opens panels by id, or the resource's own editor. `newTab` follows
// the section's own cards, which open agents and chatbots in a new tab. A
// chart and a connection open their section: neither has a panel this id names.
const SECTION_OF = {
  module: ['dataLayer', 'panel'],
  page: ['pages', 'page'],
  chart: ['pages'],
  role: ['roles', 'panel'],
  user: ['users', 'panel'],
  app: ['customApp', 'panel'],
  connection: ['connections'],
}

// The node of the resource open in `section`, from the route's `query`.
export const openNode = (section, query) => {
  const [, param] = Object.values(SECTION_OF).find(([s]) => s === section) || []
  return (param && query?.[param] && String(query[param])) || null
}

export const openTarget = (node, projectId) => {
  switch (node.kind) {
    case 'automation':
      return { to: { name: 'taq.builder-edit', params: { id: node.id } } }
    case 'workflow':
      return { to: { name: 'workflow.edit', params: { workflowID: node.id } } }
    case 'agent':
      return { to: { name: 'agentic.edit', params: { agentID: node.id } }, newTab: true }
    case 'chatbot':
      return { to: { name: 'chatbot.edit', params: { chatbotID: node.id } }, newTab: true }
  }
  const [section, param] = SECTION_OF[node.kind] || []
  if (!section) return null
  return {
    section,
    to: {
      name: 'project.stage',
      params: { projectId: String(projectId), stage: 'build', section },
      query: param ? { [param]: node.id } : {},
    },
  }
}
