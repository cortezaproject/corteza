<template>
  <div class="flex flex-col gap-3">
    <CFormSection :title="$t('block.recordList.record.generalLabel')">
      <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
        <CFormGroup :label="$t('block.general.module')" required>
          <CInputModule
            v-model="moduleID"
            :namespaceID="namespace?.namespaceID"
            :placeholder="$t('block.recordList.modulePlaceholder')"
          />
        </CFormGroup>

        <CInputToggleCard
          v-if="recordListModule"
          v-model="editable"
          :label="$t('block.recordList.record.inlineEditorAllow')"
          :description="$t('block.recordList.record.inlineEditorAllowDescription')"
        />

        <CFormGroup
          v-if="recordListModule && onRecordPage"
          :label="$t('block.recordList.refField.label')"
          :description="$t('block.recordList.refField.footnote')"
          class="md:col-span-2"
        >
          <CInputModuleField
            v-model="refField"
            :module="recordListModule"
            :kinds="['Record']"
            :filter="pointsAtParentModule"
            :placeholder="$t('general.label.none')"
          />
        </CFormGroup>
      </div>
    </CFormSection>

    <template v-if="recordListModule">
      <CFormSection :title="$t('block.general.fields')">
        <div class="flex flex-col gap-3">
          <small class="text-muted-color">
            {{ $t('block.recordList.moduleFieldsFootnote') }}
          </small>
          <small class="text-muted-color">
            {{ $t('block.recordList.lookupColumn.footnote') }}
          </small>
          <CFieldPicker
            :all-fields="columnFieldOptions"
            :model-value="selectedFieldNames"
            :available-label="$t('field.selector.available')"
            :selected-label="$t('field.selector.selected')"
            :select-all-label="$t('field.selector.selectAll')"
            :unselect-all-label="$t('field.selector.unselectAll')"
            :search-placeholder="$t('field.selector.search')"
            :no-items-label="$t('field.no-items-found')"
            @update:model-value="onFieldPickerUpdate"
          />
          <CFormGroup
            :label="$t('block.recordList.record.textStyles')"
            :description="$t('block.recordList.record.configureWrappedFields')"
          >
            <CFieldPicker
              :all-fields="displayedFieldSubset"
              :model-value="wrappedFieldNames"
              :available-label="$t('field.selector.available')"
              :selected-label="$t('field.selector.selected')"
              :select-all-label="$t('field.selector.selectAll')"
              :unselect-all-label="$t('field.selector.unselectAll')"
              :search-placeholder="$t('field.selector.search')"
              :no-items-label="$t('field.no-items-found')"
              data-test-id="wrapped-fields"
              @update:model-value="onWrappedFieldPickerUpdate"
            />
          </CFormGroup>
        </div>
      </CFormSection>

      <template v-if="editable">
        <CFormSection :title="$t('block.recordList.record.inlineEditor')">
          <CFormGroup :label="$t('block.recordList.editFields')">
            <CFieldPicker
              :all-fields="editableFieldSubset"
              :model-value="selectedEditFieldNames"
              :available-label="$t('field.selector.available')"
              :selected-label="$t('field.selector.selected')"
              :select-all-label="$t('field.selector.selectAll')"
              :unselect-all-label="$t('field.selector.unselectAll')"
              :search-placeholder="$t('field.selector.search')"
              :no-items-label="$t('field.no-items-found')"
              @update:model-value="onEditFieldPickerUpdate"
            />
          </CFormGroup>
        </CFormSection>
      </template>

      <CFormSection :title="$t('block.recordList.record.prefilterLabel')" collapsible collapsed>
        <div class="flex flex-col gap-3">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <CInputToggleCard
              v-model="showSearch"
              :label="$t('block.recordList.record.prefilterHideSearch')"
              :description="$t('block.recordList.record.prefilterHideSearchDescription')"
            />
            <CInputToggleCard
              v-model="showFiltering"
              :label="$t('block.recordList.record.filterHide')"
              :description="$t('block.recordList.record.filterHideDescription')"
            />
          </div>

          <CFormGroup
            v-if="showSearch"
            :label="$t('block.recordList.record.searchableFields')"
            :description="$t('block.recordList.record.searchableFieldsFootnote')"
          >
            <CFieldPicker
              :all-fields="queryableFields"
              :model-value="selectedSearchableFieldNames"
              :available-label="$t('field.selector.available')"
              :selected-label="$t('field.selector.selected')"
              :select-all-label="$t('field.selector.selectAll')"
              :unselect-all-label="$t('field.selector.unselectAll')"
              :search-placeholder="$t('field.selector.search')"
              :no-items-label="$t('field.no-items-found')"
              @update:model-value="onSearchableFieldPickerUpdate"
            />
          </CFormGroup>

          <CFormGroup v-if="showSearch" :label="$t('block.recordList.record.searchSubmitMode')">
            <Select
              v-model="searchSubmitMode"
              :options="searchSubmitModeOptions"
              option-label="text"
              option-value="value"
            />
          </CFormGroup>

          <CFormGroup
            :label="$t('block.recordList.record.prefilterLabel')"
            :description="$t('block.recordList.record.prefilterFootnote')"
          >
            <CInputExpression
              ref="prefilterInput"
              v-model="prefilter"
              dialect="ql"
              :scope="scope"
              :query-fields="queryFields"
              :placeholder="$t('block.recordList.record.prefilterPlaceholder')"
            />
            <CExpressionHint :scope="scope" @insert="prefilterInput?.insert($event)" />
          </CFormGroup>

          <!-- Filter Presets -->
          <div class="flex flex-col gap-3">
            <CInputToggleCard
              v-model="customFilterPresets"
              :label="$t('block.recordList.record.customFilterPresets')"
              :description="$t('block.recordList.record.customFilterPresetsDescription')"
            />
            <CFormGroup :label="$t('block.recordList.record.presetsList')">
              <template #actions>
                <Button
                  :label="$t('general.label.add')"
                  icon="pi pi-plus"
                  severity="secondary"
                  size="small"
                  @click="addFilterPreset"
                />
              </template>

              <CListDetail
                v-model="filterPresetsModel"
                v-model:selected="selectedPreset"
                :empty-message="$t('block.recordList.record.presetsEmpty')"
              >
                <template #item="{ item: preset, index, selected }">
                  <span
                    class="block w-full text-sm whitespace-normal break-words"
                    :class="selected ? 'text-primary font-medium' : ''"
                  >
                    {{ preset.name || `${$t('block.recordList.record.preset')} ${index + 1}` }}
                  </span>
                </template>

                <template #detail="{ item: preset, index: i }">
                  <CFormGroup :label="$t('block.recordList.record.presetName')">
                    <InputText
                      :model-value="preset.name || ''"
                      class="w-full"
                      @update:model-value="updateFilterPreset(i, 'name', $event)"
                    />
                  </CFormGroup>
                  <CFormGroup :label="$t('block.recordList.record.presetFilter')">
                    <RecordListFilter
                      :model-value="normalizePresetFilter(preset.filter)"
                      :module="recordListModule"
                      :namespace="namespace"
                      @update:model-value="updateFilterPreset(i, 'filter', $event)"
                    />
                  </CFormGroup>
                  <CFormGroup :label="$t('block.recordList.record.presetRoles')">
                    <CInputRole
                      :model-value="preset.roles || []"
                      multiple
                      class="w-full"
                      @update:model-value="updateFilterPreset(i, 'roles', $event)"
                    />
                  </CFormGroup>
                </template>
              </CListDetail>
            </CFormGroup>
          </div>
        </div>
      </CFormSection>

      <CFormSection :title="$t('block.recordList.record.presortLabel')" collapsible collapsed>
        <div class="flex flex-col gap-3">
          <CInputToggleCard
            v-model="showSorting"
            :label="$t('block.recordList.record.presortHideSort')"
            :description="$t('block.recordList.record.presortHideSortDescription')"
          />
          <CFormGroup :label="$t('block.recordList.record.presortInputLabel')">
            <template #actions>
              <Button
                :label="$t('general.label.add')"
                icon="pi pi-plus"
                severity="secondary"
                size="small"
                @click="addPresortItem"
              />
            </template>

            <CFormList
              v-model="presortItems"
              :columns="[
                { label: $t('block.recordList.record.summaryField'), width: '1fr' },
                { label: $t('block.recordList.record.presortDirection'), width: '10rem' },
              ]"
              :min-items="1"
              fit-width
              @change="onPresortChange"
            >
              <template #row="{ item, index: i }">
                <CInputModuleField
                  :model-value="item.field"
                  :module="recordListModule"
                  include-system
                  show-name
                  :placeholder="$t('block.recordList.record.presortPlaceholder')"
                  @update:model-value="updatePresortItem(i, 'field', $event)"
                />
                <Select
                  :model-value="item.descending"
                  :options="sortDirections"
                  option-label="label"
                  option-value="value"
                  class="w-full"
                  :disabled="!item.field"
                  @update:model-value="updatePresortItem(i, 'descending', $event)"
                />
              </template>
            </CFormList>
          </CFormGroup>
        </div>
      </CFormSection>

      <CFormSection :title="$t('block.recordList.record.pagingLabel')" collapsible collapsed>
        <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
          <CInputToggleCard
            v-model="showPaging"
            :label="$t('block.recordList.record.hidePaging')"
            :description="$t('block.recordList.record.hidePagingDescription')"
          />
          <CInputToggleCard
            v-model="fullPageNavigation"
            :label="$t('block.recordList.record.fullPageNavigation')"
            :description="$t('block.recordList.record.fullPageNavigationDescription')"
            :warning="$t('block.recordList.record.fullPageNavigationHint')"
          />
          <CFormGroup>
            <template #label>
              <span v-tooltip.top="$t('block.recordList.record.perPageHint')">
                {{ $t('block.recordList.record.perPage') }}
                <i class="pi pi-info-circle text-muted-color text-xs ml-1" />
              </span>
            </template>
            <InputNumber v-model="perPage" :min="0" :max="1000" class="w-full" />
          </CFormGroup>
          <CInputToggleCard
            v-model="showRecordPerPageOption"
            :label="$t('block.recordList.record.showRecordPerPageOption')"
            :description="$t('block.recordList.record.showRecordPerPageOptionDescription')"
          />
          <CInputToggleCard
            v-model="showTotalCount"
            :label="$t('block.recordList.record.showTotalCount')"
            :description="$t('block.recordList.record.showTotalCountDescription')"
          />
        </div>
      </CFormSection>

      <CFormSection :title="$t('block.recordList.record.summaries')" collapsible collapsed>
        <div class="flex flex-col gap-3">
          <CInputToggleCard
            v-model="customSummaries"
            :label="$t('block.recordList.record.customSummaries')"
            :description="$t('block.recordList.record.customSummariesDescription')"
          />
          <CFormGroup :label="$t('block.recordList.record.summariesList')">
            <template #actions>
              <Button
                :label="$t('general.label.add')"
                icon="pi pi-plus"
                severity="secondary"
                size="small"
                @click="addSummary"
              />
            </template>

            <CListDetail
              v-model="summariesModel"
              v-model:selected="selectedSummary"
              :empty-message="$t('block.recordList.record.summariesEmpty')"
            >
              <template #item="{ item: summary, index, selected }">
                <span
                  class="block w-full text-sm whitespace-normal break-words"
                  :class="selected ? 'text-primary font-medium' : ''"
                >
                  {{ summary.label || `${$t('block.recordList.record.summary')} ${index + 1}` }}
                </span>
              </template>

              <template #detail="{ item: summary, index: i }">
                <InputText
                  :model-value="summary.label || ''"
                  :placeholder="$t('block.recordList.record.summaryLabel')"
                  class="w-full"
                  @update:model-value="updateSummary(i, 'label', $event)"
                />
                <div class="grid grid-cols-2 gap-2">
                  <Select
                    :model-value="summary.field || ''"
                    :options="moduleFieldOptions"
                    option-label="text"
                    option-value="value"
                    :placeholder="$t('block.recordList.record.summaryField')"
                    class="w-full"
                    @update:model-value="updateSummary(i, 'field', $event)"
                  />
                  <Select
                    :model-value="summary.metric || ''"
                    :options="summaryMetrics"
                    option-label="label"
                    option-value="value"
                    :placeholder="$t('block.recordList.record.summaryMetric')"
                    class="w-full"
                    @update:model-value="updateSummary(i, 'metric', $event)"
                  />
                </div>
                <CFormGroup :label="$t('block.recordList.record.summaryRoles')">
                  <CInputRole
                    :model-value="summary.roles || []"
                    multiple
                    class="w-full"
                    @update:model-value="updateSummary(i, 'roles', $event)"
                  />
                </CFormGroup>
              </template>
            </CListDetail>
          </CFormGroup>
        </div>
      </CFormSection>

      <CFormSection :title="$t('block.recordList.record.recordsLabel')" collapsible collapsed>
        <div class="flex flex-col gap-3">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-3">
            <CFormGroup :label="$t('block.recordList.record.recordDisplayOptions')">
              <Select
                v-model="recordDisplayOption"
                :options="recordDisplayOptions"
                option-label="text"
                option-value="value"
                class="w-full"
              />
            </CFormGroup>
            <CFormGroup :label="$t('block.recordList.record.recordSelectorDisplayOptions')">
              <Select
                v-model="recordSelectorDisplayOption"
                :options="recordDisplayOptions"
                option-label="text"
                option-value="value"
                class="w-full"
              />
            </CFormGroup>
            <CInputToggleCard
              v-model="showAddButton"
              :label="$t('block.recordList.record.hideAddButton')"
              :description="$t('block.recordList.record.hideAddButtonDescription')"
            />
            <CFormGroup :label="$t('block.recordList.record.addRecordDisplayOption')">
              <Select
                v-model="addRecordDisplayOption"
                :options="recordCreateOptions"
                option-label="text"
                option-value="value"
                class="w-full"
                :disabled="!showAddButton"
              />
            </CFormGroup>
            <CInputToggleCard
              v-model="openRecordInEditMode"
              :label="$t('block.recordList.record.openRecordInEditMode')"
              :description="$t('block.recordList.record.openRecordInEditModeDescription')"
            />
            <CInputToggleCard
              v-model="selectable"
              :label="$t('block.recordList.selectable')"
              :description="$t('block.recordList.selectableDescription')"
            />
            <CInputToggleCard
              v-model="showImport"
              :label="$t('block.recordList.record.hideImportButton')"
              :description="$t('block.recordList.record.hideImportButtonDescription')"
            />
            <CInputToggleCard
              v-model="allowExport"
              :label="$t('block.recordList.export.allow')"
              :description="$t('block.recordList.export.allowDescription')"
            />
            <CInputToggleCard
              v-model="showConfigureFieldsButton"
              :label="$t('block.recordList.hideConfigureFieldsButton')"
              :description="$t('block.recordList.hideConfigureFieldsButtonDescription')"
            />
            <CInputToggleCard
              v-model="inlineRecordEditEnabled"
              :label="$t('block.recordList.record.inlineRecordEditEnabled')"
              :description="$t('block.recordList.record.inlineRecordEditEnabledDescription')"
            />
            <CInputToggleCard
              v-if="inlineRecordEditEnabled"
              v-model="inlineRecordEditAllowAddField"
              :label="$t('block.recordList.record.inlineRecordEditAllowAddField')"
              :description="$t('block.recordList.record.inlineRecordEditAllowAddFieldDescription')"
            />
            <CInputToggleCard
              v-model="inlineRecordCopyEnabled"
              :label="$t('block.recordList.record.inlineRecordCopyEnabled')"
              :description="$t('block.recordList.record.inlineRecordCopyEnabledDescription')"
            />
            <CInputToggleCard
              v-model="bulkRecordEditEnabled"
              :label="$t('block.recordList.record.bulkRecordEditEnabled')"
              :description="$t('block.recordList.record.bulkRecordEditEnabledDescription')"
            />
            <CInputToggleCard
              v-model="inlineValueFiltering"
              :label="$t('block.recordList.record.inlineValueFiltering')"
              :description="$t('block.recordList.record.inlineValueFilteringDescription')"
            />
            <CInputToggleCard
              v-model="enableRecordPageNavigation"
              :label="$t('block.recordList.record.enableRecordPageNavigation')"
              :description="$t('block.recordList.record.enableRecordPageNavigationDescription')"
              :warning="$t('block.recordList.record.enableRecordPageNavigationHint')"
            />
            <CInputToggleCard
              v-model="showDeletedRecordsOption"
              :label="$t('block.recordList.record.showDeletedRecordsOption')"
              :description="$t('block.recordList.record.showDeletedRecordsOptionDescription')"
            />
          </div>

          <CFormGroup
            v-if="inlineRecordEditEnabled"
            :label="$t('block.recordList.record.inlineEditFields')"
          >
            <CFieldPicker
              :all-fields="editableFieldSubset"
              :model-value="selectedInlineEditFieldNames"
              :available-label="$t('field.selector.available')"
              :selected-label="$t('field.selector.selected')"
              :select-all-label="$t('field.selector.selectAll')"
              :unselect-all-label="$t('field.selector.unselectAll')"
              :search-placeholder="$t('field.selector.search')"
              :no-items-label="$t('field.no-items-found')"
              @update:model-value="onInlineEditFieldPickerUpdate"
            />
          </CFormGroup>

          <CFormGroup :label="$t('block.recordList.record.rowActionButtons')">
            <div class="flex flex-col gap-2">
              <div class="flex items-center gap-2">
                <Checkbox v-model="hideRecordViewButton" binary input-id="hideRecordViewButton" />
                <label for="hideRecordViewButton" class="text-sm">
                  {{ $t('block.recordList.hideRecordViewButton') }}
                </label>
              </div>
              <div class="flex items-center gap-2">
                <Checkbox v-model="hideRecordEditButton" binary input-id="hideRecordEditButton" />
                <label for="hideRecordEditButton" class="text-sm">
                  {{ $t('block.recordList.hideRecordEditButton') }}
                </label>
              </div>
              <div class="flex items-center gap-2">
                <Checkbox v-model="hideRecordCloneButton" binary input-id="hideRecordCloneButton" />
                <label for="hideRecordCloneButton" class="text-sm">
                  {{ $t('block.recordList.hideRecordCloneButton') }}
                </label>
              </div>
              <div class="flex items-center gap-2">
                <Checkbox
                  v-model="hideRecordReminderButton"
                  binary
                  input-id="hideRecordReminderButton"
                />
                <label for="hideRecordReminderButton" class="text-sm">
                  {{ $t('block.recordList.hideRecordReminderButton') }}
                </label>
              </div>
              <div class="flex items-center gap-2">
                <Checkbox
                  v-model="hideRecordPermissionsButton"
                  binary
                  input-id="hideRecordPermissionsButton"
                />
                <label for="hideRecordPermissionsButton" class="text-sm">
                  {{ $t('block.recordList.hideRecordPermissionsButton') }}
                </label>
              </div>
              <div class="flex items-center gap-2">
                <Checkbox
                  v-model="hideRecordDeleteButton"
                  binary
                  input-id="hideRecordDeleteButton"
                />
                <label for="hideRecordDeleteButton" class="text-sm">
                  {{ $t('block.recordList.hideRecordDeleteButton') }}
                </label>
              </div>
            </div>
          </CFormGroup>
        </div>
      </CFormSection>
    </template>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useModuleStore } from '@planetcrust/human-vue'
