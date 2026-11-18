<template>
  <div>
    <Button
      :label="$t('general.import.label')"
      icon="pi pi-upload"
      size="small"
      severity="secondary"
      :disabled="disabled"
      @click="showDialog = true"
    />

    <CDialog
      v-model:visible="showDialog"
      :title="$t('general.import.label')"
      :closable="!importing"
      size="sm"
      @hide="onDialogHide"
    >
      <CLoadingState v-if="importing" />

      <div v-else class="flex flex-col gap-4">
        <CFormGroup :label="$t('general.import.file')">
          <CFileDropZone
            accept=".yaml,.yml,.json"
            :uploading="checking"
            :error="fileError"
            :icon="fileName ? 'pi pi-check-circle' : 'pi pi-cloud-upload'"
            :drop-label="fileName || $t('general.import.upload-files')"
            @select="onFilesSelected"
          />

          <small v-if="legacyWorkflows.length" class="text-muted-color">
            {{ $t('general.import.reassign-run-as') }}
          </small>
        </CFormGroup>

        <div v-if="review" class="flex flex-col gap-2" data-test-id="workflow-import-review">
          <span class="text-caption">{{ $t('general.import.in-this-file') }}</span>
          <ul class="flex flex-col max-h-60 overflow-y-auto border-t border-surface">
            <li
              v-for="wf in review.workflows"
              :key="wf.key"
              class="flex flex-wrap items-center justify-between gap-2 border-b border-surface py-2"
              :data-test-id="`workflow-import-item-${wf.key}`"
            >
              <span class="text-body whitespace-normal break-words min-w-0">
                {{ wf.name || wf.handle || wf.key }}
              </span>

              <div v-if="wf.exists" class="w-44 shrink-0">
                <CInputSelect
                  v-model="modes[wf.key]"
                  :options="modeOptions(wf)"
                  option-label="label"
                  option-value="value"
                  option-disabled="disabled"
                  size="small"
                  hide-search
                  :aria-label="$t('general.import.mode.label', { name: wf.name || wf.handle })"
                  :data-test-id="`workflow-import-mode-${wf.key}`"
                />
              </div>
              <CPill v-else-if="review.canCreate" tone="positive">
                {{ $t('general.import.new') }}
              </CPill>
              <CPill v-else tone="neutral">{{ $t('general.import.not-allowed') }}</CPill>
            </li>
          </ul>
        </div>

        <CNotice
          v-if="unresolved.length"
          tone="attention"
          data-test-id="workflow-import-unresolved"
        >
          <div class="flex flex-col gap-2">
            <span class="font-semibold">{{ $t('general.import.unresolved.title') }}</span>
            <ul class="flex flex-col gap-1">
              <li
                v-for="(item, index) in unresolved"
                :key="index"
                class="whitespace-normal break-words"
              >
                {{ unresolvedLabel(item) }}
              </li>
            </ul>
            <CCheckbox
              v-model="allowUnresolved"
              input-id="workflow-import-allow-unresolved"
              :label="$t('general.import.unresolved.allow')"
              data-test-id="workflow-import-allow-unresolved"
            />
          </div>
        </CNotice>
      </div>

      <template v-if="!importing" #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="showDialog = false"
          />
          <Button
            :label="$t('general.import.label')"
            size="small"
            :disabled="!canRun"
            data-test-id="workflow-import-run"
            @click="onImport"
          />
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CCheckbox, CFileDropZone, CInputSelect, CLoadingState, CNotice, CPill } = components

defineProps({
  disabled: {
    type: Boolean,
    default: false,
  },
})

// `import` carries the workflows of a JSON file the browser used to write,
// for the parent to create; `imported` carries what the server wrote
const emit = defineEmits(['import', 'imported', 'failed'])

const $AutomationAPI = inject('$AutomationAPI')
const { t, te } = useI18n()

const showDialog = ref(false)
const file = ref(null)
const fileName = ref('')
const fileError = ref('')
const checking = ref(false)
const importing = ref(false)

const legacyWorkflows = ref([])

// What the server says the file holds, and what to do with each workflow
// that is already here
const review = ref(null)
const modes = ref({})
const allowUnresolved = ref(false)

function modeOf(wf) {
  if (wf.exists) return modes.value[wf.key]
  return review.value.canCreate ? 'update' : 'skip'
}

