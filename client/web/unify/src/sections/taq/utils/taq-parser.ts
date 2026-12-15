import type { automation } from '@planetcrust/human-js'
import type { IconDef } from '@planetcrust/human-js/src/automation/types/icon'
import {
  DEFAULT_ICONS,
  branchIcon,
  normalizeIcon,
} from '@planetcrust/human-js/src/automation/types/icon'
import type { Edge, Node } from '@vue-flow/core'
import dagre from 'dagre'

import type { AutomationFunction, AutomationTrigger } from '@planetcrust/human-vue'
import { getTriggerMeta, DEFAULT_TRIGGER_ICON } from '@/sections/taq/utils/flow-constants'
import { fromWireArguments, fromWireCondition } from '@/sections/taq/utils/reference-binding'

type NgAutomation = automation.NgAutomation
type Expr = automation.Expr
type TriggerConstraint = automation.TriggerConstraint

type Translate = (key: string) => string

/**
 * The words the canvas shows for nodes that carry no name of their own.
 */
export interface FlowLabels {
  trigger: string
  step: string
  end: string
  loop: string
}

export function flowLabels(t: Translate): FlowLabels {
  return {
    trigger: t('builder.nodes.trigger'),
    step: t('builder.nodes.step'),
    end: t('builder.nodes.end'),
    loop: t('builder.nodes.loop'),
  }
}

/**
 * Optional catalog data for resolving icons during conversion
 */
export interface ConversionCatalog {
  functions?: AutomationFunction[]
  triggers?: AutomationTrigger[]
}

/**
 * Node data structure for VueFlow nodes
 */
export interface InputSchemaParam {
  name: string
  type: string
  required?: boolean
  description?: string
}

export interface FlowNodeData {
  label: string
  description?: string
  icon?: IconDef
  nodeType: string // The step/trigger type ID (e.g., 'webhook', 'http-request')
  config: Record<string, unknown> // Used by triggers (maps to trigger.input)
  arguments: Expr[] // Used by steps (maps to step.arguments)
  constraints?: TriggerConstraint[] // Used by triggers (maps to trigger.constraints)
  inputSchema?: InputSchemaParam[] // Agent trigger: declared input params (maps to trigger.inputSchema)
  resourceType?: string // Trigger resource type (e.g., 'compose:record')
  ref: string // Reference back to automation step/trigger ref
  stepID?: string // Backend step ID
  triggerID?: string // Backend trigger ID
}

/**
 * VueFlow node types used in the builder
 */
export type FlowNodeType = 'trigger' | 'step' | 'branch' | 'iterator' | 'end' | 'loop'

/**
 * VueFlow state structure
 */
export interface VueFlowState {
  nodes: Node<FlowNodeData>[]
  edges: Edge[]
}

// Import centralized dimensions
import { NODE_DIMENSIONS } from './flow-constants'

// Layout constants (from centralized config)
const NODE_WIDTH = NODE_DIMENSIONS.WIDTH
const NODE_HEIGHT = NODE_DIMENSIONS.HEIGHT
const NODE_SEP = NODE_DIMENSIONS.HORIZONTAL_SEP
const RANK_SEP = NODE_DIMENSIONS.VERTICAL_SEP

/**
 * Convert NgAutomation (API format) to VueFlow state (frontend format)
 * Pass catalog to resolve icons from the construct library inline.
 */
