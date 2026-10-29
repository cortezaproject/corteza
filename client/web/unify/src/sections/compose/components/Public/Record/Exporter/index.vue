<template>
  <div>
    <Button
      :label="$t('general.label.export')"
      icon="pi pi-download"
      size="small"
      severity="secondary"
      @click="openDialog"
    />

    <CDialog
      v-model:visible="showDialog"
      :title="$t('general.label.export')"
      size="xl"
      :content-style="{ 'max-height': '75vh', overflow: 'auto' }"
    >
      <div class="flex flex-col gap-5">
        <!-- Field selection -->
        <CFormGroup :label="$t('block.recordList.export.selectFields')">
          <CFieldPicker
            v-model="selectedFieldNames"
            :all-fields="allFields"
            list-class="max-h-64"
          />
          <small class="text-muted-color">
            {{ $t('block.recordList.export.limitations') }}
          </small>
        </CFormGroup>

        <!-- Range type -->
        <CInputChoices
          v-model="rangeType"
          layout="row"
          :label="$t('block.recordList.export.inRange')"
          :options="rangeTypeOptions"
          input-id="range"
        />

        <!-- Date range (only when rangeType = range) -->
        <CFormSection v-if="rangeType === 'range'" :columns="2">
          <CFormGroup :label="$t('block.recordList.export.rangeBy')">
            <CInputSelect
              v-model="rangeBy"
              :options="rangeByOptions"
              option-label="label"
              option-value="value"
              class="w-full"
              @change="fetchCount"
            />
          </CFormGroup>

          <CFormGroup :label="$t('block.recordList.export.dateRange')">
            <CInputSelect
              v-model="rangePreset"
              :options="dateRangeOptions"
              option-label="label"
              option-value="value"
              class="w-full"
            />
          </CFormGroup>

          <CFormGroup :label="$t('block.recordList.export.filter.from')">
            <CInputDateTime
              v-model="startDate"
              value-type="date"
              only-date
              :max-date="endDate || undefined"
            />
          </CFormGroup>

          <CFormGroup :label="$t('block.recordList.export.filter.to')">
            <CInputDateTime
              v-model="endDate"
              value-type="date"
              only-date
              :min-date="startDate || undefined"
            />
          </CFormGroup>
        </CFormSection>

        <!-- Free-form filter (when not exporting a selection) -->
        <CFormGroup
          :label="$t('block.recordList.export.filter.label')"
          v-if="rangeType !== 'selection'"
        >
          <Textarea
            v-model="extraFilter"
            :placeholder="$t('block.recordList.export.filter.placeholder')"
            rows="2"
            class="w-full font-mono text-xs"
            @update:model-value="fetchCount"
          />
          <small class="text-muted-color">
            {{ $t('block.recordList.export.filter.footnote') }}
          </small>
        </CFormGroup>

        <!-- Timezone -->
        <div class="flex flex-col gap-2">
          <CInputToggleCard
            v-model="forTimezone"
            :label="$t('block.recordList.export.specifyTimezone')"
            :description="$t('block.recordList.export.specifyTimezoneDescription')"
          />
          <CInputSelect
            v-if="forTimezone"
            v-model="exportTimezone"
            :options="timezones"
            :hide-search="false"
            :placeholder="$t('block.recordList.export.timezonePlaceholder')"
            class="w-full"
          />
        </div>

        <!-- Multi-value delimiter -->
        <CFormGroup
          :label="$t('block.recordList.export.multiValueDelimiter.label')"
          v-if="hasMultiValueField"
        >
          <CInputSelect
            v-model="multiValueDelimiter"
            :options="delimiterOptions"
            option-label="label"
            option-value="value"
            class="w-full"
          />
        </CFormGroup>

        <!-- Resolve refs -->
        <CInputToggleCard
          v-model="resolveRefs"
          :label="$t('block.recordList.export.resolveRefs')"
          :description="$t('block.recordList.export.resolveRefsNote')"
        />
      </div>

      <template #footer>
        <div class="flex items-center justify-between gap-2 w-full">
          <div class="flex items-center gap-2 text-sm text-muted-color">
            <ProgressSpinner
              v-if="countLoading"
              style="width: 1rem; height: 1rem"
              stroke-width="6"
            />
            <span v-else>
              {{ $t('block.recordList.export.recordCount', { count: exportableCount }) }}
            </span>
          </div>
          <div class="flex items-center gap-2">
            <Button
              size="small"
              :label="$t('block.recordList.export.csv')"
              severity="secondary"
              :disabled="!canExport"
              :loading="exporting === 'csv'"
              @click="doExport('csv')"
            />
            <Button
              size="small"
              :label="$t('block.recordList.export.json')"
              :disabled="!canExport"
              :loading="exporting === 'json'"
              @click="doExport('json')"
            />
          </div>
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, inject, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import moment from 'moment'
import { components } from '@planetcrust/human-vue'
import { getFieldFilter } from '../../../../lib/record-filter'

