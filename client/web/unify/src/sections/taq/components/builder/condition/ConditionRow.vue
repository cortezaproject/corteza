<template>
  <div class="condition-row flex items-start gap-1">
    <div class="flex flex-col gap-1 flex-1 min-w-0">
      <!-- Row 1: variable -->
      <div class="flex items-center gap-1">
        <!-- Variable: reference chip when linked, else input + link button -->
        <CReferenceChip
          v-if="hasVariableRef"
          :label="variableRefLabel"
          size="small"
          class="flex-1 min-w-0"
          @click="emit('toggleReference', { side: 'variable', edgeId, rowIndex })"
          @clear="onClearVariable"
          @update:label="onVariableRefEdit"
        />
        <div v-else class="flex items-center gap-1 flex-1 min-w-0">
          <InputText
            :model-value="symbolStr"
            :placeholder="$t('builder.condition.selectValue')"
            class="flex-1 min-w-0"
            size="small"
            @focus="emit('toggleReference', { side: 'variable', edgeId, rowIndex })"
            @update:model-value="onSymbolChange"
          />
          <Button
            icon="pi pi-link"
            text
            rounded
            size="small"
            :severity="isVariableRefActive ? 'primary' : 'secondary'"
            :aria-label="$t('builder.form.referenceToggle')"
            @click="emit('toggleReference', { side: 'variable', edgeId, rowIndex })"
          />
        </div>
      </div>

      <!-- Row 2: operator -->
      <CInputSelect
        :model-value="node.ref || 'eq'"
        :options="operatorOptions"
        option-label="label"
        option-value="value"
        size="small"
        class="w-full"
        @update:model-value="onOperatorChange"
      />

      <!-- Row 3: value (hidden for null checks) -->
      <template v-if="!isNullCheck">
        <CReferenceChip
          v-if="hasValueRef"
          :label="valueRefLabel"
          size="small"
          class="min-w-0"
          @click="emit('toggleReference', { side: 'value', edgeId, rowIndex })"
          @clear="onClearValue"
          @update:label="onValueRefEdit"
        />
        <div
          v-else
          class="flex items-center gap-1"
          @focusin="emit('toggleReference', { side: 'value', edgeId, rowIndex })"
        >
          <!-- Is one of: several values, as chips or in the field's own multi-value editor -->
          <CInputTags
            v-if="isOneOfOp && group !== 'choice'"
            :model-value="listValue"
            :placeholder="$t('builder.condition.addValues')"
            class="condition-values flex-1 min-w-0"
            @update:model-value="onListChange"
          />
          <CFieldEditor
            v-else-if="isOneOfOp"
            :field="multiFieldDef"
            :namespace="resolvedNamespace"
            :model-value="listValue"
            class="flex-1 min-w-0"
            @update:model-value="onListChange"
          />
          <CFieldEditor
            v-else
            :field="resolvedFieldDef"
            :namespace="resolvedNamespace"
            :model-value="valueVal"
            class="flex-1 min-w-0"
            @update:model-value="onValueChange"
          />
          <Button
            icon="pi pi-link"
            text
            rounded
            size="small"
            :severity="isValueRefActive ? 'primary' : 'secondary'"
            :aria-label="$t('builder.form.referenceToggle')"
            @click="emit('toggleReference', { side: 'value', edgeId, rowIndex })"
          />
        </div>
      </template>
    </div>

    <!-- Delete (outside the card) -->
    <Button
      icon="pi pi-trash"
      text
      rounded
      size="small"
      severity="danger"
      class="shrink-0"
      :aria-label="$t('builder.condition.remove')"
      @click="emit('delete')"
    />
  </div>
</template>

<script setup>
import { computed, inject, ref as vueRef, watch, watchEffect } from 'vue'
import { useI18n } from 'vue-i18n'
import CReferenceChip from '../form/CReferenceChip.vue'
import { CFieldEditor } from '@planetcrust/human-vue/src/components/field'
import { components, useModuleStore } from '@planetcrust/human-vue'
import {
  isEmptyCheck,
  isOneOf,
  offers,
  operatorGroup,
  operatorLabelKey,
  operatorsFor,
} from '@/sections/taq/utils/condition-operators'

const { CInputSelect, CInputTags } = components