export function automationToVueFlow(
  automation: NgAutomation,
  labels: FlowLabels,
  catalog?: ConversionCatalog,
  heights: NodeHeights = {},
): VueFlowState {
  const nodes: Node<FlowNodeData>[] = []
  const edges: Edge[] = []

  // Map clean IDs to VueFlow prefixed IDs for path resolution
  const idMap = new Map<string, string>()

  // Convert triggers to nodes
  automation.triggers?.forEach(trigger => {
    const cleanId = trigger.triggerID! || trigger.handle!
    const vueFlowId = `trigger_${cleanId}`
    idMap.set(cleanId, vueFlowId)

    nodes.push({
      id: vueFlowId,
      type: 'trigger',
      position: { x: 0, y: 0 }, // Will be set by layout
      data: {
        label: trigger.meta?.short || trigger.eventType || labels.trigger,
        description: trigger.meta?.description || '',
        icon: getTriggerIcon(trigger.eventType, catalog, trigger.resourceType, trigger.meta?.icon),
        nodeType: trigger.eventType || 'trigger',
        config: trigger.input || {},
        arguments: [],
        constraints: trigger.constraints || [],
        inputSchema: trigger.inputSchema || [],
        resourceType: trigger.resourceType || '',
        ref: trigger.handle || '',
        triggerID: trigger.triggerID,
      },
    })
  })

  // Convert steps to nodes
  automation.steps?.forEach(step => {
    const cleanId = step.stepID! || step.handle!
    const vueFlowId = `step_${cleanId}`
    idMap.set(cleanId, vueFlowId)

    const isCondition = step.kind?.startsWith('gateway')
    const isIterator = step.kind === 'iterator'
    const isTermination = step.kind === 'termination'

    let nodeType: FlowNodeType = 'step'
    if (isTermination) nodeType = 'end'
    else if (isCondition) nodeType = 'branch'
    else if (isIterator) nodeType = 'iterator'

    nodes.push({
      id: vueFlowId,
      type: nodeType,
      position: { x: 0, y: 0 }, // Will be set by layout
      selectable: !isTermination,
      data: {
        // Termination steps always display as "End" to user
        label: isTermination ? labels.end : step.meta?.short || step.ref || labels.step,
        description: step.meta?.description || '',
        icon: isTermination
          ? DEFAULT_ICONS.END
          : getStepIcon(step.ref, isCondition, catalog, isIterator, step.meta?.icon),
        nodeType: isTermination ? 'termination' : step.ref,
        config: {},
        arguments: fromWireArguments(step.arguments as any) as typeof step.arguments,
        ref: step.handle || '',
        stepID: step.stepID,
      },
    })
  })

  const skippedBackEdges = new Set<string>()

  // Convert paths to edges (map clean IDs to VueFlow IDs)
  // No sourceHandle needed - edges are ordered by array position
  automation.paths?.forEach(path => {
    const sourceId = idMap.get(path.parentID) || path.parentID
    const targetId = idMap.get(path.childID) || path.childID

    // Detect back-edges (body chain leaf → iterator) and skip them.
    // A back-edge creates a cycle: the source is a descendant of the iterator
    // (reachable via the iterator's outgoing edges). Only these cyclic paths
    // are skipped; legitimate incoming edges (e.g., step → iterator) are kept.
    const targetNode = nodes.find(n => n.id === targetId)
    if (targetNode?.type === 'iterator') {
      // Check if source is reachable from the iterator (i.e., source is in the body chain)
      const isDescendant = (
        startId: string,
        searchId: string,
        visited = new Set<string>(),
      ): boolean => {
        if (startId === searchId) return true
        if (visited.has(startId)) return false
        visited.add(startId)
        // Follow already-added edges from startId
        return edges.some(e => e.source === startId && isDescendant(e.target, searchId, visited))
      }
      if (isDescendant(targetId, sourceId)) {
        // This is a genuine back-edge (cycle) — skip it for dagre
        skippedBackEdges.add(sourceId)
        return
      }
    }

    edges.push({
      id: path.handle || `${sourceId}_${targetId}`,
      source: sourceId,
      target: targetId,
      type: 'addable',
      data: {
        condition: fromWireCondition((path.condition as any) || null),
      },
    })
  })

  // Count outgoing edges per node
  const outgoingEdgeCount = new Map<string, number>()
  edges.forEach(e => {
    outgoingEdgeCount.set(e.source, (outgoingEdgeCount.get(e.source) || 0) + 1)
  })

  // Add end nodes for leaf nodes
  nodes.forEach(node => {
    if (node.type === 'branch') {
      // Branches need at least 2 outputs - add end nodes as needed
      const currentCount = outgoingEdgeCount.get(node.id) || 0
      const endsNeeded = Math.max(0, 2 - currentCount)
      for (let i = 0; i < endsNeeded; i++) {
        const endId = `end_${node.id}_${i}`
        nodes.push({
          id: endId,
          type: 'end',
          position: { x: 0, y: 0 },
          selectable: false,
          data: {
            label: labels.end,
            nodeType: 'termination',
            icon: DEFAULT_ICONS.END,
            config: {},
            arguments: [],
            ref: endId,
          },
        })
        edges.push({
          id: `${node.id}_${endId}`,
          source: node.id,
          target: endId,
          type: 'addable',
        })
      }
    } else if (node.type === 'iterator') {
      // Iterators need at least 2 outputs: body (first) + exit (second)
      const currentCount = outgoingEdgeCount.get(node.id) || 0
      const endsNeeded = Math.max(0, 2 - currentCount)
      for (let i = 0; i < endsNeeded; i++) {
        const isBodyEdge = currentCount === 0 && i === 0
        const endId = isBodyEdge ? `loop_${node.id}_${i}` : `end_${node.id}_${i}`
        const endType = isBodyEdge ? 'loop' : 'end'
        nodes.push({
          id: endId,
          type: endType,
          position: { x: 0, y: 0 },
          selectable: false,
          data: {
            label: isBodyEdge ? labels.loop : labels.end,
            nodeType: isBodyEdge ? 'loop' : 'termination',
            icon: isBodyEdge ? undefined : DEFAULT_ICONS.END,
            config: {},
            arguments: [],
            ref: endId,
          },
        })
        edges.push({
          id: `${node.id}_${endId}`,
          source: node.id,
          target: endId,
          type: 'addable',
        })
      }
    } else if (!outgoingEdgeCount.has(node.id) && node.type !== 'end' && node.type !== 'loop') {
      // Regular leaf nodes get one end node, but iterator body tips get a loop node
      const isBodyTip = skippedBackEdges.has(node.id)
      const endId = isBodyTip ? `loop_${node.id}` : `end_${node.id}`
      const type = isBodyTip ? 'loop' : 'end'
      nodes.push({
        id: endId,
        type: type,
        position: { x: 0, y: 0 },
        selectable: false,
        data: {
          label: isBodyTip ? labels.loop : labels.end,
          nodeType: isBodyTip ? 'loop' : 'termination',
          icon: isBodyTip ? undefined : DEFAULT_ICONS.END,
          config: {},
          arguments: [],
          ref: endId,
        },
      })
      edges.push({
        id: `${node.id}_${endId}`,
        source: node.id,
        target: endId,
        type: 'addable',
      })
    }
  })

  // Drop orphaned termination/loop nodes
  const incomingTargets = new Set(edges.map(e => e.target))
  const keptNodes = nodes.filter(
    n => !((n.type === 'end' || n.type === 'loop') && !incomingTargets.has(n.id)),
  )
  const keptNodeIds = new Set(keptNodes.map(n => n.id))
  const keptEdges = edges.filter(e => keptNodeIds.has(e.source) && keptNodeIds.has(e.target))

  // Apply automatic layout
  return applyDagreLayout({ nodes: keptNodes, edges: keptEdges }, heights)
}

