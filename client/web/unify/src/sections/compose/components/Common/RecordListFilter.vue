<template>
  <div class="inline-flex">
    <Button
      ref="filterBtnRef"
      :label="$t('general.filter.label')"
      :icon="hasActiveFilters ? 'pi pi-filter-fill' : 'pi pi-filter'"
      :severity="hasActiveFilters ? 'primary' : 'secondary'"
      outlined
      size="small"
      @click="toggle"
    />

    <Popover
      ref="popoverRef"
      :pt="{
        root: { class: 'record-list-filter-popover' },
        content: { class: 'p-0' },
      }"
      @hide="onHide"
    >
      <div class="flex flex-col" style="width: min(90vw, 850px); max-height: 60vh">
        <!-- Presets dropdown -->
        <div v-if="presets.length" class="flex items-center gap-2 p-3 border-b">
          <i class="pi pi-bookmark text-muted-color" />
          <Select
            :model-value="null"
            :options="presetsWithDelete"
            option-label="name"
            :placeholder="$t('block.recordList.filter.presets')"
            size="small"
            class="flex-1"
            @change="onPresetSelect($event.value)"
          >
            <template #option="{ option }">
              <div class="flex items-center justify-between w-full gap-2">
                <span>{{ option.name }}</span>
                <Button
                  v-if="option.deletable"
                  icon="pi pi-trash"
                  text
                  rounded
                  severity="danger"
                  class="w-6 h-6 p-0 shrink-0"
                  @click.stop="deletePreset(option.index)"
                />
              </div>
            </template>
          </Select>
        </div>

        <!-- Filter rows -->
        <div class="flex-1 overflow-auto p-3 flex flex-col gap-2">
          <template v-for="(group, gi) in internalFilter" :key="gi">
            <!-- How this group joins the one above -->
            <div v-if="gi > 0 && group.filter.length" class="flex items-center gap-2">
              <Divider class="flex-1" />
              <SelectButton
                v-model="group.groupCondition"
                :options="groupConditionOptions"
                option-label="text"
                option-value="value"
                :allow-empty="false"
                size="small"
              />
              <Divider class="flex-1" />
            </div>

            <div
              v-if="group.filter.length"
              class="flex flex-col gap-4 sm:gap-2 border border-surface rounded-border p-3"
            >
              <div
                v-for="({ row: f, index: fi, connector }, k) in orderFilterRows(group.filter)"
                :key="`${gi}-${fi}`"
                class="flex items-start gap-2"
              >
                <!-- Where the group starts, then how each row joins the one above; the query uses the same word -->
                <span
                  class="filter-connector w-14 shrink-0 text-right text-xs font-semibold uppercase tracking-wide pt-2"
                  :class="connector === 'OR' ? 'text-primary' : 'text-muted-color'"
                >
                  {{
                    k === 0
                      ? $t('block.recordList.filter.conditions.where')
                      : connector &&
                        $t(`block.recordList.filter.conditions.${connector.toLowerCase()}`)
                  }}
                </span>

                <div
                  class="grid grid-cols-1 sm:grid-cols-[13rem_10rem_minmax(0,1fr)] gap-2 flex-1 min-w-0"
                >
                  <!-- Field picker -->
                  <Select
                    v-model="f.name"
                    :options="filterableFields"
                    option-label="label"
                    option-value="name"
                    :placeholder="$t('block.recordList.filter.fieldPlaceholder')"
                    filter
                    class="min-w-0"
                    size="small"
                    @change="onFieldChange(gi, fi)"
                  >
                    <template #value="{ value, placeholder }">
                      <span v-if="getField(value)" class="flex items-center gap-2 min-w-0">
                        <i
                          :class="kindIcon(getField(value).kind)"
                          class="text-xs text-muted-color"
                        />
                        <span class="whitespace-normal break-words">
                          {{ getField(value).label || value }}
                        </span>
                      </span>
                      <span v-else>{{ placeholder }}</span>
                    </template>
                    <template #option="{ option }">
                      <span class="flex items-center gap-2">
                        <i :class="kindIcon(option.kind)" class="text-xs text-muted-color" />
                        <span>{{ option.label || option.name }}</span>
                      </span>
                    </template>
                  </Select>

                  <!-- Operator -->
                  <Select
                    v-if="f.name"
                    v-model="f.operator"
                    :options="getOperators(f.kind, getField(f.name))"
                    option-label="text"
                    option-value="value"
                    class="min-w-0"
                    size="small"
                    @change="onOperatorChange(gi, fi)"
                  />

                  <!-- Value editor — omitted for the operators that test only
                       for the presence of a value -->
                  <div
                    v-if="f.name && !isValuelessOperator(f.operator)"
                    class="min-w-0"
                    :class="{ 'sm:max-w-80': isShortValue(f) }"
                  >
                    <div v-if="isBetween(f.operator)" class="flex flex-col gap-1">
                      <CFieldEditor
                        :field="makeBetweenField(f.name, 'start')"
                        :namespace="namespace"
                        :model-value="f.value?.start"
                        size="small"
                        @update:model-value="f.value = { ...f.value, start: $event }"
                      />
                      <span class="text-center text-xs text-muted-color">
                        {{ $t('block.general.label.and') }}
                      </span>
                      <CFieldEditor
                        :field="makeBetweenField(f.name, 'end')"
                        :namespace="namespace"
                        :model-value="f.value?.end"
                        size="small"
                        @update:model-value="f.value = { ...f.value, end: $event }"
                      />
                    </div>
                    <CFieldEditor
                      v-else
                      :field="getEditorField(f.name, f.operator)"
                      :namespace="namespace"
                      :model-value="isMultiOperator(f.operator) ? ensureArray(f.value) : f.value"
                      :allow-empty="isMultiOperator(f.operator)"
                      size="small"
                      @update:model-value="f.value = $event"
                    />
                  </div>
                </div>

                <!-- Delete row -->
                <Button
                  v-if="f.name"
                  icon="pi pi-trash"
                  text
                  severity="secondary"
                  size="small"
                  class="filter-row-delete shrink-0"
                  :aria-label="$t('general.label.delete')"
                  @click="deleteFilter(gi, fi)"
                />
              </div>

              <Button
                v-if="group.filter[0]?.name"
                :label="$t('block.recordList.filter.addCondition')"
                icon="pi pi-plus"
                text
                size="small"
                class="self-start ml-14"
                @click="addFilter(gi)"
              />
            </div>
          </template>

          <Button
            v-if="internalFilter[internalFilter.length - 1]?.filter[0]?.name"
            :label="$t('block.recordList.filter.addGroup')"
            icon="pi pi-plus"
            severity="secondary"
            outlined
            size="small"
            class="w-full border-dashed"
            @click="addGroup"
          />
        </div>

        <!-- Footer -->
        <div class="flex items-center justify-between gap-2 p-3 border-t">
          <Button
            :label="$t('block.recordList.filter.reset')"
            icon="pi pi-filter-slash"
            severity="secondary"
            text
            size="small"
            @click="resetFilter"
          />
          <div class="flex items-center gap-2">
            <Button
              v-if="allowPresetSave && hasValidFilters"
              :label="$t('block.recordList.filterPresets.saveFilterAsPreset')"
              icon="pi pi-bookmark"
              severity="secondary"
              outlined
              size="small"
              @click="showSaveDialog = true"
            />
            <Button
              :label="$t('general.label.cancel')"
              severity="secondary"
              text
              size="small"
              @click="onCancel"
            />
            <Button
              :label="$t('block.recordList.filter.update')"
              severity="primary"
              size="small"
              @click="onSave"
            />
          </div>
        </div>
      </div>
    </Popover>

    <!-- Save preset dialog -->
    <Dialog
      v-model:visible="showSaveDialog"
      :header="$t('block.recordList.filterPresets.saveFilterAsPreset')"
      modal
      :style="{ width: '400px' }"
    >
      <div class="flex flex-col gap-3">
        <CFormGroup :label="$t('block.recordList.filter.name.label')">
          <InputText
            v-model="presetName"
            :placeholder="$t('block.recordList.filter.name.placeholder')"
            autofocus
            @keyup.enter="confirmSavePreset"
          />
        </CFormGroup>
      </div>
      <template #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="showSaveDialog = false"
          />
          <Button
            :label="$t('general.label.save')"
            severity="primary"
            size="small"
            :disabled="!presetName.trim()"
            @click="confirmSavePreset"
          />
        </div>
      </template>
    </Dialog>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useConfirm } from 'primevue/useconfirm'
