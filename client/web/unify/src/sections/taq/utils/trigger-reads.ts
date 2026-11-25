import { ANY_TRIGGER_SCOPE } from './reference-binding'

interface ReadArgument {
  scope?: string | null
  expr?: string | null
  source?: string | null
}

interface ReadConditionNode {
  symbol?: string
  meta?: { scope?: string; [k: string]: unknown }
  args?: ReadConditionNode[]
}

interface ReadNode {
  id: string
  type?: string
  data?: { label?: string; ref?: string; arguments?: ReadArgument[] }
}

interface ReadEdge {
  source: string
  target: string
  data?: { condition?: ReadConditionNode | null }
}

const STRING_LITERAL = /"(?:[^"\\]|\\.)*"|'(?:[^'\\]|\\.)*'|`(?:[^`\\]|\\.)*`/g
const TOP_LEVEL_NAME = /(?<![\w.$])[A-Za-z_$][\w$]*/g

/** The top-level names an expression reads, string literals left out. */
export function namesRead(expr: string | null | undefined): Set<string> {
  if (!expr) return new Set()
  return new Set(expr.replace(STRING_LITERAL, '""').match(TOP_LEVEL_NAME) || [])
}

/**
 * The trigger values the steps reached from `handle` read, each with the
 * labels of the steps reading it. A value counts when a step argument or a
 * branch condition reads it from that trigger's own scope, from `global`, or
 * with no scope, which is the trigger's.
 */
export function triggerReads(
  nodes: ReadNode[],
  edges: ReadEdge[],
  handle: string,
): Map<string, string[]> {
  const reads = new Map<string, string[]>()
  const trigger = nodes.find(n => n.type === 'trigger' && n.data?.ref === handle)
  if (!trigger) return reads

  const reached = new Set<string>()
  const queue = [trigger.id]
  while (queue.length) {
    const id = queue.shift()!
    if (reached.has(id)) continue
    reached.add(id)
    edges.filter(e => e.source === id).forEach(e => queue.push(e.target))
  }

  const fromTrigger = (scope?: string | null) =>
    !scope || scope === handle || scope === ANY_TRIGGER_SCOPE

  const label = (nodeId: string) => nodes.find(n => n.id === nodeId)?.data?.label || ''

  const note = (name: string, nodeId: string) => {
    const by = reads.get(name) || []
    const l = label(nodeId)
    if (l && !by.includes(l)) by.push(l)
    reads.set(name, by)
  }

  for (const node of nodes) {
    if (node.type === 'trigger' || !reached.has(node.id)) continue
    for (const arg of node.data?.arguments || []) {
      if (!arg || !fromTrigger(arg.scope)) continue
      if (arg.source) note(arg.source.split('.')[0], node.id)
      namesRead(arg.expr).forEach(name => note(name, node.id))
    }
  }

  const walk = (c: ReadConditionNode | null | undefined, nodeId: string) => {
    if (!c || typeof c !== 'object') return
    if (Array.isArray(c.args)) c.args.forEach(a => walk(a, nodeId))
    else if (c.symbol && fromTrigger(c.meta?.scope)) note(c.symbol.split('.')[0], nodeId)
  }
  for (const edge of edges) {
    if (reached.has(edge.source)) walk(edge.data?.condition, edge.source)
  }

  return reads
}