const { CInputDateTime, CInputSelect } = components

const { t } = useI18n()
const $ComposeAPI = inject('$ComposeAPI')

const props = defineProps({
  namespace: { type: Object, required: true },
  module: { type: Object, required: true },
  filter: { type: String, default: '' },
  selection: { type: Array, default: () => [] },
})

// --- dialog state ---
const showDialog = ref(false)
const exporting = ref(null)

// --- field selection ---
const systemFieldNames = ['ownedBy', 'createdAt', 'createdBy', 'updatedAt', 'updatedBy']

const allFields = computed(() => {
  const moduleFields = (props.module.fields || [])
    .filter(f => f.kind !== 'File')
    .map(f => ({ name: f.name, label: f.label || f.name, kind: f.kind, isMulti: f.isMulti }))

  const sysFields = systemFieldNames.map(name => ({ name, label: name }))

  return [...moduleFields, ...sysFields]
})

const selectedFieldNames = ref([])

watch(
  allFields,
  fields => {
    if (selectedFieldNames.value.length === 0) {
      selectedFieldNames.value = fields.map(f => f.name)
    }
  },
  { immediate: true },
)

const hasSelection = computed(() => props.selection.length > 0)

// What the export covers: every record, a date range, or the selected rows.
const rangeTypeOptions = computed(() => [
  { value: 'all', label: t('block.recordList.export.all') },
  { value: 'range', label: t('block.recordList.export.inRange') },
  ...(hasSelection.value
    ? [
        {
          value: 'selection',
          label: `${t('block.recordList.export.selection')} (${props.selection.length})`,
        },
      ]
    : []),
])

const hasMultiValueField = computed(() => {
  const names = new Set(selectedFieldNames.value)
  return (props.module.fields || []).some(f => f.isMulti && names.has(f.name))
})

// --- range / filter ---
const rangeType = ref('all')
const rangeBy = ref('createdAt')
const rangePreset = ref('lastMonth')
const startDate = ref(null)
const endDate = ref(null)
const extraFilter = ref(props.filter || '')

const rangeByOptions = computed(() => [
  { value: 'createdAt', label: t('block.recordList.export.filter.createdAt') },
  { value: 'updatedAt', label: t('block.recordList.export.filter.updatedAt') },
])

const dateRangeOptions = computed(() => [
  { value: 'lastMonth', label: t('block.recordList.export.filter.lastMonth') },
  { value: 'thisMonth', label: t('block.recordList.export.filter.thisMonth') },
  { value: 'lastWeek', label: t('block.recordList.export.filter.lastWeek') },
  { value: 'thisWeek', label: t('block.recordList.export.filter.thisWeek') },
  { value: 'today', label: t('block.recordList.export.filter.today') },
  { value: 'custom', label: t('block.recordList.export.filter.custom') },
])

function applyPreset(preset) {
  const now = moment()
  switch (preset) {
    case 'lastMonth':
      startDate.value = now.clone().subtract(1, 'months').startOf('month').toDate()
      endDate.value = now.clone().subtract(1, 'months').endOf('month').toDate()
      break
    case 'thisMonth':
      startDate.value = now.clone().startOf('month').toDate()
      endDate.value = now.clone().endOf('month').toDate()
      break
    case 'lastWeek':
      startDate.value = now.clone().subtract(1, 'weeks').startOf('week').toDate()
      endDate.value = now.clone().subtract(1, 'weeks').endOf('week').toDate()
      break
    case 'thisWeek':
      startDate.value = now.clone().startOf('week').toDate()
      endDate.value = now.clone().endOf('week').toDate()
      break
    case 'today':
      startDate.value = now.clone().startOf('day').toDate()
      endDate.value = now.clone().endOf('day').toDate()
      break
    case 'custom':
      // leave as-is
      break
  }
}

// init preset to lastMonth
applyPreset('lastMonth')

watch(rangePreset, p => {
  if (p !== 'custom') applyPreset(p)
  fetchCount()
})

let userEditingDate = false
watch([startDate, endDate], () => {
  if (!userEditingDate) {
    userEditingDate = true
    rangePreset.value = 'custom'
    // defer reset so the watcher doesn't loop
    setTimeout(() => {
      userEditingDate = false
    }, 0)
  }
  fetchCount()
})

watch(
  () => props.filter,
  f => {
    extraFilter.value = f || ''
  },
)

// --- timezone ---
const forTimezone = ref(false)
const exportTimezone = ref(null)