import { components } from '@planetcrust/human-vue'
import { kindIcon } from '@/sections/project/config/dataLayer'
import {
  isBetweenOperator,
  isValuelessOperator,
  orderFilterRows,
  IS_EMPTY,
  IS_NOT_EMPTY,
} from '../../lib/record-filter'

const { CFieldEditor } = components
const { t } = useI18n()
const confirm = useConfirm()

const props = defineProps({
  module: { type: Object, required: true },
  namespace: { type: Object, required: true },
  modelValue: { type: Array, default: () => [] },
  // Lookup columns (account.industry) offered beside the module's fields, each
  // with the operators the server resolves on it
  pathFields: { type: Array, default: () => [] },
  allowPresetSave: { type: Boolean, default: false },
  presets: { type: Array, default: () => [] },
})

const emit = defineEmits([
  'update:modelValue',
  'reset',
  'save-preset',
  'delete-preset',
  'load-preset',
])

const popoverRef = ref(null)
const filterBtnRef = ref(null)

// --- Preset state ---
const showSaveDialog = ref(false)
const presetName = ref('')

// Presets with index for dropdown option template
const presetsWithDelete = computed(() => {
  return props.presets.map((p, i) => ({
    ...p,
    index: i,
    deletable: true,
  }))
})

// --- Internal filter state (editable copy) ---
const internalFilter = ref([])

