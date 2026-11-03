<template>
  <div>
    <Button
      :label="$t('general.label.import')"
      icon="pi pi-upload"
      size="small"
      severity="secondary"
      @click="showDialog = true"
    />

    <CDialog
      v-model:visible="showDialog"
      :title="$t('block.recordList.import.to', { modulename: module.name })"
      size="xl"
      :closable="step !== 2"
      :content-style="{ 'max-height': '75vh', overflow: 'auto' }"
      @hide="onDialogHide"
    >
      <!-- Step 0: File Upload -->
      <div v-if="step === 0" class="flex flex-col gap-5">
        <CFileDropZone
          accept=".csv,.json"
          :uploading="uploading"
          :error="uploadError"
          :drop-label="$t('block.recordList.import.uploadFile')"
          @select="onFilesSelected"
        />

        <CFormSection :columns="2">
          <CFormGroup :label="$t('block.recordList.import.onError')">
            <CInputSelect
              v-model="onError"
              :options="onErrorOptions"
              option-label="label"
              option-value="value"
              class="w-full"
            />
          </CFormGroup>

          <CFormGroup :label="$t('block.recordList.import.multiValueDelimiter.label')">
            <CInputSelect
              v-model="multiValueDelimiter"
              :options="delimiterOptions"
              option-label="label"
              option-value="value"
              class="w-full"
            />
          </CFormGroup>
        </CFormSection>
      </div>

      <!-- Step 1: Field Mapping -->
      <div v-else-if="step === 1" class="flex flex-col gap-4">
        <CFormGroup :label="$t('block.recordList.import.matchFields')">
          <p v-if="hasUnmappedRequired" class="text-xs text-red-500">
            {{ $t('block.recordList.import.hasRequiredFileFields') }}: {{ unmappedRequiredNames }}
          </p>
        </CFormGroup>

        <DataTable :value="rows" size="small" scrollable scroll-height="50vh" class="text-sm">
          <Column style="width: 3rem">
            <template #header>
              <Checkbox :model-value="allSelected" binary @update:model-value="toggleAll" />
            </template>
            <template #body="{ data }">
              <Checkbox v-model="data.selected" binary />
            </template>
          </Column>
          <Column :header="$t('block.recordList.import.fileColumns')" field="fileColumn" />
          <Column :header="$t('block.recordList.import.moduleFields')" style="width: 55%">
            <template #body="{ data }">
              <CInputSelect
                v-model="data.moduleField"
                :options="mappableFields"
                option-label="label"
                option-value="name"
                :placeholder="$t('block.recordList.import.pickModuleField')"
                :invalid="data.selected && !data.moduleField"
                class="w-full"
                @update:model-value="onFieldMapped(data)"
              />
              <small v-if="data.fileColumn === 'id'" class="text-muted-color block mt-1">
                {{ $t('block.recordList.import.idFieldDescription') }}
              </small>
            </template>
          </Column>
        </DataTable>
      </div>

      <!-- Step 2: Progress -->
      <div v-else-if="step === 2" class="flex flex-col gap-4 py-2">
        <ProgressBar :value="progressPct" :show-value="true" style="height: 1.75rem" />
        <div class="flex items-center justify-between">
          <div v-if="!progress.finishedAt" class="flex items-center gap-2 text-muted-color text-sm">
            <ProgressSpinner style="width: 1.25rem; height: 1.25rem" stroke-width="6" />
            {{ $t('block.recordList.import.importing') }}
          </div>
          <div v-else-if="!progress.failed" class="text-green-600 text-sm font-medium">
            {{ $t('block.recordList.import.success') }}
          </div>
          <Button
            :label="progress.finishedAt ? $t('general.label.close') : $t('general.label.cancel')"
            severity="secondary"
            size="small"
            @click="closeDialog"
          />
        </div>
      </div>

      <!-- Step 3: Error Report -->
      <div v-else-if="step === 3" class="flex flex-col gap-5">
        <CFormGroup :label="$t('block.recordList.import.report.title')">
          <div class="grid grid-cols-1 md:grid-cols-2 gap-x-6 gap-y-1 text-sm ps-1">
            <div>
              <span class="text-muted-color">
                {{ $t('block.recordList.import.report.startedAt') }}:
              </span>
              <span class="font-medium ms-1">{{ fmtDate(progress.startedAt) }}</span>
            </div>
            <div>
              <span class="text-muted-color">
                {{ $t('block.recordList.import.report.finishedAt') }}:
              </span>
              <span class="font-medium ms-1">{{ fmtDate(progress.finishedAt) }}</span>
            </div>
            <div>
              <span class="text-muted-color">
                {{ $t('block.recordList.import.report.totalRecords') }}:
              </span>
              <span class="font-medium ms-1">{{ progress.entryCount }}</span>
            </div>
            <div>
              <span class="text-muted-color">
                {{ $t('block.recordList.import.report.importedRecords') }}:
              </span>
              <span class="font-medium ms-1 text-green-600">{{ progress.completed }}</span>
            </div>
            <div>
              <span class="text-muted-color">
                {{ $t('block.recordList.import.report.failedRecords') }}:
              </span>
              <span class="font-medium ms-1 text-red-500">{{ progress.failed }}</span>
            </div>
          </div>
        </CFormGroup>

        <CFormGroup
          :label="$t('block.recordList.import.report.detectedErrors')"
          v-if="errorRows.length"
        >
          <CNotice v-if="failedRowsTruncated" tone="attention" class="mb-2">
            {{
              $t('block.recordList.import.report.failedRowsTruncated', { count: failedRows.length })
            }}
          </CNotice>
          <DataTable :value="errorRows" size="small" class="text-sm">
            <Column :header="$t('block.recordList.import.report.error')">
              <template #body="{ data }">
                <span class="whitespace-normal break-words">
                  <template v-for="(seg, i) in data.segments" :key="i">
                    <a
                      v-if="seg.id"
                      :href="recordHref(seg.moduleID, seg.id)"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="text-primary"
                    >
                      {{ seg.id }}
                    </a>
                    <template v-else>{{ seg.text }}</template>
                  </template>
                </span>
              </template>
            </Column>
            <Column
              :header="$t('block.recordList.import.report.count')"
              field="count"
              style="width: 8rem"
            />
          </DataTable>
        </CFormGroup>
      </div>

      <template #footer>
        <!-- Step 0: hidden (upload is the action) -->
        <div v-if="step === 1" class="flex items-center justify-between w-full">
          <Button
            :label="$t('general.label.back')"
            severity="secondary"
            text
            size="small"
            @click="step = 0"
          />
          <Button
            :label="$t('general.label.import')"
            size="small"
            :disabled="!canImport"
            @click="runImport"
          />
        </div>
        <div v-else-if="step === 3" class="flex items-center justify-end w-full">
          <Button
            v-if="canDownloadFailedRows"
            :label="$t('block.recordList.import.report.downloadFailedRows')"
            icon="pi pi-download"
            severity="secondary"
            size="small"
            class="me-auto"
            @click="downloadFailedRows"
          />
          <Button
            :label="$t('general.label.close')"
            severity="secondary"
            text
            size="small"
            @click="closeDialog"
          />
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import moment from 'moment'
import { components, useFileUpload, usePageStore } from '@planetcrust/human-vue'
import {
  failedRowsFile,
  matchesByMessage,
  messageSegments,
} from '../../../../lib/import-failed-rows'