import RecordListFilter from '@/sections/compose/components/Common/RecordListFilter.vue'
import { useExpressionScope } from '@/sections/compose/composables/useExpressionScope'
import { parseSortExpression } from '@/sections/compose/lib/record-sort'
import { pathPickerFields } from '@/sections/compose/lib/record-paths'

const { t } = useI18n()

const props = defineProps({
  namespace: { type: Object, default: () => ({}) },
  page: { type: Object, default: () => ({}) },
})

const block = inject('blockDraft')

const moduleStore = useModuleStore()
const recordListModule = computed(() => {
  if (!moduleID.value) return null
  return moduleStore.getByID(moduleID.value) || null
})

// The parent module — the module of the current record page (if any)
const parentModule = computed(() => {
  const pageModuleID = props.page?.moduleID
  if (!pageModuleID || pageModuleID === '0') return null
  return moduleStore.getByID(pageModuleID) || null
})

const onRecordPage = computed(() => !!parentModule.value)

// `${record...}` reads the page record, so it resolves against the page's
// module; the bare identifiers in the QL are fields of the module being listed.
const prefilterInput = ref(null)
const { scope, queryFields } = useExpressionScope({
  page: computed(() => props.page),
  queryModule: recordListModule,
})

const recordDisplayOptions = [
  { value: 'sameTab', text: t('block.recordList.record.openInSameTab') },
  { value: 'newTab', text: t('block.recordList.record.openInNewTab') },
  { value: 'modal', text: t('block.recordList.record.openInModal') },
  { value: 'doNothing', text: t('block.recordList.record.doNothing') },
]

