<template>
  <div class="flex flex-col gap-3">
    <CFormGroup
      v-for="(row, index) in rows"
      :key="row.field"
      :label="row.label || ''"
      :input-id="`${uid}-${row.field}`"
      class="min-w-0"
    >
      <!-- A row without a label is a variable path, shown as written -->
      <template v-if="!row.label" #label>
        <span class="font-mono normal-case tracking-normal whitespace-normal break-words">
          {{ row.field }}
        </span>
      </template>

      <!-- Reference chip mode -->
      <div v-if="row.ref" class="flex items-center gap-1">
        <IconField class="flex-1">
          <InputIcon class="pi pi-link" />
          <InputText
            :id="`${uid}-${row.field}`"
            :model-value="row.ref.source"
            :disabled="disabled"
            class="w-full"
            @update:model-value="onRefSourceUpdate(index, $event)"
            @focus="toggleRowReference(row)"
            @click="toggleRowReference(row)"
          />
        </IconField>
        <Button
          icon="pi pi-times"
          text
          rounded
          size="small"
          severity="secondary"
          :disabled="disabled"
          @click="clearRowRef(index)"
        />
      </div>

      <!-- Literal value mode -->
      <div v-else class="flex items-center gap-1">
        <Select
          v-if="row.options"
          :input-id="`${uid}-${row.field}`"
          :model-value="row.value"
          :options="row.options"
          option-label="label"
          option-value="value"
          :placeholder="row.placeholder"
          :disabled="disabled"
          :filter="row.options.length > 8"
          show-clear
          class="w-full"
          @update:model-value="onValueUpdate(row, $event)"
        />
        <InputText
          v-else
          :id="`${uid}-${row.field}`"
          :model-value="row.value"
          :placeholder="row.placeholder"
          :disabled="disabled"
          class="w-full"
          @update:model-value="onValueUpdate(row, $event)"
        />
        <Button
          icon="pi pi-link"
          text
          rounded
          size="small"
          :severity="isRowReferenceActive(row.field) ? 'primary' : 'secondary'"
          :title="t('builder.form.referenceToggle')"
          :disabled="disabled"
          @click.stop="toggleRowReference(row)"
        />
      </div>
    </CFormGroup>
  </div>
</template>

<script setup>
import { inject, ref, useId, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import InputText from 'primevue/inputtext'
import Select from 'primevue/select'
import Button from 'primevue/button'
import IconField from 'primevue/iconfield'
import InputIcon from 'primevue/inputicon'
import CFormGroup from './CFormGroup.vue'

defineOptions({ inheritAttrs: false })

const { t } = useI18n()
const uid = useId()

const props = defineProps({
  modelValue: {
    type: Object,
    default: () => ({}),
  },
  // One row per entry: { field, label?, placeholder?, options? [{ value, label }] }.
  fields: {
    type: Array,
    default: () => [],
  },
  disabled: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue', 'toggleRowReference'])

// Injected from Builder.vue — tracks which argument/row has the reference panel open.
const activeReferenceArgument = inject('activeReferenceArgument', ref(null))
function isRowReferenceActive(field) {
  if (!activeReferenceArgument.value || !field) return false
  return activeReferenceArgument.value.target === field
}

const rows = ref([])

// Build one row per declared field, hydrating each from any existing value.
function buildRows() {
  rows.value = props.fields.map(f => {
    const data = props.modelValue?.[f.field]
    const base = {
      field: f.field,
      label: f.label || '',
      placeholder: f.placeholder || '',
      options: f.options || null,
    }
    if (data && typeof data === 'object' && data.scope) {
      return { ...base, value: '', ref: { scope: data.scope, source: data.source } }
    }
    const value = data && typeof data === 'object' ? data.value : data
    return { ...base, value: value ?? '', ref: null }
  })
}

// { [field]: { value } | { value: '', scope, source } }
function rowsToModelValue() {
  const out = {}
  for (const row of rows.value) {
    if (row.ref) {
      out[row.field] = { value: '', scope: row.ref.scope, source: row.ref.source }
    } else if (row.value !== '' && row.value != null) {
      out[row.field] = { value: row.value }
    }
  }
  return out
}

function emitValue() {
  emit('update:modelValue', rowsToModelValue())
}

function onValueUpdate(row, val) {
  row.value = val == null ? '' : val
  emitValue()
}

function onRefSourceUpdate(index, source) {
  rows.value[index].ref = { ...rows.value[index].ref, source }
  emitValue()
}

function clearRowRef(index) {
  rows.value[index].ref = null
  rows.value[index].value = ''
  emitValue()
}

function toggleRowReference(row) {
  emit('toggleRowReference', { target: row.field, types: [] })
}

watch(() => props.fields, buildRows, { immediate: true, deep: true })

// Re-hydrate when the value changes externally (e.g. a reference is applied).
watch(
  () => props.modelValue,
  val => {
    if (JSON.stringify(val) !== JSON.stringify(rowsToModelValue())) buildRows()
  },
)
</script>
