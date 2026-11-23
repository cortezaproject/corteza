/**
 * The identity scopes the reference panel offers above the flow's own steps.
 *
 * The runtime injects them as fields of the global execution scope rather than
 * as step outputs, so `scope: "invoker"` is not a scope it can resolve — the
 * automation's own validator rejects it as `scope.unknown` and the TAQ never
 * registers. On the wire they are a dotted expression over the global scope.
 * The builder keeps addressing them as scopes, because that is how they are
 * grouped, listed and highlighted in the panel.
 */
const IDENTITY_SCOPES = ['invoker', 'runner']

const DOTTED = new RegExp(`^(${IDENTITY_SCOPES.join('|')})\\.(.+)$`)

interface ArgumentExpr {
  scope?: string
  expr?: string
  source?: string
  [k: string]: unknown
}

/** An argument as the builder holds it → as the API takes it. */
export function toWireArgument<T extends ArgumentExpr>(arg: T): T {
  if (!arg || !arg.scope || !IDENTITY_SCOPES.includes(arg.scope)) return arg

  const field = arg.expr || arg.source
  if (!field) return arg

  return { ...arg, scope: '', expr: `${arg.scope}.${field}`, source: undefined }
}

/** An argument as the API returns it → as the builder holds it. */
export function fromWireArgument<T extends ArgumentExpr>(arg: T): T {
  if (!arg || arg.scope) return arg

  const match = typeof arg.expr === 'string' ? arg.expr.match(DOTTED) : null
  if (!match) return arg

  return { ...arg, scope: match[1], expr: match[2] }
}

/**
 * An argument holding nothing: no value and no reference. Saved, it fails the
 * run ("cannot cast <nil> to Reader"), so it is left out. An empty string is a
 * value: a list field stores one to keep an emptied row on screen.
 */
const holdsNothing = (arg: ArgumentExpr): boolean =>
  !!arg && (arg.value === null || arg.value === undefined) && !arg.expr && !arg.source

/** Arguments as the builder holds them → as the API takes them, without empty ones. */
export const toWireArguments = <T extends ArgumentExpr>(args: T[] | undefined): T[] =>
  (args || []).filter(a => !holdsNothing(a)).map(toWireArgument)

export const fromWireArguments = <T extends ArgumentExpr>(args: T[] | undefined): T[] =>
  (args || []).map(fromWireArgument)

interface ConditionNode {
  symbol?: string
  meta?: Record<string, unknown>
  args?: ConditionNode[]
  [k: string]: unknown
}

/**
 * A condition addresses its scope differently from an argument: the evaluator
 * defaults to the global scope and understands a dotted symbol, so an identity
 * reference is a dotted symbol there rather than a dotted expression.
 */
function mapConditionRefs(
  node: ConditionNode | null,
  fn: (n: ConditionNode) => ConditionNode,
): ConditionNode | null {
  if (!node || typeof node !== 'object') return node
  if (Array.isArray(node.args)) {
    return { ...node, args: node.args.map(a => mapConditionRefs(a, fn) as ConditionNode) }
  }
  return node.symbol ? fn(node) : node
}

/** A condition as the builder holds it → as the API takes it. */
export function toWireCondition(node: ConditionNode | null): ConditionNode | null {
  return mapConditionRefs(node, n => {
    const scope = n.meta?.scope
    if (typeof scope !== 'string' || !IDENTITY_SCOPES.includes(scope)) return n
    return { ...n, symbol: `${scope}.${n.symbol}`, meta: { ...n.meta, scope: 'global' } }
  })
}

/** A condition as the API returns it → as the builder holds it. */
export function fromWireCondition(node: ConditionNode | null): ConditionNode | null {
  return mapConditionRefs(node, n => {
    const scope = n.meta?.scope
    if (scope && scope !== 'global') return n
    const match = typeof n.symbol === 'string' ? n.symbol.match(DOTTED) : null
    if (!match) return n
    return { ...n, symbol: match[2], meta: { ...n.meta, scope: match[1] } }
  })
}

/**
 * The scope a step reads trigger values from when a TAQ has several triggers:
 * the run's input, which holds whichever trigger started the run. With one
 * trigger, references name that trigger's handle instead.
 */
export const ANY_TRIGGER_SCOPE = 'global'

/** Arguments with every scope in `from` renamed to `to`; the same array when none is. */
export function rebindArguments<T extends ArgumentExpr>(
  args: T[] | undefined,
  from: string[],
  to: string,
): T[] | undefined {
  if (!args?.some(a => a?.scope && from.includes(a.scope))) return args
  return args.map(a => (a?.scope && from.includes(a.scope) ? { ...a, scope: to } : a))
}

/** A condition with every scope in `from` renamed to `to`; the same node when none is. */
export function rebindCondition(
  node: ConditionNode | null,
  from: string[],
  to: string,
): ConditionNode | null {
  let changed = false
  const out = mapConditionRefs(node, n => {
    const scope = n.meta?.scope
    if (typeof scope !== 'string' || !from.includes(scope)) return n
    changed = true
    return { ...n, meta: { ...n.meta, scope: to } }
  })
  return changed ? out : node
}