const recordCreateOptions = [
  { value: 'sameTab', text: t('block.recordList.record.createInSameTab') },
  { value: 'newTab', text: t('block.recordList.record.createInNewTab') },
  { value: 'modal', text: t('block.recordList.record.createInModal') },
]

// Helper to update block options
function updateOptions(key, value) {
  if (!block.value.options) block.value.options = {}
  block.value.options[key] = value
}

// --- Computed options bindings ---

const moduleID = computed({
  get: () => block.value.options?.moduleID,
  set: v => updateOptions('moduleID', v),
})

const editable = computed({
  get: () => !!block.value.options?.editable,
  set: v => updateOptions('editable', v),
})

// The module fields the list shows: the selected display fields or all of them
const displayedFieldSubset = computed(() => {
  if (!recordListModule.value) return []
  const selected = block.value.options?.fields || []
  if (selected.length) {
    return allModuleFields.value.filter(f => selected.some(s => (s.name ?? s) === f.name))
  }
  return allModuleFields.value
})

// Field subset available for inline editing
const editableFieldSubset = displayedFieldSubset

// Wrapped columns, stored as field names or (Corteza) field IDs, shown as names
const wrappedFieldNames = computed(() =>
  (block.value.options?.textStyles?.wrappedFields || []).map(
    ref => allModuleFields.value.find(f => f.fieldID && f.fieldID === ref)?.name ?? ref,
  ),
)