// Sync from modelValue (external → internal)
function syncFromModel() {
  const raw = props.modelValue
  internalFilter.value = raw?.length ? JSON.parse(JSON.stringify(raw)) : [createDefaultGroup()]
}

watch(() => props.modelValue, syncFromModel, { immediate: true, deep: true })

// --- Field helpers ---
const filterableFields = computed(() => {
  if (!props.module) return []
  const regular = (props.module.fields || [])
    .filter(f => f.isFilterable && f.canReadRecordValue !== false)
    .sort((a, b) => (a.label || a.name).localeCompare(b.label || b.name))

  const system = (props.module.systemFields?.() || [])
    .filter(f => f.isFilterable !== false)
    .map(f => ({
      ...f,
      label: t(`field.system.${f.name}`, f.label || f.name),
    }))

  // Single-valued here: a path is compared with one value, never IN
  const paths = props.pathFields
    .filter(f => f.filterOperators?.length)
    .map(f => ({
      name: f.name,
      label: f.label,
      kind: f.kind,
      options: f.options,
      isMulti: false,
      isPath: true,
      filterOperators: f.filterOperators,
    }))

  return [...regular, ...system, ...paths]
})

function getField(name) {
  return filterableFields.value.find(f => f.name === name)
}

function getEditorField(name, operator) {
  const f = getField(name)
  if (!f) return { name, kind: 'String' }
  // For IN/NOT IN operators, preserve isMulti so the editor shows multi-select UI
  // For other operators, force single-value editing
  const keepMulti = isMultiOperator(operator) && f.isMulti
  return {
    ...f,
    isMulti: keepMulti,
    // Ensure multi-absorbing types get selectType=multiple so CFieldEditor handles them
    options: keepMulti
      ? { ...f.options, selectType: 'multiple' }
      : {
          ...f.options,
          selectType: f.options?.selectType === 'multiple' ? 'default' : f.options?.selectType,
        },
  }
}

function isMultiOperator(op) {
  return ['IN', 'NOT IN'].includes(op)
}

function ensureArray(val) {
  if (Array.isArray(val)) return val
  if (val == null || val === '') return []
  return [val]
}

function makeBetweenField(name, suffix) {
  const f = getEditorField(name)
  return { ...f, name: `${name}-${suffix}` }
}

