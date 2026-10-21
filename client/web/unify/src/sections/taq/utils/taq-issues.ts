import type { Node } from '@vue-flow/core'
import type { automation } from '@planetcrust/human-js'

import type { FlowNodeData } from '@/sections/taq/utils/taq-parser'

type TAQIssue = automation.TAQIssue
type TAQIssueDetail = automation.TAQIssueDetail

/**
 * An issue with the canvas node it is about; graph-wide ones (a cycle, no
 * entry step, a bad path) have none.
 */
export interface PlacedIssue {
  issue: TAQIssue
  nodeId: string | null
}

export interface IssuePlacement {
  all: PlacedIssue[]
  byNode: Record<string, TAQIssue[]>
}

interface Target {
  kind: 'trigger' | 'step'
  id: string
}

// The trigger or step a detail names, by the parameters its type carries.
function targetOf(d: TAQIssueDetail): Target | null {
  const p = d.parameters || {}
  const id = p.id === undefined ? '' : String(p.id)

  if ((d.type === 'resourceRef' || d.type === 'duplicateID') && id && id !== '0') {
    if (p.resource === 'trigger') return { kind: 'trigger', id }
    if (p.resource === 'step') return { kind: 'step', id }
    return null
  }

  if (p.stepID !== undefined && String(p.stepID) !== '0') {
    return { kind: 'step', id: String(p.stepID) }
  }

  if (d.type === 'cycle' && Array.isArray(p.stepIDs) && p.stepIDs.length) {
    return { kind: 'step', id: String(p.stepIDs[0]) }
  }

  return null
}

/**
 * Places each issue on the node of the trigger or step it is about.
 */
export function placeIssues(
  issues: TAQIssue[] | undefined,
  nodes: Node<FlowNodeData>[],
): IssuePlacement {
  const nodeOf = (t: Target): string | null => {
    const n = nodes.find(n =>
      t.kind === 'trigger' ? n.data?.triggerID === t.id : n.data?.stepID === t.id,
    )
    return n ? n.id : null
  }

  const all: PlacedIssue[] = []
  const byNode: Record<string, TAQIssue[]> = {}

  for (const issue of issues || []) {
    if (!issue?.message) continue

    let nodeId: string | null = null
    for (const d of issue.details || []) {
      const t = targetOf(d)
      if (t && (nodeId = nodeOf(t))) break
    }

    all.push({ issue, nodeId })
    if (nodeId) (byNode[nodeId] ||= []).push(issue)
  }

  return { all, byNode }
}