function onWrappedFieldPickerUpdate(names) {
  updateOptions('textStyles', { ...(block.value.options?.textStyles || {}), wrappedFields: names })
}

const prefilter = computed({
  get: () => block.value.options?.prefilter || '',
  set: v => updateOptions('prefilter', v),
})

const perPage = computed({
  get: () => block.value.options?.perPage ?? 20,
  set: v => updateOptions('perPage', v),
})

const recordDisplayOption = computed({
  get: () => block.value.options?.recordDisplayOption || 'sameTab',
  set: v => updateOptions('recordDisplayOption', v),
})

// Inverted toggles (show = !hide)
const showSearch = computed({
  get: () => !block.value.options?.hideSearch,
  set: v => updateOptions('hideSearch', !v),
})

const searchSubmitMode = computed({
  get: () => block.value.options?.searchSubmitMode || 'submit',
  set: v => updateOptions('searchSubmitMode', v),
})

const searchSubmitModeOptions = computed(() => [
  { value: 'typing', text: t('block.recordList.record.searchOnType') },
  { value: 'submit', text: t('block.recordList.record.searchOnSubmit') },
])

const showFiltering = computed({
  get: () => !block.value.options?.hideFiltering,
  set: v => updateOptions('hideFiltering', !v),
})

const showSorting = computed({
  get: () => !block.value.options?.hideSorting,
  set: v => updateOptions('hideSorting', !v),
})