const imported = computed(() => (review.value?.workflows || []).filter(wf => modeOf(wf) !== 'skip'))

// References of the workflows that are imported; a skipped one's do not count
const unresolved = computed(() => {
  const names = new Set(imported.value.flatMap(wf => [wf.key, wf.handle, wf.name]))
  return (review.value?.unresolved || []).filter(item => names.has(item.workflow))
})

const canRun = computed(() => {
  if (legacyWorkflows.value.length) return true
  if (!imported.value.length) return false
  return !unresolved.value.length || allowUnresolved.value
})

function modeOptions(wf) {
  return [
    { value: 'update', label: t('general.import.mode.update'), disabled: !wf.canUpdate },
    { value: 'copy', label: t('general.import.mode.copy'), disabled: !review.value.canCreate },
    { value: 'skip', label: t('general.import.mode.skip') },
  ]
}

function unresolvedLabel(item) {
  const kindKey = `general.import.unresolved.kind.${item.kind}`
  const whereKey = `general.import.unresolved.in.${item.in}`
  const wf = imported.value.find(wf => [wf.key, wf.handle, wf.name].includes(item.workflow))
  return t(te(whereKey) ? whereKey : 'general.import.unresolved.in.workflow', {
    workflow: wf?.name || item.workflow,
    stepID: item.stepID,
    argument: item.argument,
    kind: te(kindKey) ? t(kindKey) : item.kind,
    value: item.value,
  })
}

function reset() {
  file.value = null
  fileName.value = ''
  fileError.value = ''
  legacyWorkflows.value = []
  review.value = null
  modes.value = {}
  allowUnresolved.value = false
}

function onDialogHide() {
  if (!importing.value) reset()
}

async function post(endpoint, fields = {}) {
  const body = new FormData()
  body.append('upload', file.value)
  Object.entries(fields).forEach(([key, value]) => body.append(key, value))

  const token = $AutomationAPI.accessTokenFn ? $AutomationAPI.accessTokenFn() : ''
  const rsp = await fetch($AutomationAPI.baseURL + endpoint, {
    method: 'POST',
    body,
    headers: { Accept: 'application/json', Authorization: `Bearer ${token}` },
  })
  const out = await rsp.json().catch(() => ({}))
  if (!rsp.ok || out.error) throw new Error(out.error?.message || rsp.statusText)
  return out.response
}

// The workflows of a JSON export, or nothing when the text is not one
function legacyFile(text) {
  try {
    const { workflows } = JSON.parse(text)
    return Array.isArray(workflows) ? workflows : undefined
  } catch {
    return undefined
  }
}

async function onFilesSelected(files = []) {
  const picked = files[0]
  if (!picked) return

  reset()
  checking.value = true

  try {
    const legacy = legacyFile(await picked.text())
    if (legacy) {
      if (!legacy.length) {
        fileError.value = t('general.import.no-workflows-in-file')
        return
      }
      legacyWorkflows.value = legacy
      fileName.value = picked.name
      return
    }

    file.value = picked
    const out = await post($AutomationAPI.workflowImportCheckEndpoint())
    if (!out.workflows?.length) {
      fileError.value = t('general.import.no-workflows-in-file')
      return
    }

    modes.value = Object.fromEntries(
      out.workflows
        .filter(wf => wf.exists)
        .map(wf => [wf.key, wf.canUpdate ? 'update' : out.canCreate ? 'copy' : 'skip']),
    )
    review.value = out
    fileName.value = picked.name
  } catch (err) {
    fileError.value = err?.message || t('notification.failed-load-file')
  } finally {
    checking.value = false
  }
}

async function onImport() {
  if (legacyWorkflows.value.length) {
    emit('import', legacyWorkflows.value)
    showDialog.value = false
    return
  }

  importing.value = true
  try {
    const sent = Object.fromEntries(review.value.workflows.map(wf => [wf.key, modeOf(wf)]))
    const out = await post($AutomationAPI.workflowImportRunEndpoint(), {
      modes: JSON.stringify(sent),
      allowUnresolved: allowUnresolved.value ? 'true' : 'false',
    })
    emit('imported', out)
  } catch (err) {
    emit('failed', err)
  } finally {
    importing.value = false
    showDialog.value = false
    reset()
  }
}
</script>
