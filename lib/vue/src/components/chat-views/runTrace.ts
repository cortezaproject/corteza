// A TAQ or workflow run as the run view draws it, from the view data an
// automation_*_execution_trace call carries beside its result.

import { type ToolResultLike, viewDataKey } from './toolResult'

export type RunStep = {
  name: string
  kind?: string
  function?: string
  depth?: number
  runs: number
  ms: number
  error?: string
}

export type RunView = {
  kind: 'taq' | 'workflow'
  name: string
  icon?: string
  color?: string
  url?: string
  status?: string
  startedAt?: string
  endedAt?: string
  startedBy?: string
  steps: RunStep[]
  more?: number
}

// The steps shown before the rest fold away, and how many lead a folded run.
export const STEPS_SHOWN = 12
export const STEPS_LEADING = 5

export const RUN_TONE: Record<string, string> = {
  completed: 'positive',
  failed: 'negative',
  running: 'info',
  started: 'info',
  created: 'info',
  paused: 'attention',
  prompted: 'attention',
  suspended: 'attention',
  cancelled: 'neutral',
  canceled: 'neutral',
}

// The run a result carries, or undefined when it holds none.
export function parseRun(result: ToolResultLike | undefined): RunView | undefined {
  const run = result?._meta?.[viewDataKey] as RunView | undefined
  if (!run || (run.kind !== 'taq' && run.kind !== 'workflow') || !Array.isArray(run.steps)) {
    return undefined
  }
  return run
}

// The rows a folded run shows: the first few, and the first failed step
// wherever it is. Each keeps its place in the run.
export function foldedSteps(steps: RunStep[]): { step: RunStep; at: number }[] {
  const all = steps.map((step, at) => ({ step, at }))
  if (steps.length <= STEPS_SHOWN) return all
  const failed = steps.findIndex(s => s.error)
  return all.filter(({ at }) => at < STEPS_LEADING || at === failed)
}

// How long a step or run took, as a person reads it.
export function duration(ms: number, locale?: string): string {
  if (ms < 0.1) return `< ${(0.1).toLocaleString(locale)} ms`
  if (ms < 1000) {
    const digits = ms < 10 ? 1 : 0
    return `${ms.toLocaleString(locale, { maximumFractionDigits: digits })} ms`
  }
  return `${(ms / 1000).toLocaleString(locale, { maximumFractionDigits: 1 })} s`
}

// How long the run took, from its start to its end; undefined while it runs.
export function runMs(run: RunView): number | undefined {
  if (!run.startedAt || !run.endedAt) return undefined
  const ms = Date.parse(run.endedAt) - Date.parse(run.startedAt)
  return Number.isFinite(ms) && ms >= 0 ? ms : undefined
}

// How many rounds an iterator ran: how often the first step inside it ran,
// none when no step ran inside it.
export function rounds(steps: RunStep[], at: number): number | undefined {
  if (steps[at]?.kind !== 'iterator') return undefined
  const next = steps[at + 1]
  return next?.depth ? next.runs : 0
}
