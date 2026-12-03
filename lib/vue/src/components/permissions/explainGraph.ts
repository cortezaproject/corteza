// The graph of one permission trace: who was checked, the roles each step
// weighed, the rule that counted for each role (and the broader ones it
// outranked), and the verdict. Steps come in the order the server weighs them.

export type TraceRule = {
  roleID: string
  resource: string
  operation: string
  access: string
}

export type TraceRole = {
  roleID: string
  groupID?: string
  status: string
  rule?: TraceRule
  outranked?: TraceRule[]
}

export type TraceStep = {
  kind: string
  outcome: string
  roles?: TraceRole[]
  groups?: string[]
}

export type Trace = {
  resource: string
  operation: string
  access: string
  resolution?: string
  scope?: boolean
  steps?: TraceStep[]
}

export type EdgeKind = 'decide' | 'live' | 'dim'

export type RoleNode = {
  id: string
  roleID?: string
  groupID?: string
  status: string
  // a step of its own, the user being in no user group
  notInGroup?: boolean
  // matched no rule: its status stands in the rules column, at `note:<id>`
  note?: boolean
}

export type RuleNode = {
  id: string
  roleID: string
  status: string
  rule: TraceRule
  // a broader rule of the same role, outranked by its more specific one
  broader?: boolean
}

export type RoleGroup = {
  kind: string
  outcome: string
  roles: RoleNode[]
}

export type Edge = { from: string; to: string; kind: EdgeKind }

export type ExplainGraph = {
  groups: RoleGroup[]
  rules: RuleNode[]
  edges: Edge[]
  verdict: { access: string; resolution: string; scope: boolean; unknown: boolean }
}

export const WHO = 'who'
export const VERDICT = 'verdict'

export const noteID = (roleNodeID: string) => `note:${roleNodeID}`

const DIMMED = new Set(['not-reached', 'not-counted', 'outranked', 'ignored'])

export function explainGraph(trace: Trace | null | undefined): ExplainGraph {
  const groups: RoleGroup[] = []
  const rules: RuleNode[] = []
  const edges: Edge[] = []

  for (const step of trace?.steps || []) {
    const group: RoleGroup = { kind: step.kind, outcome: step.outcome, roles: [] }
    groups.push(group)

    if (step.kind === 'group' && step.outcome === 'deny' && !step.roles?.length) {
      const id = 'role:group:none'
      group.roles.push({ id, status: 'decided', notInGroup: true })
      edges.push({ from: WHO, to: id, kind: 'decide' }, { from: id, to: VERDICT, kind: 'decide' })
      continue
    }

    for (const r of step.roles || []) {
      const id = `role:${step.kind}:${r.groupID || 0}:${r.roleID}`
      const reached = step.outcome !== 'not-reached' && r.status !== 'not-counted'
      const role: RoleNode = { id, roleID: r.roleID, groupID: r.groupID, status: r.status }
      group.roles.push(role)

      edges.push({
        from: WHO,
        to: id,
        kind: !reached ? 'dim' : r.status === 'decided' ? 'decide' : 'live',
      })

      if (step.kind === 'bypass') {
        edges.push({ from: id, to: VERDICT, kind: 'decide' })
        continue
      }

      if (!r.rule || r.status === 'not-counted') {
        if (r.status !== 'decided') {
          role.note = true
          edges.push({ from: id, to: noteID(id), kind: 'dim' })
        }
        continue
      }

      const ruleID = `rule:${id}`
      rules.push({ id: ruleID, roleID: r.roleID, status: r.status, rule: r.rule })
      edges.push({
        from: id,
        to: ruleID,
        kind: r.status === 'decided' ? 'decide' : DIMMED.has(r.status) ? 'dim' : 'live',
      })

      if (r.status === 'decided') edges.push({ from: ruleID, to: VERDICT, kind: 'decide' })
      ;(r.outranked || []).forEach((rule, i) => {
        const broader = `${ruleID}:${i}`
        rules.push({ id: broader, roleID: r.roleID, status: 'broader', rule, broader: true })
        edges.push({ from: id, to: broader, kind: 'dim' })
      })
    }
  }

  // Nothing decided: the roles that matched no rule are why
  if (!edges.some(e => e.to === VERDICT)) {
    for (const g of groups) {
      for (const r of g.roles) {
        if (r.note && r.status === 'no-rule') {
          edges.push({ from: noteID(r.id), to: VERDICT, kind: 'decide' })
        }
      }
    }
  }

  const resolution = trace?.resolution || ''

  return {
    groups,
    rules,
    edges,
    verdict: {
      access: trace?.access || 'inherit',
      resolution,
      scope: !!trace?.scope,
      unknown: resolution === 'unknown-context',
    },
  }
}

// Where a rule applies, against the resource that was checked: the whole
// component, any resource of the type, this very resource, or some of them
export function ruleScope(rule: string, checked: string): 'component' | 'any' | 'this' | 'some' {
  const parts = rule.split(':')
  if (parts.length < 4) return 'component'

  const ids = parts.slice(3).join(':').split('/').slice(1)
  if (ids.every(i => i === '*' || i === '')) return 'any'
  if (rule === checked) return 'this'
  return 'some'
}

// The resource type a rule names, "module" for corteza::compose:module/1/*;
// empty for a rule on the whole component
export function ruleType(rule: string): string {
  const parts = rule.split(':')
  return parts.length < 4 ? '' : parts.slice(3).join(':').split('/')[0]
}
