<template>
  <div class="flex flex-col gap-3">
    <CFormSection :title="$t('block.recordList.record.generalLabel')">
      <CFormSection :columns="2">
        <CFormGroup :label="$t('block.general.module')">
          <InputText :model-value="moduleName" disabled class="w-full" />
        </CFormGroup>

        <CFormGroup
          :label="$t('block.record.referenceRecordField')"
          :description="$t('block.record.referenceRecordFieldDescription')"
        >
          <CInputModuleField
            v-model="referenceField"
            :module="selectedModule"
            :kinds="['Record']"
            exclude-multi
            value-key="fieldID"
            :placeholder="$t('block.record.referenceRecordFieldPlaceholder')"
            :disabled="!selectedModule"
          />
        </CFormGroup>

        <CFormGroup :label="$t('block.record.fieldsLayoutMode.label')">
          <CInputSelect
            v-model="layoutMode"
            :options="fieldLayoutOptions"
            option-label="text"
            option-value="value"
            class="w-full"
          />
        </CFormGroup>

        <CInputToggleCard
          v-if="layoutMode !== 'noWrap'"
          v-model="horizontalLayout"
          :label="$t('block.record.horizontalFormLayout')"
          :description="$t('block.record.horizontalFormLayoutDescription')"
        />
      </CFormSection>
    </CFormSection>

    <template v-if="fieldPickerModule">
      <CFormSection :title="$t('block.general.fields')">
        <CFieldPicker
          :all-fields="allModuleFields"
          :model-value="selectedFieldNames"
          :available-label="$t('field.selector.available')"
          :selected-label="$t('field.selector.selected')"
          :select-all-label="$t('field.selector.selectAll')"
          :unselect-all-label="$t('field.selector.unselectAll')"
          :search-placeholder="$t('field.selector.search')"
          :no-items-label="$t('field.no-items-found')"
          @update:model-value="onFieldPickerUpdate"
        />
      </CFormSection>

      <CFormSection>
        <CInputToggleCard
          v-model="inlineEditEnabled"
          :label="$t('block.record.inlineEdit.enabled')"
          :description="$t('block.record.inlineEdit.description')"
        />

        <CInputToggleCard
          v-model="inlineCopyEnabled"
          :label="$t('block.record.inlineCopy.enabled')"
          :description="$t('block.record.inlineCopy.description')"
        />
      </CFormSection>

      <CFormSection :title="$t('block.record.recordDisplay.label')">
        <CFormSection :columns="2">
          <div class="flex flex-col gap-3">
            <CFormGroup :label="$t('block.record.recordSelectorDisplayOptions')">
              <CInputSelect
                v-model="recordSelectorDisplayOption"
                :options="displayOptions"
                option-label="text"
                option-value="value"
                class="w-full"
              />
            </CFormGroup>

            <CInputToggleCard
              v-model="openRecordInEditMode"
              :label="$t('block.record.openRecordInEditMode')"
              :description="$t('block.record.openRecordInEditModeDescription')"
            />
          </div>

          <CInputToggleCard
            v-model="recordSelectorShowAddRecordButton"
            :label="$t('block.record.recordSelectorCanAddRecord')"
            :description="$t('block.record.recordSelectorCanAddRecordDescription')"
            class="self-start"
          />

          <CFormGroup :label="$t('block.record.recordSelectorAddRecordDisplayOption')">
            <CInputSelect
              v-model="recordSelectorAddRecordDisplayOption"
              :options="displayOptions"
              option-label="text"
              option-value="value"
              class="w-full"
              :disabled="!recordSelectorShowAddRecordButton"
            />
          </CFormGroup>
        </CFormSection>
      </CFormSection>

      <CFormSection>
        <template #title>
          <div class="flex items-center gap-2">
            <span>{{ $t('block.record.fieldConditions.label') }}</span>
            <i
              class="pi pi-exclamation-triangle text-orange-500 text-sm"
              v-tooltip="$t('block.record.fieldConditions.tooltip.performance')"
            />
          </div>
        </template>

        <div class="flex flex-col gap-3">
          <CInputToggleCard
            v-model="clearConditionalFieldsOnHide"
            :label="$t('block.record.fieldConditions.clearAllOnHide')"
            :description="$t('block.record.fieldConditions.clearAllOnHideDescription')"
          />

          <CFormGroup
            :label="$t('block.record.fieldConditions.conditions')"
            :description="$t('block.record.fieldConditions.description')"
          >
            <template #actions>
              <Button
                :label="$t('general.label.add')"
                icon="pi pi-plus"
                severity="secondary"
                size="small"
                @click="addCondition"
              />
            </template>

            <CFormList
              :model-value="fieldConditions"
              :columns="conditionColumns"
              :empty-message="$t('block.record.fieldConditions.empty')"
              @change="onConditionsChange"
            >
              <template #row="{ item: condition, index }">
                <CInputModuleField
                  :model-value="condition.field"
                  :module="conditionPickerModule"
                  :filter="conditionFieldFilter(index)"
                  include-system
                  value-key="fieldID"
                  :placeholder="$t('block.record.fieldConditions.selectPlaceholder')"
                  size="small"
                  @update:model-value="updateCondition(index, 'field', $event)"
                />

                <CInputExpression
                  :model-value="condition.condition"
                  dialect="expr"
                  :scope="exprScope"
                  :min-lines="1"
                  size="small"
                  :placeholder="$t('block.record.fieldConditions.placeholder')"
                  @update:model-value="updateCondition(index, 'condition', $event)"
                />

                <div
                  class="flex justify-center"
                  v-tooltip.top="$t('block.record.fieldConditions.clearOnHideTooltip')"
                >
                  <CCheckbox
                    :model-value="condition.clearOnHide || false"
                    :aria-label="$t('block.record.fieldConditions.clearOnHide')"
                    @update:model-value="updateCondition(index, 'clearOnHide', $event)"
                  />
                </div>
              </template>
            </CFormList>
          </CFormGroup>
        </div>
      </CFormSection>
    </template>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useModuleStore } from '@planetcrust/human-vue'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'

