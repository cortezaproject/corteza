// What a system_project_status call returned, as the project status view
// draws it: the project, its six stages with their counts, gaps and gates,
// and the tally of the version's gates.

import type { ToolResultLike } from './toolResult'

export type GateState = 'not-requested' | 'awaiting' | 'signed' | 'sent-back' | 'lapsed'

export type StageStatus = {
  stage: string
  label: string
  url?: string
  available: boolean
  items?: Record<string, number>
  unreadable?: Record<string, string>
  missing: string[]
  gate?: GateState
  sectionGates?: { section: string; state: GateState }[]
}

export type ProjectStatus = {
  project: {
    projectID: string
    name: string
    status: string
    version: number
    icon?: string
    color?: string
  }
  stages: StageStatus[]
  gates?: { ready: boolean; signed: number; total: number }
  url?: string
}

// Where a stage stands on the track: nothing missing, some gaps, nothing the
// product stores yet, or nothing the person may read.
export type StageMark = 'done' | 'gap' | 'off' | 'hidden'

// The status a result holds, or undefined when it holds no stages.
export function parseStatus(result: ToolResultLike | undefined): ProjectStatus | undefined {
  const s = result?.structuredContent as ProjectStatus | undefined
  if (!s?.project || !Array.isArray(s.stages) || !s.stages.length) return undefined
  return s
}

export function stageMark(s: StageStatus): StageMark {
  if (!s.available) return 'off'
  if (!Object.keys(s.items ?? {}).length && Object.keys(s.unreadable ?? {}).length) return 'hidden'
  return s.missing?.length ? 'gap' : 'done'
}

// The first gap of the first stage with one: the step to take now. The
// result's own `next` names tools for the model and is never shown.
export function nextGap(st: ProjectStatus): { stage: StageStatus; missing: string } | undefined {
  const stage = st.stages.find(s => s.available && s.missing?.length)
  return stage ? { stage, missing: stage.missing[0] } : undefined
}

// The counts a stage line names, in the order the console lists them. Harm
// and benefit scenarios are within the risk scenarios, so only those are
// named; a key not listed here is not drawn.
const ITEM_ORDER = [
  'members',
  'policies',
  'sensitiveData',
  'riskScenarios',
  'customRiskFrameworks',
  'modules',
  'pages',
  'charts',
  'agents',
  'chatbots',
  'customApps',
  'knowledgeBases',
  'automations',
  'workflows',
  'endUserRoles',
  'endUsers',
  'aiSystems',
  'knowledgeRegister',
  'runtimeEnforcements',
  'monitoringRules',
  'incidents',
  'features',
  'privacy',
  'tasks',
  'reviews',
  'backlogItems',
]

// A stage's counts above zero, in order: key and number.
export function stageCounts(s: StageStatus): { key: string; n: number }[] {
  const items = s.items ?? {}
  return ITEM_ORDER.filter(k => (items[k] ?? 0) > 0).map(k => ({ key: k, n: items[k] }))
}

// The pill meaning a gate state is drawn in.
export const GATE_TONE: Record<string, string> = {
  signed: 'positive',
  awaiting: 'info',
  'sent-back': 'negative',
  lapsed: 'attention',
  'not-requested': 'neutral',
}

// The pill meaning a project status is drawn in.
export const STATUS_TONE: Record<string, string> = {
  draft: 'info',
  active: 'positive',
  published: 'positive',
}

// A section key in words, for a section gate: "dataLayer" → "Data layer".
export function sectionWords(key: string): string {
  const words = key.replace(/([a-z0-9])([A-Z])/g, '$1 $2').toLowerCase()
  return words.charAt(0).toUpperCase() + words.slice(1)
}
