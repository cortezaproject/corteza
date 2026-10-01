// The co-pilot shell's rules, apart from any flow: which step is current,
// what the rail shows, what the primary button does, which Why text reads.

export const DEPTHS = ['plain', 'technical']

export const clampStep = (n, total) => Math.min(Math.max(Number(n) || 1, 1), Math.max(total, 1))

// Rail entries: every step is clickable; the ones before the current read done.
export const railSteps = (count, current) =>
  Array.from({ length: count }, (_, i) => {
    const n = i + 1
    const state = n === current ? 'current' : n < current ? 'done' : 'upcoming'
    return { n, state, mark: state === 'done' ? '✓' : String(n) }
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

// The Setup sections either side of a flow's own that also carry a flow, in
// Setup order and wrapping; null while fewer than two Setup sections do.
export const setupNeighbours = (flowKey, flows, setupSections) => {
  const order = (setupSections || [])
    .map(section => Object.values(flows).find(f => f.stage === 'setup' && f.section === section))
    .filter(Boolean)
  const i = order.findIndex(f => f.key === flowKey)
  if (i < 0 || order.length < 2) return null
  return {
    prev: order[(i - 1 + order.length) % order.length],
    next: order[(i + 1) % order.length],
  }
}

// Runs apply steps one at a time and stops at the first failure, reporting
// what went through, each with the `value` its run resolved to, and what did
// not.
export const runSteps = async steps => {
  const applied = []
  for (const step of steps) {
    let value
    try {
      value = await step.run()
    } catch (error) {
      return { ok: false, applied, failed: step, error }
    }
    applied.push({ ...step, value })
  }
  return { ok: true, applied }
}