/**
 * Rendered heights of canvas nodes by node ID; a node missing from it is laid
 * out at its default height.
 */
export type NodeHeights = Record<string, number>

function layoutHeight(node: Node, heights: NodeHeights): number {
  return heights[node.id] ?? (node.type === 'end' ? 40 : NODE_HEIGHT)
}

const isFork = (node: Node) => node.type === 'branch' || node.type === 'iterator'

// A fork's edges drop below it before they turn, so it takes that much more of
// its rank and the stretch from the turn to a child is a full rank gap
function rankHeight(node: Node, heights: NodeHeights): number {
  return layoutHeight(node, heights) + (isFork(node) ? NODE_DIMENSIONS.FORK_DROP : 0)
}

/**
 * Apply dagre layout to position nodes automatically
 */
export function applyDagreLayout(state: VueFlowState, heights: NodeHeights = {}): VueFlowState {
  const g = new dagre.graphlib.Graph()
  g.setDefaultEdgeLabel(() => ({}))
  // Configure graph: TB = top-to-bottom, align undefined = center alignment
  g.setGraph({ rankdir: 'TB', nodesep: NODE_SEP, ranksep: RANK_SEP, align: undefined })

  // Add nodes to graph
  state.nodes.forEach(node => {
    g.setNode(node.id, { width: NODE_WIDTH, height: rankHeight(node, heights) })
  })

  // Add edges to graph
  state.edges.forEach(edge => {
    g.setEdge(edge.source, edge.target)
  })

  // Run layout
  dagre.layout(g)

  // dagre centres a rank's nodes on one line; each takes the rank's top, so
  // every node starts one gap below the rank above
  const rankHalf = new Map<number, number>()
  state.nodes.forEach(node => {
    const { y } = g.node(node.id)
    rankHalf.set(y, Math.max(rankHalf.get(y) ?? 0, rankHeight(node, heights) / 2))
  })

  // Apply positions
  const layoutedNodes = state.nodes.map(node => {
    const nodeWithPosition = g.node(node.id)
    return {
      ...node,
      position: {
        x: nodeWithPosition.x - NODE_WIDTH / 2,
        y: nodeWithPosition.y - rankHalf.get(nodeWithPosition.y)!,
      },
    }
  })

  // Post-process: Align branch/iterator children's Y positions
  const forkedNodes = layoutedNodes.filter(isFork)

  // Helper to get all descendants of a node
  const getDescendants = (nodeId: string, visited = new Set<string>()): string[] => {
    if (visited.has(nodeId)) return []
    visited.add(nodeId)

    const childEdges = state.edges.filter(e => e.source === nodeId)
    const descendants: string[] = []

    childEdges.forEach(edge => {
      descendants.push(edge.target)
      descendants.push(...getDescendants(edge.target, visited))
    })

    return descendants
  }

  forkedNodes.forEach(forkedNode => {
    const forkedEdges = state.edges.filter(e => e.source === forkedNode.id)
    if (forkedEdges.length < 2) return

    const childNodes = forkedEdges
      .map(e => layoutedNodes.find(n => n.id === e.target))
      .filter(Boolean) as typeof layoutedNodes

    if (childNodes.length < 2) return

    // REORDER X POSITIONS: Ensure children are positioned left-to-right matching edge array order
    const xPositions = childNodes.map(n => n.position.x).sort((a, b) => a - b)

    forkedEdges.forEach((edge, index) => {
      const childNode = childNodes[index]
      if (!childNode) return

      const targetX = xPositions[index]
      const xDiff = targetX - childNode.position.x

      if (xDiff !== 0) {
        const descendants = [edge.target, ...getDescendants(edge.target)]
        descendants.forEach(id => {
          const node = layoutedNodes.find(n => n.id === id)
          if (node) node.position.x += xDiff
        })
      }
    })

    // Align all children to the same Y level (use the deepest one)
    const maxY = Math.max(...childNodes.map(n => n.position.y))
    forkedEdges.forEach((edge, index) => {
      const childNode = childNodes[index]
      if (!childNode) return

      const yDiff = maxY - childNode.position.y
      if (yDiff > 0) {
        const descendants = [edge.target, ...getDescendants(edge.target)]
        descendants.forEach(id => {
          const node = layoutedNodes.find(n => n.id === id)
          if (node) node.position.y += yDiff
        })
      }
    })
  })

  // Where several triggers' lanes meet, the join and its + take a drop of
  // their own above the node they lead into
  const belowJoin = new Set<string>()
  layoutedNodes
    .filter(n => state.edges.filter(e => e.target === n.id).length > 1)
    .forEach(join => [join.id, ...getDescendants(join.id)].forEach(id => belowJoin.add(id)))
  layoutedNodes.forEach(n => {
    if (belowJoin.has(n.id)) n.position.y += NODE_DIMENSIONS.JOIN_DROP
  })

  // The triggers share the top row, however long the lane below each one
  const triggers = layoutedNodes.filter(n => n.type === 'trigger')
  const triggerTop = Math.min(...triggers.map(n => n.position.y))
  triggers.forEach(n => (n.position.y = triggerTop))

  return { nodes: layoutedNodes, edges: state.edges }
}