const { CInputExpression, CInputSelect } = components

const { t } = useI18n()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const block = inject('blockDraft')

const { exprScope } = useExpressionScope({ page: computed(() => props.page) })
const $ComposeAPI = inject('$ComposeAPI')

function patchOptions(patch) {
  if (!block.value.options) block.value.options = {}
  Object.assign(block.value.options, patch)
}

const moduleStore = useModuleStore()

// The page's module (base module for this record block)
const selectedModule = computed(() => {
  const moduleID = props.page?.moduleID
  if (!moduleID) return null
  return moduleStore.getByID(moduleID) || null
})

// Reference module (resolved from the reference field's target module)
const referenceModule = ref(null)

// Local ref so fieldPickerModule reacts immediately on selection, without waiting
// for the parent to process the update:block emit and push props back down.
const localReferenceFieldID = ref(block.value.options?.referenceField || null)

// The module used for the field picker: reference module (if set) or the page's module
const fieldPickerModule = computed(() => {
  if (localReferenceFieldID.value && referenceModule.value) {
    return referenceModule.value
  }
  return selectedModule.value
})

const moduleName = computed(() => selectedModule.value?.name || t('block.record.noModule'))

const fieldLayoutOptions = [
  { value: 'default', text: t('block.record.fieldsLayoutMode.default') },
  { value: 'noWrap', text: t('block.record.fieldsLayoutMode.noWrap') },
  { value: 'wrap', text: t('block.record.fieldsLayoutMode.wrap') },
]

function updateOptions(key, value) {
  patchOptions({ [key]: value })
}

const inlineEditEnabled = computed({
  get: () => !!block.value.options?.inlineRecordEditEnabled,
  set: v => updateOptions('inlineRecordEditEnabled', v),
})

