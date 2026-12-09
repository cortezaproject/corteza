<template>
  <div class="flex items-center gap-2 w-full">
    <!-- Multi-value: MultiSelect mode (selectType === 'multiple') -->
    <MultiSelect
      v-if="isMultipleType"
      :model-value="multiValue"
      :options="recordOptions"
      :option-label="getOptionLabel"
      option-value="recordID"
      :placeholder="$t('field.kind.record.suggestionPlaceholder')"
      :disabled="disabled"
      :loading="loading"
      filter
      class="flex-1 min-w-0"
      @filter="onFilter"
      @update:model-value="onMultiSelectChange"
    >
      <template #option="{ option }">
        {{ getOptionLabel(option) }}
      </template>
    </MultiSelect>

    <!-- Single-value or default/each multi: CInputRecord per slot -->
    <div v-else class="flex-1 min-w-0">
      <CInputRecord
        :model-value="modelValue"
        :namespace-i-d="namespaceID"
        :module-i-d="field.options.moduleID"
        :label-field="field.options.labelField"
        :record-label-field="field.options.recordLabelField || ''"
        :prefilter="field.options.prefilter || ''"
        :query-fields="field.options.queryFields || []"
        placeholder=""
        :disabled="disabled"
        @update:model-value="$emit('update:modelValue', $event)"
      />
    </div>

    <Button
      v-if="canAddRecord"
      v-tooltip.top="$t('field.kind.record.addRecord')"
      :aria-label="$t('field.kind.record.addRecord')"
      icon="pi pi-plus"
      severity="secondary"
      outlined
      :disabled="disabled"
      data-test-id="record-editor-add"
      @click="$emit('add-record')"
    />
  </div>
</template>

<script setup>
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CInputRecord from '../../input/CInputRecord.vue'
import { useRecordPicker } from '../../input/useRecordPicker'

const { t: $t } = useI18n()

const props = defineProps({
  field: {
    type: Object,
    required: true,
  },
  modelValue: {
    type: [String, Array],
    default: '',
  },
  disabled: {
    type: Boolean,
    default: false,
  },
  namespace: {
    type: Object,
    default: () => ({}),
  },
  // Offers a button that asks the host to create a new related record.
  canAddRecord: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:modelValue', 'add-record'])

const $ComposeAPI = inject('$ComposeAPI')
const $namespace = inject('$namespace', null)

const namespaceID = computed(
  () => props.namespace?.namespaceID || $namespace?.value?.namespaceID || '',
)

const {
  query: pickerQuery,
  optionLabel: getOptionLabel,
  resolveNestedLabels,
} = useRecordPicker(() => ({ ...props.field.options, namespaceID: namespaceID.value }))

const isMultipleType = computed(
  () => props.field.isMulti && props.field.options?.selectType === 'multiple',
)

// --- MultiSelect mode state ---
const recordOptions = ref([])
const loading = ref(false)
let cancelCurrentRequest = null
let searchTimeout = null

const multiValue = computed(() => {
  if (Array.isArray(props.modelValue)) return props.modelValue.filter(Boolean)
  return props.modelValue ? [props.modelValue] : []
})

async function fetchRecords(searchQuery = '') {
  const moduleID = props.field.options?.moduleID
  if (!namespaceID.value || !moduleID || !$ComposeAPI) return

  if (cancelCurrentRequest) {
    cancelCurrentRequest()
    cancelCurrentRequest = null
  }

  loading.value = true
  try {
    const params = {
      namespaceID: namespaceID.value,
      moduleID,
      limit: 50,
    }
    const query = pickerQuery(searchQuery)
    if (query) params.query = query

    const { response, cancel } = $ComposeAPI.recordListCancellable(params)
    cancelCurrentRequest = cancel
    const result = await response()
    recordOptions.value = result.set || []
    resolveNestedLabels(recordOptions.value)
  } catch (e) {
    if (e?.message !== 'canceled') recordOptions.value = []
  } finally {
    loading.value = false
    cancelCurrentRequest = null
  }
}

function onFilter(event) {
  const q = event.value || ''
  if (searchTimeout) clearTimeout(searchTimeout)
  searchTimeout = setTimeout(() => fetchRecords(q), 300)
}

function onMultiSelectChange(values) {
  if (props.field.options?.isUniqueMultiValue) {
    values = [...new Set(values)]
  }
  emit('update:modelValue', values)
}

// Resolve existing record IDs so MultiSelect displays labels
async function resolveExisting() {
  const ids = multiValue.value
  if (!ids.length || !$ComposeAPI) return
  const moduleID = props.field.options?.moduleID
  if (!namespaceID.value || !moduleID) return

  for (const id of ids) {
    if (id && !recordOptions.value.find(r => r.recordID === id)) {
      try {
        const record = await $ComposeAPI.recordRead({
          namespaceID: namespaceID.value,
          moduleID,
          recordID: id,
        })
        // re-check after await: concurrent resolves may have added it meanwhile
        if (record && !recordOptions.value.find(r => r.recordID === id)) {
          recordOptions.value = [...recordOptions.value, record]
        }
      } catch {
        // ignore
      }
    }
  }

  resolveNestedLabels(recordOptions.value)
}

onMounted(async () => {
  if (isMultipleType.value) {
    await fetchRecords()
    await resolveExisting()
  }
})

// Resolve selected IDs whenever the value changes (workflow-prefilled
// values, external mutations) — not just at mount
watch(multiValue, () => {
  if (isMultipleType.value) resolveExisting()
})

onBeforeUnmount(() => {
  if (cancelCurrentRequest) cancelCurrentRequest()
  if (searchTimeout) clearTimeout(searchTimeout)
})
</script>