// --- Active filter tracking ---
const hasActiveFilters = computed(() => props.modelValue?.some(g => g.filter?.some(f => f.name)))

const hasValidFilters = computed(() => internalFilter.value?.some(g => g.filter?.some(f => f.name)))

// --- Operators ---
const groupConditionOptions = [
  { value: 'OR', text: t('block.recordList.filter.conditions.or') },
  { value: 'AND', text: t('block.recordList.filter.conditions.and') },
]

function getOperators(kind, field) {
  const eq = [
    { value: '=', text: t('block.recordList.filter.operators.equal') },
    { value: '!=', text: t('block.recordList.filter.operators.notEqual') },
  ]
  const containsOps = [
    { value: 'IN', text: t('block.recordList.filter.operators.contains') },
    { value: 'NOT IN', text: t('block.recordList.filter.operators.notContains') },
  ]
  const cmp = [
    { value: '>', text: t('block.recordList.filter.operators.greaterThan') },
    { value: '<', text: t('block.recordList.filter.operators.lessThan') },
  ]
  const like = [
    { value: 'LIKE', text: t('block.recordList.filter.operators.like') },
    { value: 'NOT LIKE', text: t('block.recordList.filter.operators.notLike') },
  ]
  const between = [
    { value: 'BETWEEN', text: t('block.recordList.filter.operators.between') },
    { value: 'NOT BETWEEN', text: t('block.recordList.filter.operators.notBetween') },
  ]
  // Offered for every kind, multi-value fields included — those carry only
  // Contains/Not contains otherwise, and so had no way to ask for the records
  // where nothing has been picked at all. Geometry is the one kind the server
  // refuses to query on ("attribute can not be used in query expression"), but
  // that is true of its every operator, not just these.
  const empty = [
    { value: IS_EMPTY, text: t('block.recordList.filter.operators.isEmpty') },
    { value: IS_NOT_EMPTY, text: t('block.recordList.filter.operators.isNotEmpty') },
  ]

  // A path takes only what the server resolves on it: never a negation, a
  // range or an emptiness test
  if (field?.isPath) {
    const pathOps = {
      '=': { value: '=', text: t('block.recordList.filter.operators.equal') },
      LIKE: { value: 'LIKE', text: t('block.recordList.filter.operators.like') },
    }
    return field.filterOperators.map(op => pathOps[op]).filter(Boolean)
  }

  if (field?.multi || field?.isMulti) return [...containsOps, ...empty]

  switch (kind) {
    case 'Number':
    case 'DateTime':
      return [...eq, ...cmp, ...between, ...empty]
    case 'String':
    case 'Url':
    case 'Email':
      return [...eq, ...like, ...empty]
    default:
      return [...eq, ...empty]
  }
}

function isBetween(op) {
  return isBetweenOperator(op)
}

// Kinds whose value is a pick or a short token; their editor gets a short box
// rather than the row's full width
const shortValueKinds = ['Select', 'Number', 'DateTime', 'Bool', 'User', 'Record']

function isShortValue(f) {
  return shortValueKinds.includes(f.kind)
}

// --- CRUD helpers ---
function createDefaultFilter(field) {
  return {
    name: field?.name || '',
    operator: field?.isMulti ? 'IN' : '=',
    value: undefined,
    kind: field?.kind || '',
    condition: '',
  }
}

function createDefaultGroup(field, groupCondition = 'OR') {
  return {
    filter: [createDefaultFilter(field)],
    groupCondition,
  }
}

function onFieldChange(gi, fi) {
  const f = internalFilter.value[gi].filter[fi]
  const field = getField(f.name)
  if (field) {
    f.kind = field.kind
    const multi = field.isMulti
    f.operator = multi ? 'IN' : '='
    f.value = multi ? [] : undefined
  }
}

// Switching to "is empty" drops whatever was typed for the previous operator:
// the editor for it is gone, so a value left behind is one nobody can see, edit
// or clear, and it would ride along into a saved preset.
function onOperatorChange(gi, fi) {
  const f = internalFilter.value[gi].filter[fi]
  if (isValuelessOperator(f.operator)) {
    f.value = undefined
  }
}