// A trigger's icon: the catalog's for its event on its resource, else the one
// saved with the TAQ, TRIGGER_META's, or the default. A saved icon is the
// catalog's as it was at save time, so the catalog's current one wins.
function getTriggerIcon(
  eventType?: string,
  catalog?: ConversionCatalog,
  resourceType?: string,
  saved?: unknown,
): IconDef {
  if (catalog?.triggers && eventType) {
    const catalogTrigger =
      catalog.triggers.find(t => t.eventType === eventType && t.resourceType === resourceType) ||
      catalog.triggers.find(t => t.eventType === eventType)
    const catalogIcon = normalizeIcon(catalogTrigger?.meta?.icon)
    if (catalogIcon) return catalogIcon
  }

  const savedIcon = normalizeIcon(saved as IconDef | undefined)
  if (savedIcon) return savedIcon

  if (eventType) {
    const meta = getTriggerMeta(eventType, resourceType)
    if (meta?.icon) return meta.icon
  }

  return DEFAULT_TRIGGER_ICON
}

// A step's icon: a branch's by its gateway, else the catalog's for its
// function, the one saved with the TAQ, or the default.
function getStepIcon(
  ref?: string,
  isCondition?: boolean,
  catalog?: ConversionCatalog,
  isIterator?: boolean,
  saved?: unknown,
): IconDef {
  if (isCondition) return branchIcon(ref)

  // Check catalog for function-specific icon (both regular functions and iterators)
  if (catalog?.functions && ref) {
    const catalogFn = catalog.functions.find(f => f.ref === ref)
    const catalogIcon = normalizeIcon(catalogFn?.meta?.icon)
    if (catalogIcon) return catalogIcon
  }

  const savedIcon = normalizeIcon(saved as IconDef | undefined)
  if (savedIcon) return savedIcon

  if (isIterator) return DEFAULT_ICONS.ITERATOR
  return DEFAULT_ICONS.ACTION
}

