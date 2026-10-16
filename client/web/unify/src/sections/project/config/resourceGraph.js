import { ENTRY_KINDS } from './aiSystems'

// The project's resource graph as the dependency diagram draws it: every
// node of a kind it knows, with its kind's tile, and the links between them.

const KINDS = Object.fromEntries([
  ...ENTRY_KINDS.map(k => [k.kind, k]),
  ['app', { hue: 'teal', icon: 'pi-window-maximize' }],
  ['role', { hue: 'purple', icon: 'pi-id-card' }],
  ['user', { hue: 'emerald', icon: 'pi-user' }],
])

export const GRAPH_KINDS = Object.keys(KINDS)

export const dependencyGraph = graph => {
  const nodes = (graph?.nodes || [])
    .filter(n => KINDS[n.kind])
    .map(n => ({
      id: String(n.id),
      kind: n.kind,
      name: n.name || '',
      hue: KINDS[n.kind].hue,
      icon: KINDS[n.kind].icon,
    }))
  const ids = new Set(nodes.map(n => n.id))
  const edges = (graph?.edges || [])
    .map(e => ({ source: String(e.sourceID), target: String(e.targetID) }))
    .filter(e => ids.has(e.source) && ids.has(e.target))
  return { nodes, edges }
}
