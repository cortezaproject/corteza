// An End step's Returns as its arguments: one per value the run returns,
// named by its target.
export const RETURNS_ARGUMENT = 'returns'

// The End's arguments that are returned values.
export function returnRows(args) {
  return (args || []).filter(a => a?.argumentName === RETURNS_ARGUMENT)
}

// The type a typed-in value is returned as: true/false a Boolean, a plain
// number a number, anything else (a code with a leading zero included) text.
export function literalType(value) {
  const v = String(value ?? '').trim()
  if (v === 'true' || v === 'false') return 'Boolean'
  if (/^-?(0|[1-9]\d*)$/.test(v)) return 'Integer'
  if (/^-?(0|[1-9]\d*)\.\d+$/.test(v)) return 'Float'
  return 'String'
}

// A name no row has yet: value1, value2, …
export function nextReturnName(rows) {
  const taken = new Set((rows || []).map(r => r.target))
  let n = 1
  while (taken.has(`value${n}`)) n++
  return `value${n}`
}