const { CFileDropZone, CInputSelect, CNotice } = components

const { t } = useI18n()
const router = useRouter()
const pageStore = usePageStore()
const $ComposeAPI = inject('$ComposeAPI')

const props = defineProps({
  namespace: { type: Object, required: true },
  module: { type: Object, required: true },
})

const emit = defineEmits(['import-successful'])

// State
const showDialog = ref(false)
const step = ref(0)
const session = ref({})
const rows = ref([])
const progress = ref({})
const sourceFile = ref(null)
let pollHandle = null

// Upload
const { uploading, uploadError, uploadFileRaw, reset: resetUpload } = useFileUpload()

// Form values
const onError = ref('SKIP')
const multiValueDelimiter = ref(';')

const onErrorOptions = computed(() => [
  { value: 'SKIP', label: t('block.recordList.import.onErrorSkip') },
  { value: 'FAIL', label: t('block.recordList.import.onErrorFail') },
])

const delimiterOptions = computed(() => [
  { value: ';', label: t('block.recordList.import.multiValueDelimiter.semicolon.label') },
  { value: ',', label: t('block.recordList.import.multiValueDelimiter.comma.label') },
  { value: '|', label: t('block.recordList.import.multiValueDelimiter.pipe.label') },
  { value: '[;]', label: t('block.recordList.import.multiValueDelimiter.semicolonArray.label') },
  { value: '[,]', label: t('block.recordList.import.multiValueDelimiter.commaArray.label') },
  { value: '[|]', label: t('block.recordList.import.multiValueDelimiter.pipeArray.label') },
])