const { t } = useI18n()
const $ComposeAPI = inject('$ComposeAPI')
const moduleStore = useModuleStore()

const props = defineProps({
  node: { type: Object, required: true },
  edgeId: { type: String, default: '' },
  rowIndex: { type: Number, default: 0 },
})

const emit = defineEmits(['update', 'delete', 'toggleReference'])

// Injected upstream results for resolving scope handles to step names
const upstreamResults = inject('taq-upstream-results', vueRef([]))

// Injected active reference argument to show active state on link buttons
const activeReferenceArgument = inject('activeReferenceArgument', vueRef(null))

const isVariableRefActive = computed(() => {
  const arg = activeReferenceArgument.value
  return (
    arg?.isCondition &&
    arg.edgeId === props.edgeId &&
    arg.side === 'variable' &&
    arg.rowIndex === props.rowIndex
  )
})

const isValueRefActive = computed(() => {
  const arg = activeReferenceArgument.value
  return (
    arg?.isCondition &&
    arg.edgeId === props.edgeId &&
    arg.side === 'value' &&
    arg.rowIndex === props.rowIndex
  )
})

function resolveLabel(scope, symbol) {
  return symbol
}

// Operator definitions — must match server/pkg/ast/eval.go refs
// What the checked value is decides the operators offered
const group = computed(() =>
  operatorGroup({ kind: resolvedFieldDef.value.kind, ...variableInfo.value }),
)

const operatorOptions = computed(() =>
  operatorsFor(group.value, props.node.ref || 'eq').map(op => ({
    value: op,
    label: t(operatorLabelKey(op, group.value)),
  })),
)

const isNullCheck = computed(() => isEmptyCheck(props.node.ref))
const isOneOfOp = computed(() => isOneOf(props.node.ref))

// --- Variable (left side) ---

const leftArg = computed(() => props.node.args?.[0])

const hasVariableRef = computed(() => {
  const left = leftArg.value
  return left?.symbol && left?.meta?.scope
})

const variableRefLabel = computed(() => {
  const left = leftArg.value
  if (!left) return ''
  const scope = left.meta?.scope || ''
  const symbol = left.symbol || ''
  return scope ? resolveLabel(scope, symbol) : symbol
})

const symbolStr = computed(() => leftArg.value?.symbol || '')

function makeFieldDef(kind = 'String', options = {}) {
  return { kind, name: 'value', label: '', options, isMulti: false, isRequired: false }
}

const resolvedFieldDef = vueRef(makeFieldDef())
// Whether the checked value's type is known, and whether it is a list
const variableInfo = vueRef({ known: false, isList: false })
// The field's own editor taking several values, for "is one of"
const multiFieldDef = computed(() => ({ ...resolvedFieldDef.value, isMulti: true }))
// The namespace the resolved field's module lives in; Record/User sub-editors
// need it to list records, and the builder has no `$namespace` to inject.
const resolvedNamespace = vueRef({})
const userChangedSymbol = vueRef(false)
// A variable picked from Step Results: its operator follows the new type,
// its value stays
const variablePicked = vueRef(false)

// Derived for use in onValueChange typing logic
const resolvedVariableType = computed(() => resolvedFieldDef.value.kind)

// A changed variable keeps an operator its type offers; a typed one whose
// type changed starts with an empty value
watch([resolvedVariableType, group], ([kind, grp], [oldKind]) => {
  const typed = userChangedSymbol.value
  const picked = variablePicked.value
  userChangedSymbol.value = false
  variablePicked.value = false
  if (!oldKind) return

  const op = props.node.ref || 'eq'
  const fixOp = (typed || picked) && !offers(grp, op)
  const clearValue = typed && kind !== oldKind && !hasValueRef.value
  if (!fixOp && !clearValue) return

  const newNode = cloneNode(props.node)
  if (fixOp) newNode.ref = operatorsFor(grp)[0]
  withValueFor(newNode, op, clearValue)
  emit('update', newNode)
})

// The value side's field and namespace, assigned together once resolved: a
// record picker shown an empty namespace in between reads it as a module
// change and clears its value.
let resolveRun = 0
watchEffect(async () => {
  const run = ++resolveRun
  const { fieldDef, namespace, known, isList } = await resolveValueField(
    leftArg.value,
    upstreamResults.value,
  )
  if (run !== resolveRun) return
  resolvedFieldDef.value = fieldDef
  resolvedNamespace.value = namespace
  variableInfo.value = { known, isList }
})

