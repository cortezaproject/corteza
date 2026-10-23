import { resourceKind } from '@planetcrust/human-vue'
import { ENTRY_KINDS } from './aiSystems'

// The project's resource graph as the dependency diagram draws it: every
// node of a kind it knows, with its kind's tile, and the links between them.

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