const inlineCopyEnabled = computed({
  get: () => !!block.value.options?.inlineRecordCopyEnabled,
  set: v => updateOptions('inlineRecordCopyEnabled', v),
})

const horizontalLayout = computed({
  get: () => !!block.value.options?.horizontalFieldLayoutEnabled,
  set: v => updateOptions('horizontalFieldLayoutEnabled', v),
})

const layoutMode = computed({
  get: () => block.value.options?.recordFieldLayoutOption || 'default',
  set: v => {
    updateOptions('recordFieldLayoutOption', v)
    if (v === 'noWrap') {
      updateOptions('horizontalFieldLayoutEnabled', false)
    }
  },
})

// --- Reference field ---

// All single-value Record-kind fields on the page's module (for reference field selector)
// The picker hands back a fieldID; the reference module hangs off that field.
function fieldByID(fieldID) {
  return (selectedModule.value?.fields || []).find(f => f.fieldID === fieldID)
}

const referenceField = computed({
  get: () => localReferenceFieldID.value,
  set: v => updateReferenceModule(v),
})

function resolveReferenceModule(moduleID) {
  if (!moduleID || moduleID === '0') return
  // Use synchronous cache lookup first to avoid an async tick before fieldPickerModule updates
  const cached = moduleStore.getByID(moduleID)
  if (cached) {
    referenceModule.value = cached
    return
  }
  moduleStore
    .findByID({ namespaceID: props.namespace.namespaceID, moduleID })
    .then(mod => {
      referenceModule.value = mod
    })
    .catch(e => {
      console.warn('Failed to resolve reference module', moduleID, e)
    })
}

// When selecting a reference field, resolve the target module and persist to block options
function updateReferenceModule(fieldID) {
  if (!fieldID) {
    localReferenceFieldID.value = null
    referenceModule.value = null
    patchOptions({ referenceField: null, referenceModuleID: null, fields: [] })
    return
  }

  localReferenceFieldID.value = fieldID

  const moduleID = fieldByID(fieldID)?.options?.moduleID

  if (moduleID && moduleID !== '0') {
    const cached = moduleStore.getByID(moduleID)
    if (cached) {
      referenceModule.value = cached
      patchOptions({ referenceField: fieldID, referenceModuleID: moduleID, fields: [] })
    } else {
      patchOptions({ referenceField: fieldID, fields: [] })
      moduleStore
        .findByID({ namespaceID: props.namespace.namespaceID, moduleID })
        .then(mod => {
          referenceModule.value = mod
          patchOptions({ referenceField: fieldID, referenceModuleID: mod.moduleID, fields: [] })
        })
        .catch(e => {
          console.warn('Failed to resolve reference module', moduleID, e)
        })
    }
  } else {
    patchOptions({ referenceField: fieldID, fields: [] })
  }
}

// On mount (and when selectedModule becomes available), restore reference module from saved options
watch(
  [() => block.value.options?.referenceField, selectedModule],
  ([fieldID]) => {
    localReferenceFieldID.value = fieldID || null
    if (!fieldID || !selectedModule.value) {
      if (!fieldID) referenceModule.value = null
      return
    }
    resolveReferenceModule(fieldByID(fieldID)?.options?.moduleID)
  },
  { immediate: true },
)

// --- Field picker ---

const selectedFieldNames = ref([])

watch(
  () => block.value.options?.fields,
  fields => {
    if (fields?.length) {
      selectedFieldNames.value = fields.map(f => f.name ?? f)
    } else {
      selectedFieldNames.value = []
    }
  },
  { immediate: true },
)

// All fields: regular + system with translated labels
const allModuleFields = computed(() => {
  if (!fieldPickerModule.value) return []
  const regular = fieldPickerModule.value.fields || []
  const system = (fieldPickerModule.value.systemFields?.() || []).map(f => ({
    ...f,
    label: t(`field.system.${f.name}`, f.label || f.name),
    isSystem: true,
  }))
  return [...regular, ...system]
})