const showPaging = computed({
  get: () => !block.value.options?.hidePaging,
  set: v => updateOptions('hidePaging', !v),
})

const showAddButton = computed({
  get: () => !block.value.options?.hideAddButton,
  set: v => updateOptions('hideAddButton', !v),
})

const showTotalCount = computed({
  get: () => block.value.options?.showTotalCount !== false,
  set: v => updateOptions('showTotalCount', v),
})

const selectable = computed({
  get: () => block.value.options?.selectable !== false,
  set: v => updateOptions('selectable', v),
})

const showImport = computed({
  get: () => !block.value.options?.hideImportButton,
  set: v => updateOptions('hideImportButton', !v),
})

const allowExport = computed({
  get: () => block.value.options?.allowExport !== false,
  set: v => updateOptions('allowExport', v),
})

const showConfigureFieldsButton = computed({
  get: () => !block.value.options?.hideConfigureFieldsButton,
  set: v => updateOptions('hideConfigureFieldsButton', !v),
})

const recordSelectorDisplayOption = computed({
  get: () => block.value.options?.recordSelectorDisplayOption || 'sameTab',
  set: v => updateOptions('recordSelectorDisplayOption', v),
})

// --- refField ---
const refField = computed({
  get: () => block.value.options?.refField || null,
  set: v => updateOptions('refField', v || undefined),
})