const timezones = computed(() => {
  try {
    if (typeof Intl !== 'undefined' && typeof Intl.supportedValuesOf === 'function') {
      return Intl.supportedValuesOf('timeZone')
    }
  } catch {
    /* ignore */
  }
  return [
    'UTC',
    'Europe/London',
    'Europe/Berlin',
    'Europe/Ljubljana',
    'America/New_York',
    'America/Los_Angeles',
    'Asia/Tokyo',
    'Asia/Shanghai',
    'Australia/Sydney',
  ]
})

// --- delimiter / refs ---
const multiValueDelimiter = ref(';')
const resolveRefs = ref(false)

const delimiterOptions = computed(() => [
  { value: ';', label: t('block.recordList.export.multiValueDelimiter.semicolon.label') },
  { value: ',', label: t('block.recordList.export.multiValueDelimiter.comma.label') },
  { value: '|', label: t('block.recordList.export.multiValueDelimiter.pipe.label') },
  { value: '[;]', label: t('block.recordList.export.multiValueDelimiter.semicolonArray.label') },
  { value: '[,]', label: t('block.recordList.export.multiValueDelimiter.commaArray.label') },
  { value: '[|]', label: t('block.recordList.export.multiValueDelimiter.pipeArray.label') },
])

// --- filter assembly ---
function fmt(d) {
  return moment(d).format('YYYY-MM-DD')
}

// The selected rows by ID, when the export is limited to them
function selectedIDs() {
  if (rangeType.value !== 'selection' || !props.selection.length) return undefined
  return props.selection.map(r => r.recordID || r)
}

function makeFilter() {
  if (selectedIDs()) return ''

  const base = (extraFilter.value || '').trim()

  if (rangeType.value === 'all') {
    return base
  }

  // rangeType === 'range'
  const start = startDate.value ? fmt(startDate.value) : null
  const end = endDate.value ? fmt(endDate.value) : null

  let dateRangeQuery = ''

  // Normalize date-only boundaries to cover the whole selected days: start from the
  // beginning of the start day and up to the end of the end day. Without the
  // end-of-day adjustment the end date resolves to midnight and records logged
  // during the end day itself are excluded from the export.
  const startOfDay = d => moment(d, 'YYYY-MM-DD').utc().format()
  const endOfDay = d => moment(d, 'YYYY-MM-DD').endOf('day').utc().format()

  if (start && end) {
    dateRangeQuery =
      getFieldFilter(
        rangeBy.value,
        'DateTime',
        { start: startOfDay(start), end: endOfDay(end) },
        'BETWEEN',
      ) || ''
  } else if (start) {
    dateRangeQuery = getFieldFilter(rangeBy.value, 'DateTime', startOfDay(start), '>=') || ''
  } else if (end) {
    dateRangeQuery = getFieldFilter(rangeBy.value, 'DateTime', endOfDay(end), '<=') || ''
  }

  return base && dateRangeQuery ? `(${base}) AND ${dateRangeQuery}` : dateRangeQuery || base
}

const canExport = computed(() => selectedFieldNames.value.length > 0 && dateRangeValid.value)

const dateRangeValid = computed(() => {
  if (rangeType.value !== 'range') return true
  if (!startDate.value || !endDate.value) return true
  return moment(endDate.value).isSameOrAfter(moment(startDate.value))
})

// --- record count ---
const exportableCount = ref(0)
const countLoading = ref(false)
let countTimer = null

function fetchCount() {
  clearTimeout(countTimer)
  countTimer = setTimeout(async () => {
    countLoading.value = true
    try {
      const query = makeFilter()
      const result = await $ComposeAPI.recordList({
        namespaceID: props.namespace.namespaceID,
        moduleID: props.module.moduleID,
        query,
        recordID: selectedIDs(),
        limit: 1,
        incTotal: true,
      })
      exportableCount.value = result?.filter?.total ?? 0
    } catch {
      exportableCount.value = 0
    } finally {
      countLoading.value = false
    }
  }, 300)
}

watch(rangeType, fetchCount)

function openDialog() {
  showDialog.value = true
  rangeType.value = hasSelection.value ? 'selection' : 'all'
  extraFilter.value = props.filter || ''
  fetchCount()
}

async function doExport(ext) {
  const { namespaceID } = props.namespace
  const { moduleID, name } = props.module

  exporting.value = ext
  try {
    const blob = await $ComposeAPI.recordExport(
      {
        namespaceID,
        moduleID,
        filename: name || 'export',
        ext,
        fields: selectedFieldNames.value.join(','),
        filter: makeFilter() || undefined,
        recordID: selectedIDs(),
        multiValueDelimiter: multiValueDelimiter.value || undefined,
        timezone: forTimezone.value ? exportTimezone.value || undefined : undefined,
        resolveRefs: resolveRefs.value || undefined,
      },
      { responseType: 'blob' },
    )

    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${name || 'export'}.${ext}`
    a.click()
    URL.revokeObjectURL(url)
  } catch (e) {
    console.error('Export failed', e)
  } finally {
    exporting.value = null
  }
}
</script>