const mappableFields = computed(() => {
  const moduleFields = (props.module.fields || [])
    .filter(f => f.kind !== 'File')
    .map(f => ({
      name: f.name,
      label: f.isRequired ? `${f.label || f.name}*` : f.label || f.name,
      isRequired: f.isRequired,
    }))

  const systemFields = (props.module.systemFields?.() || []).map(f => ({
    name: f.name,
    label: f.label || f.name,
    isRequired: false,
  }))

  return [...moduleFields, ...systemFields]
})

const requiredFields = computed(() => (props.module.fields || []).filter(f => f.isRequired))

const mappedRequiredFields = computed(() =>
  rows.value.filter(r => r.selected && requiredFields.value.some(rf => rf.name === r.moduleField)),
)

const hasUnmappedRequired = computed(
  () => mappedRequiredFields.value.length < requiredFields.value.length,
)

const unmappedRequiredNames = computed(() => {
  const mapped = new Set(mappedRequiredFields.value.map(r => r.moduleField))
  return requiredFields.value
    .filter(f => !mapped.has(f.name))
    .map(f => f.label || f.name)
    .join(', ')
})

const canImport = computed(() => {
  const selected = rows.value.filter(r => r.selected)
  return selected.length > 0 && selected.every(r => !!r.moduleField) && !hasUnmappedRequired.value
})

const allSelected = computed(() => rows.value.length > 0 && rows.value.every(r => r.selected))

const progressPct = computed(() => {
  const { completed = 0, entryCount = 0 } = progress.value
  if (!entryCount) return 0
  return Math.round((completed / entryCount) * 100)
})

const errorRows = computed(() => {
  const errors = progress.value?.failLog?.errors || {}
  const matches = matchesByMessage(failedRows.value)
  return Object.entries(errors).map(([message, count]) => ({
    message,
    count,
    segments: messageSegments(message, matches[message]),
  }))
})

const failedRows = computed(() => progress.value?.failLog?.rows || [])

const failedRowsTruncated = computed(() => !!progress.value?.failLog?.recordsTruncated)

const canDownloadFailedRows = computed(() => !!sourceFile.value && failedRows.value.length > 0)

// Methods
function fmtDate(dt) {
  if (!dt) return '-'
  const m = moment(dt)
  return m.isValid() ? m.format('YYYY-MM-DD HH:mm:ss') : String(dt)
}

// recordHref links a record to its module's record page, or to its admin view
// when the module has none
function recordHref(moduleID, recordID) {
  const slug = props.namespace.slug
  const recordPage = (pageStore.set || []).find(p => p.moduleID === moduleID)
  const to = recordPage
    ? { name: 'page.record', params: { slug, pageID: recordPage.pageID, recordID } }
    : { name: 'admin.modules.record.view', params: { slug, moduleID, recordID } }
  return router.resolve(to).href
}