// The reference has to point back at the page's own module for a child list
// to know which parent it belongs to.
function pointsAtParentModule(field) {
  return !!parentModule.value && field.options?.moduleID === parentModule.value.moduleID
}

// --- Field picker ---

const selectedFieldNames = ref([])
const selectedEditFieldNames = ref([])
const selectedSearchableFieldNames = ref([])
const selectedInlineEditFieldNames = ref([])

// Initialize field name refs from block options
watch(
  () => block.value.options?.fields,
  fields => {
    selectedFieldNames.value = (fields || []).map(f => f.name ?? f)
  },
  { immediate: true },
)

watch(
  () => block.value.options?.editFields,
  fields => {
    selectedEditFieldNames.value = (fields || []).map(f => f.name ?? f)
  },
  { immediate: true },
)

watch(
  () => block.value.options?.searchableFields,
  fields => {
    if (fields?.length) {
      selectedSearchableFieldNames.value = fields.map(f => f.name ?? f)
    } else {
      selectedSearchableFieldNames.value = []
    }
  },
  { immediate: true },
)

watch(
  () => block.value.options?.inlineEditFields,
  fields => {
    if (fields?.length) {
      selectedInlineEditFieldNames.value = fields.map(f => f.name ?? f)
    } else {
      selectedInlineEditFieldNames.value = []
    }
  },
  { immediate: true },
)

// All fields: regular + system with translated labels
const allModuleFields = computed(() => {
  if (!recordListModule.value) return []
  const regular = recordListModule.value.fields || []
  const system = (recordListModule.value.systemFields?.() || []).map(f => ({
    ...f,
    label: t(`field.system.${f.name}`, f.label || f.name),
    isSystem: true,
  }))
  return [...regular, ...system]
})

