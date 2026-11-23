<template>
  <DynamicForm
    :processed-segments="processedSegments"
    :show-reference-toggle="true"
    @update:value="handleValueUpdate"
    @toggle-reference="onToggleReference"
    @clear-reference="handleClearReference"
    @update-reference-source="handleReferenceSourceUpdate"
  />
</template>

<script setup>
import { computed, provide, toRef } from 'vue'
import { useSegmentForm } from '@/sections/taq/composables/useSegmentForm'
import { ANY_TRIGGER_SCOPE } from '@/sections/taq/utils/reference-binding'
import DynamicForm from './DynamicForm.vue'

const props = defineProps({
  functionDef: {
    type: Object,
    required: true,
  },
  arguments: {
    type: Array,
    default: () => [],
  },
  upstreamResults: {
    type: Array,
    default: () => [],
  },
  nodes: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['update:arguments', 'toggleReference'])

// Expose the live arguments so inputs can read sibling values (e.g. the
// selected spreadsheet/tab).
provide('taq-arguments', toRef(props, 'arguments'))

const parameters = computed(() => props.functionDef.parameters || [])

function getParam(argumentName) {
  return parameters.value.find(p => p.argumentName === argumentName)
}

// The form input bound to an argument, if the step's form shows one.
function getInput(argumentName) {
  for (const segment of props.functionDef.segments || []) {
    for (const section of segment.sections || []) {
      for (const element of section.elements || []) {
        if (element.input?.argument === argumentName) return element.input
      }
    }
  }
  return null
}

// Clearing an optional argument removes it from the step, together with the
// arguments its input names under `clears`, so the step runs as if it was
// never set. A required one stays, emptied, so the builder still flags it.
function withoutCleared(args, argumentName) {
  const input = getInput(argumentName)
  if (getParam(argumentName)?.required || input?.required) {
    return args.map(a =>
      a.argumentName === argumentName
        ? { ...a, value: null, scope: undefined, source: undefined, expr: undefined }
        : a,
    )
  }
  const removed = [argumentName, ...(input?.context?.clears || [])]
  return args.filter(a => !removed.includes(a.argumentName))
}

// Get value for a non-aggregate argument
function getValue(argumentName) {
  const expr = props.arguments.find(a => a.argumentName === argumentName)
  // If this arg has a reference, don't return the value (it's in reference mode)
  if (expr?.scope && (expr?.source || expr?.expr)) return null
  return expr?.value ?? null
}

// Get aggregate values as { [target]: { value, scope?, source? } } object (for FieldValueMap)
//
// A multi-value field is stored as one Expr per value, all sharing the target —
// that is what the server folds into a KVV. So a target seen more than once
// reads back as an array, and one seen once as a plain value.
function getAggregateValue(argumentName) {
  const exprs = props.arguments.filter(a => a.argumentName === argumentName)
  if (exprs.length === 0) return null
  const result = {}
  for (const expr of exprs) {
    if (!expr.target) continue
    if (expr.scope && expr.expr) {
      // Reference row
      result[expr.target] = { value: '', scope: expr.scope, source: expr.expr }
      continue
    }
    // Literal value row
    const value = expr.value ?? expr.expr ?? ''
    const seen = result[expr.target]
    if (seen && !seen.scope) {
      seen.value = Array.isArray(seen.value) ? [...seen.value, value] : [seen.value, value]
    } else {
      result[expr.target] = { value }
    }
  }
  return Object.keys(result).length > 0 ? result : null
}

// Get reference info for an argument (scope + source)
function getReferenceInfo(argumentName) {
  const expr = props.arguments.find(a => a.argumentName === argumentName)
  if (expr?.scope && (expr?.source || expr?.expr)) {
    return { scope: expr.scope, source: expr.source || expr.expr }
  }
  return null
}

/**
 * Resolve a reference value at design time.
 * For trigger references: look up the trigger node's constraints for the matching property.
 */
function resolveReferenceValue(scope, source) {
  // Read from whichever trigger started the run: known when every trigger
  // gives the same value
  if (scope === ANY_TRIGGER_SCOPE) {
    const values = props.nodes
      .filter(n => n.type === 'trigger')
      .map(n => resolveReferenceValue(n.data?.ref, source))
    return values.length && values.every(v => v && v === values[0]) ? values[0] : null
  }

  // Find the node whose handle (data.ref) matches the scope
  const node = props.nodes.find(n => n.data?.ref === scope)
  if (!node) return null

  // For trigger nodes, look up constraints
  if (node.type === 'trigger') {
    const constraints = node.data?.constraints || []
    const constraint = constraints.find(c => c.name === source)
    if (constraint?.values?.length) {
      return constraint.values[0]['@value'] ?? null
    }
  }

  return null
}

// Applies one edit's changes to the arguments and emits them once.
function onUpdate(changes) {
  emit(
    'update:arguments',
    changes.reduce(
      (args, { argumentName, value }) => withArgument(args, argumentName, value),
      props.arguments,
    ),
  )
}

function withArgument(args, argumentName, value) {
  const param = getParam(argumentName)
  const isTypeAggregate =
    param?.types && (param.types.includes('FieldValueMap') || param.types.includes('Array'))
  const isAgg = param?.aggregate || isTypeAggregate || false

  let newArgs = [...args]

  if (value === null || value === undefined) {
    // Cascade clear: null out or remove the argument
    if (isAgg) {
      newArgs = newArgs.filter(a => a.argumentName !== argumentName)
    } else {
      newArgs = withoutCleared(newArgs, argumentName)
    }
  } else if (isAgg && typeof value === 'object') {
    // Remove all existing entries for this aggregate argument
    newArgs = newArgs.filter(a => a.argumentName !== argumentName)
    // Add one Expr per target/value pair (supports both literal and reference rows)
    for (const [target, rowData] of Object.entries(value)) {
      if (rowData && typeof rowData === 'object' && 'scope' in rowData && rowData.scope) {
        // Reference row
        newArgs.push({
          argumentName,
          target,
          type: 'String',
          scope: rowData.scope,
          expr: rowData.source,
          value: undefined,
        })
      } else {
        // Literal value row: one Expr per value, so a multi-value field folds
        // into a KVV server-side. An emptied list still writes one blank Expr,
        // which is what keeps the row on screen after a reload.
        const val = rowData && typeof rowData === 'object' ? rowData.value : rowData
        const vals = Array.isArray(val) ? (val.length ? val : ['']) : [val]
        for (const value of vals) {
          newArgs.push({
            argumentName,
            target,
            type: 'String',
            value,
          })
        }
      }
    }
  } else {
    // Non-aggregate: find existing or create — clear any reference fields
    const idx = newArgs.findIndex(a => a.argumentName === argumentName)
    const expr = {
      argumentName,
      type: param?.types?.[0] || 'Any',
      value,
      scope: undefined,
      source: undefined,
      expr: undefined,
    }
    if (idx !== -1) {
      newArgs[idx] = { ...newArgs[idx], ...expr }
    } else {
      newArgs.push(expr)
    }
  }

  return newArgs
}

// Handle setting a reference on an argument
// When `target` is provided, it targets a specific row in an aggregate argument (e.g. FieldValueMap)
function onReferenceSelect(argumentName, { scope, source, types }, target) {
  const param = getParam(argumentName)
  let newArgs = [...props.arguments]

  if (target) {
    // Per-row reference for aggregate arguments
    // Find existing entry for this target, or add new one
    const idx = newArgs.findIndex(a => a.argumentName === argumentName && a.target === target)
    const entry = {
      argumentName,
      target,
      type: 'String',
      scope,
      expr: source,
      value: undefined,
    }

    if (idx !== -1) {
      newArgs[idx] = { ...newArgs[idx], ...entry }
    } else {
      newArgs.push(entry)
    }
  } else {
    // Whole-argument reference (non-aggregate), typed as the picked output
    // when the parameter accepts that type
    const idx = newArgs.findIndex(a => a.argumentName === argumentName)
    const expr = {
      argumentName,
      type: param?.types?.find(t => types?.includes(t)) || param?.types?.[0] || 'Any',
      scope,
      expr: source,
      value: undefined,
    }

    if (idx !== -1) {
      newArgs[idx] = { ...newArgs[idx], ...expr }
    } else {
      newArgs.push(expr)
    }

    // A picked reference replaces what the arguments under `clears` went with,
    // e.g. the name typed for attachment content: the document has its own.
    const clears = getInput(argumentName)?.context?.clears || []
    newArgs = newArgs.filter(a => !clears.includes(a.argumentName))
  }

  emit('update:arguments', newArgs)
}

// Handle clearing a reference
function handleClearReference(argumentName) {
  emit('update:arguments', withoutCleared(props.arguments, argumentName))
}

// Handle editing a reference source (user typed in the reference chip)
function handleReferenceSourceUpdate(argumentName, newSource) {
  let newArgs = [...props.arguments]
  const idx = newArgs.findIndex(a => a.argumentName === argumentName)
  if (idx !== -1 && newArgs[idx].scope) {
    newArgs[idx] = { ...newArgs[idx], expr: newSource, source: undefined }
    emit('update:arguments', newArgs)
  }
}

// Expose onReferenceSelect for parent components
defineExpose({ onReferenceSelect })

const { processedSegments, updateValue } = useSegmentForm({
  segments: () => props.functionDef.segments || [],
  parameters: () => parameters.value,
  getValue,
  getAggregateValue,
  onUpdate,
  getReferenceInfo,
  resolveReferenceValue,
  upstreamResults: () => props.upstreamResults,
})

function handleValueUpdate(argumentName, value) {
  updateValue(argumentName, value)
}

// Enrich toggleReference with the parameter's accepted types
// Handles both plain string (argument name) and { argument, target } (per-row FieldValueMap/Array)
function onToggleReference(payload) {
  const argumentName = typeof payload === 'string' ? payload : payload.argument
  const target = typeof payload === 'object' ? payload.target : undefined
  const rowTypes = typeof payload === 'object' ? payload.types : undefined
  const param = getParam(argumentName)

  // If selecting a reference for an entire array argument, use param.types.
  // If selecting a reference for a single ELEMENT (target is defined), prefer the
  // declared row types when provided (e.g. WorkflowInputMap), else fall back to Any.
  // A whole argument whose input narrows its reference types (e.g. only rendered
  // documents) offers just those.
  const expectedTypes = target
    ? rowTypes?.length
      ? rowTypes
      : ['Any']
    : rowTypes?.length
      ? rowTypes
      : param?.types || ['Any']

  emit('toggleReference', {
    name: argumentName,
    types: expectedTypes,
    target,
  })
}
</script>
