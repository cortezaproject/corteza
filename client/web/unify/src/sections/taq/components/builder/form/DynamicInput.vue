<template>
  <CFormGroup :label="label" :required="required">
    <!-- Reference chip mode (only for non-aggregate inputs) -->
    <CReferenceChip
      v-if="isReference && !isAggregate"
      :label="referenceLabel"
      :readonly="referenceReadonly"
      @click="$emit('toggleReference', argument)"
      @clear="$emit('clearReference', argument)"
      @update:label="$emit('updateReferenceSource', argument, $event)"
    />

    <!-- Normal input mode -->
    <div v-else class="w-full">
      <div
        :class="{ 'flex gap-1 items-center': showReferenceToggle && !isAggregate }"
        @focusin="onInputFocusOrClick"
        @click="onInputFocusOrClick"
      >
        <component
          :is="inputComponent"
          class="w-full"
          :model-value="displayValue"
          @update:model-value="onValueUpdate"
          @toggle-row-reference="onRowReferenceToggle"
          :placeholder="effectivePlaceholder"
          :disabled="disabled"
          :options="options"
          :complete-on-focus="hasOptions"
          v-bind="{ ...selectProps, ...$attrs }"
        />
        <Button
          v-if="showReferenceToggle && !isAggregate"
          icon="pi pi-link"
          text
          rounded
          size="small"
          :severity="isReferenceActive ? 'primary' : 'secondary'"
          :title="$t('builder.form.referenceToggle')"
          :aria-label="$t('builder.form.referenceToggle')"
          @click.stop="onInputClick()"
        />
      </div>
    </div>
  </CFormGroup>
</template>

<script setup>
import { resolveInputComponent } from './inputs/registry'
import CReferenceChip from './CReferenceChip.vue'
import { computed, inject, ref } from 'vue'

const props = defineProps({
  modelValue: {
    type: [String, Number, Object, Array],
    default: null,
  },
  type: {
    type: String,
    default: 'Text',
  },
  label: {
    type: String,
    default: '',
  },
  placeholder: {
    type: String,
    default: '',
  },
  disabledPlaceholder: {
    type: String,
    default: '',
  },
  required: {
    type: Boolean,
    default: false,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  argument: {
    type: String,
    default: '',
  },
  isReference: {
    type: Boolean,
    default: false,
  },
  referenceLabel: {
    type: String,
    default: '',
  },
  // The reference is picked from the panel only; its path cannot be typed
  referenceReadonly: {
    type: Boolean,
    default: false,
  },
  // Narrows the results the reference panel offers; empty offers what the parameter accepts
  referenceTypes: {
    type: Array,
    default: () => [],
  },
  showReferenceToggle: {
    type: Boolean,
    default: false,
  },
  options: {
    type: Array,
    default: () => [],
  },
  aggregate: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'update:modelValue',
  'toggleReference',
  'clearReference',
  'updateReferenceSource',
])

// Aggregate scalar params (Any/String/Number/Array) collect a list of values.
// Render the array editor so each element becomes a separate scalar row; the
// server wraps those rows into an Array. FieldValueMap / WorkflowInputMap keep
// their dedicated components.
const AGGREGATE_MAP_TYPES = [
  'FieldValueMap',
  'WorkflowInputMap',
  'TemplateVariables',
  'RenderOptions',
  'SheetRow',
  'SheetGrid',
]
const inputComponent = computed(() => {
  if (props.aggregate && !AGGREGATE_MAP_TYPES.includes(props.type)) {
    return resolveInputComponent('Array')
  }
  return resolveInputComponent(props.type)
})

// Injected from Builder.vue — tracks which argument has the reference panel open
const activeReferenceArgument = inject('activeReferenceArgument', ref(null))
const isReferenceActive = computed(() => {
  if (!activeReferenceArgument.value) return false
  return activeReferenceArgument.value.name === props.argument
})

// Aggregate types handle their own per-row references (no whole-argument reference)
const AGGREGATE_TYPES = [
  'FieldValueMap',
  'WorkflowInputMap',
  'TemplateVariables',
  'RenderOptions',
  'Array',
]
const isAggregate = computed(() => props.aggregate || AGGREGATE_TYPES.includes(props.type))

const SELF_CONTAINED_TYPES = ['Worksheet', 'WorksheetName', 'GmailMessage']

// Options support: map stored ID ↔ option object for CInputSelect
const hasOptions = computed(
  () => props.options.length > 0 && !SELF_CONTAINED_TYPES.includes(props.type),
)

// A list of options longer than this gets a search box.
const SEARCH_FROM = 8
const selectProps = computed(() =>
  ['Select', 'Dropdown'].includes(props.type) && hasOptions.value
    ? { hideSearch: props.options.length < SEARCH_FROM }
    : {},
)

const displayValue = computed(() => {
  if (hasOptions.value && props.modelValue) {
    return props.options.find(o => o.value === props.modelValue) || props.modelValue
  }
  return props.modelValue
})

function onValueUpdate(val) {
  if (hasOptions.value && val && typeof val === 'object' && val.value !== undefined) {
    emit('update:modelValue', val.value)
  } else {
    emit('update:modelValue', val)
  }
}

const effectivePlaceholder = computed(() => {
  if (props.disabled && props.disabledPlaceholder) {
    return props.disabledPlaceholder
  }

  return props.placeholder
})

// The argument whose reference panel to open, with its narrowed types when it has any
function referencePayload() {
  return props.referenceTypes.length
    ? { argument: props.argument, types: props.referenceTypes }
    : props.argument
}

function onInputClick() {
  emit('toggleReference', referencePayload())
}

// Bound on the wrapper, so a picker whose Select keeps its own listeners opens
// the reference panel the way a text box does.
function onInputFocusOrClick() {
  if (props.showReferenceToggle && !isAggregate.value) {
    emit('toggleReference', referencePayload())
  }
}

// Per-row reference toggle from aggregate inputs. Payload is either a field
// name (FieldValueMap) or { target, types } (WorkflowInputMap, typed rows).
function onRowReferenceToggle(payload) {
  const target = typeof payload === 'string' ? payload : payload.target
  const types = typeof payload === 'object' ? payload.types : undefined
  emit('toggleReference', { argument: props.argument, target, types })
}
</script>