// The column choices: the module's fields, then the lookup columns
const columnFieldOptions = computed(() => [
  ...allModuleFields.value,
  ...pathPickerFields(recordListModule.value, id => moduleStore.getByID(id), t),
])

const queryableFields = computed(() => {
  if (!allModuleFields.value) return []
  return allModuleFields.value.filter(f => f.isQueryable)
})

function onFieldPickerUpdate(names) {
  selectedFieldNames.value = names
  updateOptions('fields', names)
  // Keep editFields restricted to still-selected display fields
  if (block.value.options?.editFields?.length) {
    const filtered = block.value.options.editFields.filter(ef =>
      names.some(n => (ef.name ?? ef) === n),
    )
    updateOptions('editFields', filtered)
  }
  // Keep inlineEditFields restricted to still-selected display fields
  if (block.value.options?.inlineEditFields?.length) {
    const filtered = block.value.options.inlineEditFields.filter(ef =>
      names.some(n => (ef.name ?? ef) === n),
    )
    updateOptions('inlineEditFields', filtered)
  }
}

function onEditFieldPickerUpdate(names) {
  selectedEditFieldNames.value = names
  updateOptions('editFields', names)
}

function onSearchableFieldPickerUpdate(names) {
  selectedSearchableFieldNames.value = names
  updateOptions('searchableFields', names)
}

function onInlineEditFieldPickerUpdate(names) {
  selectedInlineEditFieldNames.value = names
  updateOptions('inlineEditFields', names)
}

// When module changes: reset the field lists, editable and refField
watch(
  () => block.value.options?.moduleID,
  (newID, oldID) => {
    if (!oldID || newID === oldID) return
    updateOptions('fields', [])
    updateOptions('editable', false)
    updateOptions('refField', undefined)
    updateOptions('inlineEditFields', [])
    updateOptions('editFields', [])
  },
)

// Auto-pick refField when entering editable mode (first Record-kind field pointing to parent module)
watch(editable, value => {
  if (!value || !recordListModule.value || !parentModule.value) return
  if (block.value.options?.refField) return
  const match = recordListModule.value.fields?.find(
    f => f.kind === 'Record' && f.options?.moduleID === parentModule.value.moduleID,
  )
  if (match) updateOptions('refField', match.name)
})

const summaryMetrics = [
  { value: 'sum', label: t('block.recordList.summaries.metrics.sum.label') },
  { value: 'min', label: t('block.recordList.summaries.metrics.min.label') },
  { value: 'max', label: t('block.recordList.summaries.metrics.max.label') },
  { value: 'avg', label: t('block.recordList.summaries.metrics.avg.label') },
  { value: 'emptyCount', label: t('block.recordList.summaries.metrics.emptyCount.label') },
  { value: 'notEmptyCount', label: t('block.recordList.summaries.metrics.notEmptyCount.label') },
  { value: 'uniqueCount', label: t('block.recordList.summaries.metrics.uniqueCount.label') },
]

const moduleFieldOptions = computed(() => {
  return allModuleFields.value.map(f => ({
    value: f.name,
    text: f.label || f.name,
  }))
})

// Row action buttons — use full keys matching the type definition
const hideRecordViewButton = computed({
  get: () => !!block.value.options?.hideRecordViewButton,
  set: v => updateOptions('hideRecordViewButton', v),
})
const hideRecordEditButton = computed({
  get: () => !!block.value.options?.hideRecordEditButton,
  set: v => updateOptions('hideRecordEditButton', v),
})
const hideRecordCloneButton = computed({
  get: () => !!block.value.options?.hideRecordCloneButton,
  set: v => updateOptions('hideRecordCloneButton', v),
})
const hideRecordReminderButton = computed({
  get: () => !!block.value.options?.hideRecordReminderButton,
  set: v => updateOptions('hideRecordReminderButton', v),
})
const hideRecordPermissionsButton = computed({
  get: () => !!block.value.options?.hideRecordPermissionsButton,
  set: v => updateOptions('hideRecordPermissionsButton', v),
})
const hideRecordDeleteButton = computed({
  get: () => !!block.value.options?.hideRecordDeleteButton,
  set: v => updateOptions('hideRecordDeleteButton', v),
})

