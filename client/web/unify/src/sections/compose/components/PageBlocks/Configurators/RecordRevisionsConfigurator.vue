<template>
  <div class="flex flex-col gap-4">
    <CFormSection>
      <CInputToggleCard
        v-model="preload"
        :label="$t('block.recordRevisions.configurator.preload')"
        :description="$t('block.recordRevisions.configurator.preloadDescription')"
      />

      <CFormGroup
        :label="$t('block.recordRevisions.configurator.sortDirection.label')"
        :description="$t('block.recordRevisions.configurator.sortDirection.footnote')"
      >
        <CInputSelect
          v-model="sortDirection"
          :options="sortOptions"
          option-label="label"
          option-value="value"
          class="w-full"
        />
      </CFormGroup>
    </CFormSection>

    <template v-if="selectedModule">
      <CFormSection :title="$t('block.recordRevisions.configurator.displayedFields')">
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
    </template>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { components, useModuleStore } from '@planetcrust/human-vue'

const { CInputSelect } = components

const { t } = useI18n()
const moduleStore = useModuleStore()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const block = inject('blockDraft')

const sortOptions = [
  { value: 'desc', label: t('block.recordRevisions.configurator.sortDirection.desc') },
  { value: 'asc', label: t('block.recordRevisions.configurator.sortDirection.asc') },
]

const selectedModule = computed(() => {
  const moduleID = props.page?.moduleID
  if (!moduleID || moduleID === '0') return null
  return moduleStore.getByID(moduleID) || null
})

function updateOptions(key, value) {
  if (!block.value.options) block.value.options = {}
  block.value.options[key] = value
}

const preload = computed({
  get: () => block.value.options?.preload || false,
  set: v => updateOptions('preload', v),
})

const sortDirection = computed({
  get: () => (block.value.options?.sortDirection || 'desc').toLowerCase(),
  set: v => updateOptions('sortDirection', v),
})

// --- Field picker for displayedFields ---
const selectedFieldNames = ref([])

watch(
  () => block.value.options?.displayedFields,
  fields => {
    if (fields?.length) {
      selectedFieldNames.value = fields.map(f => (typeof f === 'string' ? f : f.name))
    }
  },
  { immediate: true },
)

// Regular fields and the record's system fields, under their translated labels
const allModuleFields = computed(() => {
  if (!selectedModule.value) return []
  const regular = selectedModule.value.fields || []
  const system = (selectedModule.value.systemFields?.() || []).map(f => ({
    ...f,
    label: t(`field.system.${f.name}`, f.label || f.name),
    isSystem: true,
  }))
  return [...regular, ...system]
})

function onFieldPickerUpdate(names) {
  selectedFieldNames.value = names
  updateOptions('displayedFields', names)
}
</script>
