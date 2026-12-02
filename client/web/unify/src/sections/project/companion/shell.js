// The companion shell's rules, apart from any flow: which step is current,
// what the rail shows, what the primary button does, which Why text reads.

export const DEPTHS = ['plain', 'technical']

export const clampStep = (n, total) => Math.min(Math.max(Number(n) || 1, 1), Math.max(total, 1))

// The first step before `n` whose gate is shut, by number; 0 when none is.
export const firstGate = (gates, n) => {
  const i = (gates || []).slice(0, n - 1).findIndex(Boolean)
  return i < 0 ? 0 : i + 1
}

// Rail entries: the ones before the current read done. A step past one whose
// gate is shut is locked (`blockedBy` names that step); the steps up to the
// current one never are.
export const railSteps = (count, current, gates = []) =>
  Array.from({ length: count }, (_, i) => {
    const n = i + 1
    const state = n === current ? 'current' : n < current ? 'done' : 'upcoming'
    const blockedBy = n > current ? firstGate(gates, n) : 0
    return { n, state, mark: state === 'done' ? '✓' : String(n), locked: !!blockedBy, blockedBy }
  })

export const isLastStep = (step, total) => step >= total

// What pressing the primary button does on a step: show the gate note, move
// on, or apply the flow.
export const advance = ({ step, total, built, fallbackGate }) => {
  if (built?.gate) return { action: 'gate', hint: built.gateNote || fallbackGate }
  if (isLastStep(step, total)) return { action: 'apply' }
  return { action: 'next', step: step + 1 }
}

// The Why panel's text for a depth: the first paragraph is the body, the
// rest the extra line.
export const whyText = (why, depth) => {
  const list = (depth === 'technical' ? why?.technical : why?.plain) || []
  return { body: list[0] || '', extra: list.slice(1).join(' ') }
}

// Review values that state nothing read greyed out.
export const isEmptyValue = (value, empties) => !value || (empties || []).includes(value)

// The Setup sections before and after a flow's own that also carry a flow
// the person can apply (`applicable`), in Setup order: null at either end,
// and null altogether while there is neither.
export const setupNeighbours = (flowKey, flows, setupSections, applicable = () => true) => {
  const order = (setupSections || [])
    .map(section => Object.values(flows).find(f => f.stage === 'setup' && f.section === section))
    .filter(f => f && (f.key === flowKey || applicable(f)))
  const i = order.findIndex(f => f.key === flowKey)
  if (i < 0 || order.length < 2) return null
  return { prev: order[i - 1] || null, next: order[i + 1] || null }
}

// A refusal's message as a person can read it: the server's own message
// when the response carries one; empty for a database error or a bare
// status line, which say nothing to them.
const RAW_ERROR =
  /duplicate key|unique constraint|violates|sqlstate|\bpq:|\bsql:|^request failed with status code/i

export const readableError = err => {
  const text = String(err?.response?.data?.error?.message || err?.message || '').trim()
  return !text || RAW_ERROR.test(text) ? '' : text
}

// Runs apply steps one at a time and stops at the first failure. Steps that
// went through and carry an `undo` are then undone, newest first, so a
// failure leaves things as they were. Reports what went through and stays
// (each with the `value` its run resolved to), what was undone, and what
// failed.
export const runSteps = async steps => {
  const applied = []
  for (const step of steps) {
    let value
    try {
      value = await step.run()
    } catch (error) {
      const rolledBack = []
      for (const done of [...applied].reverse()) {
        if (!done.undo) continue
        try {
          await done.undo(done.value)
          rolledBack.push(done)
        } catch {
          // stays among the steps that went through
        }
      }
      const kept = applied.filter(s => !rolledBack.includes(s))
      return { ok: false, applied: kept, rolledBack, failed: step, error }
    }
    applied.push({ ...step, value })
  }
  return { ok: true, applied }
}