async function downloadFailedRows() {
  const file = sourceFile.value
  const out = failedRowsFile(await file.text(), file.name, failedRows.value)
  if (!out) return

  const url = URL.createObjectURL(new Blob([out.content], { type: out.type }))
  const a = document.createElement('a')
  a.href = url
  a.download = `${file.name.replace(/\.[^.]+$/, '')}-failed.${out.ext}`
  a.click()
  URL.revokeObjectURL(url)
}

function onDialogHide() {
  if (step.value !== 2) {
    reset()
  }
}

function reset() {
  step.value = 0
  session.value = {}
  rows.value = []
  progress.value = {}
  sourceFile.value = null
  resetUpload()
  stopPolling()
}

function closeDialog() {
  stopPolling()
  showDialog.value = false
  reset()
}

function toggleAll(val) {
  rows.value.forEach(r => (r.selected = val))
}

function onFieldMapped(row) {
  if (row.moduleField) {
    row.selected = true
  }
}

async function onFilesSelected(files) {
  const file = files[0]
  if (!file) return
  sourceFile.value = file

  try {
    const endpoint =
      $ComposeAPI.baseURL +
      $ComposeAPI.recordImportInitEndpoint({
        namespaceID: props.namespace.namespaceID,
        moduleID: props.module.moduleID,
      })
    const token = $ComposeAPI.accessTokenFn ? $ComposeAPI.accessTokenFn() : ''

    const data = await uploadFileRaw(file, { url: endpoint, token })
    session.value = {
      ...data,
      namespaceID: props.namespace.namespaceID,
      moduleID: props.module.moduleID,
      onError: onError.value,
      multiValueDelimiter: multiValueDelimiter.value,
    }

    // Build field mapping rows with auto-match
    const fieldMap = {}
    ;(props.module.fields || []).forEach(f => {
      fieldMap[f.name] = f.name
    })
    ;(props.module.systemFields?.() || []).forEach(f => {
      fieldMap[f.name] = f.name
    })
    fieldMap['id'] = 'recordID'

    rows.value = Object.keys(data.fields || {}).map(fileColumn => {
      const auto = fieldMap[fileColumn] || data.fields[fileColumn] || null
      return { fileColumn, moduleField: auto, selected: !!auto }
    })

    step.value = 1
  } catch {
    // uploadError is set by the composable
  }
}

async function runImport() {
  if (!canImport.value) return

  const fields = {}
  rows.value.forEach(r => {
    if (r.selected && r.moduleField) {
      fields[r.fileColumn] = r.moduleField
    }
  })

  session.value.fields = fields
  session.value.onError = onError.value
  session.value.multiValueDelimiter = multiValueDelimiter.value

  step.value = 2
  progress.value = {}

  try {
    await $ComposeAPI.recordImportRun(session.value)
    startPolling()
  } catch (e) {
    progress.value = {
      startedAt: new Date().toISOString(),
      finishedAt: new Date().toISOString(),
      failed: 1,
      entryCount: 0,
      completed: 0,
      failLog: { errors: { [e.message || 'Unknown error']: 1 }, records: [] },
    }
    step.value = 3
  }
}

function startPolling() {
  stopPolling()
  pollHandle = setInterval(pollProgress, 2000)
  pollProgress()
}

function stopPolling() {
  if (pollHandle !== null) {
    clearInterval(pollHandle)
    pollHandle = null
  }
}

async function pollProgress() {
  try {
    const result = await $ComposeAPI.recordImportProgress(session.value)
    progress.value = result.progress || {}

    if (progress.value.finishedAt) {
      stopPolling()
      // Any imported row refreshes the list, also behind the error report
      if (progress.value.completed) {
        emit('import-successful')
      }
      if (progress.value.failed) {
        step.value = 3
      } else {
        setTimeout(closeDialog, 1500)
      }
    }
  } catch {
    stopPolling()
  }
}
</script>