// Operator words for human-readable condition summaries
export type OpLabels = Record<string, string>

export function opLabels(t: Translate): OpLabels {
  return {
    eq: t('builder.condition.operators.eq'),
    ne: t('builder.condition.operators.ne'),
    lt: t('builder.condition.operators.lt'),
    lte: t('builder.condition.operators.lte'),
    gt: t('builder.condition.operators.gt'),
    gte: t('builder.condition.operators.gte'),
    isNull: t('builder.condition.operators.isNull'),
    isNotNull: t('builder.condition.operators.isNotNull'),
    contains: t('builder.condition.operators.contains'),
    notContains: t('builder.condition.operators.notContains'),
    in: t('builder.condition.operators.in'),
    notIn: t('builder.condition.operators.notIn'),
    and: t('builder.condition.and'),
    or: t('builder.condition.or'),
  }
}

// A literal's text; a list's items joined by commas
function valueText(v: Record<string, unknown>): string {
  const raw = v['@value']
  if (Array.isArray(raw)) {
    return raw
      .map(item =>
        item && typeof item === 'object'
          ? String((item as Record<string, unknown>)['@value'] ?? '')
          : String(item),
      )
      .join(', ')
  }
  return String(raw ?? '')
}

/**
 * Convert an ASTNode condition to a human-readable short string for meta.short
 */
export function conditionToShort(node: Record<string, unknown>, ops: OpLabels): string {
  if (!node) return ''

  // Leaf: value
  if (node.value && typeof node.value === 'object') {
    return valueText(node.value as Record<string, unknown>)
  }

  // Leaf: symbol
  if (node.symbol) return String(node.symbol)

  const ref = String(node.ref || '')
  const args = (node.args || []) as Record<string, unknown>[]

  // Unary operator (isNull/isNotNull)
  if (ref === 'isNull' || ref === 'isNotNull') {
    return `${conditionToShort(args[0], ops)} ${ops[ref] || ref}`
  }

  // Combinator (and/or)
  if (ref === 'and' || ref === 'or') {
    const sep = ` ${ops[ref]} `
    return args.map(a => conditionToShort(a, ops)).join(sep)
  }

  // Binary operator
  if (args.length >= 2) {
    const left = conditionToShort(args[0], ops)
    const right = conditionToShort(args[1], ops)
    return `${left} ${ops[ref] || ref} ${right}`
  }

  return ref
}

export type ConditionSegment =
  | { type: 'text'; value: string }
  | { type: 'ref'; value: string; scope: string }

/**
 * Convert an ASTNode condition to an array of segments for rich rendering.
 * Symbol nodes become { type: 'ref' }, everything else becomes { type: 'text' }.
 */
export function conditionToSegments(
  node: Record<string, unknown>,
  ops: OpLabels,
): ConditionSegment[] {
  if (!node) return []

  // Leaf: value
  if (node.value && typeof node.value === 'object') {
    return [{ type: 'text', value: valueText(node.value as Record<string, unknown>) }]
  }

  // Leaf: symbol
  if (node.symbol) {
    const meta = (node.meta || {}) as Record<string, string>
    return [{ type: 'ref', value: String(node.symbol), scope: meta.scope || '' }]
  }

  const ref = String(node.ref || '')
  const args = (node.args || []) as Record<string, unknown>[]

  // Unary operator
  if (ref === 'isNull' || ref === 'isNotNull') {
    return [...conditionToSegments(args[0], ops), { type: 'text', value: ` ${ops[ref] || ref}` }]
  }

  // Combinator (and/or)
  if (ref === 'and' || ref === 'or') {
    const sep: ConditionSegment = { type: 'text', value: ` ${ops[ref]} ` }
    const result: ConditionSegment[] = []
    args.forEach((a, i) => {
      if (i > 0) result.push(sep)
      result.push(...conditionToSegments(a, ops))
    })
    return result
  }

  // Binary operator
  if (args.length >= 2) {
    return [
      ...conditionToSegments(args[0], ops),
      { type: 'text', value: ` ${ops[ref] || ref} ` },
      ...conditionToSegments(args[1], ops),
    ]
  }

  return [{ type: 'text', value: ref }]
}