function addFilter(gi) {
  const firstField = filterableFields.value[0]
  internalFilter.value[gi].filter.push(createDefaultFilter(firstField))
}

function deleteFilter(gi, fi) {
  internalFilter.value[gi].filter.splice(fi, 1)
  if (!internalFilter.value[gi].filter.length) {
    internalFilter.value.splice(gi, 1)
    if (!internalFilter.value.length) {
      internalFilter.value = [createDefaultGroup()]
    }
  }
}

function addGroup() {
  const firstField = filterableFields.value[0]
  internalFilter.value.push(createDefaultGroup(firstField))
}

// --- Actions ---
function toggle(event) {
  popoverRef.value?.toggle(event)
}

function cleanedFilter() {
  return internalFilter.value
    .map(g => ({
      ...g,
      filter: g.filter.filter(f => f.name),
    }))
    .filter(g => g.filter.length)
}

function onSave() {
  emit('update:modelValue', cleanedFilter())
  popoverRef.value?.hide()
}

function resetFilter() {
  internalFilter.value = [createDefaultGroup()]
  emit('update:modelValue', [])
  emit('reset')
  popoverRef.value?.hide()
}

function onCancel() {
  syncFromModel()
  popoverRef.value?.hide()
}

// Staged edits differ from the filter in effect. A commit re-syncs through the
// modelValue watcher, which is flush-pre and so has already run by the time
// Popover emits hide from its leave transition — leaving nothing staged. That
// makes this the one test that separates a dismissal from a commit.
function hasStagedEdits() {
  return JSON.stringify(cleanedFilter()) !== JSON.stringify(props.modelValue ?? [])
}

// Popover binds its outside-click listener as it opens, so reopening inside the
// click that answered the prompt makes that same click dismiss it again. A
// macrotask lands after the click has finished propagating.
function reopen() {
  const el = filterBtnRef.value?.$el ?? filterBtnRef.value
  if (el) setTimeout(() => popoverRef.value?.show({ currentTarget: el }, el), 0)
}

// Closing any other way than committing would drop the edits, so ask first and
// put the panel back if the answer is no. Cancel re-syncs before it hides, so
// it reaches here with nothing staged and is never questioned.
function onHide() {
  if (!hasStagedEdits()) {
    syncFromModel()
    return
  }

  confirm.require({
    header: t('block.recordList.filter.discard.header'),
    message: t('block.recordList.filter.discard.message'),
    icon: 'pi pi-exclamation-triangle',
    rejectProps: {
      label: t('block.recordList.filter.discard.keep'),
      severity: 'secondary',
      text: true,
      size: 'small',
    },
    acceptProps: {
      label: t('block.recordList.filter.discard.confirm'),
      severity: 'danger',
      size: 'small',
    },
    accept: () => syncFromModel(),
    reject: reopen,
  })
}

// --- Preset methods ---
function onPresetSelect(preset) {
  if (!preset) return
  if (Array.isArray(preset.filter)) {
    internalFilter.value = JSON.parse(JSON.stringify(preset.filter))
  }
  emit('load-preset', preset)
}

function deletePreset(index) {
  emit('delete-preset', index)
}

function confirmSavePreset() {
  const name = presetName.value.trim()
  if (!name) return

  const filter = cleanedFilter()
  emit('save-preset', { name, filter })
  showSaveDialog.value = false
  presetName.value = ''
}
</script>

<style>
/* Above the sidebar.
 *
 * The sidebar is a PrimeVue Drawer, and its mask is a viewport-wide fixed
 * element at z-index 1101 — even though the drawer itself is only as wide as the
 * sidebar. At 1040 this popover was painted under it and, worse, the mask
 * swallowed the clicks: the popover is 850px wide and gets placed flush against
 * the left edge, so its field picker sat behind the sidebar and could not be
 * opened at all. It has to outrank the mask to be usable. */
.record-list-filter-popover {
  z-index: 1102 !important;
}

/* A row's delete stays quiet until pointed at */
.filter-row-delete.p-button:not(:disabled):hover {
  color: var(--p-button-text-danger-color);
}
</style>