// Inline editing
const inlineRecordEditEnabled = computed({
  get: () => !!block.value.options?.inlineRecordEditEnabled,
  set: v => updateOptions('inlineRecordEditEnabled', v),
})
const inlineRecordCopyEnabled = computed({
  get: () => !!block.value.options?.inlineRecordCopyEnabled,
  set: v => updateOptions('inlineRecordCopyEnabled', v),
})
const inlineRecordEditAllowAddField = computed({
  get: () => !!block.value.options?.inlineRecordEditAllowAddField,
  set: v => updateOptions('inlineRecordEditAllowAddField', v),
})
const bulkRecordEditEnabled = computed({
  get: () => block.value.options?.bulkRecordEditEnabled !== false,
  set: v => updateOptions('bulkRecordEditEnabled', v),
})
const inlineValueFiltering = computed({
  get: () => !!block.value.options?.inlineValueFiltering,
  set: v => updateOptions('inlineValueFiltering', v),
})
const openRecordInEditMode = computed({
  get: () => !!block.value.options?.openRecordInEditMode,
  set: v => updateOptions('openRecordInEditMode', v),
})

// Advanced display
const showDeletedRecordsOption = computed({
  get: () => !!block.value.options?.showDeletedRecordsOption,
  set: v => updateOptions('showDeletedRecordsOption', v),
})
const showRecordPerPageOption = computed({
  get: () => !!block.value.options?.showRecordPerPageOption,
  set: v => updateOptions('showRecordPerPageOption', v),
})
const fullPageNavigation = computed({
  get: () => !!block.value.options?.fullPageNavigation,
  set: v => updateOptions('fullPageNavigation', v),
})
const enableRecordPageNavigation = computed({
  get: () => block.value.options?.enableRecordPageNavigation !== false,
  set: v => updateOptions('enableRecordPageNavigation', v),
})
const addRecordDisplayOption = computed({
  get: () => block.value.options?.addRecordDisplayOption || 'sameTab',
  set: v => updateOptions('addRecordDisplayOption', v),
})

// --- Filter presets (structured) ---
const customFilterPresets = computed({
  get: () => !!block.value.options?.customFilterPresets,
  set: v => updateOptions('customFilterPresets', v),
})
const filterPresets = computed(() => block.value.options?.filterPresets || [])

// Runtime expects filter as Array of groups; older configs may have stored a string.
// Accept both and always hand Arrays to RecordListFilter.
function normalizePresetFilter(value) {
  if (Array.isArray(value)) return value
  return []
}

const filterPresetsModel = computed({
  get: () => filterPresets.value,
  set: v => updateOptions('filterPresets', v),
})
const selectedPreset = ref(0)

function addFilterPreset() {
  updateOptions('filterPresets', [...filterPresets.value, { name: '', filter: [], roles: [] }])
  selectedPreset.value = filterPresets.value.length - 1
}
function updateFilterPreset(i, key, value) {
  const updated = [...filterPresets.value]
  updated[i] = { ...updated[i], [key]: value }
  updateOptions('filterPresets', updated)
}

// --- Summaries ---
const customSummaries = computed({
  get: () => !!block.value.options?.customSummaries,
  set: v => updateOptions('customSummaries', v),
})
const summaries = computed(() => block.value.options?.summaries || [])

const summariesModel = computed({
  get: () => summaries.value,
  set: v => updateOptions('summaries', v),
})
const selectedSummary = ref(0)

function addSummary() {
  updateOptions('summaries', [...summaries.value, { label: '', field: '', metric: '', roles: [] }])
  selectedSummary.value = summaries.value.length - 1
}
function updateSummary(i, key, value) {
  const updated = [...summaries.value]
  updated[i] = { ...updated[i], [key]: value }
  updateOptions('summaries', updated)
}

// --- Presort (structured) ---
// Stored as comma-separated string with optional ` DESC` suffix per field
// (same format the runtime and API accept).

const presortItems = ref([{ field: null, descending: false }])

function parsePresort(raw) {
  const items = parseSortExpression(raw).map(({ field, order }) => ({
    field,
    descending: order === -1,
  }))
  return items.length ? items : [{ field: null, descending: false }]
}

function serializePresort(items) {
  return items
    .filter(it => it.field)
    .map(it => (it.descending ? `${it.field} DESC` : it.field))
    .join(',')
}

watch(
  () => block.value.options?.presort,
  raw => {
    presortItems.value = parsePresort(raw)
  },
  { immediate: true },
)

function updatePresortItem(i, key, value) {
  const updated = presortItems.value.map((it, idx) => (idx === i ? { ...it, [key]: value } : it))
  presortItems.value = updated
  updateOptions('presort', serializePresort(updated))
}

function addPresortItem() {
  presortItems.value = [...presortItems.value, { field: null, descending: false }]
}

function onPresortChange() {
  updateOptions('presort', serializePresort(presortItems.value))
}

const sortDirections = computed(() => [
  { value: false, label: t('block.recordList.record.ascending') },
  { value: true, label: t('block.recordList.record.descending') },
])
</script>