function onFieldPickerUpdate(names) {
  selectedFieldNames.value = names
  updateOptions('fields', names)
}

// --- Field conditions ---

const fieldConditions = computed(() => {
  return block.value.options?.fieldConditions || []
})

const conditionColumns = computed(() => [
  { label: t('block.record.fieldConditions.field'), width: 'minmax(160px, 1fr)' },
  { label: t('block.record.fieldConditions.condition'), width: 'minmax(220px, 1.6fr)' },
  {
    label: t('block.record.fieldConditions.clearOnHide'),
    tooltip: t('block.record.fieldConditions.clearOnHideTooltip'),
    width: '9.5rem',
    headerClass: 'text-center',
  },
])

// A condition names a field the way the block reads it: by ID, or by name for
// a system field, which has no ID of its own.
const conditionPickerModule = computed(() => {
  const mod = fieldPickerModule.value
  if (!mod) return null
  return {
    fields: mod.fields || [],
    systemFields: () => (mod.systemFields?.() || []).map(f => ({ ...f, fieldID: f.name })),
  }
})

const conditionKey = f => (f.isSystem ? f.name : f.fieldID)

// A condition speaks for a field the block draws: the configured ones, or every
// module field when none are configured. A required field cannot be hidden, and
// a field takes one condition; a row keeps offering the field it already names.
function conditionFieldFilter(index) {
  const configured = (block.value.options?.fields || []).map(f => f.name ?? f)
  const own = fieldConditions.value[index]?.field
  return f => {
    const key = conditionKey(f)
    if (own && key === own) return true
    if (configured.length ? !configured.includes(f.name) : f.isSystem) return false
    if (f.isRequired) return false
    return !fieldConditions.value.some((c, i) => i !== index && c.field === key)
  }
}

function addCondition() {
  const conditions = [
    ...fieldConditions.value,
    { field: undefined, condition: '', clearOnHide: false },
  ]
  updateOptions('fieldConditions', conditions)
}

// CFormList removes a row by splicing the array it was handed; copying it back
// through the patch keeps every write to the options on the one path.
function onConditionsChange() {
  updateOptions('fieldConditions', [...(block.value.options?.fieldConditions || [])])
}

// Every part of a condition is written the same way — through the options patch,
// never onto the options object the getter handed back.
function updateCondition(index, key, value) {
  const conditions = [...fieldConditions.value]
  conditions[index] = { ...conditions[index], [key]: value }
  updateOptions('fieldConditions', conditions)
}

// --- Display options ---
const displayOptions = [
  { value: 'sameTab', text: t('block.record.openInSameTab') },
  { value: 'newTab', text: t('block.record.openInNewTab') },
  { value: 'modal', text: t('block.record.openInModal') },
]

const clearConditionalFieldsOnHide = computed({
  get: () => !!block.value.options?.clearConditionalFieldsOnHide,
  set: v => updateOptions('clearConditionalFieldsOnHide', v),
})

const recordSelectorDisplayOption = computed({
  get: () => block.value.options?.recordSelectorDisplayOption || 'sameTab',
  set: v => updateOptions('recordSelectorDisplayOption', v),
})

const openRecordInEditMode = computed({
  get: () => !!block.value.options?.openRecordInEditMode,
  set: v => updateOptions('openRecordInEditMode', v),
})

const recordSelectorAddRecordDisplayOption = computed({
  get: () => block.value.options?.recordSelectorAddRecordDisplayOption || 'sameTab',
  set: v => updateOptions('recordSelectorAddRecordDisplayOption', v),
})

const recordSelectorShowAddRecordButton = computed({
  get: () => !!block.value.options?.recordSelectorShowAddRecordButton,
  set: v => updateOptions('recordSelectorShowAddRecordButton', v),
})
</script>