async function resolveValueField(left, upstream) {
  const plain = kind => ({
    fieldDef: makeFieldDef(kind),
    namespace: {},
    known: !!kind,
    isList: false,
  })

  if (!left?.symbol || !left?.meta?.scope) return plain()
  const scope = left.meta.scope
  const symbol = left.symbol

  const step = upstream.find(s => s.handle === scope)
  if (!step) return plain()

  const topLevelName = symbol.split('.')[0]
  const topLevel = (step.properties || step.results || []).find(r => r.sourceName === topLevelName)
  if (!topLevel) return plain()

  if (symbol === topLevelName) {
    const type = topLevel.types?.[0]
    return { ...plain(type || 'String'), known: !!type }
  }

  if (topLevel.types?.includes('ComposeRecord') && symbol.startsWith(`${topLevelName}.`)) {
    const fieldPath = symbol.substring(topLevelName.length + 1)

    if (fieldPath === 'recordID' || fieldPath === 'moduleID' || fieldPath === 'namespaceID') {
      return plain('ID')
    }
    if (
      fieldPath === 'ownedBy' ||
      fieldPath === 'createdBy' ||
      fieldPath === 'updatedBy' ||
      fieldPath === 'deletedBy'
    ) {
      return plain('UserSelector')
    }
    if (fieldPath === 'createdAt' || fieldPath === 'updatedAt' || fieldPath === 'deletedAt') {
      return plain('DateTime')
    }
    if (fieldPath.startsWith('values.')) {
      const customFieldName = fieldPath.substring(7)
      if (topLevel.namespaceID && topLevel.moduleID) {
        try {
          const mod = await moduleStore.findByID({
            namespaceID: topLevel.namespaceID,
            moduleID: topLevel.moduleID,
          })
          const field = mod.fields?.find(f => f.name === customFieldName)
          if (field) {
            return {
              namespace: { namespaceID: topLevel.namespaceID },
              known: true,
              isList: !!field.isMulti,
              fieldDef: {
                kind: field.kind,
                name: field.name,
                label: field.label || field.name,
                options: field.options || {},
                isMulti: false,
                isRequired: false,
              },
            }
          }
        } catch {
          // fall through to default field def
        }
      }
    }
  }

  return plain()
}

// --- Value (right side) ---

const rightArg = computed(() => props.node.args?.[1])

const hasValueRef = computed(() => {
  const right = rightArg.value
  return right?.symbol && right?.meta?.scope
})

const valueRefLabel = computed(() => {
  const right = rightArg.value
  if (!right) return ''
  const scope = right.meta?.scope || ''
  const symbol = right.symbol || ''
  return scope ? resolveLabel(scope, symbol) : symbol
})

const valueVal = computed(() => {
  const right = rightArg.value
  if (!right) return ''
  if (right.symbol) return right.symbol
  if (right.value && typeof right.value === 'object') {
    return right.value['@value'] ?? ''
  }
  return ''
})

// The values of "is one of", as text for the inputs
const listValue = computed(() => {
  const v = rightArg.value?.value?.['@value']
  if (!Array.isArray(v)) return []
  return v.map(item => String(item && typeof item === 'object' ? item['@value'] : item))
})

// --- Deep clone helper ---

function cloneNode(node) {
  return JSON.parse(JSON.stringify(node))
}

// --- Event handlers ---

function onSymbolChange(val) {
  userChangedSymbol.value = true
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [null, null]
  newNode.args[0] = { symbol: val, meta: {} }
  if (!newNode.args[1] && !isNullCheck.value) {
    newNode.args[1] = { value: { '@type': 'String', '@value': '' } }
  }
  emit('update', newNode)
}

function onClearVariable() {
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [null, null]
  newNode.args[0] = { symbol: '', meta: {} }
  emit('update', newNode)
}

function onVariableRefEdit(val) {
  userChangedSymbol.value = true
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [null, null]
  const scope = newNode.args[0]?.meta?.scope || ''
  newNode.args[0] = { symbol: val, meta: { scope } }
  emit('update', newNode)
}

function onClearValue() {
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [{ symbol: '', meta: {} }]
  newNode.args[1] = { value: { '@type': 'String', '@value': '' } }
  emit('update', newNode)
}

function onValueRefEdit(val) {
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [null, null]
  const scope = newNode.args[1]?.meta?.scope || ''
  newNode.args[1] = { symbol: val, meta: { scope } }
  emit('update', newNode)
}

// Shapes a node's value side for its operator: none for an empty check, a
// list for "is one of", else one value. `from` is the operator it had; the
// value is reset when the shape changes, or when `reset` asks.
function withValueFor(newNode, from, reset = false) {
  const op = newNode.ref
  if (!newNode.args) newNode.args = [{ symbol: '', meta: {} }]
  if (isEmptyCheck(op)) {
    newNode.args = newNode.args.slice(0, 1)
    return newNode
  }
  const right = newNode.args[1]
  const linked = right?.symbol && right?.meta?.scope
  const shapeChanged = isOneOf(op) !== isOneOf(from) || isEmptyCheck(from)
  if (!right || (!linked && (reset || shapeChanged))) {
    newNode.args[1] = isOneOf(op)
      ? { value: { '@type': 'Array', '@value': [] } }
      : { value: { '@type': 'String', '@value': '' } }
  }
  return newNode
}

function onOperatorChange(op) {
  const newNode = cloneNode(props.node)
  const from = newNode.ref || 'eq'
  newNode.ref = op
  emit('update', withValueFor(newNode, from))
}

// "Is one of" values, saved as a plain list the server types item by item:
// numbers stay numbers, everything else is text (IDs too)
function onListChange(values) {
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [{ symbol: '', meta: {} }]
  const items = (values || []).map(v => {
    const s = String(v).trim()
    return group.value === 'number' && s !== '' && !isNaN(Number(s)) ? Number(s) : s
  })
  newNode.args[1] = { value: { '@type': 'Array', '@value': items } }
  emit('update', newNode)
}

const STRING_KINDS = ['DateTime', 'UserSelector', 'ID', 'String']

// Kinds whose values are IDs: kept as strings, as a JS number rounds them
// past 2^53. A multi-value field's array is kept as it is.
const REFERENCE_KINDS = ['Record', 'User', 'File']

function onValueChange(val) {
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [{ symbol: '', meta: {} }]

  let typedVal

  if (resolvedVariableType.value === 'Boolean' || resolvedVariableType.value === 'Bool') {
    typedVal = { '@type': 'Boolean', '@value': Boolean(val) }
  } else if (STRING_KINDS.includes(resolvedVariableType.value)) {
    typedVal = { '@type': 'String', '@value': String(val || '') }
  } else if (REFERENCE_KINDS.includes(resolvedVariableType.value)) {
    typedVal = { '@type': 'String', '@value': Array.isArray(val) ? val : String(val || '') }
  } else {
    // Detect type: boolean > number > string
    const lower = String(val).toLowerCase().trim()
    if (lower === 'true' || lower === 'false') {
      typedVal = { '@type': 'Boolean', '@value': lower === 'true' }
    } else if (
      val !== '' &&
      !isNaN(Number(val)) &&
      String(val).trim() !== '' &&
      // An integer past 2^53, such as a pasted ID, would round as a number
      !(Number.isInteger(Number(val)) && !Number.isSafeInteger(Number(val)))
    ) {
      if (Number.isInteger(Number(val))) {
        typedVal = { '@type': 'Integer', '@value': Number(val) }
      } else {
        typedVal = { '@type': 'Float', '@value': Number(val) }
      }
    } else {
      typedVal = { '@type': 'String', '@value': val }
    }
  }

  newNode.args[1] = { value: typedVal }
  emit('update', newNode)
}

/**
 * Called from parent when a reference is selected from ReferencePanel.
 * Sets the symbol + scope on the appropriate side.
 */
function applyReference(side, scope, source) {
  const newNode = cloneNode(props.node)
  if (!newNode.args) newNode.args = [null, null]

  const refNode = { symbol: source, meta: { scope } }
  if (side === 'variable') {
    variablePicked.value = true
    newNode.args[0] = refNode
    if (!newNode.args[1] && !isNullCheck.value) {
      newNode.args[1] = { value: { '@type': 'String', '@value': '' } }
    }
  } else {
    newNode.args[1] = refNode
  }

  emit('update', newNode)
}

defineExpose({ applyReference })
</script>
